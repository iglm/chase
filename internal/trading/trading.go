// Package trading is Chase's universal trading and technical
// analysis engine: pure Go standard library, 0 model tokens for
// calculation, analysis, backtesting, paper trading and risk.
//
// Safety is enforced in code, never in prompts:
//   - Default mode is paper + read-only; live orders are vetoed.
//   - Withdrawal endpoints do not exist in any adapter contract.
//   - The risk engine vetoes any order without stop-loss, outside
//     the symbol allowlist, above per-trade risk/notional caps, or
//     after the daily-loss kill switch trips.
//   - An AI model, when used at all, only receives a compressed
//     technical snapshot (~150-300 tokens) and returns strict JSON;
//     it can never bypass the risk veto.
//
// This is technical/experimental software, not financial advice.
package trading

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"os"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/iglm/chase/internal/trading/broker"
	"github.com/iglm/chase/internal/trading/ta"
)

// ---------- Declarative strategies (strategies/*.json) ----------

// Rule is one declarative condition over local indicators.
// Indicator: rsi|adx|relvol|close|macd_hist|atr|ema20|ema50|sma20
// Op: < <= > >= == cross_up cross_down (cross vs Value series:
// ema20/ema50/sma20/close). Value is the threshold, or unused for
// cross rules where Cross names the other series.
type Rule struct {
	Indicator string  `json:"indicator"`
	Op        string  `json:"op"`
	Value     float64 `json:"value,omitempty"`
	Cross     string  `json:"cross,omitempty"`
}

// Strategy is a user-defined strategy: no Chase source changes
// needed. Mode "deterministic" (default) never calls a model;
// "hybrid" may ask a model with the compressed snapshot, still
// behind the risk veto.
type Strategy struct {
	Name          string      `json:"name"`
	Symbols       []string    `json:"symbols"`
	Timeframe     string      `json:"timeframe"`
	Mode          string      `json:"mode,omitempty"` // deterministic|hybrid
	EntryLong     []Rule      `json:"entry_long"`
	EntryShort    []Rule      `json:"entry_short,omitempty"`
	ExitRules     []Rule      `json:"exit,omitempty"`
	StopLossPct   float64     `json:"stop_loss_pct"`
	TakeProfitPct float64     `json:"take_profit_pct"`
	RiskPct       float64     `json:"risk_pct,omitempty"` // % equity risked per trade
	Costs         *PaperCosts `json:"costs,omitempty"`    // nil = DefaultPaperCosts conservadores declarados
}

// EffectiveCosts devuelve los costos que el backtest aplicará:
// los declarados en la estrategia o, si no hay, los
// conservadores por defecto. Nunca cero en silencio.
func (s Strategy) EffectiveCosts() PaperCosts {
	if s.Costs != nil {
		return *s.Costs
	}
	return DefaultPaperCosts
}

// Validate checks a strategy fail-closed.
func (s Strategy) Validate() error {
	if strings.TrimSpace(s.Name) == "" {
		return fmt.Errorf("estrategia sin nombre")
	}
	if len(s.Symbols) == 0 {
		return fmt.Errorf("estrategia %s sin símbolos", s.Name)
	}
	if !broker.ValidTimeframe(s.Timeframe) {
		return fmt.Errorf("temporalidad inválida %q (1m..1w)", s.Timeframe)
	}
	if s.Mode != "" && s.Mode != "deterministic" && s.Mode != "hybrid" {
		return fmt.Errorf("modo debe ser deterministic o hybrid")
	}
	if len(s.EntryLong) == 0 && len(s.EntryShort) == 0 {
		return fmt.Errorf("estrategia %s sin reglas de entrada", s.Name)
	}
	if s.StopLossPct <= 0 {
		return fmt.Errorf("estrategia %s: stop_loss_pct obligatorio > 0", s.Name)
	}
	if s.TakeProfitPct < 0 || s.RiskPct < 0 || s.RiskPct > 10 {
		return fmt.Errorf("estrategia %s: take_profit_pct/risk_pct fuera de rango", s.Name)
	}
	if s.Costs != nil {
		if err := s.Costs.Validate(); err != nil {
			return fmt.Errorf("estrategia %s: %w", s.Name, err)
		}
	}
	for _, rules := range [][]Rule{s.EntryLong, s.EntryShort, s.ExitRules} {
		for _, r := range rules {
			if !validRule(r) {
				return fmt.Errorf("regla inválida: %+v", r)
			}
		}
	}
	return nil
}

func validRule(r Rule) bool {
	switch r.Indicator {
	case "rsi", "adx", "relvol", "close", "macd_hist", "atr", "ema20", "ema50", "sma20", "vwap":
	default:
		return false
	}
	switch r.Op {
	case "<", "<=", ">", ">=", "==":
		return true
	case "cross_up", "cross_down":
		switch r.Cross {
		case "ema20", "ema50", "sma20", "close", "vwap":
			return true
		}
	}
	return false
}

// LoadStrategy reads and validates one strategies/*.json file.
func LoadStrategy(path string) (Strategy, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return Strategy{}, err
	}
	var s Strategy
	dec := json.NewDecoder(strings.NewReader(string(b)))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&s); err != nil {
		return Strategy{}, fmt.Errorf("estrategia %s: %w", path, err)
	}
	if err := s.Validate(); err != nil {
		return Strategy{}, err
	}
	return s, nil
}

// series returns the indicator series for a rule name.
func series(candles []broker.Candle, name string) []float64 {
	closes := make([]float64, len(candles))
	for i, c := range candles {
		closes[i] = c.Close
	}
	switch name {
	case "close":
		return closes
	case "rsi":
		return ta.RSI(candles, 14)
	case "adx":
		return ta.ADX(candles, 14)
	case "relvol":
		return ta.RelativeVolume(candles, 20)
	case "macd_hist":
		_, _, h := ta.MACD(candles, 12, 26, 9)
		return h
	case "atr":
		return ta.ATR(candles, 14)
	case "ema20":
		return ta.EMA(closes, 20)
	case "ema50":
		return ta.EMA(closes, 50)
	case "sma20":
		return ta.SMA(closes, 20)
	case "vwap":
		return ta.VWAP(candles)
	}
	return nil
}

// evalRules reports whether every rule holds at candle index i.
func evalRules(candles []broker.Candle, rules []Rule, i int) bool {
	if len(rules) == 0 || i < 0 || i >= len(candles) {
		return false
	}
	cache := map[string][]float64{}
	get := func(name string) []float64 {
		if v, ok := cache[name]; ok {
			return v
		}
		v := series(candles, name)
		cache[name] = v
		return v
	}
	for _, r := range rules {
		s := get(r.Indicator)
		if i >= len(s) || math.IsNaN(s[i]) {
			return false
		}
		v := s[i]
		switch r.Op {
		case "<":
			if !(v < r.Value) {
				return false
			}
		case "<=":
			if !(v <= r.Value) {
				return false
			}
		case ">":
			if !(v > r.Value) {
				return false
			}
		case ">=":
			if !(v >= r.Value) {
				return false
			}
		case "==":
			if v != r.Value {
				return false
			}
		case "cross_up", "cross_down":
			if i == 0 {
				return false
			}
			o := get(r.Cross)
			if i >= len(o) || math.IsNaN(s[i-1]) || math.IsNaN(o[i]) || math.IsNaN(o[i-1]) {
				return false
			}
			if r.Op == "cross_up" && !(s[i-1] <= o[i-1] && v > o[i]) {
				return false
			}
			if r.Op == "cross_down" && !(s[i-1] >= o[i-1] && v < o[i]) {
				return false
			}
		default:
			return false
		}
	}
	return true
}

// Signal is the deterministic decision at the last candle.
type Signal struct {
	Action string // BUY|SELL|HOLD
	Reason string
}

// EvaluateStrategy checks entry rules at the last candle (0 tokens).
func EvaluateStrategy(s Strategy, candles []broker.Candle) Signal {
	if len(candles) == 0 {
		return Signal{"HOLD", "sin velas"}
	}
	i := len(candles) - 1
	if evalRules(candles, s.EntryLong, i) {
		return Signal{"BUY", "reglas entry_long cumplidas"}
	}
	if evalRules(candles, s.EntryShort, i) {
		return Signal{"SELL", "reglas entry_short cumplidas"}
	}
	return Signal{"HOLD", "ninguna regla de entrada cumplida"}
}

// ---------- Backtesting (0 tokens) ----------

// Trade is one closed simulated trade.
type Trade struct {
	Side        string
	EntryTime   time.Time
	ExitTime    time.Time
	EntryPrice  float64
	ExitPrice   float64
	GrossPnLPct float64 // bruto, antes de costos
	CostPct     float64 // costo ida y vuelta, % del nocional de entrada
	PnLPct      float64 // neto tras costos declarados
	Reason      string  // sl|tp|exit|end
}

// BacktestResult carries real metrics over the compounded
// equity curve, net of declared costs.
type BacktestResult struct {
	Strategy       string
	Trades         []Trade
	WinRate        float64
	ProfitFactor   float64
	MaxDrawdownPct float64 // caída pico-valle de la equity compuesta, puntos %
	ExpectancyPct  float64 // media del retorno neto % por operación
	NetPct         float64 // equity compuesta final, % (no suma de %)
	GrossNetPct    float64 // equity compuesta bruta, antes de costos
	TotalCostPct   float64 // suma de costos por operación, % del nocional de cada entrada
	SharpePerTrade float64 // ver SharpeNote; válido solo si SharpeOK
	SharpeOK       bool
	Costs          PaperCosts
	Assumptions    string
	EquityCurve    []float64 // % compuesta acumulada, empieza en 0
}

// Backtest simulates a strategy candle by candle: entry at the
// close where rules fire, SL/TP checked intrabar (SL first when
// both touch: pessimistic), exit rules at close. One position at
// a time. Costs ARE modelled: the strategy's declared costs or
// DefaultPaperCosts (conservative, declared in Assumptions).
// Equity compounds per trade; Sharpe is per-trade, rf=0, not
// annualized (SharpeNote). Past simulation, not a promise.
func Backtest(s Strategy, candles []broker.Candle) (BacktestResult, error) {
	if err := s.Validate(); err != nil {
		return BacktestResult{}, err
	}
	costs := s.EffectiveCosts()
	res := BacktestResult{Strategy: s.Name, EquityCurve: []float64{0}, Costs: costs,
		Assumptions: costs.Describe() + "; equity compuesta por operación (Π(1+r)−1, no suma de %); " + SharpeNote + "; una posición a la vez, SL antes que TP si ambos tocan (pesimista)."}
	type pos struct {
		side  string
		entry float64
		sl    float64
		tp    float64
		t     time.Time
	}
	var open *pos
	factor, grossFactor := 1.0, 1.0
	peak := 0.0
	closeTrade := func(i int, price float64, reason string) {
		gross := (price - open.entry) / open.entry * 100
		if open.side == "SELL" {
			gross = -gross
		}
		costPct := costs.RoundTripCostPct(open.entry, price)
		pnl := gross - costPct
		res.Trades = append(res.Trades, Trade{
			Side: open.side, EntryTime: open.t, ExitTime: candles[i].Time,
			EntryPrice: open.entry, ExitPrice: price,
			GrossPnLPct: gross, CostPct: costPct, PnLPct: pnl, Reason: reason,
		})
		factor *= 1 + pnl/100
		grossFactor *= 1 + gross/100
		equity := (factor - 1) * 100
		res.EquityCurve = append(res.EquityCurve, equity)
		if equity > peak {
			peak = equity
		}
		if dd := peak - equity; dd > res.MaxDrawdownPct {
			res.MaxDrawdownPct = dd
		}
		open = nil
	}
	for i, c := range candles {
		if open != nil {
			hitSL := (open.side == "BUY" && c.Low <= open.sl) || (open.side == "SELL" && c.High >= open.sl)
			hitTP := open.tp > 0 && ((open.side == "BUY" && c.High >= open.tp) || (open.side == "SELL" && c.Low <= open.tp))
			switch {
			case hitSL:
				closeTrade(i, open.sl, "sl")
			case hitTP:
				closeTrade(i, open.tp, "tp")
			case len(s.ExitRules) > 0 && evalRules(candles, s.ExitRules, i):
				closeTrade(i, c.Close, "exit")
			}
			continue
		}
		sig := Signal{"HOLD", ""}
		if evalRules(candles, s.EntryLong, i) {
			sig.Action = "BUY"
		} else if evalRules(candles, s.EntryShort, i) {
			sig.Action = "SELL"
		}
		if sig.Action == "HOLD" || c.Close <= 0 {
			continue
		}
		p := &pos{side: sig.Action, entry: c.Close, t: c.Time}
		if sig.Action == "BUY" {
			p.sl = c.Close * (1 - s.StopLossPct/100)
			if s.TakeProfitPct > 0 {
				p.tp = c.Close * (1 + s.TakeProfitPct/100)
			}
		} else {
			p.sl = c.Close * (1 + s.StopLossPct/100)
			if s.TakeProfitPct > 0 {
				p.tp = c.Close * (1 - s.TakeProfitPct/100)
			}
		}
		open = p
	}
	if open != nil && len(candles) > 0 {
		closeTrade(len(candles)-1, candles[len(candles)-1].Close, "end")
	}
	res.NetPct = (factor - 1) * 100
	res.GrossNetPct = (grossFactor - 1) * 100
	if n := len(res.Trades); n > 0 {
		wins, grossWin, grossLoss, sumNet := 0, 0.0, 0.0, 0.0
		var rets []float64
		for _, t := range res.Trades {
			rets = append(rets, t.PnLPct)
			sumNet += t.PnLPct
			res.TotalCostPct += t.CostPct
			if t.PnLPct > 0 {
				wins++
				grossWin += t.PnLPct
			} else {
				grossLoss -= t.PnLPct
			}
		}
		res.WinRate = float64(wins) / float64(n) * 100
		res.ExpectancyPct = sumNet / float64(n)
		res.SharpePerTrade, res.SharpeOK = SharpePerTrade(rets)
		if grossLoss > 0 {
			res.ProfitFactor = grossWin / grossLoss
		} else if grossWin > 0 {
			res.ProfitFactor = math.Inf(1)
		}
	}
	return res, nil
}

// LoadCandlesCSV reads time,open,high,low,close,volume CSV
// (time unix seconds or RFC3339; header optional).
func LoadCandlesCSV(r io.Reader) ([]broker.Candle, error) {
	rows, err := csv.NewReader(r).ReadAll()
	if err != nil {
		return nil, err
	}
	var out []broker.Candle
	for _, row := range rows {
		if len(row) < 5 {
			continue
		}
		nums := make([]float64, 5)
		ok := true
		for j := 1; j <= 5 && j < len(row); j++ {
			v, err := strconv.ParseFloat(strings.TrimSpace(row[j]), 64)
			if err != nil {
				ok = false
				break
			}
			nums[j-1] = v
		}
		if !ok {
			continue // header
		}
		var t time.Time
		if ts, err := strconv.ParseInt(strings.TrimSpace(row[0]), 10, 64); err == nil {
			if ts > 1e12 {
				t = time.UnixMilli(ts).UTC()
			} else {
				t = time.Unix(ts, 0).UTC()
			}
		} else if parsed, err := time.Parse(time.RFC3339, strings.TrimSpace(row[0])); err == nil {
			t = parsed
		}
		vol := 0.0
		if len(row) > 5 {
			vol, _ = strconv.ParseFloat(strings.TrimSpace(row[5]), 64)
		}
		out = append(out, broker.Candle{Time: t, Open: nums[0], High: nums[1], Low: nums[2], Close: nums[3], Volume: vol})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Time.Before(out[j].Time) })
	if len(out) == 0 {
		return nil, fmt.Errorf("CSV sin velas válidas")
	}
	return out, nil
}

// ---------- Paper trading (0 tokens, default mode) ----------

// PaperAccount is a virtual account fed with real prices.
// Costs are the declared conservative defaults: closing a paper
// position pays spread/commission/slippage like the ledger.
type PaperAccount struct {
	Balance        float64
	InitialBalance float64
	Costs          PaperCosts
	Position       *PaperPosition
	Trades         []Trade
}

// PaperPosition is one open virtual position.
type PaperPosition struct {
	Symbol string
	Side   string
	Qty    float64
	Entry  float64
	SL     float64
	TP     float64
}

// NewPaperAccount starts paper trading with a virtual balance.
func NewPaperAccount(balance float64) *PaperAccount {
	if balance <= 0 {
		balance = 10000
	}
	return &PaperAccount{Balance: balance, InitialBalance: balance, Costs: DefaultPaperCosts}
}

// Apply validates through the risk engine, then opens/closes the
// virtual position at price. HOLD is a no-op. It never touches a
// real broker.
func (p *PaperAccount) Apply(d Decision, symbol string, price float64, risk *RiskEngine) (string, error) {
	if d.Action == "HOLD" {
		return "paper: HOLD, sin cambios", nil
	}
	if price <= 0 {
		return "", fmt.Errorf("precio inválido")
	}
	if p.Position != nil {
		return "", fmt.Errorf("paper: ya hay posición abierta en %s", p.Position.Symbol)
	}
	entry := d.Entry
	if entry <= 0 {
		entry = price
	}
	req := broker.OrderRequest{Symbol: symbol, Side: d.Action, Type: "MARKET",
		Price: entry, StopLoss: d.StopLoss, TakeProfit: d.TakeProfit}
	// Quantity from risk: risk amount / distance to SL.
	dist := math.Abs(entry - d.StopLoss)
	if dist <= 0 {
		return "", fmt.Errorf("paper: stop-loss obligatorio y distinto de la entrada")
	}
	riskAmt := p.Balance * risk.cfg.MaxRiskPerTradePct / 100
	req.Quantity = riskAmt / dist
	if err := risk.Validate(req, p.Balance, true); err != nil {
		return "", err
	}
	p.Position = &PaperPosition{Symbol: symbol, Side: d.Action, Qty: req.Quantity,
		Entry: entry, SL: d.StopLoss, TP: d.TakeProfit}
	return fmt.Sprintf("paper: %s %s qty=%.6f @ %.4f SL=%.4f TP=%.4f (saldo virtual %.2f)",
		d.Action, symbol, req.Quantity, entry, d.StopLoss, d.TakeProfit, p.Balance), nil
}

// Mark checks SL/TP against a live price and closes virtually.
func (p *PaperAccount) Mark(price float64) (string, bool) {
	if p.Position == nil || price <= 0 {
		return "", false
	}
	pos := p.Position
	hitSL := (pos.Side == "BUY" && price <= pos.SL) || (pos.Side == "SELL" && price >= pos.SL)
	hitTP := pos.TP > 0 && ((pos.Side == "BUY" && price >= pos.TP) || (pos.Side == "SELL" && price <= pos.TP))
	if !hitSL && !hitTP {
		return "", false
	}
	exit, reason := pos.SL, "sl"
	if hitTP && !hitSL {
		exit, reason = pos.TP, "tp"
	}
	gross, costTotal, pnl, err := PaperTradePnL(pos.Side, pos.Qty, pos.Entry, exit, p.Costs)
	if err != nil {
		return "", false
	}
	p.Balance += pnl
	notional := pos.Entry * pos.Qty
	p.Trades = append(p.Trades, Trade{Side: pos.Side, EntryPrice: pos.Entry,
		ExitPrice: exit, GrossPnLPct: gross / notional * 100,
		CostPct: costTotal / notional * 100, PnLPct: pnl / notional * 100, Reason: reason})
	p.Position = nil
	return fmt.Sprintf("paper: cierre %s @ %.4f PnL neto tras costos=%.2f (bruto %.2f, costos %.2f) saldo=%.2f. %s.",
		reason, exit, pnl, gross, costTotal, p.Balance, p.Costs.Describe()), true
}
