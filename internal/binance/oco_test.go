package binance

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"
)

const ocoResponse = `{"orderListId":12345,"contingencyType":"OCO","listStatusType":"EXEC_STARTED","listOrderStatus":"EXECUTING","listClientOrderId":"lista-1","transactionTime":1700000000000,"symbol":"BTCUSDT","orders":[{"symbol":"BTCUSDT","orderId":111,"clientOrderId":"limite-1"},{"symbol":"BTCUSDT","orderId":112,"clientOrderId":"stop-1"}],"orderReports":[{"symbol":"BTCUSDT","orderId":111,"orderListId":12345,"clientOrderId":"limite-1","transactTime":1700000000000,"price":"110000","origQty":"0.001","executedQty":"0","cummulativeQuoteQty":"0","status":"NEW","timeInForce":"GTC","type":"LIMIT_MAKER","side":"SELL","stopPrice":"0"},{"symbol":"BTCUSDT","orderId":112,"orderListId":12345,"clientOrderId":"stop-1","transactTime":1700000000000,"price":"90000","origQty":"0.001","executedQty":"0","cummulativeQuoteQty":"0","status":"NEW","timeInForce":"GTC","type":"STOP_LOSS_LIMIT","side":"SELL","stopPrice":"90000"}]}`

func liveOCOConfig(cfg *Config) {
	cfg.ReadOnly, cfg.DryRun = false, false
	cfg.MaxOrderUSDT, cfg.DailyLimitUSDT = 500, 800
	cfg.AllowedSymbols = []string{"BTCUSDT"}
}

func TestPlaceOCOSELLParamsSignatureAndMapping(t *testing.T) {
	var form url.Values
	var rawBody string
	c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/v3/time":
			fmt.Fprintf(w, `{"serverTime":%d}`, time.Now().UnixMilli())
		case "/api/v3/order/oco":
			if r.Method != http.MethodPost {
				t.Errorf("método OCO = %s", r.Method)
			}
			if r.Header.Get("X-MBX-APIKEY") != testKey {
				t.Errorf("falta X-MBX-APIKEY")
			}
			body, _ := io.ReadAll(r.Body)
			rawBody = string(body)
			form, _ = url.ParseQuery(rawBody)
			fmt.Fprint(w, ocoResponse)
		default:
			http.NotFound(w, r)
		}
	}, liveOCOConfig)
	res, err := c.PlaceOCO(context.Background(), OCORequest{
		Symbol: "btcusdt", Side: "sell", Quantity: "0.001",
		Price: "110000", StopPrice: "90000", StopLimitPrice: "89500",
		ListClientOrderID: "lista-1", LimitClientOrderID: "limite-1", StopClientOrderID: "stop-1",
	}, 110)
	if err != nil {
		t.Fatal(err)
	}
	// Signature must cover the exact payload without signature=.
	payload, sig, ok := strings.Cut(rawBody, "&signature=")
	if !ok || Sign(payload, testSecret) != sig {
		t.Fatalf("firma OCO inválida: %s", rawBody)
	}
	want := map[string]string{
		"symbol": "BTCUSDT", "side": "SELL", "quantity": "0.001",
		"price": "110000", "stopPrice": "90000", "stopLimitPrice": "89500",
		"stopLimitTimeInForce": "GTC", // defaulted when stopLimitPrice given
		"listClientOrderId":    "lista-1", "limitClientOrderId": "limite-1",
		"stopClientOrderId": "stop-1",
	}
	for k, v := range want {
		if form.Get(k) != v {
			t.Errorf("param %s = %q, quiero %q (form %v)", k, form.Get(k), v, form)
		}
	}
	if form.Get("timestamp") == "" || form.Get("recvWindow") == "" {
		t.Errorf("faltan timestamp/recvWindow: %v", form)
	}
	if res.OrderListID != 12345 || res.ContingencyType != "OCO" ||
		res.ListOrderStatus != "EXECUTING" || res.ListStatusType != "EXEC_STARTED" ||
		res.Symbol != "BTCUSDT" || res.TransactionTime != 1700000000000 {
		t.Fatalf("mapeo OCO: %+v", res)
	}
	if len(res.Orders) != 2 || res.Orders[0].OrderID != 111 || res.Orders[1].OrderID != 112 ||
		res.Orders[1].ClientOrderID != "stop-1" {
		t.Fatalf("orders OCO: %+v", res.Orders)
	}
	if len(res.OrderReports) != 2 || res.OrderReports[0].Type != "LIMIT_MAKER" ||
		res.OrderReports[1].Type != "STOP_LOSS_LIMIT" || res.OrderReports[1].StopPrice != "90000" ||
		res.OrderReports[1].OrderListID != 12345 {
		t.Fatalf("orderReports OCO: %+v", res.OrderReports)
	}
}

func TestPlaceOCOBUYValid(t *testing.T) {
	var form url.Values
	c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/v3/time":
			fmt.Fprintf(w, `{"serverTime":%d}`, time.Now().UnixMilli())
		case "/api/v3/order/oco":
			body, _ := io.ReadAll(r.Body)
			form, _ = url.ParseQuery(string(body))
			fmt.Fprint(w, ocoResponse)
		default:
			http.NotFound(w, r)
		}
	}, liveOCOConfig)
	// BUY OCO: limit leg below, stop above, stop-limit above stop.
	_, err := c.PlaceOCO(context.Background(), OCORequest{
		Symbol: "BTCUSDT", Side: "BUY", Quantity: "0.001",
		Price: "90000", StopPrice: "110000", StopLimitPrice: "110500",
		StopLimitTimeInForce: "IOC",
	}, 110)
	if err != nil {
		t.Fatal(err)
	}
	if form.Get("side") != "BUY" || form.Get("price") != "90000" ||
		form.Get("stopPrice") != "110000" || form.Get("stopLimitPrice") != "110500" ||
		form.Get("stopLimitTimeInForce") != "IOC" {
		t.Fatalf("form BUY OCO: %v", form)
	}
	// Stop-market leg (no stopLimitPrice) is also valid.
	if err := ValidateOCORequest(OCORequest{
		Symbol: "BTCUSDT", Side: "SELL", Quantity: "0.001",
		Price: "110000", StopPrice: "90000",
	}); err != nil {
		t.Fatal(err)
	}
}

func TestOCOValidationErrorsNoNetwork(t *testing.T) {
	calls := 0
	c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		calls++
		fmt.Fprint(w, ocoResponse)
	}, liveOCOConfig)
	base := OCORequest{
		Symbol: "BTCUSDT", Side: "SELL", Quantity: "0.001",
		Price: "110000", StopPrice: "90000", StopLimitPrice: "89500",
	}
	cases := map[string]func(*OCORequest){
		"símbolo inválido":    func(r *OCORequest) { r.Symbol = "BTC USDT!" },
		"lado inválido":       func(r *OCORequest) { r.Side = "HOLD" },
		"cantidad cero":       func(r *OCORequest) { r.Quantity = "0" },
		"cantidad NaN":        func(r *OCORequest) { r.Quantity = "NaN" },
		"precio cero":         func(r *OCORequest) { r.Price = "0" },
		"stopPrice vacío":     func(r *OCORequest) { r.StopPrice = "" },
		"SELL price<=stop":    func(r *OCORequest) { r.Price = "90000" },
		"SELL stopLimit>stop": func(r *OCORequest) { r.StopLimitPrice = "90500" },
		"BUY price>=stop":     func(r *OCORequest) { r.Side, r.Price, r.StopPrice, r.StopLimitPrice = "BUY", "110000", "90000", "" },
		"BUY stopLimit<stop": func(r *OCORequest) {
			r.Side, r.Price, r.StopPrice, r.StopLimitPrice = "BUY", "90000", "110000", "109500"
		},
		"TIF sin stopLimit":     func(r *OCORequest) { r.StopLimitPrice, r.StopLimitTimeInForce = "", "GTC" },
		"TIF inválido":          func(r *OCORequest) { r.StopLimitTimeInForce = "DAY" },
		"clientId con espacios": func(r *OCORequest) { r.ListClientOrderID = "con espacios" },
		"clientId largo":        func(r *OCORequest) { r.StopClientOrderID = strings.Repeat("a", 37) },
	}
	for name, mutate := range cases {
		req := base
		mutate(&req)
		if _, err := c.PlaceOCO(context.Background(), req, 110); err == nil {
			t.Errorf("%s: esperaba error de validación", name)
		}
		if err := ValidateOCORequest(req); err == nil {
			t.Errorf("%s: ValidateOCORequest esperaba error", name)
		}
	}
	if calls != 0 {
		t.Fatalf("validación OCO llegó a la red %d veces", calls)
	}
}

func TestPlaceOCOGuardrailsNoNetwork(t *testing.T) {
	ctx := context.Background()
	req := OCORequest{
		Symbol: "BTCUSDT", Side: "SELL", Quantity: "0.001",
		Price: "110000", StopPrice: "90000", StopLimitPrice: "90000",
	}
	handler := func(calls *int) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			*calls++
			if r.URL.Path == "/api/v3/time" {
				fmt.Fprintf(w, `{"serverTime":%d}`, time.Now().UnixMilli())
				return
			}
			fmt.Fprint(w, ocoResponse)
		}
	}
	// Read-only (default): refused before any network call.
	calls := 0
	c := testClient(t, handler(&calls), nil)
	if _, err := c.PlaceOCO(ctx, req, 110); !errors.Is(err, ErrReadOnly) {
		t.Fatalf("OCO read-only: %v", err)
	}
	// Dry-run (default) with read-only off: same.
	c = testClient(t, handler(&calls), func(cfg *Config) { cfg.ReadOnly = false })
	if _, err := c.PlaceOCO(ctx, req, 110); !errors.Is(err, ErrDryRun) {
		t.Fatalf("OCO dry-run: %v", err)
	}
	// Live but caps/allowlist missing.
	c = testClient(t, handler(&calls), func(cfg *Config) { cfg.ReadOnly, cfg.DryRun = false, false })
	if _, err := c.PlaceOCO(ctx, req, 110); err == nil || !strings.Contains(err.Error(), "exige") {
		t.Fatalf("OCO sin topes: %v", err)
	}
	// Symbol outside allowlist and per-order cap.
	c = testClient(t, handler(&calls), liveOCOConfig)
	eth := req
	eth.Symbol = "ETHUSDT"
	if _, err := c.PlaceOCO(ctx, eth, 110); err == nil || !strings.Contains(err.Error(), "ALLOWED") {
		t.Fatalf("OCO allowlist: %v", err)
	}
	if _, err := c.PlaceOCO(ctx, req, 600); err == nil || !strings.Contains(err.Error(), "MAX_ORDER") {
		t.Fatalf("OCO tope orden: %v", err)
	}
	if calls != 0 {
		t.Fatalf("guardarraíles OCO llegaron a la red %d veces", calls)
	}
	// Daily cap: first OCO books 500 of 800, second at 400 refused.
	c = testClient(t, handler(&calls), liveOCOConfig)
	if _, err := c.PlaceOCO(ctx, req, 500); err != nil {
		t.Fatal(err)
	}
	if _, err := c.PlaceOCO(ctx, req, 400); err == nil || !strings.Contains(err.Error(), "DAILY") {
		t.Fatalf("OCO tope diario: %v", err)
	}
}
