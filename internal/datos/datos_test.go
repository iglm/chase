package datos

import "testing"

func TestNumeroCO(t *testing.T) {
	v, _ := NumeroCO("9.500")
	if v != 9500 {
		t.Fatal(v)
	}
	v, _ = NumeroCO("1.234,56")
	if v != 1234.56 {
		t.Fatal(v)
	}
}
func TestValor(t *testing.T) {
	tot, k, _ := Valor([]Fila{{"Lote-3", 100, 9500}}, "Lote-3")
	if tot != 950000 || k != 100 {
		t.Fatal(tot, k)
	}
}
