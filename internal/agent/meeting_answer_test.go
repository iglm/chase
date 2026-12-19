package agent

import (
	"strings"
	"testing"
)

func TestMeetingNaturalLanguageSimulatedSpanish(t *testing.T) {
	a := &Agent{Cerebro: t.TempDir()}
	fakeNaturalModel(t, a)
	rep, err := a.Answer("empieza reunión", false)
	if err != nil || !strings.Contains(rep.Text, "consentimiento") {
		t.Fatalf("consent gate: %v %+v", err, rep)
	}
	rep, _ = a.Answer("empieza reunión con consentimiento de todos: café", false)
	if !strings.Contains(rep.Text, "Grabación local ACTIVA") {
		t.Fatalf("start: %s", rep.Text)
	}
	rep, _ = a.Answer("transcripción: Acordamos medir el lote el viernes. Responsable: Lucas. Tarea: hay que llevar la cinta mañana.", false)
	if !strings.Contains(rep.Text, "fragmento guardado") {
		t.Fatalf("chunk: %s", rep.Text)
	}
	rep, _ = a.Answer("cierra reunión y haz el acta", false)
	for _, want := range []string{"Acta local guardada", "## Acuerdos", "## Tareas"} {
		if !strings.Contains(rep.Text, want) {
			t.Fatalf("acta missing %q:\n%s", want, rep.Text)
		}
	}
	rep, _ = a.Answer("busca en reuniones medir lote", false)
	if !strings.Contains(rep.Text, ".md") {
		t.Fatalf("search: %s", rep.Text)
	}
}
