package localmodel

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

// fakeRuntime is a loopback OpenAI-compatible server (llama.cpp /
// LM Studio shape): /v1/models + /v1/chat/completions, no network.
func fakeRuntime(t *testing.T, models []string, hits *atomic.Int32, lastModel *atomic.Value) *httptest.Server {
	t.Helper()
	mux := http.NewServeMux()
	mux.HandleFunc("/v1/models", func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		data := make([]map[string]string, len(models))
		for i, id := range models {
			data[i] = map[string]string{"id": id}
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"data": data})
	})
	mux.HandleFunc("/v1/chat/completions", func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		var req chatRequest
		_ = json.NewDecoder(r.Body).Decode(&req)
		lastModel.Store(req.Model)
		_ = json.NewEncoder(w).Encode(map[string]any{
			"choices": []map[string]any{{"message": map[string]string{
				"role": "assistant", "content": "Respuesta local de campo."}}},
			"usage": map[string]int{"prompt_tokens": 21, "completion_tokens": 5},
		})
	})
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	return srv
}

func TestFieldOpenQuestionLocalModelByRAM(t *testing.T) {
	var hits atomic.Int32
	var lastModel atomic.Value
	srv := fakeRuntime(t, []string{"qwen2.5-7b-instruct", "qwen2.5-1.5b-instruct", "qwen2.5-0.5b-instruct"}, &hits, &lastModel)

	// 4 GB machine: the 1.5B fits, the 7B does not.
	m := FieldManager{Hardware: Hardware{RAMGB: 4, CPUs: 4},
		BaseOverride: map[string]string{"lmstudio": srv.URL + "/v1"}}
	rep := m.Answer(context.Background(), "¿cómo preparo el suelo para sembrar café?")
	if rep.Route != "modelo-local" || rep.Runtime != "lmstudio" || rep.Degraded {
		t.Fatalf("ruta inesperada: %+v", rep)
	}
	if rep.Model != "qwen2.5-1.5b-instruct" || lastModel.Load() != rep.Model {
		t.Fatalf("modelo por RAM: elegido %q pedido %v", rep.Model, lastModel.Load())
	}
	if !strings.Contains(rep.Text, "Respuesta local") || rep.Input != 21 || rep.Output != 5 {
		t.Fatalf("respuesta/usage: %+v", rep)
	}

	// 16 GB machine: the 7B now fits and is preferred.
	m.Hardware.RAMGB = 16
	rep = m.Answer(context.Background(), "otra pregunta abierta")
	if rep.Model != "qwen2.5-7b-instruct" {
		t.Fatalf("16 GB debio elegir 7b, eligio %q", rep.Model)
	}
}

func TestFieldPreferenceLlamacppOverLMStudio(t *testing.T) {
	var hits atomic.Int32
	var lastModel atomic.Value
	a := fakeRuntime(t, []string{"qwen2.5-0.5b-instruct"}, &hits, &lastModel)
	b := fakeRuntime(t, []string{"qwen2.5-1.5b-instruct"}, &hits, &lastModel)
	m := FieldManager{Hardware: Hardware{RAMGB: 8, CPUs: 4},
		BaseOverride: map[string]string{"lmstudio": b.URL + "/v1", "llamacpp": a.URL + "/v1"}}
	rep := m.Answer(context.Background(), "pregunta abierta")
	if rep.Runtime != "llamacpp" {
		t.Fatalf("llama.cpp debio mandar: %+v", rep)
	}
}

func TestFieldNoOllamaNoGatewayNoExternal(t *testing.T) {
	var hits atomic.Int32
	var lastModel atomic.Value
	srv := fakeRuntime(t, []string{"qwen2.5-1.5b-instruct"}, &hits, &lastModel)
	// Even answering, Ollama and gateways are not field runtimes,
	// and a non-loopback base is rejected before any request.
	m := FieldManager{Hardware: Hardware{RAMGB: 8, CPUs: 4},
		BaseOverride: map[string]string{
			"ollama":   srv.URL + "/v1",
			"freellm":  srv.URL + "/v1",
			"lmstudio": "http://203.0.113.10:1234/v1",
		}}
	rep := m.Answer(context.Background(), "pregunta abierta")
	if !rep.Degraded || rep.Route != "sin-modelo" {
		t.Fatalf("debio degradar honesto: %+v", rep)
	}
	if hits.Load() != 0 {
		t.Fatalf("se toco un runtime excluido/externo: %d hits", hits.Load())
	}
	if !strings.Contains(rep.Text, "No descargué nada") ||
		!strings.Contains(rep.Text, "descárgalo") ||
		!strings.Contains(rep.Text, "0 tokens") {
		t.Fatalf("degradacion incompleta: %q", rep.Text)
	}
}

func TestFieldSquatterAndGarbageRejected(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("<html>otra cosa</html>"))
	}))
	defer srv.Close()
	found := ProbeRuntimes(context.Background(),
		map[string]string{"llamacpp": srv.URL + "/v1"}, time.Second)
	if len(found) != 0 {
		t.Fatalf("un servicio ajeno no es un runtime: %+v", found)
	}
}

func TestFieldProbeBounded(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		select {
		case <-r.Context().Done():
		case <-time.After(5 * time.Second):
		}
	}))
	defer srv.Close()
	start := time.Now()
	found := ProbeRuntimes(context.Background(),
		map[string]string{"llamacpp": srv.URL + "/v1", "lmstudio": srv.URL + "/v1"},
		200*time.Millisecond)
	if len(found) != 0 {
		t.Fatalf("runtime colgado no debe contar: %+v", found)
	}
	if elapsed := time.Since(start); elapsed > 2*time.Second {
		t.Fatalf("sondeo no acotado: %v", elapsed)
	}
}

func TestFieldChatFailureDegradesHonest(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/v1/models", func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{
			"data": []map[string]string{{"id": "qwen2.5-1.5b-instruct"}}})
	})
	mux.HandleFunc("/v1/chat/completions", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()
	m := FieldManager{Hardware: Hardware{RAMGB: 8, CPUs: 4},
		BaseOverride: map[string]string{"llamacpp": srv.URL + "/v1"}}
	rep := m.Answer(context.Background(), "pregunta abierta")
	if !rep.Degraded || !strings.Contains(rep.Text, "falló al contestar") ||
		!strings.Contains(rep.Text, "no te invento") {
		t.Fatalf("fallo de chat debe degradar honesto: %+v", rep)
	}
}

func TestChooseModelEdges(t *testing.T) {
	cases := []struct {
		models []string
		ram    float64
		want   string
		tight  bool
	}{
		{[]string{"a-0.5b", "a-1.5b", "a-7b"}, 2, "a-0.5b", false},
		{[]string{"a-0.5b", "a-1.5b", "a-7b"}, 4, "a-1.5b", false},
		{[]string{"a-0.5b", "a-1.5b", "a-7b"}, 16, "a-7b", false},
		{[]string{"a-7b"}, 2, "a-7b", true},
		{[]string{"a-7b", "a-0.5b"}, 0, "a-0.5b", false},
		{[]string{"modelo-sin-tamano"}, 4, "modelo-sin-tamano", false},
		{nil, 4, "", false},
	}
	for _, c := range cases {
		got, tight := ChooseModel(c.models, c.ram)
		if got != c.want || tight != c.tight {
			t.Errorf("ChooseModel(%v, %.0f) = %q,%v; want %q,%v",
				c.models, c.ram, got, tight, c.want, c.tight)
		}
	}
}
