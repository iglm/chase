package trading

import (
	"math"
	"strings"
	"testing"
)

func almostEq(a, b, tol float64) bool {
	return math.Abs(a-b) <= tol
}

func TestWalkForwardSMACrossoverValidation(t *testing.T) {
	valid := []float64{100, 101, 102, 103, 104, 105, 106, 107, 108, 109}

	cases := []struct {
		name              string
		closes            []float64
		fast, slow        int
		trainLen, testLen int
	}{
		{"fast zero", valid, 0, 3, 5, 2},
		{"fast negative", valid, -1, 3, 5, 2},
		{"slow zero", valid, 1, 0, 5, 2},
		{"fast equals slow", valid, 3, 3, 5, 2},
		{"fast greater than slow", valid, 4, 3, 5, 2},
		{"trainLen equals slow", valid, 2, 4, 4, 2},
		{"trainLen less than slow", valid, 2, 5, 4, 2},
		{"testLen zero", valid, 2, 3, 5, 0},
		{"testLen negative", valid, 2, 3, 5, -2},
		{"insufficient closes", valid[:6], 2, 3, 5, 2},
		{"empty closes", nil, 2, 3, 5, 2},
		{"nan close", []float64{100, 101, math.NaN(), 103, 104, 105, 106}, 2, 3, 4, 2},
		{"inf close", []float64{100, 101, math.Inf(1), 103, 104, 105, 106}, 2, 3, 4, 2},
		{"neg inf close", []float64{100, 101, math.Inf(-1), 103, 104, 105, 106}, 2, 3, 4, 2},
		{"zero close", []float64{100, 0, 102, 103, 104, 105, 106}, 2, 3, 4, 2},
		{"negative close", []float64{100, -5, 102, 103, 104, 105, 106}, 2, 3, 4, 2},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := WalkForwardSMACrossover(tc.closes, tc.fast, tc.slow, tc.trainLen, tc.testLen); err == nil {
				t.Fatalf("esperaba error para caso %q, pero retornó nil", tc.name)
			}
		})
	}
}

func TestWalkForwardSMACrossoverRisingTrend(t *testing.T) {
	// Serie estrictamente creciente: fastSMA > slowSMA tras el warmup.
	closes := make([]float64, 40)
	for i := range closes {
		closes[i] = 100 * math.Pow(1.01, float64(i))
	}

	res, err := WalkForwardSMACrossover(closes, 3, 6, 12, 6)
	if err != nil {
		t.Fatalf("error inesperado: %v", err)
	}
	if res.Fast != 3 || res.Slow != 6 || res.TrainLen != 12 || res.TestLen != 6 {
		t.Fatalf("metadatos inesperados: %+v", res)
	}
	// len=40, train=12, test=6 => inicios: 0, 6, 12, 18 (18+12+6=36 <= 40; 24+18=42 > 40).
	if len(res.Windows) != 4 {
		t.Fatalf("ventanas = %d, quiero 4", len(res.Windows))
	}
	for i, w := range res.Windows {
		wantTrainStart := i * 6
		if w.Index != i || w.TrainStart != wantTrainStart || w.TrainEnd != wantTrainStart+12 ||
			w.TestStart != wantTrainStart+12 || w.TestEnd != wantTrainStart+18 {
			t.Fatalf("ventana %d límites inesperados: %+v", i, w)
		}
		if w.InSampleReturn <= 0 {
			t.Fatalf("ventana %d: esperaba IS > 0, got %f", i, w.InSampleReturn)
		}
		if w.OutSampleReturn <= 0 {
			t.Fatalf("ventana %d: esperaba OOS > 0, got %f", i, w.OutSampleReturn)
		}
		if w.OutSampleMaxDD != 0 {
			t.Fatalf("ventana %d: esperaba DD == 0 en tendencia alcista pura, got %f", i, w.OutSampleMaxDD)
		}
	}
	if res.WorstOutSampleDD != 0 {
		t.Fatalf("WorstOutSampleDD = %f, quiero 0", res.WorstOutSampleDD)
	}
	if res.OverfitWarning {
		t.Fatalf("no esperaba OverfitWarning en tendencia alcista consistente: %s", res.OverfitReason)
	}
}

func TestWalkForwardSMACrossoverFallingTrendStaysFlat(t *testing.T) {
	closes := make([]float64, 30)
	for i := range closes {
		closes[i] = 200 * math.Pow(0.99, float64(i))
	}

	res, err := WalkForwardSMACrossover(closes, 2, 5, 10, 5)
	if err != nil {
		t.Fatalf("error inesperado: %v", err)
	}
	if len(res.Windows) != 4 {
		t.Fatalf("ventanas = %d, quiero 4", len(res.Windows))
	}
	for i, w := range res.Windows {
		if w.InSampleReturn != 0 || w.OutSampleReturn != 0 || w.OutSampleMaxDD != 0 {
			t.Fatalf("ventana %d: estrategia long-only debería permanecer flat, got %+v", i, w)
		}
	}
	if res.AvgInSampleReturn != 0 || res.AvgOutSampleReturn != 0 || res.WorstOutSampleDD != 0 {
		t.Fatalf("agregados inesperados en tendencia bajista: %+v", res)
	}
	if res.OverfitWarning {
		t.Fatalf("no esperaba OverfitWarning en mercado bajista flat")
	}
}

func TestWalkForwardSMACrossoverOverfitDetection(t *testing.T) {
	// Fuerte subida en entrenamiento seguida de caída fuerte en OOS.
	closes := []float64{
		100, 104, 108, 112, 116, 120, 125, 130, 135, 140, // train [0,10)
		126, 112, 100, 95, 92, // test [10,15)
	}

	res, err := WalkForwardSMACrossover(closes, 2, 4, 10, 5)
	if err != nil {
		t.Fatalf("error inesperado: %v", err)
	}
	if len(res.Windows) != 1 {
		t.Fatalf("ventanas = %d, quiero 1", len(res.Windows))
	}
	w := res.Windows[0]
	if w.InSampleReturn <= 0.15 {
		t.Fatalf("esperaba IS fuertemente positivo, got %f", w.InSampleReturn)
	}
	if w.OutSampleReturn >= 0 {
		t.Fatalf("esperaba OOS negativo tras la caída, got %f", w.OutSampleReturn)
	}
	if w.OutSampleMaxDD <= 0 {
		t.Fatalf("esperaba OOS max drawdown > 0, got %f", w.OutSampleMaxDD)
	}
	if !w.Overfit {
		t.Fatalf("esperaba w.Overfit == true")
	}
	if !res.OverfitWarning {
		t.Fatalf("esperaba res.OverfitWarning == true")
	}
	if !strings.Contains(res.OverfitReason, "sobreajuste") {
		t.Fatalf("OverfitReason inesperado: %q", res.OverfitReason)
	}
	if !almostEq(res.AvgInSampleReturn, w.InSampleReturn, 1e-12) {
		t.Fatalf("AvgInSampleReturn mismatch: %f vs %f", res.AvgInSampleReturn, w.InSampleReturn)
	}
	if !almostEq(res.AvgOutSampleReturn, w.OutSampleReturn, 1e-12) {
		t.Fatalf("AvgOutSampleReturn mismatch: %f vs %f", res.AvgOutSampleReturn, w.OutSampleReturn)
	}
	if !almostEq(res.WorstOutSampleDD, w.OutSampleMaxDD, 1e-12) {
		t.Fatalf("WorstOutSampleDD mismatch: %f vs %f", res.WorstOutSampleDD, w.OutSampleMaxDD)
	}
}

func TestWalkForwardSMACrossoverKnownVector(t *testing.T) {
	// fast=1 (SMA1 = closes[i]), slow=2 (SMA2 = promedio de closes[i-1..i]).
	// fast[i-1] > slow[i-1] <=> closes[i-1] > closes[i-2] (solo para i-1 >= 1, es decir i >= 2).
	//
	// Índices:  0    1    2    3    4    5    6
	// closes:  100  110  121  110  121  108.9 100
	// trainLen=4 [0,4), testLen=3 [4,7)
	//
	// Train (i = 1, 2, 3):
	//   i=1: signal at 0 (warmup) -> flat, eq=1.0
	//   i=2: signal at 1 (110 > 105) -> long, ret=(121-110)/110 = +0.10, eq=1.10
	//   i=3: signal at 2 (121 > 115.5) -> long, ret=(110-121)/121 = -1/11, eq=1.00
	//   => IS return = 0.0
	//
	// Test (i = 4, 5, 6):
	//   i=4: signal at 3 (110 < 115.5) -> flat, eq=1.0, peak=1.0, dd=0
	//   i=5: signal at 4 (121 > 115.5) -> long, ret=(108.9-121)/121 = -0.10, eq=0.90, dd=0.10
	//   i=6: signal at 5 (108.9 < 114.95) -> flat, eq=0.90, dd=0.10
	//   => OOS return = -0.10, OOS maxDD = 0.10
	closes := []float64{100, 110, 121, 110, 121, 108.9, 100}

	res, err := WalkForwardSMACrossover(closes, 1, 2, 4, 3)
	if err != nil {
		t.Fatalf("error inesperado: %v", err)
	}
	if len(res.Windows) != 1 {
		t.Fatalf("ventanas = %d, quiero 1", len(res.Windows))
	}
	w := res.Windows[0]
	if !almostEq(w.InSampleReturn, 0.0, 1e-12) {
		t.Fatalf("InSampleReturn = %.12f, quiero 0.0", w.InSampleReturn)
	}
	if !almostEq(w.OutSampleReturn, -0.10, 1e-12) {
		t.Fatalf("OutSampleReturn = %.12f, quiero -0.10", w.OutSampleReturn)
	}
	if !almostEq(w.OutSampleMaxDD, 0.10, 1e-12) {
		t.Fatalf("OutSampleMaxDD = %.12f, quiero 0.10", w.OutSampleMaxDD)
	}
	if !almostEq(res.WorstOutSampleDD, 0.10, 1e-12) {
		t.Fatalf("WorstOutSampleDD = %.12f, quiero 0.10", res.WorstOutSampleDD)
	}
	if res.OverfitWarning {
		t.Fatalf("no esperaba OverfitWarning cuando IS == 0")
	}
}

func TestIsOverfit(t *testing.T) {
	cases := []struct {
		name   string
		isRet  float64
		oosRet float64
		want   bool
	}{
		{"small noise", 0.02, -0.04, false},
		{"below min IS", 0.049, -0.10, false},
		{"spread too small", 0.10, 0.06, false},
		{"consistent high returns", 0.20, 0.18, false},
		{"negative IS", -0.05, -0.15, false},
		{"IS positive OOS zero", 0.06, 0.0, true},
		{"IS positive OOS negative", 0.15, -0.05, true},
		{"IS more than 2x OOS", 0.20, 0.05, true},
		{"IS exactly 2x OOS with spread", 0.12, 0.06, true},
		{"IS less than 2x OOS", 0.12, 0.07, false},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := isOverfit(tc.isRet, tc.oosRet); got != tc.want {
				t.Fatalf("isOverfit(%v, %v) = %v, quiero %v", tc.isRet, tc.oosRet, got, tc.want)
			}
		})
	}
}
