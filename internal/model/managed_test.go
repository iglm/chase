package model

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
)

func TestProfileTinyLocalAndFrontierStrong(t *testing.T) {
	t.Setenv("CHASE_MODEL_PROFILE", "")
	tiny := &Client{Provider: "ollama", BaseURL: "http://127.0.0.1:11434/v1", Cheap: "qwen2.5:0.5b"}
	if tiny.ProfileFor(false) != ProfileTiny {
		t.Fatal("local tiny runtime must be tiny profile")
	}
	cloud := &Client{Provider: "openrouter", BaseURL: "https://openrouter.ai/api/v1", Cheap: "openrouter/auto", Strong: "frontier-x"}
	if cloud.ProfileFor(true) != ProfileFrontier || cloud.ProfileFor(false) != ProfileNormal {
		t.Fatal("strong=frontier, daily=normal")
	}
	t.Setenv("CHASE_MODEL_PROFILE", "tiny")
	if cloud.ProfileFor(false) != ProfileTiny {
		t.Fatal("env must force tiny")
	}
}

// A non-agentic tiny model leaks reasoning + a fake tool call on
// the first try; Chase cleans, validates and repairs with one
// short micro-call, and shrinks the context it sends.
func TestManagedTinyRepairsNonAgenticLeakage(t *testing.T) {
	t.Setenv("CHASE_MODEL_PROFILE", "")
	var calls atomic.Int32
	var sawShrunk atomic.Bool
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n := calls.Add(1)
		var req chatReq
		_ = json.NewDecoder(r.Body).Decode(&req)
		joined := ""
		for _, m := range req.Messages {
			joined += m.Content
		}
		if strings.Contains(joined, "contexto recortado por Chase") && strings.Contains(joined, "CONTRATO MICRO-TAREA") {
			sawShrunk.Store(true)
		}
		if req.MaxTokens > 400 {
			t.Errorf("tiny output cap = %d", req.MaxTokens)
		}
		content := "<think>pienso mucho</think><tool_call>{\"tool\":\"buscar\"}</tool_call>"
		if n > 1 {
			content = "El café se abona según análisis de suelo."
		}
		fmt.Fprintf(w, `{"choices":[{"message":{"content":%q}}],"usage":{"prompt_tokens":10,"completion_tokens":5}}`, content)
	}))
	defer srv.Close()
	c := &Client{Provider: "ollama", BaseURL: srv.URL, Cheap: "qwen2.5:0.5b"}
	ans, in, out, err := c.ManagedAskMessages(strings.Repeat("sistema ", 400), strings.Repeat("evidencia ", 2000)+" Pregunta: ¿cómo abono café?", false, 500)
	if err != nil || ans != "El café se abona según análisis de suelo." {
		t.Fatalf("managed tiny: %q %v", ans, err)
	}
	if calls.Load() != 2 || in != 20 || out != 10 || !sawShrunk.Load() {
		t.Fatalf("calls=%d tokens=%d/%d shrunk=%v", calls.Load(), in, out, sawShrunk.Load())
	}
}

func TestCleanManagedAnswerKeepsSubstance(t *testing.T) {
	got := CleanManagedAnswer("<think>x</think>\nRespuesta real.\n{\"tool\":\"x\"}")
	if got != "Respuesta real." {
		t.Fatalf("clean = %q", got)
	}
}
