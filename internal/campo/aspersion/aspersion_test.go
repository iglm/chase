package aspersion

import (
	"math"
	"testing"
)

func TestCalibracion(t *testing.T) {
	// 200 L/ha, 6 km/h, 0,5 m -> 200*6*0,5/600 = 1 L/min
	q, err := CaudalBoquilla(200, 6, 0.5)
	if err != nil || math.Abs(q-1) > 1e-12 {
		t.Errorf("caudal %v", q)
	}
	tasa, _ := TasaAplicacion(1, 6, 0.5)
	if math.Abs(tasa-200) > 1e-12 {
		t.Errorf("tasa %v", tasa)
	}
	vel, _ := VelocidadDesdeTiempo(50, 30) // 50 m en 30 s = 6 km/h
	if math.Abs(vel-6) > 1e-12 {
		t.Errorf("velocidad %v", vel)
	}
	qm, _ := CaudalMedido(500, 30) // 500 ml en 30 s = 1 L/min
	if math.Abs(qm-1) > 1e-12 {
		t.Errorf("caudal medido %v", qm)
	}
}

func TestMezclaTanque(t *testing.T) {
	// Dosis 2 L/ha, tasa 200 L/ha, tanque 400 L -> 4 L por tanque, 2 ha/tanque
	p, _ := ProductoPorTanque(2, 200, 400)
	if p != 4 {
		t.Errorf("producto %v", p)
	}
	a, _ := AreaPorTanque(200, 400)
	if a != 2 {
		t.Errorf("área %v", a)
	}
	c, _ := ConcentracionTanque(2, 200)
	if c != 10 {
		t.Errorf("concentración ml/L %v", c)
	}
	v, err := Dilucion(480, 2.4, 200) // glifosato 480 g/L a 2,4 g/L en 200 L = 1 L
	if err != nil || math.Abs(v-1) > 1e-12 {
		t.Errorf("dilución %v %v", v, err)
	}
	if _, err := Dilucion(10, 20, 100); err == nil {
		t.Error("objetivo mayor que concentrado debió fallar")
	}
}

func TestPresionYUniformidad(t *testing.T) {
	q2, _ := CaudalAPresion(1, 2, 8) // cuadruplicar presión duplica caudal
	if math.Abs(q2-2) > 1e-12 {
		t.Errorf("q2 %v", q2)
	}
	p2, _ := PresionParaCaudal(1, 2, 2)
	if math.Abs(p2-8) > 1e-12 {
		t.Errorf("p2 %v", p2)
	}
	media, cv, err := UniformidadBoquillas([]float64{1, 1, 1, 1})
	if err != nil || media != 1 || cv != 0 {
		t.Errorf("uniforme %v %v", media, cv)
	}
	_, cv, _ = UniformidadBoquillas([]float64{0.8, 1.2})
	if math.Abs(cv-20) > 1e-9 {
		t.Errorf("CV %v", cv)
	}
	ml, _ := DosisPorPlantaMl(200, 5000)
	if ml != 40 {
		t.Errorf("ml/planta %v", ml)
	}
}
