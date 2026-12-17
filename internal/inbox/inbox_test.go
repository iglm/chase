package inbox

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

func open(t *testing.T, dir string, opts Options) *Store {
	t.Helper()
	s, err := Open(dir, opts)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

// Restart without loss or duplication: enqueue, claim one, "crash"
// (drop the store), reopen after the lock expires, and every
// message is still there exactly once, in order.
func TestRestartNoLossNoDuplicate(t *testing.T) {
	dir := t.TempDir()
	now := time.Date(2026, 12, 16, 23, 0, 0, 0, time.UTC)
	clock := func() time.Time { return now }
	s := open(t, dir, Options{Now: clock, LockTTL: time.Minute})
	for _, ext := range []string{"1", "2", "3"} {
		if _, created, err := s.Enqueue("telegram", ext, "chat-a", "mensaje "+ext); err != nil || !created {
			t.Fatalf("enqueue %s: created=%v err=%v", ext, created, err)
		}
	}
	m, ok, err := s.ClaimNext("")
	if err != nil || !ok || m.ExternalID != "1" {
		t.Fatalf("claim: %+v ok=%v err=%v", m, ok, err)
	}
	// Crash mid-turn: no Complete. Lock expires, process restarts.
	now = now.Add(2 * time.Minute)
	s2 := open(t, dir, Options{Now: clock, LockTTL: time.Minute})
	st, err := s2.Stats()
	if err != nil || st.Pending != 3 || st.Processing != 0 {
		t.Fatalf("tras reinicio: %+v err=%v", st, err)
	}
	// Channel re-delivers message 2 after restart: dedup, no copy.
	if _, created, err := s2.Enqueue("telegram", "2", "chat-a", "mensaje 2"); err != nil || created {
		t.Fatalf("re-entrega debe deduplicar: created=%v err=%v", created, err)
	}
	var order []string
	for {
		m, ok, err := s2.ClaimNext("")
		if err != nil {
			t.Fatal(err)
		}
		if !ok {
			break
		}
		order = append(order, m.ExternalID)
		if err := s2.Complete(m.ID); err != nil {
			t.Fatal(err)
		}
	}
	if strings.Join(order, ",") != "1,2,3" {
		t.Fatalf("orden tras reinicio: %v", order)
	}
}

// Dedup is per channel+external id: same id on another channel is
// a different message.
func TestDedupPerChannel(t *testing.T) {
	s := open(t, t.TempDir(), Options{})
	if _, c, _ := s.Enqueue("telegram", "9", "a", "hola"); !c {
		t.Fatal("primero debe crear")
	}
	if _, c, _ := s.Enqueue("telegram", "9", "a", "hola"); c {
		t.Fatal("repetido no debe crear")
	}
	if _, c, _ := s.Enqueue("whatsapp", "9", "a", "hola"); !c {
		t.Fatal("otro canal sí crea")
	}
}

// Lock per chat: a second message of the same chat is not claimed
// while the first is processing, but another chat flows.
func TestLockPerChatAndOrder(t *testing.T) {
	s := open(t, t.TempDir(), Options{})
	s.Enqueue("telegram", "1", "chat-a", "a1")
	s.Enqueue("telegram", "2", "chat-a", "a2")
	s.Enqueue("telegram", "3", "chat-b", "b1")
	m1, ok, _ := s.ClaimNext("")
	if !ok || m1.Text != "a1" {
		t.Fatalf("primero: %+v", m1)
	}
	m2, ok, _ := s.ClaimNext("")
	if !ok || m2.Text != "b1" {
		t.Fatalf("chat-b debe fluir, chat-a espera: %+v ok=%v", m2, ok)
	}
	if _, ok, _ := s.ClaimNext("chat-a"); ok {
		t.Fatal("a2 no debe reclamarse con a1 en proceso")
	}
	if err := s.Complete(m1.ID); err != nil {
		t.Fatal(err)
	}
	m3, ok, _ := s.ClaimNext("chat-a")
	if !ok || m3.Text != "a2" {
		t.Fatalf("tras completar a1 sigue a2: %+v", m3)
	}
}

// Failures retry until MaxAttempts, then dead_letter, and a dead
// letter is never claimed again — even after restart.
func TestDeadLetter(t *testing.T) {
	dir := t.TempDir()
	s := open(t, dir, Options{MaxAttempts: 3})
	m, _, _ := s.Enqueue("whatsapp", "x1", "chat", "hola")
	for i := 1; i <= 3; i++ {
		got, ok, err := s.ClaimNext("")
		if err != nil || !ok || got.ID != m.ID {
			t.Fatalf("intento %d: %+v ok=%v err=%v", i, got, ok, err)
		}
		st, err := s.Fail(m.ID, errors.New("proveedor caído"))
		if err != nil {
			t.Fatal(err)
		}
		want := Pending
		if i == 3 {
			want = DeadLetter
		}
		if st != want {
			t.Fatalf("intento %d: estado %s, quiero %s", i, st, want)
		}
	}
	s2 := open(t, dir, Options{MaxAttempts: 3})
	if _, ok, _ := s2.ClaimNext(""); ok {
		t.Fatal("dead_letter no se reclama tras reinicio")
	}
	st, _ := s2.Stats()
	if st.DeadLetter != 1 {
		t.Fatalf("stats: %+v", st)
	}
}

// Outbox: chunks deduplicate by turn+chunk, delivery marks are
// durable, and a restart resumes at the first undelivered chunk.
func TestOutboxResumeAfterRestart(t *testing.T) {
	dir := t.TempDir()
	s := open(t, dir, Options{})
	for i := 0; i < 3; i++ {
		if _, c, err := s.EnqueueOutbound("turno-1", i, "whatsapp", "chat", "trozo"); err != nil || !c {
			t.Fatalf("trozo %d: created=%v err=%v", i, c, err)
		}
	}
	if _, c, _ := s.EnqueueOutbound("turno-1", 1, "whatsapp", "chat", "trozo"); c {
		t.Fatal("trozo repetido debe deduplicar")
	}
	pend, err := s.PendingOutbound()
	if err != nil || len(pend) != 3 {
		t.Fatalf("pendientes: %d err=%v", len(pend), err)
	}
	if err := s.MarkDelivered(pend[0].ID); err != nil {
		t.Fatal(err)
	}
	s2 := open(t, dir, Options{})
	pend, err = s2.PendingOutbound()
	if err != nil || len(pend) != 2 || pend[0].Chunk != 1 || pend[1].Chunk != 2 {
		t.Fatalf("reanudar tras reinicio: %+v err=%v", pend, err)
	}
	if err := s2.MarkDelivered(pend[0].ID); err != nil {
		t.Fatal(err)
	}
	if err := s2.MarkDelivered(pend[0].ID); err != nil {
		t.Fatalf("marcar dos veces es idempotente: %v", err)
	}
}

// Secrets never reach the WAL, in either direction.
func TestSecretsNeverInWAL(t *testing.T) {
	dir := t.TempDir()
	s := open(t, dir, Options{})
	s.Enqueue("telegram", "1", "chat", "la clave del wifi es campo2026segura")
	s.EnqueueOutbound("t", 0, "telegram", "chat", "tu token es abcdefghij1234567890XYZ")
	data, err := os.ReadFile(filepath.Join(dir, "inbox-outbox.wal.jsonl"))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(data), "campo2026segura") ||
		strings.Contains(string(data), "abcdefghij1234567890XYZ") {
		t.Fatalf("secreto en el WAL:\n%s", data)
	}
	info, err := os.Stat(filepath.Join(dir, "inbox-outbox.wal.jsonl"))
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0o600 {
		t.Fatalf("permisos WAL: %o, quiero 600", info.Mode().Perm())
	}
}

// A torn last line (power cut mid-append) is ignored; everything
// acknowledged before it survives.
func TestTornTailIgnored(t *testing.T) {
	dir := t.TempDir()
	s := open(t, dir, Options{})
	s.Enqueue("telegram", "1", "chat", "hola")
	wal := filepath.Join(dir, "inbox-outbox.wal.jsonl")
	f, err := os.OpenFile(wal, os.O_APPEND|os.O_WRONLY, 0o600)
	if err != nil {
		t.Fatal(err)
	}
	f.WriteString(`{"v":1,"in":{"id":"telegram`)
	f.Close()
	s2 := open(t, dir, Options{})
	st, err := s2.Stats()
	if err != nil || st.Pending != 1 {
		t.Fatalf("cola rota: %+v err=%v", st, err)
	}
}

// Prune keeps unfinished work and the newest completed, atomically.
func TestPrune(t *testing.T) {
	dir := t.TempDir()
	s := open(t, dir, Options{})
	for i := 0; i < 5; i++ {
		m, _, _ := s.Enqueue("telegram", string(rune('a'+i)), "chat", "x")
		got, ok, _ := s.ClaimNext("")
		if !ok || got.ID != m.ID {
			t.Fatalf("claim %d: %+v", i, got)
		}
		s.Complete(m.ID)
	}
	s.Enqueue("telegram", "pendiente", "chat", "no me podes")
	removed, err := s.Prune(2)
	if err != nil || removed != 3 {
		t.Fatalf("prune: removed=%d err=%v", removed, err)
	}
	s2 := open(t, dir, Options{})
	st, _ := s2.Stats()
	if st.Done != 2 || st.Pending != 1 {
		t.Fatalf("tras poda y reinicio: %+v", st)
	}
}

// Concurrent enqueue of the same id creates exactly one message.
func TestConcurrentDedup(t *testing.T) {
	s := open(t, t.TempDir(), Options{})
	var wg sync.WaitGroup
	created := make(chan bool, 16)
	for i := 0; i < 16; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, c, err := s.Enqueue("telegram", "mismo", "chat", "hola")
			if err != nil {
				t.Error(err)
			}
			created <- c
		}()
	}
	wg.Wait()
	close(created)
	n := 0
	for c := range created {
		if c {
			n++
		}
	}
	if n != 1 {
		t.Fatalf("creados=%d, quiero 1", n)
	}
}
