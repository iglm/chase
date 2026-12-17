package graph

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestTemporalFactsInvalidateNotDelete(t *testing.T) {
	dir := t.TempDir()
	md := "# Finca\n" +
		"hecho: Finca La Esperanza | estado | renovada | desde 2026-01-15\n" +
		"hecho: Finca La Esperanza | estado | en producción | desde 2026-06-01 | fuente: visita-junio.md\n" +
		"hecho: Lucas | vive en | Sevilla | desde 2020-01-01\n"
	if err := os.WriteFile(filepath.Join(dir, "finca.md"), []byte(md), 0o600); err != nil {
		t.Fatal(err)
	}
	facts, err := BuildFacts(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(facts) != 3 {
		t.Fatalf("facts=%d", len(facts))
	}
	jan := FactsAt(facts, time.Date(2026, 2, 1, 0, 0, 0, 0, time.UTC), "esperanza")
	if len(jan) != 1 || jan[0].Object != "renovada" {
		t.Fatalf("jan=%+v", jan)
	}
	jul := FactsAt(facts, time.Date(2026, 7, 1, 0, 0, 0, 0, time.UTC), "esperanza")
	if len(jul) != 1 || jul[0].Object != "en producción" || jul[0].Source != "visita-junio.md" {
		t.Fatalf("jul=%+v", jul)
	}
	hist := FactHistory(facts, "esperanza")
	if len(hist) != 2 || !hist[0].Invalid || hist[0].EpisodeID == "" {
		t.Fatalf("hist=%+v", hist)
	}
}
