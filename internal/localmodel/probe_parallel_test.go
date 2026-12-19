package localmodel

import (
	"context"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"
)

// Auditoría de goroutines 2026-12-19: el sondeo de motores locales
// no debe tocar puerta por puerta en fila ni consultar dos veces la
// misma dirección compartida.
func TestProbeParaleloYDeduplicado(t *testing.T) {
	var hits atomic.Int64
	slow := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		time.Sleep(350 * time.Millisecond)
		w.WriteHeader(200)
	}))
	defer slow.Close()
	fast := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(200)
	}))
	defer fast.Close()
	// llamacpp y localai comparten dirección: una sola consulta.
	override := map[string]string{
		"llamacpp": slow.URL + "/v1",
		"localai":  slow.URL + "/v1",
		"ollama":   fast.URL + "/v1",
		"lmstudio": fast.URL + "/v1",
	}
	start := time.Now()
	found := Probe(context.Background(), override)
	elapsed := time.Since(start)
	if elapsed > 600*time.Millisecond {
		t.Fatalf("sondeo en fila: tardó %s, en paralelo debe cerrar cerca de 350 ms", elapsed)
	}
	if hits.Load() != 1 {
		t.Fatalf("dirección compartida consultada %d veces, quiero 1", hits.Load())
	}
	if len(found) != 4 {
		t.Fatalf("motores hallados = %d (%+v), quiero 4", len(found), found)
	}
}
