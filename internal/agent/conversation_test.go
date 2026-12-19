package agent

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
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

func fakeConversationModel(t *testing.T, a *Agent) {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Messages []struct{ Role, Content string } `json:"messages"`
		}
		_ = json.NewDecoder(r.Body).Decode(&req)
		all := ""
		current := ""
		for _, m := range req.Messages {
			all += m.Content + "\n"
			if i := strings.LastIndex(m.Content, "Mensaje actual del dueño: "); i >= 0 {
				current = strings.TrimSpace(m.Content[i+len("Mensaje actual del dueño: "):])
			}
		}
		low := strings.ToLower(current)
		if strings.Contains(all, "observación de herramienta") {
			low = "observación de herramienta"
		}
		content := "Soy Chase, tu agente liviano. ¿En qué te ayudo?"
		switch {
		case strings.Contains(low, "tarea grande:"):
			content = `{"herramienta":"delegar_encargo","args":{"consulta":"tarea grande: auditar todo el libro con evidencia"}}`
		case strings.Contains(low, "observación de herramienta"):
			content = "No está configurado el espacio compartido para delegar ese encargo."
		case strings.Contains(low, "qué modelo eres") || strings.Contains(low, "what model are you"):
			content = "Soy Chase; uso deepseek-v4.1-flash vía OpenRouter. I'm Chase."
		case low == "hello":
			content = "I'm Chase, your lightweight agent."
		case strings.Contains(low, "quién eres"):
			content = "Soy Chase, tu agente liviano."
		case strings.Contains(low, "estado"):
			content = "Estado de Chase: Tokens hoy: 0."
		case strings.Contains(low, "gracias"):
			content = "Con gusto."
		case strings.Contains(low, "qué hora es"):
			content = "Son las 10:00 a. m."
		case strings.Contains(low, "navegar") || strings.Contains(low, "internet"):
			content = "Sí navego la web cuando hace falta y cito fuentes."
		}
		fmt.Fprintf(w, `{"choices":[{"message":{"content":%q}}],"usage":{"prompt_tokens":10,"completion_tokens":5}}`, content)
	}))
	t.Cleanup(srv.Close)
	a.Client = &model.Client{BaseURL: srv.URL, APIKey: "test", Cheap: "deepseek-v4.1-flash", Provider: "openrouter"}
}

// The exact bad experience Lucas reported: greeting, /status and
// "what model are you?" must feel natural, be truthful, cost
// 0 tokens and never dump memory.
func TestConversationGreetingStatusModel(t *testing.T) {
	a := conversationAgent(t)
	fakeConversationModel(t, a)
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
		if strings.HasPrefix(c.msg, "/") && rep.Input+rep.Output != 0 {
			t.Fatalf("%q formal must cost 0 tokens, got %d+%d (%s)", c.msg, rep.Input, rep.Output, rep.Text)
		}
		if !strings.HasPrefix(c.msg, "/") && rep.Origin != origenModelo {
			t.Fatalf("%q natural must come from model, got origin %q route %q (%s)", c.msg, rep.Origin, rep.Route, rep.Text)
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
	fakeConversationModel(t, a)
	// Disabled: honest, never pretends it delegated.
	rep, _ := a.Answer("tarea grande: auditar todo el libro con evidencia", false)
	if rep.Origin != origenModelo || !strings.Contains(rep.Text, "No está configurado") {
		t.Fatalf("disabled shared space: %+v", rep)
	}
}

// Lucas 2026-12-15: Chase said "no navego la web" despite web:/lee:.
// Capability questions are deterministic and truthful, 0 tokens.
func TestConversationCanYouBrowse(t *testing.T) {
	a := conversationAgent(t)
	fakeConversationModel(t, a)
	for _, msg := range []string{"puede navegar en la web?", "¿puedes navegar en internet?", "tienes acceso a internet?"} {
		rep, err := a.Answer(msg, false)
		if err != nil {
			t.Fatal(err)
		}
		if rep.Origin != origenModelo || !(strings.Contains(rep.Text, "Sí navego") || strings.Contains(rep.Text, "Sí tengo conexión a la web")) {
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

// fakeToolEchoModel simula un modelo que elige una herramienta
// especializada y luego sintetiza su observación cercada.
func fakeToolEchoModel(t *testing.T, a *Agent, tool string) {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Messages []struct{ Role, Content string } `json:"messages"`
		}
		_ = json.NewDecoder(r.Body).Decode(&req)
		all := ""
		current := ""
		for _, m := range req.Messages {
			all += m.Content + "\n"
			if i := strings.LastIndex(m.Content, "Mensaje actual del dueño: "); i >= 0 {
				current = strings.TrimSpace(m.Content[i+len("Mensaje actual del dueño: "):])
				if j := strings.Index(current, "\n\n"); j >= 0 {
					current = current[:j]
				}
			}
		}
		content := ""
		if strings.Contains(all, "observación de herramienta") {
			label := strings.LastIndex(all, "etiqueta=\"observación de herramienta\"")
			start := -1
			if label >= 0 {
				if i := strings.Index(all[label:], ">>>"); i >= 0 {
					start = label + i
				}
			}
			end := strings.LastIndex(all, "<<<FIN-DATOS-")
			if start >= 0 && end > start {
				content = strings.TrimSpace(all[start+3 : end])
			}
			if strings.Contains(content, "TRANSIENT") || strings.Contains(content, "búsqueda web falló") {
				content = "La búsqueda web está apagada o falló; ni te desvío a mis archivos locales."
			}
			if content == "" {
				content = "Síntesis con la evidencia de la herramienta."
			}
		} else {
			content = fmt.Sprintf(`{"herramienta":%q,"args":{"consulta":%q}}`, tool, current)
		}
		fmt.Fprintf(w, `{"choices":[{"message":{"content":%q}}],"usage":{"prompt_tokens":10,"completion_tokens":5}}`, content)
	}))
	t.Cleanup(srv.Close)
	cheap := "modelo-falso"
	provider := ""
	if a.Client != nil {
		if a.Client.Cheap != "" {
			cheap = a.Client.Cheap
		}
		provider = a.Client.Provider
	}
	a.Client = &model.Client{BaseURL: srv.URL, APIKey: "test", Cheap: cheap, Provider: provider}
}

// fakeNaturalModel simula un modelo que decide la herramienta según
// el mensaje actual y luego sintetiza la observación cercada.
func fakeNaturalModel(t *testing.T, a *Agent) {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Messages []struct{ Role, Content string } `json:"messages"`
		}
		_ = json.NewDecoder(r.Body).Decode(&req)
		all, current := "", ""
		for _, m := range req.Messages {
			all += m.Content + "\n"
			if i := strings.LastIndex(m.Content, "Mensaje actual del dueño: "); i >= 0 {
				current = strings.TrimSpace(m.Content[i+len("Mensaje actual del dueño: "):])
				if j := strings.Index(current, "\n\n"); j >= 0 {
					current = current[:j]
				}
			}
		}
		content := "Soy Chase."
		if strings.Contains(all, "observación de herramienta") {
			label := strings.LastIndex(all, "etiqueta=\"observación de herramienta\"")
			start, end := -1, strings.LastIndex(all, "<<<FIN-DATOS-")
			if label >= 0 {
				if i := strings.Index(all[label:], ">>>"); i >= 0 {
					start = label + i
				}
			}
			if start >= 0 && end > start {
				content = strings.TrimSpace(all[start+3 : end])
			}
			if strings.Contains(content, "TRANSIENT") || strings.Contains(content, "búsqueda web falló") {
				content = "La búsqueda web está apagada o falló; ni te desvío a mis archivos locales."
			}
			if content == "" {
				content = "Síntesis con la evidencia de la herramienta."
			}
		} else {
			low := strings.ToLower(current)
			tool := ""
			switch {
			case strings.Contains(all, "MORRO-AZUL-42"):
				content = "Resumen en una frase: El café pergamino seco se vende por carga de 125 kilos.\nClave final: MORRO-AZUL-42"
			case strings.Contains(low, "tarea grande") || strings.Contains(low, "tarea de examen") || strings.Contains(low, "parte por parte") || strings.Contains(low, "\n1."):
				tool = "comandante_chase"
			case strings.Contains(low, "reuniones") || strings.Contains(low, "reunión"):
				tool = "reuniones"
			case strings.Contains(low, "recuérdame") || strings.Contains(low, "recuerdame"):
				tool = "resumen_dia"
			case strings.Contains(low, "memoria") && strings.Contains(low, "cálculo"):
				tool = "enjambre_chase"
			case strings.HasPrefix(low, "planifica:"):
				tool = "meta_chase"
			case strings.Contains(low, "busca") || strings.Contains(low, "precio actual") || strings.Contains(low, "dólar hoy") || strings.Contains(low, "dolar hoy"):
				content = fmt.Sprintf(`{"herramienta":"buscar_web","args":{"consulta":%q}}`, cleanSearchQuery(current))
			case strings.Contains(low, "lucas mateo tabares franco") || strings.Contains(low, "quién soy") || strings.Contains(low, "cómo me llamo"):
				content = "Eres Lucas Mateo Tabares Franco, según lo que tengo guardado localmente."
			case strings.Contains(low, "conectores") || strings.HasPrefix(low, "mcp ") || strings.HasPrefix(low, "cli ") || strings.Contains(low, "lista mcp") || strings.Contains(low, "lista cli"):
				tool = "conectores_chase"
			case strings.Contains(low, "correo") || strings.Contains(low, "gmail"):
				tool = "correo_chase"
			case strings.Contains(low, "ayuda") || strings.Contains(low, "what can you do") || strings.Contains(low, "qué puedes hacer") || strings.Contains(low, "que puedes hacer") || strings.Contains(low, "swarm") || strings.Contains(low, "enjambre") || strings.Contains(low, "subagente") || strings.Contains(low, "primero calcula") || strings.Contains(low, "en paralelo") || strings.Count(low, "cuánto es") >= 2 || strings.Count(low, "cuanto es") >= 2 || strings.Contains(low, "memoria") && strings.Contains(low, "cálculo"):
				tool = "enjambre_chase"
			case strings.Contains(low, "ingiere") || strings.Contains(low, "adjunto") || strings.HasPrefix(low, "lee ") && strings.Contains(low, ".csv"):
				tool = "documentos"
			case strings.Contains(low, "evento") || strings.Contains(low, "agenda una"):
				tool = "manos_locales"
			case strings.Contains(low, "reunión") || strings.Contains(low, "reunion") || strings.Contains(low, "transcripción") || strings.Contains(low, "transcripcion") || strings.Contains(low, "acta"):
				tool = "reuniones"
			case strings.Contains(low, "celular") || strings.Contains(low, "reno") || strings.Contains(low, "diagnóstico") || strings.Contains(low, "diagnostico"):
				tool = "equipo_chase"
			case strings.Contains(low, "git") || strings.Contains(low, "repo"):
				tool = "memoria_chase"
			case strings.HasPrefix(low, "anota") || strings.HasPrefix(low, "apunta"):
				tool = "anotar_nota"
			case strings.Contains(low, "compré") || strings.Contains(low, "wifi") || strings.Contains(low, "cada 2 horas") || strings.Contains(low, "nota") || strings.Contains(low, "mercado") || strings.Contains(low, "tarea") || strings.Contains(low, "programado") || strings.Contains(low, "cancela el cron") || strings.Contains(low, "cada día") || strings.Contains(low, "cada dia") || strings.Contains(low, "recuérdame") || strings.Contains(low, "recuerdame") || strings.Contains(low, "encárgale") || strings.Contains(low, "encargos") || strings.Contains(low, "copia de mis datos") || strings.Contains(low, "resumen de la mañana") || strings.Contains(low, "agenda") || strings.Contains(low, "programa") || strings.Contains(low, "recordatorio") || strings.Contains(low, "resumen del día") || strings.Contains(low, "resumen del dia"):
				tool = "resumen_dia"
			case strings.Contains(low, "carta") || strings.Contains(low, "documento") || strings.Contains(low, "borrador") || strings.Contains(low, "automatiz") || strings.Contains(low, "archivo") || strings.Contains(low, "descargas") || strings.Contains(low, "carpeta") || strings.Contains(low, "proyecto"):
				tool = "manos_locales"
			case strings.Contains(low, "razonamiento") || strings.Contains(low, "cronjob") || strings.Contains(low, "meta") || strings.Contains(low, "prompt") || strings.Contains(low, "informe de mejoras") || strings.Contains(low, "actualiza"):
				tool = "meta_chase"
			case strings.Contains(low, "estado"):
				tool = "estado_chase"
			case strings.Contains(low, "herramientas") || strings.Contains(low, "mide ") || strings.Contains(low, "gpx") || strings.Contains(low, "carga") || strings.Contains(low, "cuant") || strings.Contains(low, "sumame") || strings.Contains(low, "dividido") || strings.Contains(low, "día hábil") || strings.Contains(low, "planifica la fertilización") || strings.Contains(low, "calcula") || strings.Contains(low, "convierte") || strings.Contains(low, "festivo") || strings.Contains(low, "plantas") || strings.Contains(low, "bultos") || strings.Contains(low, "dosis") || strings.Contains(low, "fertilizante") || strings.Contains(low, "dosis") || strings.Contains(low, "arroba") || strings.Contains(low, "festivo") || strings.Contains(low, "densidad") || strings.Contains(low, "% de") || strings.Contains(low, "cuánto es") || strings.Contains(low, "cuanto es"):
				tool = "herramientas_locales"
			case strings.Contains(all, "MORRO-AZUL-42") || len([]rune(current)) > 600:
				content = "Resumen en una frase: El café pergamino seco se vende por carga de 125 kilos.\nClave final: MORRO-AZUL-42"
			}
			if tool != "" {
				content = fmt.Sprintf(`{"herramienta":%q,"args":{"consulta":%q}}`, tool, current)
			}
		}
		fmt.Fprintf(w, `{"choices":[{"message":{"content":%q}}],"usage":{"prompt_tokens":10,"completion_tokens":5}}`, content)
	}))
	t.Cleanup(srv.Close)
	cheap, provider := "modelo-falso", ""
	if a.Client != nil {
		if a.Client.Cheap != "" {
			cheap = a.Client.Cheap
		}
		provider = a.Client.Provider
	}
	a.Client = &model.Client{BaseURL: srv.URL, APIKey: "test", Cheap: cheap, Provider: provider}
}
