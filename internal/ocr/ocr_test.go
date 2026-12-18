package ocr

import "testing"

func TestSinMotor(t *testing.T) {
	if _, err := Leer(nil, []byte{1}); err == nil {
		t.Fatal("debió fallar")
	}
}
