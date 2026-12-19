package agent

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/iglm/chase/internal/localhands"
	"github.com/iglm/chase/internal/notes"
)

// End-to-end route contract (auditoria 2026-12-15): the phrases
// Lucas really typed, plus their hijack siblings, through Answer()
// — not handlers in isolation.
func TestAuditoriaRutasCompletas(t *testing.T) {
	home := t.TempDir()
	_ = os.MkdirAll(filepath.Join(home, "Downloads"), 0o755)
	_ = os.WriteFile(filepath.Join(home, "Downloads", "factura.pdf"), []byte("x"), 0o644)
	a := testAgent(t, nil)
	a.Cerebro = t.TempDir()
	a.LedgerPath = filepath.Join(t.TempDir(), "ledger.jsonl")
	a.LocalHands = &localhands.Hands{Roots: []string{home}, Home: home}
	a.Notes = notes.New(filepath.Join(t.TempDir(), "notes.json"))
	fakeNaturalModel(t, a)
	ask := func(msg string) Reply {
		rep, err := a.Answer(msg, false)
		if err != nil {
			t.Fatalf("Answer(%q) err %v", msg, err)
		}
		return rep
	}
	// Lucas exact phrases list Downloads, 0 tokens, tool route.
	for _, phrase := range []string{
		"lista los arhivos en descargas",
		"en mi carpeta dedescarags",
		"muéstrame los archivos en descargas",
		"qué archivos hay en descargas",
		"abre descargas",
	} {
		rep := ask(phrase)
		if rep.Origin != origenModelo || !strings.Contains(rep.Text, "factura.pdf") {
			t.Errorf("%q -> route %q text %q, want tool listing Downloads", phrase, rep.Route, rep.Text)
		}
	}
	// Canonical shopping list reads what "al mercado" added.
	ask("agrega café al mercado")
	for _, phrase := range []string{"lista del mercado", "¿qué hay en la lista del mercado?", "muestra la lista del mercado"} {
		rep := ask(phrase)
		if !strings.Contains(rep.Text, "café") {
			t.Errorf("%q -> %q, want café from mercado", phrase, rep.Text)
		}
	}
	ask("anota leche en la lista del mercado")
	if rep := ask("lista del mercado"); !strings.Contains(rep.Text, "leche") {
		t.Errorf("anota en lista -> %q, want leche", rep.Text)
	}
	// Farm questions are not onboarding / budget / delegate.
	for _, phrase := range []string{
		"quiero empezar a cultivar café",
		"cuánto llevo gastado en fertilizante este año",
		"una tarea grande en gestión de proyectos",
	} {
		rep := ask(phrase)
		if strings.Contains(rep.Text, "Minuto 1") || strings.Contains(rep.Text, "tokens; te quedan") ||
			strings.Contains(rep.Text, "Encargo dejado") {
			t.Errorf("%q hijacked -> %q", phrase, rep.Text)
		}
	}
	// PDF action verbs go to local hands (confirmation), not ficha.
	rep := ask("borra el archivo factura.pdf")
	if strings.Contains(rep.Text, "páginas") || rep.Route == "pdf" {
		t.Errorf("borra pdf -> route %q text %q, want local hands", rep.Route, rep.Text)
	}
	// Deleting a note is not trashing a file.
	rep = ask("borra la nota de la finca")
	if strings.Contains(rep.Text, "papelera") {
		t.Errorf("borra nota -> %q, want notes route", rep.Text)
	}
}
