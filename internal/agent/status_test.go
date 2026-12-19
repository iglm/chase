package agent

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/iglm/chase/internal/budget"
	"github.com/iglm/chase/internal/memory"
	"github.com/iglm/chase/internal/model"
	"github.com/iglm/chase/internal/router"
)

// Lucas 2026-12-15: `status` must show the API balance of the
// provider in use and the tokens spent with the model, detailed.
func TestStatusDetailedBalanceAndTokensByModel(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/auth/key" {
			t.Errorf("path %s", r.URL.Path)
		}
		fmt.Fprint(w, `{"data":{"usage":1.25,"limit":10,"limit_remaining":8.75,"is_free_tier":false}}`)
	}))
	defer srv.Close()
	store, err := memory.Load("../../examples/cerebro")
	if err != nil {
		t.Fatal(err)
	}
	ledger := budget.NewLedger(filepath.Join(t.TempDir(), "l.jsonl"))
	now := time.Now().UTC().Format(time.RFC3339)
	for _, e := range []budget.Entry{
		{Time: now, Model: "deepseek/deepseek-v4.1-flash", Input: 853, Output: 466, Route: "cheap", Source: budget.SourceProvider},
		{Time: now, Route: "deterministic", Kind: budget.KindTurn},
		{Time: now, Route: "cheap", Kind: budget.KindTurn},
	} {
		if err := ledger.Record(e); err != nil {
			t.Fatal(err)
		}
	}
	a := &Agent{
		Store: store, Ledger: ledger, Limits: budget.Default(),
		Router: &router.Router{Store: store},
		Client: &model.Client{Provider: "openrouter", BaseURL: srv.URL + "/v1",
			APIKey: "test-key", Cheap: "deepseek/deepseek-v4.1-flash",
			Strong: "anthropic/claude-sonnet-5.5", HTTP: srv.Client()},
	}
	rep, err := a.Answer("/status", false)
	if err != nil {
		t.Fatal(err)
	}
	if rep.Input+rep.Output != 0 {
		t.Fatalf("status must cost 0 model tokens: %+v", rep)
	}
	for _, want := range []string{
		"Estado de Chase", "Saldo API:", "quedan US$8.7500", "gastado US$1.2500",
		"Modelo diario: deepseek/deepseek-v4.1-flash", "Modelo fuerte: anthropic/claude-sonnet-5.5",
		"Tokens hoy: 1319 de 50000000", "quedan 49998681 del presupuesto diario",
		"Entrada 853 · Salida 466 · Llamadas al modelo 1",
		"deepseek/deepseek-v4.1-flash: 1319 tokens",
		"Turnos hoy: 2 (1 a 0 tokens, 1 con modelo)",
		"Últimos 7 días: 1319 tokens", "Total registrado: 1319 tokens",
		"Memoria:", "GemBridge:",
	} {
		if !strings.Contains(rep.Text, want) {
			t.Fatalf("status missing %q:\n%s", want, rep.Text)
		}
	}
	if strings.Contains(rep.Text, "test-key") {
		t.Fatal("key leaked in status")
	}
}

// M-205 maraton: "qué versión eres" fell to web search and failed;
// version is local state, deterministic 0 tokens.
func TestVersionQuestionDeterministic(t *testing.T) {
	a := &Agent{}
	for _, q := range []string{"qué versión eres", "que version tienes", "/version", "what version are you"} {
		rep, ok := a.metaAnswer(q)
		if !ok || !strings.Contains(rep.Text, "Chase ") || rep.Input+rep.Output != 0 {
			t.Fatalf("%q: %+v ok=%v", q, rep, ok)
		}
	}
}
