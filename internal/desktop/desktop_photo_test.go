package desktop

import (
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/iglm/chase/internal/agent"
)

// Corrección Lucas 2026-12-16: desktop sin spam de foto del
// perrito (resta profesionalismo); en su lugar, selector visible
// de proveedor y modelo con estado activo y probar conexión.
func TestDesktopSinSpamFotoConSelectorModelo(t *testing.T) {
	a, err := agent.New(t.TempDir(), t.TempDir()+"/ledger.jsonl")
	if err != nil {
		t.Fatal(err)
	}
	s := New(a)
	rec := httptest.NewRecorder()
	s.Handler().ServeHTTP(rec, httptest.NewRequest("GET", "/", nil))
	body := rec.Body.String()
	if rec.Code != 200 {
		t.Fatalf("desktop: %d", rec.Code)
	}
	for _, banned := range []string{`id="hero"`, "/chase-foto.jpg"} {
		if strings.Contains(body, banned) {
			t.Fatalf("desktop con spam de foto %q", banned)
		}
	}
	for _, want := range []string{
		`id="selProveedor"`, `id="selModelo"`, `id="modeloActivo"`,
		`id="btnCambiarProveedor"`, `id="btnCambiarModelo"`,
		`id="btnProbarApi"`, "/api/modelo/proveedor",
		"/api/modelo/modelo", "/api/modelo/probar", "Proveedor y modelo",
	} {
		if !strings.Contains(body, want) {
			t.Fatalf("desktop sin selector %q", want)
		}
	}
	// La ruta de la foto ya no existe.
	rec = httptest.NewRecorder()
	s.Handler().ServeHTTP(rec, httptest.NewRequest("GET", "/chase-foto.jpg", nil))
	if rec.Code == 200 {
		t.Fatal("la foto sigue servida en el desktop")
	}
	// API del selector exige token y no expone claves.
	rec = httptest.NewRecorder()
	s.Handler().ServeHTTP(rec, httptest.NewRequest("GET", "/api/modelo", nil))
	if rec.Code != 403 {
		t.Fatalf("api modelo sin token: %d", rec.Code)
	}
	req := httptest.NewRequest("GET", "/api/modelo", nil)
	req.Header.Set("X-Chase-Token", s.Token)
	rec = httptest.NewRecorder()
	s.Handler().ServeHTTP(rec, req)
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"options"`) {
		t.Fatalf("api modelo: %d %s", rec.Code, rec.Body.String())
	}
}
