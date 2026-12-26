// Package model is a tiny OpenAI-compatible client with two tiers
// (cheap daily, strong only when asked) and an automatic fallback
// chain, Hermes-style: if the primary API/model fails (network,
// auth, rate limit, 5xx, model not found), Chase tries the next
// configured model/API instead of dying. The chain is short and
// owner-configured — no infinite provider list.
//
// Configuration (environment only, keys never in files or chat):
//   - Provider dropdown: CHASE_PROVIDER=openrouter|9router|
//     omnirouter|omniroute|google|openai|groq|together|deepseek|
//     mistral|xai|litellm|ollama-cloud|ollama|lmstudio|custom.
//     OpenRouter is the recommended preset. Each preset supplies base URL, key
//     env name and editable default models (providers.go).
//   - Primary overrides always win: CHASE_API_BASE (or
//     CHASE_BASE_URL), CHASE_MODEL_CHEAP (or CHASE_MODEL),
//     CHASE_MODEL_STRONG and CHASE_API_KEY. Provider-specific key
//     envs (OPENROUTER_API_KEY, NINE_ROUTER_API_KEY, OMNI_API_KEY,
//     OMNIROUTE_API_KEY, ...) are read only for their own preset:
//     a key is never silently sent to a different host.
//   - Same-API fallback models: CHASE_FALLBACK_MODELS=model-a,model-b
//     (cheapest first). Unset on a legacy existing base, a built-in
//     flash-tier chain applies so a failing primary always falls
//     to the next cheaper model; CHASE_FALLBACK_MODELS=none opts out.
//   - Other OpenAI-compatible APIs: CHASE_FALLBACKS entries separated
//     by ";" or newlines, each "https://api.example.com/v1|model|key".
//   - Optional Google Gemini (official OpenAI-compatible endpoint,
//     free tier), only when the owner explicitly sets
//     GEMINI_API_KEY: model CHASE_GEMINI_MODEL (default
//     gemini-3.1-flash-lite). Never a default: OpenRouter stays primary;
//     Gemini is first fallback when a primary key exists, primary
//     only when it is the sole key the owner configured. Single
//     key/account, official limits respected: a 429 trips the
//     circuit breaker instead of rotating keys or evading quota.
package model

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/iglm/chase/internal/httpx"
	"github.com/iglm/chase/internal/microbe"
	"github.com/iglm/chase/internal/seguridad"
)

// Defaults for the fallback walk. The backoff is deliberately short:
// the next endpoint is a different API/model, so a long wait only
// delays the answer; the breaker keeps a failing endpoint out of
// the chain for a minute instead of paying its latency (and a
// rate-limit slot) on every message.
const (
	DefaultBackoffBase = 200 * time.Millisecond
	maxBackoff         = time.Second
	DefaultBreakerTTL  = 60 * time.Second
)

// Endpoint is one fallback API+model+key in the chain.
type Endpoint struct {
	BaseURL string
	Model   string
	APIKey  string
	// Offline marks the local reserve (M-315): last attempt,
	// survives the remote cap, no key, loopback only.
	Offline bool
}

type Client struct {
	Provider  string // canonical preset ID (openrouter default)
	BaseURL   string // default https://openrouter.ai/api/v1 (OpenRouter, OpenAI-compatible)
	APIKey    string
	Cheap     string
	Strong    string
	Fallbacks []Endpoint
	// Hybrid local+API (Lucas 2026-12-26, M-627): the downloaded
	// local model is the daily primary (0 cost, private) and the
	// owner's paid API stays wired as strong tier + first
	// fallback, instead of being wiped when the local model is
	// installed. StrongBase/StrongKey name that API endpoint;
	// the key lives only in memory and in the owner's env file.
	Hybrid     bool
	StrongBase string
	StrongKey  string
	APIModel   string // paid API daily model kept as fallback
	HTTP       *http.Client
	// LastUsed names the endpoint that answered last (model@host),
	// never the key. Empty until a call succeeds.
	LastUsed string
	// LastFallback is a clear, key-free notice set when the last
	// successful answer came from a fallback endpoint because an
	// earlier one failed or was cooling down (M-328: fallback
	// automático con aviso, nunca silencioso). Empty when the
	// primary answered. Reset at the start of every AskMessages.
	LastFallback string
	// LastReasoning holds the reasoning the model returned on the
	// last successful call (reasoning_content / reasoning field, or
	// a <think> block lifted out of the content), kept separate
	// from the answer so the agent can show the owner Chase's
	// thoughts without mixing them into the reply. Reset at the
	// start of every AskMessages; empty when the provider sends
	// no reasoning or a local tool answered instead.
	LastReasoning string
	// LastCostUSD accumulates provider-reported money cost
	// (OpenRouter usage.cost) over every attempt of the last
	// AskMessages/AskAux, failed ones included (A5). Zero when the
	// provider reported no cost. LastAttempts counts billed tries.
	LastCostUSD  float64
	LastAttempts int
	// LastError/LastErrorAt: último fallo real de un endpoint
	// (modelo + causa corta, sin clave), para /status probado.
	// Sobrevive a que el respaldo responda: es historia, no estado.
	LastError   string
	LastErrorAt time.Time

	// Injectable for tests (zero = production defaults): Now and
	// Sleep let tests exercise backoff/breaker without waiting,
	// BackoffBase is the first pause between fallback attempts
	// (doubled per attempt, capped), BreakerTTL is how long an
	// endpoint that failed retryably is skipped.
	Now         func() time.Time
	Sleep       func(time.Duration)
	BackoffBase time.Duration
	BreakerTTL  time.Duration

	// EnsureLocal, when set, starts the managed local engine(s)
	// on first real model use (0.38 lazy engine: a resident
	// daemon/scheduler that never talks to the model must not
	// keep llama-server resident). It runs before the attempt
	// chain is built and may publish the engine endpoint via
	// SetBaseURL/AddOfflineFallback. Nil = nothing to start.
	EnsureLocal func()
	// configMu is the single owner lock for the live
	// configuration (Provider, BaseURL, APIKey, Cheap, Strong,
	// Fallbacks, HTTP, EnsureLocal): one Client is shared by the
	// filita, the swarm, paralelo tools and every channel, and
	// /provider, /model or the lazy local engine can republish it
	// mid-turn (Frente A, 2026-12-21). Outside this package read
	// it only via Snapshot and write it only via the setters
	// (SetDaily/SetStrong/ApplyProvider/ApplyLocalEngine/
	// SetBaseURL/AddOfflineFallback/SetEnsureLocal); direct field
	// access outside construction races. Last* has its own
	// lastMu below; breaker/catalog/balance caches use mu.
	configMu sync.RWMutex

	mu sync.Mutex
	// lastMu guards the Last* fields above: one Client is shared
	// by the swarm, the filita and every channel, so concurrent
	// calls write them while other turns read them for the
	// ledger/status. Outside this package, read them only via
	// LastSnapshot; direct field access races (CI v0.21).
	lastMu       sync.RWMutex
	breaker      map[string]time.Time // endpoint key -> skip until
	catalogCache []ModelInfo
	catalogAt    time.Time
	balCache     balanceCache // 60s live-balance cache for status
}

// LastState is a consistent snapshot of the Last* fields.
type LastState struct {
	Used      string
	Fallback  string
	Reasoning string
	CostUSD   float64
	Attempts  int
	Error     string
	ErrorAt   time.Time
}

// LastSnapshot reads the Last* fields under their lock; it is
// the only race-free way to read them from outside the package
// while other turns may be calling the model concurrently.
func (c *Client) LastSnapshot() LastState {
	c.lastMu.RLock()
	defer c.lastMu.RUnlock()
	return LastState{Used: c.LastUsed, Fallback: c.LastFallback,
		Reasoning: c.LastReasoning, CostUSD: c.LastCostUSD,
		Attempts: c.LastAttempts, Error: c.LastError, ErrorAt: c.LastErrorAt}
}

func (c *Client) resetLast() {
	c.lastMu.Lock()
	defer c.lastMu.Unlock()
	c.LastReasoning, c.LastFallback = "", ""
	c.LastCostUSD, c.LastAttempts = 0, 0
}

func (c *Client) setLastError(msg string) {
	c.lastMu.Lock()
	defer c.lastMu.Unlock()
	c.LastError, c.LastErrorAt = msg, c.now()
}

func (c *Client) setLastAttempts(n int) {
	c.lastMu.Lock()
	defer c.lastMu.Unlock()
	c.LastAttempts = n
}

func (c *Client) setLastUsed(used string) {
	c.lastMu.Lock()
	defer c.lastMu.Unlock()
	c.LastUsed = used
}

func (c *Client) setLastUsedFallback(used, fallback string) {
	c.lastMu.Lock()
	defer c.lastMu.Unlock()
	c.LastUsed, c.LastFallback = used, fallback
}

func (c *Client) clearLastUsedFallback() { c.setLastUsedFallback("", "") }

func (c *Client) addLastCost(cost float64) {
	c.lastMu.Lock()
	defer c.lastMu.Unlock()
	c.LastCostUSD += cost
}

func (c *Client) appendLastReasoning(reasoning string) {
	c.lastMu.Lock()
	defer c.lastMu.Unlock()
	if c.LastReasoning != "" {
		c.LastReasoning += "\n"
	}
	c.LastReasoning += reasoning
}

func (c *Client) resetLastAux() {
	c.lastMu.Lock()
	defer c.lastMu.Unlock()
	c.LastCostUSD, c.LastAttempts = 0, 1
}

func (c *Client) now() time.Time {
	if c.Now != nil {
		return c.Now()
	}
	return time.Now()
}

func (c *Client) sleep(d time.Duration) {
	if d <= 0 {
		return
	}
	if c.Sleep != nil {
		c.Sleep(d)
		return
	}
	time.Sleep(d)
}

func endpointKey(ep Endpoint) string { return ep.BaseURL + "|" + ep.Model }

// breakerOpen reports whether ep is in its post-failure cooldown.
func (c *Client) breakerOpen(ep Endpoint) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	until, ok := c.breaker[endpointKey(ep)]
	return ok && c.now().Before(until)
}

// tripBreaker parks ep for BreakerTTL (default 60s). Only retryable
// failures trip it: a 400 is the request's fault, not the endpoint's,
// and must neither burn the chain nor sideline a healthy endpoint.
func (c *Client) tripBreaker(ep Endpoint) {
	ttl := c.BreakerTTL
	if ttl == 0 {
		ttl = DefaultBreakerTTL
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.breaker == nil {
		c.breaker = map[string]time.Time{}
	}
	c.breaker[endpointKey(ep)] = c.now().Add(ttl)
}

func (c *Client) clearBreaker(ep Endpoint) {
	c.mu.Lock()
	defer c.mu.Unlock()
	delete(c.breaker, endpointKey(ep))
}

// backoffFor is the short pause before fallback attempt n (n>=1):
// base, 2*base, 4*base... capped, so a 5-endpoint chain adds at
// most ~1.5s of waiting in total.
func (c *Client) backoffFor(n int) time.Duration {
	base := c.BackoffBase
	if base == 0 {
		base = DefaultBackoffBase
	}
	d := base << (n - 1)
	if d > maxBackoff || d <= 0 {
		d = maxBackoff
	}
	return d
}

// ParseFallbacks parses CHASE_FALLBACKS: entries separated by ";" or
// newlines, each "baseURL|model|apiKey". Invalid entries are skipped,
// never fatal: a typo in a fallback must not kill the primary.
func ParseFallbacks(v string) []Endpoint {
	var out []Endpoint
	for _, entry := range strings.FieldsFunc(v, func(r rune) bool { return r == ';' || r == '\n' }) {
		parts := strings.Split(strings.TrimSpace(entry), "|")
		if len(parts) != 3 {
			continue
		}
		base := strings.TrimRight(strings.TrimSpace(parts[0]), "/")
		model := strings.TrimSpace(parts[1])
		key := strings.TrimSpace(parts[2])
		if base == "" || model == "" || key == "" {
			continue
		}
		out = append(out, Endpoint{BaseURL: base, Model: model, APIKey: key})
	}
	return out
}

// Optional Google Gemini: the official OpenAI-compatible endpoint
// of the Gemini API, usable on its free tier, but ONLY when the
// owner explicitly sets GEMINI_API_KEY — it is a configurable
// option, never a default (OpenRouter is the default primary). One key,
// one account: no key/account rotation and no quota evasion — a
// free-tier 429 is a retryable failure like any other, so it trips
// the endpoint's circuit breaker and the chain moves on (or waits
// out the cooldown).
const (
	GeminiBase         = "https://generativelanguage.googleapis.com/v1beta/openai"
	GeminiDefaultModel = "gemini-3.1-flash-lite" // free-tier model; CHASE_GEMINI_MODEL overrides
)

// GeminiEndpoint builds the optional Gemini endpoint, only from an
// explicitly configured GEMINI_API_KEY. ok=false otherwise.
func GeminiEndpoint() (ep Endpoint, ok bool) {
	key := os.Getenv("GEMINI_API_KEY")
	if key == "" {
		return Endpoint{}, false
	}
	return Endpoint{
		BaseURL: GeminiBase,
		Model:   getenv("CHASE_GEMINI_MODEL", GeminiDefaultModel),
		APIKey:  key,
	}, true
}

// FromEnv reads the configuration from the environment only.
// Missing key everywhere = deterministic-only mode.
//
// Gemini wiring: with only a Gemini key, Gemini is the primary;
// with a primary key too, Gemini joins automatically as the first
// fallback (right after the primary, before same-API fallback
// models and CHASE_FALLBACKS). attempts() dedupes, so also listing
// it by hand in CHASE_FALLBACKS is harmless.
func FromEnv() *Client {
	baseOverride := os.Getenv("CHASE_API_BASE")
	if baseOverride == "" {
		baseOverride = os.Getenv("CHASE_BASE_URL")
	}
	preset, hasPreset := ProviderByID(os.Getenv("CHASE_PROVIDER"))
	if !hasPreset {
		// No explicit provider: OpenRouter is the suggested
		// preset. A provider-specific key the owner already set
		// wins (OpenRouter first in the list), a base override
		// identifies its own provider, and a legacy existing
		// key alone keeps working silently (never listed or
		// recommended; see providers.go). A generic key alone
		// goes to the suggested preset, never to a legacy host.
		preset, _ = ProviderByID("openrouter")
		if baseOverride != "" {
			if inferred, ok := ProviderForBase(baseOverride); ok {
				preset = inferred
			} else {
				preset, _ = ProviderByID("custom")
			}
		} else if os.Getenv("CHASE_API_KEY") == "" {
			found := false
			for _, cand := range ProviderPresets {
				if cand.ID == "google" || cand.ID == "custom" {
					continue
				}
				if cand.KeyEnv != "" && os.Getenv(cand.KeyEnv) != "" {
					preset = cand
					found = true
					break
				}
			}
			if !found && os.Getenv(legacyKeyEnv) != "" {
				preset = legacyProvider
			}
		}
	}
	key := ""
	if preset.KeyEnv != "" {
		key = os.Getenv(preset.KeyEnv)
	}
	if key == "" {
		// The generic key is the owner's explicit key for the
		// configured base. A legacy key is read only through
		// the legacy preset above, so it is never silently
		// sent to a different host.
		key = os.Getenv("CHASE_API_KEY")
	}
	gemini, hasGemini := GeminiEndpoint()
	base := preset.BaseURL
	if base == "" {
		// Custom with no base yet: fall back to the suggested
		// preset's base instead of any legacy host.
		base = "https://openrouter.ai/api/v1"
	}
	if baseOverride != "" {
		base = baseOverride
	}
	cheap := os.Getenv("CHASE_MODEL_CHEAP")
	if cheap == "" {
		cheap = os.Getenv("CHASE_MODEL")
	}
	if cheap == "" {
		cheap = preset.DefaultCheap
	}
	if cheap == "" {
		cheap = "openrouter/auto"
	}
	c := &Client{
		Provider: preset.ID,
		BaseURL:  strings.TrimRight(base, "/"),
		APIKey:   key,
		Cheap:    cheap,
		Strong:   os.Getenv("CHASE_MODEL_STRONG"),
		HTTP:     httpx.Client(60 * time.Second),
	}
	if c.Strong == "" {
		c.Strong = preset.DefaultStrong
	}
	// If the base was overridden to a known host, identity/headers
	// follow the real host; explicit provider still wins for the
	// 9Router/OmniRoute same-port ambiguity.
	if os.Getenv("CHASE_PROVIDER") == "" {
		if inferred, ok := ProviderForBase(c.BaseURL); ok {
			c.Provider = inferred.ID
		}
	}
	switch {
	case preset.ID != "google" && key == "" && !preset.Local && hasGemini && os.Getenv("CHASE_PROVIDER") == "":
		// Gemini-only: it is the primary, with its own model name
		// (CHASE_MODEL_CHEAP names a model on the primary API,
		// which does not exist here).
		c.Provider = "google"
		c.BaseURL, c.APIKey, c.Cheap = gemini.BaseURL, gemini.APIKey, gemini.Model
	case preset.ID != "google" && key != "" && hasGemini:
		c.Fallbacks = append(c.Fallbacks, gemini)
	}
	if c.Strong == "" && key != "" && c.BaseURL == legacyBaseURL {
		// Frontier tier probed clean 2026-12-15; used sparingly,
		// only when the strong tier is explicitly requested.
		c.Strong = "gpt-6.3-astra"
	}
	fallbackModels, fallbackSet := os.LookupEnv("CHASE_FALLBACK_MODELS")
	if !fallbackSet && key != "" && c.BaseURL == legacyBaseURL {
		fallbackModels = strings.Join(legacyFallbackModels, ",")
	}
	for _, m := range strings.Split(fallbackModels, ",") {
		if m = strings.TrimSpace(m); m != "" && m != "none" && m != "off" && (c.APIKey != "" || isLoopbackBase(c.BaseURL)) {
			c.Fallbacks = append(c.Fallbacks, Endpoint{BaseURL: c.BaseURL, Model: m, APIKey: c.APIKey})
		}
	}
	c.Fallbacks = append(c.Fallbacks, ParseFallbacks(os.Getenv("CHASE_FALLBACKS"))...)
	// Hybrid local+API from env (M-627): CHASE_HYBRID=local-api
	// with the paid API base/model persisted at install time and
	// its key still in CHASE_API_KEY. The local model stays the
	// daily primary; the API becomes strong tier + first
	// fallback. Without base, model or key it stays off and
	// status says so instead of faking a hybrid.
	if os.Getenv("CHASE_HYBRID") == "local-api" {
		hb := strings.TrimRight(os.Getenv("CHASE_HYBRID_API_BASE"), "/")
		hm := os.Getenv("CHASE_HYBRID_API_MODEL")
		hk := os.Getenv("CHASE_API_KEY")
		if hb != "" && hm != "" && hk != "" && !isLoopbackBase(hb) {
			c.Hybrid = true
			c.StrongBase, c.StrongKey, c.APIModel = hb, hk, hm
			if hs := os.Getenv("CHASE_HYBRID_STRONG"); hs != "" {
				c.Strong = hs
			} else if c.Strong == "" || c.Strong == c.Cheap {
				c.Strong = hm
			}
			c.Fallbacks = append([]Endpoint{{BaseURL: hb, Model: hm, APIKey: hk}}, c.Fallbacks...)
		}
	}
	// M-315 offline reserve: published at startup by the managed
	// engine (dynamic loopback port, never persisted). Always
	// last, after every remote fallback and local gateway
	// (9Router/OmniRoute are local processes but NOT offline).
	if ob, om := os.Getenv("CHASE_OFFLINE_BASE_URL"), os.Getenv("CHASE_OFFLINE_MODEL_ID"); ob != "" && om != "" && ob != c.BaseURL && isLoopbackBase(ob) {
		c.Fallbacks = append(c.Fallbacks, Endpoint{BaseURL: ob, Model: om, Offline: true})
	}
	return c
}

// legacyFallbackModels is the built-in same-API chain used
// only when an existing legacy configuration set no fallback
// models: models probed live on 2026-12-15.
// mimo-v2.6-flash was removed: 403 unavailable in every shape.
// kimi-k3.1-pro was removed 2026-12-15: 11/25 HTTP 503 in the
// head-to-head; accurate when it answers,
// but a fallback must be available. It guarantees Lucas's rule
// "if the current model fails, fall automatically to the next
// cheaper one, and so on" even with zero fallback configuration.
// Owner list (CHASE_FALLBACK_MODELS) always wins; =none disables.
var legacyFallbackModels = []string{
	"deepseek-v4-flash-0731",
	"deepseek-v4.1-flash",
}

func getenv(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}

func (c *Client) Available() bool {
	if c == nil {
		return false
	}
	c.configMu.RLock()
	defer c.configMu.RUnlock()
	if c.Cheap != "" && (c.APIKey != "" || isLoopbackBase(c.BaseURL)) {
		return true
	}
	return len(c.Fallbacks) > 0
}

// SetBaseURL publishes a lazily started local engine endpoint.
func (c *Client) SetBaseURL(base string) {
	if c == nil || base == "" {
		return
	}
	c.configMu.Lock()
	c.BaseURL = strings.TrimRight(base, "/")
	c.configMu.Unlock()
}

// AddOfflineFallback appends the lazily started offline reserve
// as the last endpoint, once.
func (c *Client) AddOfflineFallback(base, modelID string) {
	if c == nil || base == "" || modelID == "" {
		return
	}
	c.configMu.Lock()
	defer c.configMu.Unlock()
	for _, f := range c.Fallbacks {
		if f.Offline && f.BaseURL == base {
			return
		}
	}
	c.Fallbacks = append(c.Fallbacks, Endpoint{BaseURL: base, Model: modelID, Offline: true})
}

// ConfigSnapshot is one consistent, key-free view of the live
// configuration. It is the only race-free way to read Provider/
// BaseURL/Cheap/Strong from outside this package while other
// turns may be calling the model or the owner switches provider.
type ConfigSnapshot struct {
	Provider  string
	BaseURL   string
	Cheap     string
	Strong    string
	HasKey    bool
	Fallbacks int
	Hybrid    bool
	APIModel  string
}

// Snapshot reads the live configuration under its lock.
func (c *Client) Snapshot() ConfigSnapshot {
	if c == nil {
		return ConfigSnapshot{}
	}
	c.configMu.RLock()
	defer c.configMu.RUnlock()
	return ConfigSnapshot{Provider: c.Provider, BaseURL: c.BaseURL,
		Cheap: c.Cheap, Strong: c.Strong, HasKey: c.APIKey != "" || c.StrongKey != "",
		Fallbacks: len(c.Fallbacks), Hybrid: c.Hybrid, APIModel: c.APIModel}
}

// config is Snapshot plus the key, for inside the package only:
// one locked read so base/key/models can never tear mid-switch.
func (c *Client) config() (provider, base, key, cheap, strong string) {
	if c == nil {
		return "", "", "", "", ""
	}
	c.configMu.RLock()
	defer c.configMu.RUnlock()
	return c.Provider, c.BaseURL, c.APIKey, c.Cheap, c.Strong
}

// ApplyLocalEngine publishes the owner's downloaded local engine
// as the live client in one locked movement (no key, no strong
// tier): the five fields can never be observed half-switched.
func (c *Client) ApplyLocalEngine(provider, base, cheap string) {
	if c == nil {
		return
	}
	c.configMu.Lock()
	defer c.configMu.Unlock()
	c.Provider = provider
	c.BaseURL = strings.TrimRight(base, "/")
	c.APIKey = ""
	c.Cheap = cheap
	c.Strong = ""
	c.Hybrid, c.StrongBase, c.StrongKey, c.APIModel = false, "", "", ""
}

// ApplyHybridLocalEngine publishes the downloaded local model as
// daily primary WITHOUT wiping the owner's paid API (M-627): the
// API endpoint becomes strong tier and first fallback, so daily
// work runs local at 0 cost, hard work can ask for the strong API
// model, and a local failure falls through to the API measured in
// the ledger. One locked movement, like ApplyLocalEngine.
func (c *Client) ApplyHybridLocalEngine(provider, base, cheap, apiBase, apiKey, apiModel, strong string) {
	if c == nil {
		return
	}
	c.configMu.Lock()
	defer c.configMu.Unlock()
	c.Provider = provider
	c.BaseURL = strings.TrimRight(base, "/")
	c.APIKey = ""
	c.Cheap = cheap
	c.Hybrid = apiBase != "" && apiKey != "" && apiModel != "" && !isLoopbackBase(apiBase)
	if c.Hybrid {
		c.StrongBase = strings.TrimRight(apiBase, "/")
		c.StrongKey = apiKey
		c.APIModel = apiModel
		c.Strong = strong
		if c.Strong == "" {
			c.Strong = apiModel
		}
		ep := Endpoint{BaseURL: c.StrongBase, Model: apiModel, APIKey: apiKey}
		rest := c.Fallbacks[:0]
		for _, f := range c.Fallbacks {
			if f.BaseURL == ep.BaseURL && f.Model == ep.Model {
				continue
			}
			rest = append(rest, f)
		}
		c.Fallbacks = append([]Endpoint{ep}, rest...)
	} else {
		c.Strong, c.StrongBase, c.StrongKey, c.APIModel = "", "", "", ""
	}
}

// SetEnsureLocal wires the lazy local-engine starter under the
// owner lock; ensureLocal reads it the same way.
func (c *Client) SetEnsureLocal(fn func()) {
	if c == nil {
		return
	}
	c.configMu.Lock()
	c.EnsureLocal = fn
	c.configMu.Unlock()
}

func (c *Client) ensureLocal() func() {
	if c == nil {
		return nil
	}
	c.configMu.RLock()
	defer c.configMu.RUnlock()
	return c.EnsureLocal
}

// httpClient reads the shared HTTP client under the owner lock.
// It is set at construction and never mutated afterwards; the
// lock keeps that guarantee honest against a late republish.
func (c *Client) httpClient() *http.Client {
	if c == nil {
		return nil
	}
	c.configMu.RLock()
	defer c.configMu.RUnlock()
	return c.HTTP
}

// ChainNames lists primary + fallback models for status/identity,
// without keys: "glm-5.3-flash → modelo-b → otro@api.example.com".
func (c *Client) ChainNames() []string {
	if c == nil {
		return nil
	}
	c.configMu.RLock()
	cheap, baseURL, fallbacks := c.Cheap, c.BaseURL, append([]Endpoint(nil), c.Fallbacks...)
	c.configMu.RUnlock()
	var out []string
	if cheap != "" {
		out = append(out, cheap)
	}
	for _, f := range fallbacks {
		name := f.Model
		if f.BaseURL != baseURL && !IsLegacyBase(f.BaseURL) {
			host := strings.TrimPrefix(strings.TrimPrefix(f.BaseURL, "https://"), "http://")
			if i := strings.Index(host, "/"); i >= 0 {
				host = host[:i]
			}
			name += "@" + host
		}
		out = append(out, name)
	}
	return out
}

// Message is one chat turn. Chase always separates the trusted
// system instructions from the user turn, and untrusted web/PDF/
// memory content travels fenced inside the user turn as data —
// never merged into system, never as its own instruction turn.
type Message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type chatReq struct {
	Model               string    `json:"model"`
	MaxTokens           int       `json:"max_tokens,omitempty"`
	MaxCompletionTokens int       `json:"max_completion_tokens,omitempty"`
	ReasoningEffort     string    `json:"reasoning_effort,omitempty"`
	Messages            []Message `json:"messages"`
	// OpenRouter-only routing/accounting (C2/A5): provider.sort
	// orders candidate providers by price so the auto router stays
	// in the cheap tier, and usage.include makes the response carry
	// usage.cost. Omitted for every other host.
	Provider *providerPrefs `json:"provider,omitempty"`
	Usage    *usagePrefs    `json:"usage,omitempty"`
	Tools    []ToolDef      `json:"tools,omitempty"`
}

type providerPrefs struct {
	Sort string `json:"sort,omitempty"`
}

type usagePrefs struct {
	Include bool `json:"include"`
}

// isOpenRouterBase reports whether ep talks to OpenRouter, the one
// host that understands provider.sort / usage.include.
func isOpenRouterBase(base string) bool {
	return strings.Contains(strings.ToLower(base), "openrouter.ai")
}

// isAutoModel reports router-auto model ids whose concrete model
// (and price) the provider picks per request.
func isAutoModel(model string) bool {
	m := strings.ToLower(strings.TrimSpace(model))
	return m == "auto" || strings.HasSuffix(m, "/auto")
}

type chatResp struct {
	Choices []struct {
		Message struct {
			Content string `json:"content"`
			// Providers name the reasoning channel differently:
			// DeepSeek/llama.cpp reasoning_content, OpenRouter
			// reasoning. Either may be absent.
			ReasoningContent string           `json:"reasoning_content"`
			Reasoning        string           `json:"reasoning"`
			ToolCalls        []nativeToolCall `json:"tool_calls"`
		} `json:"message"`
		FinishReason string `json:"finish_reason"`
	} `json:"choices"`
	Usage struct {
		PromptTokens     int     `json:"prompt_tokens"`
		CompletionTokens int     `json:"completion_tokens"`
		Cost             float64 `json:"cost"` // OpenRouter reported USD (A5)
	} `json:"usage"`
}

type statusError struct {
	code int
	body string
}

func (e *statusError) Error() string {
	if contentPolicyBody(e.body) {
		return fmt.Sprintf("el proveedor/modelo elegido rechazó por su política de contenido (HTTP %d: %s); no es un filtro de Chase: prueba otro modelo con /model", e.code, e.body)
	}
	return fmt.Sprintf("model API %d: %s", e.code, e.body)
}

// retryable: worth trying the next endpoint in the chain. A 400
// (bad request) would fail everywhere, so it does not burn the chain.
// truncatedError: the model hit the output cap (finish_reason
// "length") or returned empty/filtered content. That is a failure
// of THIS model on THIS prompt, not an answer: retryable, so the
// chain falls to the next cheaper model instead of delivering a
// cut-off or blank reply. It does not trip the circuit breaker —
// truncation depends on the prompt, the endpoint may be healthy
// for the next message.
type truncatedError struct{ reason string }

func (e *truncatedError) Error() string {
	// A provider content filter is declared as exactly that —
	// the chosen provider/model's own decision, never disguised
	// as a technical cut and never as a Chase filter (Chase adds
	// no content/topic filters of its own).
	if e.reason == "content_filter" {
		return "el proveedor/modelo elegido filtró la respuesta (finish_reason=content_filter); no es un filtro de Chase: prueba otro modelo con /model"
	}
	return "respuesta truncada/vacía del modelo (finish_reason=" + e.reason + ")"
}

// contentPolicyBody reports whether a provider error body is a
// content-policy refusal (some APIs answer 400 instead of
// finish_reason=content_filter). That is that provider's decision
// on that model, not a malformed request: the chain may try the
// next model instead of stopping, and the final error declares it.
func contentPolicyBody(body string) bool {
	low := strings.ToLower(body)
	for _, marker := range []string{"content_policy", "content policy", "content_filter", "content filter", "moderation", "policy_violation", "safety filter"} {
		if strings.Contains(low, marker) {
			return true
		}
	}
	return false
}

func retryable(err error) bool {
	if _, ok := err.(*truncatedError); ok {
		return true
	}
	se, ok := err.(*statusError)
	if !ok {
		return true // network/DNS/timeout: next API may work
	}
	if se.code == 400 && contentPolicyBody(se.body) {
		return true // provider content policy: next model may answer
	}
	switch {
	case se.code == 401 || se.code == 403 || se.code == 404 ||
		se.code == 408 || se.code == 409 || se.code == 425 || se.code == 429:
		return true
	case se.code >= 500:
		return true
	}
	return false
}

func (c *Client) attempts(strong bool) []Endpoint {
	var out []Endpoint
	seen := map[string]bool{}
	add := func(e Endpoint) {
		k := e.BaseURL + "|" + e.Model
		if e.BaseURL == "" || e.Model == "" || (e.APIKey == "" && !isLoopbackBase(e.BaseURL)) || seen[k] {
			return
		}
		seen[k] = true
		out = append(out, e)
	}
	c.configMu.RLock()
	baseURL, apiKey := c.BaseURL, c.APIKey
	cheap, strongName := c.Cheap, c.Strong
	hybrid, strongBase, strongKey := c.Hybrid, c.StrongBase, c.StrongKey
	fallbacks := append([]Endpoint(nil), c.Fallbacks...)
	c.configMu.RUnlock()
	if hybrid && strong && strongName != "" && strongBase != "" {
		// Hybrid strong tier lives on the paid API, not on the
		// local engine: asking for strong must not send the API
		// model name to llama.cpp (M-627).
		add(Endpoint{BaseURL: strongBase, Model: strongName, APIKey: strongKey})
		add(Endpoint{BaseURL: baseURL, Model: cheap, APIKey: apiKey})
	} else {
		name := cheap
		if strong && strongName != "" {
			name = strongName
		}
		add(Endpoint{BaseURL: baseURL, Model: name, APIKey: apiKey})
		if strong && cheap != "" {
			add(Endpoint{BaseURL: baseURL, Model: cheap, APIKey: apiKey})
		}
	}
	for _, f := range fallbacks {
		add(f)
	}
	// Hard cap: fallback must not become a token bonfire. The
	// offline reserve survives it (max 4 remote + reserve), or a
	// long dead chain in the field would eat the budget before
	// ever reaching the local model (M-315).
	var remote, reserve []Endpoint
	for _, e := range out {
		if e.Offline {
			reserve = append(reserve, e)
		} else {
			remote = append(remote, e)
		}
	}
	if len(reserve) > 0 {
		if len(remote) > 4 {
			remote = remote[:4]
		}
		return append(c.chemotaxisOrder(remote), reserve[:1]...)
	}
	if len(out) > 5 {
		out = out[:5]
	}
	return c.chemotaxisOrder(out)
}

// chemotaxisOrder ranks the remote chain by measured gradient
// (bacterial design, M-258): configured position is the attractant
// (earlier = cheaper/preferred by the owner's own chain design),
// an endpoint in circuit-breaker cooldown is a strong repellent,
// so healthy endpoints climb first and a cooling one sinks to the
// end instead of being paid latency on every message. The offline
// reserve never enters here: attempts() pins it last (M-315).
// Deterministic, 0 tokens; with no cooldowns the configured order
// is preserved exactly.
func (c *Client) chemotaxisOrder(eps []Endpoint) []Endpoint {
	if len(eps) < 2 {
		return eps
	}
	gradients := make([]microbe.Gradient, len(eps))
	byKey := make(map[string]Endpoint, len(eps))
	for i, ep := range eps {
		key := endpointKey(ep)
		byKey[key] = ep
		cost := 0.0
		if c.breakerOpen(ep) {
			cost = 100 // repellent: retryable failure within BreakerTTL
		}
		gradients[i] = microbe.Gradient{Name: key, Score: float64(len(eps) - i), Cost: cost}
	}
	ranked := microbe.RankGradients(gradients)
	out := make([]Endpoint, 0, len(eps))
	for _, g := range ranked {
		out = append(out, byKey[g.Name])
	}
	return out
}

// Ask sends one packed prompt, walking the fallback chain on
// retryable failures, with a short backoff between attempts.
// Endpoints in circuit-breaker cooldown (retryable failure within
// BreakerTTL, default 60s) are skipped without a request, so a
// rate-limited free tier is respected, not hammered. A 400 stops
// the walk at once: the request itself is bad and would fail (and
// bill) everywhere. maxOutput is a hard cap, not a hint.
// Ask is the legacy single-prompt form (all user role). New code
// uses AskMessages so system instructions stay separate from
// fenced untrusted data in the user turn.
func (c *Client) Ask(prompt string, strong bool, maxOutput int) (string, int, int, error) {
	return c.AskMessages("", prompt, strong, maxOutput)
}

// AskContext es Ask con cancelación: al vencer el plazo del turno
// o cerrar la aplicación, el socket se corta y el proveedor no
// sigue generando (ni cobrando) una respuesta ya descartada.
func (c *Client) AskContext(ctx context.Context, prompt string, strong bool, maxOutput int) (string, int, int, error) {
	return c.AskMessagesContext(ctx, "", prompt, strong, maxOutput)
}

// AskMessages sends system (trusted instructions) and user
// (question + fenced untrusted data) as separate roles, walking
// the fallback chain cheapest-next on every retryable failure:
// network, auth, rate limit, 5xx, model not found, truncation
// (finish_reason=length), empty or filtered content.
//
// inTok/outTok accumulate the provider-reported usage of EVERY
// attempt, including failed and truncated ones: a truncated
// attempt was billed exactly like a successful one, and the
// ledger must record real spend, not just the winning attempt.
// Callers record the totals even when err != nil.
func (c *Client) AskMessages(system, user string, strong bool, maxOutput int) (answer string, inTok, outTok int, err error) {
	return c.AskMessagesContext(context.Background(), system, user, strong, maxOutput)
}

// AskMessagesContext es AskMessages con cancelación propagada
// hasta la petición HTTP. La cadena sigue secuencial: jamás dos
// llamadas a modelos en paralelo por impaciencia (límite duro de
// gasto); cancelar solo corta la única llamada en vuelo.
func (c *Client) AskMessagesContext(ctx context.Context, system, user string, strong bool, maxOutput int) (answer string, inTok, outTok int, err error) {
	effort := "low"
	if strong {
		effort = "medium"
	}
	return c.askMessagesEffort(ctx, system, user, strong, maxOutput, effort)
}

// firma400 normaliza el cuerpo de un 400 para detectar el mismo
// rechazo en dos endpoints distintos: eso ya es la petición, no el
// modelo, y la cadena se detiene sin quemar el catálogo.
func firma400(err error) string {
	se, ok := err.(*statusError)
	if !ok || se.code != 400 {
		return ""
	}
	low := strings.ToLower(se.body)
	var b strings.Builder
	for _, r := range low {
		if r >= '0' && r <= '9' {
			continue
		}
		b.WriteRune(r)
	}
	out := strings.Join(strings.Fields(b.String()), " ")
	if len(out) > 160 {
		out = out[:160]
	}
	return out
}

func es400(err error) bool {
	se, ok := err.(*statusError)
	return ok && se.code == 400 && !contentPolicyBody(se.body)
}

func (c *Client) askMessagesEffort(ctx context.Context, system, user string, strong bool, maxOutput int, effort string) (answer string, inTok, outTok int, err error) {
	user = seguridad.Redactar(user) // ningún secreto pegado viaja a la nube
	if ensure := c.ensureLocal(); ensure != nil {
		ensure() // motor local perezoso: solo si se usa
	}
	c.resetLast()
	// Principal real escogido (diario o fuerte según el turno):
	// el aviso de respaldo lo nombra a él, no al primer intento
	// que el orden de enfriamiento haya puesto delante. Si el
	// principal está en enfriamiento y responde un respaldo sin
	// que el principal haya fallado en este turno, el aviso lo
	// declara igual: nunca se responde con otro modelo en
	// silencio (caso Lucas 2026-12-22).
	_, _, _, cheapName, strongName := c.config()
	principal := cheapName
	if strong && strongName != "" {
		principal = strongName
	}
	attempts := c.attempts(strong)
	if len(attempts) == 0 {
		return "", 0, 0, fmt.Errorf("no model configured")
	}
	var errs []string
	tried := 0
	spentIn, spentOut := 0, 0
	triedKeys := map[string]bool{}
	bad400 := 0
	firmas400 := map[string]bool{}
	solo400 := true
	for pass := 0; pass < 2; pass++ {
		for idx, ep := range attempts {
			if ctx.Err() != nil {
				return "", spentIn, spentOut, ctx.Err()
			}
			triedKeys[endpointKey(ep)] = true
			if c.breakerOpen(ep) {
				errs = append(errs, ep.Model+": circuit breaker abierto (enfriamiento)")
				continue
			}
			if tried > 0 {
				c.sleep(c.backoffFor(tried))
			}
			tried++
			c.setLastAttempts(tried)
			// Presupuesto por intento (Lucas, 2026-12-19): el plazo
			// del turno se reparte para que un endpoint lento no se
			// coma los 90 s y deje al respaldo sin tiempo. El último
			// intento planeado recibe todo lo que queda.
			attemptCtx := ctx
			cancelAttempt := func() {}
			if dl, ok := ctx.Deadline(); ok {
				restante := time.Until(dl)
				if restante <= 0 {
					return "", spentIn, spentOut, context.DeadlineExceeded
				}
				quedan := len(attempts) - idx
				if quedan > 3 {
					quedan = 3
				}
				if quedan > 1 {
					presupuesto := restante / time.Duration(quedan)
					if presupuesto < 10*time.Second {
						presupuesto = 10 * time.Second
					}
					if presupuesto > 40*time.Second {
						presupuesto = 40 * time.Second
					}
					if presupuesto < restante {
						attemptCtx, cancelAttempt = context.WithTimeout(ctx, presupuesto)
					}
				}
			}
			var aIn, aOut int
			answer, aIn, aOut, err = c.askOne(attemptCtx, ep, system, user, maxOutput, effort)
			attemptVencido := attemptCtx.Err() != nil && ctx.Err() == nil
			cancelAttempt()
			spentIn += aIn
			spentOut += aOut
			if err == nil {
				c.clearBreaker(ep)
				host := strings.TrimPrefix(strings.TrimPrefix(ep.BaseURL, "https://"), "http://")
				if i := strings.Index(host, "/"); i >= 0 {
					host = host[:i]
				}
				used := ep.Model
				if !IsLegacyBase(ep.BaseURL) {
					used = ep.Model + "@" + host
				}
				fallback := ""
				if len(errs) > 0 || (principal != "" && ep.Model != principal) {
					causa := "en enfriamiento tras un fallo reciente"
					if len(errs) > 0 {
						causa = cleanFallbackErr(errs[0])
					}
					fallback = "⚠️ Tu API/modelo principal " + principal + " falló (" + causa +
						") y respondí automáticamente con el respaldo " + used +
						", sin perder tu mensaje. Si quieres cambiar de proveedor o modelo, dime «cambia de proveedor» o «cambia de modelo» y te doy opciones numeradas."
				}
				c.setLastUsedFallback(used, fallback)
				return answer, spentIn, spentOut, nil
			}
			if ctx.Err() != nil {
				// Cancelación del dueño/plazo: no se penaliza al
				// proveedor ni se sigue la cadena gastando.
				return "", spentIn, spentOut, ctx.Err()
			}
			errs = append(errs, ep.Model+": "+shortErr(err))
			c.setLastError(ep.Model + ": " + shortErr(err))
			if es400(err) {
				// 400 acotado: puede ser de este modelo (herramientas,
				// contexto, dialecto) y el siguiente sí responder.
				// Máximo tres endpoints, sin circuit breaker y sin
				// abrir el catálogo descubierto si todo fue 400.
				bad400++
				firma := firma400(err)
				if firmas400[firma] || bad400 >= 3 {
					return "", spentIn, spentOut, err
				}
				firmas400[firma] = true
				continue
			}
			solo400 = false
			if !retryable(err) && !attemptVencido {
				return "", spentIn, spentOut, err
			}
			if _, trunc := err.(*truncatedError); !trunc {
				c.tripBreaker(ep)
			}
		}
		if pass == 0 {
			if solo400 && bad400 > 0 {
				break // tres 400: no quemar el catálogo descubierto
			}
			if dl, ok := ctx.Deadline(); ok && time.Until(dl) < 15*time.Second {
				break
			}
			// Configured chain exhausted (or all cooling down):
			// ask the API itself which models this key can use and
			// walk those cheapest-first before giving up. This is
			// the robust fallback: availability from the live
			// catalog, not a hardcoded list that rots.
			attempts = c.discoveredFallbacks(ctx, triedKeys)
			if len(attempts) == 0 {
				break
			}
			continue
		}
	}
	if tried == 0 {
		return "", spentIn, spentOut, fmt.Errorf("model chain en enfriamiento, sin intentos (%s)", strings.Join(errs, "; "))
	}
	if len(attempts) > 1 {
		return "", spentIn, spentOut, fmt.Errorf("model chain exhausted (%s)", strings.Join(errs, "; "))
	}
	return "", spentIn, spentOut, err
}

func shortErr(err error) string {
	s := err.Error()
	if len(s) > 140 {
		s = s[:140] + "…"
	}
	return s
}

func (c *Client) askOne(ctx context.Context, ep Endpoint, system, user string, maxOutput int, effort string) (string, int, int, error) {
	return c.askOneClient(ctx, ep, system, user, maxOutput, effort, nil)
}

// askOneClient es askOne con un cliente HTTP propio para esta
// llamada (nil = el compartido). Lo usa AskAuxContext para que
// el plazo del slot auxiliar mande sobre el techo de 60 s del
// cliente compartido sin mutarlo (es de todos los canales).
func (c *Client) askOneClient(ctx context.Context, ep Endpoint, system, user string, maxOutput int, effort string, httpClient *http.Client) (string, int, int, error) {
	msgs := []Message{}
	if strings.TrimSpace(system) != "" {
		msgs = append(msgs, Message{Role: "system", Content: system})
	}
	msgs = append(msgs, Message{Role: "user", Content: user})
	req := chatReq{Model: ep.Model, MaxTokens: maxOutput, ReasoningEffort: effort, Messages: msgs}
	// Al motor local no van tools nativas: la plantilla las
	// renderiza dentro del prompt sin que planContext las cuente
	// (inflan la ventana tiny y empujan el 400 de contexto) y el
	// contrato JSON en texto ya cubre al modelo pequeño.
	if wantsNativeTools(system) && !isLoopbackBase(ep.BaseURL) {
		req.Tools = NativeToolDefs()
	}
	if isOpenRouterBase(ep.BaseURL) {
		req.Usage = &usagePrefs{Include: true}
		if isAutoModel(ep.Model) {
			// Cheap tier stays cheap (C2): the auto router must
			// order candidate providers by price, not pick blind.
			req.Provider = &providerPrefs{Sort: "price"}
		}
	}
	answer, inTok, outTok, err := c.postChatClient(ctx, ep, req, httpClient)
	// Some models/APIs reject reasoning_effort or max_tokens with a
	// 400 that names the field. That is a dialect mismatch, not a
	// dead endpoint: retry the SAME endpoint once in its dialect
	// before falling to the next model. A generic 400 still stops
	// the chain (bad request would fail and bill everywhere).
	if se, ok := err.(*statusError); ok && se.code == 400 {
		low := strings.ToLower(se.body)
		switch {
		case strings.Contains(low, "reasoning"):
			req.ReasoningEffort = ""
			return c.postChatClient(ctx, ep, req, httpClient)
		case strings.Contains(low, "tool"):
			req.Tools = nil
			return c.postChatClient(ctx, ep, req, httpClient)
		case strings.Contains(low, "max_tokens") || strings.Contains(low, "max_completion_tokens"):
			req.MaxCompletionTokens, req.MaxTokens = req.MaxTokens, 0
			return c.postChatClient(ctx, ep, req, httpClient)
		}
	}
	return answer, inTok, outTok, err
}

func (c *Client) postChat(ctx context.Context, ep Endpoint, req chatReq) (string, int, int, error) {
	return c.postChatClient(ctx, ep, req, nil)
}

func (c *Client) postChatClient(ctx context.Context, ep Endpoint, req chatReq, httpClient *http.Client) (string, int, int, error) {
	body, _ := json.Marshal(req)
	httpReq, err := http.NewRequestWithContext(ctx, "POST", strings.TrimRight(ep.BaseURL, "/")+"/chat/completions", bytes.NewReader(body))
	if err != nil {
		return "", 0, 0, err
	}
	httpReq.Header.Set("Content-Type", "application/json")
	if ep.APIKey != "" {
		httpReq.Header.Set("Authorization", "Bearer "+ep.APIKey)
	}
	for k, v := range headersFor(ep.BaseURL) {
		httpReq.Header.Set(k, v)
	}
	if httpClient == nil {
		httpClient = c.httpClient()
	}
	if httpClient == nil {
		httpClient = httpx.Client(60 * time.Second)
	}
	resp, err := httpClient.Do(httpReq)
	if err != nil {
		return "", 0, 0, err
	}
	defer resp.Body.Close()
	data, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if resp.StatusCode != 200 {
		return "", 0, 0, &statusError{resp.StatusCode, string(data[:min(len(data), 300)])}
	}
	var cr chatResp
	if err := json.Unmarshal(data, &cr); err != nil || len(cr.Choices) == 0 {
		return "", 0, 0, &truncatedError{reason: "empty"}
	}
	if cr.Usage.Cost > 0 {
		c.addLastCost(cr.Usage.Cost)
	}
	content := cr.Choices[0].Message.Content
	if tc := nativeCallsToContract(cr.Choices[0].Message.ToolCalls); tc != "" {
		content = tc
	}
	// Capture the model's reasoning separately from the answer:
	// dedicated field first, then a <think> block some local
	// models inline in the content (lifted out so the answer
	// stays clean and the thoughts can be shown on their own).
	reasoning := strings.TrimSpace(cr.Choices[0].Message.ReasoningContent)
	if reasoning == "" {
		reasoning = strings.TrimSpace(cr.Choices[0].Message.Reasoning)
	}
	if think, rest := extractThink(content); think != "" {
		content = rest
		if reasoning == "" {
			reasoning = think
		}
	}
	if reasoning != "" {
		c.appendLastReasoning(reasoning)
	}
	// Truncation/empty/filtered = retryable failure of this model:
	// the chain falls to the next cheaper model; if none answers,
	// the caller delivers sources/extractive fallback, never a
	// cut-off or blank reply presented as complete.
	switch cr.Choices[0].FinishReason {
	case "length", "content_filter":
		return "", cr.Usage.PromptTokens, cr.Usage.CompletionTokens, &truncatedError{reason: cr.Choices[0].FinishReason}
	}
	if strings.TrimSpace(content) == "" {
		return "", cr.Usage.PromptTokens, cr.Usage.CompletionTokens, &truncatedError{reason: "empty"}
	}
	return content, cr.Usage.PromptTokens, cr.Usage.CompletionTokens, nil
}

// extractThink lifts a leading <think>...</think> block out of
// model content. Returns ("", content) when there is none. An
// unclosed <think> (truncated thinking) is lifted whole so raw
// thinking never leaks into the answer presented as final.
func extractThink(content string) (think, rest string) {
	t := strings.TrimSpace(content)
	low := strings.ToLower(t)
	if !strings.HasPrefix(low, "<think>") {
		return "", content
	}
	if end := strings.Index(low, "</think>"); end >= 0 {
		return strings.TrimSpace(t[len("<think>"):end]),
			strings.TrimSpace(t[end+len("</think>"):])
	}
	return strings.TrimSpace(t[len("<think>"):]), ""
}

// cleanFallbackErr keeps model + HTTP code, drops raw provider
// bodies/reference codes from the user-facing notice.
func cleanFallbackErr(s string) string {
	if i := strings.Index(s, ": model API "); i >= 0 {
		rest := s[i+len(": model API "):]
		code := rest
		if j := strings.IndexAny(rest, ": "); j >= 0 {
			code = rest[:j]
		}
		return s[:i] + ": HTTP " + code
	}
	if len(s) > 80 {
		return s[:80] + "…"
	}
	return s
}
