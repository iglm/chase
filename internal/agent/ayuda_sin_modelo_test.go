package agent

import (
	"strings"
	"testing"
)

// Regresión 0.36: sin modelo, el descubrimiento de herramientas y
// el cálculo claro responden deterministas a 0 tokens en vez de
// degradar; la conversación sigue al degradado declarado.
func TestAyudaHerramientasSinModelo(t *testing.T) {
	a := &Agent{}
	for msg, want := range map[string]string{
		"ayuda sha256":                   "hash-sha256",
		"herramientas":                   "herramientas nombradas invocables",
		"busca herramienta fertilizante": "dosis-fertilizante",
		"cuánto es 2+2":                  "4",
	} {
		rep, err := a.Answer(msg, false)
		if err != nil || !strings.Contains(rep.Text, want) || rep.Route == "degraded" {
			t.Errorf("Answer(%q) = ruta %q %q err=%v; quiero %q sin degradar", msg, rep.Route, rep.Text, err, want)
		}
	}
	rep, err := a.Answer("háblame del interés compuesto", false)
	if err != nil || rep.Route != "degraded" {
		t.Errorf("conversación sin modelo = ruta %q %q; quiero degradado declarado", rep.Route, rep.Text)
	}
}
