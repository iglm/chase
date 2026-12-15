package telegram

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func testStore(t *testing.T) *AccessStore {
	t.Helper()
	return &AccessStore{Path: filepath.Join(t.TempDir(), "telegram-access.json")}
}

func TestPairingApproveByCodeAndID(t *testing.T) {
	s := testStore(t)
	code, reused, err := s.RequestPairing(7, 7)
	if err != nil || reused || len(code) != 8 {
		t.Fatalf("request: code=%q reused=%v err=%v", code, reused, err)
	}
	// Repeat /start reuses the pending request, no new code.
	code2, reused, err := s.RequestPairing(7, 7)
	if err != nil || !reused || code2 != "" {
		t.Fatalf("reuse: code=%q reused=%v err=%v", code2, reused, err)
	}
	// Code is stored hashed, never in plain text.
	data, _ := os.ReadFile(s.Path)
	if strings.Contains(string(data), code) {
		t.Fatal("pairing code stored in plain text")
	}
	if st, _ := os.Stat(s.Path); st.Mode().Perm() != 0o600 {
		t.Fatalf("access file mode %v, want 0600", st.Mode().Perm())
	}
	// Wrong code does not approve.
	if _, _, err := s.Approve("ZZZZZZZZ"); err == nil {
		t.Fatal("wrong code approved")
	}
	uid, _, err := s.Approve(strings.ToLower(code))
	if err != nil || uid != 7 {
		t.Fatalf("approve by code: uid=%d err=%v", uid, err)
	}
	st, _ := s.Load()
	if !containsID(st.Approved, 7) || len(st.Pending) != 0 {
		t.Fatalf("state after approve: %+v", st)
	}
	// Owner giving a bare ID approves even without a request.
	if uid, _, err := s.Approve("99"); err != nil || uid != 99 {
		t.Fatalf("approve by ID: uid=%d err=%v", uid, err)
	}
}

func TestPairingDenyRevokeOwnerExpiry(t *testing.T) {
	s := testStore(t)
	if _, _, err := s.RequestPairing(7, 7); err != nil {
		t.Fatal(err)
	}
	if uid, _, err := s.Deny("7"); err != nil || uid != 7 {
		t.Fatalf("deny: uid=%d err=%v", uid, err)
	}
	if _, _, err := s.Approve("7"); err != nil { // bare ID still works
		t.Fatal(err)
	}
	if err := s.Revoke(7); err != nil {
		t.Fatal(err)
	}
	st, _ := s.Load()
	if containsID(st.Approved, 7) {
		t.Fatal("revoked ID still approved")
	}
	// Owner bootstrap + owner cannot be revoked.
	if err := s.AddOwner(42); err != nil {
		t.Fatal(err)
	}
	if err := s.Revoke(42); err == nil {
		t.Fatal("owner revoked")
	}
	// Expired codes stop matching.
	now := time.Now()
	s.Now = func() time.Time { return now }
	code, _, err := s.RequestPairing(8, 8)
	if err != nil {
		t.Fatal(err)
	}
	s.Now = func() time.Time { return now.Add(PairingTTL + time.Minute) }
	if _, _, err := s.Approve(code); err == nil {
		t.Fatal("expired code approved")
	}
	st, _ = s.Load()
	if len(st.Pending) != 0 {
		t.Fatalf("expired pending kept: %+v", st.Pending)
	}
}

func TestPairingFailureLimitAndExpiry(t *testing.T) {
	s := testStore(t)
	now := time.Now()
	s.Now = func() time.Time { return now }
	// Three denied requests for ID 7: the fourth is blocked.
	for i := 0; i < MaxPairingFailures; i++ {
		if _, _, err := s.RequestPairing(7, 7); err != nil {
			t.Fatalf("intento %d: %v", i+1, err)
		}
		if _, _, err := s.Deny("7"); err != nil {
			t.Fatal(err)
		}
	}
	if _, _, err := s.RequestPairing(7, 7); err != ErrPairingBlocked {
		t.Fatalf("tras %d fallos err = %v, quiero ErrPairingBlocked", MaxPairingFailures, err)
	}
	// Another ID is unaffected, and the block persists on disk.
	if _, _, err := s.RequestPairing(8, 8); err != nil {
		t.Fatalf("otro ID bloqueado: %v", err)
	}
	s2 := &AccessStore{Path: s.Path, Now: s.Now}
	if _, _, err := s2.RequestPairing(7, 7); err != ErrPairingBlocked {
		t.Fatalf("bloqueo no persistió: %v", err)
	}
	// Failures expire: after the window the ID may ask again.
	now = now.Add(PairingFailureWindow + time.Minute)
	if _, _, err := s.RequestPairing(7, 7); err != nil {
		t.Fatalf("tras vencer los fallos: %v", err)
	}
	st, _ := s.Load()
	for _, f := range st.Failures {
		if f.UserID == 7 {
			t.Fatalf("fallos vencidos no podados: %+v", f)
		}
	}
}

func TestPairingExpiryCountsAndApproveClears(t *testing.T) {
	s := testStore(t)
	now := time.Now()
	s.Now = func() time.Time { return now }
	// A request that expires unapproved counts as a failure once,
	// even across repeated loads.
	if _, _, err := s.RequestPairing(7, 7); err != nil {
		t.Fatal(err)
	}
	now = now.Add(PairingTTL + time.Minute)
	if _, _, err := s.RequestPairing(7, 7); err != nil { // new request; expiry counted+saved
		t.Fatal(err)
	}
	st, _ := s.Load()
	st2, _ := s.Load()
	if len(st.Failures) != 1 || st.Failures[0].Count != 1 || len(st2.Failures) != 1 || st2.Failures[0].Count != 1 {
		t.Fatalf("vencimiento contado mal: %+v / %+v", st.Failures, st2.Failures)
	}
	// Owner approving the bare ID clears the slate even when
	// blocked. Count is already 1 (the expiry); two denials
	// reach MaxPairingFailures.
	for i := 0; i < MaxPairingFailures-1; i++ {
		if _, _, err := s.Deny("7"); err != nil {
			t.Fatal(err)
		}
		if i < MaxPairingFailures-2 {
			if _, _, err := s.RequestPairing(7, 7); err != nil {
				t.Fatal(err)
			}
		}
	}
	if _, _, err := s.RequestPairing(7, 7); err != ErrPairingBlocked {
		t.Fatalf("debía estar bloqueado: %v", err)
	}
	if _, _, err := s.Approve("7"); err != nil {
		t.Fatal(err)
	}
	if err := s.Revoke(7); err != nil {
		t.Fatal(err)
	}
	if _, _, err := s.RequestPairing(7, 7); err != nil {
		t.Fatalf("approve no limpió los fallos: %v", err)
	}
}
