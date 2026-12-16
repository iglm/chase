package opsverify

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"
)

type fakeClock struct{ t time.Time }

func (c *fakeClock) now() time.Time          { return c.t }
func (c *fakeClock) advance(d time.Duration) { c.t = c.t.Add(d) }

func newStore(t *testing.T) (*Store, *fakeClock) {
	t.Helper()
	clock := &fakeClock{t: time.Date(2026, 12, 15, 20, 0, 0, 0, time.UTC)}
	return &Store{Path: filepath.Join(t.TempDir(), "ops.json"), Now: clock.now}, clock
}

func TestLeaseExclusionTakeoverAndToken(t *testing.T) {
	s, clock := newStore(t)
	a, err := s.Acquire("M-001", "muse-1", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.Acquire("M-001", "muse-6", time.Minute); !errors.Is(err, ErrLeaseHeld) {
		t.Fatalf("segundo dueño debe fallar: %v", err)
	}
	// Same owner renews, keeping token and progress.
	again, err := s.Acquire("M-001", "muse-1", time.Minute)
	if err != nil || again.Token != a.Token {
		t.Fatalf("renovación del dueño: %+v %v", again, err)
	}
	if _, err := s.Heartbeat("M-001", "token-falso"); !errors.Is(err, ErrBadToken) {
		t.Fatalf("token falso: %v", err)
	}
	// After expiry another owner takes over; old token is dead.
	clock.advance(2 * time.Minute)
	b, err := s.Acquire("M-001", "muse-6", time.Minute)
	if err != nil || b.Owner != "muse-6" || b.Token == a.Token {
		t.Fatalf("takeover tras expiración: %+v %v", b, err)
	}
	if _, err := s.Renew("M-001", a.Token, time.Minute); !errors.Is(err, ErrBadToken) {
		t.Fatalf("token viejo tras takeover: %v", err)
	}
	if err := s.Release("M-001", b.Token); err != nil {
		t.Fatal(err)
	}
	if _, ok, _ := s.Lease("M-001"); ok {
		t.Fatal("lease liberado sigue presente")
	}
}

func TestWatchdogJudgesProgressNotLiveness(t *testing.T) {
	s, clock := newStore(t)
	lease, err := s.Acquire("M-002", "muse-1", time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.ReportProgress("M-002", lease.Token, "primer avance"); err != nil {
		t.Fatal(err)
	}
	// Heartbeats keep it "alive" for 30 min with zero progress.
	for i := 0; i < 6; i++ {
		clock.advance(5 * time.Minute)
		if _, err := s.Heartbeat("M-002", lease.Token); err != nil {
			t.Fatal(err)
		}
	}
	findings, err := s.Watchdog(clock.t, DefaultStaleAfter)
	if err != nil || len(findings) != 1 {
		t.Fatalf("watchdog: %v %+v", err, findings)
	}
	if findings[0].Health != StaleNoProgress {
		t.Fatalf("vivo pero sin progreso debe ser stale: %+v", findings[0])
	}
	// Real progress heals it; then expiry dominates.
	if _, err := s.ReportProgress("M-002", lease.Token, "avance real"); err != nil {
		t.Fatal(err)
	}
	findings, _ = s.Watchdog(clock.t, DefaultStaleAfter)
	if findings[0].Health != Healthy || findings[0].Lease.ProgressSeq != 2 {
		t.Fatalf("tras progreso: %+v", findings[0])
	}
	clock.advance(2 * time.Hour)
	findings, _ = s.Watchdog(clock.t, DefaultStaleAfter)
	if findings[0].Health != LeaseExpired {
		t.Fatalf("expirado: %+v", findings[0])
	}
	reaped, err := s.ReapExpired(clock.t)
	if err != nil || len(reaped) != 1 || reaped[0] != "M-002" {
		t.Fatalf("reap: %v %v", reaped, err)
	}
}

func TestProgressHashChainAndEvidence(t *testing.T) {
	s, _ := newStore(t)
	lease, _ := s.Acquire("M-003", "muse-1", time.Hour)
	artifact := filepath.Join(t.TempDir(), "entrega.md")
	if err := os.WriteFile(artifact, []byte("contenido"), 0o600); err != nil {
		t.Fatal(err)
	}
	ev, err := EvidenceFor(artifact, "entrega")
	if err != nil || ev.SHA256 != HashBytes([]byte("contenido")) {
		t.Fatalf("evidence: %+v %v", ev, err)
	}
	l1, err := s.ReportProgress("M-003", lease.Token, "paso 1", ev)
	if err != nil || l1.ProgressHash == "" {
		t.Fatalf("progress 1: %+v %v", l1, err)
	}
	l2, err := s.ReportProgress("M-003", lease.Token, "paso 2")
	if err != nil || l2.ProgressHash == l1.ProgressHash || l2.ProgressSeq != 2 {
		t.Fatalf("la cadena debe avanzar: %+v", l2)
	}
	// Tampered evidence is rejected at report time.
	if err := os.WriteFile(artifact, []byte("alterado"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := s.ReportProgress("M-003", lease.Token, "paso 3", ev); !errors.Is(err, ErrEvidenceMismatch) {
		t.Fatalf("evidencia alterada: %v", err)
	}
	if _, err := s.ReportProgress("M-003", lease.Token, "  "); err == nil {
		t.Fatal("progreso sin nota debe fallar")
	}
}

func TestVerdictRulesAndSeal(t *testing.T) {
	s, _ := newStore(t)
	artifact := filepath.Join(t.TempDir(), "libro.pdf")
	if err := os.WriteFile(artifact, []byte("pdf-v1"), 0o600); err != nil {
		t.Fatal(err)
	}
	ev, _ := EvidenceFor(artifact, "entrega final")

	if _, err := s.RecordVerdict(Verdict{MissionID: "M-004", Producer: "muse-1",
		Verifier: "muse-1", Decision: Approve, Evidence: []Evidence{ev}}); !errors.Is(err, ErrSelfApproval) {
		t.Fatalf("autoaprobación: %v", err)
	}
	if _, err := s.RecordVerdict(Verdict{MissionID: "M-004", Producer: "muse-1",
		Verifier: "muse-6", Decision: Approve}); !errors.Is(err, ErrNoEvidence) {
		t.Fatalf("sin evidencia: %v", err)
	}
	bad := ev
	bad.SHA256 = HashBytes([]byte("otra cosa"))
	if _, err := s.RecordVerdict(Verdict{MissionID: "M-004", Producer: "muse-1",
		Verifier: "muse-6", Decision: Approve, Evidence: []Evidence{bad}}); !errors.Is(err, ErrEvidenceMismatch) {
		t.Fatalf("sha que no coincide: %v", err)
	}

	v, err := s.RecordVerdict(Verdict{MissionID: "M-004", Producer: "muse-1",
		Verifier: "muse-6", Decision: Approve, Reason: "verificado contra fuente",
		Evidence: []Evidence{ev}})
	if err != nil || v.Hash == "" {
		t.Fatalf("veredicto válido: %+v %v", v, err)
	}
	if err := v.Verify(); err != nil {
		t.Fatalf("verify recién sellado: %v", err)
	}
	// Editing the verdict breaks the seal; editing the file breaks evidence.
	forged := v
	forged.Decision = Reject
	if err := forged.Verify(); !errors.Is(err, ErrEvidenceMismatch) {
		t.Fatalf("sello roto: %v", err)
	}
	if err := os.WriteFile(artifact, []byte("pdf-v2"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := v.Verify(); !errors.Is(err, ErrEvidenceMismatch) {
		t.Fatalf("archivo alterado tras veredicto: %v", err)
	}
	latest, ok, err := s.LatestVerdict("M-004")
	if err != nil || !ok || latest.Hash != v.Hash {
		t.Fatalf("latest: %+v ok=%v err=%v", latest, ok, err)
	}
}
