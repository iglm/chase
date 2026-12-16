package agent

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/iglm/chase/internal/localhands"
)

func TestLocalHandsNatural(t *testing.T) {
	home := t.TempDir()
	_ = os.MkdirAll(filepath.Join(home, "Downloads"), 0o755)
	_ = os.WriteFile(filepath.Join(home, "Downloads", "notas.txt"), []byte("hola"), 0o644)
	a := &Agent{LocalHands: &localhands.Hands{Roots: []string{home}, Home: home}}

	rep, ok := a.localHandsAnswer("puedes usar mi computador")
	if !ok || !strings.Contains(rep.Text, "manos locales") || rep.Input != 0 {
		t.Fatalf("describe: %+v", rep)
	}
	rep, ok = a.localHandsAnswer("lista archivos en Descargas")
	if !ok || !strings.Contains(rep.Text, "notas.txt") {
		t.Fatalf("list: %+v", rep)
	}
	// Acting asks first, then confirma: executes.
	rep, ok = a.localHandsAnswer("crea carpeta Proyectos")
	if !ok || !strings.Contains(rep.Text, "confirma:") {
		t.Fatalf("ask first: %+v", rep)
	}
	a.confirmedOnce = true
	rep, ok = a.localHandsAnswer("crea carpeta Proyectos")
	if !ok || !strings.Contains(rep.Text, "Carpeta creada") {
		t.Fatalf("confirmed mkdir: %+v", rep)
	}
	if _, err := os.Stat(filepath.Join(home, "Proyectos")); err != nil {
		t.Fatal(err)
	}
}

func TestLocalHandsLucasTyposNoHijack(t *testing.T) {
	home := t.TempDir()
	_ = os.MkdirAll(filepath.Join(home, "Downloads"), 0o755)
	_ = os.WriteFile(filepath.Join(home, "Downloads", "factura.pdf"), []byte("x"), 0o644)
	a := &Agent{LocalHands: &localhands.Hands{Roots: []string{home}, Home: home}}
	for _, phrase := range []string{
		"lista los arhivos en descargas",
		"en mi carpeta dedescarags",
		"en mi carpeta de descargas",
		"lista archivos en Descargas",
		"muéstrame qué hay en Downloads",
		"muestrame que hay en descargas",
		"list files in Downloads",
		"show files in Downloads",
	} {
		rep, ok := a.localHandsAnswer(phrase)
		if !ok || !strings.Contains(rep.Text, "factura.pdf") || rep.Route != "tool" {
			t.Fatalf("%q hijacked: %+v", phrase, rep)
		}
	}
	// Shopping list still works and is not claimed by hands.
	if _, ok := a.localHandsAnswer("lista del mercado"); ok {
		t.Fatal("mercado claimed by local hands")
	}
}
