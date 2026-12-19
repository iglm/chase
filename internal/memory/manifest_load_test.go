package memory

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Auditoría de goroutines 2026-12-19: el manifiesto que Load
// ensambla en la misma pasada debe ser idéntico al que producía la
// segunda lectura secuencial con ScanIncremental, incluida la nota
// truncada cuya huella es del archivo completo.
func TestLoadManifiestoEnLaMismaPasada(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "nota.md"), []byte("El café necesita nitrógeno.\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	big := strings.Repeat("párrafo de memoria del cerebro con café y fertilización. ", MaxFileBytes/20)
	if err := os.WriteFile(filepath.Join(dir, "grande.md"), []byte(big), 0o600); err != nil {
		t.Fatal(err)
	}
	s, err := Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	want, _, _, err := ScanIncremental(dir, emptyManifest())
	if err != nil {
		t.Fatal(err)
	}
	if len(s.current().manifest.Files) != len(want.Files) {
		t.Fatalf("manifiesto Load = %d archivos, ScanIncremental = %d", len(s.current().manifest.Files), len(want.Files))
	}
	for rel, w := range want.Files {
		got, ok := s.current().manifest.Files[rel]
		if !ok || got != w {
			t.Fatalf("sello %s: Load %+v, ScanIncremental %+v", rel, got, w)
		}
	}
}
