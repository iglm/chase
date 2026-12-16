// Package broker is Chase's broker-agnostic trading contract: one
// small interface every venue adapter implements, so strategies,
// indicators and risk checks never talk to a specific exchange API.
//
// Safety is enforced in the adapters, never in prompts:
//   - Adapters are read-only by default; real orders and cancels
//     require an explicit opt-in per adapter (Binance: read-only
//     off + dry-run off + caps + symbol allowlist; generic REST:
//     AllowTrading).
//   - Withdrawals are impossible through this contract: there is
//     no withdraw method, and adapters reject any endpoint whose
//     path mentions "withdraw".
//   - Credentials (API keys, bearer tokens) never appear in errors.
//
// Pure Go standard library, 0 model tokens.
package broker

import (
	"context"
	"errors"
	"strings"
	"time"
)

// Candle is one OHLCV bar. Time is the bar open time (UTC).
type Candle struct {
	Time   time.Time `json:"time"`
	Open   float64   `json:"open"`
	High   float64   `json:"high"`
	Low    float64   `json:"low"`
	Close  float64   `json:"close"`
	Volume float64   `json:"volume"`
}

// Ticker is a 24h market summary for one symbol.
type Ticker struct {
	Symbol       string  `json:"symbol"`
	Last         float64 `json:"last"`
	Change24hPct float64 `json:"change_24h_pct"`
	High         float64 `json:"high"`
	Low          float64 `json:"low"`
	Volume       float64 `json:"volume"`
}

// Balance is one asset balance. Adapters may omit zero balances.
type Balance struct {
	Asset  string  `json:"asset"`
	Free   float64 `json:"free"`
	Locked float64 `json:"locked"`
}

// Order is one order as reported by the venue. ID is the venue's
// order identifier as a string (venues disagree on its type).
type Order struct {
	ID          string    `json:"id"`
	Symbol      string    `json:"symbol"`
	Side        string    `json:"side"`   // BUY | SELL
	Type        string    `json:"type"`   // MARKET | LIMIT | ...
	Status      string    `json:"status"` // NEW | FILLED | CANCELED | ...
	Price       float64   `json:"price"`
	Quantity    float64   `json:"quantity"`
	ExecutedQty float64   `json:"executed_qty"`
	Time        time.Time `json:"time"`
}

// OrderRequest is an order to validate (OrderTest) or place
// (PlaceOrder). Price is required for LIMIT and ignored as an
// execution price for MARKET (adapters may use it as the reference
// price for notional/risk estimation). StopLoss/TakeProfit are
// optional protective levels; adapters that cannot honor them must
// refuse the order instead of silently dropping protection.
// ClientID is an optional caller-chosen idempotency id.
type OrderRequest struct {
	Symbol     string  `json:"symbol"`
	Side       string  `json:"side"` // BUY | SELL
	Type       string  `json:"type"` // MARKET (default) | LIMIT
	Quantity   float64 `json:"quantity"`
	Price      float64 `json:"price,omitempty"`
	StopLoss   float64 `json:"stop_loss,omitempty"`
	TakeProfit float64 `json:"take_profit,omitempty"`
	ClientID   string  `json:"client_id,omitempty"`
}

// BrokerAdapter is the contract every venue implements. Read
// methods must work in read-only mode; PlaceOrder and CancelOrder
// must refuse unless trading was explicitly enabled on the
// adapter. OrderTest validates without executing and is allowed
// read-only. There is deliberately no withdraw operation.
type BrokerAdapter interface {
	Name() string
	Ping(ctx context.Context) error
	GetCandles(ctx context.Context, symbol, timeframe string, limit int) ([]Candle, error)
	GetTicker(ctx context.Context, symbol string) (Ticker, error)
	GetBalances(ctx context.Context) ([]Balance, error)
	GetOpenOrders(ctx context.Context, symbol string) ([]Order, error)
	PlaceOrder(ctx context.Context, req OrderRequest) (Order, error)
	CancelOrder(ctx context.Context, symbol, orderID string) error
	OrderTest(ctx context.Context, req OrderRequest) error
}

var (
	// ErrReadOnly is returned by write methods on a read-only adapter.
	ErrReadOnly = errors.New("broker en solo lectura: escritura bloqueada (habilita trading explícitamente)")
	// ErrWithdrawBlocked is returned for any withdraw-flavored endpoint.
	ErrWithdrawBlocked = errors.New("retiros bloqueados en Chase: ese endpoint nunca se llama")
	// ErrInvalidTimeframe is returned for unsupported timeframes.
	ErrInvalidTimeframe = errors.New("timeframe inválido (usa 1m,3m,5m,15m,30m,1h,2h,4h,6h,8h,12h,1d,3d,1w)")
	// ErrInvalidSymbol is returned for symbols that do not normalize.
	ErrInvalidSymbol = errors.New("símbolo inválido (ej. BTCUSDT)")
)

var validTimeframes = map[string]bool{
	"1m": true, "3m": true, "5m": true, "15m": true, "30m": true,
	"1h": true, "2h": true, "4h": true, "6h": true, "8h": true, "12h": true,
	"1d": true, "3d": true, "1w": true,
}

// NormalizeTimeframe returns the canonical timeframe ("1W" ->
// "1w", surrounding spaces trimmed) or "" when it is not
// supported. Case is otherwise significant: "1M" (month) is not
// "1m" (minute) and is rejected, not silently reinterpreted.
func NormalizeTimeframe(tf string) string {
	n := strings.TrimSpace(tf)
	if n == "1W" {
		n = "1w"
	}
	if validTimeframes[n] {
		return n
	}
	return ""
}

// ValidTimeframe reports whether tf is a supported candle
// timeframe: 1m, 3m, 5m, 15m, 30m, 1h, 2h, 4h, 6h, 8h, 12h, 1d,
// 3d, 1w ("1W" is accepted and normalized to "1w").
func ValidTimeframe(tf string) bool {
	return NormalizeTimeframe(tf) != ""
}

// NormalizeSymbol returns the canonical symbol form: uppercase,
// no separators ("btc/usdt", "BTC-USDT", " btc_usdt " ->
// "BTCUSDT"). It returns "" when the input contains anything
// other than letters, digits and separators, or is empty.
func NormalizeSymbol(s string) string {
	var b strings.Builder
	for _, r := range strings.TrimSpace(s) {
		switch {
		case r >= 'a' && r <= 'z':
			b.WriteRune(r - 'a' + 'A')
		case (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9'):
			b.WriteRune(r)
		case r == '/' || r == '-' || r == '_' || r == ' ':
			// separator: dropped
		default:
			return ""
		}
	}
	return b.String()
}

// normalizeOrderRequest validates and canonicalizes the fields
// every adapter needs, so adapters share one definition of a sane
// order. It does not check venue-specific rules (caps, allowlist).
func normalizeOrderRequest(req OrderRequest) (OrderRequest, error) {
	req.Symbol = NormalizeSymbol(req.Symbol)
	if req.Symbol == "" {
		return req, ErrInvalidSymbol
	}
	req.Side = strings.ToUpper(strings.TrimSpace(req.Side))
	if req.Side != "BUY" && req.Side != "SELL" {
		return req, errors.New("lado debe ser BUY o SELL")
	}
	req.Type = strings.ToUpper(strings.TrimSpace(req.Type))
	if req.Type == "" {
		req.Type = "MARKET"
	}
	if req.Quantity <= 0 {
		return req, errors.New("cantidad debe ser un número > 0")
	}
	if req.Type == "LIMIT" && req.Price <= 0 {
		return req, errors.New("orden LIMIT necesita precio > 0")
	}
	if req.StopLoss < 0 || req.TakeProfit < 0 {
		return req, errors.New("stop-loss/take-profit no pueden ser negativos")
	}
	return req, nil
}
