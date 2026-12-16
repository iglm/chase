package model

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func reasoningServer(t *testing.T, body string) *Client {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, body)
	}))
	t.Cleanup(srv.Close)
	return &Client{BaseURL: srv.URL, APIKey: "k", Cheap: "m", Sleep: func(time.Duration) {}}
}

func TestReasoningContentCapturedSeparately(t *testing.T) {
	c := reasoningServer(t, `{"choices":[{"message":{"content":"respuesta limpia","reasoning_content":"primero pienso esto"},"finish_reason":"stop"}],"usage":{"prompt_tokens":3,"completion_tokens":2}}`)
	ans, _, _, err := c.Ask("hola", false, 100)
	if err != nil || ans != "respuesta limpia" {
		t.Fatalf("ans=%q err=%v", ans, err)
	}
	if c.LastReasoning != "primero pienso esto" {
		t.Fatalf("LastReasoning=%q", c.LastReasoning)
	}
}

func TestReasoningFieldCapturedSeparately(t *testing.T) {
	c := reasoningServer(t, `{"choices":[{"message":{"content":"ok","reasoning":"pensamiento openrouter"},"finish_reason":"stop"}],"usage":{"prompt_tokens":1,"completion_tokens":1}}`)
	if _, _, _, err := c.Ask("hola", false, 100); err != nil {
		t.Fatal(err)
	}
	if c.LastReasoning != "pensamiento openrouter" {
		t.Fatalf("LastReasoning=%q", c.LastReasoning)
	}
}

func TestThinkBlockLiftedOutOfAnswer(t *testing.T) {
	c := reasoningServer(t, `{"choices":[{"message":{"content":"<think>razono en silencio</think>\nRespuesta final."},"finish_reason":"stop"}],"usage":{"prompt_tokens":1,"completion_tokens":1}}`)
	ans, _, _, err := c.Ask("hola", false, 100)
	if err != nil || ans != "Respuesta final." {
		t.Fatalf("ans=%q err=%v", ans, err)
	}
	if c.LastReasoning != "razono en silencio" {
		t.Fatalf("LastReasoning=%q", c.LastReasoning)
	}
	if strings.Contains(ans, "think") {
		t.Fatalf("think leaked into answer: %q", ans)
	}
}

func TestReasoningResetBetweenCalls(t *testing.T) {
	c := reasoningServer(t, `{"choices":[{"message":{"content":"ok"},"finish_reason":"stop"}],"usage":{"prompt_tokens":1,"completion_tokens":1}}`)
	c.LastReasoning = "viejo"
	if _, _, _, err := c.Ask("hola", false, 100); err != nil {
		t.Fatal(err)
	}
	if c.LastReasoning != "" {
		t.Fatalf("stale reasoning survived: %q", c.LastReasoning)
	}
}
