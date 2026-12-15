package library

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func writeDoc(t *testing.T, root, name, text string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(root, name), []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestSearchHybridFindsSynonymBM25Misses(t *testing.T) {
	root := t.TempDir()
	writeDoc(t, root, "cafe.md", "# Café\n\nLa fertilización del cafeto con urea y potasio en Sevilla, dosis por árbol y época de aplicación.\n")
	writeDoc(t, root, "platano.md", "# Plátano\n\nManejo de sigatoka y deshoje sanitario en plátano, control de humedad.\n")
	lib, _, err := Ensure(root)
	if err != nil {
		t.Fatal(err)
	}
	if hits := lib.Search("abonado", 5); len(hits) != 0 {
		t.Fatalf("BM25 should miss the synonym, got %+v", hits)
	}
	hits := lib.SearchHybrid("abonado", 5, 2)
	if len(hits) == 0 || hits[0].Path != "cafe.md" || !strings.Contains(hits[0].Citation, "cafe.md") {
		t.Fatalf("hybrid synonym hits=%+v", hits)
	}
	// Exact term still wins through the fused ranking.
	if hits := lib.SearchHybrid("sigatoka", 5, 2); len(hits) == 0 || hits[0].Path != "platano.md" {
		t.Fatalf("hybrid exact hits=%+v", hits)
	}
}

func TestSemanticSidecarPersistedReusedAndStaleRebuilt(t *testing.T) {
	root := t.TempDir()
	writeDoc(t, root, "cafe.md", "# Café\n\nLa fertilización del cafeto con urea en Sevilla.\n")
	lib, _, err := Ensure(root)
	if err != nil {
		t.Fatal(err)
	}
	stats, err := lib.EnsureSemantic()
	if err != nil || stats.Reused || stats.Indexed == 0 || stats.Bytes == 0 {
		t.Fatalf("first stats=%+v err=%v", stats, err)
	}
	sidecar := filepath.Join(root, DefaultSemanticName)
	info, err := os.Stat(sidecar)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0o600 {
		t.Fatalf("sidecar perms=%o want 600", info.Mode().Perm())
	}
	if want := int64(len(semanticMagic) + 2 + 4 + 32 + stats.Chunks*SemanticDim); info.Size() != want {
		t.Fatalf("sidecar size=%d want %d (128 B/chunk)", info.Size(), want)
	}

	// Reopen the heavy folder: vectors come from disk, no re-embed.
	lib2, rep2, err := Ensure(root)
	if err != nil {
		t.Fatal(err)
	}
	if rep2.SavedIndex {
		t.Fatal("unchanged library rewrote its JSON index")
	}
	stats2, err := lib2.EnsureSemantic()
	if err != nil || !stats2.Reused || stats2.Indexed != stats.Indexed {
		t.Fatalf("reused stats=%+v err=%v", stats2, err)
	}
	if hits := lib2.SearchHybrid("abonado", 5, 2); len(hits) == 0 || hits[0].Path != "cafe.md" {
		t.Fatalf("hybrid after reuse hits=%+v", hits)
	}

	// Corrupt sidecar: never trusted, rebuilt transparently.
	if err := os.WriteFile(sidecar, []byte("basura"), 0o600); err != nil {
		t.Fatal(err)
	}
	lib3, _, err := Ensure(root)
	if err != nil {
		t.Fatal(err)
	}
	stats3, err := lib3.EnsureSemantic()
	if err != nil || stats3.Reused || stats3.Indexed == 0 {
		t.Fatalf("corrupt-rebuild stats=%+v err=%v", stats3, err)
	}

	// Edited book: fingerprint mismatch, new content searchable.
	writeDoc(t, root, "cafe.md", "# Café\n\nEl riego por goteo del cafeto en época seca.\n")
	lib4, rep4, err := Ensure(root)
	if err != nil {
		t.Fatal(err)
	}
	if !rep4.SavedIndex {
		t.Fatal("changed library did not save its index")
	}
	stats4, err := lib4.EnsureSemantic()
	if err != nil || stats4.Reused {
		t.Fatalf("stale stats=%+v err=%v", stats4, err)
	}
	if hits := lib4.SearchHybrid("agua", 5, 2); len(hits) == 0 || hits[0].Path != "cafe.md" {
		t.Fatalf("hybrid after edit hits=%+v", hits)
	}
}

func TestSemanticSecretChunkNeverEmbedded(t *testing.T) {
	root := t.TempDir()
	writeDoc(t, root, "notas.md", "# Notas\n\napi_key=supersecreto123456 y fertilización del café.\n")
	writeDoc(t, root, "cafe.md", "# Café\n\nLa fertilización del cafeto con urea.\n")
	lib, _, err := Ensure(root)
	if err != nil {
		t.Fatal(err)
	}
	stats, err := lib.EnsureSemantic()
	if err != nil {
		t.Fatal(err)
	}
	if stats.SkippedSecret != 1 {
		t.Fatalf("skipped=%d stats=%+v", stats.SkippedSecret, stats)
	}
	data, err := os.ReadFile(filepath.Join(root, DefaultSemanticName))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(data), "supersecreto") {
		t.Fatal("secret leaked into semantic sidecar")
	}
}

func TestEnsureUnchangedKeepsIndexMtime(t *testing.T) {
	root := t.TempDir()
	writeDoc(t, root, "cafe.md", "# Café\n\nLa fertilización del cafeto.\n")
	if _, rep, err := Ensure(root); err != nil || !rep.SavedIndex {
		t.Fatalf("first rep=%+v err=%v", rep, err)
	}
	index := filepath.Join(root, DefaultIndexName)
	before, err := os.Stat(index)
	if err != nil {
		t.Fatal(err)
	}
	time.Sleep(20 * time.Millisecond)
	_, rep, err := Ensure(root)
	if err != nil {
		t.Fatal(err)
	}
	after, _ := os.Stat(index)
	if rep.SavedIndex || !after.ModTime().Equal(before.ModTime()) || after.Size() != before.Size() {
		t.Fatalf("unchanged index rewritten: saved=%v mtime %v->%v", rep.SavedIndex, before.ModTime(), after.ModTime())
	}
}
