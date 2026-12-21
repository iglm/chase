package linderos

import (
	"math"
	"testing"
)

func TestDistanciaYRumbo(t *testing.T) {
	// 0.001° de latitud ≈ 111.19 m hacia el norte.
	a := Punto{4.27, -75.70} // cerca de Sevilla, Valle (sintético)
	b := Punto{4.271, -75.70}
	if d := DistanciaM(a, b); math.Abs(d-111.19) > 0.5 {
		t.Fatal(d)
	}
	if r := RumboGrados(a, b); math.Abs(r) > 0.01 {
		t.Fatal(r)
	}
	if r := RumboGrados(a, Punto{4.27, -75.699}); math.Abs(r-90) > 0.1 {
		t.Fatal(r)
	}
}
func TestAreaCuadrado(t *testing.T) {
	// Cuadrado de ~100x100 m en el ecuador: 1 ha aprox.
	d := 100.0 / 111195.0
	pts := []Punto{{0, 0}, {0, d}, {d, d}, {d, 0}}
	area, per, err := AreaHa(pts)
	if err != nil || math.Abs(area-1) > 0.01 || math.Abs(per-400) > 2 {
		t.Fatal(area, per, err)
	}
}
func TestCierreYAjuste(t *testing.T) {
	// Cuadrado perfecto 100 m: cierra exacto.
	perfecto := []Tramo{{0, 100}, {90, 100}, {180, 100}, {270, 100}}
	e, _, _, err := Cierre(perfecto)
	if err != nil || e > 1e-9 {
		t.Fatal(e, err)
	}
	// Con un tramo 1 m largo hay error y el ajuste cierra.
	conError := []Tramo{{0, 101}, {90, 100}, {180, 100}, {270, 100}}
	e, per, prec, _ := Cierre(conError)
	if math.Abs(e-1) > 1e-9 || math.Abs(prec-per) > 1e-6 {
		t.Fatal(e, per, prec)
	}
	pts, err := AjustarBowditch(conError)
	if err != nil {
		t.Fatal(err)
	}
	ultimo := pts[len(pts)-1]
	if math.Hypot(ultimo[0], ultimo[1]) > 1e-9 {
		t.Fatal("no cerró:", ultimo)
	}
	if area := AreaLocalHa(pts); math.Abs(area-1) > 0.02 {
		t.Fatal(area)
	}
}
