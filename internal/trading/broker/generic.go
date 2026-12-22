package broker

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/iglm/chase/internal/efectos"
)

// GenericRESTAdapter talks to any venue (or local bridge) that
// implements this JSON contract under Config.BaseURL:
//
//	GET    /ping                          -> 200 (body ignored)
//	GET    /candles?symbol&tf&limit       -> []Candle
//	GET    /ticker?symbol                 -> Ticker
//	GET    /balances                      -> []Balance
//	GET    /orders/open?symbol            -> []Order (symbol optional)
//	POST   /orders                        -> Order   (body: OrderRequest)
//	DELETE /orders/{id}?symbol            -> 200 (body ignored)
//	POST   /orders/test                   -> 200 (body: OrderRequest)
//
// JSON field names are the lowercase tags on Candle/Ticker/
// Balance/Order/OrderRequest. When Config.Token is set it is sent
// as "Authorization: Bearer <token>" and is redacted from every
// error, even if the server echoes it back.
//
// Safety: the adapter is read-only unless Config.AllowTrading is
// true AND Config.ReadOnly is false — a zero Config can never
// place or cancel orders. OrderTest (validation only) is allowed
// read-only. A BaseURL whose path mentions "withdraw" is rejected
// at construction, and no request path built here can either:
// withdrawals are impossible through this adapter.
type GenericRESTAdapter struct {
	cfg      Config
	readOnly bool
}

var _ BrokerAdapter = (*GenericRESTAdapter)(nil)

// Config configures a GenericRESTAdapter. Token is a secret: it is
// never printed or included in errors.
type Config struct {
	Name         string // adapter name; default "generic-rest"
	BaseURL      string // e.g. "https://venue.example/api"
	Token        string // optional bearer token
	ReadOnly     bool   // force read-only even if AllowTrading
	AllowTrading bool   // must be true (and ReadOnly false) to write
	HTTPClient   *http.Client
	Sleep        func(time.Duration) // injectable backoff sleep (tests)
}

// NewGenericREST validates cfg and returns the adapter. It forces
// read-only mode unless cfg.AllowTrading is explicitly true.
func NewGenericREST(cfg Config) (*GenericRESTAdapter, error) {
	base := strings.TrimRight(strings.TrimSpace(cfg.BaseURL), "/")
	if base == "" {
		return nil, errors.New("GenericREST necesita BaseURL")
	}
	u, err := url.Parse(base)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return nil, fmt.Errorf("BaseURL inválida %q (espera http(s)://host[/ruta])", cfg.BaseURL)
	}
	if u.User != nil {
		return nil, errors.New("BaseURL no debe llevar credenciales en la URL: usa Token")
	}
	if strings.Contains(strings.ToLower(u.Path), "withdraw") {
		return nil, ErrWithdrawBlocked
	}
	cfg.BaseURL = base
	if cfg.Name == "" {
		cfg.Name = "generic-rest"
	}
	if cfg.HTTPClient == nil {
		cfg.HTTPClient = &http.Client{Timeout: 15 * time.Second}
	}
	if cfg.Sleep == nil {
		cfg.Sleep = time.Sleep
	}
	return &GenericRESTAdapter{cfg: cfg, readOnly: cfg.ReadOnly || !cfg.AllowTrading}, nil
}

// Name returns the configured adapter name.
func (a *GenericRESTAdapter) Name() string { return a.cfg.Name }

// ReadOnly reports whether writes are blocked on this adapter.
func (a *GenericRESTAdapter) ReadOnly() bool { return a.readOnly }

// redact strips the bearer token (and any "Bearer ..." echo) from
// text destined for errors.
func (a *GenericRESTAdapter) redact(s string) string {
	if a.cfg.Token != "" {
		s = strings.ReplaceAll(s, a.cfg.Token, "[redactado]")
	}
	for pos := 0; pos < len(s); {
		i := strings.Index(strings.ToLower(s[pos:]), "bearer ")
		if i < 0 {
			break
		}
		j := pos + i + len("bearer ")
		k := j
		for k < len(s) && !strings.ContainsRune(" \t\n\"'", rune(s[k])) {
			k++
		}
		s = s[:j] + "[redactado]" + s[k:]
		pos = j + len("[redactado]")
	}
	return s
}

// do performs one contract request with simple rate-limit backoff:
// on HTTP 429/418 it honors Retry-After capped at 2s and retries
// at most twice. Real order placement (POST /orders) is never
// retried — a duplicate order is worse than an error.
func (a *GenericRESTAdapter) do(ctx context.Context, method, path string, query url.Values, body, out any) error {
	if strings.Contains(strings.ToLower(path), "withdraw") {
		return ErrWithdrawBlocked
	}
	var payload []byte
	if body != nil {
		var err error
		if payload, err = json.Marshal(body); err != nil {
			return err
		}
	}
	retryable := method == http.MethodGet || method == http.MethodDelete || path == "/orders/test"
	attempts := 1
	if retryable {
		attempts = 3 // initial + max 2 retries
	}
	var lastErr error
	for attempt := 0; attempt < attempts; attempt++ {
		status, retryAfter, err := a.doOnce(ctx, method, path, query, payload, out)
		if err == nil {
			return nil
		}
		lastErr = err
		if attempt == attempts-1 || (status != http.StatusTooManyRequests && status != 418) {
			break
		}
		wait := retryAfter
		if wait <= 0 {
			wait = time.Duration(1<<attempt) * 250 * time.Millisecond
		}
		if wait > 2*time.Second {
			wait = 2 * time.Second
		}
		a.cfg.Sleep(wait)
	}
	return lastErr
}

func (a *GenericRESTAdapter) doOnce(ctx context.Context, method, path string, query url.Values, payload []byte, out any) (int, time.Duration, error) {
	reqURL := a.cfg.BaseURL + path
	if len(query) > 0 {
		reqURL += "?" + query.Encode()
	}
	var body io.Reader
	if payload != nil {
		body = bytes.NewReader(payload)
	}
	req, err := http.NewRequestWithContext(ctx, method, reqURL, body)
	if err != nil {
		return 0, 0, errors.New(a.redact(err.Error()))
	}
	if payload != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	req.Header.Set("Accept", "application/json")
	if a.cfg.Token != "" {
		req.Header.Set("Authorization", "Bearer "+a.cfg.Token)
	}
	resp, err := a.cfg.HTTPClient.Do(req)
	if err != nil {
		return 0, 0, errors.New(a.redact(err.Error()))
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if err != nil {
		return resp.StatusCode, 0, errors.New(a.redact(err.Error()))
	}
	var retryAfter time.Duration
	if h := strings.TrimSpace(resp.Header.Get("Retry-After")); h != "" {
		if secs, err := strconv.Atoi(h); err == nil && secs > 0 {
			retryAfter = time.Duration(secs) * time.Second
		}
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		msg := strings.TrimSpace(string(raw))
		if len(msg) > 300 {
			msg = msg[:300]
		}
		return resp.StatusCode, retryAfter, fmt.Errorf("%s HTTP %d: %s", a.cfg.Name, resp.StatusCode, a.redact(msg))
	}
	if out != nil && len(bytes.TrimSpace(raw)) > 0 {
		if err := json.Unmarshal(raw, out); err != nil {
			return resp.StatusCode, 0, fmt.Errorf("respuesta %s no interpretable: %s", a.cfg.Name, a.redact(err.Error()))
		}
	}
	return resp.StatusCode, retryAfter, nil
}

// Ping checks GET /ping.
func (a *GenericRESTAdapter) Ping(ctx context.Context) error {
	return a.do(ctx, http.MethodGet, "/ping", nil, nil, nil)
}

// GetCandles fetches GET /candles?symbol&tf&limit.
func (a *GenericRESTAdapter) GetCandles(ctx context.Context, symbol, timeframe string, limit int) ([]Candle, error) {
	tf := NormalizeTimeframe(timeframe)
	if tf == "" {
		return nil, ErrInvalidTimeframe
	}
	sym := NormalizeSymbol(symbol)
	if sym == "" {
		return nil, ErrInvalidSymbol
	}
	if limit <= 0 {
		limit = 100
	}
	q := url.Values{
		"symbol": {sym},
		"tf":     {tf},
		"limit":  {strconv.Itoa(limit)},
	}
	var out []Candle
	if err := a.do(ctx, http.MethodGet, "/candles", q, nil, &out); err != nil {
		return nil, err
	}
	return out, nil
}

// GetTicker fetches GET /ticker?symbol.
func (a *GenericRESTAdapter) GetTicker(ctx context.Context, symbol string) (Ticker, error) {
	sym := NormalizeSymbol(symbol)
	if sym == "" {
		return Ticker{}, ErrInvalidSymbol
	}
	var out Ticker
	err := a.do(ctx, http.MethodGet, "/ticker", url.Values{"symbol": {sym}}, nil, &out)
	return out, err
}

// GetBalances fetches GET /balances.
func (a *GenericRESTAdapter) GetBalances(ctx context.Context) ([]Balance, error) {
	var out []Balance
	if err := a.do(ctx, http.MethodGet, "/balances", nil, nil, &out); err != nil {
		return nil, err
	}
	return out, nil
}

// GetOpenOrders fetches GET /orders/open?symbol (symbol optional).
func (a *GenericRESTAdapter) GetOpenOrders(ctx context.Context, symbol string) ([]Order, error) {
	q := url.Values{}
	if symbol != "" {
		sym := NormalizeSymbol(symbol)
		if sym == "" {
			return nil, ErrInvalidSymbol
		}
		q.Set("symbol", sym)
	}
	var out []Order
	if err := a.do(ctx, http.MethodGet, "/orders/open", q, nil, &out); err != nil {
		return nil, err
	}
	return out, nil
}

// PlaceOrder posts to /orders. Blocked unless trading was
// explicitly enabled (AllowTrading && !ReadOnly).
func (a *GenericRESTAdapter) PlaceOrder(ctx context.Context, req OrderRequest) (Order, error) {
	if a.readOnly {
		return Order{}, ErrReadOnly
	}
	req, err := normalizeOrderRequest(req)
	if err != nil {
		return Order{}, err
	}
	var out Order
	// Frente B: orden real por el registro durable; sin sonda
	// conocida del venue genérico, lo ambiguo va a cuarentena
	// manual y nadie reintenta a ciegas. ClientID es la
	// identidad estable del paso si el llamador lo trae.
	pasoID := efectos.NuevoID("broker-orden")
	if req.ClientID != "" {
		pasoID = "broker-orden-" + efectos.HashArgs(req.ClientID)[:16]
	}
	_, err = efectos.EjecutarExterno(ctx, efectos.Ficha{
		ID: pasoID, Herramienta: "broker.placeOrder", Destino: a.Name(),
		Resumen:          "orden real " + req.Side + " " + req.Symbol,
		ArgsHash:         efectos.HashArgs(req.Symbol, req.Side, req.Type, fmt.Sprint(req.Quantity, req.Price)),
		Irreversible:     true,
		ManualConfirmado: true, // trading habilitado explícitamente
	}, func(ctx context.Context, _ string) (string, error) {
		if err := a.do(ctx, http.MethodPost, "/orders", nil, req, &out); err != nil {
			return "", err
		}
		return "orden " + out.ID + " " + out.Status, nil
	})
	if err != nil {
		return Order{}, err
	}
	return out, nil
}

// CancelOrder deletes /orders/{id}?symbol. Blocked read-only.
func (a *GenericRESTAdapter) CancelOrder(ctx context.Context, symbol, orderID string) error {
	if a.readOnly {
		return ErrReadOnly
	}
	sym := NormalizeSymbol(symbol)
	if sym == "" {
		return ErrInvalidSymbol
	}
	id := strings.TrimSpace(orderID)
	if id == "" {
		return errors.New("orderID vacío")
	}
	path := "/orders/" + url.PathEscape(id)
	_, err := efectos.EjecutarExterno(ctx, efectos.Ficha{
		ID:          "broker-cancel-" + efectos.HashArgs(a.Name(), sym, id)[:16],
		Herramienta: "broker.cancelOrder", Destino: a.Name(),
		Resumen:          "cancelar orden " + id + " " + sym,
		ArgsHash:         efectos.HashArgs(sym, id),
		Irreversible:     true,
		ManualConfirmado: true,
	}, func(ctx context.Context, _ string) (string, error) {
		if err := a.do(ctx, http.MethodDelete, path, url.Values{"symbol": {sym}}, nil, nil); err != nil {
			return "", err
		}
		return "orden cancelada", nil
	})
	return err
}

// OrderTest posts to /orders/test: validation only, allowed
// read-only.
func (a *GenericRESTAdapter) OrderTest(ctx context.Context, req OrderRequest) error {
	req, err := normalizeOrderRequest(req)
	if err != nil {
		return err
	}
	return a.do(ctx, http.MethodPost, "/orders/test", nil, req, nil)
}
