package tools

import (
	"strings"
	"testing"
)

func TestOleada7Despacho(t *testing.T) {
	casos := []struct{ in, want string }{
		{"campovivo: mercado neto kg 100 precio 10000 transporte 200 comision 2", "9600 COP/kg"},
		{"campovivo: mercado bolsa 250 diferencial 30 trm 4100", "COP/kg"},
		{"campovivo: qr: CHASE1|lote-1", "QR propio"},
		{"campovivo: quadkey lon -75.5 lat 4.8 zoom 12", "quadkey"},
		{"campovivo: condicionales", "Solo puerta"},
	}
	for _, c := range casos {
		out, ok := Try(c.in)
		if !ok || !strings.Contains(out, c.want) {
			t.Errorf("%q -> ok=%v out=%q, want contiene %q", c.in, ok, out, c.want)
		}
	}
	if _, ok := Try("qué opinas del campo vivo"); ok {
		t.Error("opinión secuestrada por oleada7")
	}
}
