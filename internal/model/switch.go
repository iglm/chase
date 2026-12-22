package model

// Cambio fácil de proveedor/modelo en vivo (M-328, corrección de
// Lucas 2026-12-16: la API falló muchísimo y no había manera
// visible de cambiarla). Reglas de seguridad intactas:
//   - Una clave solo se usa con su propio proveedor: al cambiar,
//     la clave sale de la variable de ESE proveedor
//     (OPENROUTER_API_KEY, GROQ_API_KEY, ...), nunca se arrastra
//     la clave anterior a otro host.
//   - Nunca se pide ni se muestra una clave: solo el NOMBRE de
//     la variable donde vive.
//   - El proveedor de compatibilidad silenciosa nunca se lista
//     ni se recomienda; si es el actual, se muestra genérico.
//   - Cambiar no reinicia: el cliente vivo cambia base, clave y
//     modelos por defecto del preset; persistir en chase.env es
//     trabajo de quien llama (envfile.Set).

import (
	"context"
	"fmt"
	"os"
	"strings"
	"time"
)

// ProviderOption is one switchable provider with its live state.
type ProviderOption struct {
	Preset     ProviderPreset
	Current    bool
	Configured bool // key present in its env var, or local runtime
}

// KeyEnvName is the variable where this provider's key lives
// (name only, never the value).
func (o ProviderOption) KeyEnvName() string { return o.Preset.KeyEnv }

// ProviderOptions lists every public preset with whether it is
// ready to use right now (its key variable is set, or it is a
// local runtime) and which one is active.
func (c *Client) ProviderOptions() []ProviderOption {
	snap := c.Snapshot()
	out := make([]ProviderOption, 0, len(ProviderPresets))
	for _, p := range ProviderPresets {
		configured := p.Local || (p.KeyEnv != "" && os.Getenv(p.KeyEnv) != "")
		if c != nil && p.ID == snap.Provider && snap.HasKey {
			configured = true
		}
		out = append(out, ProviderOption{
			Preset:     p,
			Current:    c != nil && p.ID == snap.Provider,
			Configured: configured,
		})
	}
	return out
}

// CurrentProviderName is the active provider's display name,
// generic for the silent-compatibility provider.
func (c *Client) CurrentProviderName() string {
	if c == nil {
		return "sin proveedor"
	}
	snap := c.Snapshot()
	if p, ok := ProviderByID(snap.Provider); ok {
		return p.Name
	}
	return ProviderName(snap.BaseURL)
}

// ApplyProvider switches the live client to preset p. It only
// succeeds when p is ready: a local runtime, or its own key
// variable set in the environment. On failure nothing changes
// and the returned string names the missing variable (never a
// key value). Daily/strong models become the preset defaults;
// the fallback chain and breaker reset so a dead previous
// provider cannot poison the new one.
func (c *Client) ApplyProvider(p ProviderPreset) (string, bool) {
	if c == nil {
		return "no hay cliente de modelo", false
	}
	if p.ID == "custom" && p.BaseURL == "" {
		return "el proveedor personalizado necesita su base en CHASE_API_BASE (chase setup); no lo cambio a ciegas", false
	}
	key := ""
	if p.KeyEnv != "" {
		key = os.Getenv(p.KeyEnv)
	}
	// One locked movement: concurrent turns read either the whole
	// old configuration or the whole new one, never a tear.
	c.configMu.Lock()
	defer c.configMu.Unlock()
	if key == "" && p.ID == c.Provider {
		key = c.APIKey // re-applying the current provider keeps its key
	}
	if key == "" && !p.Local {
		return fmt.Sprintf("falta la clave de %s: ponla en la variable %s de tu chase.env (o corre «chase setup»); nunca me la pegues en el chat", p.Name, p.KeyEnv), false
	}
	oldBase := c.BaseURL
	c.Provider = p.ID
	if p.BaseURL != "" {
		c.BaseURL = strings.TrimRight(p.BaseURL, "/")
	}
	c.APIKey = key
	if p.DefaultCheap != "" {
		c.Cheap = p.DefaultCheap
	}
	c.Strong = p.DefaultStrong
	// Fresh chain for the new provider: same-API fallback models
	// of the old provider do not exist here. Explicit
	// CHASE_FALLBACKS endpoints and the offline reserve survive.
	var kept []Endpoint
	for _, f := range c.Fallbacks {
		if f.Offline || (f.BaseURL != "" && !sameHost(f.BaseURL, oldBase)) {
			kept = append(kept, f)
		}
	}
	// Gemini auto-fallback re-joins when configured and not primary.
	if p.ID != "google" {
		if gem, ok := GeminiEndpoint(); ok {
			kept = append([]Endpoint{gem}, kept...)
		}
	}
	c.Fallbacks = kept
	c.mu.Lock()
	c.breaker = map[string]time.Time{}
	c.mu.Unlock()
	c.clearLastUsedFallback()
	return "", true
}

func sameHost(a, b string) bool {
	trim := func(s string) string {
		s = strings.TrimPrefix(strings.TrimPrefix(s, "https://"), "http://")
		if i := strings.Index(s, "/"); i >= 0 {
			s = s[:i]
		}
		return strings.ToLower(s)
	}
	return trim(a) == trim(b)
}

// TestConnection probes the active provider's catalog
// (GET /models, 0 model tokens) and reports how many models it
// offers. It never sends a chat completion.
func (c *Client) TestConnection(ctx context.Context) (int, error) {
	_, base, key, _, _ := c.config()
	if c == nil || base == "" {
		return 0, fmt.Errorf("no hay proveedor activo")
	}
	ctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	models, err := ListCatalog(ctx, base, key, c.httpClient())
	if err != nil {
		return 0, err
	}
	return len(models), nil
}
