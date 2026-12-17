package localmodel_test

// End-to-end field mode with the real deterministic tool catalog
// and a fake loopback runtime: no external network anywhere.

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/iglm/chase/internal/localmodel"
	"github.com/iglm/chase/internal/tools"
)

func TestFieldEndToEndOffline(t *testing.T) {
	var hits atomic.Int32
	mux := http.NewServeMux()
	mux.HandleFunc("/v1/models", func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		_ = json.NewEncoder(w).Encode(map[string]any{
			"data": []map[string]string{{"id": "qwen2.5-1.5b-instruct"}}})
	})
	mux.HandleFunc("/v1/chat/completions", func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		_ = json.NewEncoder(w).Encode(map[string]any{
			"choices": []map[string]any{{"message": map[string]string{
				"role": "assistant", "content": "En campo: revisa drenaje y pH antes de sembrar."}}},
			"usage": map[string]int{"prompt_tokens": 30, "completion_tokens": 9},
		})
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()

	m := localmodel.FieldManager{
		Hardware:     localmodel.Hardware{RAMGB: 4, CPUs: 4},
		BaseOverride: map[string]string{"llamacpp": srv.URL + "/v1"},
		Tool:         tools.Try,
	}

	// 1. Deterministic tool: 0 tokens, runtime never touched.
	rep := m.Answer(context.Background(), "cuánto es (15+5)*3")
	if rep.Route != "herramienta-local" || !strings.Contains(rep.Text, "60") ||
		rep.Input != 0 || rep.Output != 0 {
		t.Fatalf("herramienta local: %+v", rep)
	}
	if hits.Load() != 0 {
		t.Fatalf("la herramienta no debe tocar el modelo: %d hits", hits.Load())
	}

	// 2. Open question: answered by the local model, offline.
	rep = m.Answer(context.Background(), "¿qué reviso antes de sembrar café en esta ladera?")
	if rep.Route != "modelo-local" || rep.Runtime != "llamacpp" ||
		!strings.Contains(rep.Text, "En campo") {
		t.Fatalf("pregunta abierta local: %+v", rep)
	}

	// 3. No runtime at all: honest degradation, nothing downloaded,
	// and the 0-token tools keep working.
	m.BaseOverride = map[string]string{}
	rep = m.Answer(context.Background(), "¿qué reviso antes de sembrar café en esta ladera?")
	if !rep.Degraded || !strings.Contains(rep.Text, "No descargué nada") ||
		!strings.Contains(rep.Text, "Qwen2.5 1.5B") {
		t.Fatalf("sin modelo debe degradar honesto: %+v", rep)
	}
	rep = m.Answer(context.Background(), "cuánto es (15+5)*3")
	if rep.Route != "herramienta-local" || !strings.Contains(rep.Text, "60") {
		t.Fatalf("sin modelo la herramienta sigue: %+v", rep)
	}
}
