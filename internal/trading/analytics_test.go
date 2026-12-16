package trading

import (
	"math"
	"strings"
	"testing"
	"time"
)

func TestCorrelation(t *testing.T) {
	x := []float64{1, 2, 3, 4, 5}
	y := []float64{2, 4, 6, 8, 10}
	r, err := Pearson(x, y)
	if err != nil || math.Abs(r-1) > 1e-9 {
		t.Errorf("Pearson perfecto = %v, %v", r, err)
	}
	r, err = Pearson(x, []float64{10, 8, 6, 4, 2})
	if err != nil || math.Abs(r+1) > 1e-9 {
		t.Errorf("Pearson inverso = %v, %v", r, err)
	}
	// Spearman con empates y relación monótona no lineal.
	r, err = Spearman([]float64{1, 2, 2, 4}, []float64{1, 4, 4, 16})
	if err != nil || math.Abs(r-1) > 1e-9 {
		t.Errorf("Spearman monótono = %v, %v", r, err)
	}
	if _, err := Pearson([]float64{3, 3, 3}, x[:3]); err == nil {
		t.Error("serie constante debe fallar, no dar 0")
	}
	if _, err := Pearson(x, y[:3]); err == nil {
		t.Error("longitudes distintas deben fallar")
	}
	roll, err := RollingCorrelation(x, y, 3, false)
	if err != nil || !math.IsNaN(roll[0]) || math.Abs(roll[4]-1) > 1e-9 {
		t.Errorf("rodante = %v, %v", roll, err)
	}
	if _, err := LogReturns([]float64{100, 0, 101}); err == nil {
		t.Error("precio 0 debe fallar")
	}
}

func TestTradingWindow(t *testing.T) {
	at := time.Date(2026, 12, 16, 15, 0, 0, 0, time.UTC)
	events := []EconEvent{
		{Time: at.Add(10 * time.Minute), Name: "CPI EE. UU.", Currency: "USD", Impact: "alto", Assets: []string{"XAUUSD", "EURUSD"}},
		{Time: at.Add(5 * time.Hour), Name: "Inventarios EIA", Currency: "USD", Impact: "alto", Assets: []string{"WTI"}},
	}
	if got := TradingWindow(events, at, "XAUUSD", WindowConfig{}); got.Franja != "no_operar" {
		t.Errorf("oro junto a CPI = %v, quiero no_operar (%v)", got.Franja, got.Reasons)
	}
	if got := TradingWindow(events, at, "ADAUSD", WindowConfig{}); got.Franja != "operar" {
		t.Errorf("ADA no afectada = %v, quiero operar", got.Franja)
	}
	if got := TradingWindow(events, at.Add(-90*time.Minute), "EURUSD", WindowConfig{}); got.Franja != "precaucion" {
		t.Errorf("90 min antes de CPI = %v, quiero precaucion", got.Franja)
	}
	if got := TradingWindow(nil, at, "XAUUSD", WindowConfig{}); got.Franja != "precaucion" {
		t.Errorf("sin calendario = %v, quiero precaucion honesta", got.Franja)
	}
	evs, skipped, err := ParseEconEventsCSV(strings.NewReader(
		"fecha_hora,nombre,moneda,impacto,activos\n2026-12-16 15:30,CPI,USD,alto,XAUUSD|EURUSD\nbasura,x,y,z,\n"))
	if err != nil || len(evs) != 1 || skipped != 1 || len(evs[0].Assets) != 2 {
		t.Errorf("csv calendario: %v skipped=%d err=%v", evs, skipped, err)
	}
}

func TestARBaseline(t *testing.T) {
	// Serie con deriva suave y ruido determinista.
	prices := []float64{100}
	for i := 1; i < 80; i++ {
		step := 0.001 + 0.004*math.Sin(float64(i)*0.7)
		prices = append(prices, prices[i-1]*math.Exp(step))
	}
	res, err := ARBaseline(prices, 0)
	if err != nil {
		t.Fatal(err)
	}
	if res.Order < 0 || res.Order > 5 || len(res.Coeffs) != res.Order+1 {
		t.Errorf("orden/coeficientes: %d %v", res.Order, res.Coeffs)
	}
	if !(res.PriceLower95 < res.NextPrice && res.NextPrice < res.PriceUpper95) {
		t.Errorf("intervalo 95 no encierra la predicción: %v %v %v", res.PriceLower95, res.NextPrice, res.PriceUpper95)
	}
	if res.WalkForwardN == 0 || res.WalkForwardMAE <= 0 {
		t.Errorf("walk-forward sin error medido: %+v", res)
	}
	if !strings.Contains(res.Disclaimer, "NO es ARIMA") {
		t.Error("la salida debe declarar que no es ARIMA completo")
	}
	// Serie constante: no explota; sigma 0 e intervalo puntual.
	flat := make([]float64, 30)
	for i := range flat {
		flat[i] = 50
	}
	res, err = ARBaseline(flat, 1)
	if err != nil {
		// Sistema singular declarado también es aceptable y honesto.
		if !strings.Contains(err.Error(), "singular") {
			t.Fatalf("serie constante: err inesperado %v", err)
		}
	} else if res.Sigma != 0 || res.NextPrice != 50 {
		t.Errorf("serie constante: sigma=%v next=%v", res.Sigma, res.NextPrice)
	}
	if _, err := ARBaseline(prices[:10], 1); err == nil {
		t.Error("pocos precios debe fallar")
	}
	if _, err := ARBaseline(prices, 9); err == nil {
		t.Error("orden > 5 debe fallar")
	}
}

func TestPaperLedgerCostsAndKillSwitch(t *testing.T) {
	costs := PaperCosts{SpreadPct: 0.1, CommissionPct: 0.05, SlippagePct: 0.02}
	gross, costTotal, net, err := PaperTradePnL("BUY", 10, 100, 100, costs)
	if err != nil || gross != 0 || costTotal <= 0 || net >= 0 {
		t.Errorf("comprar y vender al mismo precio debe perder por costos: bruto=%v costos=%v neto=%v", gross, costTotal, net)
	}
	risk := NewRiskEngine(RiskConfig{Mode: "paper", ReadOnly: true, MaxRiskPerTradePct: 50, DailyLossLimitPct: 1})
	ledger := NewPaperLedger(10000, costs, risk)
	if err := ledger.Open("XAUUSD", "BUY", 10, 100, 0); err == nil {
		t.Error("sin stop-loss el motor de riesgo debe vetar")
	}
	if err := ledger.Open("XAUUSD", "BUY", 10, 100, 90); err != nil {
		t.Fatal(err)
	}
	rec, err := ledger.Close(80, "sl")
	if err != nil {
		t.Fatal(err)
	}
	if rec.Net >= -200 {
		t.Errorf("neto debe ser peor que el bruto -200 por costos: %v", rec.Net)
	}
	// Pérdida > 1 % del saldo: kill switch activado, no abre más.
	if err := ledger.Open("XAUUSD", "BUY", 1, 100, 90); err == nil || !strings.Contains(err.Error(), "kill-switch") {
		t.Errorf("tras tocar pérdida diaria debe vetar por kill-switch, err=%v", err)
	}
	if !strings.Contains(ledger.Summary(), "tras costos") {
		t.Error("el resumen debe declarar costos")
	}
}
