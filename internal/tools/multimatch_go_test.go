package tools

import (
	"sync"
	"testing"
	"unicode/utf8"
)

func TestMultiMatchGoSpanishUnicodeAndOffsets(t *testing.T) {
	m := NewKeywordMatcher([]string{"café", "niño", "año", "piñón"}, true)
	text := "¿El CAFÉ del Niño? ¡Sí! Un año con piñón."

	hits := m.FindAll(text)
	want := []struct {
		keyword string
		match   string
	}{
		{"café", "CAFÉ"},
		{"niño", "Niño"},
		{"año", "año"},
		{"piñón", "piñón"},
	}

	if len(hits) != len(want) {
		t.Fatalf("got %d hits (%+v), want %d", len(hits), hits, len(want))
	}

	for i, w := range want {
		h := hits[i]
		if h.Keyword != w.keyword || h.Match != w.match {
			t.Errorf("hit[%d] = (%q, %q), want (%q, %q)", i, h.Keyword, h.Match, w.keyword, w.match)
		}
		if got := text[h.Start:h.End]; got != w.match {
			t.Errorf("hit[%d] byte slice text[%d:%d] = %q, want %q", i, h.Start, h.End, got, w.match)
		}
		runes := []rune(text)
		if got := string(runes[h.StartRune:h.EndRune]); got != w.match {
			t.Errorf("hit[%d] rune slice runes[%d:%d] = %q, want %q", i, h.StartRune, h.EndRune, got, w.match)
		}
		if h.StartRune != utf8.RuneCountInString(text[:h.Start]) {
			t.Errorf("hit[%d] StartRune=%d inconsistent with byte Start=%d", i, h.StartRune, h.Start)
		}
		if h.EndRune != utf8.RuneCountInString(text[:h.End]) {
			t.Errorf("hit[%d] EndRune=%d inconsistent with byte End=%d", i, h.EndRune, h.End)
		}
	}
}

func TestMultiMatchGoCaseSensitive(t *testing.T) {
	m := NewKeywordMatcher([]string{"Bogotá", "Medellín"}, false)
	text := "bogotá y Bogotá, medellín y Medellín"

	hits := m.FindAll(text)
	if len(hits) != 2 {
		t.Fatalf("got %d hits (%+v), want 2", len(hits), hits)
	}
	if hits[0].Match != "Bogotá" || hits[1].Match != "Medellín" {
		t.Fatalf("unexpected matches: %+v", hits)
	}
}

func TestMultiMatchGoOverlappingKeywords(t *testing.T) {
	m := NewKeywordMatcher([]string{
		"café",
		"café especial",
		"especial",
		"especial de origen",
		"de origen",
		"origen",
	}, true)

	text := "Probamos café especial de origen hoy."
	hits := m.FindAll(text)

	want := []string{
		"café especial",
		"café",
		"especial de origen",
		"especial",
		"de origen",
		"origen",
	}

	if len(hits) != len(want) {
		t.Fatalf("got %d hits (%+v), want %d", len(hits), hits, len(want))
	}
	for i, w := range want {
		if hits[i].Keyword != w {
			t.Errorf("hit[%d].Keyword = %q, want %q", i, hits[i].Keyword, w)
		}
	}
}

func TestMultiMatchGoWordBoundarySafety(t *testing.T) {
	m := NewKeywordMatcher([]string{"oro", "cat", "año", "tea", "c++", "$100"}, true)
	text := "El toro y el corazón no tienen oro. Cat != category, concat, scatter. Un año vs años. Tea/tea_cup. Usar C++ por $100."

	hits := m.FindAll(text)
	want := []string{"oro", "Cat", "año", "Tea", "C++", "$100"}

	if len(hits) != len(want) {
		t.Fatalf("got %d hits (%+v), want %d (%v)", len(hits), hits, len(want), want)
	}
	for i, w := range want {
		if hits[i].Match != w {
			t.Errorf("hit[%d].Match = %q, want %q", i, hits[i].Match, w)
		}
	}
}

func TestMultiMatchGoReplaceAll(t *testing.T) {
	m := NewKeywordMatcher([]string{
		"New York",
		"New York City",
		"café",
		"café con leche",
		"intacto",
	}, true)

	repl := map[string]string{
		"new york":       "NY",
		"New York City":  "NYC",
		"café":           "tinto",
		"café con leche": "perico",
	}

	text := "En New York City y New York tomo CAFÉ con leche y café intacto."
	got := m.ReplaceAll(text, repl)
	want := "En NYC y NY tomo perico y tinto intacto."
	if got != want {
		t.Fatalf("ReplaceAll() = %q, want %q", got, want)
	}

	// Verify unmatched replacement map leaves text unchanged.
	if same := m.ReplaceAll(text, map[string]string{"otro": "x"}); same != text {
		t.Fatalf("ReplaceAll(unmatched) = %q, want %q", same, text)
	}
}

func TestMultiMatchGoEdgeCasesAndDeduplication(t *testing.T) {
	var nilMatcher *KeywordMatcher
	if hits := nilMatcher.FindAll("hola"); hits != nil {
		t.Fatalf("expected nil hits on nil matcher, got %+v", hits)
	}
	if got := nilMatcher.ReplaceAll("hola", map[string]string{"hola": "adiós"}); got != "hola" {
		t.Fatalf("expected unchanged text on nil matcher, got %q", got)
	}

	empty := NewKeywordMatcher([]string{"", ""}, true)
	if hits := empty.FindAll("hola mundo"); hits != nil {
		t.Fatalf("expected nil hits on empty matcher, got %+v", hits)
	}

	// Deduplication keeps the first canonical keyword string.
	dedup := NewKeywordMatcher([]string{"Café", "café", "CAFÉ"}, true)
	hits := dedup.FindAll("toma café")
	if len(hits) != 1 || hits[0].Keyword != "Café" || hits[0].Match != "café" {
		t.Fatalf("unexpected dedup hits: %+v", hits)
	}

	if hits := dedup.FindAll(""); hits != nil {
		t.Fatalf("expected nil hits on empty text, got %+v", hits)
	}
	if got := dedup.ReplaceAll("toma café", nil); got != "toma café" {
		t.Fatalf("expected unchanged text on nil repl map, got %q", got)
	}
}

func TestMultiMatchGoConcurrentReadSafety(t *testing.T) {
	m := NewKeywordMatcher([]string{"café", "colombia", "cosecha", "cosecha tardía"}, true)
	text := "La cosecha tardía de café en Colombia destaca por su calidad."
	repl := map[string]string{"café": "CAFÉ", "cosecha tardía": "COSECHA_T"}

	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < 50; j++ {
				if hits := m.FindAll(text); len(hits) != 4 {
					t.Errorf("unexpected hit count: %d", len(hits))
				}
				if got := m.ReplaceAll(text, repl); got != "La COSECHA_T de CAFÉ en Colombia destaca por su calidad." {
					t.Errorf("unexpected replace result: %q", got)
				}
			}
		}()
	}
	wg.Wait()
}
