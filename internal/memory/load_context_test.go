package memory

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

// LoadContext con contexto ya cancelado corta y lo declara.
func TestLoadContextCancelado(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "nota.md"), []byte("# Nota\n\ncontenido de prueba\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := LoadContext(ctx, dir); err == nil {
		t.Fatal("LoadContext cancelado debió devolver error")
	}
	// Y con contexto vivo carga igual que Load.
	s, err := LoadContext(context.Background(), dir)
	if err != nil || s == nil {
		t.Fatalf("LoadContext vivo: %v", err)
	}
}
