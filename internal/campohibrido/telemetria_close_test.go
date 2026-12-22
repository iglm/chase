package campohibrido

import (
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
)

// Close vacía el búfer, para la goroutine y es idempotente;
// Registrar tras Close descarta sin panic.
func TestTelemetriaClose(t *testing.T) {
	dir := t.TempDir()
	tel := NuevaTelemetria(dir)
	for i := 0; i < 20; i++ {
		tel.Registrar(Muestra{Ruta: "prueba", Tokens: 1})
	}
	tel.Close()
	tel.Close()
	tel.Registrar(Muestra{Ruta: "tarde"})
	data, err := os.ReadFile(filepath.Join(dir, "telemetria.ndjson"))
	if err != nil {
		t.Fatal(err)
	}
	if n := strings.Count(strings.TrimSpace(string(data)), "\n") + 1; n != 20 {
		t.Fatalf("muestras escritas = %d, esperado 20", n)
	}
}

// Registrar y Close en concurrencia: sin panic ni carrera.
func TestTelemetriaCloseConcurrente(t *testing.T) {
	tel := NuevaTelemetria(t.TempDir())
	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < 100; j++ {
				tel.Registrar(Muestra{Ruta: "x"})
			}
		}()
	}
	wg.Add(1)
	go func() { defer wg.Done(); tel.Close() }()
	wg.Wait()
	tel.Close()
}
