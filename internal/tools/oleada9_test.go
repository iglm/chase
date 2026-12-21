package tools

import (
	"strings"
	"testing"
)

func TestOleada9Despacho(t *testing.T) {
	casos := []struct{ in, want string }{
		{"autonomia: arima: 10 11 12 11 13 14 13 15 16 15 17 18 17 19 20 19 21 22 21 23 24 23 25 26", "ARIMA"},
		{"autonomia: overlay interseccion: 0,0 10,0 10,10 0,10 | 5,5 15,5 15,15 5,15", "25"},
		{"autonomia: contratos", "imposible por construcción"},
		{"autonomia: onnx", "Puerta ONNX"},
	}
	for _, c := range casos {
		out, ok := Try(c.in)
		if !ok || !strings.Contains(out, c.want) {
			t.Errorf("%q -> ok=%v out=%q, want contiene %q", c.in, ok, out, c.want)
		}
	}
	if _, ok := Try("qué opinas de la autonomía de los carros"); ok {
		t.Error("opinión secuestrada por oleada9")
	}
}
