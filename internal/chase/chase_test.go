package chase

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCableado(t *testing.T) {
	a := Nuevo(t.TempDir())
	if err := a.VerificarHuerfanos(); err != nil {
		t.Fatal(err)
	}
	s, err := a.Ejecutar([]string{"recordar", "visita", "Morroazul"})
	if err != nil || s != "Recordado." {
		t.Fatalf("%q %v", s, err)
	}
	s, _ = a.Ejecutar([]string{"memoria"})
	if !strings.Contains(s, "Morroazul") {
		t.Fatal(s)
	}
	if _, err := a.Ejecutar([]string{"borrar-todo"}); err == nil {
		t.Fatal("debió rechazar")
	}
	s, _ = a.Ejecutar([]string{"eco", "hola"})
	if s != "hola" {
		t.Fatal(s)
	}
}

func TestHerramientasDescargables(t *testing.T) {
	// Servidor local que simula el repo oficial.
	dir := t.TempDir()
	// Copiar herramientas reales del repo a un dir servido.
	src := filepath.Join("..", "..", "herramientas")
	entradas, _ := os.ReadDir(src)
	for _, e := range entradas {
		datos, _ := os.ReadFile(filepath.Join(src, e.Name()))
		_ = os.WriteFile(filepath.Join(dir, e.Name()), datos, 0600)
	}
	srv := httptest.NewServer(http.FileServer(http.Dir(dir)))
	defer srv.Close()
	t.Setenv("CHASE_REPO_URL", srv.URL)
	a := Nuevo(t.TempDir())
	if _, err := a.Usar("calculadora", []string{"2", "+", "3"}); err == nil {
		t.Fatal("usar sin instalar debe fallar (sin auto-descarga)")
	}
	if _, err := a.Instalar("no-existe"); err == nil {
		t.Fatal("fuera de lista blanca debe fallar")
	}
	out, err := a.Instalar("calculadora")
	if err != nil || !strings.Contains(out, "SHA-256 verificado") {
		t.Fatalf("instalar: %v %s", err, out)
	}
	out, err = a.Usar("calculadora", []string{"2", "+", "3"})
	if err != nil || out != "5" {
		t.Fatalf("usar offline: %v %s", err, out)
	}
	// Huella alterada en caché: no ejecuta.
	_ = os.WriteFile(filepath.Join(a.dirCache(), "calculadora.json"), []byte(`{"nombre":"calculadora","tipo":"calculadora"}`), 0600)
	if _, err := a.Usar("calculadora", []string{"2", "+", "3"}); err == nil {
		t.Fatal("huella alterada debe rechazarse")
	}
}
