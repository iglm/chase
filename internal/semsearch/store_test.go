package semsearch

import (
	"os"
	"path/filepath"
	"sync"
	"testing"
)

func TestLocalStoreUpsertDedup(t *testing.T) {
	store := NewLocalStore()
	c1 := ChunkStructured("doc-a", "Guia", "El cultivo de cafe requiere buen drenaje y sombra regulada.", 200, 0)
	if len(c1) != 1 {
		t.Fatalf("expected 1 chunk from ChunkStructured, got %d", len(c1))
	}

	if got := store.Upsert(c1); got != 1 {
		t.Fatalf("expected 1 inserted chunk, got %d", got)
	}
	if store.Len() != 1 {
		t.Fatalf("expected Len() == 1, got %d", store.Len())
	}

	// Re-inserting same ContentHash with updated metadata should not duplicate.
	updated := c1[0]
	updated.Title = "Guia Actualizada"
	if got := store.Upsert([]ChunkRecord{updated}); got != 0 {
		t.Fatalf("expected 0 newly inserted chunks on duplicate hash, got %d", got)
	}
	if store.Len() != 1 {
		t.Fatalf("expected Len() == 1 after dedup upsert, got %d", store.Len())
	}
	hits := store.SearchHybrid("cafe drenaje", 5, "")
	if len(hits) != 1 || hits[0].Chunk.Title != "Guia Actualizada" {
		t.Fatalf("expected updated metadata to persist in place, got %+v", hits)
	}

	// Empty ContentHash should be computed from Text and deduplicated.
	noHash := ChunkRecord{
		Source: "doc-b",
		Title:  "Duplicado",
		Text:   c1[0].Text,
	}
	if got := store.Upsert([]ChunkRecord{noHash}); got != 0 {
		t.Fatalf("expected empty-hash duplicate to dedup against existing hash, got inserted=%d", got)
	}

	distinct := ChunkRecord{
		Source: "doc-b",
		Title:  "Riego",
		Text:   "El riego por goteo reduce perdidas de agua en verano.",
	}
	if got := store.Upsert([]ChunkRecord{distinct}); got != 1 {
		t.Fatalf("expected 1 inserted chunk for distinct text, got %d", got)
	}
	if store.Len() != 2 {
		t.Fatalf("expected Len() == 2, got %d", store.Len())
	}
}

func TestLocalStoreDeleteBySource(t *testing.T) {
	store := NewLocalStore()
	chunks := append(
		ChunkStructured("src-1", "Doc 1", "# Intro\n\nControl de plagas en cafetales.\n\n# Cierre\n\nRegistro de cosecha semanal.", 200, 0),
		ChunkStructured("src-2", "Doc 2", "Manejo de suelos acidos con cal dolomita.", 200, 0)...,
	)
	store.Upsert(chunks)
	total := store.Len()
	if total < 3 {
		t.Fatalf("expected at least 3 chunks, got %d", total)
	}

	if del := store.DeleteBySource("nonexistent"); del != 0 {
		t.Fatalf("expected 0 deleted for missing source, got %d", del)
	}

	del := store.DeleteBySource("src-1")
	if del != total-1 {
		t.Fatalf("expected %d deleted from src-1, got %d", total-1, del)
	}
	if store.Len() != 1 {
		t.Fatalf("expected Len() == 1 remaining, got %d", store.Len())
	}

	// Ensure index was rebuilt properly: remaining chunk is still found and can be updated.
	hits := store.SearchHybrid("suelos acidos", 5, "")
	if len(hits) != 1 || hits[0].Chunk.Source != "src-2" {
		t.Fatalf("expected only src-2 chunk to remain, got %+v", hits)
	}

	// Re-inserting a deleted chunk should count as newly inserted again.
	if ins := store.Upsert(chunks[:1]); ins != 1 {
		t.Fatalf("expected deleted chunk to re-insert cleanly, got %d", ins)
	}
	if store.Len() != 2 {
		t.Fatalf("expected Len() == 2 after re-insert, got %d", store.Len())
	}
}

func TestLocalStoreSaveLoadRoundtrip(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "nested", "rag_store.jsonl")

	store := NewLocalStore()
	c1 := ChunkStructured("manual-cafe", "Manual Cafe", "# Fertilizacion\n\nLa fertilizacion organica mejora el suelo.\n\n# Riego\n\nEl riego controlado evita hongos.", 200, 0)
	c2 := ChunkStructured("notas-obra", "Obra", "Contrato de obra civil en Bogota con entrega en noviembre.", 200, 0)
	store.Upsert(append(c1, c2...))

	if err := store.Save(path); err != nil {
		t.Fatalf("Save failed: %v", err)
	}

	info, err := os.Stat(path)
	if err != nil {
		t.Fatalf("Stat failed: %v", err)
	}
	if perm := info.Mode().Perm(); perm != 0o600 {
		t.Fatalf("expected file mode 0600, got %o", perm)
	}

	loaded, err := LoadStore(path)
	if err != nil {
		t.Fatalf("LoadStore failed: %v", err)
	}
	if loaded.Len() != store.Len() {
		t.Fatalf("expected loaded Len() == %d, got %d", store.Len(), loaded.Len())
	}

	origHits := store.SearchHybrid("fertilizacion suelo", 10, "")
	loadHits := loaded.SearchHybrid("fertilizacion suelo", 10, "")
	if len(origHits) != len(loadHits) {
		t.Fatalf("hit count mismatch: %d vs %d", len(origHits), len(loadHits))
	}
	for i := range origHits {
		if origHits[i].Chunk != loadHits[i].Chunk {
			t.Fatalf("chunk mismatch at %d: %+v vs %+v", i, origHits[i].Chunk, loadHits[i].Chunk)
		}
	}

	// Empty store roundtrip.
	emptyPath := filepath.Join(dir, "empty.jsonl")
	if err := NewLocalStore().Save(emptyPath); err != nil {
		t.Fatalf("Save empty failed: %v", err)
	}
	emptyLoaded, err := LoadStore(emptyPath)
	if err != nil {
		t.Fatalf("LoadStore empty failed: %v", err)
	}
	if emptyLoaded.Len() != 0 {
		t.Fatalf("expected empty loaded store, got %d", emptyLoaded.Len())
	}

	// Error cases.
	if err := store.Save(""); err == nil {
		t.Fatal("expected error saving to empty path")
	}
	if _, err := LoadStore(""); err == nil {
		t.Fatal("expected error loading empty path")
	}
	if _, err := LoadStore(filepath.Join(dir, "missing.jsonl")); err == nil {
		t.Fatal("expected error loading missing file")
	}
	badPath := filepath.Join(dir, "bad.jsonl")
	if err := os.WriteFile(badPath, []byte("{not valid json\n"), 0o600); err != nil {
		t.Fatalf("WriteFile bad failed: %v", err)
	}
	if _, err := LoadStore(badPath); err == nil {
		t.Fatal("expected error loading corrupted jsonl")
	}
}

func TestLocalStoreSearchHybridAndFilter(t *testing.T) {
	store := NewLocalStore()
	if hits := store.SearchHybrid("cafe", 5, ""); hits != nil {
		t.Fatalf("expected nil hits on empty store, got %+v", hits)
	}

	store.Upsert([]ChunkRecord{
		{
			Source:  "agro",
			Title:   "Nutricion",
			Section: "Plan anual",
			Text:    "La fertilizacion con nitrogeno y potasio aumenta la produccion del cafetal.",
		},
		{
			Source:  "agro",
			Title:   "Plagas",
			Section: "Control",
			Text:    "La broca del cafe se monitorea con trampas y control biologico.",
		},
		{
			Source:  "finanzas",
			Title:   "Credito",
			Section: "Bancos",
			Text:    "El prestamo bancario requiere historial de pago y factura de venta.",
		},
	})

	if hits := store.SearchHybrid("cafe", 0, ""); hits != nil {
		t.Fatalf("expected nil hits for topK=0, got %+v", hits)
	}
	if hits := store.SearchHybrid("cafe", 5, "desconocido"); hits != nil {
		t.Fatalf("expected nil hits for unmatched sourceFilter, got %+v", hits)
	}

	// Concept/semantic match via Hashing ("abonado" -> concept "fertilizacion").
	hits := store.SearchHybrid("abonado cafetal", 2, "")
	if len(hits) != 2 {
		t.Fatalf("expected 2 hits, got %d", len(hits))
	}
	if hits[0].Chunk.Title != "Nutricion" {
		t.Fatalf("expected Nutricion to rank first for 'abonado cafetal', got %+v", hits[0])
	}
	if hits[0].Rank != 1 || hits[1].Rank != 2 {
		t.Fatalf("expected 1-based sequential ranks, got %d, %d", hits[0].Rank, hits[1].Rank)
	}
	if hits[0].Score <= 0 || hits[0].VectorSim <= 0 {
		t.Fatalf("expected positive Score and VectorSim, got %+v", hits[0])
	}

	// Source filter must restrict results exclusively to matching Source.
	filtered := store.SearchHybrid("fertilizacion", 10, "finanzas")
	if len(filtered) != 1 || filtered[0].Chunk.Source != "finanzas" {
		t.Fatalf("expected only finanzas chunk under sourceFilter, got %+v", filtered)
	}

	// Exact/BM25 lexical match.
	finHits := store.SearchHybrid("prestamo bancario factura", 1, "")
	if len(finHits) != 1 || finHits[0].Chunk.Source != "finanzas" {
		t.Fatalf("expected finanzas chunk first, got %+v", finHits)
	}
	if finHits[0].BM25Score <= 0 {
		t.Fatalf("expected positive BM25Score, got %+v", finHits[0])
	}
}

func TestLocalStoreConcurrentAccess(t *testing.T) {
	store := NewLocalStore()
	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			src := "src-a"
			if id%2 == 1 {
				src = "src-b"
			}
			store.Upsert([]ChunkRecord{
				{Source: src, Text: "Documento concurrente sobre riego y fertilizacion del cafe."},
			})
			_ = store.SearchHybrid("riego cafe", 3, "")
			_ = store.Len()
			if id%4 == 0 {
				store.DeleteBySource("src-a")
			}
		}(i)
	}
	wg.Wait()
}
