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

func TestContextWindowDeclaredAndTinyDefault(t *testing.T) {
	t.Setenv("CHASE_MODEL_PROFILE", "")
	t.Setenv("CHASE_MODEL_CONTEXT_TOKENS", "")
	t.Setenv("CHASE_CONTEXT_TOKENS", "")
	tiny := &Client{Provider: "ollama", BaseURL: "http://127.0.0.1:11434/v1", Cheap: "qwen2.5:1.5b"}
	if got := tiny.ContextWindowTokens(false); got != 2048 {
		t.Fatalf("tiny default window = %d, want 2048", got)
	}
	cloud := &Client{Provider: "openrouter", BaseURL: "https://openrouter.ai/api/v1", Cheap: "x/y"}
	if got := cloud.ContextWindowTokens(false); got != 0 {
		t.Fatalf("unknown cloud window = %d, want 0", got)
	}
	t.Setenv("CHASE_MODEL_CONTEXT_TOKENS", "1024")
	if got := tiny.ContextWindowTokens(false); got != 1024 {
		t.Fatalf("declared window = %d, want 1024", got)
	}
}

// A 1024-token window must still carry the question verbatim,
// reserve the answer, keep the relevant evidence line buried in
// the middle, page the rest out and declare the omission.
func TestPlanContextPagesEvidenceIntoSmallWindow(t *testing.T) {
	var ev strings.Builder
	for i := 0; i < 300; i++ {
		fmt.Fprintf(&ev, "relleno sin relacion numero %d sobre temas varios del campo\n", i)
	}
	ev.WriteString("DATO CLAVE: la dosis de nitrogeno para cafe es 200 kg por hectarea segun analisis\n")
	for i := 300; i < 600; i++ {
		fmt.Fprintf(&ev, "mas relleno sin relacion numero %d sobre temas varios\n", i)
	}
	user := ev.String() + "\nPregunta: ¿cuál es la dosis de nitrogeno para cafe?"
	plan := planContext(tinyContract+"\n"+strings.Repeat("regla de sistema larga. ", 200), user, 400, 1024, 1)
	total := EstimateContextTokens(plan.system) + EstimateContextTokens(plan.user)
	if total+plan.maxOut+48 > 1024 {
		t.Fatalf("plan overflows window: input %d + out %d", total, plan.maxOut)
	}
	if plan.maxOut > 256 {
		t.Fatalf("output reserve = %d, want <= window/4", plan.maxOut)
	}
	if !strings.Contains(plan.user, "¿cuál es la dosis de nitrogeno para cafe?") {
		t.Fatal("question must survive verbatim")
	}
	if !strings.Contains(plan.user, "DATO CLAVE") {
		t.Fatal("relevant middle evidence must be paged in")
	}
	if plan.omitted == 0 || !strings.Contains(plan.user, "contexto recortado por Chase") {
		t.Fatal("omission must be declared, never silent")
	}
}

// Declared window larger than the real one: the provider
// rejects for context length and Chase halves and retries
// instead of failing the turn.
func TestManagedRetriesHalvedOnContextOverflow(t *testing.T) {
	t.Setenv("CHASE_MODEL_PROFILE", "")
	t.Setenv("CHASE_MODEL_CONTEXT_TOKENS", "8192")
	var calls atomic.Int32
	var sizes []int
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n := calls.Add(1)
		var req chatReq
		_ = json.NewDecoder(r.Body).Decode(&req)
		joined := ""
		for _, m := range req.Messages {
			joined += m.Content
		}
		sizes = append(sizes, len([]rune(joined)))
		if n == 1 {
			w.WriteHeader(400)
			fmt.Fprint(w, `{"error":{"message":"maximum context length exceeded"}}`)
			return
		}
		fmt.Fprintf(w, `{"choices":[{"message":{"content":"Respuesta breve."}}],"usage":{"prompt_tokens":10,"completion_tokens":5}}`)
	}))
	defer srv.Close()
	c := &Client{Provider: "ollama", BaseURL: srv.URL, Cheap: "qwen2.5:1.5b"}
	ans, _, _, err := c.ManagedAskMessages("sistema", strings.Repeat("evidencia de cafe y nitrogeno. ", 800)+"\nPregunta: ¿dosis?", false, 400)
	if err != nil || ans != "Respuesta breve." {
		t.Fatalf("overflow retry: %q %v", ans, err)
	}
	if calls.Load() != 2 || len(sizes) != 2 || sizes[1] >= sizes[0] {
		t.Fatalf("calls=%d sizes=%v, want second call smaller", calls.Load(), sizes)
	}
}
