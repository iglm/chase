package seguridad

import "testing"

func TestCapacidades(t *testing.T) {
	if CapacidadOK("ocr", "secrets") {
		t.Fatal("secretos")
	}
	if !CapacidadOK("ocr", "ocr-image") {
		t.Fatal("ocr")
	}
}
