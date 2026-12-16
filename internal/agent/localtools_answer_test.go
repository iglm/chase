package agent

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLocalToolsAnswerExplicitPrefixes(t *testing.T) {
	a := &Agent{}
	rep, ok := a.localToolsAnswer("herramientas locales")
	if !ok || !strings.Contains(rep.Text, "duplicados en") {
		t.Fatalf("list = %q ok=%v", rep.Text, ok)
	}
	if _, ok := a.localToolsAnswer("cuéntame un chiste de herramientas"); ok {
		t.Fatal("conversation hijacked by local tools route")
	}
	dir := t.TempDir()
	csv := filepath.Join(dir, "demo.csv")
	if err := os.WriteFile(csv, []byte("codigo,valor\nA1,10\nA1,20\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	rep, ok = a.localToolsAnswer("revisa tabla " + csv)
	if !ok || !strings.Contains(rep.Text, "hallazgos") {
		t.Fatalf("lint = %q ok=%v", rep.Text, ok)
	}
	rep, ok = a.localToolsAnswer("doctor completo " + dir)
	if !ok || !strings.Contains(rep.Text, "Doctor completo") {
		t.Fatalf("doctor = %q ok=%v", rep.Text, ok)
	}
}
