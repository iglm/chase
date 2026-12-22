package binance

import (
	"context"
	"fmt"
	"math"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"github.com/iglm/chase/internal/efectos"
)

// OCO (one-cancels-the-other) orders: POST /api/v3/order/oco places
// a limit leg and a stop leg for the same symbol, side and
// quantity; when one leg fills, Binance cancels the other.
//
// Price rules enforced locally, before any request leaves (Binance
// additionally requires the pair to straddle the last traded price,
// which only the exchange can judge at placement time):
//   - SELL (protecting a long): price > stopPrice, and
//     stopLimitPrice <= stopPrice when given.
//   - BUY (protecting a short / breakout entry): price < stopPrice,
//     and stopLimitPrice >= stopPrice when given.
//
// Binance has no OCO test endpoint: /api/v3/order/test validates
// single orders only, so an OCO can be validated locally
// (ValidateOCORequest) but never "test-placed". PlaceOCO is a real
// order path behind exactly the same guardrails as PlaceOrder:
// read-only off, dry-run explicitly off, per-order and daily USDT
// caps and the symbol allowlist. It is deliberately NOT exposed as
// a chat tool; chat, paper and read-only modes never reach it.

// OCORequest is one OCO order. Quantity and prices stay strings:
// Binance decimal precision is never routed through float
// formatting. Price is the limit leg, StopPrice triggers the stop
// leg, and StopLimitPrice (optional) makes the stop leg a
// stop-limit instead of a stop-market.
type OCORequest struct {
	Symbol string
	Side   string // BUY|SELL
	// Quantity applies to both legs (Binance requires them equal).
	Quantity string
	// Price is the limit-leg price (take-profit side).
	Price string
	// StopPrice triggers the stop leg (stop-loss side).
	StopPrice string
	// StopLimitPrice, when set, is the stop leg's limit price;
	// StopLimitTimeInForce then defaults to GTC when empty.
	StopLimitPrice       string
	StopLimitTimeInForce string // GTC|IOC|FOK, requires StopLimitPrice
	// Optional client ids, Binance charset [a-zA-Z0-9-_]{1,36}.
	ListClientOrderID  string
	LimitClientOrderID string
	StopClientOrderID  string
}

// OCOOrder is one leg reference in an OCO response.
type OCOOrder struct {
	Symbol        string `json:"symbol"`
	OrderID       int64  `json:"orderId"`
	ClientOrderID string `json:"clientOrderId"`
}

// OCOReport is one leg's full order report in an OCO response.
type OCOReport struct {
	Symbol                  string `json:"symbol"`
	OrderID                 int64  `json:"orderId"`
	OrderListID             int64  `json:"orderListId"`
	ClientOrderID           string `json:"clientOrderId"`
	TransactTime            int64  `json:"transactTime"`
	Price                   string `json:"price"`
	OrigQty                 string `json:"origQty"`
	ExecutedQty             string `json:"executedQty"`
	CummulativeQuoteQty     string `json:"cummulativeQuoteQty"`
	Status                  string `json:"status"`
	TimeInForce             string `json:"timeInForce"`
	Type                    string `json:"type"`
	Side                    string `json:"side"`
	StopPrice               string `json:"stopPrice"`
	WorkingTime             int64  `json:"workingTime"`
	SelfTradePreventionMode string `json:"selfTradePreventionMode"`
}

// OCOResult is the mapped POST /api/v3/order/oco response.
type OCOResult struct {
	OrderListID       int64       `json:"orderListId"`
	ContingencyType   string      `json:"contingencyType"`
	ListStatusType    string      `json:"listStatusType"`
	ListOrderStatus   string      `json:"listOrderStatus"`
	ListClientOrderID string      `json:"listClientOrderId"`
	TransactionTime   int64       `json:"transactionTime"`
	Symbol            string      `json:"symbol"`
	Orders            []OCOOrder  `json:"orders"`
	OrderReports      []OCOReport `json:"orderReports"`
}

func parsePositiveDecimal(field, raw string) (float64, error) {
	v, err := strconv.ParseFloat(strings.TrimSpace(raw), 64)
	if err != nil || v <= 0 || math.IsNaN(v) || math.IsInf(v, 0) {
		return 0, fmt.Errorf("OCO: %s debe ser un número > 0", field)
	}
	return v, nil
}

func validClientOrderID(s string) bool {
	if len(s) < 1 || len(s) > 36 {
		return false
	}
	for _, r := range s {
		ok := (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') ||
			(r >= '0' && r <= '9') || r == '-' || r == '_'
		if !ok {
			return false
		}
	}
	return true
}

// ocoParams validates r and builds the exact form parameters for
// POST /api/v3/order/oco. Every invalid combination fails here,
// locally, with a clear message; nothing is sent to Binance.
func ocoParams(r OCORequest) (url.Values, error) {
	syms, err := normalizeSymbols([]string{r.Symbol})
	if err != nil {
		return nil, err
	}
	side := strings.ToUpper(strings.TrimSpace(r.Side))
	if side != "BUY" && side != "SELL" {
		return nil, fmt.Errorf("OCO: lado debe ser BUY o SELL")
	}
	if _, err := parsePositiveDecimal("quantity", r.Quantity); err != nil {
		return nil, err
	}
	price, err := parsePositiveDecimal("price (pata límite)", r.Price)
	if err != nil {
		return nil, err
	}
	stopPrice, err := parsePositiveDecimal("stopPrice (disparo del stop)", r.StopPrice)
	if err != nil {
		return nil, err
	}
	switch side {
	case "SELL":
		if price <= stopPrice {
			return nil, fmt.Errorf("OCO SELL inválida: price (%s) debe ser mayor que stopPrice (%s); la pata límite va arriba y el stop abajo", strings.TrimSpace(r.Price), strings.TrimSpace(r.StopPrice))
		}
	case "BUY":
		if price >= stopPrice {
			return nil, fmt.Errorf("OCO BUY inválida: price (%s) debe ser menor que stopPrice (%s); la pata límite va abajo y el stop arriba", strings.TrimSpace(r.Price), strings.TrimSpace(r.StopPrice))
		}
	}
	params := url.Values{
		"symbol":    {syms[0]},
		"side":      {side},
		"quantity":  {strings.TrimSpace(r.Quantity)},
		"price":     {strings.TrimSpace(r.Price)},
		"stopPrice": {strings.TrimSpace(r.StopPrice)},
	}
	tif := strings.ToUpper(strings.TrimSpace(r.StopLimitTimeInForce))
	if tif != "" && tif != "GTC" && tif != "IOC" && tif != "FOK" {
		return nil, fmt.Errorf("OCO: stopLimitTimeInForce debe ser GTC, IOC o FOK")
	}
	if strings.TrimSpace(r.StopLimitPrice) != "" {
		stopLimit, err := parsePositiveDecimal("stopLimitPrice", r.StopLimitPrice)
		if err != nil {
			return nil, err
		}
		if side == "SELL" && stopLimit > stopPrice {
			return nil, fmt.Errorf("OCO SELL inválida: stopLimitPrice (%s) no puede superar stopPrice (%s)", strings.TrimSpace(r.StopLimitPrice), strings.TrimSpace(r.StopPrice))
		}
		if side == "BUY" && stopLimit < stopPrice {
			return nil, fmt.Errorf("OCO BUY inválida: stopLimitPrice (%s) no puede quedar bajo stopPrice (%s)", strings.TrimSpace(r.StopLimitPrice), strings.TrimSpace(r.StopPrice))
		}
		if tif == "" {
			tif = "GTC"
		}
		params.Set("stopLimitPrice", strings.TrimSpace(r.StopLimitPrice))
		params.Set("stopLimitTimeInForce", tif)
	} else if tif != "" {
		return nil, fmt.Errorf("OCO: stopLimitTimeInForce exige stopLimitPrice (sin él la pata stop es de mercado al dispararse)")
	}
	for name, id := range map[string]string{
		"listClientOrderId":  r.ListClientOrderID,
		"limitClientOrderId": r.LimitClientOrderID,
		"stopClientOrderId":  r.StopClientOrderID,
	} {
		id = strings.TrimSpace(id)
		if id == "" {
			continue
		}
		if !validClientOrderID(id) {
			return nil, fmt.Errorf("OCO: %s debe cumplir [a-zA-Z0-9-_]{1,36}", name)
		}
		params.Set(name, id)
	}
	return params, nil
}

// ValidateOCORequest checks an OCO combination locally without any
// network call. Binance offers no OCO test endpoint, so this local
// check (plus the exchange's own last-price rule at placement) is
// all the pre-validation that exists; it never places anything.
func ValidateOCORequest(r OCORequest) error {
	_, err := ocoParams(r)
	return err
}

// checkLiveTrading enforces every real-order guardrail shared by
// PlaceOrder and PlaceOCO, in a fixed order, before any network
// call: read-only, dry-run, caps configured, symbol allowlist,
// per-order cap and daily cap. It returns the normalized symbol.
func (c *Client) checkLiveTrading(symbol string, estimatedUSDT float64) (string, error) {
	if c.cfg.ReadOnly {
		return "", ErrReadOnly
	}
	if c.cfg.DryRun {
		return "", ErrDryRun
	}
	if c.cfg.MaxOrderUSDT <= 0 || c.cfg.DailyLimitUSDT <= 0 || len(c.cfg.AllowedSymbols) == 0 {
		return "", fmt.Errorf("trading real exige BINANCE_MAX_ORDER_USDT, BINANCE_DAILY_LIMIT_USDT y BINANCE_ALLOWED_SYMBOLS")
	}
	syms, err := normalizeSymbols([]string{symbol})
	if err != nil {
		return "", err
	}
	allowed := false
	for _, s := range c.cfg.AllowedSymbols {
		if s == syms[0] {
			allowed = true
		}
	}
	if !allowed {
		return "", fmt.Errorf("símbolo %s fuera de BINANCE_ALLOWED_SYMBOLS", syms[0])
	}
	if estimatedUSDT <= 0 || math.IsNaN(estimatedUSDT) || math.IsInf(estimatedUSDT, 0) {
		return "", fmt.Errorf("orden real exige valoración estimada en USDT > 0")
	}
	if estimatedUSDT > c.cfg.MaxOrderUSDT {
		return "", fmt.Errorf("orden de %.2f USDT supera BINANCE_MAX_ORDER_USDT=%.2f", estimatedUSDT, c.cfg.MaxOrderUSDT)
	}
	c.mu.Lock()
	day := c.cfg.Now().Format("2006-01-02")
	if c.dayKey != day {
		c.dayKey, c.daySpent = day, 0
	}
	if c.daySpent+estimatedUSDT > c.cfg.DailyLimitUSDT {
		spent := c.daySpent
		c.mu.Unlock()
		return "", fmt.Errorf("orden supera BINANCE_DAILY_LIMIT_USDT=%.2f (hoy van %.2f)", c.cfg.DailyLimitUSDT, spent)
	}
	c.mu.Unlock()
	return syms[0], nil
}

// recordDailySpend books a successfully placed real order against
// the daily cap.
func (c *Client) recordDailySpend(estimatedUSDT float64) {
	c.mu.Lock()
	c.daySpent += estimatedUSDT
	c.mu.Unlock()
}

// PlaceOCO places a real OCO order via signed POST
// /api/v3/order/oco, behind every guardrail (see checkLiveTrading).
// estimatedUSDT is the caller's valuation used for the caps; the
// request is never retried. Withdrawal endpoints stay blocked by
// guard, and read-only/dry-run refuse before any network call.
func (c *Client) PlaceOCO(ctx context.Context, r OCORequest, estimatedUSDT float64) (OCOResult, error) {
	var placed OCOResult
	if _, err := c.checkLiveTrading(r.Symbol, estimatedUSDT); err != nil {
		return placed, err
	}
	if r.ListClientOrderID == "" {
		r.ListClientOrderID = nuevoClientOrderID()
	}
	params, err := ocoParams(r)
	if err != nil {
		return placed, err
	}
	// Frente B: clave nativa de lista persistida antes de
	// despachar y sonda autoritativa si el desenlace se pierde.
	ficha := efectos.Ficha{
		ID: "binance-oco-" + r.ListClientOrderID, Herramienta: "binance.placeOCO",
		Destino: r.Symbol, Resumen: "orden OCO real " + r.Side + " " + r.Symbol,
		ClaveIdempotencia: r.ListClientOrderID, ClaveNativa: true,
		ArgsHash:            efectos.HashArgs(r.Symbol, r.Side, r.Quantity, r.Price, r.StopPrice),
		Irreversible:        true,
		TieneSonda:          true,
		VentanaConsistencia: ventanaConsistenciaBinance,
		ManualConfirmado:    true,
	}
	res, err := conEfectos(ctx, ficha, c.sondaOCO(r.ListClientOrderID, &placed), func() (string, error) {
		if err := c.do(ctx, http.MethodPost, "/api/v3/order/oco", params, true, &placed); err != nil {
			return "", err
		}
		return fmt.Sprintf("lista OCO %d %s", placed.OrderListID, placed.ListOrderStatus), nil
	})
	if err != nil {
		return placed, err
	}
	if res.Ejecutado {
		c.recordDailySpend(estimatedUSDT)
	}
	return placed, nil
}
