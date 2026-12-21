package riego

import (
	"math"
	"testing"
)

func TestLaminaYTiempo(t *testing.T) {
	if VolumenM3(30, 2) != 600 {
		t.Error("volumen")
	}
	tasa, _ := TasaAplicacionAspersor(1200, 12*12) // 1200 L/h en marco 144 m2
	if math.Abs(tasa-8.3333) > 0.001 {
		t.Errorf("tasa %v", tasa)
	}
	horas, _ := TiempoRiegoAspersionHoras(25, tasa)
	if math.Abs(horas-3) > 1e-9 {
		t.Errorf("horas %v", horas)
	}
	caudal, _ := CaudalSistemaM3H(30, 2, 6)
	if caudal != 100 {
		t.Errorf("caudal sistema %v", caudal)
	}
	frec, _ := FrecuenciaRiegoDias(42, 4.2)
	if math.Abs(frec-10) > 1e-9 {
		t.Errorf("frecuencia %v", frec)
	}
}

func TestGoteo(t *testing.T) {
	g := Goteo{EmisoresPorPlanta: 2, CaudalEmisorLH: 2, PlantasHa: 5000}
	if g.CaudalPorPlantaLH() != 4 {
		t.Error("caudal planta")
	}
	// Lámina 20 mm: 20*2 m2/planta=40 L; /0,9=44,44 L; /4 L/h=11,11 h
	horas, err := g.TiempoGoteoHoras(20, 0.9)
	if err != nil || math.Abs(horas-11.111) > 0.001 {
		t.Errorf("goteo %v %v", horas, err)
	}
}

func TestUniformidad(t *testing.T) {
	cu, err := UniformidadChristiansen([]float64{10, 10, 10, 10})
	if err != nil || cu != 100 {
		t.Errorf("CU %v", cu)
	}
	cu, _ = UniformidadChristiansen([]float64{8, 12})
	if math.Abs(cu-80) > 1e-9 {
		t.Errorf("CU %v", cu)
	}
	du, err := UniformidadDistribucion([]float64{8, 10, 10, 12})
	if err != nil || math.Abs(du-80) > 1e-9 {
		t.Errorf("DU %v %v", du, err)
	}
}

func TestHidraulica(t *testing.T) {
	// 100 m, 10 L/s, 75 mm, C=150 -> ~5,92 m
	hf, err := PerdidaHazenWilliams(100, 0.01, 0.075, 150)
	if err != nil || math.Abs(hf-5.92) > 0.05 {
		t.Errorf("hf %v %v", hf, err)
	}
	v, _ := VelocidadTuberia(0.01, 0.075)
	if math.Abs(v-2.264) > 0.01 {
		t.Errorf("velocidad %v", v)
	}
	kw, _ := PotenciaBombaKW(0.01, 50, 0.7)
	if math.Abs(kw-7.007) > 0.01 {
		t.Errorf("potencia %v", kw)
	}
	s, _ := Sectores(5, 2)
	if s != 3 {
		t.Errorf("sectores %d", s)
	}
}
