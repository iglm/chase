package model

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

// Regresión Lucas 2026-12-22: el aviso de respaldo debe nombrar
// el principal real escogido (gpt-6.3-astra), también cuando el
// principal está en enfriamiento y el respaldo responde sin que
// el principal haya fallado en ese turno. Nunca se responde con
// otro modelo en silencio ni se nombra un principal que no es el
// escogido.
func TestAvisoRespaldoNombraPrincipalEscogido(t *testing.T) {
	alive := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"choices":[{"message":{"content":"ok del respaldo"}}],"usage":{"prompt_tokens":3,"completion_tokens":2}}`))
	}))
	defer alive.Close()
	c := &Client{Provider: "custom", BaseURL: alive.URL, APIKey: "k",
		Cheap:     "gpt-6.3-astra",
		Fallbacks: []Endpoint{{BaseURL: alive.URL, Model: "deepseek-v4-flash-0731", APIKey: "k"}},
	}
	c.Sleep = func(time.Duration) {}
	// Principal en enfriamiento: el orden lo hunde y responde el
	// respaldo sin fallo del principal en este turno.
	c.tripBreaker(Endpoint{BaseURL: alive.URL, Model: "gpt-6.3-astra", APIKey: "k"})
	answer, _, _, err := c.AskMessages("sys", "hola", false, 100)
	if err != nil || answer != "ok del respaldo" {
		t.Fatalf("answer=%q err=%v", answer, err)
	}
	if !strings.Contains(c.LastFallback, "principal gpt-6.3-astra") ||
		!strings.Contains(c.LastFallback, "respaldo deepseek-v4-flash-0731") {
		t.Fatalf("aviso no nombra principal escogido y respaldo: %q", c.LastFallback)
	}
}
