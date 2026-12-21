package tools

import (
	"strings"
	"testing"
)

func TestOleadas234Despacho(t *testing.T) {
	casos := []struct{ in, want string }{
		{"campo: festivos 2026", "Festivos de Colombia 2026"},
		{"campo: tir: -1000 400 400 400", "TIR"},
		{"citas: orcid 0000-0002-9662-2087", "válido=true"},
		{"red: subred 192.168.1.0/24", "256 direcciones"},
		{"formatos: numero 1.234.567,89", "1.234.567,89"},
		{"texto: slug: Café de la Finca", "cafe-de-la-finca"},
	}
	for _, c := range casos {
		out, ok := Try(c.in)
		if !ok || !strings.Contains(out, c.want) {
			t.Errorf("%q -> ok=%v out=%q, want contiene %q", c.in, ok, out, c.want)
		}
	}
	if _, ok := Try("qué opinas del campo colombiano"); ok {
		t.Error("opinión secuestrada por oleadas234")
	}
	if got := len(Oleadas234Catalog()); got != 10 {
		t.Errorf("catálogo oleadas = %d, want 10", got)
	}
}
