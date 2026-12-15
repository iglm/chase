package agent

import (
	"path/filepath"
	"runtime"
	"testing"
)

// Regression: on Windows the ledger path uses backslashes, so the
// old manual "/" slicing in sessionPath panicked with
// "slice bounds out of range [:-1]" and `chase` never opened.
func TestSessionPath(t *testing.T) {
	if got := sessionPath(""); got != "" {
		t.Fatalf("sin ledger debe ser vacío, got %q", got)
	}
	// Bare filename (no separator at all) must not panic either.
	if got := sessionPath("ledger.jsonl"); got != "sessions.json" {
		t.Fatalf("nombre suelto: got %q", got)
	}
	unix := filepath.Join("examples", "cerebro", ".ledger.jsonl")
	want := filepath.Join("examples", "cerebro", "sessions.json")
	if got := sessionPath(unix); got != want {
		t.Fatalf("ruta con separador nativo: got %q want %q", got, want)
	}
	// The exact shape that crashed on Lucas's Windows PC. On
	// Windows filepath understands the backslashes; elsewhere the
	// invariant is simply: no panic and a sessions.json result.
	win := `examples\cerebro\.ledger.jsonl`
	got := sessionPath(win)
	if runtime.GOOS == "windows" {
		if want := `examples\cerebro\sessions.json`; got != want {
			t.Fatalf("ruta Windows: got %q want %q", got, want)
		}
	} else if filepath.Base(got) != "sessions.json" {
		t.Fatalf("ruta Windows fuera de Windows: got %q", got)
	}
}
