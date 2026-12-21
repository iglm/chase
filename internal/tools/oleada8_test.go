package tools

import (
	"strings"
	"testing"
)

func TestOleada8Despacho(t *testing.T) {
	casos := []struct{ in, want string }{
		{"datosgis: area POLYGON((0 0, 100 0, 100 50, 0 50, 0 0))", "área 5000"},
		{"datosgis: finanzas: tienda:ventas 1000000; tienda:arriendo -400000", "600.000"},
		{"datosgis: contradiccion: 10000 ;; 12000", "contradicción declarada"},
		{"datosgis: condicionales", "Motor fuera"},
	}
	for _, c := range casos {
		out, ok := Try(c.in)
		if !ok || !strings.Contains(out, c.want) {
			t.Errorf("%q -> ok=%v out=%q, want contiene %q", c.in, ok, out, c.want)
		}
	}
	if _, ok := Try("qué opinas de los datos abiertos"); ok {
		t.Error("opinión secuestrada por oleada8")
	}
}
