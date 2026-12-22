package localmodel

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

// Stop concurrente y repetido: una sola vez mata el grupo, los
// demás esperan; sin carreras sobre cmd (correr con -race).
func TestStopConcurrente(t *testing.T) {
	if _, err := exec.LookPath("sleep"); err != nil {
		t.Skip("sin sleep")
	}
	ctx, cancel := context.WithCancel(context.Background())
	cmd := exec.CommandContext(ctx, "sleep", "30")
	prepareEngineCmd(cmd)
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	exited := make(chan struct{})
	eng := &RunningEngine{cmd: cmd, exited: exited, cancel: cancel, log: newRingBuffer(1024)}
	go func() { _ = cmd.Wait(); close(exited) }()
	registerEngine(eng)
	var wg sync.WaitGroup
	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func() { defer wg.Done(); eng.Stop() }()
	}
	wg.Add(1)
	go func() { defer wg.Done(); StopAllEngines() }()
	wg.Wait()
	select {
	case <-exited:
	default:
		t.Fatal("el motor sigue vivo tras Stop concurrente")
	}
	eng.Stop() // repetido: no panic, no cuelgue
}

// Log acotado y seguro entre escritores/lectores concurrentes.
func TestRingBufferAcotadoConcurrente(t *testing.T) {
	r := newRingBuffer(4096)
	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			for j := 0; j < 200; j++ {
				fmt.Fprintf(r, "linea %d-%d %s\n", i, j, strings.Repeat("x", 100))
				_ = r.String()
			}
		}(i)
	}
	wg.Wait()
	if got := len(r.String()); got > 4096 {
		t.Fatalf("log = %d bytes, tope 4096", got)
	}
}

// Descarga cancelada: el contexto corta la petición en curso y
// el .part queda reanudable (no renombrado, no borrado).
func TestDownloadCancelada(t *testing.T) {
	started := make(chan struct{})
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		select {
		case <-started:
		default:
			close(started)
		}
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(make([]byte, 1024))
		if f, ok := w.(http.Flusher); ok {
			f.Flush()
		}
		<-r.Context().Done()
	}))
	defer srv.Close()
	m := Model{ID: "x", File: "modelo.gguf", URL: srv.URL + "/modelo.gguf", SizeBytes: 1 << 20}
	dir := t.TempDir()
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() {
		_, err := DownloadContext(ctx, m, dir, nil)
		done <- err
	}()
	<-started
	cancel()
	select {
	case err := <-done:
		if err == nil {
			t.Fatal("descarga cancelada sin error")
		}
	case <-time.After(5 * time.Second):
		t.Fatal("la descarga no cortó al cancelar el contexto")
	}
	if _, err := os.Stat(filepath.Join(dir, "modelo.gguf")); !os.IsNotExist(err) {
		t.Fatal("el destino no debe existir tras cancelar")
	}
	if _, err := os.Stat(filepath.Join(dir, "modelo.gguf.lock")); !os.IsNotExist(err) {
		t.Fatal("el lock de destino quedó puesto tras cancelar")
	}
}

// Lock de destino: dos descargas simultáneas del mismo modelo se
// serializan; el servidor recibe una sola descarga completa y la
// segunda reutiliza el archivo verificado.
func TestDownloadLockSerializa(t *testing.T) {
	payload := make([]byte, 8192)
	var mu sync.Mutex
	hits := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		hits++
		mu.Unlock()
		time.Sleep(200 * time.Millisecond)
		_, _ = w.Write(payload)
	}))
	defer srv.Close()
	m := Model{ID: "x", File: "modelo.gguf", URL: srv.URL + "/modelo.gguf", SizeBytes: int64(len(payload))}
	dir := t.TempDir()
	var wg sync.WaitGroup
	errs := make([]error, 2)
	for i := 0; i < 2; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			_, errs[i] = Download(m, dir, nil)
		}(i)
	}
	wg.Wait()
	for i, err := range errs {
		if err != nil {
			t.Fatalf("descarga %d: %v", i, err)
		}
	}
	mu.Lock()
	defer mu.Unlock()
	if hits != 1 {
		t.Fatalf("el servidor recibió %d descargas, esperado 1 (lock de destino)", hits)
	}
}
