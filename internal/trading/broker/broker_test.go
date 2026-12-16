package broker

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/iglm/chase/internal/binance"
)

const testToken = "token-de-prueba-no-real"

func TestValidTimeframeAndNormalizeSymbol(t *testing.T) {
	for _, tf := range []string{"1m", "3m", "5m", "15m", "30m", "1h", "2h", "4h", "6h", "8h", "12h", "1d", "3d", "1w", "1W", " 1h "} {
		if !ValidTimeframe(tf) {
			t.Errorf("ValidTimeframe(%q) = false", tf)
		}
	}
	for _, tf := range []string{"", "2m", "1M", "1H", "1y", "60m", "h1"} {
		if ValidTimeframe(tf) {
			t.Errorf("ValidTimeframe(%q) = true", tf)
		}
	}
	if got := NormalizeTimeframe("1W"); got != "1w" {
		t.Errorf("NormalizeTimeframe(1W) = %q", got)
	}
	for in, want := range map[string]string{
		"BTCUSDT": "BTCUSDT", "btc/usdt": "BTCUSDT", "BTC-USDT": "BTCUSDT",
		" btc_usdt ": "BTCUSDT", "": "", "BTC USDT!": "", "BTC/USDT?x": "",
	} {
		if got := NormalizeSymbol(in); got != want {
			t.Errorf("NormalizeSymbol(%q) = %q, quiero %q", in, got, want)
		}
	}
}

func TestGenericCandlesAndContract(t *testing.T) {
	var sawAuth, sawQuery string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		sawAuth = r.Header.Get("Authorization")
		switch r.URL.Path {
		case "/ping":
			fmt.Fprint(w, `{"ok":true}`)
		case "/candles":
			sawQuery = r.URL.RawQuery
			fmt.Fprint(w, `[{"time":"2026-12-15T00:00:00Z","open":100,"high":110,"low":90,"close":105,"volume":12.5}]`)
		case "/ticker":
			fmt.Fprint(w, `{"symbol":"BTCUSDT","last":105,"change_24h_pct":2.5,"high":110,"low":90,"volume":99}`)
		case "/balances":
			fmt.Fprint(w, `[{"asset":"USDT","free":100,"locked":5}]`)
		case "/orders/open":
			fmt.Fprint(w, `[{"id":"42","symbol":"BTCUSDT","side":"BUY","type":"LIMIT","status":"NEW","price":90,"quantity":0.1,"executed_qty":0,"time":"2026-12-15T00:00:00Z"}]`)
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()
	a, err := NewGenericREST(Config{Name: "venue-x", BaseURL: srv.URL, Token: testToken})
	if err != nil {
		t.Fatal(err)
	}
	if !a.ReadOnly() {
		t.Fatal("sin AllowTrading debe ser read-only")
	}
	ctx := context.Background()
	if err := a.Ping(ctx); err != nil {
		t.Fatal(err)
	}
	candles, err := a.GetCandles(ctx, "btc/usdt", "1W", 50)
	if err != nil || len(candles) != 1 || candles[0].Close != 105 || candles[0].Volume != 12.5 {
		t.Fatalf("candles: %+v %v", candles, err)
	}
	if !strings.Contains(sawQuery, "symbol=BTCUSDT") || !strings.Contains(sawQuery, "tf=1w") || !strings.Contains(sawQuery, "limit=50") {
		t.Fatalf("query candles: %s", sawQuery)
	}
	if sawAuth != "Bearer "+testToken {
		t.Fatalf("auth header: %q", sawAuth)
	}
	ticker, err := a.GetTicker(ctx, "BTCUSDT")
	if err != nil || ticker.Last != 105 || ticker.Change24hPct != 2.5 {
		t.Fatalf("ticker: %+v %v", ticker, err)
	}
	balances, err := a.GetBalances(ctx)
	if err != nil || len(balances) != 1 || balances[0].Free != 100 {
		t.Fatalf("balances: %+v %v", balances, err)
	}
	orders, err := a.GetOpenOrders(ctx, "BTCUSDT")
	if err != nil || len(orders) != 1 || orders[0].ID != "42" {
		t.Fatalf("orders: %+v %v", orders, err)
	}
	if _, err := a.GetCandles(ctx, "BTCUSDT", "2m", 10); !errors.Is(err, ErrInvalidTimeframe) {
		t.Fatalf("tf inválido: %v", err)
	}
}

func TestGenericReadOnlyBlocksWrites(t *testing.T) {
	var writes []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		writes = append(writes, r.Method+" "+r.URL.Path)
		switch {
		case r.URL.Path == "/orders/test":
			var req OrderRequest
			if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.Symbol != "BTCUSDT" {
				t.Errorf("order test body: %+v %v", req, err)
			}
			fmt.Fprint(w, `{"ok":true}`)
		case r.Method == http.MethodPost && r.URL.Path == "/orders":
			fmt.Fprint(w, `{"id":"7","symbol":"BTCUSDT","side":"BUY","type":"MARKET","status":"FILLED","price":0,"quantity":0.001,"executed_qty":0.001,"time":"2026-12-15T00:00:00Z"}`)
		case r.Method == http.MethodDelete:
			fmt.Fprint(w, `{"ok":true}`)
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()
	ctx := context.Background()
	req := OrderRequest{Symbol: "BTCUSDT", Side: "BUY", Type: "MARKET", Quantity: 0.001}

	// Default: read-only forced (AllowTrading absent).
	a, err := NewGenericREST(Config{BaseURL: srv.URL, Token: testToken})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := a.PlaceOrder(ctx, req); !errors.Is(err, ErrReadOnly) {
		t.Fatalf("place read-only: %v", err)
	}
	if err := a.CancelOrder(ctx, "BTCUSDT", "7"); !errors.Is(err, ErrReadOnly) {
		t.Fatalf("cancel read-only: %v", err)
	}
	// AllowTrading + explicit ReadOnly still blocks.
	a, err = NewGenericREST(Config{BaseURL: srv.URL, AllowTrading: true, ReadOnly: true})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := a.PlaceOrder(ctx, req); !errors.Is(err, ErrReadOnly) {
		t.Fatalf("place AllowTrading+ReadOnly: %v", err)
	}
	if len(writes) != 0 {
		t.Fatalf("escrituras llegaron a la red en read-only: %v", writes)
	}
	// OrderTest is validation only: allowed read-only.
	if err := a.OrderTest(ctx, req); err != nil {
		t.Fatal(err)
	}
	// Trading explicitly enabled: place + cancel go through.
	a, err = NewGenericREST(Config{BaseURL: srv.URL, AllowTrading: true})
	if err != nil {
		t.Fatal(err)
	}
	if a.ReadOnly() {
		t.Fatal("AllowTrading sin ReadOnly debe permitir escribir")
	}
	placed, err := a.PlaceOrder(ctx, req)
	if err != nil || placed.ID != "7" || placed.Status != "FILLED" {
		t.Fatalf("place: %+v %v", placed, err)
	}
	if err := a.CancelOrder(ctx, "BTCUSDT", "7"); err != nil {
		t.Fatal(err)
	}
}

func TestGenericTokenNeverInErrors(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
		// Hostile echo: server reflects the token back.
		fmt.Fprintf(w, `{"error":"bad auth Bearer %s token=%s"}`, testToken, testToken)
	}))
	defer srv.Close()
	a, err := NewGenericREST(Config{BaseURL: srv.URL, Token: testToken})
	if err != nil {
		t.Fatal(err)
	}
	_, err = a.GetBalances(context.Background())
	if err == nil {
		t.Fatal("esperaba error")
	}
	if strings.Contains(err.Error(), testToken) {
		t.Fatalf("token filtrado en error: %v", err)
	}
	if !strings.Contains(err.Error(), "[redactado]") {
		t.Fatalf("error sin redacción: %v", err)
	}
}

func TestGenericRateLimitRetry(t *testing.T) {
	calls := 0
	var sleeps []time.Duration
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		if calls < 3 {
			w.Header().Set("Retry-After", "30") // must be capped at 2s
			w.WriteHeader(http.StatusTooManyRequests)
			fmt.Fprint(w, `{"error":"slow down"}`)
			return
		}
		fmt.Fprint(w, `[{"time":"2026-12-15T00:00:00Z","open":1,"high":1,"low":1,"close":1,"volume":1}]`)
	}))
	defer srv.Close()
	a, err := NewGenericREST(Config{
		BaseURL: srv.URL,
		Sleep:   func(d time.Duration) { sleeps = append(sleeps, d) },
	})
	if err != nil {
		t.Fatal(err)
	}
	candles, err := a.GetCandles(context.Background(), "BTCUSDT", "1h", 10)
	if err != nil || len(candles) != 1 {
		t.Fatalf("candles tras 429: %+v %v", candles, err)
	}
	if calls != 3 || len(sleeps) != 2 {
		t.Fatalf("calls=%d sleeps=%v", calls, sleeps)
	}
	for _, s := range sleeps {
		if s != 2*time.Second {
			t.Fatalf("Retry-After sin cap de 2s: %v", sleeps)
		}
	}
}

func TestGenericRejectsWithdrawBaseURL(t *testing.T) {
	for _, base := range []string{
		"https://venue.example/api/withdraw",
		"https://venue.example/Withdraw/apply",
		"ftp://venue.example",
		"https://user:pass@venue.example",
		"",
	} {
		if _, err := NewGenericREST(Config{BaseURL: base}); err == nil {
			t.Errorf("BaseURL %q debió rechazarse", base)
		}
	}
	if _, err := NewGenericREST(Config{BaseURL: "https://venue.example/api/withdraw"}); !errors.Is(err, ErrWithdrawBlocked) {
		t.Fatalf("withdraw: %v", err)
	}
}

// --- BinanceAdapter over httptest ---

func binanceTestAdapter(t *testing.T, handler http.HandlerFunc, tweak func(*binance.Config)) (*BinanceAdapter, *httptest.Server) {
	t.Helper()
	srv := httptest.NewServer(handler)
	t.Cleanup(srv.Close)
	cfg := binance.Config{
		BaseURL: srv.URL, Env: "testnet", ReadOnly: true, DryRun: true,
		APIKey: "clave-de-prueba-no-real", APISecret: "secreto-de-prueba-no-real",
		Sleep: func(time.Duration) {},
	}
	if tweak != nil {
		tweak(&cfg)
	}
	client, err := binance.New(cfg)
	if err != nil {
		t.Fatal(err)
	}
	adapter, err := NewBinanceAdapter(client)
	if err != nil {
		t.Fatal(err)
	}
	return adapter, srv
}

func TestBinanceAdapterReadOnly(t *testing.T) {
	var sawDelete, sawRealOrder bool
	var klinesQuery string
	a, _ := binanceTestAdapter(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodDelete {
			sawDelete = true
		}
		switch r.URL.Path {
		case "/api/v3/ping":
			fmt.Fprint(w, `{}`)
		case "/api/v3/time":
			fmt.Fprintf(w, `{"serverTime":%d}`, time.Now().UnixMilli())
		case "/api/v3/klines":
			klinesQuery = r.URL.RawQuery
			fmt.Fprint(w, `[[1700000000000,"100.0","110.0","90.0","105.0","12.5",1700003599999,"1312.5",42,"6","630","0"],[1700003600000,"105.0","115.0","100.0","112.0","10.0",1700007199999,"1120.0",30,"5","560","0"]]`)
		case "/api/v3/ticker/24hr":
			fmt.Fprint(w, `{"symbol":"BTCUSDT","lastPrice":"112.0","priceChangePercent":"2.5","highPrice":"115","lowPrice":"90","volume":"99","quoteVolume":"10000"}`)
		case "/api/v3/account":
			fmt.Fprint(w, `{"balances":[{"asset":"BTC","free":"0.5","locked":"0.1"},{"asset":"USDT","free":"100","locked":"0"},{"asset":"DOGE","free":"0","locked":"0"}]}`)
		case "/api/v3/openOrders":
			fmt.Fprint(w, `[{"symbol":"BTCUSDT","orderId":7,"side":"BUY","type":"LIMIT","status":"NEW","price":"90","origQty":"0.1","executedQty":"0","time":1700000000000}]`)
		case "/api/v3/allOrders":
			fmt.Fprint(w, `[]`)
		case "/api/v3/order/test":
			fmt.Fprint(w, `{}`)
		case "/api/v3/order":
			sawRealOrder = true
			fmt.Fprint(w, `{}`)
		default:
			http.NotFound(w, r)
		}
	}, nil)
	ctx := context.Background()
	if a.Name() != "binance-testnet" {
		t.Fatalf("Name = %q", a.Name())
	}
	if err := a.Ping(ctx); err != nil {
		t.Fatal(err)
	}
	candles, err := a.GetCandles(ctx, "btc/usdt", "1W", 2)
	if err != nil || len(candles) != 2 || candles[0].Close != 105 || candles[1].Open != 105 {
		t.Fatalf("candles: %+v %v", candles, err)
	}
	if !strings.Contains(klinesQuery, "symbol=BTCUSDT") || !strings.Contains(klinesQuery, "interval=1w") || !strings.Contains(klinesQuery, "limit=2") {
		t.Fatalf("klines query: %s", klinesQuery)
	}
	ticker, err := a.GetTicker(ctx, "BTCUSDT")
	if err != nil || ticker.Last != 112 || ticker.Change24hPct != 2.5 || ticker.Volume != 99 {
		t.Fatalf("ticker: %+v %v", ticker, err)
	}
	balances, err := a.GetBalances(ctx)
	if err != nil || len(balances) != 2 {
		t.Fatalf("balances: %+v %v", balances, err)
	}
	orders, err := a.GetOpenOrders(ctx, "BTCUSDT")
	if err != nil || len(orders) != 1 || orders[0].ID != "7" || orders[0].Quantity != 0.1 {
		t.Fatalf("orders: %+v %v", orders, err)
	}
	req := OrderRequest{Symbol: "BTCUSDT", Side: "BUY", Type: "MARKET", Quantity: 0.001}
	if err := a.OrderTest(ctx, req); err != nil {
		t.Fatal(err)
	}
	// Read-only: place and cancel blocked, nothing reaches the wire.
	if _, err := a.PlaceOrder(ctx, req); !errors.Is(err, binance.ErrReadOnly) {
		t.Fatalf("place read-only: %v", err)
	}
	if err := a.CancelOrder(ctx, "BTCUSDT", "7"); !errors.Is(err, binance.ErrReadOnly) {
		t.Fatalf("cancel read-only: %v", err)
	}
	if sawDelete || sawRealOrder {
		t.Fatal("escritura llegó a la red en read-only")
	}
	// Stop-loss must be refused loudly, never silently dropped.
	sl := req
	sl.StopLoss = 90
	if err := a.OrderTest(ctx, sl); err == nil || !strings.Contains(err.Error(), "stop-loss") {
		t.Fatalf("stop-loss: %v", err)
	}
}

func TestBinanceAdapterCancelGuarded(t *testing.T) {
	var deleteQuery string
	handler := func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/v3/time":
			fmt.Fprintf(w, `{"serverTime":%d}`, time.Now().UnixMilli())
		case "/api/v3/order":
			if r.Method != http.MethodDelete {
				t.Errorf("método inesperado %s", r.Method)
			}
			deleteQuery = r.URL.RawQuery
			fmt.Fprint(w, `{"symbol":"BTCUSDT","orderId":7,"side":"BUY","type":"LIMIT","status":"CANCELED","price":"90","origQty":"0.1","executedQty":"0","time":1700000000000}`)
		default:
			http.NotFound(w, r)
		}
	}
	ctx := context.Background()
	// Dry-run still blocks even with read-only off.
	a, _ := binanceTestAdapter(t, handler, func(cfg *binance.Config) {
		cfg.ReadOnly = false
		cfg.AllowedSymbols = []string{"BTCUSDT"}
	})
	if err := a.CancelOrder(ctx, "BTCUSDT", "7"); !errors.Is(err, binance.ErrDryRun) {
		t.Fatalf("cancel dry-run: %v", err)
	}
	// Full opt-in but symbol outside allowlist blocks.
	a, _ = binanceTestAdapter(t, handler, func(cfg *binance.Config) {
		cfg.ReadOnly, cfg.DryRun = false, false
		cfg.AllowedSymbols = []string{"ETHUSDT"}
	})
	if err := a.CancelOrder(ctx, "BTCUSDT", "7"); err == nil || !strings.Contains(err.Error(), "ALLOWED") {
		t.Fatalf("cancel allowlist: %v", err)
	}
	if deleteQuery != "" {
		t.Fatal("DELETE llegó a la red pese a guardrails")
	}
	// Full opt-in + allowlist: signed DELETE goes through.
	a, _ = binanceTestAdapter(t, handler, func(cfg *binance.Config) {
		cfg.ReadOnly, cfg.DryRun = false, false
		cfg.AllowedSymbols = []string{"BTCUSDT"}
	})
	if err := a.CancelOrder(ctx, "BTCUSDT", "7"); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(deleteQuery, "symbol=BTCUSDT") || !strings.Contains(deleteQuery, "orderId=7") || !strings.Contains(deleteQuery, "signature=") {
		t.Fatalf("DELETE query: %s", deleteQuery)
	}
}
