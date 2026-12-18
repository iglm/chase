package parsers

import "testing"

func TestLeidoExigeCita(t *testing.T) {
	if Validar(Salida{Estado: "leido"}) == nil {
		t.Fatal("debió fallar")
	}
}
