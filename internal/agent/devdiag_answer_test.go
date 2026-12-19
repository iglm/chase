package agent

import (
	"strings"
	"testing"
)

// La frase exacta de Lucas en Termux entra por el flujo completo
// y sale el diagnóstico local, sin modelo ni red.
func TestDiagnosticoCelularEnFlujoCompleto(t *testing.T) {
	a := &Agent{LedgerPath: t.TempDir() + "/ledger.jsonl"}
	for _, msg := range []string{"repara mi celular", "oppo reno 7", "mi celular está lento, no quiero comprar celular nuevo"} {
		rep, err := a.Answer(msg, false)
		if err != nil {
			t.Fatal(err)
		}
		if rep.Route != "diagnostico-equipo" {
			t.Fatalf("%q route=%q text=%q", msg, rep.Route, rep.Text)
		}
		if !strings.Contains(rep.Text, "sin preguntarle a ningún modelo") || !strings.Contains(rep.Text, "Veredicto") {
			t.Fatalf("%q sin diagnóstico real: %q", msg, rep.Text)
		}
		if rep.Input != 0 || rep.Output != 0 {
			t.Fatalf("%q gastó tokens: %d+%d", msg, rep.Input, rep.Output)
		}
	}
}
