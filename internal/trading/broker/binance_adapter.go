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
//   - StopLoss+TakeProfit together (Type LIMIT) place a standalone
//     protective OCO pair via POST /api/v3/order/oco: take-profit
//     is the limit leg, stop-loss triggers a stop-limit leg at the
//     same price. No entry order is placed; Binance Spot cannot
//     attach protection to an entry. Only one of StopLoss/
//     TakeProfit, or MARKET with protection, is refused loudly
//     instead of silently dropping protection.
//   - ClientID is forwarded as listClientOrderId on the OCO path
//     only; plain orders do not send newClientOrderId yet, so do
//     not rely on it for idempotency there.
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
		return binance.OrderRequest{}, errors.New("stop-loss/take-profit van por la ruta OCO del adaptador Binance, no por la orden simple: orden rechazada para no perder la protección")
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

// ErrOCOTestUnsupported is returned by OrderTest for a locally
// valid OCO combination: Binance has no OCO test endpoint
// (/api/v3/order/test covers single orders only), so nothing was
// sent and nothing was validated by the exchange.
var ErrOCOTestUnsupported = errors.New("Binance no ofrece endpoint de prueba para OCO: la combinación es válida localmente pero no se envió nada ni Binance la validó")

// prepareOCO fills Price from TakeProfit (the OCO limit leg) when
// the caller left it empty, so normalizeOrderRequest's LIMIT rule
// sees the leg price. A Price that disagrees with TakeProfit is
// rejected later in toBinanceOCORequest, never silently resolved.
func prepareOCO(req OrderRequest) OrderRequest {
	if (req.StopLoss > 0 || req.TakeProfit > 0) && req.Price == 0 {
		req.Price = req.TakeProfit
	}
	return req
}

// toBinanceOCORequest maps a normalized OrderRequest with
// protection onto a Binance OCO pair. Semantics are explicit and
// fail-loud: the order placed IS the protective pair (limit leg =
// TakeProfit, stop leg triggered at StopLoss as a stop-limit at
// StopLoss, GTC); no entry order is placed, because Binance Spot
// cannot attach SL/TP to an entry.
func (a *BinanceAdapter) toBinanceOCORequest(req OrderRequest) (binance.OCORequest, error) {
	if req.StopLoss <= 0 || req.TakeProfit <= 0 {
		return binance.OCORequest{}, errors.New("OCO en Binance exige stop-loss y take-profit juntos (las dos patas): con uno solo la orden se rechaza para no perder la protección")
	}
	if req.Type != "LIMIT" {
		return binance.OCORequest{}, fmt.Errorf("OCO en Binance es una pareja protectora LIMIT independiente, no una entrada %s con protección adjunta: usa Type LIMIT con take-profit como pata límite y stop-loss como disparo, y coloca la entrada aparte", req.Type)
	}
	if req.Price > 0 && req.Price != req.TakeProfit {
		return binance.OCORequest{}, fmt.Errorf("precio ambiguo para OCO: Price (%s) no coincide con take-profit (%s), que es la pata límite; deja Price vacío o igual al take-profit", formatDecimal(req.Price), formatDecimal(req.TakeProfit))
	}
	return binance.OCORequest{
		Symbol:               req.Symbol,
		Side:                 req.Side,
		Quantity:             formatDecimal(req.Quantity),
		Price:                formatDecimal(req.TakeProfit),
		StopPrice:            formatDecimal(req.StopLoss),
		StopLimitPrice:       formatDecimal(req.StopLoss),
		StopLimitTimeInForce: "GTC",
		ListClientOrderID:    req.ClientID,
	}, nil
}

// PlaceOCO places the protective OCO pair for req (see
// toBinanceOCORequest for semantics) through the guarded client:
// read-only/dry-run refuse before any network call, and caps plus
// the symbol allowlist apply exactly as for a plain order. The
// returned Order carries the orderListId as ID and Type "OCO".
func (a *BinanceAdapter) PlaceOCO(ctx context.Context, req OrderRequest) (Order, error) {
	req, err := normalizeOrderRequest(prepareOCO(req))
	if err != nil {
		return Order{}, err
	}
	oreq, err := a.toBinanceOCORequest(req)
	if err != nil {
		return Order{}, err
	}
	// Conservative notional for the caps: the dearer leg.
	leg := req.TakeProfit
	if req.StopLoss > leg {
		leg = req.StopLoss
	}
	placed, err := a.client.PlaceOCO(ctx, oreq, req.Quantity*leg)
	if err != nil {
		return Order{}, err
	}
	out := Order{
		ID: strconv.FormatInt(placed.OrderListID, 10), Symbol: placed.Symbol,
		Side: req.Side, Type: "OCO", Status: placed.ListOrderStatus,
		Price: req.TakeProfit, Quantity: req.Quantity,
	}
	if out.Symbol == "" {
		out.Symbol = req.Symbol
	}
	if out.Status == "" {
		out.Status = placed.ListStatusType
	}
	if placed.TransactionTime > 0 {
		out.Time = time.UnixMilli(placed.TransactionTime).UTC()
	}
	return out, nil
}

// PlaceOrder estimates the notional (quantity x price; for MARKET
// without a reference price it consults the ticker) and delegates
// to the guarded client, which enforces caps and the allowlist.
// A request carrying StopLoss/TakeProfit goes down the OCO path
// (PlaceOCO) instead of placing a plain order.
func (a *BinanceAdapter) PlaceOrder(ctx context.Context, req OrderRequest) (Order, error) {
	if req.StopLoss > 0 || req.TakeProfit > 0 {
		return a.PlaceOCO(ctx, req)
	}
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
// nothing and is allowed in read-only mode. For an OCO request
// Binance has no test endpoint, so the combination is validated
// locally only and ErrOCOTestUnsupported is returned; an invalid
// combination returns its validation error instead.
func (a *BinanceAdapter) OrderTest(ctx context.Context, req OrderRequest) error {
	if req.StopLoss > 0 || req.TakeProfit > 0 {
		req, err := normalizeOrderRequest(prepareOCO(req))
		if err != nil {
			return err
		}
		oreq, err := a.toBinanceOCORequest(req)
		if err != nil {
			return err
		}
		if err := binance.ValidateOCORequest(oreq); err != nil {
			return err
		}
		return ErrOCOTestUnsupported
	}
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
