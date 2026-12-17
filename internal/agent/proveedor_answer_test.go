package agent

import (
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"github.com/iglm/chase/internal/model"
)

// M-328 corrección: cambiar API/modelo en palabras normales,
// opciones numeradas y respuesta simple, sin pegar claves.
func TestProveedorAnswerNatural(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("CHASE_ENV_FILE", filepath.Join(dir, "chase.env"))
	t.Setenv("GROQ_API_KEY", "clave-de-prueba")
	// Catálogo falso para la prueba de conexión tras cambiar.
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"data":[{"id":"openai/gpt-oss-20b"}]}`))
	}))
	defer srv.Close()
	a := &Agent{
		Cerebro: dir, LedgerPath: filepath.Join(dir, "ledger.jsonl"),
		Client: &model.Client{Provider: "openrouter",
			BaseURL: "https://openrouter.ai/api/v1", APIKey: "vieja",
			Cheap: "openrouter/auto",
			HTTP:  &http.Client{Transport: rewriteTransport{target: srv.URL}}},
	}
	// Estado claro.
	rep, ok := a.proveedorAnswer("qué modelo estás usando", normLow("qué modelo estás usando"))
	if !ok || !strings.Contains(rep.Text, "Proveedor activo") ||
		!strings.Contains(rep.Text, "openrouter/auto") {
		t.Fatalf("estado = %q ok=%v", rep.Text, ok)
	}
	// La API falló -> lista numerada con estado por proveedor.
	rep, ok = a.proveedorAnswer("la API falló, cambia", normLow("la API falló, cambia"))
	if !ok || !strings.Contains(rep.Text, "1) OpenRouter") ||
		!strings.Contains(rep.Text, "responde solo el número") ||
		strings.Contains(rep.Text, "clave-de-prueba") {
		t.Fatalf("lista = %q ok=%v", rep.Text, ok)
	}
	// Respuesta simple: número de Groq en la lista.
	groqNum := 0
	for i, o := range a.Client.ProviderOptions() {
		if o.Preset.ID == "groq" {
			groqNum = i + 1
		}
	}
	rep, ok = a.proveedorAnswer(strings.TrimSpace(strings.Repeat("", 0))+itoa(groqNum), itoa(groqNum))
	if !ok || a.Client.Provider != "groq" || !strings.Contains(rep.Text, "Listo") {
		t.Fatalf("cambio por número = %q ok=%v provider=%s", rep.Text, ok, a.Client.Provider)
	}
	// Cambio directo por nombre a uno sin clave: explica variable.
	t.Setenv("MISTRAL_API_KEY", "")
	rep, ok = a.proveedorAnswer("usa el proveedor mistral", normLow("usa el proveedor mistral"))
	if !ok || !strings.Contains(rep.Text, "MISTRAL_API_KEY") ||
		a.Client.Provider != "groq" {
		t.Fatalf("sin clave = %q ok=%v", rep.Text, ok)
	}
	// Conversación común no secuestrada; número sin lista tampoco.
	if _, ok := a.proveedorAnswer("cuéntame un chiste", normLow("cuéntame un chiste")); ok {
		t.Fatal("conversación secuestrada")
	}
	if _, ok := a.proveedorAnswer("2", "2"); ok {
		t.Fatal("número sin lista pendiente secuestrado")
	}
}

type rewriteTransport struct{ target string }

func (rt rewriteTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	clone := req.Clone(req.Context())
	u := *req.URL
	base, _ := http.NewRequest("GET", rt.target, nil)
	u.Scheme, u.Host = base.URL.Scheme, base.URL.Host
	clone.URL = &u
	return http.DefaultTransport.RoundTrip(clone)
}

func itoa(n int) string {
	if n < 10 {
		return string(rune('0' + n))
	}
	return string(rune('0'+n/10)) + string(rune('0'+n%10))
}
