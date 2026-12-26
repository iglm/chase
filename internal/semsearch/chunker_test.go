package semsearch

import (
	"crypto/sha256"
	"encoding/hex"
	"strings"
	"testing"
	"unicode/utf8"
)

func expectedHash(s string) string {
	sum := sha256.Sum256([]byte(s))
	return hex.EncodeToString(sum[:])
}

func assertChunkInvariants(t *testing.T, source, title, fullText string, chunks []ChunkRecord, maxRunes int) {
	t.Helper()
	for i, c := range chunks {
		if c.Source != source {
			t.Fatalf("chunk %d: Source = %q, want %q", i, c.Source, source)
		}
		if c.Title != title {
			t.Fatalf("chunk %d: Title = %q, want %q", i, c.Title, title)
		}
		if c.StartOffset < 0 || c.EndOffset > len(fullText) || c.StartOffset >= c.EndOffset {
			t.Fatalf("chunk %d: invalid offsets [%d, %d) for len %d", i, c.StartOffset, c.EndOffset, len(fullText))
		}
		if !utf8.ValidString(c.Text) {
			t.Fatalf("chunk %d: invalid UTF-8 text: %q", i, c.Text)
		}
		if got := fullText[c.StartOffset:c.EndOffset]; got != c.Text {
			t.Fatalf("chunk %d: text[start:end] = %q, want %q", i, got, c.Text)
		}
		if wantHash := expectedHash(c.Text); c.ContentHash != wantHash {
			t.Fatalf("chunk %d: ContentHash = %q, want %q", i, c.ContentHash, wantHash)
		}
		if maxRunes > 0 {
			if n := utf8.RuneCountInString(c.Text); n > maxRunes {
				t.Fatalf("chunk %d: rune count = %d exceeds maxRunes = %d (%q)", i, n, maxRunes, c.Text)
			}
		}
	}
}

func TestChunkStructuredEmptyAndWhitespace(t *testing.T) {
	if got := ChunkStructured("doc.md", "Doc", "", 100, 10); got != nil {
		t.Fatalf("expected nil for empty text, got %v", got)
	}
	if got := ChunkStructured("doc.md", "Doc", "   \n\t\r\n  ", 100, 10); got != nil {
		t.Fatalf("expected nil for whitespace text, got %v", got)
	}
}

func TestChunkStructuredMarkdownHeadingsAndSections(t *testing.T) {
	text := strings.Join([]string{
		"Intro line before headings.",
		"",
		"# Overview",
		"Overview paragraph one.",
		"",
		"## Details ##",
		"Detail paragraph with #hashtag and #### not-a-heading.",
		"",
		"### Conclusion",
		"Final thoughts.",
	}, "\n")

	chunks := ChunkStructured("guide.md", "Guide", text, 200, 20)
	if len(chunks) != 4 {
		t.Fatalf("expected 4 section chunks, got %d: %+v", len(chunks), chunks)
	}
	assertChunkInvariants(t, "guide.md", "Guide", text, chunks, 200)

	wantSections := []string{"", "Overview", "Details", "Conclusion"}
	for i, want := range wantSections {
		if chunks[i].Section != want {
			t.Errorf("chunk %d: Section = %q, want %q", i, chunks[i].Section, want)
		}
	}

	// Ensure no bleed across sections.
	if strings.Contains(chunks[2].Text, "Overview") {
		t.Errorf("section Details unexpectedly includes Overview text: %q", chunks[2].Text)
	}
	if !strings.Contains(chunks[2].Text, "#hashtag") || !strings.Contains(chunks[2].Text, "#### not-a-heading") {
		t.Errorf("expected #hashtag and #### line to stay inside Details section: %q", chunks[2].Text)
	}
}

func TestChunkStructuredParagraphAndSentenceBoundaries(t *testing.T) {
	p1 := "First sentence. Second sentence! Third sentence?"
	p2 := "Another short paragraph."
	text := "# Sec\n\n" + p1 + "\n\n" + p2

	// maxRunes fits individual sentences and the short paragraph, but not p1 whole.
	chunks := ChunkStructured("doc.txt", "Title", text, 35, 0)
	if len(chunks) < 3 {
		t.Fatalf("expected multiple chunks split on paragraph/sentence boundaries, got %d: %+v", len(chunks), chunks)
	}
	assertChunkInvariants(t, "doc.txt", "Title", text, chunks, 35)

	for _, c := range chunks {
		if c.Section != "Sec" {
			t.Errorf("expected section %q, got %q", "Sec", c.Section)
		}
	}
	// None of the chunks should cut "sentence" in half.
	for i, c := range chunks {
		if strings.Contains(c.Text, "sentenc") && !strings.Contains(c.Text, "sentence") {
			t.Errorf("chunk %d cut word mid-sentence: %q", i, c.Text)
		}
	}
}

func TestChunkStructuredOverlapWithinSection(t *testing.T) {
	text := strings.Join([]string{
		"# Alpha",
		"One two three four five six.",
		"",
		"Seven eight nine ten eleven twelve.",
		"",
		"Thirteen fourteen fifteen sixteen.",
	}, "\n")

	chunks := ChunkStructured("a.md", "A", text, 50, 15)
	if len(chunks) < 2 {
		t.Fatalf("expected at least 2 chunks, got %d", len(chunks))
	}
	assertChunkInvariants(t, "a.md", "A", text, chunks, 50)

	// Consecutive chunks in the same section should overlap in byte offsets.
	hasOverlap := false
	for i := 1; i < len(chunks); i++ {
		if chunks[i].StartOffset < chunks[i-1].EndOffset {
			hasOverlap = true
			break
		}
	}
	if !hasOverlap {
		t.Fatalf("expected overlapping offsets between consecutive chunks, got %+v", chunks)
	}
}

func TestChunkStructuredUnicodeAndLongSentence(t *testing.T) {
	text := "# Sección\n\nÁrboles, niños y café en Bogotá 🚀 " + strings.Repeat("palabra ", 30)
	chunks := ChunkStructured("es.md", "Español", text, 40, 8)
	if len(chunks) < 3 {
		t.Fatalf("expected long Unicode sentence to split into multiple chunks, got %d", len(chunks))
	}
	assertChunkInvariants(t, "es.md", "Español", text, chunks, 40)

	// Long unbroken token with no spaces or punctuation.
	noSpace := strings.Repeat("é", 95)
	nsChunks := ChunkStructured("raw.txt", "Raw", noSpace, 30, 5)
	if len(nsChunks) < 3 {
		t.Fatalf("expected unbroken Unicode text to split into >= 3 chunks, got %d", len(nsChunks))
	}
	assertChunkInvariants(t, "raw.txt", "Raw", noSpace, nsChunks, 30)
}

func TestChunkStructuredGuardsAndCRLF(t *testing.T) {
	text := "# Title\r\n\r\nLine one.\r\n\r\nLine two."
	// overlap >= maxRunes must be clamped without hanging.
	chunks := ChunkStructured("crlf.md", "CRLF", text, 15, 100)
	if len(chunks) == 0 {
		t.Fatal("expected chunks for CRLF input")
	}
	assertChunkInvariants(t, "crlf.md", "CRLF", text, chunks, 15)

	// maxRunes <= 0 uses default; negative overlap clamps to 0.
	defaultChunks := ChunkStructured("crlf.md", "CRLF", text, 0, -10)
	if len(defaultChunks) != 1 {
		t.Fatalf("expected 1 chunk with default maxRunes, got %d", len(defaultChunks))
	}
	assertChunkInvariants(t, "crlf.md", "CRLF", text, defaultChunks, defaultMaxChunkRunes)
}

func TestDeduplicateChunks(t *testing.T) {
	if got := DeduplicateChunks(nil); got != nil {
		t.Fatalf("expected nil for nil input, got %v", got)
	}

	c1 := ChunkRecord{Source: "a.md", Text: "alpha", ContentHash: expectedHash("alpha"), StartOffset: 0, EndOffset: 5}
	c2 := ChunkRecord{Source: "b.md", Text: "alpha", ContentHash: expectedHash("alpha"), StartOffset: 10, EndOffset: 15}
	c3 := ChunkRecord{Source: "a.md", Text: "beta", ContentHash: expectedHash("beta"), StartOffset: 6, EndOffset: 10}
	c4 := ChunkRecord{Source: "c.md", Text: "gamma", ContentHash: ""}
	c5 := ChunkRecord{Source: "d.md", Text: "gamma", ContentHash: ""}

	got := DeduplicateChunks([]ChunkRecord{c1, c2, c3, c4, c5})
	if len(got) != 3 {
		t.Fatalf("expected 3 unique chunks, got %d: %+v", len(got), got)
	}
	if got[0].Source != "a.md" || got[0].Text != "alpha" {
		t.Errorf("expected first occurrence of alpha to be preserved, got %+v", got[0])
	}
	if got[1].Text != "beta" {
		t.Errorf("expected beta second, got %+v", got[1])
	}
	if got[2].Source != "c.md" || got[2].Text != "gamma" {
		t.Errorf("expected first occurrence of unhashed gamma third, got %+v", got[2])
	}
}
