package broker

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

	"github.com/iglm/chase/internal/binance"
)

const adapterOCOResponse = `{"orderListId":777,"contingencyType":"OCO","listStatusType":"EXEC_STARTED","listOrderStatus":"EXECUTING","listClientOrderId":"proteccion-1","transactionTime":1700000000000,"symbol":"BTCUSDT","orders":[{"symbol":"BTCUSDT","orderId":11,"clientOrderId":"a"},{"symbol":"BTCUSDT","orderId":12,"clientOrderId":"b"}],"orderReports":[]}`

func liveOCOAdapterConfig(cfg *binance.Config) {
	cfg.ReadOnly, cfg.DryRun = false, false
	cfg.MaxOrderUSDT, cfg.DailyLimitUSDT = 500, 800
	cfg.AllowedSymbols = []string{"BTCUSDT"}
}

func TestBinanceAdapterPlaceOCOSELL(t *testing.T) {
	var form url.Values
	var paths []string
	a, _ := binanceTestAdapter(t, func(w http.ResponseWriter, r *http.Request) {
		paths = append(paths, r.Method+" "+r.URL.Path)
		switch r.URL.Path {
		case "/api/v3/time":
			fmt.Fprintf(w, `{"serverTime":%d}`, time.Now().UnixMilli())
		case "/api/v3/order/oco":
			body, _ := io.ReadAll(r.Body)
			form, _ = url.ParseQuery(string(body))
			fmt.Fprint(w, adapterOCOResponse)
		default:
			http.NotFound(w, r)
		}
	}, liveOCOAdapterConfig)
	// SELL protective pair: TP 110000 limit leg, SL 90000 stop leg.
	placed, err := a.PlaceOrder(context.Background(), OrderRequest{
		Symbol: "BTCUSDT", Side: "SELL", Type: "LIMIT", Quantity: 0.001,
		StopLoss: 90000, TakeProfit: 110000, ClientID: "proteccion-1",
	})
	if err != nil {
		t.Fatal(err)
	}
	if placed.ID != "777" || placed.Type != "OCO" || placed.Status != "EXECUTING" ||
		placed.Symbol != "BTCUSDT" || placed.Side != "SELL" || placed.Price != 110000 ||
		placed.Quantity != 0.001 || placed.Time.UnixMilli() != 1700000000000 {
		t.Fatalf("orden OCO mapeada: %+v", placed)
	}
	want := map[string]string{
		"symbol": "BTCUSDT", "side": "SELL", "quantity": "0.001",
		"price": "110000", "stopPrice": "90000", "stopLimitPrice": "90000",
		"stopLimitTimeInForce": "GTC", "listClientOrderId": "proteccion-1",
	}
	for k, v := range want {
		if form.Get(k) != v {
			t.Errorf("param %s = %q, quiero %q (form %v)", k, form.Get(k), v, form)
		}
	}
	if form.Get("signature") == "" {
		t.Errorf("OCO sin firma: %v", form)
	}
	for _, p := range paths {
		if p == "POST /api/v3/order" {
			t.Fatal("se colocó orden simple en vez de OCO")
		}
	}
}

func TestBinanceAdapterPlaceOCOBUY(t *testing.T) {
	var form url.Values
	a, _ := binanceTestAdapter(t, func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/v3/time":
			fmt.Fprintf(w, `{"serverTime":%d}`, time.Now().UnixMilli())
		case "/api/v3/order/oco":
			body, _ := io.ReadAll(r.Body)
			form, _ = url.ParseQuery(string(body))
			fmt.Fprint(w, adapterOCOResponse)
		default:
			http.NotFound(w, r)
		}
	}, liveOCOAdapterConfig)
	// BUY pair: limit leg (TP) below stop trigger (SL).
	placed, err := a.PlaceOCO(context.Background(), OrderRequest{
		Symbol: "BTCUSDT", Side: "BUY", Type: "LIMIT", Quantity: 0.001,
		Price: 90000, StopLoss: 110000, TakeProfit: 90000,
	})
	if err != nil {
		t.Fatal(err)
	}
	if placed.ID != "777" || placed.Side != "BUY" {
		t.Fatalf("BUY OCO: %+v", placed)
	}
	if form.Get("price") != "90000" || form.Get("stopPrice") != "110000" ||
		form.Get("stopLimitPrice") != "110000" {
		t.Fatalf("form BUY OCO: %v", form)
	}
}

func TestBinanceAdapterOCOReadOnlyNoNetwork(t *testing.T) {
	calls := 0
	a, _ := binanceTestAdapter(t, func(w http.ResponseWriter, r *http.Request) {
		calls++
		fmt.Fprint(w, adapterOCOResponse)
	}, nil) // defaults: read-only + dry-run + testnet
	req := OrderRequest{
		Symbol: "BTCUSDT", Side: "SELL", Type: "LIMIT", Quantity: 0.001,
		StopLoss: 90000, TakeProfit: 110000,
	}
	if _, err := a.PlaceOrder(context.Background(), req); !errors.Is(err, binance.ErrReadOnly) {
		t.Fatalf("OCO read-only: %v", err)
	}
	if calls != 0 {
		t.Fatalf("OCO read-only llegó a la red %d veces", calls)
	}
}

func TestBinanceAdapterOCORejectionsNoNetwork(t *testing.T) {
	calls := 0
	a, _ := binanceTestAdapter(t, func(w http.ResponseWriter, r *http.Request) {
		calls++
		fmt.Fprint(w, adapterOCOResponse)
	}, liveOCOAdapterConfig)
	ctx := context.Background()
	base := OrderRequest{
		Symbol: "BTCUSDT", Side: "SELL", Type: "LIMIT", Quantity: 0.001,
		StopLoss: 90000, TakeProfit: 110000,
	}
	cases := map[string]func(*OrderRequest){
		"solo stop-loss":    func(r *OrderRequest) { r.TakeProfit = 0 },
		"solo take-profit":  func(r *OrderRequest) { r.StopLoss = 0 },
		"MARKET con SL/TP":  func(r *OrderRequest) { r.Type = "MARKET" },
		"SELL TP bajo SL":   func(r *OrderRequest) { r.TakeProfit = 80000 },
		"BUY TP sobre SL":   func(r *OrderRequest) { r.Side = "BUY" },
		"Price != TP":       func(r *OrderRequest) { r.Price = 100000 },
		"cantidad cero":     func(r *OrderRequest) { r.Quantity = 0 },
		"símbolo inválido":  func(r *OrderRequest) { r.Symbol = "BTC USDT!" },
		"clientId inválido": func(r *OrderRequest) { r.ClientID = "con espacios" },
	}
	for name, mutate := range cases {
		req := base
		mutate(&req)
		if _, err := a.PlaceOrder(ctx, req); err == nil {
			t.Errorf("%s: esperaba rechazo", name)
		}
	}
	if calls != 0 {
		t.Fatalf("rechazos OCO llegaron a la red %d veces", calls)
	}
}

func TestBinanceAdapterOCOOrderTestHonest(t *testing.T) {
	calls := 0
	a, _ := binanceTestAdapter(t, func(w http.ResponseWriter, r *http.Request) {
		calls++
		fmt.Fprint(w, `{}`)
	}, nil)
	ctx := context.Background()
	valid := OrderRequest{
		Symbol: "BTCUSDT", Side: "SELL", Type: "LIMIT", Quantity: 0.001,
		StopLoss: 90000, TakeProfit: 110000,
	}
	// Locally valid, but Binance has no OCO test endpoint: say so.
	if err := a.OrderTest(ctx, valid); !errors.Is(err, ErrOCOTestUnsupported) {
		t.Fatalf("OrderTest OCO válido: %v", err)
	}
	invalid := valid
	invalid.TakeProfit = 80000
	if err := a.OrderTest(ctx, invalid); err == nil || errors.Is(err, ErrOCOTestUnsupported) ||
		!strings.Contains(err.Error(), "OCO SELL") {
		t.Fatalf("OrderTest OCO inválido: %v", err)
	}
	if calls != 0 {
		t.Fatalf("OrderTest OCO llegó a la red %d veces", calls)
	}
}
