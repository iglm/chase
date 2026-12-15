package router

import (
	"strings"
	"testing"
	"time"

	"github.com/iglm/agente-liviano-go/internal/budget"
	"github.com/iglm/agente-liviano-go/internal/memory"
	"github.com/iglm/agente-liviano-go/internal/packer"
)

func TestDeterministicZeroTokens(t *testing.T) {
	r := &Router{Now: func() time.Time { return time.Date(2026, 12, 15, 1, 30, 0, 0, time.UTC) }}
	for _, msg := range []string{"¿qué hora es?", "fecha", "ayuda"} {
		res := r.Route(msg)
		if !res.Handled || res.Route != "deterministic" {
			t.Fatalf("%q should be deterministic, got %+v", msg, res)
		}
	}
	if res := r.Route("explícame la fotosíntesis en café"); res.Handled {
		t.Fatal("open question must fall through to the model")
	}
}

func TestMemorySearchAndPackBudget(t *testing.T) {
	store, err := memory.Load("../../examples/cerebro")
	if err != nil {
		t.Fatal(err)
	}
	snips := store.Search("presupuesto tokens agente", 6000)
	if len(snips) == 0 {
		t.Fatal("expected memory hits")
	}
	prompt, est := packer.Pack("¿cómo ahorro tokens?", snips, 300)
	if est > 320 {
		t.Fatalf("packed prompt over budget: %d tokens", est)
	}
	if !strings.Contains(prompt, "Pregunta:") {
		t.Fatal("prompt missing question")
	}
}

func TestBudgetFailsClosed(t *testing.T) {
	lim := budget.Default()
	l := budget.NewLedger(t.TempDir() + "/ledger.jsonl")
	if err := l.Check(lim, lim.MaxInputPerTurn+1); err == nil {
		t.Fatal("over-budget input must be refused")
	}
	if err := l.Record(budget.Entry{Input: lim.MaxPerDay, Output: 0}); err != nil {
		t.Fatal(err)
	}
	if err := l.Check(lim, 10); err == nil {
		t.Fatal("exhausted daily budget must be refused")
	}
	if budget.EstimateTokens("") != 0 || budget.EstimateTokens("hola mundo") == 0 {
		t.Fatal("token estimator broken")
	}
}
