package agent

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestMetaGoalPlanPrompt(t *testing.T) {
	a := &Agent{LedgerPath: filepath.Join(t.TempDir(), "ledger.jsonl")}
	rep, err := a.Answer("/goal vender el libro de humicos sin gastar tokens", false)
	if err != nil || !strings.Contains(rep.Text, "Meta guardada") || rep.Input+rep.Output != 0 {
		t.Fatalf("goal: %v %+v", err, rep)
	}
	rep, _ = a.Answer("/goal", false)
	if !strings.Contains(rep.Text, "vender el libro") {
		t.Fatalf("goal summary: %s", rep.Text)
	}
	fakeNaturalModel(t, a)
	rep, _ = a.Answer("planifica: analizar costos de cafe en una tabla", false)
	if !strings.Contains(rep.Text, "Plan antes de ejecutar") {
		t.Fatalf("plan: %s", rep.Text)
	}
	rep, _ = a.Answer("mejora este prompt: peobar eso grande sin gastar tokens", false)
	if !strings.Contains(rep.Text, "Prompt mejorado") || !strings.Contains(rep.Text, "probar") {
		t.Fatalf("prompt: %s", rep.Text)
	}
}

// Regresión Lucas 2026-12-15 22:21: /goal buscar en «githun»
// repositorios de trading y decir «si» devolvía el saludo genérico.
// Ahora «sí» ejecuta la meta: busca web (typo corregido),
// sintetiza con fuentes citadas y completa la meta.
func TestGoalSiEjecutaBusqueda(t *testing.T) {
	a, _ := naturalAgent(t)
	a.LedgerPath = filepath.Join(t.TempDir(), "ledger.jsonl")
	rep, err := a.Answer("/goal busca en githun repositorios de trading para agentes y dame el listado", false)
	if err != nil || !strings.Contains(rep.Text, "Meta guardada") || !strings.Contains(rep.Text, "«sí»") {
		t.Fatalf("goal: %v %+v", err, rep)
	}
	rep, err = a.Answer("si", false)
	if err != nil {
		t.Fatalf("si: %v", err)
	}
	if strings.Contains(rep.Text, "Pregúntame en palabras normales") {
		t.Fatalf("«si» volvió al saludo genérico:\n%s", rep.Text)
	}
	if !strings.Contains(rep.Text, "Ejecutando tu meta") ||
		!strings.Contains(rep.Text, "Fuentes:") ||
		strings.Contains(rep.Text, "Resultados web") ||
		!strings.Contains(rep.Text, "Meta ejecutada y completada") {
		t.Fatalf("«si» no ejecutó la meta:\n%+v", rep)
	}
	if strings.Contains(rep.Text, "githun") && !strings.Contains(rep.Text, "github") {
		t.Fatalf("typo githun sin corregir:\n%s", rep.Text)
	}
	// Sin meta activa, «sí» pregunta a qué, no saluda como robot.
	rep, _ = a.Answer("sí", false)
	if !strings.Contains(rep.Text, "¿Sí a qué") {
		t.Fatalf("si sin meta: %s", rep.Text)
	}
}
