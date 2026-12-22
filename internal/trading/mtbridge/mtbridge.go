// Package mtbridge is the local bridge between Chase and a MetaTrader 4/5
// Expert Advisor (see bridges/mt4 and bridges/mt5).
//
// The EA runs inside the user's own terminal, on the same machine, and talks
// to this server over loopback HTTP:
//
//	POST /mt/state     EA -> Chase: account, tick, candles, open positions
//	GET  /mt/commands  EA -> Chase: poll pending commands (delivered once)
//	POST /mt/ack       EA -> Chase: result of an executed command
//
// Safety defaults, by design:
//   - The server only listens on loopback (127.0.0.1, localhost or ::1);
//     ListenAndServe rejects 0.0.0.0 and any LAN/public address.
//   - Every request needs the shared token in the X-Chase-Token header,
//     compared in constant time. The token is never echoed in responses.
//   - Trading is read-only unless explicitly enabled in two places: the
//     Server (New(token, false)) and the Adapter (ReadOnly: false). The
//     zero-value wiring path (NewAdapter) is read-only.
//   - Every order must carry a stop loss; OrderTest/PlaceOrder reject
//     orders without one.
package mtbridge

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/iglm/chase/internal/httpx"
	"io"
	"math"
	"net"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/iglm/chase/internal/efectos"
	"github.com/iglm/chase/internal/trading/broker"
)

// TokenHeader is the HTTP header carrying the shared bridge token.
const TokenHeader = "X-Chase-Token"

// MinTokenLen is the minimum accepted token length.
const MinTokenLen = 16

// MaxStateAge is how old the last EA state may be for Ping to succeed.
const MaxStateAge = 60 * time.Second

const maxBodyBytes = 1 << 20 // 1 MiB: plenty for a few hundred candles

// Command is one instruction queued for the EA. Action is "open" (place an
// order) or "close" (close the position identified by Ticket).
type Command struct {
	ID         string    `json:"id"`
	Action     string    `json:"action"` // "open" | "close"
	Platform   string    `json:"platform,omitempty"`
	Symbol     string    `json:"symbol"`
	Side       string    `json:"side,omitempty"` // "buy" | "sell"
	Type       string    `json:"type,omitempty"` // "market" | "limit" | "stop"
	Quantity   float64   `json:"quantity,omitempty"`
	Price      float64   `json:"price,omitempty"`
	StopLoss   float64   `json:"stop_loss,omitempty"`
	TakeProfit float64   `json:"take_profit,omitempty"`
	Ticket     string    `json:"ticket,omitempty"` // position ticket for "close"
	ClientID   string    `json:"client_id,omitempty"`
	CreatedAt  time.Time `json:"created_at"`
}

// Ack is the EA's report about a delivered command.
type Ack struct {
	ID         string    `json:"id"`
	OK         bool      `json:"ok"`
	Message    string    `json:"message,omitempty"`
	Ticket     string    `json:"ticket,omitempty"`
	ReceivedAt time.Time `json:"received_at,omitempty"`
}

// Tick is the last quote reported by the EA for a symbol.
type Tick struct {
	Bid  float64
	Ask  float64
	Time time.Time
}

// AccountState is a snapshot of the last state an EA reported for one
// symbol. Balance is the account balance; Equity includes floating P/L.
type AccountState struct {
	Platform   string
	Account    string
	Currency   string
	Symbol     string
	Timeframe  string
	Balance    float64
	Equity     float64
	Tick       Tick
	Candles    []broker.Candle
	Positions  []broker.Order
	ReceivedAt time.Time
}

// Server holds the bridge state: last EA report per platform+symbol, the
// pending command queue and command acknowledgements. Safe for concurrent
// use.
type Server struct {
	tokenHash [sha256.Size]byte
	readOnly  bool
	now       func() time.Time

	mu        sync.Mutex
	states    map[string]*AccountState // key: platform + "|" + SYMBOL
	pending   []*Command
	delivered map[string]Command
	acks      map[string]Ack
	seq       uint64
}

// New creates a Server. The token is mandatory and must be at least
// MinTokenLen characters; it is stored only as a SHA-256 hash. readOnly=true
// (the safe default) makes the Adapter refuse PlaceOrder/CancelOrder even
// if the Adapter itself was created with ReadOnly=false.
func New(token string, readOnly bool) (*Server, error) {
	if len(token) < MinTokenLen {
		return nil, fmt.Errorf("mtbridge: token is required and must be at least %d characters", MinTokenLen)
	}
	return &Server{
		tokenHash: sha256.Sum256([]byte(token)),
		readOnly:  readOnly,
		now:       time.Now,
		states:    make(map[string]*AccountState),
		delivered: make(map[string]Command),
		acks:      make(map[string]Ack),
	}, nil
}

// ReadOnly reports whether this server was created in read-only mode.
func (s *Server) ReadOnly() bool { return s.readOnly }

// Handler returns the HTTP handler for the three EA endpoints, behind
// token authentication.
func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /mt/state", s.handleState)
	mux.HandleFunc("GET /mt/commands", s.handleCommands)
	mux.HandleFunc("POST /mt/ack", s.handleAck)
	return s.auth(mux)
}

// ListenAndServe serves the bridge on addr, which must be a loopback
// address: host must be exactly 127.0.0.1, localhost or ::1. Anything else
// (0.0.0.0, a LAN address, an empty host) is rejected before any socket is
// opened: the EA is local, so the bridge must never be reachable from the
// network.
func (s *Server) ListenAndServe(addr string) error {
	if err := validateLoopbackAddr(addr); err != nil {
		return err
	}
	srv := &http.Server{
		Addr:              addr,
		Handler:           httpx.LimitConcurrency(16, s.Handler()),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
	return srv.ListenAndServe()
}

func validateLoopbackAddr(addr string) error {
	host, port, err := net.SplitHostPort(addr)
	if err != nil {
		return fmt.Errorf("mtbridge: invalid listen address %q: %w", addr, err)
	}
	switch strings.ToLower(host) {
	case "127.0.0.1", "localhost", "::1":
	default:
		return fmt.Errorf("mtbridge: refusing to listen on %q: only loopback (127.0.0.1, localhost, ::1) is allowed", addr)
	}
	n, err := strconv.Atoi(port)
	if err != nil || n < 0 || n > 65535 {
		return fmt.Errorf("mtbridge: invalid port in listen address %q", addr)
	}
	return nil
}

func (s *Server) auth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got := sha256.Sum256([]byte(r.Header.Get(TokenHeader)))
		if subtle.ConstantTimeCompare(got[:], s.tokenHash[:]) != 1 {
			writeError(w, http.StatusUnauthorized, "unauthorized")
			return
		}
		next.ServeHTTP(w, r)
	})
}

// --- EA payloads -----------------------------------------------------------

// flexString accepts a JSON string or number (MT account numbers and
// tickets are numeric, ids are strings).
type flexString string

func (f *flexString) UnmarshalJSON(b []byte) error {
	if len(b) == 0 || string(b) == "null" {
		*f = ""
		return nil
	}
	if b[0] == '"' {
		var s string
		if err := json.Unmarshal(b, &s); err != nil {
			return err
		}
		*f = flexString(s)
		return nil
	}
	var n json.Number
	if err := json.Unmarshal(b, &n); err != nil {
		return err
	}
	*f = flexString(n.String())
	return nil
}

// flexInt64 accepts unix seconds as a JSON number or string.
type flexInt64 int64

func (f *flexInt64) UnmarshalJSON(b []byte) error {
	if len(b) == 0 || string(b) == "null" {
		*f = 0
		return nil
	}
	if b[0] == '"' {
		var s string
		if err := json.Unmarshal(b, &s); err != nil {
			return err
		}
		if s == "" {
			*f = 0
			return nil
		}
		n, err := strconv.ParseInt(strings.TrimSpace(s), 10, 64)
		if err != nil {
			// Tolerate an RFC3339 timestamp too.
			if t, terr := time.Parse(time.RFC3339, s); terr == nil {
				*f = flexInt64(t.Unix())
				return nil
			}
			return err
		}
		*f = flexInt64(n)
		return nil
	}
	var v float64
	if err := json.Unmarshal(b, &v); err != nil {
		return err
	}
	*f = flexInt64(v)
	return nil
}

type statePayload struct {
	Platform  string     `json:"platform"`
	Account   flexString `json:"account"`
	Balance   float64    `json:"balance"`
	Equity    float64    `json:"equity"`
	Currency  string     `json:"currency"`
	Symbol    string     `json:"symbol"`
	Timeframe string     `json:"timeframe"`
	Tick      struct {
		Bid  float64   `json:"bid"`
		Ask  float64   `json:"ask"`
		Time flexInt64 `json:"time"`
	} `json:"tick"`
	Candles []struct {
		Time   flexInt64 `json:"time"`
		Open   float64   `json:"open"`
		High   float64   `json:"high"`
		Low    float64   `json:"low"`
		Close  float64   `json:"close"`
		Volume float64   `json:"volume"`
	} `json:"candles"`
	Positions []positionPayload `json:"positions"`
}

// positionPayload tolerates the field-name variants MT EAs commonly send.
type positionPayload struct {
	ID          flexString `json:"id"`
	Ticket      flexString `json:"ticket"`
	Symbol      string     `json:"symbol"`
	Side        string     `json:"side"`
	Type        flexString `json:"type"` // "buy"/"sell" or MT numeric 0/1
	Status      string     `json:"status"`
	Price       float64    `json:"price"`
	OpenPrice   float64    `json:"open_price"`
	Quantity    float64    `json:"quantity"`
	Volume      float64    `json:"volume"`
	Lots        float64    `json:"lots"`
	ExecutedQty float64    `json:"executed_qty"`
	Time        flexInt64  `json:"time"`
	OpenTime    flexInt64  `json:"open_time"`
}

func (p positionPayload) toOrder(defaultSymbol string) broker.Order {
	id := string(p.ID)
	if id == "" {
		id = string(p.Ticket)
	}
	symbol := p.Symbol
	if symbol == "" {
		symbol = defaultSymbol
	}
	price := p.Price
	if price == 0 {
		price = p.OpenPrice
	}
	qty := p.Quantity
	if qty == 0 {
		qty = p.Volume
	}
	if qty == 0 {
		qty = p.Lots
	}
	executed := p.ExecutedQty
	if executed == 0 {
		executed = qty
	}
	status := strings.ToUpper(strings.TrimSpace(p.Status))
	if status == "" {
		status = "OPEN"
	}
	ts := int64(p.Time)
	if ts == 0 {
		ts = int64(p.OpenTime)
	}
	var t time.Time
	if ts > 0 {
		t = time.Unix(ts, 0).UTC()
	}
	return broker.Order{
		ID:          id,
		Symbol:      symbol,
		Side:        normalizeSide(p.Side, string(p.Type)),
		Type:        "MARKET",
		Status:      status,
		Price:       price,
		Quantity:    qty,
		ExecutedQty: executed,
		Time:        t,
	}
}

// normalizeSide maps MT side/type spellings to the broker convention
// "BUY"/"SELL" (empty when unrecognized).
func normalizeSide(side, typ string) string {
	for _, v := range []string{side, typ} {
		switch strings.ToLower(strings.TrimSpace(v)) {
		case "buy", "long", "0":
			return "BUY"
		case "sell", "short", "1":
			return "SELL"
		}
	}
	return ""
}

func normalizePlatform(p string) (string, error) {
	switch strings.ToLower(strings.TrimSpace(p)) {
	case "mt4":
		return "mt4", nil
	case "mt5":
		return "mt5", nil
	case "":
		return "", nil
	default:
		return "", fmt.Errorf("mtbridge: platform must be \"mt4\" or \"mt5\", got %q", p)
	}
}

func stateKey(platform, symbol string) string {
	return platform + "|" + strings.ToUpper(strings.TrimSpace(symbol))
}

func finite(v float64) bool { return !math.IsNaN(v) && !math.IsInf(v, 0) }

func (s *Server) handleState(w http.ResponseWriter, r *http.Request) {
	var p statePayload
	if err := decodeJSON(w, r, &p); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}
	platform, err := normalizePlatform(p.Platform)
	if err != nil || platform == "" {
		writeError(w, http.StatusBadRequest, "platform must be \"mt4\" or \"mt5\"")
		return
	}
	symbol := strings.TrimSpace(p.Symbol)
	if symbol == "" {
		writeError(w, http.StatusBadRequest, "symbol is required")
		return
	}
	if !finite(p.Balance) || !finite(p.Equity) || !finite(p.Tick.Bid) || !finite(p.Tick.Ask) ||
		p.Tick.Bid < 0 || p.Tick.Ask < 0 {
		writeError(w, http.StatusBadRequest, "balance/equity/tick must be finite, tick >= 0")
		return
	}

	st := &AccountState{
		Platform:   platform,
		Account:    string(p.Account),
		Currency:   strings.TrimSpace(p.Currency),
		Symbol:     symbol,
		Timeframe:  strings.TrimSpace(p.Timeframe),
		Balance:    p.Balance,
		Equity:     p.Equity,
		ReceivedAt: s.now(),
	}
	if p.Tick.Time > 0 {
		st.Tick = Tick{Bid: p.Tick.Bid, Ask: p.Tick.Ask, Time: time.Unix(int64(p.Tick.Time), 0).UTC()}
	} else {
		st.Tick = Tick{Bid: p.Tick.Bid, Ask: p.Tick.Ask}
	}
	for _, c := range p.Candles {
		if !finite(c.Open) || !finite(c.High) || !finite(c.Low) || !finite(c.Close) || !finite(c.Volume) {
			writeError(w, http.StatusBadRequest, "candle values must be finite")
			return
		}
		var t time.Time
		if c.Time > 0 {
			t = time.Unix(int64(c.Time), 0).UTC()
		}
		st.Candles = append(st.Candles, broker.Candle{
			Time: t, Open: c.Open, High: c.High, Low: c.Low, Close: c.Close, Volume: c.Volume,
		})
	}
	sort.Slice(st.Candles, func(i, j int) bool { return st.Candles[i].Time.Before(st.Candles[j].Time) })
	for _, pos := range p.Positions {
		st.Positions = append(st.Positions, pos.toOrder(symbol))
	}

	s.mu.Lock()
	s.states[stateKey(platform, symbol)] = st
	s.mu.Unlock()

	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "platform": platform, "symbol": symbol})
}

func (s *Server) handleCommands(w http.ResponseWriter, r *http.Request) {
	platform, err := normalizePlatform(r.URL.Query().Get("platform"))
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	s.mu.Lock()
	deliver := make([]Command, 0, len(s.pending))
	keep := s.pending[:0]
	for _, cmd := range s.pending {
		if platform == "" || cmd.Platform == "" || cmd.Platform == platform {
			deliver = append(deliver, *cmd)
			s.delivered[cmd.ID] = *cmd
		} else {
			keep = append(keep, cmd)
		}
	}
	// Clear the tail so delivered commands are not retained by the array.
	for i := len(keep); i < len(s.pending); i++ {
		s.pending[i] = nil
	}
	s.pending = keep
	s.mu.Unlock()

	writeJSON(w, http.StatusOK, map[string]any{"commands": deliver})
}

func (s *Server) handleAck(w http.ResponseWriter, r *http.Request) {
	var p struct {
		ID      string     `json:"id"`
		OK      bool       `json:"ok"`
		Message string     `json:"message"`
		Ticket  flexString `json:"ticket"`
	}
	if err := decodeJSON(w, r, &p); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}
	if strings.TrimSpace(p.ID) == "" {
		writeError(w, http.StatusBadRequest, "id is required")
		return
	}
	ack := Ack{ID: p.ID, OK: p.OK, Message: p.Message, Ticket: string(p.Ticket), ReceivedAt: s.now()}
	s.mu.Lock()
	s.acks[ack.ID] = ack
	s.mu.Unlock()
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func decodeJSON(w http.ResponseWriter, r *http.Request, dst any) error {
	r.Body = http.MaxBytesReader(w, r.Body, maxBodyBytes)
	dec := json.NewDecoder(r.Body)
	if err := dec.Decode(dst); err != nil {
		return err
	}
	// Reject trailing garbage after the first JSON value.
	if err := dec.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		return errors.New("trailing data after JSON body")
	}
	return nil
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]any{"ok": false, "error": msg})
}

// --- Server accessors used by the Adapter ----------------------------------

// Snapshot returns a copy of the last state reported for platform+symbol.
// An empty platform matches any platform (most recent wins).
func (s *Server) Snapshot(platform, symbol string) (AccountState, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	st := s.stateForLocked(platform, symbol)
	if st == nil {
		return AccountState{}, false
	}
	return copyState(st), true
}

// PendingCount returns how many commands are still waiting for the EA.
func (s *Server) PendingCount() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return len(s.pending)
}

// AckResult returns the EA acknowledgement for a command id, if received.
func (s *Server) AckResult(id string) (Ack, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	ack, ok := s.acks[id]
	return ack, ok
}

func copyState(st *AccountState) AccountState {
	out := *st
	out.Candles = append([]broker.Candle(nil), st.Candles...)
	out.Positions = append([]broker.Order(nil), st.Positions...)
	return out
}

// stateForLocked finds the state for a symbol; platform "" means any.
func (s *Server) stateForLocked(platform, symbol string) *AccountState {
	if platform != "" {
		return s.states[stateKey(platform, symbol)]
	}
	var best *AccountState
	for _, st := range s.states {
		if strings.EqualFold(st.Symbol, symbol) &&
			(best == nil || st.ReceivedAt.After(best.ReceivedAt)) {
			best = st
		}
	}
	return best
}

// latestLocked finds the most recent state; platform "" means any.
func (s *Server) latestLocked(platform string) *AccountState {
	var best *AccountState
	for _, st := range s.states {
		if platform != "" && st.Platform != platform {
			continue
		}
		if best == nil || st.ReceivedAt.After(best.ReceivedAt) {
			best = st
		}
	}
	return best
}

// enqueue adds a command to the pending queue. If cmd.ID is already known
// (pending, delivered or acked) the existing command is returned with
// existed=true and nothing is queued again, so retries with the same
// ClientID cannot place a duplicate order.
func (s *Server) enqueue(cmd Command) (queued Command, existed bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if cmd.ID != "" {
		for _, p := range s.pending {
			if p.ID == cmd.ID {
				return *p, true
			}
		}
		if d, ok := s.delivered[cmd.ID]; ok {
			return d, true
		}
		if _, ok := s.acks[cmd.ID]; ok {
			return cmd, true
		}
	} else {
		cmd.ID = s.newIDLocked()
	}
	if cmd.CreatedAt.IsZero() {
		cmd.CreatedAt = s.now()
	}
	c := cmd
	s.pending = append(s.pending, &c)
	return c, false
}

func (s *Server) newIDLocked() string {
	s.seq++
	var b [12]byte
	if _, err := rand.Read(b[:]); err == nil {
		return "mt-" + hex.EncodeToString(b[:])
	}
	return fmt.Sprintf("mt-%d-%d", s.now().UnixNano(), s.seq)
}

// --- Adapter ---------------------------------------------------------------

// Adapter exposes a Server as a broker.BrokerAdapter. The EA is the source
// of truth: reads come from the last state it reported, writes are queued
// as commands for it to execute on its next poll.
//
// ReadOnly defaults to safe: NewAdapter creates a read-only adapter, and
// PlaceOrder/CancelOrder also refuse when the Server was created read-only.
// Enabling trading therefore requires both New(token, false) and an Adapter
// with ReadOnly=false.
type Adapter struct {
	Server   *Server
	Platform string // "mt4" or "mt5"; empty matches any EA
	ReadOnly bool
}

// NewAdapter returns a read-only Adapter for the given platform.
func NewAdapter(server *Server, platform string) *Adapter {
	return &Adapter{Server: server, Platform: platform, ReadOnly: true}
}

var _ broker.BrokerAdapter = (*Adapter)(nil)

// Name returns "mt4"/"mt5" when a platform is set, else "mtbridge".
func (a *Adapter) Name() string {
	if p, err := normalizePlatform(a.Platform); err == nil && p != "" {
		return p
	}
	return "mtbridge"
}

func (a *Adapter) platform() (string, error) {
	if a.Server == nil {
		return "", errors.New("mtbridge: adapter has no server")
	}
	return normalizePlatform(a.Platform)
}

// Ping succeeds only if an EA (of the adapter's platform, if set) reported
// state within MaxStateAge.
func (a *Adapter) Ping(ctx context.Context) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	platform, err := a.platform()
	if err != nil {
		return err
	}
	a.Server.mu.Lock()
	st := a.Server.latestLocked(platform)
	a.Server.mu.Unlock()
	who := "MetaTrader EA"
	if platform != "" {
		who = strings.ToUpper(platform) + " EA"
	}
	if st == nil {
		return fmt.Errorf("mtbridge: no state received from %s yet (is ChaseBridge running in the terminal?)", who)
	}
	if age := a.Server.now().Sub(st.ReceivedAt); age > MaxStateAge {
		return fmt.Errorf("mtbridge: %s state is stale: last report %s ago (limit %s)", who, age.Round(time.Second), MaxStateAge)
	}
	return nil
}

// GetCandles returns the candles from the last EA state for symbol, oldest
// first, trimmed to the last limit candles when limit > 0. If the EA
// reported a timeframe and it does not match interval, an error is returned
// rather than silently serving candles of the wrong interval.
func (a *Adapter) GetCandles(ctx context.Context, symbol, interval string, limit int) ([]broker.Candle, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	st, err := a.stateFor(symbol)
	if err != nil {
		return nil, err
	}
	if interval != "" && st.Timeframe != "" &&
		normalizeInterval(interval) != normalizeInterval(st.Timeframe) {
		return nil, fmt.Errorf("mtbridge: EA reports %s candles for %s, not %s (change the chart timeframe or the request)",
			st.Timeframe, st.Symbol, interval)
	}
	candles := st.Candles
	if limit > 0 && len(candles) > limit {
		candles = candles[len(candles)-limit:]
	}
	return append([]broker.Candle{}, candles...), nil
}

// normalizeInterval maps MT ("M15", "H1", "D1") and generic ("15m", "1h",
// "1d") spellings to one form.
func normalizeInterval(v string) string {
	v = strings.TrimSpace(v)
	switch strings.ToUpper(v) {
	case "M1":
		return "1m"
	case "M5":
		return "5m"
	case "M15":
		return "15m"
	case "M30":
		return "30m"
	case "H1":
		return "1h"
	case "H4":
		return "4h"
	case "D1":
		return "1d"
	case "W1":
		return "1w"
	case "MN1":
		return "1mo"
	}
	return strings.ToLower(v)
}

// GetTicker derives a ticker from the last tick and candle window the EA
// reported: Last is the bid/ask mid, High/Low/Volume/Change24hPct cover
// the received candle window (the EA sends the most recent bars).
func (a *Adapter) GetTicker(ctx context.Context, symbol string) (broker.Ticker, error) {
	if err := ctx.Err(); err != nil {
		return broker.Ticker{}, err
	}
	st, err := a.stateFor(symbol)
	if err != nil {
		return broker.Ticker{}, err
	}
	t := broker.Ticker{Symbol: st.Symbol}
	switch {
	case st.Tick.Bid > 0 && st.Tick.Ask > 0:
		t.Last = (st.Tick.Bid + st.Tick.Ask) / 2
	case st.Tick.Bid > 0:
		t.Last = st.Tick.Bid
	case st.Tick.Ask > 0:
		t.Last = st.Tick.Ask
	}
	if len(st.Candles) > 0 {
		t.High = st.Candles[0].High
		t.Low = st.Candles[0].Low
		for _, c := range st.Candles {
			if c.High > t.High {
				t.High = c.High
			}
			if c.Low < t.Low {
				t.Low = c.Low
			}
			t.Volume += c.Volume
		}
		if t.Last == 0 {
			t.Last = st.Candles[len(st.Candles)-1].Close
		}
		if first := st.Candles[0].Open; first > 0 {
			t.Change24hPct = (st.Candles[len(st.Candles)-1].Close - first) / first * 100
		}
	}
	if t.Last == 0 {
		return broker.Ticker{}, fmt.Errorf("mtbridge: no tick or candles reported yet for %s", symbol)
	}
	return t, nil
}

// GetBalances returns the account balance reported by the EA as a single
// balance in the account currency (Free = balance, Locked = 0; equity,
// which includes floating P/L, is available via Server.Snapshot).
func (a *Adapter) GetBalances(ctx context.Context) ([]broker.Balance, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	platform, err := a.platform()
	if err != nil {
		return nil, err
	}
	a.Server.mu.Lock()
	st := a.Server.latestLocked(platform)
	var snap AccountState
	if st != nil {
		snap = copyState(st)
	}
	a.Server.mu.Unlock()
	if st == nil {
		return nil, errors.New("mtbridge: no state received from EA yet (is ChaseBridge running in the terminal?)")
	}
	asset := snap.Currency
	if asset == "" {
		asset = "USD"
	}
	return []broker.Balance{{Asset: asset, Free: snap.Balance, Locked: 0}}, nil
}

// GetOpenOrders returns the open positions from the last EA state. An empty
// symbol aggregates every reported symbol, de-duplicated by ticket. When no
// EA has reported yet it errors instead of claiming there are no orders.
func (a *Adapter) GetOpenOrders(ctx context.Context, symbol string) ([]broker.Order, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	platform, err := a.platform()
	if err != nil {
		return nil, err
	}
	a.Server.mu.Lock()
	defer a.Server.mu.Unlock()
	if a.Server.latestLocked(platform) == nil {
		return nil, errors.New("mtbridge: no state received from EA yet (is ChaseBridge running in the terminal?)")
	}
	orders := []broker.Order{}
	seen := map[string]bool{}
	add := func(positions []broker.Order) {
		for _, o := range positions {
			if symbol != "" && !strings.EqualFold(o.Symbol, symbol) {
				continue
			}
			if o.ID != "" {
				key := o.Symbol + "|" + o.ID
				if seen[key] {
					continue
				}
				seen[key] = true
			}
			orders = append(orders, o)
		}
	}
	if symbol != "" {
		if st := a.Server.stateForLocked(platform, symbol); st != nil {
			add(st.Positions)
		}
		return orders, nil
	}
	for _, st := range a.Server.states {
		if platform == "" || st.Platform == platform {
			add(st.Positions)
		}
	}
	sort.Slice(orders, func(i, j int) bool {
		if orders[i].Symbol != orders[j].Symbol {
			return orders[i].Symbol < orders[j].Symbol
		}
		return orders[i].ID < orders[j].ID
	})
	return orders, nil
}

func (a *Adapter) stateFor(symbol string) (AccountState, error) {
	platform, err := a.platform()
	if err != nil {
		return AccountState{}, err
	}
	if strings.TrimSpace(symbol) == "" {
		return AccountState{}, errors.New("mtbridge: symbol is required")
	}
	a.Server.mu.Lock()
	st := a.Server.stateForLocked(platform, symbol)
	var snap AccountState
	if st != nil {
		snap = copyState(st)
	}
	a.Server.mu.Unlock()
	if st == nil {
		return AccountState{}, fmt.Errorf("mtbridge: no state reported for symbol %s (is ChaseBridge attached to that chart?)", symbol)
	}
	return snap, nil
}

func (a *Adapter) checkWritable(action string) (string, error) {
	platform, err := a.platform()
	if err != nil {
		return "", err
	}
	if a.ReadOnly || a.Server.readOnly {
		return "", fmt.Errorf("%w: mtbridge %s disabled (enable trading explicitly on both server and adapter)", broker.ErrReadOnly, action)
	}
	return platform, nil
}

// OrderTest validates an order request without queueing anything. A stop
// loss is mandatory: req.StopLoss must be > 0. It works in read-only mode.
func (a *Adapter) OrderTest(ctx context.Context, req broker.OrderRequest) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if strings.TrimSpace(req.Symbol) == "" {
		return errors.New("mtbridge: symbol is required")
	}
	if normalizeSide(req.Side, "") == "" {
		return fmt.Errorf("mtbridge: side must be BUY or SELL, got %q", req.Side)
	}
	switch strings.ToLower(strings.TrimSpace(req.Type)) {
	case "", "market":
	case "limit", "stop":
		if !(req.Price > 0) || !finite(req.Price) {
			return fmt.Errorf("mtbridge: %s order requires price > 0", strings.ToLower(req.Type))
		}
	default:
		return fmt.Errorf("mtbridge: type must be \"market\", \"limit\" or \"stop\", got %q", req.Type)
	}
	if !(req.Quantity > 0) || !finite(req.Quantity) {
		return errors.New("mtbridge: quantity must be > 0")
	}
	if !(req.StopLoss > 0) || !finite(req.StopLoss) {
		return errors.New("mtbridge: stop loss is mandatory (StopLoss must be > 0)")
	}
	if req.TakeProfit < 0 || !finite(req.TakeProfit) || req.Price < 0 || !finite(req.Price) {
		return errors.New("mtbridge: price/take profit must be finite and >= 0")
	}
	return nil
}

// PlaceOrder queues an "open" command for the EA and returns the order with
// Status "QUEUED" and ID = command id (the EA ack, see Server.AckResult,
// carries the real ticket). It refuses in read-only mode and applies the
// same validation as OrderTest, including the mandatory stop loss. A
// repeated call with the same ClientID does not queue a duplicate.
func (a *Adapter) PlaceOrder(ctx context.Context, req broker.OrderRequest) (broker.Order, error) {
	if err := ctx.Err(); err != nil {
		return broker.Order{}, err
	}
	platform, err := a.checkWritable("placing orders")
	if err != nil {
		return broker.Order{}, err
	}
	if err := a.OrderTest(ctx, req); err != nil {
		return broker.Order{}, err
	}
	typ := strings.ToLower(strings.TrimSpace(req.Type))
	if typ == "" {
		typ = "market"
	}
	// Frente B: la orden al EA se asienta en el WAL antes de
	// encolarla; el mismo ClientID no duplica ni en la cola ni
	// en el registro.
	pasoID := efectos.NuevoID("mtbridge-orden")
	if strings.TrimSpace(req.ClientID) != "" {
		pasoID = "mtbridge-orden-" + efectos.HashArgs(req.ClientID)[:16]
	}
	var cmd Command
	_, err = efectos.EjecutarExterno(ctx, efectos.Ficha{
		ID: pasoID, Herramienta: "mtbridge.placeOrder", Destino: platform,
		Resumen:          "orden real al EA " + req.Side + " " + req.Symbol,
		ArgsHash:         efectos.HashArgs(req.Symbol, req.Side, typ, fmt.Sprint(req.Quantity, req.Price)),
		Irreversible:     true,
		ManualConfirmado: true,
	}, func(_ context.Context, _ string) (string, error) {
		var encolado bool
		cmd, encolado = a.Server.enqueue(Command{
			ID:         strings.TrimSpace(req.ClientID),
			Action:     "open",
			Platform:   platform,
			Symbol:     strings.TrimSpace(req.Symbol),
			Side:       strings.ToLower(normalizeSide(req.Side, "")), // EA wire format: buy/sell
			Type:       typ,
			Quantity:   req.Quantity,
			Price:      req.Price,
			StopLoss:   req.StopLoss,
			TakeProfit: req.TakeProfit,
			ClientID:   strings.TrimSpace(req.ClientID),
		})
		_ = encolado
		return "comando encolado " + cmd.ID, nil
	})
	if err != nil {
		return broker.Order{}, err
	}
	status := "QUEUED"
	if ack, ok := a.Server.AckResult(cmd.ID); ok {
		if ack.OK {
			status = "ACKNOWLEDGED"
		} else {
			status = "REJECTED"
		}
	}
	return broker.Order{
		ID:       cmd.ID,
		Symbol:   cmd.Symbol,
		Side:     strings.ToUpper(cmd.Side),
		Type:     strings.ToUpper(cmd.Type),
		Status:   status,
		Price:    cmd.Price,
		Quantity: cmd.Quantity,
		Time:     cmd.CreatedAt,
	}, nil
}

// CancelOrder queues a "close" command for the position ticket orderID on
// symbol. It refuses in read-only mode.
func (a *Adapter) CancelOrder(ctx context.Context, symbol, orderID string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	platform, err := a.checkWritable("closing orders")
	if err != nil {
		return err
	}
	symbol = strings.TrimSpace(symbol)
	orderID = strings.TrimSpace(orderID)
	if orderID == "" {
		return errors.New("mtbridge: order id (ticket) is required to close a position")
	}
	_, err = efectos.EjecutarExterno(ctx, efectos.Ficha{
		ID:          "mtbridge-cancel-" + efectos.HashArgs(platform, symbol, orderID)[:16],
		Herramienta: "mtbridge.cancelOrder", Destino: platform,
		Resumen:          "cerrar posición " + orderID + " " + symbol,
		ArgsHash:         efectos.HashArgs(symbol, orderID),
		Irreversible:     true,
		ManualConfirmado: true,
	}, func(_ context.Context, _ string) (string, error) {
		cmd, _ := a.Server.enqueue(Command{
			Action:   "close",
			Platform: platform,
			Symbol:   symbol,
			Ticket:   orderID,
		})
		return "comando encolado " + cmd.ID, nil
	})
	return err
}
