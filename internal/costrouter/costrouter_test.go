package costrouter

import "testing"

func TestFallbackCosto(t *testing.T) {
	d, ok := Choose([]Provider{{"caro", 99999, 40, 95, true}, {"barato", 99999, 4, 80, true}, {"sin-cuota", 10, 1, 99, true}}, 2000, 70)
	if !ok || d.Provider != "barato" || d.EstCOP != 8 {
		t.Fatalf("%+v %v", d, ok)
	}
	if _, ok := Choose(nil, 100, 50); ok {
		t.Fatal("sin proveedor no debe gastar")
	}
}
