package agent

import (
	"strings"
	"testing"
)

// Regresión sellada equipo 2026-12-18 (PDF interacciones v0.53.1):
// casos caficultor y contador ejecutados contra el agente, pie
// veraz sin citas inventadas.
func TestEquipoCaficultorContador(t *testing.T) {
	a := conversationAgent(t)
	fakeToolEchoModel(t, a, "equipo_chase")
	rep, err := a.AnswerInSession("equipo-cafe", "Tengo 2,6 hectáreas de café, aplico 260 kg por hectárea, los sacos son de 50 kg a 180.000 pesos. ¿Cuántos sacos compro y cuánto pago?", false)
	if err != nil {
		t.Fatal(err)
	}
	// 2,6*260=676 kg → 14 sacos (redondeo compra) → 2.520.000
	for _, want := range []string{"14", "2.520.000"} {
		if !strings.Contains(rep.Text, want) {
			t.Fatalf("caficultor sin %q: %s", want, rep.Text)
		}
	}
	rep2, err := a.AnswerInSession("equipo-cafe", "¿Y si fueran 3 hectáreas?", false)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"16", "2.880.000"} {
		if !strings.Contains(rep2.Text, want) {
			t.Fatalf("seguimiento 3ha sin %q: %s", want, rep2.Text)
		}
	}
}

func TestEquipoPieVerazSinCitas(t *testing.T) {
	a := conversationAgent(t)
	a.setShowReasoning(true) // pie solo si el dueño pide traza (2026-12-19)
	rep := a.withReasoning(Reply{Text: "Busqué y no hubo resultados verificables.", Route: "web"})
	if strings.Contains(rep.Text, "cité fuentes") {
		t.Fatalf("pie afirma citas inexistentes: %s", rep.Text)
	}
	if !strings.Contains(rep.Text, "no hubo resultados verificables que citar") {
		t.Fatalf("pie no declara vacío: %s", rep.Text)
	}
	rep = a.withReasoning(Reply{Text: "Precio en https://example.com/flamma", Route: "web"})
	if !strings.Contains(rep.Text, "cité fuentes") {
		t.Fatalf("pie con enlace debe citar: %s", rep.Text)
	}
}
