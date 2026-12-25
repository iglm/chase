package memory

import (
	"path/filepath"
	"testing"
)

func TestBM25IndexIncrementalAndFuzzy(t *testing.T) {
	idx := NewBM25Index()
	if !idx.Upsert("cafe.md", 100, []byte("Cosecha de café en Armenia Quindío: 120 bultos de excelente calidad")) {
		t.Fatal("first upsert should index")
	}
	if idx.Upsert("cafe.md", 100, []byte("Cosecha de café en Armenia Quindío: 120 bultos de excelente calidad")) {
		t.Fatal("same mtime should skip reindex")
	}
	idx.Upsert("agua.md", 100, []byte("Mantenimiento del tanque de agua y bombeo solar"))

	// Exact + accent-insensitive search.
	hits := idx.Search("cafe quindio", 3)
	if len(hits) == 0 || hits[0].Path != "cafe.md" {
		t.Fatalf("expected cafe.md first, got %+v", hits)
	}
	// Typo-tolerant trigram search.
	fuzzy := idx.Search("coseca bulto", 3)
	if len(fuzzy) == 0 || fuzzy[0].Path != "cafe.md" {
		t.Fatalf("expected fuzzy hit cafe.md, got %+v", fuzzy)
	}

	// Persist and reload.
	p := filepath.Join(t.TempDir(), ".chase", "bm25-index.json")
	if err := idx.Save(p); err != nil {
		t.Fatal(err)
	}
	reloaded := LoadBM25Index(p)
	if len(reloaded.Docs) != 2 {
		t.Fatalf("reloaded docs=%d, want 2", len(reloaded.Docs))
	}
}
