package overlay

import (
	"math"
	"testing"
)

var cuadradoA = Poligono{{0, 0}, {4, 0}, {4, 4}, {0, 4}}
var cuadradoB = Poligono{{2, 2}, {6, 2}, {6, 6}, {2, 6}}           // solape 2x2=4
var ele = Poligono{{0, 0}, {4, 0}, {4, 2}, {2, 2}, {2, 4}, {0, 4}} // L cóncava área 12

func casi(t *testing.T, nombre string, got, want float64) {
	t.Helper()
	if math.Abs(got-want) > 1e-9 {
		t.Errorf("%s=%.12f esperado %.12f", nombre, got, want)
	}
}

func TestAreasExactas(t *testing.T) {
	casi(t, "área A", cuadradoA.Area(), 16)
	casi(t, "área L", ele.Area(), 12)
	inter, err := AreaInterseccion(cuadradoA, cuadradoB)
	if err != nil {
		t.Fatal(err)
	}
	casi(t, "intersección", inter, 4)
	union, _ := AreaUnion(cuadradoA, cuadradoB)
	casi(t, "unión", union, 28)
	dif, _ := AreaDiferencia(cuadradoA, cuadradoB)
	casi(t, "diferencia", dif, 12)
	// cóncava contra cuadrado que cubre su muesca: L ∩ [2,4]x[2,4] = 0
	muesca := Poligono{{2, 2}, {4, 2}, {4, 4}, {2, 4}}
	inter2, _ := AreaInterseccion(ele, muesca)
	casi(t, "L ∩ muesca", inter2, 0)
	// triángulo contra cuadrado: mitad
	tri := Poligono{{0, 0}, {4, 0}, {0, 4}}
	inter3, _ := AreaInterseccion(tri, cuadradoA)
	casi(t, "triángulo", inter3, 8)
	// disjuntos
	lejos := Poligono{{10, 10}, {12, 10}, {12, 12}, {10, 12}}
	inter4, _ := AreaInterseccion(cuadradoA, lejos)
	casi(t, "disjuntos", inter4, 0)
}

func TestGeometriaYValidacion(t *testing.T) {
	geom, err := InterseccionConvexa(cuadradoA, cuadradoB)
	if err != nil {
		t.Fatal(err)
	}
	casi(t, "área geometría", geom.Area(), 4)
	if _, err := InterseccionConvexa(cuadradoA, ele); err == nil {
		t.Fatal("recorte cóncavo debió declarar fuera de alcance")
	}
	if !cuadradoA.ContienePunto(Punto{2, 2}) || cuadradoA.ContienePunto(Punto{9, 9}) {
		t.Fatal("punto en polígono falló")
	}
	dentro, _ := ContienePoligono(cuadradoA, Poligono{{1, 1}, {2, 1}, {2, 2}, {1, 2}})
	if !dentro {
		t.Fatal("contención falló")
	}
	lazo := Poligono{{0, 0}, {4, 4}, {4, 0}, {0, 4}} // autointersectado
	if lazo.EsSimple() {
		t.Fatal("lazo debió ser no simple")
	}
	if _, err := AreaInterseccion(lazo, cuadradoA); err == nil {
		t.Fatal("no simple debió fallar")
	}
	c := cuadradoA.Centroide()
	casi(t, "centroide x", c.X, 2)
	casi(t, "centroide y", c.Y, 2)
}
