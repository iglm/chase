package library

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// M-03: secret chunks never return via BM25, hybrid or FormatHits.
func TestSecretChunkNeverReturned(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "notas.md"),
		[]byte("# Oficina\n\nLa clave del wifi de la oficina es campo2026 para las planillas.\n\nEl wifi de la oficina sube planillas del café.\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	lib, _, err := Scan(dir)
	if err != nil {
		t.Fatal(err)
	}
	for _, hits := range [][]Hit{lib.Search("wifi oficina planillas", 5), lib.SearchHybrid("wifi oficina planillas", 5, 2)} {
		for _, h := range hits {
			if strings.Contains(h.Text, "campo2026") || strings.Contains(h.Snippet, "campo2026") {
				t.Fatalf("secreto devuelto: %+v", h)
			}
		}
		if strings.Contains(FormatHits(hits), "campo2026") {
			t.Fatal("secreto en FormatHits")
		}
	}
}
