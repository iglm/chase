package vectores

import (
	"math"
	"testing"

	"github.com/iglm/chase/internal/nucleo/almacen"
)

func TestHibridoYCuantizacion(t *testing.T) {
	mk := func(id string) almacen.Resultado {
		return almacen.Resultado{Doc: almacen.Doc{ID: id, Coleccion: "c"}}
	}
	h := Hibrido([]almacen.Resultado{mk("a"), mk("b")}, []almacen.Resultado{mk("b"), mk("c")}, 2)
	if len(h) != 2 || h[0].Doc.ID != "b" {
		t.Fatalf("RRF: %+v", h)
	}
	v := []float32{0.5, -1, 0.25, 2}
	q, esc := CuantizarInt8(v)
	back := Descuantizar(q, esc)
	for i := range v {
		if math.Abs(float64(back[i]-v[i])) > float64(esc) {
			t.Fatalf("cuantización %d: %f vs %f", i, back[i], v[i])
		}
	}
	n := Normalizar(v)
	c, _ := almacen.Coseno(n, n)
	if math.Abs(c-1) > 1e-6 {
		t.Fatal("normalizar")
	}
	if got := TopKCoseno([]float32{1, 0}, map[string][]float32{"x": {0, 1}, "y": {1, 0}}, 1); got[0] != "y" {
		t.Fatal(got)
	}
}
