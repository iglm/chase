package envfile

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestPortableRootKeepsDataOnUSB(t *testing.T) {
	root := t.TempDir()
	t.Setenv("CHASE_PORTABLE_DIR", root)
	t.Setenv("CHASE_ENV_FILE", "")
	t.Setenv("CHASE_CEREBRO", "")
	if got := PortableRoot(); got != root {
		t.Fatalf("PortableRoot=%q want %q", got, root)
	}
	if got, want := DefaultSetupPath(), filepath.Join(root, "config", "chase.env"); got != want {
		t.Fatalf("DefaultSetupPath=%q want %q", got, want)
	}
	if got, want := DefaultCerebro(), filepath.Join(root, "cerebro"); got != want {
		t.Fatalf("DefaultCerebro=%q want %q", got, want)
	}
	candidates := Candidates()
	if len(candidates) == 0 || candidates[0] != filepath.Join(root, "config", "chase.env") {
		t.Fatalf("portable config must win, candidates=%v", candidates)
	}
	if strings.Contains(DefaultCerebro(), ".config") {
		t.Fatal("portable cerebro leaked to host config")
	}
}
