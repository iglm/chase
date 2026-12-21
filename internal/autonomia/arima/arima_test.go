package arima

import (
	"math"
	"math/rand"
	"testing"
)

func TestAR1Recupera(t *testing.T) {
	rng := rand.New(rand.NewSource(3))
	y := make([]float64, 400)
	v := 0.0
	for i := range y {
		v = 0.7*v + rng.NormFloat64()
		y[i] = 10 + v
	}
	m, err := Ajustar(y, Orden{P: 1, Periodo: 1})
	if err != nil {
		t.Fatal(err)
	}
	if math.Abs(m.AR[0]-0.7) > 0.12 {
		t.Errorf("phi=%.3f real 0.7", m.AR[0])
	}
	if math.Abs(m.Media-10) > 0.6 {
		t.Errorf("media=%.3f real 10", m.Media)
	}
	pr, err := m.Pronosticar(6)
	if err != nil {
		t.Fatal(err)
	}
	// el pronóstico revierte a la media y el intervalo se ensancha
	if math.Abs(pr.Media[5]-10) > math.Abs(pr.Media[0]-10)+0.5 {
		t.Errorf("no revierte: %v", pr.Media)
	}
	if !(pr.Sup95[5]-pr.Inf95[5] > pr.Sup95[0]-pr.Inf95[0]) {
		t.Error("intervalo no se ensancha")
	}
	t.Logf("phi=%.3f media=%.3f sigma2=%.3f pron=%v", m.AR[0], m.Media, m.Sigma2, pr.Media)
}

func TestMA1YSeleccion(t *testing.T) {
	rng := rand.New(rand.NewSource(5))
	y := make([]float64, 400)
	ePrev := 0.0
	for i := range y {
		e := rng.NormFloat64()
		y[i] = e + 0.6*ePrev
		ePrev = e
	}
	m, err := Ajustar(y, Orden{Q: 1, Periodo: 1})
	if err != nil {
		t.Fatal(err)
	}
	if math.Abs(m.MA[0]-0.6) > 0.15 {
		t.Errorf("theta=%.3f real 0.6", m.MA[0])
	}
	sel, err := Seleccionar(y, 0, 0, 1, 2, 0)
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("MA theta=%.3f | seleccionado p=%d q=%d AICc=%.1f", m.MA[0], sel.Orden.P, sel.Orden.Q, sel.AICc)
}

func TestEstacionalYPaseo(t *testing.T) {
	rng := rand.New(rand.NewSource(9))
	// paseo aleatorio con deriva 0.5: ARIMA(0,1,0) pronostica nivel + deriva*h
	y := make([]float64, 200)
	nivel := 100.0
	for i := range y {
		nivel += 0.5 + rng.NormFloat64()*0.5
		y[i] = nivel
	}
	m, err := Ajustar(y, Orden{D: 1, Periodo: 1})
	if err != nil {
		t.Fatal(err)
	}
	pr, _ := m.Pronosticar(4)
	esperado := y[len(y)-1] + 4*0.5
	if math.Abs(pr.Media[3]-esperado) > 1.5 {
		t.Errorf("pronóstico paseo=%.2f esperado ~%.2f", pr.Media[3], esperado)
	}
	// estacional mensual simple
	ys := make([]float64, 120)
	for i := range ys {
		ys[i] = 50 + 10*math.Sin(2*math.Pi*float64(i)/12) + rng.NormFloat64()*0.5
	}
	ms, err := Ajustar(ys, Orden{PEst: 1, Periodo: 12})
	if err != nil {
		t.Fatal(err)
	}
	prs, err := ms.Pronosticar(12)
	if err != nil {
		t.Fatal(err)
	}
	errMax := 0.0
	for i := 0; i < 12; i++ {
		real := 50 + 10*math.Sin(2*math.Pi*float64(120+i)/12)
		errMax = math.Max(errMax, math.Abs(prs.Media[i]-real))
	}
	if errMax > 4 {
		t.Errorf("pronóstico estacional errMax=%.2f", errMax)
	}
	if _, err := Ajustar(y, Orden{P: 4, Periodo: 1}); err == nil {
		t.Fatal("p=4 debió fallar por límite")
	}
	t.Logf("deriva=%.3f pron=%.2f | estacional AREst=%v errMax=%.2f", m.Media, pr.Media[3], ms.AREst, errMax)
}
