package model

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

// M-328: cambio de proveedor en vivo sin arrastrar claves a
// otro host, y aviso claro cuando responde el respaldo.
func TestApplyProviderKeepsKeysWithTheirHost(t *testing.T) {
	t.Setenv("GROQ_API_KEY", "clave-groq-de-prueba")
	t.Setenv("OPENROUTER_API_KEY", "")
	c := &Client{Provider: "openrouter", BaseURL: "https://openrouter.ai/api/v1",
		APIKey: "clave-vieja", Cheap: "openrouter/auto",
		Fallbacks: []Endpoint{{BaseURL: "https://openrouter.ai/api/v1", Model: "otro", APIKey: "clave-vieja"}}}
	groq, _ := ProviderByID("groq")
	if reason, ok := c.ApplyProvider(groq); !ok {
		t.Fatalf("apply groq: %s", reason)
	}
	if c.Provider != "groq" || c.APIKey != "clave-groq-de-prueba" ||
		!strings.Contains(c.BaseURL, "groq.com") || c.Cheap != groq.DefaultCheap {
		t.Fatalf("tras cambio: %+v", c)
	}
	if len(c.Fallbacks) != 0 {
		t.Fatalf("fallback del proveedor viejo sobrevivió: %+v", c.Fallbacks)
	}
	// Sin clave configurada no cambia y nombra la variable.
	t.Setenv("MISTRAL_API_KEY", "")
	mistral, _ := ProviderByID("mistral")
	reason, ok := c.ApplyProvider(mistral)
	if ok || !strings.Contains(reason, "MISTRAL_API_KEY") || c.Provider != "groq" {
		t.Fatalf("sin clave: ok=%v reason=%q provider=%s", ok, reason, c.Provider)
	}
	// Opciones: listo/falta según variable, nunca el valor.
	for _, o := range c.ProviderOptions() {
		if o.Preset.ID == "groq" && (!o.Configured || !o.Current) {
			t.Fatalf("groq option: %+v", o)
		}
		if o.Preset.ID == "mistral" && o.Configured {
			t.Fatalf("mistral sin clave marcada lista: %+v", o)
		}
	}
}

func TestFallbackNoticeAndTestConnection(t *testing.T) {
	dead := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusServiceUnavailable)
		_, _ = w.Write([]byte(`{"error":"caido"}`))
	}))
	defer dead.Close()
	alive := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if strings.HasSuffix(r.URL.Path, "/models") {
			_, _ = w.Write([]byte(`{"data":[{"id":"modelo-respaldo"}]}`))
			return
		}
		_, _ = w.Write([]byte(`{"choices":[{"message":{"content":"respuesta del respaldo"},"finish_reason":"stop"}],"usage":{"prompt_tokens":3,"completion_tokens":2}}`))
	}))
	defer alive.Close()
	c := &Client{Provider: "custom", BaseURL: dead.URL, APIKey: "k",
		Cheap:     "modelo-caido",
		Fallbacks: []Endpoint{{BaseURL: alive.URL, Model: "modelo-respaldo", APIKey: "k2"}},
	}
	c.Sleep = func(time.Duration) {}
	answer, _, _, err := c.AskMessages("sys", "hola", false, 100)
	if err != nil || answer != "respuesta del respaldo" {
		t.Fatalf("fallback answer=%q err=%v", answer, err)
	}
	if !strings.Contains(c.LastFallback, "respondí automáticamente con el respaldo") ||
		!strings.Contains(c.LastFallback, "cambia de proveedor") ||
		!strings.Contains(c.LastFallback, "No cambié tu configuración") ||
		!strings.Contains(c.LastFallback, "sin perder tu mensaje") {
		t.Fatalf("aviso fallback: %q", c.LastFallback)
	}
	c.BaseURL = alive.URL
	n, err := c.TestConnection(context.Background())
	if err != nil || n != 1 {
		t.Fatalf("test connection n=%d err=%v", n, err)
	}
}
