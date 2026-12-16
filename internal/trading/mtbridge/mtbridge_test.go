package mtbridge

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/iglm/chase/internal/trading/broker"
)

const testToken = "test-token-0123456789abcdef"

func mustServer(t *testing.T, readOnly bool) *Server {
	t.Helper()
	s, err := New(testToken, readOnly)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	return s
}

func do(t *testing.T, s *Server, method, path, token, body string) *httptest.ResponseRecorder {
	t.Helper()
	var r *http.Request
	if body != "" {
		r = httptest.NewRequest(method, path, strings.NewReader(body))
	} else {
		r = httptest.NewRequest(method, path, nil)
	}
	if token != "" {
		r.Header.Set(TokenHeader, token)
	}
	rec := httptest.NewRecorder()
	s.Handler().ServeHTTP(rec, r)
	return rec
}

const stateJSON = `{
  "platform": "mt5",
  "account": 12345678,
  "balance": 10000.50,
  "equity": 10042.25,
  "currency": "USD",
  "symbol": "EURUSD",
  "timeframe": "M15",
  "tick": {"bid": 1.0850, "ask": 1.0852, "time": 1767225600},
  "candles": [
    {"time": 1767223800, "open": 1.0800, "high": 1.0820, "low": 1.0790, "close": 1.0810, "volume": 100},
    {"time": 1767224700, "open": 1.0810, "high": 1.0860, "low": 1.0805, "close": 1.0851, "volume": 150}
  ],
  "positions": [
    {"ticket": 987654, "symbol": "EURUSD", "side": "buy", "price": 1.0810, "quantity": 0.10, "time": 1767224700}
  ]
}`

func postState(t *testing.T, s *Server) {
	t.Helper()
	rec := do(t, s, http.MethodPost, "/mt/state", testToken, stateJSON)
	if rec.Code != http.StatusOK {
		t.Fatalf("POST /mt/state = %d: %s", rec.Code, rec.Body.String())
	}
}

func TestNewRequiresLongToken(t *testing.T) {
	for _, token := range []string{"", "short", "123456789012345"} {
		if _, err := New(token, true); err == nil {
			t.Errorf("New(%q) succeeded, want error", token)
		}
	}
	if _, err := New("1234567890123456", true); err != nil {
		t.Errorf("New(16 chars) = %v, want nil", err)
	}
}

func TestAuthRejectsMissingAndWrongToken(t *testing.T) {
	s := mustServer(t, true)
	for _, tc := range []struct{ name, token string }{
		{"missing", ""},
		{"wrong", "wrong-token-0123456789"},
		{"prefix of real", testToken[:16]},
	} {
		rec := do(t, s, http.MethodPost, "/mt/state", tc.token, stateJSON)
		if rec.Code != http.StatusUnauthorized {
			t.Errorf("%s: status = %d, want 401", tc.name, rec.Code)
		}
		if strings.Contains(rec.Body.String(), testToken) {
			t.Errorf("%s: response leaks the token: %s", tc.name, rec.Body.String())
		}
	}
	rec := do(t, s, http.MethodGet, "/mt/commands?platform=mt5", "", "")
	if rec.Code != http.StatusUnauthorized {
		t.Errorf("commands without token: status = %d, want 401", rec.Code)
	}
	// Correct token passes.
	postState(t, s)
}

func TestStateFeedsAdapter(t *testing.T) {
	s := mustServer(t, true)
	ctx := context.Background()
	adapter := NewAdapter(s, "mt5")
	if adapter.Name() != "mt5" {
		t.Errorf("Name() = %q, want mt5", adapter.Name())
	}
	if !adapter.ReadOnly {
		t.Error("NewAdapter must default to read-only")
	}
	if err := adapter.Ping(ctx); err == nil {
		t.Error("Ping before any state succeeded, want error")
	}

	postState(t, s)

	if err := adapter.Ping(ctx); err != nil {
		t.Errorf("Ping after state: %v", err)
	}

	candles, err := adapter.GetCandles(ctx, "EURUSD", "15m", 0)
	if err != nil {
		t.Fatalf("GetCandles: %v", err)
	}
	if len(candles) != 2 || candles[0].Close != 1.0810 || candles[1].Close != 1.0851 {
		t.Errorf("candles = %+v", candles)
	}
	if candles[1].Time.Unix() != 1767224700 {
		t.Errorf("candle time = %v", candles[1].Time)
	}
	limited, err := adapter.GetCandles(ctx, "eurusd", "M15", 1)
	if err != nil || len(limited) != 1 || limited[0].Close != 1.0851 {
		t.Errorf("limited candles = %+v, err = %v", limited, err)
	}
	if _, err := adapter.GetCandles(ctx, "EURUSD", "1h", 0); err == nil {
		t.Error("GetCandles with mismatched interval succeeded, want error")
	}
	if _, err := adapter.GetCandles(ctx, "XAUUSD", "15m", 0); err == nil {
		t.Error("GetCandles for unknown symbol succeeded, want error")
	}

	ticker, err := adapter.GetTicker(ctx, "EURUSD")
	if err != nil {
		t.Fatalf("GetTicker: %v", err)
	}
	if ticker.Symbol != "EURUSD" || ticker.Last < 1.0850 || ticker.Last > 1.0852 {
		t.Errorf("ticker = %+v", ticker)
	}
	if ticker.High != 1.0860 || ticker.Low != 1.0790 || ticker.Volume != 250 {
		t.Errorf("ticker window = %+v", ticker)
	}

	balances, err := adapter.GetBalances(ctx)
	if err != nil {
		t.Fatalf("GetBalances: %v", err)
	}
	if len(balances) != 1 || balances[0].Asset != "USD" || balances[0].Free != 10000.50 || balances[0].Locked != 0 {
		t.Errorf("balances = %+v", balances)
	}

	orders, err := adapter.GetOpenOrders(ctx, "EURUSD")
	if err != nil {
		t.Fatalf("GetOpenOrders: %v", err)
	}
	if len(orders) != 1 || orders[0].ID != "987654" || orders[0].Side != "BUY" ||
		orders[0].Quantity != 0.10 || orders[0].Status != "OPEN" {
		t.Errorf("open orders = %+v", orders)
	}
	all, err := adapter.GetOpenOrders(ctx, "")
	if err != nil || len(all) != 1 {
		t.Errorf("all open orders = %+v, err = %v", all, err)
	}
}

func TestPingRejectsStaleState(t *testing.T) {
	s := mustServer(t, true)
	postState(t, s)
	base := s.now()
	s.now = func() time.Time { return base.Add(61 * time.Second) }
	err := NewAdapter(s, "mt5").Ping(context.Background())
	if err == nil || !strings.Contains(err.Error(), "stale") {
		t.Errorf("Ping with 61s-old state = %v, want stale error", err)
	}
	// Wrong platform sees no state at all.
	s.now = func() time.Time { return base }
	if err := NewAdapter(s, "mt4").Ping(context.Background()); err == nil {
		t.Error("Ping for mt4 with only mt5 state succeeded, want error")
	}
}

func validOrder() broker.OrderRequest {
	return broker.OrderRequest{
		Symbol: "EURUSD", Side: "BUY", Type: "MARKET",
		Quantity: 0.10, StopLoss: 1.0750, TakeProfit: 1.0950,
	}
}

func TestReadOnlyBlocksPlaceAndCancel(t *testing.T) {
	ctx := context.Background()

	// Adapter read-only (the default) blocks even on a writable server.
	s := mustServer(t, false)
	adapter := NewAdapter(s, "mt5")
	if _, err := adapter.PlaceOrder(ctx, validOrder()); !errors.Is(err, broker.ErrReadOnly) {
		t.Errorf("PlaceOrder read-only adapter = %v, want read-only error", err)
	}
	if err := adapter.CancelOrder(ctx, "EURUSD", "987654"); err == nil {
		t.Error("CancelOrder read-only adapter succeeded, want error")
	}
	if s.PendingCount() != 0 {
		t.Errorf("pending = %d, want 0", s.PendingCount())
	}

	// Server read-only blocks even a writable adapter.
	s2 := mustServer(t, true)
	writable := &Adapter{Server: s2, Platform: "mt5", ReadOnly: false}
	if _, err := writable.PlaceOrder(ctx, validOrder()); !errors.Is(err, broker.ErrReadOnly) {
		t.Errorf("PlaceOrder read-only server = %v, want read-only error", err)
	}
	if s2.PendingCount() != 0 {
		t.Errorf("pending = %d, want 0", s2.PendingCount())
	}
}

func TestPlaceOrderQueuesCommandDeliveredOnceAndAck(t *testing.T) {
	s := mustServer(t, false)
	ctx := context.Background()
	adapter := &Adapter{Server: s, Platform: "mt5", ReadOnly: false}

	order, err := adapter.PlaceOrder(ctx, validOrder())
	if err != nil {
		t.Fatalf("PlaceOrder: %v", err)
	}
	if order.ID == "" || order.Status != "QUEUED" || order.Side != "BUY" || order.Quantity != 0.10 {
		t.Errorf("order = %+v", order)
	}
	if s.PendingCount() != 1 {
		t.Fatalf("pending = %d, want 1", s.PendingCount())
	}

	// An mt4 EA must not receive the mt5 command.
	rec := do(t, s, http.MethodGet, "/mt/commands?platform=mt4", testToken, "")
	var mt4Resp struct {
		Commands []Command `json:"commands"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &mt4Resp); err != nil {
		t.Fatalf("decode mt4 commands: %v", err)
	}
	if len(mt4Resp.Commands) != 0 || s.PendingCount() != 1 {
		t.Errorf("mt4 poll stole the command: %+v pending=%d", mt4Resp.Commands, s.PendingCount())
	}

	rec = do(t, s, http.MethodGet, "/mt/commands?platform=mt5", testToken, "")
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /mt/commands = %d: %s", rec.Code, rec.Body.String())
	}
	var resp struct {
		Commands []Command `json:"commands"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode commands: %v", err)
	}
	if len(resp.Commands) != 1 {
		t.Fatalf("commands = %+v, want exactly 1", resp.Commands)
	}
	cmd := resp.Commands[0]
	if cmd.ID != order.ID || cmd.Action != "open" || cmd.Symbol != "EURUSD" ||
		cmd.Side != "buy" || cmd.Quantity != 0.10 || cmd.StopLoss != 1.0750 || cmd.TakeProfit != 1.0950 {
		t.Errorf("command = %+v", cmd)
	}

	// Delivered once: the next poll is empty.
	rec = do(t, s, http.MethodGet, "/mt/commands?platform=mt5", testToken, "")
	resp.Commands = nil
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode second poll: %v", err)
	}
	if len(resp.Commands) != 0 {
		t.Errorf("second poll = %+v, want empty", resp.Commands)
	}

	// Ack is recorded and visible through AckResult.
	ackBody := `{"id":"` + cmd.ID + `","ok":true,"message":"opened","ticket":555001}`
	rec = do(t, s, http.MethodPost, "/mt/ack", testToken, ackBody)
	if rec.Code != http.StatusOK {
		t.Fatalf("POST /mt/ack = %d: %s", rec.Code, rec.Body.String())
	}
	ack, ok := s.AckResult(cmd.ID)
	if !ok || !ack.OK || ack.Ticket != "555001" || ack.Message != "opened" {
		t.Errorf("ack = %+v ok=%v", ack, ok)
	}
}

func TestCancelOrderQueuesClose(t *testing.T) {
	s := mustServer(t, false)
	adapter := &Adapter{Server: s, Platform: "mt4", ReadOnly: false}
	if err := adapter.CancelOrder(context.Background(), "EURUSD", "987654"); err != nil {
		t.Fatalf("CancelOrder: %v", err)
	}
	rec := do(t, s, http.MethodGet, "/mt/commands?platform=mt4", testToken, "")
	var resp struct {
		Commands []Command `json:"commands"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if len(resp.Commands) != 1 || resp.Commands[0].Action != "close" ||
		resp.Commands[0].Ticket != "987654" || resp.Commands[0].Symbol != "EURUSD" {
		t.Errorf("commands = %+v", resp.Commands)
	}
	if err := adapter.CancelOrder(context.Background(), "EURUSD", ""); err == nil {
		t.Error("CancelOrder without ticket succeeded, want error")
	}
}

func TestOrderTestValidatesWithoutQueueing(t *testing.T) {
	s := mustServer(t, true) // read-only: OrderTest must still work
	adapter := NewAdapter(s, "mt5")
	ctx := context.Background()

	if err := adapter.OrderTest(ctx, validOrder()); err != nil {
		t.Errorf("OrderTest(valid) = %v", err)
	}
	bad := []struct {
		name string
		mut  func(*broker.OrderRequest)
	}{
		{"no symbol", func(r *broker.OrderRequest) { r.Symbol = "" }},
		{"zero quantity", func(r *broker.OrderRequest) { r.Quantity = 0 }},
		{"negative quantity", func(r *broker.OrderRequest) { r.Quantity = -0.1 }},
		{"no stop loss", func(r *broker.OrderRequest) { r.StopLoss = 0 }},
		{"bad side", func(r *broker.OrderRequest) { r.Side = "hold" }},
		{"limit without price", func(r *broker.OrderRequest) { r.Type = "LIMIT"; r.Price = 0 }},
	}
	for _, tc := range bad {
		req := validOrder()
		tc.mut(&req)
		if err := adapter.OrderTest(ctx, req); err == nil {
			t.Errorf("OrderTest(%s) succeeded, want error", tc.name)
		}
	}
	if s.PendingCount() != 0 {
		t.Errorf("OrderTest queued %d commands, want 0", s.PendingCount())
	}
}

func TestPlaceOrderRequiresStopLoss(t *testing.T) {
	s := mustServer(t, false)
	adapter := &Adapter{Server: s, Platform: "mt5", ReadOnly: false}
	req := validOrder()
	req.StopLoss = 0
	if _, err := adapter.PlaceOrder(context.Background(), req); err == nil {
		t.Error("PlaceOrder without stop loss succeeded, want error")
	}
	if s.PendingCount() != 0 {
		t.Errorf("pending = %d, want 0", s.PendingCount())
	}
}

func TestListenAndServeRejectsNonLoopback(t *testing.T) {
	s := mustServer(t, true)
	for _, addr := range []string{
		"0.0.0.0:8765",
		"192.168.1.10:8765",
		"10.0.0.5:8765",
		"[::]:8765",
		":8765",
		"example.com:8765",
		"127.0.0.1:notaport",
		"127.0.0.1",
	} {
		// Validation happens before any socket is opened, so this returns
		// immediately instead of blocking in Serve.
		if err := s.ListenAndServe(addr); err == nil {
			t.Errorf("ListenAndServe(%q) succeeded, want rejection", addr)
		}
	}
	for _, addr := range []string{"127.0.0.1:8765", "localhost:8765", "[::1]:8765"} {
		if err := validateLoopbackAddr(addr); err != nil {
			t.Errorf("validateLoopbackAddr(%q) = %v, want nil", addr, err)
		}
	}
}

func TestStateValidation(t *testing.T) {
	s := mustServer(t, true)
	for _, body := range []string{
		`{"platform":"mt6","symbol":"EURUSD"}`,
		`{"platform":"mt5","symbol":""}`,
		`{"platform":"mt5","symbol":"EURUSD","tick":{"bid":-1,"ask":1}}`,
		`not json`,
	} {
		rec := do(t, s, http.MethodPost, "/mt/state", testToken, body)
		if rec.Code != http.StatusBadRequest {
			t.Errorf("POST /mt/state %s = %d, want 400", body, rec.Code)
		}
	}
	rec := do(t, s, http.MethodPost, "/mt/ack", testToken, `{"ok":true}`)
	if rec.Code != http.StatusBadRequest {
		t.Errorf("ack without id = %d, want 400", rec.Code)
	}
}
