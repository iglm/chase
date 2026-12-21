package muestreo

import "testing"

func TestTamanoProporcion(t *testing.T) {
	n, err := TamanoProporcion(0.5, 0.05, 0.95, 0) // clásico 384.16 -> 385
	if err != nil || n != 385 {
		t.Fatal(n, err)
	}
	nf, _ := TamanoProporcion(0.5, 0.05, 0.95, 1000) // con CPF baja a ~278
	if nf >= n || nf < 270 || nf > 285 {
		t.Fatal(nf)
	}
}
func TestTamanoMediaYError(t *testing.T) {
	n, _ := TamanoMedia(2, 0.5, 0.95, 0) // (1.96*2/0.5)^2=61.47 -> 62
	if n != 62 {
		t.Fatal(n)
	}
	e, _ := ErrorProporcion(0.5, 385, 0, 0.95)
	if e < 0.049 || e > 0.051 {
		t.Fatal(e)
	}
}
func TestAsignar(t *testing.T) {
	a, err := Asignar(100, []Estrato{{"A", 600, 0}, {"B", 300, 0}, {"C", 100, 0}})
	if err != nil || a["A"] != 60 || a["B"] != 30 || a["C"] != 10 {
		t.Fatal(a, err)
	}
	// Neyman: estrato más variable recibe más.
	b, _ := Asignar(100, []Estrato{{"A", 500, 1}, {"B", 500, 3}})
	if b["B"] != 75 || b["A"] != 25 {
		t.Fatal(b)
	}
	k, _ := IntervaloSistematico(4000, 200)
	if k != 20 {
		t.Fatal(k)
	}
}
