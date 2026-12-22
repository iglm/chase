package agent

import (
	"strings"
	"testing"
)

// Frente D, caso exacto de Lucas (2026-12-21): no diagnóstico,
// potenciar el celular quitándole carga. Las frases cerradas
// entran deterministas sin modelo; la charla no se secuestra.
func TestPotenciaCelularFrasesCerradas(t *testing.T) {
	a := &Agent{LedgerPath: t.TempDir() + "/ledger.jsonl", Cerebro: t.TempDir()}
	for _, msg := range []string{"potencia mi celular", "potencia estado", "guía coloros"} {
		rep, ok := a.potenciaAnswer(msg)
		if !ok || rep.Route != "potencia-celular" {
			t.Fatalf("%q ok=%v route=%q text=%q", msg, ok, rep.Route, rep.Text)
		}
		if rep.Text == "" {
			t.Fatalf("%q sin texto", msg)
		}
	}
	rep, _ := a.potenciaAnswer("guía coloros")
	if !strings.Contains(rep.Text, "90") {
		t.Fatalf("guía ColorOS sin 90 Hz: %q", rep.Text)
	}
	for _, msg := range []string{"¿cuánto cuesta un celular nuevo?", "potencia de un motor diésel", "hola"} {
		if _, ok := a.potenciaAnswer(msg); ok {
			t.Fatalf("%q secuestrado y no debía", msg)
		}
	}
}

// Sin servidor configurado ni señal garantizada, «manda al
// servidor» nunca corre lo pesado en el teléfono: encola o
// declara. Con servidor falso configurado por env sí despacha.
func TestPotenciaMandaServidorSinConfigEncola(t *testing.T) {
	t.Setenv("CHASE_SERVIDOR_URL", "")
	t.Setenv("CHASE_PUBLIC_API_URL", "")
	t.Setenv("CHASE_SERVIDOR_TOKEN", "")
	t.Setenv("CHASE_AGENT_API_TOKEN", "")
	a := &Agent{LedgerPath: t.TempDir() + "/ledger.jsonl", Cerebro: t.TempDir()}
	rep, ok := a.potenciaAnswer("manda al servidor: resume este documento larguísimo")
	if !ok {
		t.Fatal("no reclamó manda al servidor")
	}
	if !strings.Contains(rep.Text, "encolad") && !strings.Contains(rep.Text, "No pude encolar") {
		t.Fatalf("sin servidor debió encolar/declarar, no ejecutar local: %q", rep.Text)
	}
}
