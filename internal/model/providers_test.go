package model

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
)

func clearProviderEnv(t *testing.T) {
	t.Helper()
	for _, k := range []string{
		"CHASE_PROVIDER", "CHASE_API_BASE", "CHASE_BASE_URL", "CHASE_API_KEY",
		"SEVENAPI_API_KEY", "CHASE_MODEL_CHEAP", "CHASE_MODEL", "CHASE_MODEL_STRONG",
		"CHASE_FALLBACK_MODELS", "CHASE_FALLBACKS", "GEMINI_API_KEY", "CHASE_GEMINI_MODEL",
		"CHASE_HTTP_REFERER", "CHASE_APP_TITLE",
	} {
		t.Setenv(k, "")
	}
	for _, p := range ProviderPresets {
		if p.KeyEnv != "" {
			t.Setenv(p.KeyEnv, "")
		}
	}
	// LookupEnv distinguishes unset for fallback models; blank is
	// also fine for these tests.
	os.Unsetenv("CHASE_FALLBACK_MODELS")
	os.Unsetenv("CHASE_HTTP_REFERER")
	os.Unsetenv("CHASE_APP_TITLE")
}

func TestProviderPresetsCoverRequestedRouters(t *testing.T) {
	want := map[string]string{
		"7api":       "https://7api.st/v1",
		"openrouter": "https://openrouter.ai/api/v1",
		"9router":    "http://127.0.0.1:20128/v1",
		"omnirouter": "https://omnirouter.app/api/v1",
		"omniroute":  "http://127.0.0.1:20128/v1",
		"litellm":    "http://127.0.0.1:4000/v1",
		"ollama":     "http://127.0.0.1:11434/v1",
		"lmstudio":   "http://127.0.0.1:1234/v1",
	}
	seen := map[string]bool{}
	for _, p := range ProviderPresets {
		if seen[p.ID] {
			t.Fatalf("duplicate provider %s", p.ID)
		}
		seen[p.ID] = true
		if base, ok := want[p.ID]; ok && p.BaseURL != base {
			t.Fatalf("%s base=%q want %q", p.ID, p.BaseURL, base)
		}
	}
	for id := range want {
		if !seen[id] {
			t.Fatalf("missing provider %s", id)
		}
	}
	if ProviderPresets[0].ID != "7api" {
		t.Fatalf("7API must stay first/preset, got %s", ProviderPresets[0].ID)
	}
}

func TestFromEnvOpenRouterPresetAndHeaders(t *testing.T) {
	clearProviderEnv(t)
	t.Setenv("CHASE_PROVIDER", "openrouter")
	t.Setenv("OPENROUTER_API_KEY", "or-test")
	var gotReferer, gotTitle, gotAuth string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotReferer = r.Header.Get("HTTP-Referer")
		gotTitle = r.Header.Get("X-OpenRouter-Title")
		gotAuth = r.Header.Get("Authorization")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"choices": []any{map[string]any{
				"message":       map[string]any{"content": "ok"},
				"finish_reason": "stop",
			}},
			"usage": map[string]any{"prompt_tokens": 3, "completion_tokens": 1},
		})
	}))
	defer srv.Close()

	c := FromEnv()
	if c.Provider != "openrouter" || c.BaseURL != "https://openrouter.ai/api/v1" || c.APIKey != "or-test" {
		t.Fatalf("client=%+v", c)
	}
	// Point at the test server but keep an OpenRouter-shaped host
	// check through headersFor directly.
	h := headersFor("https://openrouter.ai/api/v1")
	if h["HTTP-Referer"] != "https://github.com/iglm/chase" || h["X-OpenRouter-Title"] != "Chase" {
		t.Fatalf("headers=%v", h)
	}
	c.BaseURL = srv.URL + "/v1"
	// httptest host is loopback, so no OpenRouter headers; auth
	// still travels. Header values above prove the preset path.
	ans, _, _, err := c.Ask("hola", false, 10)
	if err != nil || ans != "ok" || gotAuth != "Bearer or-test" {
		t.Fatalf("ans=%q err=%v auth=%q referer=%q title=%q", ans, err, gotAuth, gotReferer, gotTitle)
	}
}

func TestFromEnvProviderSpecificKeyAutoSelects(t *testing.T) {
	clearProviderEnv(t)
	t.Setenv("OMNI_API_KEY", "omni-test")
	c := FromEnv()
	if c.Provider != "omnirouter" || c.BaseURL != "https://omnirouter.app/api/v1" || c.APIKey != "omni-test" {
		t.Fatalf("client=%+v", c)
	}
}

func TestFromEnvNineRouterLocalNoKeyNeeded(t *testing.T) {
	clearProviderEnv(t)
	t.Setenv("CHASE_PROVIDER", "9router")
	c := FromEnv()
	if c.Provider != "9router" || !c.Available() {
		t.Fatalf("9router local should be available without key: %+v", c)
	}
	if len(c.attempts(false)) != 1 {
		t.Fatalf("attempts=%v", c.attempts(false))
	}
}

func TestProviderKeyNeverSentToDifferentPreset(t *testing.T) {
	clearProviderEnv(t)
	t.Setenv("CHASE_PROVIDER", "openrouter")
	t.Setenv("OPENAI_API_KEY", "openai-secret")
	t.Setenv("SEVENAPI_API_KEY", "seven-secret")
	c := FromEnv()
	if c.APIKey != "" {
		t.Fatalf("foreign key leaked into OpenRouter preset: %q", c.APIKey)
	}
	if strings.Contains(ProviderName(c.BaseURL), "secret") {
		t.Fatal("provider name leaked secret")
	}
}

func TestProviderAliasesAndName(t *testing.T) {
	if NormalizeProviderID(" Omni-Router ") != "omnirouter" {
		t.Fatal("alias omni-router")
	}
	if NormalizeProviderID("9-router") != "9router" {
		t.Fatal("alias 9-router")
	}
	if got := ProviderName("https://openrouter.ai/api/v1"); got != "OpenRouter (openrouter.ai)" {
		t.Fatalf("name=%q", got)
	}
}
