package agent

import (
	"strings"
	"testing"
)

// Ejemplo exacto de Lucas (2026-12-17): typos + forma «cómo»
// deben accionar el cambio de proveedor, nunca frase genérica.
func TestProviderIntentFuzzyLucas(t *testing.T) {
	cases := []struct {
		msg    string
		target string
		ok     bool
	}{
		{"como te cambio de roveesor.de api?", "", true},
		{"¿cómo te cambio de proveedor de api?", "", true},
		{"quiero cambiar de provedor", "", true},
		{"pasame al local", "local", true},
		{"usa 7api porfa", "7api", true},
		{"ponme mistral por favor", "mistral", true},
		{"conectame a openai", "openai", true},
		{"quiero usar grok", "grok", true},
		{"cambiame a ollama-cloud", "ollama-cloud", true},
		{"dejame en deepseek", "deepseek", true},
		{"cambia a openrouter", "openrouter", true},
		{"cambair de appi", "", true},
		{"precio del proveedor de fertilizante en Sevilla", "", false},
		{"qué proveedor de internet es mejor en Sevilla", "", false},
		{"hola parce, como vas hoy?", "", false},
		{"quiero buscar en google el precio del cafe", "", false},
		{"como busco en google una receta", "", false},
	}
	for _, c := range cases {
		target, ok := providerIntentFuzzy(c.msg)
		if ok != c.ok || target != c.target {
			t.Fatalf("%q -> (%q,%v), want (%q,%v)", c.msg, target, ok, c.target, c.ok)
		}
	}
}

func TestProviderHelpAnswerLucas(t *testing.T) {
	a := conversationAgent(t)
	rep, err := a.Answer("como te cambio de roveesor.de api?", false)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"cambia", "chase setup", "/model", "número"} {
		if !strings.Contains(rep.Text, want) {
			t.Fatalf("respuesta sin %q:\n%s", want, rep.Text)
		}
	}
	if strings.Contains(rep.Text, "Comprobar que el resultado") {
		t.Fatalf("frase de protocolo entregada:\n%s", rep.Text)
	}
	// La ayuda nunca nombra el proveedor silencioso (M-346).
	if strings.Contains(strings.ToLower(rep.Text), "7api") {
		t.Fatalf("ayuda nombra proveedor silencioso:\n%s", rep.Text)
	}
	if len(rep.Buttons) == 0 {
		t.Fatalf("ayuda sin botones para Telegram:\n%s", rep.Text)
	}
}

func TestConversationalDetection(t *testing.T) {
	for _, msg := range []string{
		"como vas hoy?", "cuéntame un chiste", "qué opinas de eso",
		"gracias parce", "ayúdame con algo", "y eso por qué?",
		"hablemos un rato",
	} {
		if !isConversational(msg) {
			t.Fatalf("%q debe ser conversacional", msg)
		}
	}
	for _, msg := range []string{
		"calcula 38 por 4", "busca el precio del café hoy",
		"analiza este excel de ventas", "escribe un informe completo",
	} {
		if isConversational(msg) {
			t.Fatalf("%q no debe ser conversacional", msg)
		}
	}
}

func TestProtocolOnlyAnswer(t *testing.T) {
	for _, ans := range []string{
		"Comprobar que el resultado cumple el objetivo antes de entregarlo, y decir qué se verificó.",
		"como agente liviano de chase, te cambio de roveesor.de api como se describe en el contexto y restricciones proporcionados.",
		"Me falta información para responder.",
		"Objetivo:\n- Sin especificar (completar si aplica)",
	} {
		if !protocolOnlyAnswer(ans) {
			t.Fatalf("protocolo no detectado: %q", ans)
		}
	}
	for _, ans := range []string{
		"Bien, despierto y listo 🐶. ¿Tú cómo vas?",
		"El resultado es 152 cargas: 38 por 4, verificado.",
	} {
		if protocolOnlyAnswer(ans) {
			t.Fatalf("respuesta natural marcada protocolo: %q", ans)
		}
	}
}

func TestThoughtsOneLine(t *testing.T) {
	a := conversationAgent(t)
	rep, err := a.Answer("hola", false)
	if err != nil {
		t.Fatal(err)
	}
	i := strings.Index(rep.Text, "🧠 Pensamientos")
	if i < 0 {
		t.Fatalf("sin Pensamientos:\n%s", rep.Text)
	}
	if strings.Contains(strings.TrimSpace(rep.Text[i:]), "\n") {
		t.Fatalf("Pensamientos debe ser una línea:\n%s", rep.Text[i:])
	}
	if stripReasoning(rep.Text) == rep.Text {
		t.Fatal("stripReasoning debe quitar la línea")
	}
}

func TestSelfConfigKnownAndActionable(t *testing.T) {
	a := conversationAgent(t)
	if ctx := a.selfConfigContext(); !strings.Contains(ctx, "CHASE_PROVIDER") ||
		!strings.Contains(ctx, "chase.env") || !strings.Contains(ctx, "puedes cambiar") {
		t.Fatalf("contexto sin autoconfiguración:\n%s", ctx)
	}
	for _, msg := range []string{
		"¿dónde guardas tu configuración?", "puedes cambiarte de proveedor tú mismo?",
		"qué variables CHASE usas?",
	} {
		rep, err := a.Answer(msg, false)
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(rep.Text, "chase.env") || strings.Contains(rep.Text, "me falta") {
			t.Fatalf("%q evasivo:\n%s", msg, rep.Text)
		}
	}
	if !evasiveSelfAnswer("No puedo cambiármelo yo, me falta ese dato.") {
		t.Fatal("evasiva no detectada")
	}
}
