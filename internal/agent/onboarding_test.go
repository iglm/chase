package agent

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func onboardingAgent(t *testing.T) *Agent {
	t.Helper()
	a := &Agent{Cerebro: t.TempDir()}
	a.forgetFolder()
	t.Cleanup(a.forgetFolder)
	return a
}

func TestOnboardingGuideWithoutCommands(t *testing.T) {
	a := onboardingAgent(t)
	for _, msg := range []string{"quiero empezar", "¿cómo empiezo con mi primera carpeta?", "no sé comandos"} {
		rep, ok := a.folderAnswer(msg)
		if !ok || rep.Route != "onboarding" {
			t.Fatalf("%q rep=%+v ok=%v", msg, rep, ok)
		}
		for _, want := range []string{"2 minutos", "sin comandos", "mi primera carpeta es ~/Libros", "busca abonado en mi carpeta", "0 tokens"} {
			if !strings.Contains(rep.Text, want) {
				t.Fatalf("%q missing %q in %q", msg, want, rep.Text)
			}
		}
	}
	rep, ok := a.folderAnswer("how do i start with my first folder")
	if !ok || !strings.Contains(rep.Text, "my first folder is ~/Books") {
		t.Fatalf("english guide rep=%+v ok=%v", rep, ok)
	}
}

func TestFirstFolderThenPlainQuestion(t *testing.T) {
	a := onboardingAgent(t)
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "cafe.md"),
		[]byte("# Café robusta\n\nLa fertilización del cafeto con urea y potasio en Sevilla.\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	rep, ok := a.folderAnswer("mi primera carpeta es " + root)
	if !ok || rep.Route != "library" {
		t.Fatalf("first folder rep=%+v ok=%v", rep, ok)
	}
	for _, want := range []string{"Ya quedó tu primera carpeta", "busca Café robusta en mi carpeta", "qué hay en mi carpeta", "nada sube a internet"} {
		if !strings.Contains(rep.Text, want) {
			t.Fatalf("missing %q in %q", want, rep.Text)
		}
	}
	if got := a.rememberedFolder(); got != root {
		t.Fatalf("remembered=%q want %q", got, root)
	}
	// Minute 2: no path repeated, synonym understood, citation given.
	rep, ok = a.folderAnswer("busca abonado en mi carpeta")
	if !ok || !strings.Contains(rep.Text, "cafe.md") || !strings.Contains(rep.Text, "Memoria semántica local") {
		t.Fatalf("follow-up rep=%+v ok=%v", rep, ok)
	}
	// Second search reuses the semantic sidecar.
	rep, ok = a.folderAnswer("busca abonado en mi carpeta")
	if !ok || !strings.Contains(rep.Text, "reutilizada") {
		t.Fatalf("reuse rep=%+v ok=%v", rep, ok)
	}
	rep, ok = a.folderAnswer("olvida mi carpeta")
	if !ok || a.rememberedFolder() != "" || !strings.Contains(rep.Text, "olvidé tu carpeta") {
		t.Fatalf("forget rep=%+v ok=%v remembered=%q", rep, ok, a.rememberedFolder())
	}
}

func TestOnboardingMissingFolderAndNoHijack(t *testing.T) {
	a := onboardingAgent(t)
	rep, ok := a.folderAnswer("mi primera carpeta es /no/existe/chase-libros")
	if !ok || !strings.Contains(rep.Text, "No encontré la carpeta") || a.rememberedFolder() != "" {
		t.Fatalf("missing rep=%+v ok=%v", rep, ok)
	}
	for _, msg := range []string{"qué es una carpeta compartida", "borra la carpeta /tmp/x", "explícame la fotosíntesis"} {
		if rep, ok := a.folderAnswer(msg); ok {
			t.Fatalf("%q hijacked: %+v", msg, rep)
		}
	}
}
