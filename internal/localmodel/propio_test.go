package localmodel

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestModeloPropioSinPuertaLicencia(t *testing.T) {
	payload := []byte("gguf-propio")
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { _, _ = w.Write(payload) }))
	defer srv.Close()
	m := Model{Name: "Propio", File: "propio.gguf", URL: srv.URL + "/propio.gguf", SizeBytes: int64(len(payload)), License: "other/mixed (la que sea)", MinRAMGB: 5}
	if txt := TextoModeloPropio(m, Hardware{RAMGB: 4}); !strings.Contains(txt, "no lo recomienda ni lo bloquea") || !strings.Contains(txt, "puede no caber") {
		t.Fatalf("texto propio: %s", txt)
	}
	dst, err := DescargarPropio(m, t.TempDir(), nil)
	if err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(dst); string(b) != string(payload) {
		t.Fatalf("contenido %q", b)
	}
	// Ruta local también, sin licencia.
	src := filepath.Join(t.TempDir(), "local.gguf")
	_ = os.WriteFile(src, payload, 0o644)
	m2 := Model{Name: "Local", File: "local.gguf", URL: src, SizeBytes: int64(len(payload))}
	if _, err := DescargarPropio(m2, t.TempDir(), nil); err != nil {
		t.Fatal(err)
	}
}
