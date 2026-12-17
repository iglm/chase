package agent

// Trading universal en lenguaje natural (0 tokens):
//   estado trading
//   analiza BTCUSDT 1h · análisis técnico BTCUSDT 4h
//   snapshot trading BTCUSDT 1h
//   backtest ejemplo [BTCUSDT 1h]
// Cálculo local Go; velas públicas Binance sin clave. La orden
// real no existe en el chat y los retiros están bloqueados en
// código. No es asesoría financiera.

import (
	"context"
	"fmt"
	"strings"

	"github.com/iglm/chase/internal/binance"
	"github.com/iglm/chase/internal/trading"
	"github.com/iglm/chase/internal/trading/broker"
	"github.com/iglm/chase/internal/trading/ta"
)

func tradingSymbolTF(msg string) (string, string) {
	symbol, tf := "BTCUSDT", "1h"
	for _, f := range strings.Fields(msg) {
		up := strings.ToUpper(strings.Trim(f, "¿?¡!.,"))
		if strings.HasSuffix(up, "USDT") && len(up) > 4 {
			symbol = up
		}
		if broker.ValidTimeframe(strings.ToLower(up)) {
			tf = strings.ToLower(up)
		}
	}
	return symbol, tf
}

func (a *Agent) tradingCandles(symbol, tf string, limit int) ([]broker.Candle, error) {
	client, err := binance.FromEnvClient()
	if err != nil {
		return nil, err
	}
	adapter, err := broker.NewBinanceAdapter(client)
	if err != nil {
		return nil, err
	}
	return adapter.GetCandles(context.Background(), symbol, tf, limit)
}

func (a *Agent) tradingAnswer(msg string) (Reply, bool) {
	low := normLow(strings.TrimSpace(msg))
	det := func(s string) (Reply, bool) { return Reply{Text: s, Route: "tool"}, true }
	isTrading := low == "trading" || strings.Contains(low, "estado trading") ||
		strings.Contains(low, "snapshot trading") ||
		strings.Contains(low, "analisis tecnico") || strings.Contains(low, "análisis técnico") ||
		strings.HasPrefix(low, "analiza ") && strings.Contains(low, "usdt") ||
		strings.HasPrefix(low, "backtest")
	if !isTrading {
		return Reply{}, false
	}
	cfg := trading.RiskFromEnv()
	switch {
	case low == "estado trading" || low == "trading" || strings.Contains(low, "estado de trading"):
		return det(fmt.Sprintf("📈 Trading Chase: modo=%s solo_lectura=%v auto=%v (copiloto por defecto)\n"+
			"Riesgo máx/operación=%.2f%% · nocional máx=%.2f · kill-switch pérdida diaria=%.2f%% · símbolos=%v\n"+
			"Prueba: «analiza BTCUSDT 1h», «snapshot trading BTCUSDT 1h», «backtest ejemplo». Todo a 0 tokens; orden real no existe en el chat y retiros nunca. No es asesoría financiera. Guía: docs/TRADING.md",
			cfg.Mode, cfg.ReadOnly, cfg.Auto, cfg.MaxRiskPerTradePct, cfg.MaxOrderNotional,
			cfg.DailyLossLimitPct, cfg.AllowedSymbols))
	case strings.Contains(low, "snapshot"):
		symbol, tf := tradingSymbolTF(msg)
		candles, err := a.tradingCandles(symbol, tf, 300)
		if err != nil {
			return det("🟡 No pude leer velas públicas: " + shortErr(err))
		}
		snap := trading.Snapshot(symbol, tf, candles, 10000, cfg.Mode)
		return det(fmt.Sprintf("📈 Snapshot técnico (~%d tokens estimados, cálculo local 0 tokens):\n%s",
			trading.EstimateTokens(snap), snap))
	case strings.HasPrefix(low, "backtest"):
		symbol, tf := tradingSymbolTF(msg)
		candles, err := a.tradingCandles(symbol, tf, 1000)
		if err != nil {
			return det("🟡 No pude leer velas públicas: " + shortErr(err))
		}
		strat := trading.Strategy{
			Name: "ema-rsi-ejemplo", Symbols: []string{symbol}, Timeframe: tf,
			EntryLong: []trading.Rule{
				{Indicator: "ema20", Op: "cross_up", Cross: "ema50"},
				{Indicator: "rsi", Op: "<", Value: 75},
			},
			EntryShort: []trading.Rule{
				{Indicator: "ema20", Op: "cross_down", Cross: "ema50"},
				{Indicator: "rsi", Op: ">", Value: 25},
			},
			StopLossPct: 2, TakeProfitPct: 4, RiskPct: 1,
		}
		res, err := trading.Backtest(strat, candles)
		if err != nil {
			return det("🟡 Backtest no corrió: " + shortErr(err))
		}
		sharpe := "sin dato (≥2 operaciones con dispersión)"
		if res.SharpeOK {
			sharpe = fmt.Sprintf("%.2f", res.SharpePerTrade)
		}
		return det(fmt.Sprintf("📈 Backtest ema-rsi-ejemplo %s %s (%d velas públicas, 0 tokens, con costos):\n"+
			"operaciones=%d · win rate neto=%.1f%% · profit factor neto=%.2f · max drawdown=%.2f%% · expectancy neta=%.3f%%/operación · equity compuesta neta=%.2f%% (bruta %.2f%%, costos totales %.2f%%) · Sharpe por operación=%s\n"+
			"Supuestos: %s\n"+
			"Pasado simulado, no promesa ni asesoría financiera. Tu estrategia propia: strategies/*.json con costs declarados (docs/TRADING.md).",
			symbol, tf, len(candles), len(res.Trades), res.WinRate, res.ProfitFactor,
			res.MaxDrawdownPct, res.ExpectancyPct, res.NetPct, res.GrossNetPct, res.TotalCostPct, sharpe, res.Assumptions))
	default: // analiza / análisis técnico
		symbol, tf := tradingSymbolTF(msg)
		candles, err := a.tradingCandles(symbol, tf, 300)
		if err != nil {
			return det("🟡 No pude leer velas públicas: " + shortErr(err))
		}
		s := ta.Analyze(candles)
		var b strings.Builder
		fmt.Fprintf(&b, "📈 %s %s · cierre=%.4f · tendencia=%s (0 tokens)\n", symbol, tf, s.Close, s.Trend)
		fmt.Fprintf(&b, "RSI14=%.1f · MACD hist=%.4f · ADX14=%.1f · ATR14=%.4f · VWAP=%.4f · vol rel=%.2f\n",
			s.RSI, s.MACDHist, s.ADX, s.ATR, s.VWAP, s.RelVol)
		fmt.Fprintf(&b, "EMA20=%.4f · EMA50=%.4f · SMA20=%.4f · Bollinger=[%.4f, %.4f] · divergencia=%s\n",
			s.EMA20, s.EMA50, s.SMA20, s.BollLower, s.BollUpper, s.Divergence)
		if len(s.Patterns) > 0 {
			fmt.Fprintf(&b, "Patrones última vela: %s\n", strings.Join(s.Patterns, ", "))
		}
		for _, l := range s.Supports {
			fmt.Fprintf(&b, "Soporte %.4f (x%d)\n", l.Price, l.Touches)
		}
		for _, l := range s.Resistances {
			fmt.Fprintf(&b, "Resistencia %.4f (x%d)\n", l.Price, l.Touches)
		}
		b.WriteString("Análisis técnico local, no asesoría financiera.")
		return det(b.String())
	}
}
