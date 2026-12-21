package memory

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// Debounce 0.38: la primera recarga tras un cambio pasa siempre;
// una ráfaga de escrituras dentro del intervalo no paga recarga
// completa por búsqueda, y tras el intervalo la siguiente recoge
// todo. La foto sigue siendo atómica (snapshot_test.go).
func TestRefreshDebounceRafaga(t *testing.T) {
	t.Setenv("CHASE_CEREBRO_REFRESH_DEBOUNCE_MS", "60000")
	dir := t.TempDir()
	write(t, dir, "MEMORY.md", "El lote principal se llama lote viejo de la finca.\n")
	s, err := Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	// Reloj controlado: el debounce se mide con s.clock().
	now := time.Now()
	s.now = func() time.Time { return now }
	cambiar := func(texto string) {
		p := filepath.Join(dir, "MEMORY.md")
		if err := os.WriteFile(p, []byte(texto), 0o644); err != nil {
			t.Fatal(err)
		}
		future := time.Now().Add(time.Duration(len(texto)) * time.Second)
		_ = os.Chtimes(p, future, future)
	}
	cambiar("El lote principal se llama lote nuevo de la finca.\n")
	if got := s.Search("lote nuevo", 100000); len(got) == 0 {
		t.Fatal("la primera recarga nunca se difiere")
	}
	if s.reloads.Load() != 1 {
		t.Fatalf("reloads=%d, quiero 1", s.reloads.Load())
	}
	// Ráfaga dentro del intervalo: no recarga, foto vigente.
	cambiar("El lote principal se llama lote renovado de la finca cafetera.\n")
	_ = s.Search("lote renovado", 100000)
	if s.reloads.Load() != 1 {
		t.Fatalf("la ráfaga pagó recarga extra: reloads=%d", s.reloads.Load())
	}
	// Tras el intervalo, la siguiente búsqueda recoge la ráfaga.
	now = now.Add(61 * time.Second)
	got := s.Search("lote renovado", 100000)
	if len(got) == 0 || !strings.Contains(got[0].Text, "renovado") {
		t.Fatalf("tras el debounce no recogió el cambio: %+v", got)
	}
	if s.reloads.Load() != 2 {
		t.Fatalf("reloads=%d, quiero 2", s.reloads.Load())
	}
}
