package pdfread

import (
	"strings"
	"testing"
)

func TestChunksDropRunningHeadersAndPageNumbers(t *testing.T) {
	pages := []string{
		"Guía de café\nFertilización con nitrógeno\n1",
		"Guía de café\nPoda de renovación\n2",
		"Guía de café\nSigatoka en plátano\n3",
		"Guía de café\nCosecha selectiva\n4",
	}
	doc := &Document{pages: pages}
	chunks := doc.Chunks(0)
	if len(chunks) != 4 {
		t.Fatalf("chunks=%d, want 4: %+v", len(chunks), chunks)
	}
	for _, c := range chunks {
		if strings.Contains(c.Text, "Guía de café") {
			t.Fatalf("header leaked into chunk: %q", c.Text)
		}
	}
	hits := doc.Search("sigatoka plátano", 5)
	if len(hits) == 0 || hits[0].Chunk.Page != 3 {
		t.Fatalf("BM25 hit wrong: %+v", hits)
	}
}

func TestCleanRepeatedLinesLeavesShortDocsAlone(t *testing.T) {
	pages := []string{"Repetido\nUno", "Repetido\nDos"}
	got := cleanRepeatedLines(pages)
	if got[0] != pages[0] || got[1] != pages[1] {
		t.Fatalf("short doc modified: %q", got)
	}
}
