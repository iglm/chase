package agent

import (
	"strings"
	"testing"

	"github.com/iglm/chase/internal/budget"
	"github.com/iglm/chase/internal/memory"
	"github.com/iglm/chase/internal/model"
	"github.com/iglm/chase/internal/router"
)

// conversationAgent mirrors production wiring: OpenRouter + cheap model
// configured (never called by deterministic intents), cerebro memory.
func conversationAgent(t *testing.T) *Agent {
	t.Helper()
	store, err := memory.Load("../../examples/cerebro")
	if err != nil {
		t.Fatal(err)
	}
	return &Agent{
		Store: store, Ledger: budget.NewLedger(t.TempDir() + "/l.jsonl"),
		Limits: budget.Default(), Router: &router.Router{Store: store},
		Client: &model.Client{BaseURL: "https://openrouter.ai/api/v1", APIKey: "test-key",
			Cheap: "deepseek-v4.1-flash"},
	}
}

// The exact bad experience Lucas reported: greeting, /status and
// "what model are you?" must feel natural, be truthful, cost
// 0 tokens and never dump memory.
func TestConversationGreetingStatusModel(t *testing.T) {
	a := conversationAgent(t)
	cases := []struct {
		msg  string
		want []string
	}{
		{"hola", []string{"Soy Chase"}},
		{"buenas tardes", []string{"Soy Chase"}},
		{"¿cómo estás?", []string{"Soy Chase"}},
		{"/status", []string{"Estado de Chase", "deepseek-v4.1-flash", "OpenRouter", "Tokens hoy:", "Memoria:", "GemBridge:"}},
		{"estado", []string{"Estado de Chase", "Tokens hoy:"}},
		{"¿qué modelo eres?", []string{"Soy Chase", "deepseek-v4.1-flash", "OpenRouter"}},
		{"¿quién eres?", []string{"Soy Chase", "agente liviano"}},
		{"what model are you?", []string{"I'm Chase", "deepseek-v4.1-flash"}},
		{"hello", []string{"I'm Chase"}},
		{"gracias", []string{"Con gusto"}},
		{"/help", []string{"/status", "busca:"}},
		{"/inventado", []string{"no lo conozco", "/help"}},
		{"hola, ¿qué hora es?", []string{"Son las"}},
	}
	for _, c := range cases {
		rep, err := a.Answer(c.msg, false)
		if err != nil {
			t.Fatalf("%q: %v", c.msg, err)
		}
		if rep.Input+rep.Output != 0 {
			t.Fatalf("%q must cost 0 tokens, got %d+%d (%s)", c.msg, rep.Input, rep.Output, rep.Text)
		}
		for _, want := range c.want {
			if !strings.Contains(rep.Text, want) {
				t.Fatalf("%q answer missing %q:\n%s", c.msg, want, rep.Text)
			}
		}
		if strings.Contains(rep.Text, "MEMORY.md") || strings.Contains(rep.Text, "presupuesto.md") {
			t.Fatalf("%q dumped memory:\n%s", c.msg, rep.Text)
		}
	}
}

// "¿Cómo ahorro tokens?" is an open question, not a budget readout.
func TestSaveTokensQuestionNotHijacked(t *testing.T) {
	a := conversationAgent(t)
	if res := a.Router.Route("¿cómo ahorro tokens?"); res.Handled {
		t.Fatalf("open question hijacked by router: %+v", res)
	}
	if res := a.Router.Route("¿cuántos tokens he gastado hoy?"); !res.Handled ||
		!strings.Contains(res.Answer, "Tokens hoy:") {
		t.Fatalf("budget question must be deterministic: %+v", res)
	}
}

// Memory must not contaminate: greetings/identity/unrelated queries
// retrieve nothing; a topical query still finds its snippet.
func TestMemoryDoesNotContaminate(t *testing.T) {
	a := conversationAgent(t)
	for _, q := range []string{"hola", "¿cómo estás?", "gracias", "fotosíntesis del café en Marte"} {
		if snips := a.Store.Search(q, 6000); len(snips) != 0 {
			t.Fatalf("query %q contaminated with %d snippets: %+v", q, len(snips), snips)
		}
		prompt, _, n := a.Dry(q)
		if n != 0 || strings.Contains(prompt, "Memoria relevante") {
			t.Fatalf("dry prompt for %q carries memory:\n%s", q, prompt)
		}
		if !strings.Contains(prompt, "Eres Chase") ||
			!strings.Contains(prompt, "deepseek-v4.1-flash") {
			t.Fatalf("dry prompt missing persona/identity:\n%s", prompt)
		}
	}
	if snips := a.Store.Search("presupuesto tokens agente", 6000); len(snips) == 0 {
		t.Fatal("topical query must still find memory")
	}
}

// Without a model, an open question gets a friendly honest answer,
// not a raw memory dump.
func TestNoModelFriendlyAnswer(t *testing.T) {
	a := conversationAgent(t)
	a.Client = &model.Client{BaseURL: "https://openrouter.ai/api/v1", Cheap: "deepseek-v4.1-flash"}
	rep, err := a.Answer("explícame la fotosíntesis en café", false)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rep.Text, "no tengo modelo configurado") ||
		!strings.Contains(rep.Text, "chase setup") {
		t.Fatalf("unfriendly no-model answer:\n%s", rep.Text)
	}
	if strings.Contains(rep.Text, "Sin modelo configurado (") {
		t.Fatalf("old robotic answer still present:\n%s", rep.Text)
	}
	// Identity/status stay truthful without a model too.
	rep, _ = a.Answer("¿qué modelo eres?", false)
	if !strings.Contains(rep.Text, "no tengo modelo configurado") {
		t.Fatalf("identity must admit no model:\n%s", rep.Text)
	}
	rep, _ = a.Answer("/status", false)
	if !strings.Contains(rep.Text, "sin configurar") {
		t.Fatalf("status must admit no model:\n%s", rep.Text)
	}
}

// Big tasks go to the shared workspace for Gemini, 0 tokens.
func TestDelegateBigTaskConversation(t *testing.T) {
	a := conversationAgent(t)
	// Disabled: honest, never pretends it delegated.
	rep, _ := a.Answer("tarea grande: auditar todo el libro con evidencia", false)
	if rep.Route != "delegate" || !strings.Contains(rep.Text, "no está configurado") {
		t.Fatalf("disabled shared space: %+v", rep)
	}
}

// Lucas 2026-12-15: Chase said "no navego la web" despite web:/lee:.
// Capability questions are deterministic and truthful, 0 tokens.
func TestConversationCanYouBrowse(t *testing.T) {
	a := conversationAgent(t)
	for _, msg := range []string{"puede navegar en la web?", "¿puedes navegar en internet?", "tienes acceso a internet?"} {
		rep, err := a.Answer(msg, false)
		if err != nil {
			t.Fatal(err)
		}
		if rep.Input+rep.Output != 0 || !(strings.Contains(rep.Text, "Sí navego") || strings.Contains(rep.Text, "Sí tengo conexión a la web")) {
			t.Fatalf("%q -> %+v", msg, rep)
		}
		if strings.Contains(rep.Text, "No, por defecto no navego") {
			t.Fatalf("old denial: %s", rep.Text)
		}
	}
	prompt, _, _ := a.Dry("hola")
	if !strings.Contains(prompt, "En ESTA llamada no tienes herramientas ni navegación") {
		t.Fatalf("persona missing capabilities:\n%s", prompt)
	}
}
