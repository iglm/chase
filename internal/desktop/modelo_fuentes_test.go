package desktop

import (
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/iglm/chase/internal/agent"
)

// M-386: el asistente de Chase Desktop ofrece escoger fuente
// de modelo (automático, Hugging Face, Ollama, llama.cpp, API,
// determinista) con endpoints protegidos por token.
func TestDesktopFuentesModelo(t *testing.T) {
	a, err := agent.New(t.TempDir(), t.TempDir()+"/ledger.jsonl")
	if err != nil {
		t.Fatal(err)
	}
	s := New(a)
	rec := httptest.NewRecorder()
	s.Handler().ServeHTTP(rec, testReq("GET", "/?token="+s.Token, nil))
	body := rec.Body.String()
	for _, want := range []string{`id="selFuente"`, `id="hfRepo"`, `id="hfArchivo"`,
		`id="hfConfirmo"`, `id="btnFuente"`, "/api/modelo/fuente", "/api/modelo/fuentes",
		"Hugging Face", "Automático según mi equipo"} {
		if !strings.Contains(body, want) {
			t.Fatalf("desktop sin selector de fuente %q", want)
		}
	}
	// Sin token no hay fuentes.
	rec = httptest.NewRecorder()
	s.Handler().ServeHTTP(rec, testReq("GET", "/api/modelo/fuentes", nil))
	if rec.Code != 403 {
		t.Fatalf("fuentes sin token: %d", rec.Code)
	}
	req := testReq("GET", "/api/modelo/fuentes", nil)
	req.Header.Set("X-Chase-Token", s.Token)
	rec = httptest.NewRecorder()
	s.Handler().ServeHTTP(rec, req)
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"automatico"`) ||
		!strings.Contains(rec.Body.String(), `"huggingface"`) {
		t.Fatalf("api fuentes: %d %s", rec.Code, rec.Body.String())
	}
	// Elegir automático devuelve la explicación según el equipo.
	req = testReq("POST", "/api/modelo/fuente", strings.NewReader(`{"fuente":"automatico"}`))
	req.Header.Set("X-Chase-Token", s.Token)
	rec = httptest.NewRecorder()
	s.Handler().ServeHTTP(rec, req)
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), "Modo automático") {
		t.Fatalf("elegir automático: %d %s", rec.Code, rec.Body.String())
	}
}
