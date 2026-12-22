package fastfind

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

// Árbol ancho (más directorios que el búfer de la cola): Walk
// completa sin lanzar una goroutine por directorio esperando
// cupo y encuentra todos los archivos.
func TestWalkArbolAnchoSinGoroutinesPorDirectorio(t *testing.T) {
	root := t.TempDir()
	const dirs = 600
	for i := 0; i < dirs; i++ {
		d := filepath.Join(root, fmt.Sprintf("d%03d", i))
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(d, "f.txt"), []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	before := runtime.NumGoroutine()
	res, err := Walk(context.Background(), root, Options{})
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Files) != dirs {
		t.Fatalf("archivos = %d, esperado %d", len(res.Files), dirs)
	}
	// Las goroutines de Walk terminan con Walk (jobs cerrado tras
	// wg.Wait; dar un instante a que salgan del range).
	deadline := time.Now().Add(2 * time.Second)
	for runtime.NumGoroutine() > before+4 && time.Now().Before(deadline) {
		time.Sleep(10 * time.Millisecond)
	}
	if got := runtime.NumGoroutine(); got > before+4 {
		t.Fatalf("goroutines antes=%d después=%d: quedaron vivas", before, got)
	}
}

// Contexto cancelado: Walk corta y lo declara.
func TestWalkContextoCancelado(t *testing.T) {
	root := t.TempDir()
	for i := 0; i < 50; i++ {
		d := filepath.Join(root, fmt.Sprintf("d%02d", i))
		_ = os.MkdirAll(d, 0o755)
		_ = os.WriteFile(filepath.Join(d, "f.txt"), []byte("x"), 0o644)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := Walk(ctx, root, Options{}); err == nil {
		t.Fatal("Walk con contexto cancelado debió devolver error")
	}
}
