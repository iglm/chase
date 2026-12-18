package fuentes

import "testing"

func TestDOI(t *testing.T) {
	if !DOIValido("10.5281/zenodo.24619152") {
		t.Fatal("doi real")
	}
	if DOIValido("inventado") {
		t.Fatal("doi falso")
	}
}
