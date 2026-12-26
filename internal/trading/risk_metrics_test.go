package trading

import (
	"math"
	"testing"
)

func almostEqual(a, b, tol float64) bool {
	return math.Abs(a-b) <= tol
}

func TestHistoricalVaRAndCVaR(t *testing.T) {
	// 20 retornos desordenados; al ordenar: -0.10, -0.06, -0.05, -0.04, ...
	returns := []float64{
		0.03, -0.01, 0.02, -0.10, 0.01,
		-0.02, 0.04, 0.00, -0.06, 0.01,
		0.02, -0.05, 0.03, -0.04, 0.02,
		0.01, 0.00, 0.02, 0.01, 0.03,
	}
	orig := append([]float64(nil), returns...)

	// alpha = 0.90 -> cola de 2 elementos: -0.10, -0.06
	var90, err := HistoricalVaR(returns, 0.90)
	if err != nil {
		t.Fatalf("HistoricalVaR(0.90) error inesperado: %v", err)
	}
	if !almostEqual(var90, 0.06, 1e-9) {
		t.Fatalf("VaR90 esperado 0.06, obtenido %v", var90)
	}

	cvar90, err := HistoricalCVaR(returns, 0.90)
	if err != nil {
		t.Fatalf("HistoricalCVaR(0.90) error inesperado: %v", err)
	}
	if !almostEqual(cvar90, 0.08, 1e-9) {
		t.Fatalf("CVaR90 esperado 0.08, obtenido %v", cvar90)
	}
	if cvar90 < var90 {
		t.Fatalf("CVaR (%v) debe ser >= VaR (%v)", cvar90, var90)
	}

	// alpha = 0.95 -> cola de 1 elemento: -0.10
	var95, err := HistoricalVaR(returns, 0.95)
	if err != nil {
		t.Fatalf("HistoricalVaR(0.95) error inesperado: %v", err)
	}
	cvar95, err := HistoricalCVaR(returns, 0.95)
	if err != nil {
		t.Fatalf("HistoricalCVaR(0.95) error inesperado: %v", err)
	}
	if !almostEqual(var95, 0.10, 1e-9) || !almostEqual(cvar95, 0.10, 1e-9) {
		t.Fatalf("VaR95/CVaR95 esperados 0.10/0.10, obtenidos %v/%v", var95, cvar95)
	}

	// Verificar que no se muta el slice de entrada.
	for i := range returns {
		if returns[i] != orig[i] {
			t.Fatalf("el slice returns fue mutado en el índice %d", i)
		}
	}

	// Retorno único positivo -> pérdida negativa (ganancia en la cola).
	vSingle, err := HistoricalVaR([]float64{0.02}, 0.95)
	if err != nil || !almostEqual(vSingle, -0.02, 1e-9) {
		t.Fatalf("VaR retorno único esperado (-0.02, nil), obtenido (%v, %v)", vSingle, err)
	}
}

func TestHistoricalVaRInvalidInputs(t *testing.T) {
	cases := []struct {
		name    string
		returns []float64
		alpha   float64
	}{
		{name: "vacío", returns: nil, alpha: 0.95},
		{name: "alpha cero", returns: []float64{-0.01, 0.02}, alpha: 0},
		{name: "alpha negativo", returns: []float64{-0.01, 0.02}, alpha: -0.5},
		{name: "alpha uno", returns: []float64{-0.01, 0.02}, alpha: 1},
		{name: "alpha mayor que uno", returns: []float64{-0.01, 0.02}, alpha: 1.05},
		{name: "alpha NaN", returns: []float64{-0.01, 0.02}, alpha: math.NaN()},
		{name: "alpha Inf", returns: []float64{-0.01, 0.02}, alpha: math.Inf(1)},
		{name: "return NaN", returns: []float64{-0.01, math.NaN()}, alpha: 0.95},
		{name: "return -Inf", returns: []float64{-0.01, math.Inf(-1)}, alpha: 0.95},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := HistoricalVaR(tc.returns, tc.alpha); err == nil {
				t.Fatalf("HistoricalVaR debía fallar para %s", tc.name)
			}
			if _, err := HistoricalCVaR(tc.returns, tc.alpha); err == nil {
				t.Fatalf("HistoricalCVaR debía fallar para %s", tc.name)
			}
		})
	}
}

func TestSharpeAnnualized(t *testing.T) {
	// Excesos respecto a rf=0.01: [0.00, 0.02, 0.04]
	// media = 0.02, var muestral = ((0.02^2 + 0 + 0.02^2) / 2) = 0.0004, std = 0.02
	// ratio por período = 1.0
	returns := []float64{0.01, 0.03, 0.05}

	gotStocks := SharpeAnnualized(returns, 0.01, 252)
	wantStocks := math.Sqrt(252)
	if !almostEqual(gotStocks, wantStocks, 1e-9) {
		t.Fatalf("Sharpe acciones (252) esperado %v, obtenido %v", wantStocks, gotStocks)
	}

	gotCrypto := SharpeAnnualized(returns, 0.01, 365)
	wantCrypto := math.Sqrt(365)
	if !almostEqual(gotCrypto, wantCrypto, 1e-9) {
		t.Fatalf("Sharpe cripto (365) esperado %v, obtenido %v", wantCrypto, gotCrypto)
	}

	// Caso negativo: rf por encima de la media.
	gotNeg := SharpeAnnualized(returns, 0.05, 252)
	wantNeg := -math.Sqrt(252)
	if !almostEqual(gotNeg, wantNeg, 1e-9) {
		t.Fatalf("Sharpe negativo esperado %v, obtenido %v", wantNeg, gotNeg)
	}
}

func TestSharpeAnnualizedEdgeCases(t *testing.T) {
	cases := []struct {
		name           string
		returns        []float64
		rf             float64
		periodsPerYear int
	}{
		{name: "vacío", returns: nil, rf: 0, periodsPerYear: 252},
		{name: "un retorno", returns: []float64{0.01}, rf: 0, periodsPerYear: 252},
		{name: "varianza cero", returns: []float64{0.01, 0.01, 0.01}, rf: 0, periodsPerYear: 252},
		{name: "periodos cero", returns: []float64{0.01, 0.02}, rf: 0, periodsPerYear: 0},
		{name: "periodos negativo", returns: []float64{0.01, 0.02}, rf: 0, periodsPerYear: -10},
		{name: "rf NaN", returns: []float64{0.01, 0.02}, rf: math.NaN(), periodsPerYear: 252},
		{name: "return Inf", returns: []float64{0.01, math.Inf(1)}, rf: 0, periodsPerYear: 252},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := SharpeAnnualized(tc.returns, tc.rf, tc.periodsPerYear); got != 0 {
				t.Fatalf("SharpeAnnualized(%s) esperado 0, obtenido %v", tc.name, got)
			}
		})
	}
}
