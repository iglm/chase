package casework

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// All fixtures are 100% synthetic ("Proyecto Demo", "Documento A/B").
func fixture(t *testing.T) *Index {
	t.Helper()
	dir := t.TempDir()
	files := map[string]string{
		"DocumentoA.md": "# Proyecto Demo\nEstado: en curso\nPresupuesto: $1.500.000\nInicio 2026-01-10 del Proyecto Demo\n",
		"DocumentoB.md": "# Anexo\nEstado: cerrado\nVence el plazo 2026-02-01 para entregar informe\nVer DocumentoA.md\n",
		"notas.txt":     "Reunión 2026-01-20, monto USD 200\n",
	}
	for n, c := range files {
		if err := os.WriteFile(filepath.Join(dir, n), []byte(c), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	idx, err := Scan(dir)
	if err != nil || len(idx.Docs) != 3 {
		t.Fatalf("scan: %v docs=%d", err, len(idx.Docs))
	}
	return idx
}

func TestTimelineDeadlinesConflictsEvidence(t *testing.T) {
	idx := fixture(t)
	if tl := idx.Timeline(); len(tl) != 3 || !tl[0].Date.Before(tl[2].Date) {
		t.Fatalf("timeline %+v", tl)
	}
	now := time.Date(2026, 1, 25, 0, 0, 0, 0, time.UTC)
	dl := idx.Deadlines(now)
	if len(dl) != 1 || dl[0].DaysLeft != 7 || dl[0].Doc != "DocumentoB.md" {
		t.Fatalf("deadlines %+v", dl)
	}
	cf := idx.Conflicts()
	found := false
	for _, c := range cf {
		if c.Key == "estado" && len(c.Values) == 2 {
			found = true
		}
	}
	if !found {
		t.Fatalf("conflicts %+v", cf)
	}
	ev := idx.Find("proyecto", "demo")
	if len(ev) == 0 || ev[0].Line == 0 {
		t.Fatalf("evidence %+v", ev)
	}
	if am := idx.Amounts(); len(am[1500000]) != 1 {
		t.Fatalf("amounts %v", am)
	}
	s := idx.Summary(now)
	for _, want := range []string{"3 documentos", "Próximos vencimientos", "Contradicciones"} {
		if !strings.Contains(s, want) {
			t.Fatalf("summary missing %q:\n%s", want, s)
		}
	}
}
