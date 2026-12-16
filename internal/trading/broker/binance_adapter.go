package broker

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"time"

	"github.com/iglm/chase/internal/binance"
)

// BinanceAdapter wraps *binance.Client behind BrokerAdapter. All
// Binance guardrails stay in force underneath: read-only/dry-run
// defaults, per-order and daily USDT caps, symbol allowlist and
// unconditionally blocked withdrawals.
//
// Notes on mapping:
//   - GetBalances returns nonzero balances only (client behavior).
//   - StopLoss/TakeProfit are refused: the Spot client has no OCO
//     path yet, and silently dropping protection would be worse
//     than failing loudly.
//   - ClientID is not forwarded (the client does not send
//     newClientOrderId yet); do not rely on it for idempotency
//     against Binance.
type BinanceAdapter struct {
	client *binance.Client
}

var _ BrokerAdapter = (*BinanceAdapter)(nil)

// NewBinanceAdapter wraps an existing Binance client.
func NewBinanceAdapter(client *binance.Client) (*BinanceAdapter, error) {
	if client == nil {
		return nil, errors.New("BinanceAdapter necesita un *binance.Client")
	}
	return &BinanceAdapter{client: client}, nil
}

// Name identifies the venue and environment, e.g. "binance-testnet".
func (a *BinanceAdapter) Name() string { return "binance-" + a.client.Env() }

// Ping checks connectivity and clock offset.
func (a *BinanceAdapter) Ping(ctx context.Context) error {
	_, err := a.client.Ping(ctx)
	return err
}

// GetCandles returns OHLCV bars from /api/v3/klines.
func (a *BinanceAdapter) GetCandles(ctx context.Context, symbol, timeframe string, limit int) ([]Candle, error) {
	tf := NormalizeTimeframe(timeframe)
	if tf == "" {
		return nil, ErrInvalidTimeframe
	}
	sym := NormalizeSymbol(symbol)
	if sym == "" {
		return nil, ErrInvalidSymbol
	}
	klines, err := a.client.Klines(ctx, sym, tf, limit)
	if err != nil {
		return nil, err
	}
	out := make([]Candle, 0, len(klines))
	for _, k := range klines {
		out = append(out, Candle{
			Time: k.OpenTime, Open: k.Open, High: k.High,
			Low: k.Low, Close: k.Close, Volume: k.Volume,
		})
	}
	return out, nil
}

func parseBinanceFloat(field, s string) (float64, error) {
	v, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return 0, fmt.Errorf("Binance devolvió %s no numérico %q", field, s)
	}
	return v, nil
}

// GetTicker returns the 24h ticker for one symbol.
func (a *BinanceAdapter) GetTicker(ctx context.Context, symbol string) (Ticker, error) {
	sym := NormalizeSymbol(symbol)
	if sym == "" {
		return Ticker{}, ErrInvalidSymbol
	}
	tickers, err := a.client.Price(ctx, []string{sym})
	if err != nil {
		return Ticker{}, err
	}
	if len(tickers) == 0 {
		return Ticker{}, fmt.Errorf("Binance no devolvió ticker para %s", sym)
	}
	t := tickers[0]
	out := Ticker{Symbol: t.Symbol}
	if out.Last, err = parseBinanceFloat("lastPrice", t.LastPrice); err != nil {
		return Ticker{}, err
	}
	if out.Change24hPct, err = parseBinanceFloat("priceChangePercent", t.PriceChangePercent); err != nil {
		return Ticker{}, err
	}
	if out.High, err = parseBinanceFloat("highPrice", t.HighPrice); err != nil {
		return Ticker{}, err
	}
	if out.Low, err = parseBinanceFloat("lowPrice", t.LowPrice); err != nil {
		return Ticker{}, err
	}
	if out.Volume, err = parseBinanceFloat("volume", t.Volume); err != nil {
		return Ticker{}, err
	}
	return out, nil
}

// GetBalances returns nonzero Spot balances.
func (a *BinanceAdapter) GetBalances(ctx context.Context) ([]Balance, error) {
	res, err := a.client.Balance(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]Balance, 0, len(res.Lines))
	for _, l := range res.Lines {
		out = append(out, Balance{Asset: l.Asset, Free: l.Free, Locked: l.Locked})
	}
	return out, nil
}

func orderFromBinance(o binance.Order) (Order, error) {
	out := Order{
		ID: strconv.FormatInt(o.OrderID, 10), Symbol: o.Symbol,
		Side: o.Side, Type: o.Type, Status: o.Status,
	}
	var err error
	if out.Price, err = parseBinanceFloat("price", o.Price); err != nil {
		return Order{}, err
	}
	if out.Quantity, err = parseBinanceFloat("origQty", o.OrigQty); err != nil {
		return Order{}, err
	}
	if out.ExecutedQty, err = parseBinanceFloat("executedQty", o.ExecutedQty); err != nil {
		return Order{}, err
	}
	if o.Time > 0 {
		out.Time = time.UnixMilli(o.Time).UTC()
	}
	return out, nil
}

// GetOpenOrders returns open orders, for one symbol or (empty
// symbol) for the whole account.
func (a *BinanceAdapter) GetOpenOrders(ctx context.Context, symbol string) ([]Order, error) {
	sym := ""
	if symbol != "" {
		if sym = NormalizeSymbol(symbol); sym == "" {
			return nil, ErrInvalidSymbol
		}
	}
	res, err := a.client.Orders(ctx, sym, 0)
	if err != nil {
		return nil, err
	}
	out := make([]Order, 0, len(res.Open))
	for _, o := range res.Open {
		converted, err := orderFromBinance(o)
		if err != nil {
			return nil, err
		}
		out = append(out, converted)
	}
	return out, nil
}

// formatDecimal renders a float as a plain decimal string for
// Binance, without exponent notation.
func formatDecimal(v float64) string {
	return strconv.FormatFloat(v, 'f', -1, 64)
}

func (a *BinanceAdapter) toBinanceRequest(req OrderRequest) (binance.OrderRequest, error) {
	if req.StopLoss > 0 || req.TakeProfit > 0 {
		return binance.OrderRequest{}, errors.New("stop-loss/take-profit no soportados por el adaptador Binance Spot (sin OCO): orden rechazada para no perder la protección")
	}
	if req.Type != "MARKET" && req.Type != "LIMIT" {
		return binance.OrderRequest{}, fmt.Errorf("tipo debe ser MARKET o LIMIT, no %q", req.Type)
	}
	out := binance.OrderRequest{
		Symbol: req.Symbol, Side: req.Side, Type: req.Type,
		Quantity: formatDecimal(req.Quantity),
	}
	if req.Type == "LIMIT" {
		out.Price = formatDecimal(req.Price)
	}
	return out, nil
}

// PlaceOrder estimates the notional (quantity x price; for MARKET
// without a reference price it consults the ticker) and delegates
// to the guarded client, which enforces caps and the allowlist.
func (a *BinanceAdapter) PlaceOrder(ctx context.Context, req OrderRequest) (Order, error) {
	req, err := normalizeOrderRequest(req)
	if err != nil {
		return Order{}, err
	}
	breq, err := a.toBinanceRequest(req)
	if err != nil {
		return Order{}, err
	}
	price := req.Price
	if price <= 0 {
		ticker, err := a.GetTicker(ctx, req.Symbol)
		if err != nil {
			return Order{}, fmt.Errorf("sin precio de referencia para valorar la orden: %w", err)
		}
		price = ticker.Last
	}
	if price <= 0 {
		return Order{}, errors.New("precio de referencia no positivo: orden no valorable")
	}
	placed, err := a.client.PlaceOrder(ctx, breq, req.Quantity*price)
	if err != nil {
		return Order{}, err
	}
	return orderFromBinance(placed)
}

// CancelOrder delegates to the guarded client (read-only off,
// dry-run off, symbol allowlist; withdrawals impossible).
func (a *BinanceAdapter) CancelOrder(ctx context.Context, symbol, orderID string) error {
	sym := NormalizeSymbol(symbol)
	if sym == "" {
		return ErrInvalidSymbol
	}
	return a.client.CancelOrder(ctx, sym, orderID)
}

// OrderTest validates the order at /api/v3/order/test. It executes
// nothing and is allowed in read-only mode.
func (a *BinanceAdapter) OrderTest(ctx context.Context, req OrderRequest) error {
	req, err := normalizeOrderRequest(req)
	if err != nil {
		return err
	}
	breq, err := a.toBinanceRequest(req)
	if err != nil {
		return err
	}
	return a.client.OrderTest(ctx, breq)
}
