package agent

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/iglm/chase/internal/localhands"
)

func TestFastFindNaturalLanguage(t *testing.T) {
	home := t.TempDir()
	proj := filepath.Join(home, "proyecto")
	if err := os.MkdirAll(proj, 0o755); err != nil {
		t.Fatal(err)
	}
	files := map[string]string{
		"main.go":  "package main\n\n// saluda\nfunc Saluda() string { return \"broca\" }\nfunc main() { Saluda() }\n",
		"nota.md":  "# Café\nLa broca ataca.\n",
		"foto.pdf": "%PDF-1.4\n",
	}
	for name, content := range files {
		if err := os.WriteFile(filepath.Join(proj, name), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	a := &Agent{LocalHands: &localhands.Hands{Roots: []string{home}, Home: home}}
	cases := []struct{ msg, want string }{
		{`busca el texto "broca" en la carpeta proyecto`, "main.go"},
		{"busca archivos pdf en la carpeta proyecto", "foto.pdf"},
		{"estadísticas de la carpeta proyecto", "Go"},
		{"busca la función Saluda en la carpeta proyecto", "llamada"},
		{`mide 3 veces buscar "broca" en la carpeta proyecto`, "mediana"},
		{"renombrar la función Saluda a SaludaAlDueno en la carpeta proyecto", "sin tocar nada"},
	}
	for _, c := range cases {
		rep, ok := a.fastFindAnswer(c.msg)
		if !ok || !strings.Contains(rep.Text, c.want) {
			t.Fatalf("%q -> ok=%v text=%q, falta %q", c.msg, ok, rep.Text, c.want)
		}
		if rep.Route != "fastfind" {
			t.Fatalf("ruta inesperada %q", rep.Route)
		}
	}
	// The plan must not have renamed anything.
	data, _ := os.ReadFile(filepath.Join(proj, "main.go"))
	if !strings.Contains(string(data), "func Saluda()") {
		t.Fatal("el plan renombró sin confirmación")
	}
	rep, ok := a.fastFindAnswer("confirmo renombrar la función Saluda a SaludaAlDueno en la carpeta proyecto")
	if !ok || !strings.Contains(rep.Text, "Renombre aplicado") {
		t.Fatalf("confirmación: ok=%v %q", ok, rep.Text)
	}
	// Conversation and explicit web are never hijacked.
	for _, msg := range []string{"cuéntame un chiste", "busca en internet el precio del café hoy"} {
		if _, ok := a.fastFindAnswer(msg); ok {
			t.Fatalf("secuestró la conversación: %q", msg)
		}
	}
}
