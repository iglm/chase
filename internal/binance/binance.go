// Package binance is Chase's native Binance Spot client, pure Go
// standard library: no SDK, no shell, 0 model tokens.
//
// Safety is enforced in code, never in prompts:
//   - Default environment is testnet and default mode is read-only.
//   - Withdrawal endpoints are blocked unconditionally, even if the
//     API key itself has withdrawal permission.
//   - Real orders require read-only off, dry-run explicitly off, a
//     per-order USDT cap, a daily USDT cap and a symbol allowlist.
//   - The API key, secret and request signature never appear in
//     errors or formatted output (see redact).
//
// Credentials come only from the environment or from a local env
// file outside the repo whose permissions must be 0600.
package binance

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/iglm/chase/internal/efectos"
)

const (
	TestnetBaseURL = "https://testnet.binance.vision"
	MainnetBaseURL = "https://api.binance.com"
)

// Config is the full client configuration. APIKey/APISecret are
// secrets: they are never printed by this package.
type Config struct {
	Env            string // "testnet" (default) | "mainnet"
	BaseURL        string // derived from Env unless set (tests)
	APIKey         string
	APISecret      string
	ReadOnly       bool // default true
	DryRun         bool // default true: real orders refused
	RecvWindowMS   int64
	MaxOrderUSDT   float64
	DailyLimitUSDT float64
	AllowedSymbols []string
	HTTPClient     *http.Client
	Now            func() time.Time
	Sleep          func(time.Duration)
	MaxRetries     int
	RequestTimeout time.Duration
}

// Client is a Binance Spot REST client with hard guardrails.
type Client struct {
	cfg Config

	mu       sync.Mutex
	offsetMS int64 // server time minus local time
	synced   bool
	dayKey   string
	daySpent float64
}

// Sign returns the hex HMAC-SHA256 signature Binance expects for a
// query string / form body payload.
func Sign(payload, secret string) string {
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(payload))
	return hex.EncodeToString(mac.Sum(nil))
}

func parseBoolEnv(name, raw string, def bool) (bool, error) {
	raw = strings.TrimSpace(strings.ToLower(raw))
	if raw == "" {
		return def, nil
	}
	switch raw {
	case "1", "true", "yes", "si", "sí", "on":
		return true, nil
	case "0", "false", "no", "off":
		return false, nil
	}
	return def, fmt.Errorf("%s debe ser true o false", name)
}

func parseFloatEnv(name, raw string) (float64, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return 0, nil
	}
	v, err := strconv.ParseFloat(raw, 64)
	if err != nil || v < 0 {
		return 0, fmt.Errorf("%s debe ser un número >= 0", name)
	}
	return v, nil
}

// envFileValues reads BINANCE_* pairs from a local file outside the
// repo. The file must have 0600 permissions (no group/other bits);
// anything looser fails closed without echoing file contents.
func envFileValues(path string) (map[string]string, error) {
	info, err := os.Stat(path)
	if err != nil {
		return nil, fmt.Errorf("archivo de entorno Binance no legible: %w", err)
	}
	if runtime.GOOS != "windows" && info.Mode().Perm()&0o077 != 0 {
		return nil, fmt.Errorf("archivo de entorno Binance con permisos %04o: debe ser 0600 (chmod 600)", info.Mode().Perm())
	}
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("archivo de entorno Binance no legible: %w", err)
	}
	out := map[string]string{}
	for _, line := range strings.Split(string(b), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		k, v, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		k = strings.TrimSpace(strings.TrimPrefix(k, "export "))
		if !strings.HasPrefix(k, "BINANCE_") {
			continue
		}
		out[k] = strings.Trim(strings.TrimSpace(v), `"'`)
	}
	return out, nil
}

// FromEnv builds Config from BINANCE_* environment variables, with
// BINANCE_ENV_FILE as an optional 0600 local file fallback (real
// environment wins). Defaults are the safe ones: testnet,
// read-only, dry-run.
func FromEnv() (Config, error) {
	get := func(k string) string { return strings.TrimSpace(os.Getenv(k)) }
	var fileVals map[string]string
	if p := get("BINANCE_ENV_FILE"); p != "" {
		abs, err := filepath.Abs(p)
		if err != nil {
			return Config{}, fmt.Errorf("BINANCE_ENV_FILE inválido")
		}
		fileVals, err = envFileValues(abs)
		if err != nil {
			return Config{}, err
		}
	}
	val := func(k string) string {
		if v := get(k); v != "" {
			return v
		}
		return strings.TrimSpace(fileVals[k])
	}

	cfg := Config{
		Env:       strings.ToLower(val("BINANCE_ENV")),
		APIKey:    val("BINANCE_API_KEY"),
		APISecret: val("BINANCE_API_SECRET"),
		ReadOnly:  true,
		DryRun:    true,
	}
	if cfg.Env == "" {
		cfg.Env = "testnet"
	}
	var err error
	if cfg.ReadOnly, err = parseBoolEnv("BINANCE_READ_ONLY", val("BINANCE_READ_ONLY"), true); err != nil {
		return Config{}, err
	}
	if cfg.DryRun, err = parseBoolEnv("BINANCE_DRY_RUN", val("BINANCE_DRY_RUN"), true); err != nil {
		return Config{}, err
	}
	if cfg.MaxOrderUSDT, err = parseFloatEnv("BINANCE_MAX_ORDER_USDT", val("BINANCE_MAX_ORDER_USDT")); err != nil {
		return Config{}, err
	}
	if cfg.DailyLimitUSDT, err = parseFloatEnv("BINANCE_DAILY_LIMIT_USDT", val("BINANCE_DAILY_LIMIT_USDT")); err != nil {
		return Config{}, err
	}
	if raw := val("BINANCE_RECV_WINDOW_MS"); raw != "" {
		n, err := strconv.ParseInt(raw, 10, 64)
		if err != nil || n <= 0 || n > 60000 {
			return Config{}, fmt.Errorf("BINANCE_RECV_WINDOW_MS debe estar entre 1 y 60000")
		}
		cfg.RecvWindowMS = n
	}
	for _, s := range strings.Split(val("BINANCE_ALLOWED_SYMBOLS"), ",") {
		if s = strings.ToUpper(strings.TrimSpace(s)); s != "" {
			cfg.AllowedSymbols = append(cfg.AllowedSymbols, s)
		}
	}
	if base := val("BINANCE_BASE_URL"); base != "" {
		// A custom base could exfiltrate the key to a third party:
		// only Binance-owned HTTPS hosts are accepted from env.
		u, err := url.Parse(base)
		host := strings.ToLower(u.Hostname())
		okHost := host == "binance.com" || strings.HasSuffix(host, ".binance.com") ||
			host == "binance.vision" || strings.HasSuffix(host, ".binance.vision")
		if err != nil || u.Scheme != "https" || !okHost {
			return Config{}, fmt.Errorf("BINANCE_BASE_URL solo acepta hosts HTTPS de Binance")
		}
		cfg.BaseURL = strings.TrimRight(base, "/")
	}
	return cfg, nil
}

// New validates cfg and returns a client. Missing credentials are
// allowed (public endpoints like ping/price still work); signed
// endpoints then fail with a clear, secret-free message.
func New(cfg Config) (*Client, error) {
	if cfg.Env == "" {
		cfg.Env = "testnet"
	}
	switch cfg.Env {
	case "testnet":
		if cfg.BaseURL == "" {
			cfg.BaseURL = TestnetBaseURL
		}
	case "mainnet":
		if cfg.BaseURL == "" {
			cfg.BaseURL = MainnetBaseURL
		}
	default:
		return nil, fmt.Errorf("BINANCE_ENV debe ser testnet o mainnet")
	}
	cfg.BaseURL = strings.TrimRight(cfg.BaseURL, "/")
	if cfg.RecvWindowMS <= 0 {
		cfg.RecvWindowMS = 5000
	}
	if cfg.MaxRetries <= 0 {
		cfg.MaxRetries = 3
	}
	if cfg.RequestTimeout <= 0 {
		cfg.RequestTimeout = 15 * time.Second
	}
	if cfg.HTTPClient == nil {
		cfg.HTTPClient = &http.Client{Timeout: cfg.RequestTimeout}
	}
	if cfg.Now == nil {
		cfg.Now = time.Now
	}
	if cfg.Sleep == nil {
		cfg.Sleep = time.Sleep
	}
	for i, s := range cfg.AllowedSymbols {
		cfg.AllowedSymbols[i] = strings.ToUpper(strings.TrimSpace(s))
	}
	return &Client{cfg: cfg}, nil
}

// FromEnvClient is FromEnv + New.
func FromEnvClient() (*Client, error) {
	cfg, err := FromEnv()
	if err != nil {
		return nil, err
	}
	return New(cfg)
}

// Env reports the active environment ("testnet"/"mainnet").
func (c *Client) Env() string { return c.cfg.Env }

// ReadOnly reports whether trading writes are blocked.
func (c *Client) ReadOnly() bool { return c.cfg.ReadOnly }

// HasCredentials reports whether signed endpoints can be attempted.
// It never exposes the values.
func (c *Client) HasCredentials() bool {
	return c.cfg.APIKey != "" && c.cfg.APISecret != ""
}

// redact strips every secret this client knows (and any signature=
// parameter) from text destined for errors or output.
func (c *Client) redact(s string) string {
	for _, secret := range []string{c.cfg.APISecret, c.cfg.APIKey} {
		if secret != "" {
			s = strings.ReplaceAll(s, secret, "[redactado]")
		}
	}
	for pos := 0; pos < len(s); {
		i := strings.Index(s[pos:], "signature=")
		if i < 0 {
			break
		}
		j := pos + i + len("signature=")
		k := j
		for k < len(s) && !strings.ContainsRune("& \t\n\"'", rune(s[k])) {
			k++
		}
		s = s[:j] + "[redactado]" + s[k:]
		pos = j + len("[redactado]")
	}
	return s
}

var (
	ErrWithdrawBlocked = errors.New("retiros bloqueados en Chase: ese endpoint nunca se llama")
	ErrReadOnly        = errors.New("Binance en solo lectura (BINANCE_READ_ONLY=true): escritura bloqueada")
	ErrDryRun          = errors.New("Binance en dry-run (BINANCE_DRY_RUN=true): usa binance_order_test, no se ejecuta dinero real")
	ErrNoCredentials   = errors.New("faltan BINANCE_API_KEY/BINANCE_API_SECRET en el entorno o archivo 0600")
)

// guard enforces the hard rules before any request leaves.
func (c *Client) guard(method, path string) error {
	p := strings.ToLower(path)
	if strings.Contains(p, "/capital/withdraw") || strings.Contains(p, "withdraw") {
		return ErrWithdrawBlocked
	}
	if c.cfg.ReadOnly {
		switch strings.ToUpper(method) {
		case http.MethodGet, http.MethodHead:
			return nil
		case http.MethodPost:
			if p == "/api/v3/order/test" {
				return nil // validation only, executes nothing
			}
		}
		return ErrReadOnly
	}
	return nil
}

func (c *Client) nowMS() int64 {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.cfg.Now().UnixMilli() + c.offsetMS
}

// SyncTime measures the clock offset against Binance server time
// and stores it so signed timestamps land inside recvWindow.
func (c *Client) SyncTime(ctx context.Context) (offsetMS int64, latency time.Duration, err error) {
	start := c.cfg.Now()
	var out struct {
		ServerTime int64 `json:"serverTime"`
	}
	if err := c.do(ctx, http.MethodGet, "/api/v3/time", nil, false, &out); err != nil {
		return 0, 0, err
	}
	end := c.cfg.Now()
	latency = end.Sub(start)
	mid := start.Add(latency / 2).UnixMilli()
	offsetMS = out.ServerTime - mid
	c.mu.Lock()
	c.offsetMS, c.synced = offsetMS, true
	c.mu.Unlock()
	return offsetMS, latency, nil
}

type apiError struct {
	Code int    `json:"code"`
	Msg  string `json:"msg"`
}

// do performs one request with guardrails, signing, rate-limit
// backoff (429/418, Retry-After honored and capped) and redacted
// errors. Real order POSTs are never retried.
func (c *Client) do(ctx context.Context, method, path string, params url.Values, signed bool, out any) error {
	if err := c.guard(method, path); err != nil {
		return err
	}
	if signed && !c.HasCredentials() {
		return ErrNoCredentials
	}
	if signed {
		c.mu.Lock()
		synced := c.synced
		c.mu.Unlock()
		if !synced {
			// Best effort: a failed sync still tries with local time.
			_, _, _ = c.SyncTime(ctx)
		}
	}
	retryable := method == http.MethodGet || path == "/api/v3/order/test"
	attempts := 1
	if retryable {
		attempts = c.cfg.MaxRetries + 1
	}
	var lastErr error
	for attempt := 0; attempt < attempts; attempt++ {
		status, retryAfter, err := c.doOnce(ctx, method, path, params, signed, out)
		if err == nil {
			return nil
		}
		lastErr = err
		if attempt == attempts-1 {
			break
		}
		if status == http.StatusTooManyRequests || status == 418 {
			wait := retryAfter
			if wait <= 0 {
				wait = time.Duration(1<<attempt) * time.Second
			}
			if status == 418 && wait < 5*time.Second {
				wait = 5 * time.Second
			}
			if wait > 60*time.Second {
				wait = 60 * time.Second
			}
			c.cfg.Sleep(wait)
			continue
		}
		if status >= 500 && status < 600 {
			c.cfg.Sleep(time.Duration(1<<attempt) * 250 * time.Millisecond)
			continue
		}
		break
	}
	return lastErr
}

func (c *Client) doOnce(ctx context.Context, method, path string, params url.Values, signed bool, out any) (int, time.Duration, error) {
	q := url.Values{}
	for k, vs := range params {
		for _, v := range vs {
			q.Add(k, v)
		}
	}
	var body io.Reader
	reqURL := c.cfg.BaseURL + path
	if signed {
		q.Set("recvWindow", strconv.FormatInt(c.cfg.RecvWindowMS, 10))
		q.Set("timestamp", strconv.FormatInt(c.nowMS(), 10))
		// Binance signs the exact encoded payload; signature goes last.
		payload := q.Encode()
		payload += "&signature=" + Sign(payload, c.cfg.APISecret)
		if method == http.MethodGet || method == http.MethodDelete {
			reqURL += "?" + payload
		} else {
			body = strings.NewReader(payload)
		}
	} else if len(q) > 0 {
		reqURL += "?" + q.Encode()
	}
	req, err := http.NewRequestWithContext(ctx, method, reqURL, body)
	if err != nil {
		return 0, 0, errors.New(c.redact(err.Error()))
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	}
	if c.cfg.APIKey != "" {
		req.Header.Set("X-MBX-APIKEY", c.cfg.APIKey)
	}
	resp, err := c.cfg.HTTPClient.Do(req)
	if err != nil {
		return 0, 0, errors.New(c.redact(err.Error()))
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if err != nil {
		return resp.StatusCode, 0, errors.New(c.redact(err.Error()))
	}
	var retryAfter time.Duration
	if h := strings.TrimSpace(resp.Header.Get("Retry-After")); h != "" {
		if secs, err := strconv.Atoi(h); err == nil && secs > 0 {
			retryAfter = time.Duration(secs) * time.Second
		}
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		var ae apiError
		msg := strings.TrimSpace(string(raw))
		if json.Unmarshal(raw, &ae) == nil && ae.Msg != "" {
			msg = fmt.Sprintf("código %d: %s", ae.Code, ae.Msg)
		}
		if len(msg) > 300 {
			msg = msg[:300]
		}
		return resp.StatusCode, retryAfter, fmt.Errorf("Binance HTTP %d: %s", resp.StatusCode, c.redact(msg))
	}
	if out != nil && len(strings.TrimSpace(string(raw))) > 0 {
		if err := json.Unmarshal(raw, out); err != nil {
			return resp.StatusCode, 0, fmt.Errorf("respuesta Binance no interpretable: %s", c.redact(err.Error()))
		}
	}
	return resp.StatusCode, retryAfter, nil
}

// --- Tools (0 tokens, deterministic) ---

// PingResult is binance_ping output.
type PingResult struct {
	Env      string
	Latency  time.Duration
	OffsetMS int64
	ReadOnly bool
	DryRun   bool
	HasCreds bool
}

// Ping checks connectivity, latency and clock offset.
func (c *Client) Ping(ctx context.Context) (PingResult, error) {
	start := c.cfg.Now()
	if err := c.do(ctx, http.MethodGet, "/api/v3/ping", nil, false, nil); err != nil {
		return PingResult{}, err
	}
	offset, _, err := c.SyncTime(ctx)
	if err != nil {
		return PingResult{}, err
	}
	return PingResult{
		Env: c.cfg.Env, Latency: c.cfg.Now().Sub(start), OffsetMS: offset,
		ReadOnly: c.cfg.ReadOnly, DryRun: c.cfg.DryRun, HasCreds: c.HasCredentials(),
	}, nil
}

func validSymbol(s string) bool {
	if len(s) < 5 || len(s) > 20 {
		return false
	}
	for _, r := range s {
		if (r < 'A' || r > 'Z') && (r < '0' || r > '9') {
			return false
		}
	}
	return true
}

func normalizeSymbols(symbols []string) ([]string, error) {
	seen := map[string]bool{}
	var out []string
	for _, s := range symbols {
		s = strings.ToUpper(strings.TrimSpace(s))
		if s == "" {
			continue
		}
		if !validSymbol(s) {
			return nil, fmt.Errorf("símbolo inválido %q (ej. BTCUSDT)", s)
		}
		if !seen[s] {
			seen[s] = true
			out = append(out, s)
		}
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("dime al menos un par, ej. BTCUSDT")
	}
	if len(out) > 20 {
		return nil, fmt.Errorf("máximo 20 pares por consulta")
	}
	return out, nil
}

// Ticker is one 24h ticker line.
type Ticker struct {
	Symbol             string `json:"symbol"`
	LastPrice          string `json:"lastPrice"`
	PriceChangePercent string `json:"priceChangePercent"`
	HighPrice          string `json:"highPrice"`
	LowPrice           string `json:"lowPrice"`
	Volume             string `json:"volume"`
	QuoteVolume        string `json:"quoteVolume"`
}

// Price returns the 24h ticker for one or more symbols.
func (c *Client) Price(ctx context.Context, symbols []string) ([]Ticker, error) {
	syms, err := normalizeSymbols(symbols)
	if err != nil {
		return nil, err
	}
	params := url.Values{}
	if len(syms) == 1 {
		params.Set("symbol", syms[0])
		var t Ticker
		if err := c.do(ctx, http.MethodGet, "/api/v3/ticker/24hr", params, false, &t); err != nil {
			return nil, err
		}
		return []Ticker{t}, nil
	}
	raw, _ := json.Marshal(syms)
	params.Set("symbols", string(raw))
	var ts []Ticker
	if err := c.do(ctx, http.MethodGet, "/api/v3/ticker/24hr", params, false, &ts); err != nil {
		return nil, err
	}
	sort.Slice(ts, func(i, j int) bool { return ts[i].Symbol < ts[j].Symbol })
	return ts, nil
}

// BalanceLine is one nonzero Spot balance with its USDT estimate.
type BalanceLine struct {
	Asset      string
	Free       float64
	Locked     float64
	Total      float64
	EstUSDT    float64
	HasEstUSDT bool
}

// BalanceResult is binance_balance output.
type BalanceResult struct {
	Lines        []BalanceLine
	TotalEstUSDT float64
	Partial      bool // some asset had no USDT price
}

// Balance lists nonzero Spot balances with a USDT estimate.
func (c *Client) Balance(ctx context.Context) (BalanceResult, error) {
	var acct struct {
		Balances []struct {
			Asset  string `json:"asset"`
			Free   string `json:"free"`
			Locked string `json:"locked"`
		} `json:"balances"`
	}
	if err := c.do(ctx, http.MethodGet, "/api/v3/account", nil, true, &acct); err != nil {
		return BalanceResult{}, err
	}
	var res BalanceResult
	var needPrice []string
	for _, b := range acct.Balances {
		free, _ := strconv.ParseFloat(b.Free, 64)
		locked, _ := strconv.ParseFloat(b.Locked, 64)
		if free+locked <= 0 {
			continue
		}
		line := BalanceLine{Asset: b.Asset, Free: free, Locked: locked, Total: free + locked}
		switch b.Asset {
		case "USDT", "USDC", "BUSD", "FDUSD", "TUSD":
			line.EstUSDT, line.HasEstUSDT = line.Total, true
		default:
			needPrice = append(needPrice, b.Asset+"USDT")
		}
		res.Lines = append(res.Lines, line)
	}
	if len(needPrice) > 0 {
		prices := map[string]float64{}
		if tickers, err := c.Price(ctx, needPrice); err == nil {
			for _, t := range tickers {
				if p, err := strconv.ParseFloat(t.LastPrice, 64); err == nil {
					prices[t.Symbol] = p
				}
			}
		}
		for i := range res.Lines {
			if res.Lines[i].HasEstUSDT {
				continue
			}
			if p, ok := prices[res.Lines[i].Asset+"USDT"]; ok {
				res.Lines[i].EstUSDT = res.Lines[i].Total * p
				res.Lines[i].HasEstUSDT = true
			} else {
				res.Partial = true
			}
		}
	}
	sort.Slice(res.Lines, func(i, j int) bool { return res.Lines[i].EstUSDT > res.Lines[j].EstUSDT })
	for _, l := range res.Lines {
		res.TotalEstUSDT += l.EstUSDT
	}
	return res, nil
}

// Order is one Spot order line.
type Order struct {
	Symbol      string `json:"symbol"`
	OrderID     int64  `json:"orderId"`
	Side        string `json:"side"`
	Type        string `json:"type"`
	Status      string `json:"status"`
	Price       string `json:"price"`
	OrigQty     string `json:"origQty"`
	ExecutedQty string `json:"executedQty"`
	Time        int64  `json:"time"`
}

// OrdersResult is binance_orders output.
type OrdersResult struct {
	Open    []Order
	History []Order
}

// Orders returns open orders (all, or one symbol) and, when a
// symbol is given, its recent history too.
func (c *Client) Orders(ctx context.Context, symbol string, limit int) (OrdersResult, error) {
	var res OrdersResult
	params := url.Values{}
	if strings.TrimSpace(symbol) != "" {
		syms, err := normalizeSymbols([]string{symbol})
		if err != nil {
			return res, err
		}
		symbol = syms[0]
		params.Set("symbol", symbol)
	}
	if err := c.do(ctx, http.MethodGet, "/api/v3/openOrders", params, true, &res.Open); err != nil {
		return res, err
	}
	if symbol != "" {
		if limit <= 0 || limit > 100 {
			limit = 10
		}
		hp := url.Values{"symbol": {symbol}, "limit": {strconv.Itoa(limit)}}
		if err := c.do(ctx, http.MethodGet, "/api/v3/allOrders", hp, true, &res.History); err != nil {
			return res, err
		}
	}
	return res, nil
}

// OrderRequest is a Spot order (test or, behind every guardrail,
// real). Quantity/Price stay strings: Binance decimal precision is
// never routed through float formatting.
type OrderRequest struct {
	Symbol      string
	Side        string // BUY|SELL
	Type        string // MARKET|LIMIT
	Quantity    string
	Price       string // LIMIT only
	TimeInForce string // LIMIT only, default GTC
	// ClientOrderID es la clave nativa de idempotencia
	// (newClientOrderId). Vacío = PlaceOrder genera una estable
	// y la asienta en el registro de efectos antes de despachar;
	// el mismo ClientOrderID reintentado no duplica la orden.
	ClientOrderID string
}

func (c *Client) orderParams(r OrderRequest) (url.Values, error) {
	syms, err := normalizeSymbols([]string{r.Symbol})
	if err != nil {
		return nil, err
	}
	side := strings.ToUpper(strings.TrimSpace(r.Side))
	if side != "BUY" && side != "SELL" {
		return nil, fmt.Errorf("lado debe ser BUY o SELL")
	}
	typ := strings.ToUpper(strings.TrimSpace(r.Type))
	if typ == "" {
		typ = "MARKET"
	}
	if typ != "MARKET" && typ != "LIMIT" {
		return nil, fmt.Errorf("tipo debe ser MARKET o LIMIT")
	}
	qty, err := strconv.ParseFloat(strings.TrimSpace(r.Quantity), 64)
	if err != nil || qty <= 0 {
		return nil, fmt.Errorf("cantidad debe ser un número > 0")
	}
	params := url.Values{
		"symbol":   {syms[0]},
		"side":     {side},
		"type":     {typ},
		"quantity": {strings.TrimSpace(r.Quantity)},
	}
	if r.ClientOrderID != "" {
		if !validClientOrderID(r.ClientOrderID) {
			return nil, fmt.Errorf("clientOrderId fuera del charset Binance [a-zA-Z0-9-_]{1,36}")
		}
		params.Set("newClientOrderId", r.ClientOrderID)
	}
	if typ == "LIMIT" {
		price, err := strconv.ParseFloat(strings.TrimSpace(r.Price), 64)
		if err != nil || price <= 0 {
			return nil, fmt.Errorf("orden LIMIT necesita precio > 0")
		}
		tif := strings.ToUpper(strings.TrimSpace(r.TimeInForce))
		if tif == "" {
			tif = "GTC"
		}
		if tif != "GTC" && tif != "IOC" && tif != "FOK" {
			return nil, fmt.Errorf("timeInForce debe ser GTC, IOC o FOK")
		}
		params.Set("price", strings.TrimSpace(r.Price))
		params.Set("timeInForce", tif)
	}
	return params, nil
}

// OrderTest validates an order at /api/v3/order/test. It executes
// nothing and is the only POST allowed in read-only mode.
func (c *Client) OrderTest(ctx context.Context, r OrderRequest) error {
	params, err := c.orderParams(r)
	if err != nil {
		return err
	}
	return c.do(ctx, http.MethodPost, "/api/v3/order/test", params, true, nil)
}

// PlaceOrder is the real-order path, behind every guardrail. It is
// deliberately NOT exposed as a chat tool: Chase chat only offers
// binance_order_test. estimatedUSDT is the caller's valuation used
// for the caps.
func (c *Client) PlaceOrder(ctx context.Context, r OrderRequest, estimatedUSDT float64) (Order, error) {
	var placed Order
	if _, err := c.checkLiveTrading(r.Symbol, estimatedUSDT); err != nil {
		return placed, err
	}
	if r.ClientOrderID == "" {
		r.ClientOrderID = nuevoClientOrderID()
	}
	params, err := c.orderParams(r)
	if err != nil {
		return placed, err
	}
	// Frente B: clave nativa persistida antes de despachar y
	// sonda autoritativa si el desenlace se pierde.
	ficha := efectos.Ficha{
		ID: "binance-orden-" + r.ClientOrderID, Herramienta: "binance.placeOrder",
		Destino: r.Symbol, Resumen: "orden real " + r.Side + " " + r.Symbol,
		ClaveIdempotencia: r.ClientOrderID, ClaveNativa: true,
		ArgsHash:            efectos.HashArgs(r.Symbol, r.Side, r.Type, r.Quantity, r.Price),
		Irreversible:        true,
		TieneSonda:          true,
		VentanaConsistencia: ventanaConsistenciaBinance,
		ManualConfirmado:    true, // guardarraíles del dueño ya verificados
	}
	res, err := conEfectos(ctx, ficha, c.sondaOrden(r.Symbol, r.ClientOrderID, &placed), func() (string, error) {
		if err := c.do(ctx, http.MethodPost, "/api/v3/order", params, true, &placed); err != nil {
			return "", err
		}
		return fmt.Sprintf("orden %d %s", placed.OrderID, placed.Status), nil
	})
	if err != nil {
		return placed, err
	}
	if res.Ejecutado {
		c.recordDailySpend(estimatedUSDT)
	}
	return placed, nil
}
