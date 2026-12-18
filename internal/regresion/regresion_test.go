package regresion

import "testing"

func TestQuince(t *testing.T) {
	if len(Casos()) != 15 {
		t.Fatal(len(Casos()))
	}
}
