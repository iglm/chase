package model

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func clearAuxEnv(t *testing.T) {
	t.Helper()
	for _, c := range AuxClasses() {
		env := auxEnv(c)
		t.Setenv(env, "")
		t.Setenv(env+"_BASE", "")
		t.Setenv(env+"_KEY", "")
		t.Setenv(env+"_ENABLED", "")
	}
	t.Setenv("CHASE_STT_MODEL", "")
	t.Setenv("CHASE_STT_BASE", "")
	t.Setenv("CHASE_STT_KEY", "")
}

// With Chase's own managed engine as the daily model, text,
// decision and embeddings auxiliaries run locally; vision/video
// must not inherit a text-only model and fake sight.
func TestAuxLocalSlotsOnManagedEngine(t *testing.T) {
	clearAuxEnv(t)
	c := &Client{BaseURL: "http://127.0.0.1:49152/v1", Cheap: "qwen2.5-1.5b-instruct"}
	slots := map[AuxClass]AuxSlot{}
	for _, s := range c.AuxModels() {
		slots[s.Class] = s
	}
	for _, class := range []AuxClass{AuxText, AuxDecision, AuxEmbeddings} {
		s := slots[class]
		if !s.Configured || !s.Local || s.Model != "qwen2.5-1.5b-instruct" {
			t.Fatalf("%s must be local on managed engine: %+v", class, s)
		}
	}
	for _, class := range []AuxClass{AuxVision, AuxVideo, AuxImage, AuxSpeech, AuxTranscription, AuxVideoGeneration} {
		if slots[class].Configured {
			t.Fatalf("%s must stay honestly unconfigured locally: %+v", class, slots[class])
		}
	}
}

// Explicit vision slot pointed at a local vision server is local
// and configured: the owner chose it, Chase did not invent it.
func TestAuxExplicitLocalVision(t *testing.T) {
	clearAuxEnv(t)
	t.Setenv("CHASE_MODEL_VISION", "qwen2-vl-2b")
	t.Setenv("CHASE_MODEL_VISION_BASE", "http://127.0.0.1:8081/v1")
	c := &Client{BaseURL: "http://127.0.0.1:49152/v1", Cheap: "qwen2.5-1.5b-instruct"}
	_, slot := c.auxEndpoint(AuxVision)
	if !slot.Configured || !slot.Local || slot.Model != "qwen2-vl-2b" {
		t.Fatalf("explicit local vision: %+v", slot)
	}
}

// Rerank with no dedicated slot falls back to the decision
// auxiliary (locally: the managed engine) and validates the
// permutation before trusting it.
func TestRerankLocalViaChat(t *testing.T) {
	clearAuxEnv(t)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.HasSuffix(r.URL.Path, "/chat/completions") {
			t.Errorf("rerank local must use chat, got %s", r.URL.Path)
		}
		fmt.Fprint(w, `{"choices":[{"message":{"content":"[2,0,1]"},"finish_reason":"stop"}],"usage":{"prompt_tokens":10,"completion_tokens":5}}`)
	}))
	defer srv.Close()
	c := &Client{BaseURL: srv.URL + "/v1", Cheap: "qwen2.5-1.5b-instruct", Sleep: func(time.Duration) {}}
	idx, scores, err := c.Rerank("roya del café", []string{"té", "plátano", "roya y manejo"})
	if err != nil || len(idx) != 3 || idx[0] != 2 || idx[1] != 0 || idx[2] != 1 {
		t.Fatalf("rerank local: %v %v %v", idx, scores, err)
	}
	if scores[0] <= scores[2] {
		t.Fatalf("scores must descend: %v", scores)
	}
}

func TestRerankLocalRejectsBadPermutation(t *testing.T) {
	clearAuxEnv(t)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `{"choices":[{"message":{"content":"[0,0,1]"},"finish_reason":"stop"}],"usage":{"prompt_tokens":1,"completion_tokens":1}}`)
	}))
	defer srv.Close()
	c := &Client{BaseURL: srv.URL + "/v1", Cheap: "m", Sleep: func(time.Duration) {}}
	if _, _, err := c.Rerank("q", []string{"a", "b", "c"}); err == nil {
		t.Fatal("bad permutation must be rejected, caller keeps BM25 order")
	}
}
