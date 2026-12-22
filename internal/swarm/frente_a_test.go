package swarm

import (
	"context"
	"runtime"
	"strings"
	"testing"
	"time"
)

// Frente A (2026-12-21): un enjambre cuyas subtareas ignoran el
// plazo cierra declarado sin cuelgue; al soltarlas no queda
// goroutine viva (delta cero) y el resultado tardío no pisa el
// cierre ya entregado.
func TestRunPlazoGlobalCierraDeclaradoSinCuelgueNiFuga(t *testing.T) {
	release := make(chan struct{})
	jobs := make([]Job, 4)
	for i := range jobs {
		jobs[i] = Job{ID: "sub", Title: "ignora el plazo", Run: func(ctx context.Context) (string, error) {
			<-release // ignora ctx a propósito
			return "tarde", nil
		}}
	}
	antes := runtime.NumGoroutine()
	start := time.Now()
	results := Run(context.Background(), jobs, Options{
		Workers: 2, Timeout: 10 * time.Second, GlobalTimeout: 120 * time.Millisecond,
	})
	if elapsed := time.Since(start); elapsed > 2*time.Second {
		t.Fatalf("Run se colgó %s pese al plazo global", elapsed)
	}
	for i, r := range results {
		if r.OK() || !strings.Contains(r.FailureCause(), "plazo") {
			t.Fatalf("resultado %d no cerró declarado por plazo: %+v causa=%q", i, r, r.FailureCause())
		}
	}
	close(release)
	// Delta cero: los huérfanos salen y no queda goroutine viva.
	deadline := time.Now().Add(3 * time.Second)
	for runtime.NumGoroutine() > antes && time.Now().Before(deadline) {
		time.Sleep(10 * time.Millisecond)
	}
	if got := runtime.NumGoroutine(); got > antes {
		t.Fatalf("fuga de goroutines: antes=%d después=%d", antes, got)
	}
	for i, r := range results {
		if r.Output == "tarde" {
			t.Fatalf("resultado tardío %d pisó el cierre declarado", i)
		}
	}
}

// El plazo por subtarea también cierra declarado aunque el global
// sea amplio, y el padre cancelado cierra igual.
func TestRunPlazoPorTrabajoYPadreCancelado(t *testing.T) {
	release := make(chan struct{})
	defer close(release)
	ignora := func(ctx context.Context) (string, error) {
		<-release
		return "tarde", nil
	}
	start := time.Now()
	results := Run(context.Background(),
		[]Job{{ID: "a", Title: "a", Run: ignora}, {ID: "b", Title: "b", Run: ignora}},
		Options{Workers: 2, Timeout: 80 * time.Millisecond, GlobalTimeout: 30 * time.Second})
	if time.Since(start) > 2*time.Second {
		t.Fatal("el plazo por trabajo no cerró")
	}
	for _, r := range results {
		if r.OK() || !strings.Contains(r.FailureCause(), "plazo") {
			t.Fatalf("sin cierre declarado por plazo: %+v", r)
		}
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	results = Run(ctx, []Job{{ID: "a", Title: "a", Run: ignora}},
		Options{Workers: 1, Timeout: time.Minute, GlobalTimeout: time.Minute})
	if results[0].OK() || !strings.Contains(results[0].FailureCause(), "cancelada") {
		t.Fatalf("padre cancelado no cerró declarado: %+v causa=%q", results[0], results[0].FailureCause())
	}
}

// En serie dependiente, si una subtarea vence, las siguientes se
// declaran no ejecutadas en vez de correr ciegas sin el resultado
// de su predecesora.
func TestRunSerieDependienteCortaTrasPlazo(t *testing.T) {
	release := make(chan struct{})
	defer close(release)
	ejecutadas := make(chan string, 4)
	jobs := []Job{
		{ID: "1", Title: "primera", Run: func(ctx context.Context) (string, error) {
			ejecutadas <- "1"
			<-release
			return "tarde", nil
		}},
		{ID: "2", Title: "depende", Run: func(ctx context.Context) (string, error) {
			ejecutadas <- "2"
			return "no debió correr", nil
		}},
	}
	results := Run(context.Background(), jobs, Options{
		Sequential: true, Timeout: 80 * time.Millisecond, GlobalTimeout: 30 * time.Second,
	})
	if results[0].OK() || results[1].OK() {
		t.Fatalf("la cadena debió cerrar declarada: %+v", results)
	}
	select {
	case id := <-ejecutadas:
		if id != "1" {
			t.Fatalf("corrió la dependiente %s sin predecesora", id)
		}
	default:
		t.Fatal("ni la primera corrió")
	}
	select {
	case id := <-ejecutadas:
		t.Fatalf("la dependiente %s corrió tras el cierre", id)
	case <-time.After(150 * time.Millisecond):
	}
}
