package missionqueue

import (
	"errors"
	"path/filepath"
	"testing"
	"time"
)

type fakeClock struct{ t time.Time }

func (c *fakeClock) now() time.Time          { return c.t }
func (c *fakeClock) advance(d time.Duration) { c.t = c.t.Add(d) }

func newQueue(t *testing.T) (*Queue, *fakeClock) {
	t.Helper()
	clock := &fakeClock{t: time.Date(2026, 12, 15, 20, 0, 0, 0, time.UTC)}
	return &Queue{Path: filepath.Join(t.TempDir(), "cola.json"), Now: clock.now}, clock
}

func mustEnqueue(t *testing.T, q *Queue, title string, size Size) Mission {
	t.Helper()
	m, err := q.Enqueue(title, size)
	if err != nil {
		t.Fatal(err)
	}
	return m
}

func TestOrderSMLFifoAndPausedFirst(t *testing.T) {
	q, _ := newQueue(t)
	l1 := mustEnqueue(t, q, "grande", L)
	m1 := mustEnqueue(t, q, "mediana", M)
	s1 := mustEnqueue(t, q, "pequeña 1", S)
	s2 := mustEnqueue(t, q, "pequeña 2", S)
	if l1.ID != "M-001" || s2.ID != "M-004" {
		t.Fatalf("IDs secuenciales: %s %s", l1.ID, s2.ID)
	}
	// S before M before L, FIFO inside S.
	for _, want := range []string{s1.ID, s2.ID, m1.ID, l1.ID} {
		next, ok, err := q.Next()
		if err != nil || !ok || next.ID != want {
			t.Fatalf("next=%+v ok=%v err=%v, quería %s", next, ok, err, want)
		}
		claimed, _, err := q.ClaimNext("muse-1")
		if err != nil || claimed.ID != want || claimed.State != EnProgreso {
			t.Fatalf("claim: %+v %v", claimed, err)
		}
		if _, err := q.Transition(want, Completada, "muse-1", "hecha",
			Evidence{Kind: "test", Ref: "go test ok"}); err != nil {
			t.Fatal(err)
		}
	}
	// Paused resumes before any pending, even an S.
	grande := mustEnqueue(t, q, "pausada grande", L)
	_ = mustEnqueue(t, q, "pequeña nueva", S)
	if _, err := q.Transition(grande.ID, Pausada, "muse-1", "espera dato"); err != nil {
		t.Fatal(err)
	}
	next, ok, _ := q.Next()
	if !ok || next.ID != grande.ID {
		t.Fatalf("pausada primero: %+v", next)
	}
}

func TestBusyAndStateMachineAndEvidence(t *testing.T) {
	q, _ := newQueue(t)
	a := mustEnqueue(t, q, "a", S)
	b := mustEnqueue(t, q, "b", S)
	if _, _, err := q.ClaimNext("muse-1"); err != nil {
		t.Fatal(err)
	}
	if _, _, err := q.ClaimNext("muse-6"); !errors.Is(err, ErrBusy) {
		t.Fatalf("una dominante a la vez: %v", err)
	}
	if _, err := q.Transition(b.ID, EnProgreso, "muse-6", ""); !errors.Is(err, ErrBusy) {
		t.Fatalf("transición a en_progreso ocupada: %v", err)
	}
	// completada sin evidencia: prohibido.
	if _, err := q.Transition(a.ID, Completada, "muse-1", "listo"); !errors.Is(err, ErrEvidenceNeeded) {
		t.Fatalf("completada sin evidencia: %v", err)
	}
	// bloqueada sin razón: prohibido.
	if _, err := q.Transition(a.ID, Bloqueada, "muse-1", ""); !errors.Is(err, ErrReasonNeeded) {
		t.Fatalf("bloqueada sin razón: %v", err)
	}
	done, err := q.Transition(a.ID, Completada, "muse-1", "hecha",
		Evidence{Kind: "commit", Ref: "abc123", SHA256: "deadbeef"})
	if err != nil || done.State != Completada || len(done.Evidence) != 1 || len(done.History) != 3 {
		t.Fatalf("completada con evidencia: %+v %v", done, err)
	}
	// Terminal: no sale de completada.
	if _, err := q.Transition(a.ID, Pendiente, "muse-1", "otra vez"); !errors.Is(err, ErrBadTransition) {
		t.Fatalf("completada es terminal: %v", err)
	}
	if _, err := q.Enqueue("x", Size("XL")); err == nil {
		t.Fatal("tamaño inválido debe fallar")
	}
	if _, err := q.Transition("M-999", Pausada, "", ""); !errors.Is(err, ErrNotFound) {
		t.Fatalf("no encontrada: %v", err)
	}
}

func TestExpireStaleOnlyFrozenInProgress(t *testing.T) {
	q, clock := newQueue(t)
	a := mustEnqueue(t, q, "se congela", M)
	b := mustEnqueue(t, q, "pendiente intacta", S)
	claimed, _, err := q.ClaimNext("muse-1") // S first: b
	if err != nil {
		t.Fatal(err)
	}
	_ = a
	// b reports progress at +20m, so at +30m it is only 10m stale.
	clock.advance(20 * time.Minute)
	if _, err := q.ReportProgress(claimed.ID, "avancé la mitad"); err != nil {
		t.Fatal(err)
	}
	clock.advance(10 * time.Minute)
	expired, err := q.ExpireStale(clock.t, DefaultStaleAfter)
	if err != nil || len(expired) != 0 {
		t.Fatalf("con progreso reciente no expira: %v %v", expired, err)
	}
	// 26 more minutes of silence: bloqueada por timeout.
	clock.advance(26 * time.Minute)
	expired, err = q.ExpireStale(clock.t, DefaultStaleAfter)
	if err != nil || len(expired) != 1 || expired[0] != b.ID {
		t.Fatalf("congelada debe bloquearse: %v %v", expired, err)
	}
	got, ok, _ := q.Get(b.ID)
	if !ok || got.State != Bloqueada || got.History[len(got.History)-1].Actor != "watchdog" {
		t.Fatalf("historial del timeout: %+v", got)
	}
	// The pending mission was never touched and can now be claimed.
	next, ok, _ := q.Next()
	if !ok || next.ID != a.ID {
		t.Fatalf("siguiente tras timeout: %+v", next)
	}
	counts, err := q.Counts()
	if err != nil || counts[Bloqueada] != 1 || counts[Pendiente] != 1 {
		t.Fatalf("counts: %v %v", counts, err)
	}
}

func TestPersistenceAcrossInstances(t *testing.T) {
	q, clock := newQueue(t)
	m := mustEnqueue(t, q, "persistente", S)
	// A second Queue over the same file sees it, verified on disk.
	q2 := &Queue{Path: q.Path, Now: clock.now}
	got, ok, err := q2.Get(m.ID)
	if err != nil || !ok || got.Title != "persistente" || got.State != Pendiente {
		t.Fatalf("relectura: %+v ok=%v err=%v", got, ok, err)
	}
	list, err := q2.List(Pendiente)
	if err != nil || len(list) != 1 {
		t.Fatalf("list: %v %v", list, err)
	}
}
