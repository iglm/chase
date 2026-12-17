package memory

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func write(t *testing.T, dir, rel, content string) {
	t.Helper()
	p := filepath.Join(dir, rel)
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

// Identical paragraph in four kinds of file: BM25 ties, so the
// kind/freshness weight alone must order MEMORY > temas > diario
// reciente > diario viejo. Filler paragraphs raise the idf so the
// relevance gate does not eat the whole result.
func TestWeightingKindAndFreshness(t *testing.T) {
	dir := t.TempDir()
	para := "La leonardita leonardita leonardita aporta ácidos húmicos al suelo cafetero de la finca.\n"
	write(t, dir, "MEMORY.md", para)
	write(t, dir, "topics/leonardita.md", para)
	write(t, dir, "2026-12-14.md", para) // diario de ayer
	write(t, dir, "2020-01-01.md", para) // diario viejo
	var filler strings.Builder
	for i := 0; i < 20; i++ {
		fmt.Fprintf(&filler, "Nota de relleno número %d sobre labores varias del lote y la cosecha.\n\n", i)
	}
	write(t, dir, "relleno.md", filler.String())

	s, err := Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	s.now = func() time.Time { return time.Date(2026, 12, 15, 12, 0, 0, 0, time.UTC) }
	got := s.Search("leonardita", 100000)
	want := []string{"MEMORY.md", "topics/leonardita.md", "2026-12-14.md", "2020-01-01.md"}
	if len(got) != len(want) {
		t.Fatalf("snippets = %+v", got)
	}
	for i, w := range want {
		if got[i].Path != w {
			t.Fatalf("orden[%d] = %s (score %.3f), quiero %s; todo: %+v", i, got[i].Path, got[i].Score, w, got)
		}
	}
}

func TestWeightForAndDailyDate(t *testing.T) {
	now := time.Date(2026, 12, 15, 0, 0, 0, 0, time.UTC)
	cases := map[string]float64{
		"MEMORY.md":            1.5,
		"memory/INDEX.md":      1.5,
		"topics/cafe.md":       1.35,
		"temas/cafe.md":        1.35,
		"2026-12-15.md":        1.15,
		"2026-11-20.md":        1.0,
		"2026-10-01.md":        0.85,
		"2026-01-01.md":        0.7,
		"2020-01-01.md":        0.6,
		"2020-01-01-nota.md":   0.6, // fecha con sufijo también cuenta
		"notas/suelta.md":      1.0,
		"2026-13-40.md":        1.0, // fecha inválida: no es diario
		"handoff_latest.md":    1.3,
		"letter_to_future.md":  1.3,
		"topics/2020-01-01.md": 1.35, // tema manda sobre fecha
	}
	for rel, want := range cases {
		if got := weightFor(rel, now); got != want {
			t.Errorf("weightFor(%q) = %v, quiero %v", rel, got, want)
		}
	}
	if _, ok := dailyDate("2026-12-15.md"); !ok {
		t.Error("dailyDate no parseó YYYY-MM-DD.md")
	}
	if _, ok := dailyDate("diario.md"); ok {
		t.Error("dailyDate aceptó un nombre sin fecha")
	}
}

// A file bigger than the cap loads head AND tail and declares
// the cut: start and end terms are searchable, middle is cut.
func TestLoadCapsFileSize(t *testing.T) {
	dir := t.TempDir()
	var b strings.Builder
	b.WriteString("El iniciounico marca el comienzo del archivo enorme de memoria.\n\n")
	for b.Len() < 2*MaxFileBytes+50000 {
		b.WriteString("Relleno sin el término buscado, solo para inflar el archivo de prueba.\n\n")
	}
	b.WriteString("El zumbidofinal quedó más allá del tope de carga del archivo.\n")
	write(t, dir, "enorme.md", b.String())

	s, err := Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	if got := s.Search("iniciounico", 100000); len(got) != 1 {
		t.Fatalf("término al inicio no encontrado: %+v", got)
	}
	if got := s.Search("zumbidofinal", 100000); len(got) != 1 {
		t.Fatalf("término de la cola no encontrado: %+v", got)
	}
	if tr := s.TruncatedFiles(); len(tr) != 1 || tr[0] != "enorme.md" {
		t.Fatalf("truncamiento no declarado: %v", tr)
	}
}

// Hybrid turbovec-companion memory: a synonym question ("abonado")
// finds the paragraph that only says "fertilizacion" (BM25 alone
// missed it), an unrelated question gets no memory, and a secret-
// looking paragraph is never embedded into the packed index.
func TestHybridTurbovecMemory(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, "topics/fertilizacion.md",
		"La fertilizacion del cafe se programa segun analisis de suelo, con nitrogeno y potasio fraccionados en el lote.\n")
	write(t, dir, "topics/cosecha.md",
		"La cosecha del platano se hace por racimos cuando la fruta llena y se recolecta en la finca.\n")
	write(t, dir, "secreto.md",
		"La clave del servicio es api_key=sk-1234567890abcdefghij y nunca debe embeberse en el indice.\n")
	s, err := Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	got := s.Search("abonado del cafe", 100000)
	found := false
	for _, sn := range got {
		if sn.Path == "topics/fertilizacion.md" {
			found = true
		}
	}
	if !found {
		t.Fatalf("sinonimo abonado no encontro fertilizacion: %+v", got)
	}
	if got := s.Search("astronauta telescopio galaxia", 100000); len(got) != 0 {
		t.Fatalf("pregunta ajena trajo memoria contaminante: %+v", got)
	}
	indexed, rejected, packed, float32b := s.HybridStats()
	if indexed != 2 || rejected != 1 {
		t.Fatalf("hybrid stats indexed=%d rejected=%d, quiero 2/1", indexed, rejected)
	}
	if packed*6 > float32b {
		t.Fatalf("indice 4-bit no ahorra: packed=%d float=%d", packed, float32b)
	}
}
