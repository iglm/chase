package fastfind

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func write(t *testing.T, root, rel, content string) {
	t.Helper()
	p := filepath.Join(root, rel)
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func fixture(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	write(t, root, ".gitignore", "ignorado/\n*.log\n!important.log\n")
	write(t, root, "main.go", "package main\n\n// saluda al dueño\nfunc Saluda() string {\n\treturn \"hola broca\"\n}\n\nfunc main() { Saluda() }\n")
	write(t, root, "sub/nota.md", "# Café\nLa broca ataca el grano.\nOtra línea.\n")
	write(t, root, "sub/datos.csv", "a,b\n1,2\n")
	write(t, root, "ignorado/secreto.txt", "broca escondida\n")
	write(t, root, "debug.log", "broca en log\n")
	write(t, root, "important.log", "broca importante\n")
	write(t, root, ".oculto.txt", "broca oculta\n")
	write(t, root, "foto.pdf", "%PDF broca\n")
	if err := os.WriteFile(filepath.Join(root, "bin.dat"), []byte{'b', 'r', 'o', 'c', 'a', 0, 1}, 0o644); err != nil {
		t.Fatal(err)
	}
	return root
}

func TestSearchTextRespectsIgnoreHiddenBinary(t *testing.T) {
	root := fixture(t)
	res, err := SearchText(context.Background(), root, TextQuery{Pattern: "broca", Context: 1})
	if err != nil {
		t.Fatal(err)
	}
	var rels []string
	for _, m := range res.Matches {
		rels = append(rels, fmt.Sprintf("%s:%d", m.Rel, m.Line))
	}
	joined := strings.Join(rels, ",")
	for _, want := range []string{"main.go:5", "sub/nota.md:2", "important.log:1", "foto.pdf:1"} {
		if !strings.Contains(joined, want) {
			t.Fatalf("falta %s en %s", want, joined)
		}
	}
	for _, banned := range []string{"ignorado", "debug.log", ".oculto"} {
		if strings.Contains(joined, banned) {
			t.Fatalf("no debía buscar en %s: %s", banned, joined)
		}
	}
	if res.BinarySkipped < 1 {
		t.Fatalf("binario no contado como omitido: %+v", res)
	}
}

func TestSearchTextSmartCaseAndRegex(t *testing.T) {
	root := fixture(t)
	res, err := SearchText(context.Background(), root, TextQuery{Pattern: "Broca"})
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Matches) != 0 {
		t.Fatalf("smart-case: Broca con mayúscula no debe casar broca: %+v", res.Matches)
	}
	res, err = SearchText(context.Background(), root, TextQuery{Pattern: `br[oa]ca`, Regex: true})
	if err != nil || len(res.Matches) == 0 {
		t.Fatalf("regex sin resultados: %v %+v", err, res)
	}
}

func TestFindFilesFilters(t *testing.T) {
	root := fixture(t)
	res, err := FindFiles(context.Background(), root, FindQuery{Extensions: []string{"pdf", "csv"}})
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Entries) != 2 {
		t.Fatalf("esperaba pdf+csv, llegó %+v", res.Entries)
	}
	res, err = FindFiles(context.Background(), root, FindQuery{
		NameContains: "nota", ModifiedAfter: time.Now().Add(-time.Hour)})
	if err != nil || len(res.Entries) != 1 {
		t.Fatalf("filtro nombre+fecha: %v %+v", err, res.Entries)
	}
}

func TestStatsCounts(t *testing.T) {
	root := fixture(t)
	res, err := Stats(context.Background(), root, Options{})
	if err != nil {
		t.Fatal(err)
	}
	var goStat *LangStat
	for i := range res.Languages {
		if res.Languages[i].Language == "Go" {
			goStat = &res.Languages[i]
		}
	}
	if goStat == nil || goStat.Files != 1 || goStat.Comments != 1 || goStat.Code < 4 {
		t.Fatalf("estadística Go inesperada: %+v", res.Languages)
	}
}

func TestMeasureAndCompare(t *testing.T) {
	n := 0
	res, err := Measure(context.Background(), "suma", BenchOptions{Warmup: 1, MinRuns: 5, MinTotal: time.Millisecond},
		func() error { n++; time.Sleep(time.Millisecond); return nil })
	if err != nil || res.Runs < 5 || res.Median <= 0 || n < 6 {
		t.Fatalf("medición inesperada: %v %+v n=%d", err, res, n)
	}
	_, _, ratio, err := Compare(context.Background(), "lento", "rápido",
		BenchOptions{Warmup: 0, MinRuns: 3, MinTotal: time.Millisecond},
		func() error { time.Sleep(4 * time.Millisecond); return nil },
		func() error { time.Sleep(time.Millisecond); return nil })
	if err != nil || ratio < 1.5 {
		t.Fatalf("comparación inesperada: ratio=%v err=%v", ratio, err)
	}
}

func TestSearchGoAndRename(t *testing.T) {
	root := fixture(t)
	res, err := SearchGo(context.Background(), root, "Saluda", Options{})
	if err != nil {
		t.Fatal(err)
	}
	kinds := map[string]int{}
	for _, h := range res.Hits {
		kinds[h.Kind]++
	}
	if kinds["función"] != 1 || kinds["llamada"] != 1 {
		t.Fatalf("hits inesperados: %+v", res.Hits)
	}
	plan, err := PlanRenameGo(context.Background(), root, "Saluda", "SaludaAlDueno", Options{})
	if err != nil || plan.Decls != 1 || plan.Calls != 1 || plan.Edits != 2 {
		t.Fatalf("plan inesperado: %v %+v", err, plan)
	}
	// Plan does not write.
	data, _ := os.ReadFile(filepath.Join(root, "main.go"))
	if !strings.Contains(string(data), "func Saluda()") {
		t.Fatal("el plan escribió sin confirmación")
	}
	if _, err := ApplyRenameGo(context.Background(), root, "Saluda", "SaludaAlDueno", Options{}); err != nil {
		t.Fatal(err)
	}
	data, _ = os.ReadFile(filepath.Join(root, "main.go"))
	if !strings.Contains(string(data), "func SaludaAlDueno()") ||
		!strings.Contains(string(data), "SaludaAlDueno()") {
		t.Fatalf("renombre no aplicado:\n%s", data)
	}
}

func TestRenameRefusesCollision(t *testing.T) {
	root := t.TempDir()
	write(t, root, "a.go", "package a\nfunc Uno() {}\nfunc Dos() {}\n")
	if _, err := PlanRenameGo(context.Background(), root, "Uno", "Dos", Options{}); err == nil {
		t.Fatal("debió negarse a renombrar encima de una función existente")
	}
}

func TestWalkDeterministicAndCapped(t *testing.T) {
	root := t.TempDir()
	for i := 0; i < 50; i++ {
		write(t, root, fmt.Sprintf("d%02d/f.txt", i), "x\n")
	}
	a, err := Walk(context.Background(), root, Options{})
	if err != nil || len(a.Files) != 50 {
		t.Fatalf("walk: %v %d", err, len(a.Files))
	}
	b, _ := Walk(context.Background(), root, Options{})
	for i := range a.Files {
		if a.Files[i].Rel != b.Files[i].Rel {
			t.Fatal("orden no determinista")
		}
	}
	c, _ := Walk(context.Background(), root, Options{MaxFiles: 10})
	if !c.Truncated || len(c.Files) != 10 {
		t.Fatalf("tope no honesto: %+v", c)
	}
}

func BenchmarkSearchText(b *testing.B) {
	root := b.TempDir()
	for i := 0; i < 2000; i++ {
		p := filepath.Join(root, fmt.Sprintf("pkg%02d", i%40), fmt.Sprintf("f%04d.go", i))
		_ = os.MkdirAll(filepath.Dir(p), 0o755)
		_ = os.WriteFile(p, []byte("package x\n// comentario\nfunc F() { println(\"broca\") }\n"), 0o644)
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		res, err := SearchText(context.Background(), root, TextQuery{Pattern: "broca", MaxMatches: 50})
		if err != nil || len(res.Matches) == 0 {
			b.Fatal(err)
		}
	}
}
