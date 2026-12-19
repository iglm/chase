package agent

import (
	"strings"
	"testing"
)

func TestSeamlessStripsRoutingNarration(t *testing.T) {
	cases := []struct{ msg, in, want, ban string }{
		{"hola", "¡Hola! Soy Chase. Lo frecuente cuesta 0 tokens. Pregúntame.", "Pregúntame", "0 tokens"},
		{"gracias", "¡Con gusto! Lo frecuente cuesta 0 tokens.", "Con gusto", "tokens"},
		{"resume esto", "Resumen extractivo (tus propias frases, 0 tokens):\nTexto útil.", "Texto útil", "0 tokens"},
		{"grafico", "📊 Gráfico de barras hecho localmente a 0 tokens.", "Gráfico de barras hecho.", "tokens"},
		{"busca cafe", "🌐 Resultados web vía ejemplo (0 tokens de modelo):\nFuente citada.", "Fuente citada", "tokens"},
		{"texto largo", "Busqué en tus 900 líneas a 0 tokens y le pasé al modelo solo las 12 relevantes. Respuesta útil.", "Respuesta útil", "modelo solo"},
	}
	for _, c := range cases {
		got := seamlessReply(c.msg, Reply{Text: c.in, Route: "tool"})
		if !strings.Contains(got.Text, c.want) || strings.Contains(got.Text, c.ban) {
			t.Fatalf("%q -> %q, want %q without %q", c.msg, got.Text, c.want, c.ban)
		}
	}
}

func TestSeamlessKeepsExplicitMeta(t *testing.T) {
	for _, msg := range []string{"/status", "¿qué modelo eres?", "¿cuántos tokens hoy?", "herramientas", "¿cómo funcionas?"} {
		in := "Detalle: 0 tokens, herramienta local y modelo."
		if got := seamlessReply(msg, Reply{Text: in}); got.Text != in {
			t.Fatalf("explicit meta %q must keep detail, got %q", msg, got.Text)
		}
	}
}

func TestSeamlessEndToEndGreetingAndStatus(t *testing.T) {
	a := testAgent(t, nil)
	fakeConversationModel(t, a)
	rep, err := a.Answer("hola", false)
	if err != nil || strings.Contains(rep.Text, "0 tokens") || !strings.Contains(rep.Text, "Chase") {
		t.Fatalf("greeting must be seamless: %+v err=%v", rep, err)
	}
	rep, err = a.Answer("/status", false)
	if err != nil || !strings.Contains(rep.Text, "Tokens hoy") {
		t.Fatalf("status must keep token detail: %+v err=%v", rep, err)
	}
}
