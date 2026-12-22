package inbox

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Poda automática: el WAL no crece sin cota aunque nadie llame
// Prune; los pendientes sobreviven y el dedup reciente también.
func TestAutoPruneAcotaWAL(t *testing.T) {
	dir := t.TempDir()
	s, err := Open(dir, Options{AutoPruneAt: 40, AutoPruneKeep: 5})
	if err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 60; i++ {
		msg, _, err := s.Enqueue("telegram", fmt.Sprint(i), "chat1", "hola")
		if err != nil {
			t.Fatal(err)
		}
		if err := s.Complete(msg.ID); err != nil {
			t.Fatal(err)
		}
	}
	pending, _, err := s.Enqueue("telegram", "pendiente", "chat1", "no me podes")
	if err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(filepath.Join(dir, "inbox-outbox.wal.jsonl"))
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Count(strings.TrimSpace(string(data)), "\n") + 1
	if lines > 45 {
		t.Fatalf("WAL con %d líneas tras auto-poda, esperado <=45", lines)
	}
	// Reabrir: el pendiente sigue y se puede reclamar.
	s2, err := Open(dir, Options{AutoPruneAt: 40, AutoPruneKeep: 5})
	if err != nil {
		t.Fatal(err)
	}
	got, ok, err := s2.ClaimNext("")
	if err != nil || !ok || got.ID != pending.ID {
		t.Fatalf("pendiente tras poda+reapertura = %+v ok=%v err=%v", got, ok, err)
	}
}

// Caché de replay: una escritura de otro Store (proceso) se ve
// en la siguiente operación pese al sello cacheado.
func TestCacheVeEscriturasAjenas(t *testing.T) {
	dir := t.TempDir()
	a, err := Open(dir, Options{})
	if err != nil {
		t.Fatal(err)
	}
	b, err := Open(dir, Options{})
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := a.Enqueue("telegram", "1", "c", "uno"); err != nil {
		t.Fatal(err)
	}
	// b ya cargó su caché en Open; debe ver el mensaje de a.
	st, err := b.Stats()
	if err != nil || st.Pending != 1 {
		t.Fatalf("stats de b = %+v err=%v, esperado 1 pendiente", st, err)
	}
	if _, _, err := b.Enqueue("telegram", "2", "c", "dos"); err != nil {
		t.Fatal(err)
	}
	st, err = a.Stats()
	if err != nil || st.Pending != 2 {
		t.Fatalf("stats de a = %+v err=%v, esperado 2 pendientes", st, err)
	}
	// Dedup cruzado sigue funcionando con caché.
	_, created, err := b.Enqueue("telegram", "1", "c", "uno otra vez")
	if err != nil || created {
		t.Fatalf("dedup cruzado created=%v err=%v", created, err)
	}
}
