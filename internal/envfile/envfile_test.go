package envfile

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadDoesNotOverride(t *testing.T) {
	p := filepath.Join(t.TempDir(), "chase.env")
	os.WriteFile(p, []byte("# x\nexport CHASE_PROVIDER='openrouter'\nOPENROUTER_API_KEY=secreta\nCHASE_MODEL_CHEAP=\"openrouter/auto\"\n"), 0600)
	t.Setenv("CHASE_PROVIDER", "openrouter")
	t.Setenv("OPENROUTER_API_KEY", "")
	t.Setenv("CHASE_MODEL_CHEAP", "")
	if err := Load(p); err != nil {
		t.Fatal(err)
	}
	if os.Getenv("CHASE_PROVIDER") != "openrouter" {
		t.Fatal("override")
	}
	if os.Getenv("OPENROUTER_API_KEY") != "secreta" || os.Getenv("CHASE_MODEL_CHEAP") != "openrouter/auto" {
		t.Fatal("parse")
	}
}
func TestEnsureCerebro(t *testing.T) {
	d := filepath.Join(t.TempDir(), "cerebro")
	if err := EnsureCerebro(d); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(d, "MEMORY.md")); err != nil {
		t.Fatal(err)
	}
}
