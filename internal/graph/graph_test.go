package graph

import (
	"os"
	"path/filepath"
	"testing"
)

func TestBuildGraph(t *testing.T) {
	dir := t.TempDir()
	write := func(rel, text string) {
		p := filepath.Join(dir, rel)
		os.MkdirAll(filepath.Dir(p), 0o755)
		if err := os.WriteFile(p, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("MEMORY.md", "# Memoria\nVer [[Café]] y [plátano](temas/platano.md) #finca [[NoExiste]]\n")
	write("temas/cafe.md", "# Café\nEnlaza [[MEMORY]] #finca\n")
	write("temas/platano.md", "# Plátano\nSin enlaces salientes.\n")
	write("suelta.md", "# Suelta\nNada.\n")
	g, err := Build(dir)
	if err != nil {
		t.Fatal(err)
	}
	if g.Stats.Notes != 4 || g.Stats.Tags != 1 || g.Stats.Missing != 1 || g.Stats.Orphans != 1 {
		t.Fatalf("stats %+v nodes %+v", g.Stats, g.Nodes)
	}
	if len(g.Neighbors("nota:MEMORY.md", 1)) < 3 {
		t.Fatalf("neighbors %v", g.Neighbors("nota:MEMORY.md", 1))
	}
	p := g.Path("nota:temas/cafe.md", "nota:temas/platano.md")
	if len(p) != 3 {
		t.Fatalf("path %v", p)
	}
	if len(g.Find("cafe")) == 0 {
		t.Fatal("find café folded")
	}
}
