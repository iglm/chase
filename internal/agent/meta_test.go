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
	rep, _ = a.Answer("planifica: analizar costos de cafe en una tabla", false)
	if !strings.Contains(rep.Text, "Plan antes de ejecutar") {
		t.Fatalf("plan: %s", rep.Text)
	}
	rep, _ = a.Answer("mejora este prompt: peobar eso grande sin gastar tokens", false)
	if !strings.Contains(rep.Text, "Prompt mejorado") || !strings.Contains(rep.Text, "probar") {
		t.Fatalf("prompt: %s", rep.Text)
	}
}
