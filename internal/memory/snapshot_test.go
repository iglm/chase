package memory

import (
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"
)

// La foto inmutable: muchos lectores buscan a la vez mientras el
// cerebro cambia en disco; nadie se bloquea con el refresco ni
// ve una foto a medias. Si el refresco falla, la foto anterior
// sigue sirviendo y el error queda declarado.
func TestSnapshotLectoresSinCandadoYRefrescoFallido(t *testing.T) {
	dir := t.TempDir()
	for i := 0; i < 30; i++ {
		body := fmt.Sprintf("# Nota %d\n\nLa broca del café se registra en la finca %d con poda y abono.\n", i, i)
		if err := os.WriteFile(filepath.Join(dir, fmt.Sprintf("nota-%02d.md", i)), []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	s, err := Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	for r := 0; r < 8; r++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := 0; i < 40; i++ {
				if got := s.Search("broca café", 2000); len(got) == 0 {
					t.Error("lector sin resultados durante el refresco")
					return
				}
			}
		}()
	}
	// Cambios en disco mientras los lectores buscan.
	for i := 0; i < 10; i++ {
		body := fmt.Sprintf("# Nota nueva %d\n\nLa roya del café apareció en el lote %d y se anotó.\n", i, i)
		if err := os.WriteFile(filepath.Join(dir, fmt.Sprintf("nueva-%02d.md", i)), []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
		time.Sleep(2 * time.Millisecond)
	}
	wg.Wait()
	if got := s.Search("roya café lote", 2000); len(got) == 0 {
		t.Fatal("la foto nueva no apareció tras el refresco")
	}
	// Refresco fallido: la carpeta desaparece; la foto anterior
	// sigue sirviendo y el error se declara.
	if err := os.RemoveAll(dir); err != nil {
		t.Fatal(err)
	}
	if got := s.Search("broca café", 2000); len(got) == 0 {
		t.Fatal("el refresco fallido tumbó la foto anterior")
	}
	if s.RefreshError() == nil {
		t.Fatal("el error de refresco debió quedar declarado")
	}
}
