package binance

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

const (
	testKey    = "clave-de-prueba-no-real"
	testSecret = "secreto-de-prueba-no-real"
)

func testClient(t *testing.T, handler http.HandlerFunc, tweak func(*Config)) *Client {
	t.Helper()
	srv := httptest.NewServer(handler)
	t.Cleanup(srv.Close)
	cfg := Config{
		Env: "testnet", BaseURL: srv.URL,
		APIKey: testKey, APISecret: testSecret,
		ReadOnly: true, DryRun: true,
		Sleep: func(time.Duration) {},
	}
	if tweak != nil {
		tweak(&cfg)
	}
	c, err := New(cfg)
	if err != nil {
		t.Fatal(err)
	}
	return c
}

// Official Binance documentation vector.
func TestSignOfficialVector(t *testing.T) {
	secret := "NhqPtmdSJYdKjVHjA7PZj4Mge3R5YNiP1e3UZjInClVN65XAbvqqM6A7H5fATj0j"
	payload := "symbol=LTCBTC&side=BUY&type=LIMIT&timeInForce=GTC&quantity=1&price=0.1&recvWindow=5000&timestamp=1499827319559"
	want := "c8db56825ae71d6d79447849e617115f4a920fa2acdcab2b053c4b2838bd6b71"
	if got := Sign(payload, secret); got != want {
		t.Fatalf("Sign = %s, quiero %s", got, want)
	}
}

func TestDefaultsSafe(t *testing.T) {
	t.Setenv("BINANCE_ENV", "")
	t.Setenv("BINANCE_READ_ONLY", "")
	t.Setenv("BINANCE_DRY_RUN", "")
	t.Setenv("BINANCE_ENV_FILE", "")
	cfg, err := FromEnv()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Env != "testnet" || !cfg.ReadOnly || !cfg.DryRun {
		t.Fatalf("defaults inseguros: %+v", cfg)
	}
	c, err := New(cfg)
	if err != nil {
		t.Fatal(err)
	}
	if c.cfg.BaseURL != TestnetBaseURL {
		t.Fatalf("base = %s", c.cfg.BaseURL)
	}
	cfg.Env = "mainnet"
	cfg.BaseURL = ""
	c, _ = New(cfg)
	if c.cfg.BaseURL != MainnetBaseURL {
		t.Fatalf("mainnet base = %s", c.cfg.BaseURL)
	}
}

func TestPingPriceBalanceOrders(t *testing.T) {
	var sawKey, sawSig bool
	c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("X-MBX-APIKEY") == testKey {
			sawKey = true
		}
		q := r.URL.Query()
		if q.Get("signature") != "" {
			sawSig = true
			// Verify signature over payload without signature param.
			payload := strings.Split(r.URL.RawQuery, "&signature=")[0]
			if Sign(payload, testSecret) != q.Get("signature") {
				t.Errorf("firma inválida en %s", r.URL.Path)
			}
			if q.Get("timestamp") == "" || q.Get("recvWindow") == "" {
				t.Errorf("faltan timestamp/recvWindow en %s", r.URL.Path)
			}
		}
		switch r.URL.Path {
		case "/api/v3/ping":
			fmt.Fprint(w, `{}`)
		case "/api/v3/time":
			fmt.Fprintf(w, `{"serverTime":%d}`, time.Now().UnixMilli())
		case "/api/v3/ticker/24hr":
			if strings.Contains(q.Get("symbols"), "ETHUSDT") {
				fmt.Fprint(w, `[{"symbol":"BTCUSDT","lastPrice":"100000.00","priceChangePercent":"2.5","highPrice":"101000","lowPrice":"98000","volume":"1","quoteVolume":"2"},{"symbol":"ETHUSDT","lastPrice":"3000","priceChangePercent":"-1","highPrice":"3100","lowPrice":"2900","volume":"1","quoteVolume":"2"}]`)
			} else {
				fmt.Fprint(w, `{"symbol":"BTCUSDT","lastPrice":"100000.00","priceChangePercent":"2.5","highPrice":"101000","lowPrice":"98000","volume":"1","quoteVolume":"2"}`)
			}
		case "/api/v3/account":
			fmt.Fprint(w, `{"balances":[{"asset":"BTC","free":"0.5","locked":"0"},{"asset":"USDT","free":"100","locked":"0"},{"asset":"DOGE","free":"0","locked":"0"}]}`)
		case "/api/v3/openOrders":
			fmt.Fprint(w, `[{"symbol":"BTCUSDT","orderId":7,"side":"BUY","type":"LIMIT","status":"NEW","price":"90000","origQty":"0.1","executedQty":"0","time":1700000000000}]`)
		case "/api/v3/allOrders":
			fmt.Fprint(w, `[{"symbol":"BTCUSDT","orderId":6,"side":"SELL","type":"MARKET","status":"FILLED","price":"0","origQty":"0.2","executedQty":"0.2","time":1700000000000}]`)
		default:
			http.NotFound(w, r)
		}
	}, nil)
	ctx := context.Background()
	ping, err := c.Ping(ctx)
	if err != nil || ping.Env != "testnet" || !ping.ReadOnly {
		t.Fatalf("ping: %+v %v", ping, err)
	}
	if !strings.Contains(FormatPing(ping), "Binance testnet OK") {
		t.Fatal(FormatPing(ping))
	}
	tickers, err := c.Price(ctx, []string{"btcusdt", "ETHUSDT"})
	if err != nil || len(tickers) != 2 {
		t.Fatalf("price: %+v %v", tickers, err)
	}
	bal, err := c.Balance(ctx)
	if err != nil {
		t.Fatal(err)
	}
	// 0.5 BTC * 100000 + 100 USDT; DOGE zero filtered.
	if len(bal.Lines) != 2 || bal.TotalEstUSDT != 50100 {
		t.Fatalf("balance: %+v", bal)
	}
	orders, err := c.Orders(ctx, "BTCUSDT", 10)
	if err != nil || len(orders.Open) != 1 || len(orders.History) != 1 {
		t.Fatalf("orders: %+v %v", orders, err)
	}
	if !sawKey || !sawSig {
		t.Fatal("no se enviaron API key/firma en endpoints firmados")
	}
	for _, s := range []string{FormatTickers("testnet", tickers), FormatBalance("testnet", bal), FormatOrders("testnet", orders)} {
		if strings.Contains(s, testKey) || strings.Contains(s, testSecret) {
			t.Fatalf("secreto en salida: %s", s)
		}
	}
}

func TestOrderTestAllowedReadOnlyRealBlocked(t *testing.T) {
	var paths []string
	c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		paths = append(paths, r.Method+" "+r.URL.Path)
		switch r.URL.Path {
		case "/api/v3/time":
			fmt.Fprintf(w, `{"serverTime":%d}`, time.Now().UnixMilli())
		case "/api/v3/order/test":
			body := make([]byte, 4096)
			n, _ := r.Body.Read(body)
			form, _ := url.ParseQuery(string(body[:n]))
			if form.Get("symbol") != "BTCUSDT" || form.Get("signature") == "" {
				t.Errorf("order/test form: %v", form)
			}
			fmt.Fprint(w, `{}`)
		default:
			http.NotFound(w, r)
		}
	}, nil)
	ctx := context.Background()
	if err := c.OrderTest(ctx, OrderRequest{Symbol: "BTCUSDT", Side: "BUY", Type: "MARKET", Quantity: "0.001"}); err != nil {
		t.Fatal(err)
	}
	if _, err := c.PlaceOrder(ctx, OrderRequest{Symbol: "BTCUSDT", Side: "BUY", Type: "MARKET", Quantity: "0.001"}, 100); !errors.Is(err, ErrReadOnly) {
		t.Fatalf("PlaceOrder read-only: %v", err)
	}
	for _, p := range paths {
		if p == "POST /api/v3/order" {
			t.Fatal("se llamó la orden real en read-only")
		}
	}
}

func TestWithdrawAlwaysBlocked(t *testing.T) {
	called := false
	c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		called = true
		fmt.Fprint(w, `{}`)
	}, func(cfg *Config) { cfg.ReadOnly = false; cfg.DryRun = false })
	for _, path := range []string{"/sapi/v1/capital/withdraw/apply", "/sapi/v1/capital/withdraw/address"} {
		err := c.do(context.Background(), http.MethodPost, path, nil, true, nil)
		if !errors.Is(err, ErrWithdrawBlocked) {
			t.Fatalf("%s: %v", path, err)
		}
	}
	if called {
		t.Fatal("el retiro llegó a la red")
	}
}

func TestTradingGuardrails(t *testing.T) {
	ctx := context.Background()
	req := OrderRequest{Symbol: "BTCUSDT", Side: "BUY", Type: "MARKET", Quantity: "0.001"}
	handler := func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/v3/time" {
			fmt.Fprintf(w, `{"serverTime":%d}`, time.Now().UnixMilli())
			return
		}
		fmt.Fprint(w, `{"symbol":"BTCUSDT","orderId":9,"side":"BUY","type":"MARKET","status":"FILLED","price":"0","origQty":"0.001","executedQty":"0.001","time":1700000000000}`)
	}
	// Dry-run default blocks even with trading enabled.
	c := testClient(t, handler, func(cfg *Config) { cfg.ReadOnly = false })
	if _, err := c.PlaceOrder(ctx, req, 10); !errors.Is(err, ErrDryRun) {
		t.Fatalf("dry-run: %v", err)
	}
	// Missing caps/allowlist blocks.
	c = testClient(t, handler, func(cfg *Config) { cfg.ReadOnly = false; cfg.DryRun = false })
	if _, err := c.PlaceOrder(ctx, req, 10); err == nil || !strings.Contains(err.Error(), "exige") {
		t.Fatalf("sin topes: %v", err)
	}
	// Full guardrails: per-order cap, allowlist, daily cap.
	c = testClient(t, handler, func(cfg *Config) {
		cfg.ReadOnly, cfg.DryRun = false, false
		cfg.MaxOrderUSDT, cfg.DailyLimitUSDT = 50, 80
		cfg.AllowedSymbols = []string{"BTCUSDT"}
	})
	if _, err := c.PlaceOrder(ctx, req, 60); err == nil || !strings.Contains(err.Error(), "MAX_ORDER") {
		t.Fatalf("tope orden: %v", err)
	}
	eth := req
	eth.Symbol = "ETHUSDT"
	if _, err := c.PlaceOrder(ctx, eth, 10); err == nil || !strings.Contains(err.Error(), "ALLOWED") {
		t.Fatalf("allowlist: %v", err)
	}
	if _, err := c.PlaceOrder(ctx, req, 50); err != nil {
		t.Fatal(err)
	}
	if _, err := c.PlaceOrder(ctx, req, 40); err == nil || !strings.Contains(err.Error(), "DAILY") {
		t.Fatalf("tope diario: %v", err)
	}
}

func TestRateLimitBackoff(t *testing.T) {
	calls := 0
	var sleeps []time.Duration
	c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		calls++
		if calls < 3 {
			w.Header().Set("Retry-After", "2")
			w.WriteHeader(http.StatusTooManyRequests)
			fmt.Fprint(w, `{"code":-1003,"msg":"Too many requests"}`)
			return
		}
		fmt.Fprint(w, `{"symbol":"BTCUSDT","lastPrice":"1","priceChangePercent":"0","highPrice":"1","lowPrice":"1","volume":"1","quoteVolume":"1"}`)
	}, func(cfg *Config) {
		cfg.Sleep = func(d time.Duration) { sleeps = append(sleeps, d) }
	})
	if _, err := c.Price(context.Background(), []string{"BTCUSDT"}); err != nil {
		t.Fatal(err)
	}
	if calls != 3 || len(sleeps) != 2 || sleeps[0] != 2*time.Second {
		t.Fatalf("calls=%d sleeps=%v", calls, sleeps)
	}
}

func TestSecretsNeverInErrors(t *testing.T) {
	c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
		// Hostile echo: server reflects key/secret/signature back.
		fmt.Fprintf(w, `{"code":-2015,"msg":"bad key %s secret %s signature=abc123"}`, testKey, testSecret)
	}, nil)
	_, err := c.Balance(context.Background())
	if err == nil {
		t.Fatal("esperaba error")
	}
	for _, leak := range []string{testKey, testSecret, "abc123"} {
		if strings.Contains(err.Error(), leak) {
			t.Fatalf("fuga %q en error: %v", leak, err)
		}
	}
	if !strings.Contains(err.Error(), "[redactado]") {
		t.Fatalf("error sin redacción: %v", err)
	}
}

func TestEnvFilePermissions(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "binance.env")
	content := "BINANCE_API_KEY=" + testKey + "\nBINANCE_API_SECRET=" + testSecret + "\nBINANCE_ENV=testnet\nOTRA_COSA=no\n"
	if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Setenv("BINANCE_ENV_FILE", p)
	t.Setenv("BINANCE_API_KEY", "")
	t.Setenv("BINANCE_API_SECRET", "")
	if _, err := FromEnv(); err == nil || !strings.Contains(err.Error(), "0600") {
		t.Fatalf("permisos flojos deben fallar: %v", err)
	}
	if err := os.Chmod(p, 0o600); err != nil {
		t.Fatal(err)
	}
	cfg, err := FromEnv()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.APIKey != testKey || cfg.APISecret != testSecret {
		t.Fatal("no cargó credenciales del archivo 0600")
	}
}

func TestCustomBaseURLRestricted(t *testing.T) {
	t.Setenv("BINANCE_ENV_FILE", "")
	t.Setenv("BINANCE_BASE_URL", "https://evil.example.com")
	if _, err := FromEnv(); err == nil {
		t.Fatal("base URL ajena debe rechazarse")
	}
	t.Setenv("BINANCE_BASE_URL", "https://api1.binance.com")
	if _, err := FromEnv(); err != nil {
		t.Fatal(err)
	}
}
