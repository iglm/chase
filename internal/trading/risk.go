package trading

import (
	"encoding/json"
	"fmt"
	"math"
	"os"
	"strconv"
	"strings"
	"sync"

	"github.com/iglm/chase/internal/trading/broker"
	"github.com/iglm/chase/internal/trading/ta"
)

// RiskConfig: safe defaults are paper + read-only + copilot.
// Live trading requires every limit set explicitly; missing
// limits veto live orders (fail closed).
type RiskConfig struct {
	Mode               string // paper (default) | live
	ReadOnly           bool   // default true
	Auto               bool   // default false = copilot
	MaxRiskPerTradePct float64
	MaxOrderNotional   float64
	DailyLossLimitPct  float64 // kill switch
	AllowedSymbols     []string
}

// RiskFromEnv reads TRADING_* variables with safe defaults.
func RiskFromEnv() RiskConfig {
	cfg := RiskConfig{Mode: "paper", ReadOnly: true, MaxRiskPerTradePct: 1}
	if v := strings.ToLower(strings.TrimSpace(os.Getenv("TRADING_MODE"))); v == "live" {
		cfg.Mode = "live"
	}
	if v := strings.ToLower(strings.TrimSpace(os.Getenv("TRADING_READ_ONLY"))); v == "false" || v == "0" || v == "no" {
		cfg.ReadOnly = false
	}
	if v := strings.ToLower(strings.TrimSpace(os.Getenv("TRADING_AUTO"))); v == "true" || v == "1" || v == "yes" {
		cfg.Auto = true
	}
	parse := func(name string, dst *float64) {
		if v, err := strconv.ParseFloat(strings.TrimSpace(os.Getenv(name)), 64); err == nil && v > 0 {
			*dst = v
		}
	}
	parse("TRADING_MAX_RISK_PER_TRADE_PCT", &cfg.MaxRiskPerTradePct)
	parse("TRADING_MAX_ORDER_NOTIONAL", &cfg.MaxOrderNotional)
	parse("TRADING_DAILY_LOSS_LIMIT_PCT", &cfg.DailyLossLimitPct)
	for _, s := range strings.Split(os.Getenv("TRADING_ALLOWED_SYMBOLS"), ",") {
		if s = strings.ToUpper(strings.TrimSpace(s)); s != "" {
			cfg.AllowedSymbols = append(cfg.AllowedSymbols, s)
		}
	}
	return cfg
}

// RiskEngine has absolute veto power, in Go, never delegated to a
// model. It also tracks the daily-loss kill switch.
type RiskEngine struct {
	cfg        RiskConfig
	mu         sync.Mutex
	dayLossPct float64
	killed     bool
}

// NewRiskEngine builds the veto engine.
func NewRiskEngine(cfg RiskConfig) *RiskEngine {
	if cfg.Mode == "" {
		cfg.Mode = "paper"
	}
	if cfg.MaxRiskPerTradePct <= 0 {
		cfg.MaxRiskPerTradePct = 1
	}
	return &RiskEngine{cfg: cfg}
}

// Config returns the active configuration (no secrets in it).
func (r *RiskEngine) Config() RiskConfig { return r.cfg }

// RecordPnL feeds realized PnL % of equity into the kill switch.
func (r *RiskEngine) RecordPnL(pnlPct float64) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if pnlPct < 0 {
		r.dayLossPct -= pnlPct
	}
	if r.cfg.DailyLossLimitPct > 0 && r.dayLossPct >= r.cfg.DailyLossLimitPct {
		r.killed = true
	}
}

// Validate vetoes an order. paper=true validates a virtual order
// (still requires SL, allowlist when set, risk and notional caps);
// paper=false additionally requires live mode, read-only off, all
// limits configured and the kill switch untripped.
func (r *RiskEngine) Validate(req broker.OrderRequest, equity float64, paper bool) error {
	symbol := strings.ToUpper(strings.TrimSpace(req.Symbol))
	if symbol == "" {
		return fmt.Errorf("riesgo: símbolo vacío")
	}
	if strings.Contains(strings.ToLower(symbol), "withdraw") {
		return fmt.Errorf("riesgo: retiros bloqueados permanentemente")
	}
	side := strings.ToUpper(req.Side)
	if side != "BUY" && side != "SELL" {
		return fmt.Errorf("riesgo: lado debe ser BUY o SELL")
	}
	if req.Quantity <= 0 || req.Price <= 0 {
		return fmt.Errorf("riesgo: cantidad y precio deben ser > 0")
	}
	if req.StopLoss <= 0 {
		return fmt.Errorf("riesgo: orden sin stop-loss vetada")
	}
	if side == "BUY" && req.StopLoss >= req.Price {
		return fmt.Errorf("riesgo: SL de compra debe estar bajo la entrada")
	}
	if side == "SELL" && req.StopLoss <= req.Price {
		return fmt.Errorf("riesgo: SL de venta debe estar sobre la entrada")
	}
	if len(r.cfg.AllowedSymbols) > 0 {
		ok := false
		for _, s := range r.cfg.AllowedSymbols {
			if s == symbol {
				ok = true
			}
		}
		if !ok {
			return fmt.Errorf("riesgo: %s fuera de TRADING_ALLOWED_SYMBOLS", symbol)
		}
	}
	notional := req.Quantity * req.Price
	if r.cfg.MaxOrderNotional > 0 && notional > r.cfg.MaxOrderNotional {
		return fmt.Errorf("riesgo: nocional %.2f supera máximo %.2f", notional, r.cfg.MaxOrderNotional)
	}
	if equity > 0 {
		riskAmt := math.Abs(req.Price-req.StopLoss) * req.Quantity
		if riskAmt > equity*r.cfg.MaxRiskPerTradePct/100 {
			return fmt.Errorf("riesgo: riesgo %.2f supera %.2f%% del equity", riskAmt, r.cfg.MaxRiskPerTradePct)
		}
	}
	r.mu.Lock()
	killed := r.killed
	r.mu.Unlock()
	if killed {
		return fmt.Errorf("riesgo: kill-switch por pérdida diaria activado")
	}
	if !paper {
		if r.cfg.Mode != "live" {
			return fmt.Errorf("riesgo: modo %s, órdenes reales vetadas (TRADING_MODE=paper)", r.cfg.Mode)
		}
		if r.cfg.ReadOnly {
			return fmt.Errorf("riesgo: TRADING_READ_ONLY=true veta órdenes reales")
		}
		if r.cfg.MaxOrderNotional <= 0 || r.cfg.DailyLossLimitPct <= 0 || len(r.cfg.AllowedSymbols) == 0 {
			return fmt.Errorf("riesgo: live exige TRADING_MAX_ORDER_NOTIONAL, TRADING_DAILY_LOSS_LIMIT_PCT y TRADING_ALLOWED_SYMBOLS")
		}
	}
	return nil
}

// ---------- AI decision layer: compressed snapshot + strict JSON ----------

// Decision is the strict model output contract.
type Decision struct {
	Action     string  `json:"action"` // BUY|SELL|HOLD
	Entry      float64 `json:"entry,omitempty"`
	StopLoss   float64 `json:"stop_loss,omitempty"`
	TakeProfit float64 `json:"take_profit,omitempty"`
	Confidence float64 `json:"confidence,omitempty"`
	Reason     string  `json:"reason,omitempty"`
}

// ParseDecision parses strict JSON; anything else fails closed to
// HOLD with an error. Extra fields are rejected.
func ParseDecision(raw string) (Decision, error) {
	raw = strings.TrimSpace(raw)
	raw = strings.TrimPrefix(raw, "```json")
	raw = strings.TrimPrefix(raw, "```")
	raw = strings.TrimSuffix(strings.TrimSpace(raw), "```")
	var d Decision
	dec := json.NewDecoder(strings.NewReader(strings.TrimSpace(raw)))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&d); err != nil {
		return Decision{Action: "HOLD"}, fmt.Errorf("decisión no es JSON estricto: %w", err)
	}
	d.Action = strings.ToUpper(strings.TrimSpace(d.Action))
	switch d.Action {
	case "BUY", "SELL":
		if d.StopLoss <= 0 {
			return Decision{Action: "HOLD"}, fmt.Errorf("decisión %s sin stop_loss: HOLD forzado", d.Action)
		}
	case "HOLD":
	default:
		return Decision{Action: "HOLD"}, fmt.Errorf("acción inválida %q: HOLD forzado", d.Action)
	}
	if d.Confidence < 0 || d.Confidence > 1 {
		return Decision{Action: "HOLD"}, fmt.Errorf("confidence fuera de 0..1: HOLD forzado")
	}
	if len([]rune(d.Reason)) > 200 {
		d.Reason = string([]rune(d.Reason)[:200])
	}
	return d, nil
}

// Snapshot builds the compressed technical block (~150-300
// tokens) a small local or frontier model receives. Go already did
// all calculation locally at 0 tokens; the model only decides.
// The output is hard-capped so token cost stays bounded.
func Snapshot(symbol, timeframe string, candles []broker.Candle, equity float64, mode string) string {
	s := ta.Analyze(candles)
	var b strings.Builder
	fmt.Fprintf(&b, "TRADING SNAPSHOT %s %s mode=%s equity=%.2f\n", symbol, timeframe, mode, equity)
	fmt.Fprintf(&b, "close=%.4f trend=%s rsi14=%.1f macd_hist=%.4f adx14=%.1f atr14=%.4f vwap=%.4f relvol=%.2f\n",
		s.Close, s.Trend, s.RSI, s.MACDHist, s.ADX, s.ATR, s.VWAP, s.RelVol)
	fmt.Fprintf(&b, "ema20=%.4f ema50=%.4f sma20=%.4f boll=[%.4f,%.4f] divergence=%s\n",
		s.EMA20, s.EMA50, s.SMA20, s.BollLower, s.BollUpper, s.Divergence)
	if len(s.Patterns) > 0 {
		fmt.Fprintf(&b, "patterns=%s\n", strings.Join(s.Patterns, ","))
	}
	if len(s.Supports) > 0 {
		fmt.Fprintf(&b, "support=%.4f(x%d)", s.Supports[0].Price, s.Supports[0].Touches)
		if len(s.Supports) > 1 {
			fmt.Fprintf(&b, ",%.4f(x%d)", s.Supports[1].Price, s.Supports[1].Touches)
		}
		b.WriteByte('\n')
	}
	if len(s.Resistances) > 0 {
		fmt.Fprintf(&b, "resistance=%.4f(x%d)", s.Resistances[0].Price, s.Resistances[0].Touches)
		if len(s.Resistances) > 1 {
			fmt.Fprintf(&b, ",%.4f(x%d)", s.Resistances[1].Price, s.Resistances[1].Touches)
		}
		b.WriteByte('\n')
	}
	b.WriteString(`Reply ONLY JSON: {"action":"BUY|SELL|HOLD","entry":0,"stop_loss":0,"take_profit":0,"confidence":0.0,"reason":"brief"}. BUY/SELL require stop_loss.`)
	out := b.String()
	if len(out) > 1200 { // ~300 tokens hard cap
		out = out[:1200]
	}
	return out
}

// EstimateTokens is a rough local estimate (chars/4) used to
// prove the snapshot budget in tests and docs.
func EstimateTokens(s string) int { return (len(s) + 3) / 4 }
