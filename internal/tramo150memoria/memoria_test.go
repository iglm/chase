package tramo150memoria

import (
	"strings"
	"testing"
	"time"
)

func TestBookSearchAndAbstain(t *testing.T) {
	ix := NewBookIndex([]Passage{
		{"Café", "Roya", 42, "10.5281/zenodo.1", "la roya del café se maneja con sombra y nutrición"},
		{"Banano", "Sigatoka", 10, "10.5281/zenodo.2", "sigatoka negra en banano"},
	})
	hits := ix.Search("roya café", 5)
	if len(hits) == 0 || hits[0].Passage.Page != 42 {
		t.Fatalf("%+v", hits)
	}
	if !strings.HasPrefix(AnswerLabel(hits, 0.01), "[directa]") {
		t.Fatal(AnswerLabel(hits, 0.01))
	}
	if !strings.Contains(AnswerLabel(ix.Search("astrofísica cuántica", 5), 0.5), "no consta") {
		t.Fatal("debió abstenerse")
	}
}

func TestMemorySupersedeExpiry(t *testing.T) {
	s := NewMemoryStore()
	now := time.Now()
	s.Put(Memory{ID: "1", Claim: "lote 3 tiene 2 ha", Who: "Lucas", At: now})
	s.Put(Memory{ID: "2", Claim: "lote 3 tiene 3 ha", Who: "Lucas", At: now, Supersedes: "1"})
	s.Put(Memory{ID: "3", Claim: "temporal", At: now, ExpiresAt: now.Add(-time.Hour)})
	cur := s.Current(now)
	if len(cur) != 1 || cur[0].ID != "2" {
		t.Fatalf("%+v", cur)
	}
	if !strings.Contains(s.ExplainChange("2"), "reemplaza") {
		t.Fatal(s.ExplainChange("2"))
	}
}

func TestNotebooksHandoffPreferences(t *testing.T) {
	var nb Notebooks
	nb.Add(Note{"finca", "nota", "roya en lote 3", []string{"lote 3"}, time.Now()})
	nb.Add(Note{"libro", "nota", "roya capítulo", []string{"roya"}, time.Now()})
	if len(nb.Search("finca", "roya", "lote 3")) != 1 {
		t.Fatal("notebooks")
	}
	sealed, err := SealHandoff([]byte("memoria"), "frase-larga")
	if err != nil {
		t.Fatal(err)
	}
	plain, err := OpenHandoff(sealed, "frase-larga")
	if err != nil || string(plain) != "memoria" {
		t.Fatalf("%q %v", plain, err)
	}
	if _, err := OpenHandoff(sealed, "otra"); err == nil {
		t.Fatal("frase mala abrió el paquete")
	}
	p := NewPreferences()
	p.Set("formato", "pdf")
	tomb, existed := p.Forget("formato")
	if !existed {
		t.Fatal("forget")
	}
	p2 := NewPreferences()
	p2.Set("formato", "pdf")
	p2.ApplyTombstone(tomb)
	if _, ok := p2.Get("formato"); ok {
		t.Fatal("la preferencia resucitó tras sync")
	}
}

func TestCardsAuditGraphDayClose(t *testing.T) {
	now := time.Now()
	c := NewCard("¿roya?", "hongo", "Café p.42", now)
	c.Review(5, now)
	c.Review(5, now)
	if c.IntervalDays != 6 {
		t.Fatal(c.IntervalDays)
	}
	c.Review(1, now)
	if c.IntervalDays != 1 || c.Reps != 0 {
		t.Fatalf("%+v", c)
	}
	contra := AuditCatalog([]CatalogEntry{
		{"Café", "10.1/x", "Lucas", 100, "libro"},
		{"Café y clima", "10.1/X", "Lucas", 120, "zenodo"},
		{"Otra edición", "10.1/y", "Lucas", 90, "libro"},
	})
	if len(contra) != 2 {
		t.Fatalf("%+v", contra)
	}
	var g Graph
	g.Add(Edge{"roya", "café", "afecta", "nota lote 3"})
	g.Add(Edge{"café", "capítulo roya", "tratado en", "DOI 10.1/x"})
	path := g.Path("roya", "capítulo roya", 3)
	if len(path) != 2 || path[0].Evidence == "" {
		t.Fatalf("%+v", path)
	}
	close := DayClose([]DayEvent{{"pendiente", "revisar lote 3"}, {"cambio", "token nuevo guardado"}})
	if !strings.Contains(close, "revisar lote 3") || strings.Contains(close, "token") {
		t.Fatal(close)
	}
}
