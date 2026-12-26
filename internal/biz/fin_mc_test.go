package biz

import (
	"math"
	"testing"
)

func TestNPV(t *testing.T) {
	if got := NPV(0.1, nil); got != 0 {
		t.Fatalf("NPV(nil) = %v, esperado 0", got)
	}
	if got := NPV(0.1, []float64{}); got != 0 {
		t.Fatalf("NPV(vacío) = %v, esperado 0", got)
	}

	cfs := []float64{-1000, 400, 400, 400}
	if got := NPV(0, cfs); math.Abs(got-200) > 1e-9 {
		t.Fatalf("NPV(0) = %v, esperado 200", got)
	}

	// -1000 + 400/1.1 + 400/1.21 + 400/1.331 = -5.259203606...
	want := -1000 + 400/1.1 + 400/1.21 + 400/1.331
	if got := NPV(0.1, cfs); math.Abs(got-want) > 1e-9 {
		t.Fatalf("NPV(0.1) = %v, esperado %v", got, want)
	}
}

func TestIRR(t *testing.T) {
	// Caso estándar con solución conocida: -100 + 110/(1+r) = 0 => r = 0.1
	r, err := IRR([]float64{-100, 110})
	if err != nil {
		t.Fatalf("IRR error inesperado: %v", err)
	}
	if math.Abs(r-0.1) > 1e-9 {
		t.Fatalf("IRR = %v, esperado 0.1", r)
	}

	// Proyecto multiperíodo: verificar que NPV(IRR) ≈ 0.
	cfs := []float64{-1000, 300, 420, 680}
	r, err = IRR(cfs)
	if err != nil {
		t.Fatalf("IRR multiperíodo error inesperado: %v", err)
	}
	if npv := NPV(r, cfs); math.Abs(npv) > 1e-7 {
		t.Fatalf("NPV(IRR=%v) = %v, esperado ~0", r, npv)
	}

	// Flujo de préstamo (signo invertido): +1000 - 1200/(1+r) = 0 => r = 0.2
	r, err = IRR([]float64{1000, -1200})
	if err != nil {
		t.Fatalf("IRR préstamo error inesperado: %v", err)
	}
	if math.Abs(r-0.2) > 1e-9 {
		t.Fatalf("IRR préstamo = %v, esperado 0.2", r)
	}

	// IRR alta (> 100%): -100 + 400/(1+r) = 0 => r = 3.0
	r, err = IRR([]float64{-100, 400})
	if err != nil {
		t.Fatalf("IRR alta error inesperado: %v", err)
	}
	if math.Abs(r-3.0) > 1e-9 {
		t.Fatalf("IRR alta = %v, esperado 3.0", r)
	}

	// Casos inválidos.
	invalid := []struct {
		name string
		cfs  []float64
	}{
		{"vacío", nil},
		{"un flujo", []float64{-100}},
		{"todos positivos", []float64{100, 200}},
		{"todos negativos", []float64{-100, -200}},
		{"contiene NaN", []float64{-100, math.NaN()}},
		{"contiene Inf", []float64{-100, math.Inf(1)}},
	}
	for _, tc := range invalid {
		if _, err := IRR(tc.cfs); err == nil {
			t.Errorf("IRR(%s): esperaba error y obtuvo nil", tc.name)
		}
	}
}

func TestMonteCarloBudget(t *testing.T) {
	means := []float64{100, 200, 50}
	stds := []float64{10, 20, 5}

	// Determinismo con la misma semilla.
	res1, err := MonteCarloBudget(means, stds, 5000, 42)
	if err != nil {
		t.Fatalf("MonteCarloBudget error inesperado: %v", err)
	}
	res2, err := MonteCarloBudget(means, stds, 5000, 42)
	if err != nil {
		t.Fatalf("MonteCarloBudget error inesperado: %v", err)
	}
	if res1 != res2 {
		t.Fatalf("resultados no deterministas con misma semilla: %+v vs %+v", res1, res2)
	}

	// Orden de percentiles.
	if !(res1.P10 <= res1.P50 && res1.P50 <= res1.P90) {
		t.Fatalf("percentiles desordenados: %+v", res1)
	}

	// Exactitud estadística frente a la suma normal teórica:
	// mu = 350, sigma = sqrt(10^2 + 20^2 + 5^2) = sqrt(525) ≈ 22.9129
	wantMean := 350.0
	wantStd := math.Sqrt(10*10 + 20*20 + 5*5)
	const z90 = 1.2815515655446004
	if math.Abs(res1.Mean-wantMean) > 2.0 {
		t.Fatalf("Mean = %v, esperado cerca de %v", res1.Mean, wantMean)
	}
	if math.Abs(res1.P50-wantMean) > 2.0 {
		t.Fatalf("P50 = %v, esperado cerca de %v", res1.P50, wantMean)
	}
	if math.Abs(res1.P10-(wantMean-z90*wantStd)) > 3.0 {
		t.Fatalf("P10 = %v, esperado cerca de %v", res1.P10, wantMean-z90*wantStd)
	}
	if math.Abs(res1.P90-(wantMean+z90*wantStd)) > 3.0 {
		t.Fatalf("P90 = %v, esperado cerca de %v", res1.P90, wantMean+z90*wantStd)
	}

	// Desviación estándar cero => resultado exacto.
	zeroRes, err := MonteCarloBudget([]float64{10, 20.5}, []float64{0, 0}, 100, 7)
	if err != nil {
		t.Fatalf("MonteCarloBudget(std=0) error inesperado: %v", err)
	}
	if zeroRes.Mean != 30.5 || zeroRes.P10 != 30.5 || zeroRes.P50 != 30.5 || zeroRes.P90 != 30.5 {
		t.Fatalf("MonteCarloBudget(std=0) = %+v, esperado todo 30.5", zeroRes)
	}

	// Casos inválidos.
	if _, err := MonteCarloBudget(nil, nil, 10, 1); err == nil {
		t.Errorf("esperaba error para means vacío")
	}
	if _, err := MonteCarloBudget([]float64{1, 2}, []float64{1}, 10, 1); err == nil {
		t.Errorf("esperaba error para longitudes distintas")
	}
	if _, err := MonteCarloBudget([]float64{1}, []float64{1}, 0, 1); err == nil {
		t.Errorf("esperaba error para runs=0")
	}
	if _, err := MonteCarloBudget([]float64{1}, []float64{-1}, 10, 1); err == nil {
		t.Errorf("esperaba error para std negativo")
	}
	if _, err := MonteCarloBudget([]float64{math.NaN()}, []float64{1}, 10, 1); err == nil {
		t.Errorf("esperaba error para mean NaN")
	}
	if _, err := MonteCarloBudget([]float64{1}, []float64{math.Inf(1)}, 10, 1); err == nil {
		t.Errorf("esperaba error para std Inf")
	}
}
