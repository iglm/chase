package tools

import (
	"strings"
	"testing"
)

func TestOleada6Despacho(t *testing.T) {
	casos := []struct{ in, want string }{
		{"ciencia: diversidad: 10 10 10 10", "Shannon 1.386"},
		{"ciencia: audpc: 0 10 | 0 100", "500"},
		{"ciencia: tamano muestra delta 0.5 sigma 1", "n=64"},
		{"ciencia: diseno bloques: A B C bloques 2 semilla 7", "bloques completos"},
		{"ciencia: metaanalisis: 0.2 0.5 0.3 | 0.04 0.09 0.01", "Metaanálisis REML"},
		{"ciencia: milp: lo que sea", "fuera declarado"},
	}
	for _, c := range casos {
		out, ok := Try(c.in)
		if !ok || !strings.Contains(out, c.want) {
			t.Errorf("%q -> ok=%v out=%q, want contiene %q", c.in, ok, out, c.want)
		}
	}
	if _, ok := Try("qué opinas de la ciencia moderna"); ok {
		t.Error("opinión secuestrada por oleada6")
	}
}
