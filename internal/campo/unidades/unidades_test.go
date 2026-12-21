package unidades

import (
	"math"
	"testing"
)

func cerca(t *testing.T, got, want float64) {
	t.Helper()
	if math.Abs(got-want) > 1e-9*math.Max(1, math.Abs(want)) {
		t.Errorf("got %v want %v", got, want)
	}
}

func TestConvertir(t *testing.T) {
	casos := []struct {
		v        float64
		de, a    string
		esperado float64
	}{
		{1, "ha", "m2", 10000}, {6400, "m2", "fanegada", 1}, {1, "acre", "ha", 0.40468564224},
		{2, "carga_cafe", "kg", 250}, {10, "arroba", "carga", 1}, {1, "t", "lb", 1000 / 0.45359237},
		{100, "kg/ha", "g/m2", 10}, {1, "lb/acre", "kg/ha", 1.120851156194456},
		{1, "bar", "kpa", 100}, {10, "mca", "kpa", 98.0665}, {60, "l/min", "l/s", 1},
		{36, "km/h", "m/s", 10}, {1, "%", "ppm", 10000}, {500, "ppm", "g/l", 0.5},
		{25, "c", "f", 77}, {32, "f", "c", 0}, {0, "c", "k", 273.15}, {1, "gal", "l", 3.785411784},
		{2.5, "ha", "fanegada", 25000.0 / 6400}, {1, "quintal", "lb", 100},
	}
	for _, c := range casos {
		got, err := Convertir(c.v, c.de, c.a)
		if err != nil {
			t.Fatalf("%v %s->%s: %v", c.v, c.de, c.a, err)
		}
		cerca(t, got, c.esperado)
	}
}

func TestConvertirErrores(t *testing.T) {
	if _, err := Convertir(1, "ha", "kg"); err == nil {
		t.Error("ha->kg debió fallar")
	}
	if _, err := Convertir(1, "parsec", "m"); err == nil {
		t.Error("unidad desconocida debió fallar")
	}
	if _, err := Convertir(1, "g/planta", "kg/ha"); err == nil {
		t.Error("g/planta sin densidad debió fallar")
	}
	if _, err := Convertir(20, "c", "kg"); err == nil {
		t.Error("c->kg debió fallar")
	}
}

func TestAgronomicas(t *testing.T) {
	g, err := KgHaAGPlanta(200, 5000)
	if err != nil {
		t.Fatal(err)
	}
	cerca(t, g, 40)
	kg, _ := GPlantaAKgHa(40, 5000)
	cerca(t, kg, 200)
	// 20 ppm P, 20 cm, DA 1,0 -> 40 kg/ha
	v, _ := PpmSueloAKgHa(20, 20, 1.0)
	cerca(t, v, 40)
	inv, _ := KgHaAPpmSuelo(40, 20, 1.0)
	cerca(t, inv, 20)
	cerca(t, Meq100gAPpm(1, 39.10), 391) // 1 meq K/100g = 391 ppm
	meq, _ := PpmAMeq100g(391, 39.10)
	cerca(t, meq, 1)
	cerca(t, LaminaMmAVolumenM3Ha(25), 250)
	b, sobra, _ := RedondearBultos(230, 50)
	if b != 5 || sobra != 20 {
		t.Errorf("bultos %d sobra %v", b, sobra)
	}
	// cuadra local de 8000 m2 declarada
	ha, _ := ConvertirConFactor(2, 8000, "ha")
	cerca(t, ha, 1.6)
}
