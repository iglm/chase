package agent

import (
	"strings"
	"testing"
)

func TestPlataformaAnswer(t *testing.T) {
	cases := []struct{ msg, want string }{
		{"instalar Chase en Windows paso a paso", "SmartScreen"},
		{"mi Mac está lento, diagnostico", "Gatekeeper"},
		{"Chase en Termux se muere en segundo plano en mi Xiaomi", "xiaomi"},
		{"instalar ChaseOS sin tocar el disco, guia", "hardware real"},
		{"diagnostico Linux systemd arranque de Chase", "systemd"},
		{"ram virtual y 90 hz en mi Samsung Android lento", "Prueba A/B"},
	}
	for _, c := range cases {
		rep, ok := plataformaAnswer(c.msg)
		if !ok || !strings.Contains(rep.Text, c.want) {
			t.Fatalf("%q ok=%v text=%.200s", c.msg, ok, rep.Text)
		}
	}
	if _, ok := plataformaAnswer("cuánto cuesta un Windows nuevo"); ok {
		t.Fatal("precio no se secuestra")
	}
}
