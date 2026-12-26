package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestRunMatchesAndDetectsMismatch(t *testing.T) {
	dir := t.TempDir()
	mustWrite := func(rel, body string) {
		t.Helper()
		p := filepath.Join(dir, rel)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	mustWrite("internal/buildinfo/buildinfo.go", "package buildinfo\nvar Version = \"0.68\"\n")
	mustWrite("docs/ESTADO.md", "Versión del código 0.68 · Version = \"0.68\"\n")
	mustWrite("docs/ESTADO.en.md", "Code version 0.68 · Version = \"0.68\"\n")
	mustWrite("CHANGELOG.md", "# Changelog\n\n## [0.68] - 2026-12-25\n")
	mustWrite("CHANGELOG.en.md", "# Changelog\n\n## [0.68] - 2026-12-25\n")

	if err := run(dir); err != nil {
		t.Fatalf("expected clean pass, got %v", err)
	}

	mustWrite("CHANGELOG.en.md", "# Changelog\n\n## [0.67] - 2026-12-25\n")
	if err := run(dir); err == nil {
		t.Fatal("expected error on version mismatch")
	}
}
