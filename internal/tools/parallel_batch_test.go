package tools

import (
	"context"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func TestRunBatchConcurrencyOrderAndRecovery(t *testing.T) {
	var inFlight int32
	var maxSeen int32

	jobs := make([]BatchJob, 8)
	for i := range jobs {
		idx := i
		jobs[i] = BatchJob{
			Name: "job",
			Run: func(ctx context.Context) (string, bool, error) {
				cur := atomic.AddInt32(&inFlight, 1)
				defer atomic.AddInt32(&inFlight, -1)
				for {
					prev := atomic.LoadInt32(&maxSeen)
					if cur <= prev || atomic.CompareAndSwapInt32(&maxSeen, prev, cur) {
						break
					}
				}
				time.Sleep(15 * time.Millisecond)
				if idx == 3 {
					panic("fallo simulado")
				}
				return "ok", true, nil
			},
		}
	}

	results := RunBatch(context.Background(), jobs, 4)
	if len(results) != len(jobs) {
		t.Fatalf("esperaba %d resultados, recibí %d", len(jobs), len(results))
	}
	for i, r := range results {
		if r.Index != i {
			t.Fatalf("orden roto en %d: index=%d", i, r.Index)
		}
		if i == 3 {
			if r.OK || r.Err == nil || !strings.Contains(r.Err.Error(), "pánico recuperado") {
				t.Fatalf("no recuperó pánico en job 3: %+v", r)
			}
			continue
		}
		if !r.OK || r.Err != nil || r.Output != "ok" {
			t.Fatalf("resultado inesperado en %d: %+v", i, r)
		}
	}
	if maxSeen > 4 {
		t.Fatalf("excedió el límite de workers: maxSeen=%d", maxSeen)
	}
}

func TestRunBatchCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	jobs := []BatchJob{
		{Name: "a", Input: "calc: 2+2"},
		{Name: "b", Input: "uuid"},
	}
	results := RunBatch(ctx, jobs, 2)
	for i, r := range results {
		if r.Err == nil {
			t.Fatalf("job %d debió respetar cancelación: %+v", i, r)
		}
	}
}

func TestZeroAIExtraTools(t *testing.T) {
	t.Run("lote-paralelo", func(t *testing.T) {
		out, ok := Try("lote-paralelo: 2+2 || sha256 de hola || 15% de 200")
		if !ok || !strings.Contains(out, "3/3 OK") {
			t.Fatalf("lote-paralelo inesperado: ok=%v out=%q", ok, out)
		}
	})
	t.Run("lote-paralelo sin anidamiento", func(t *testing.T) {
		out, ok := Try("lote-paralelo: lote-paralelo: 1+1")
		if !ok || !strings.Contains(out, "no se permite anidar") {
			t.Fatalf("debió bloquear anidamiento: ok=%v out=%q", ok, out)
		}
	})
	t.Run("perfil-datos csv", func(t *testing.T) {
		out, ok := Try("perfil-datos: finca,kg\nA,120\nB,150\nA,")
		if !ok || !strings.Contains(out, "Perfil CSV (3 filas, 2 columnas") || !strings.Contains(out, "vacíos=1/3") {
			t.Fatalf("perfil CSV inesperado: ok=%v out=%q", ok, out)
		}
	})
	t.Run("perfil-datos json", func(t *testing.T) {
		out, ok := Try(`perfil-datos: [{"x":1,"n":"a"},{"x":3,"n":null}]`)
		if !ok || !strings.Contains(out, "Perfil JSON (2 filas, 2 columnas") || !strings.Contains(out, "media=2.00") {
			t.Fatalf("perfil JSON inesperado: ok=%v out=%q", ok, out)
		}
	})
	t.Run("probar-regex", func(t *testing.T) {
		out, ok := Try(`probar-regex: (\d{4})-(\d{2})-(\d{2}) || entrega 2026-12-26 y cierre 2027-01-10`)
		if !ok || !strings.Contains(out, "2 coincidencia(s)") || !strings.Contains(out, `grupos=["2026", "12", "26"]`) {
			t.Fatalf("probar-regex inesperado: ok=%v out=%q", ok, out)
		}
	})
}

func TestSafeRunMasterInvalidIDNoPanic(t *testing.T) {
	_, err := safeRunMaster(-999, "hola", "")
	if err == nil {
		t.Log("id desconocido devolvió nil sin pánico")
	}
}
