package model

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func TestFromEnvDefaults7API(t *testing.T) {
	t.Setenv("SEVENAPI_API_KEY", "test-placeholder")
	t.Setenv("GEMINI_API_KEY", "")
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
	t.Setenv("GEMINI_API_KEY", "")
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
		Fallbacks: []Endpoint{{BaseURL: good.URL, Model: "modelo-b", APIKey: "k2"}},
		Sleep:     func(time.Duration) {}}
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
	t.Setenv("GEMINI_API_KEY", "")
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

// countingServer replies with *status (200 = canned good answer)
// and counts hits, so tests can prove who was (not) called.
func countingServer(t *testing.T, status *atomic.Int32, hits *atomic.Int32) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		if code := int(status.Load()); code != 200 {
			w.WriteHeader(code)
			fmt.Fprint(w, "fallo de prueba")
			return
		}
		fmt.Fprint(w, `{"choices":[{"message":{"content":"ok"}}],"usage":{"prompt_tokens":1,"completion_tokens":1}}`)
	}))
	t.Cleanup(srv.Close)
	return srv
}

func TestNoRetryOn400(t *testing.T) {
	var badStatus, badHits, goodStatus, goodHits atomic.Int32
	badStatus.Store(400)
	goodStatus.Store(200)
	bad := countingServer(t, &badStatus, &badHits)
	good := countingServer(t, &goodStatus, &goodHits)
	var sleeps []time.Duration
	c := &Client{BaseURL: bad.URL, APIKey: "k1", Cheap: "modelo-a",
		Fallbacks: []Endpoint{{BaseURL: good.URL, Model: "modelo-b", APIKey: "k2"}},
		Sleep:     func(d time.Duration) { sleeps = append(sleeps, d) }}
	if _, _, _, err := c.Ask("hola", false, 10); err == nil {
		t.Fatal("400 must error")
	}
	if goodHits.Load() != 0 {
		t.Fatalf("400 burned the fallback chain: %d hits", goodHits.Load())
	}
	if len(sleeps) != 0 {
		t.Fatalf("400 must not back off: %v", sleeps)
	}
	// A 400 is the request's fault: no circuit breaker either, so
	// the endpoint is tried again on the next call.
	if _, _, _, err := c.Ask("hola", false, 10); err == nil {
		t.Fatal("second 400 must error")
	}
	if badHits.Load() != 2 {
		t.Fatalf("400 tripped the breaker: primary hits = %d, want 2", badHits.Load())
	}
}

func TestBackoffAndCircuitBreaker(t *testing.T) {
	var s1, h1, s2, h2, s3, h3 atomic.Int32
	s1.Store(429) // e.g. free-tier rate limit: retryable, trips breaker
	s2.Store(500)
	s3.Store(200)
	ep1 := countingServer(t, &s1, &h1)
	ep2 := countingServer(t, &s2, &h2)
	ep3 := countingServer(t, &s3, &h3)
	now := time.Now()
	var sleeps []time.Duration
	c := &Client{BaseURL: ep1.URL, APIKey: "k1", Cheap: "modelo-a",
		Fallbacks: []Endpoint{
			{BaseURL: ep2.URL, Model: "modelo-b", APIKey: "k2"},
			{BaseURL: ep3.URL, Model: "modelo-c", APIKey: "k3"},
		},
		Now:         func() time.Time { return now },
		Sleep:       func(d time.Duration) { sleeps = append(sleeps, d) },
		BackoffBase: 100 * time.Millisecond,
		BreakerTTL:  60 * time.Second,
	}
	if ans, _, _, err := c.Ask("hola", false, 10); err != nil || ans != "ok" {
		t.Fatalf("chain: %q %v", ans, err)
	}
	if len(sleeps) != 2 || sleeps[0] != 100*time.Millisecond || sleeps[1] != 200*time.Millisecond {
		t.Fatalf("backoff between attempts = %v, want [100ms 200ms]", sleeps)
	}
	// Within the 60s cooldown both failing endpoints are skipped
	// without a request and without backoff; the healthy one answers.
	sleeps = nil
	if _, _, _, err := c.Ask("hola", false, 10); err != nil {
		t.Fatal(err)
	}
	if h1.Load() != 1 || h2.Load() != 1 || h3.Load() != 2 {
		t.Fatalf("breaker not respected: hits %d/%d/%d, want 1/1/2", h1.Load(), h2.Load(), h3.Load())
	}
	if len(sleeps) != 0 {
		t.Fatalf("skipped endpoints must not back off: %v", sleeps)
	}
	// After the cooldown the primary is tried again (and now works).
	now = now.Add(61 * time.Second)
	s1.Store(200)
	if _, _, _, err := c.Ask("hola", false, 10); err != nil {
		t.Fatal(err)
	}
	if h1.Load() != 2 || !strings.HasPrefix(c.LastUsed, "modelo-a@") {
		t.Fatalf("after cooldown: primary hits = %d, LastUsed = %s", h1.Load(), c.LastUsed)
	}
}

func TestBreakerAllOpenMakesNoRequest(t *testing.T) {
	var status, hits atomic.Int32
	status.Store(503)
	srv := countingServer(t, &status, &hits)
	now := time.Now()
	c := &Client{BaseURL: srv.URL, APIKey: "k", Cheap: "modelo-a",
		Now:   func() time.Time { return now },
		Sleep: func(time.Duration) { t.Error("must not sleep") }}
	if _, _, _, err := c.Ask("hola", false, 10); err == nil {
		t.Fatal("503 must error")
	}
	_, _, _, err := c.Ask("hola", false, 10)
	if err == nil || !strings.Contains(err.Error(), "enfriamiento") {
		t.Fatalf("all-open error = %v", err)
	}
	if hits.Load() != 1 {
		t.Fatalf("request made during cooldown: hits = %d", hits.Load())
	}
}

func TestGeminiOnlyKeyIsPrimary(t *testing.T) {
	t.Setenv("SEVENAPI_API_KEY", "")
	t.Setenv("CHASE_API_KEY", "")
	t.Setenv("GEMINI_API_KEY", "clave-gemini")
	t.Setenv("CHASE_GEMINI_MODEL", "")
	t.Setenv("CHASE_FALLBACK_MODELS", "")
	t.Setenv("CHASE_FALLBACKS", "")
	c := FromEnv()
	if c.BaseURL != GeminiBase || c.APIKey != "clave-gemini" || c.Cheap != GeminiDefaultModel {
		t.Fatalf("gemini primary: %+v", c)
	}
	if GeminiDefaultModel != "gemini-3.1-flash-lite" {
		t.Fatalf("default model = %s", GeminiDefaultModel)
	}
	if !c.Available() || len(c.Fallbacks) != 0 {
		t.Fatalf("available=%v fallbacks=%+v", c.Available(), c.Fallbacks)
	}
}

func TestGeminiFallbackAfterPrimary(t *testing.T) {
	t.Setenv("SEVENAPI_API_KEY", "clave-7api")
	t.Setenv("GEMINI_API_KEY", "clave-gemini")
	t.Setenv("CHASE_GEMINI_MODEL", "gemini-personalizado")
	t.Setenv("CHASE_FALLBACK_MODELS", "modelo-b")
	t.Setenv("CHASE_FALLBACKS", "https://api.example.com/v1|modelo-d|k2")
	c := FromEnv()
	if c.BaseURL != "https://7api.st/v1" || c.APIKey != "clave-7api" {
		t.Fatalf("primary changed: %+v", c)
	}
	if len(c.Fallbacks) != 3 {
		t.Fatalf("fallbacks = %+v", c.Fallbacks)
	}
	g := c.Fallbacks[0] // automatic fallback right after the primary
	if g.BaseURL != GeminiBase || g.Model != "gemini-personalizado" || g.APIKey != "clave-gemini" {
		t.Fatalf("gemini fallback = %+v", g)
	}
	if got := strings.Join(c.ChainNames(), ","); !strings.Contains(got, "gemini-personalizado@generativelanguage.googleapis.com") {
		t.Fatalf("chain = %s", got)
	}
	// Without an explicit GEMINI_API_KEY, Gemini does not enter
	// at all — not even via Google's own GOOGLE_API_KEY name.
	t.Setenv("GEMINI_API_KEY", "")
	t.Setenv("GOOGLE_API_KEY", "clave-google")
	if _, ok := GeminiEndpoint(); ok {
		t.Fatal("Gemini entró sin GEMINI_API_KEY explícita")
	}
}
