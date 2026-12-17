package desktop

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/iglm/chase/internal/agent"
)

// C1: la página incrusta el token, así que servirla sin token era
// entregar el control. Y un Host no-loopback (DNS rebinding) se
// rechaza en todo el mux, igual que un Origin cruzado.
func TestDesktopPaginaExigeTokenYHostLoopback(t *testing.T) {
	a, err := agent.New(t.TempDir(), t.TempDir()+"/ledger.jsonl")
	if err != nil {
		t.Fatal(err)
	}
	s := New(a)

	rec := httptest.NewRecorder()
	s.Handler().ServeHTTP(rec, testReq("GET", "/", nil))
	if rec.Code != http.StatusForbidden || strings.Contains(rec.Body.String(), s.Token) {
		t.Fatalf("página sin token: %d", rec.Code)
	}

	rec = httptest.NewRecorder()
	s.Handler().ServeHTTP(rec, testReq("GET", "/?token=incorrecto", nil))
	if rec.Code != http.StatusForbidden {
		t.Fatalf("página con token malo: %d", rec.Code)
	}

	rec = httptest.NewRecorder()
	s.Handler().ServeHTTP(rec, testReq("GET", "/?token="+s.Token, nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("página con token: %d", rec.Code)
	}

	// DNS rebinding: el dominio atacante llega en Host.
	req := testReq("GET", "/?token="+s.Token, nil)
	req.Host = "atacante.example:8765"
	rec = httptest.NewRecorder()
	s.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("host rebinding: %d", rec.Code)
	}

	// POST cruzado con token robado pero Origin ajeno.
	req = testReq("POST", "/api/chat", strings.NewReader(`{"message":"hola"}`))
	req.Header.Set("X-Chase-Token", s.Token)
	req.Header.Set("Origin", "https://atacante.example")
	rec = httptest.NewRecorder()
	s.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("origin cruzado: %d", rec.Code)
	}

	// Origin loopback (el navegador propio) sí pasa el guard.
	req = testReq("POST", "/api/chat", strings.NewReader(`{"message":"convierte 2 cargas a kilos"}`))
	req.Header.Set("X-Chase-Token", s.Token)
	req.Header.Set("Origin", "http://127.0.0.1:8765")
	rec = httptest.NewRecorder()
	s.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("origin loopback: %d %s", rec.Code, rec.Body.String())
	}
}
