package algoritmos

import (
	"reflect"
	"testing"
)

func TestAhoCorasickOverlapsAndCase(t *testing.T) {
	m := NewMatcher([]string{"broca", "roya", "oca", "BROCA", " "})
	counts := m.CountByPattern("La Broca y la roya: broca otra vez, sin roya.")
	if counts["broca"] != 2 || counts["roya"] != 2 || counts["oca"] != 2 {
		t.Fatalf("counts = %v", counts)
	}
	if len(m.Patterns()) != 3 {
		t.Fatalf("patterns dedup = %v", m.Patterns())
	}
	// Suffix pattern through failure link: "he" inside "she".
	m2 := NewMatcher([]string{"he", "she", "hers"})
	got := m2.CountByPattern("ushers")
	if got["he"] != 1 || got["she"] != 1 || got["hers"] != 1 {
		t.Fatalf("suffix counts = %v", got)
	}
	if NewMatcher(nil).FindAll("broca") != nil {
		t.Fatal("empty matcher must match nothing")
	}
	// Rune offsets with accents.
	m3 := NewMatcher([]string{"café"})
	matches := m3.FindAll("el café de Sevilla")
	if len(matches) != 1 || matches[0].Start != 3 || matches[0].End != 7 {
		t.Fatalf("rune offsets = %+v", matches)
	}
}

func TestLevenshteinAndClosest(t *testing.T) {
	cases := []struct {
		a, b string
		want int
	}{
		{"", "", 0}, {"broca", "broca", 0}, {"broca", "brocas", 1},
		{"herramietnas", "herramientas", 2}, {"café", "cafe", 1},
		{"kitten", "sitting", 3},
	}
	for _, c := range cases {
		if got := Levenshtein(c.a, c.b); got != c.want {
			t.Fatalf("Levenshtein(%q,%q)=%d want %d", c.a, c.b, got, c.want)
		}
	}
	best, dist, ok := Closest("herramietnas locales",
		[]string{"herramientas locales", "estado", "conectores"}, 3)
	if !ok || best != "herramientas locales" || dist != 2 {
		t.Fatalf("closest = %q %d %v", best, dist, ok)
	}
	if _, _, ok := Closest("xyz", []string{"herramientas locales"}, 2); ok {
		t.Fatal("far word must not match")
	}
}

func TestDijkstraShortestRoute(t *testing.T) {
	edges := []Edge{
		{From: "casa", To: "cruce", Cost: 5},
		{From: "cruce", To: "lote", Cost: 2},
		{From: "casa", To: "lote", Cost: 10},
		{From: "lote", To: "beneficio", Cost: 3},
		{From: "cruce", To: "beneficio", Cost: 9},
	}
	path, total, ok := ShortestPath(edges, "casa", "beneficio")
	if !ok || total != 10 || !reflect.DeepEqual(path, []string{"casa", "cruce", "lote", "beneficio"}) {
		t.Fatalf("path=%v total=%v ok=%v", path, total, ok)
	}
	// Undirected: the road back is the same.
	path, total, ok = ShortestPath(edges, "beneficio", "casa")
	if !ok || total != 10 || path[0] != "beneficio" || path[len(path)-1] != "casa" {
		t.Fatalf("reverse path=%v total=%v ok=%v", path, total, ok)
	}
	if _, _, ok := ShortestPath(edges, "casa", "marte"); ok {
		t.Fatal("unreachable must be ok=false")
	}
	if _, _, ok := ShortestPath([]Edge{{From: "a", To: "b", Cost: -1}}, "a", "b"); ok {
		t.Fatal("negative cost must be rejected")
	}
	if path, total, ok := ShortestPath(edges, "casa", "casa"); !ok || total != 0 || len(path) != 1 {
		t.Fatalf("same place = %v %v %v", path, total, ok)
	}
}

func TestLRUEvictionAndStats(t *testing.T) {
	c := NewLRU[string, int](2)
	c.Put("a", 1)
	c.Put("b", 2)
	if v, ok := c.Get("a"); !ok || v != 1 {
		t.Fatalf("get a = %d %v", v, ok)
	}
	c.Put("c", 3) // evicts b (least recent after a was touched)
	if _, ok := c.Get("b"); ok {
		t.Fatal("b should have been evicted")
	}
	if c.Len() != 2 {
		t.Fatalf("len = %d", c.Len())
	}
	c.Put("a", 10)
	if v, _ := c.Get("a"); v != 10 {
		t.Fatalf("updated a = %d", v)
	}
	hits, misses := c.Stats()
	if hits != 2 || misses != 1 {
		t.Fatalf("stats hits=%d misses=%d", hits, misses)
	}
}
