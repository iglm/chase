package trading

import (
	"fmt"
	"math"
	"strings"
	"testing"
	"time"

	"github.com/iglm/chase/internal/trading/broker"
)

// waveCandles builds a deterministic sine market so backtests are
// reproducible without any network or model.
func waveCandles(n int) []broker.Candle {
	out := make([]broker.Candle, n)
	price := 100.0
	for i := 0; i < n; i++ {
		next := 100 + 12*math.Sin(float64(i)/18) + 2.2*math.Sin(float64(i)*2.7) + 1.1*math.Cos(float64(i)*5.3) + float64(i)*0.01
		hi := math.Max(price, next) * 1.004
		lo := math.Min(price, next) * 0.996
		out[i] = broker.Candle{
			Time: time.Unix(int64(1700000000+i*3600), 0).UTC(),
			Open: price, High: hi, Low: lo, Close: next,
			Volume: 1000 + 400*math.Abs(math.Sin(float64(i)/7)),
		}
		price = next
	}
	return out
}

func exampleStrategy() Strategy {
	return Strategy{
		Name: "ema-rsi-ejemplo", Symbols: []string{"BTCUSDT"}, Timeframe: "1h",
		EntryLong: []Rule{
			{Indicator: "ema20", Op: "cross_up", Cross: "ema50"},
			{Indicator: "rsi", Op: "<", Value: 75},
		},
		EntryShort: []Rule{
			{Indicator: "ema20", Op: "cross_down", Cross: "ema50"},
			{Indicator: "rsi", Op: ">", Value: 25},
		},
		StopLossPct: 2, TakeProfitPct: 4, RiskPct: 1,
	}
}

func TestBacktestExampleReal(t *testing.T) {
	res, err := Backtest(exampleStrategy(), waveCandles(600))
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Trades) == 0 {
		t.Fatal("backtest sin operaciones sobre mercado ondulado")
	}
	t.Logf("backtest ejemplo: trades=%d winrate=%.1f%% PF=%.2f maxDD=%.2f%% expectancy=%.3f%% net=%.2f%%",
		len(res.Trades), res.WinRate, res.ProfitFactor, res.MaxDrawdownPct, res.ExpectancyPct, res.NetPct)
	if res.WinRate < 0 || res.WinRate > 100 || res.MaxDrawdownPct < 0 {
		t.Fatalf("métricas fuera de rango: %+v", res)
	}
	if len(res.EquityCurve) != len(res.Trades)+1 {
		t.Fatalf("curva de capital incoherente: %d vs %d trades", len(res.EquityCurve), len(res.Trades))
	}
}

func TestStrategyValidationFailClosed(t *testing.T) {
	s := exampleStrategy()
	s.StopLossPct = 0
	if err := s.Validate(); err == nil {
		t.Fatal("sin stop-loss debe fallar")
	}
	s = exampleStrategy()
	s.EntryLong = []Rule{{Indicator: "magia", Op: ">", Value: 1}}
	if err := s.Validate(); err == nil {
		t.Fatal("indicador inventado debe fallar")
	}
	loaded, err := LoadStrategy("../../strategies/ema-rsi-ejemplo.json")
	if err != nil {
		t.Fatal(err)
	}
	if loaded.Name != "ema-rsi-ejemplo" {
		t.Fatalf("estrategia ejemplo mal cargada: %+v", loaded)
	}
}

func TestRiskVeto(t *testing.T) {
	risk := NewRiskEngine(RiskConfig{Mode: "paper", ReadOnly: true, MaxRiskPerTradePct: 1,
		MaxOrderNotional: 1000, AllowedSymbols: []string{"BTCUSDT"}})
	base := broker.OrderRequest{Symbol: "BTCUSDT", Side: "BUY", Type: "MARKET",
		Quantity: 0.01, Price: 100, StopLoss: 98}
	if err := risk.Validate(base, 10000, true); err != nil {
		t.Fatalf("paper válido vetado: %v", err)
	}
	if err := risk.Validate(base, 10000, false); err == nil {
		t.Fatal("orden real en paper/read-only debe vetarse")
	}
	noSL := base
	noSL.StopLoss = 0
	if err := risk.Validate(noSL, 10000, true); err == nil {
		t.Fatal("sin SL debe vetarse")
	}
	big := base
	big.Quantity = 100
	if err := risk.Validate(big, 10000, true); err == nil {
		t.Fatal("nocional/riesgo excesivo debe vetarse")
	}
	other := base
	other.Symbol = "DOGEUSDT"
	if err := risk.Validate(other, 10000, true); err == nil {
		t.Fatal("fuera de allowlist debe vetarse")
	}
	// Kill switch.
	risk2 := NewRiskEngine(RiskConfig{Mode: "paper", ReadOnly: true, MaxRiskPerTradePct: 1, DailyLossLimitPct: 2})
	risk2.RecordPnL(-2.5)
	if err := risk2.Validate(base, 10000, true); err == nil {
		t.Fatal("kill-switch debe vetar tras pérdida diaria")
	}
	// Live with every limit set passes; missing one vetoes.
	live := NewRiskEngine(RiskConfig{Mode: "live", ReadOnly: false, MaxRiskPerTradePct: 1,
		MaxOrderNotional: 1000, DailyLossLimitPct: 2, AllowedSymbols: []string{"BTCUSDT"}})
	if err := live.Validate(base, 10000, false); err != nil {
		t.Fatalf("live completo vetado: %v", err)
	}
}

func TestPaperTrading(t *testing.T) {
	risk := NewRiskEngine(RiskConfig{Mode: "paper", ReadOnly: true, MaxRiskPerTradePct: 1})
	p := NewPaperAccount(10000)
	msg, err := p.Apply(Decision{Action: "BUY", Entry: 100, StopLoss: 98, TakeProfit: 104}, "BTCUSDT", 100, risk)
	if err != nil || !strings.Contains(msg, "paper: BUY") {
		t.Fatalf("paper apply: %s %v", msg, err)
	}
	if _, closed := p.Mark(101); closed {
		t.Fatal("no debió cerrar a 101")
	}
	msg, closed := p.Mark(104)
	if !closed || p.Balance <= 10000 {
		t.Fatalf("paper TP: %s balance=%.2f", msg, p.Balance)
	}
	t.Log(msg)
}

func TestSnapshotBudgetAndDecision(t *testing.T) {
	snap := Snapshot("BTCUSDT", "1h", waveCandles(300), 10000, "paper")
	toks := EstimateTokens(snap)
	t.Logf("snapshot %d chars ~%d tokens\n%s", len(snap), toks, snap)
	if toks > 300 {
		t.Fatalf("snapshot supera 300 tokens estimados: %d", toks)
	}
	d, err := ParseDecision(`{"action":"BUY","entry":100,"stop_loss":98,"take_profit":104,"confidence":0.7,"reason":"cruce EMA"}`)
	if err != nil || d.Action != "BUY" {
		t.Fatalf("decisión válida rechazada: %+v %v", d, err)
	}
	for _, bad := range []string{
		`{"action":"BUY","entry":100}`,
		`{"action":"MOON","stop_loss":1}`,
		`compra ya sin JSON`,
		`{"action":"BUY","stop_loss":98,"extra":1}`,
	} {
		d, err := ParseDecision(bad)
		if err == nil || d.Action != "HOLD" {
			t.Fatalf("decisión mala no cayó a HOLD: %s -> %+v %v", bad, d, err)
		}
	}
}

func TestLoadCandlesCSV(t *testing.T) {
	var b strings.Builder
	b.WriteString("time,open,high,low,close,volume\n")
	for i := 0; i < 5; i++ {
		fmt.Fprintf(&b, "%d,100,101,99,%d,10\n", 1700000000+i*3600, 100+i)
	}
	cs, err := LoadCandlesCSV(strings.NewReader(b.String()))
	if err != nil || len(cs) != 5 || cs[4].Close != 104 {
		t.Fatalf("csv: %v %+v", err, cs)
	}
}

func TestRiskFromEnvDefaultsSafe(t *testing.T) {
	t.Setenv("TRADING_MODE", "")
	t.Setenv("TRADING_READ_ONLY", "")
	cfg := RiskFromEnv()
	if cfg.Mode != "paper" || !cfg.ReadOnly || cfg.Auto {
		t.Fatalf("defaults inseguros: %+v", cfg)
	}
}
