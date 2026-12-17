package desktop

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/iglm/chase/internal/agent"
)

func TestD51D100Endpoints(t *testing.T) {
	s := New(&agent.Agent{})
	mux := http.NewServeMux()
	s.registrarD51D100(mux)
	h := s.guard(mux)

	// sin token: denegado
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("GET", "http://127.0.0.1/api/d51/perfiles", nil))
	if rec.Code != http.StatusForbidden {
		t.Fatalf("sin token debió denegar: %d", rec.Code)
	}

	pedir := func(metodo, ruta, cuerpo string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(metodo, "http://127.0.0.1"+ruta, strings.NewReader(cuerpo))
		req.Header.Set("X-Chase-Token", s.Token)
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		return rec
	}

	if rec := pedir("GET", "/api/d51/perfiles", ""); rec.Code != 200 || !strings.Contains(rec.Body.String(), "Profundo") {
		t.Fatalf("perfiles: %d %s", rec.Code, rec.Body)
	}
	if rec := pedir("GET", "/api/d51/ayuda?pantalla=modelo", ""); !strings.Contains(rec.Body.String(), "Local") {
		t.Fatalf("ayuda: %s", rec.Body)
	}
	if rec := pedir("POST", "/api/d51/clasificar", `{"nombre":"guia.pdf","contenido":"%PDF-1.7"}`); !strings.Contains(rec.Body.String(), `"clase":"pdf"`) {
		t.Fatalf("clasificar: %s", rec.Body)
	}
	if rec := pedir("POST", "/api/d51/revisar-compartir", `{"contenido":"sk-1234567890abcdef","destinatarios":["a@b.co"]}`); !strings.Contains(rec.Body.String(), `"Seguro":false`) {
		t.Fatalf("revisar: %s", rec.Body)
	}
	if rec := pedir("GET", "/api/d51/diagnostico", ""); rec.Code != 200 || !strings.Contains(rec.Body.String(), "disco") {
		t.Fatalf("diagnóstico: %d %s", rec.Code, rec.Body)
	}
}
