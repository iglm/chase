package campo

import "testing"

func TestRecorrido(t *testing.T) {
	d, s := Recorrido([][]Punto{{{0, 0, 100}, {0, 0.001, 140}}})
	if d < 100 || d > 120 || s != 40 {
		t.Fatal(d, s)
	}
}
