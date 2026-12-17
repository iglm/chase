package memory

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// M-03: a secret paragraph must not leave via BM25 either, and
// prose-dictated credentials count as secrets.
func TestSecretNeverReturnedBySearch(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, "wifi.md", "La clave del wifi de la finca es campo2026 y el router está en la oficina.\n")
	write(t, dir, "cafe.md", "El wifi de la oficina se usa para subir las planillas del café cada viernes.\n")
	s, err := Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	for _, sn := range s.Search("wifi finca oficina", 100000) {
		if strings.Contains(sn.Text, "campo2026") {
			t.Fatalf("secreto salió por Search: %+v", sn)
		}
	}
	if !LooksSecretText("la contraseña del correo es Abc12345") {
		t.Fatal("contraseña en prosa no detectada")
	}
	if LooksSecretText("la clave del éxito es trabajar con constancia") {
		t.Fatal("falso positivo en frase común")
	}
	if got := RedactSecrets("la clave del wifi es campo2026 ok"); strings.Contains(got, "campo2026") {
		t.Fatalf("redacción falló: %s", got)
	}
}

// M-02: editing the cerebro on disk shows up without restart.
func TestSearchRefreshesFromDisk(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, "MEMORY.md", "El lote principal se llama lote viejo de la finca cafetera.\n")
	s, err := Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(s.Search("lote viejo", 100000)) == 0 {
		t.Fatal("carga inicial no encontró")
	}
	p := filepath.Join(dir, "MEMORY.md")
	if err := os.WriteFile(p, []byte("El lote principal se llama lote nuevo de la finca cafetera.\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	// Ensure mtime visibly moves even on coarse filesystems.
	future := time.Now().Add(2 * time.Second)
	_ = os.Chtimes(p, future, future)
	got := s.Search("lote nuevo", 100000)
	if len(got) == 0 || !strings.Contains(got[0].Text, "lote nuevo") {
		t.Fatalf("refresco por mtime no vio el cambio: %+v", got)
	}
	if s.LoadedAt().IsZero() {
		t.Fatal("LoadedAt vacío")
	}
}

// M-07: CRLF files split, short facts index.
func TestCRLFAndShortFacts(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, "windows.md", "Mi perro es Chase.\r\n\r\nVivo en la vereda El Venado, Sevilla.\r\n")
	s, err := Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	if got := s.Search("perro Chase", 100000); len(got) == 0 {
		t.Fatalf("hecho corto CRLF invisible: %+v", got)
	}
	if got := s.Search("vereda Venado Sevilla", 100000); len(got) == 0 {
		t.Fatalf("segundo párrafo CRLF invisible: %+v", got)
	}
}

// M-06: filler far below the best hit is cut.
func TestRelevanceGateCutsFiller(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, "tema.md", "La leonardita aporta ácidos húmicos: leonardita molida, leonardita activada con KOH, leonardita para el suelo.\n")
	for i := 0; i < 8; i++ {
		write(t, dir, filepath.Join("relleno", string(rune('a'+i))+".md"),
			"Nota general de labores donde se menciona leonardita una sola vez entre cosecha, poda, riego, abono y mercado.\n")
	}
	s, err := Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	got := s.Search("leonardita ácidos húmicos KOH", 100000)
	if len(got) == 0 || got[0].Path != "tema.md" {
		t.Fatalf("mejor hit no es el tema: %+v", got)
	}
	if len(got) > 3 {
		t.Fatalf("relleno no cortado: %d fragmentos %+v", len(got), got)
	}
}

// Oversized winner is truncated to budget, not skipped whole.
func TestOversizedSnippetTruncatedNotSkipped(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, "grande.md", "zumbidoespecial "+strings.Repeat("palabra de relleno del párrafo enorme ", 300)+"\n")
	s, err := Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	got := s.Search("zumbidoespecial", 500)
	if len(got) != 1 || len(got[0].Text) > 500 {
		t.Fatalf("ganador enorme no recortado al presupuesto: %+v", got)
	}
}

func TestStatsNilSafe(t *testing.T) {
	var s *Store
	if p, terms := s.Stats(); p != 0 || terms != 0 {
		t.Fatal("Stats nil no es cero")
	}
	if got := s.Search("cafe", 100); got != nil {
		t.Fatal("Search nil no es nil")
	}
}
