package automejora

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestUsageTrackerPersistenceAndProposals(t *testing.T) {
	dir := t.TempDir()
	ut, err := OpenUsage(dir)
	if err != nil {
		t.Fatal(err)
	}
	reg, err := Open(dir)
	if err != nil {
		t.Fatal(err)
	}

	// Simulate 3 failures on a tool and 5 uses of a route.
	for i := 0; i < 3; i++ {
		if err := ut.ObserveTurn("buscar-web", false, "timeout api_key=SUPERSECRET123"); err != nil {
			t.Fatal(err)
		}
	}
	for i := 0; i < 5; i++ {
		if err := ut.ObserveTurn("mapa-repo", true, ""); err != nil {
			t.Fatal(err)
		}
	}

	// Record repeated correction and ensure forbidden actions are rejected.
	if _, err := ut.RecordCorrection("aflojar seguridad siempre"); err == nil {
		t.Fatal("should block forbidden correction")
	}
	if c, err := ut.RecordCorrection("responder siempre con comando exacto"); err != nil || c != 1 {
		t.Fatalf("unexpected correction #1: c=%d err=%v", c, err)
	}
	if c, err := ut.RecordCorrection("responder siempre con comando exacto"); err != nil || c != 2 {
		t.Fatalf("unexpected correction #2: c=%d err=%v", c, err)
	}

	// Preference persistence (redacted).
	if err := ut.SetPreference("estilo", "conciso"); err != nil {
		t.Fatal(err)
	}

	// Ensure uso.json never leaks raw secrets.
	raw, err := os.ReadFile(filepath.Join(dir, "uso.json"))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(raw), "SUPERSECRET123") {
		t.Fatalf("secret leaked into uso.json: %s", raw)
	}

	// Reload from disk and generate proposals.
	ut2, err := OpenUsage(dir)
	if err != nil {
		t.Fatal(err)
	}
	props, err := ut2.GenerateProposals(reg)
	if err != nil {
		t.Fatal(err)
	}
	if len(props) != 3 {
		t.Fatalf("expected 3 proposals (fallo+correccion+atajo), got %d: %+v", len(props), props)
	}
	// Running again must be idempotent (already proposed).
	props2, err := ut2.GenerateProposals(reg)
	if err != nil || len(props2) != 0 {
		t.Fatalf("expected 0 duplicate proposals, got %d err=%v", len(props2), err)
	}

	sum := ut2.Summary()
	if !strings.Contains(sum, "8 turnos observados") || !strings.Contains(sum, "conciso") {
		t.Fatalf("unexpected summary:\n%s", sum)
	}
}
