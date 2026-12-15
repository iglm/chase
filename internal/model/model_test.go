package model

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestFromEnvDefaults7API(t *testing.T) {
	t.Setenv("SEVENAPI_API_KEY", "test-placeholder")
	t.Setenv("CHASE_API_BASE", "")
	t.Setenv("CHASE_MODEL_CHEAP", "")
	c := FromEnv()
	if c.BaseURL != "https://7api.st/v1" {
		t.Fatalf("base = %s", c.BaseURL)
	}
	if c.Cheap != "deepseek-v4.1-flash" {
		t.Fatalf("cheap = %s", c.Cheap)
	}
	if !c.Available() {
		t.Fatal("should be available with key in env")
	}
}

func TestFromEnvNoKeyDeterministicOnly(t *testing.T) {
	t.Setenv("SEVENAPI_API_KEY", "")
	t.Setenv("CHASE_API_KEY", "")
	if FromEnv().Available() {
		t.Fatal("no key must mean deterministic-only")
	}
}

func TestFallbackChain(t *testing.T) {
	bad := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(429)
		fmt.Fprint(w, "rate limited")
	}))
	defer bad.Close()
	good := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `{"choices":[{"message":{"content":"hola desde respaldo"}}],"usage":{"prompt_tokens":10,"completion_tokens":3}}`)
	}))
	defer good.Close()
	c := &Client{BaseURL: bad.URL, APIKey: "k1", Cheap: "modelo-a",
		Fallbacks: []Endpoint{{BaseURL: good.URL, Model: "modelo-b", APIKey: "k2"}}}
	ans, in, out, err := c.Ask("hola", false, 100)
	if err != nil || ans != "hola desde respaldo" || in != 10 || out != 3 {
		t.Fatalf("fallback: %q %d %d %v", ans, in, out, err)
	}
	if !strings.HasPrefix(c.LastUsed, "modelo-b@") {
		t.Fatalf("LastUsed = %s", c.LastUsed)
	}
}

func TestParseFallbacksAndEnvChain(t *testing.T) {
	t.Setenv("SEVENAPI_API_KEY", "k")
	t.Setenv("CHASE_FALLBACK_MODELS", "modelo-b, modelo-c")
	t.Setenv("CHASE_FALLBACKS", "https://api.example.com/v1|modelo-d|k2; basura; https://x.example/v1|modelo-e|k3")
	c := FromEnv()
	if len(c.Fallbacks) != 4 {
		t.Fatalf("fallbacks = %+v", c.Fallbacks)
	}
	if got := strings.Join(c.ChainNames(), ","); !strings.Contains(got, "modelo-d@api.example.com") {
		t.Fatalf("chain = %s", got)
	}
}
