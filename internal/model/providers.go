package model

import (
	"net/url"
	"os"
	"strings"
)

// ProviderPreset is one entry in Chase's provider dropdown.
//
// The list is deliberately practical, not infinite: routers and
// OpenAI-compatible APIs a personal-agent owner is plausibly going
// to choose, plus local runtimes and a custom escape hatch.
// OpenRouter is the recommended preset; official cloud APIs and
// local runtimes follow. Every field is editable after choosing: base
// URL, daily model, strong model and key are owner configuration,
// never hard-coded secrets.
type ProviderPreset struct {
	ID            string
	Name          string
	BaseURL       string
	KeyEnv        string
	DefaultCheap  string
	DefaultStrong string
	Local         bool // key optional (loopback runtime)
	NoteES        string
	NoteEN        string
}

// ProviderPresets is the canonical dropdown order used by
// `chase setup`, the Android settings spinner and the docs.
// Keep Android's parallel list in sync (a test checks the IDs
// appear in MainActivity.java).
var ProviderPresets = []ProviderPreset{
	{
		ID: "openrouter", Name: "OpenRouter (recomendado / recommended)",
		BaseURL: "https://openrouter.ai/api/v1", KeyEnv: "OPENROUTER_API_KEY",
		DefaultCheap: "openrouter/auto",
		NoteES:       "Recomendado: router amplio compatible con OpenAI; elige modelo concreto si quieres precio fijo por tarea.",
		NoteEN:       "Recommended: broad OpenAI-compatible router; pick a concrete model for fixed per-task pricing.",
	},
	{
		ID: "7api", Name: "7API",
		BaseURL: "https://7api.st/v1", KeyEnv: "SEVENAPI_API_KEY",
		DefaultCheap: "glm-5.3-flash", DefaultStrong: "gpt-6.3-astra",
		NoteES: "Preconfigurado: la URL ya viene puesta, solo pega tu clave API.",
		NoteEN: "Preconfigured: the URL is already set, just paste your API key.",
	},
	{
		ID: "9router", Name: "9Router",
		BaseURL: "http://127.0.0.1:20128/v1", KeyEnv: "NINE_ROUTER_API_KEY",
		DefaultCheap: "kr/claude-sonnet-4.5", Local: true,
		NoteES: "Gateway local/self-hosted; debe estar corriendo en tu equipo o servidor y el modelo sale de su /v1/models.",
		NoteEN: "Local/self-hosted gateway; it must be running on your machine or server and the model comes from its /v1/models.",
	},
	{
		ID: "omnirouter", Name: "OmniRouter.app",
		BaseURL: "https://omnirouter.app/api/v1", KeyEnv: "OMNI_API_KEY",
		DefaultCheap: "Flux/claude-opus-5.5",
		NoteES:       "Gateway cloud compatible con OpenAI; no confundir con OmniRoute local.",
		NoteEN:       "Cloud OpenAI-compatible gateway; not the local OmniRoute.",
	},
	{
		ID: "google", Name: "Google Gemini (tier gratis oficial / official free tier)",
		BaseURL: GeminiBase, KeyEnv: "GEMINI_API_KEY",
		DefaultCheap: GeminiDefaultModel,
		NoteES:       "Opción de compatibilidad; respeta límites, sin rotar claves.",
		NoteEN:       "Compatibility option; respect limits, never rotate keys.",
	},
	{
		ID: "openai", Name: "OpenAI",
		BaseURL: "https://api.openai.com/v1", KeyEnv: "OPENAI_API_KEY",
		DefaultCheap: "gpt-4o-mini",
		NoteES:       "API oficial compatible; modelo editable según tu cuenta.",
		NoteEN:       "Official compatible API; model editable per your account.",
	},
	{
		ID: "groq", Name: "Groq",
		BaseURL: "https://api.groq.com/openai/v1", KeyEnv: "GROQ_API_KEY",
		DefaultCheap: "openai/gpt-oss-20b",
		NoteES:       "Inferencia rápida compatible con OpenAI.",
		NoteEN:       "Fast OpenAI-compatible inference.",
	},
	{
		ID: "together", Name: "Together AI",
		BaseURL: "https://api.together.ai/v1", KeyEnv: "TOGETHER_API_KEY",
		DefaultCheap: "openai/gpt-oss-20b",
		NoteES:       "Modelos abiertos alojados, compatibles con OpenAI.",
		NoteEN:       "Hosted open models, OpenAI-compatible.",
	},
	{
		ID: "huggingface", Name: "Hugging Face (Inference Providers)",
		BaseURL: "https://router.huggingface.co/v1", KeyEnv: "HF_TOKEN",
		DefaultCheap: "Qwen/Qwen2.5-7B-Instruct:cheapest",
		NoteES:       "Nube, no local: router de modelos abiertos del Hub con tu token HF (permiso Inference Providers). El Hub también es la biblioteca de donde Chase descarga el modelo local.",
		NoteEN:       "Cloud, not local: router over the Hub's open models with your HF token (Inference Providers permission). The Hub is also the library Chase downloads the local model from.",
	},
	{
		ID: "deepseek", Name: "DeepSeek",
		BaseURL: "https://api.deepseek.com", KeyEnv: "DEEPSEEK_API_KEY",
		DefaultCheap: "deepseek-flash",
		NoteES:       "API oficial compatible con OpenAI.",
		NoteEN:       "Official OpenAI-compatible API.",
	},
	{
		ID: "mistral", Name: "Mistral AI",
		BaseURL: "https://api.mistral.ai/v1", KeyEnv: "MISTRAL_API_KEY",
		DefaultCheap: "mistral-small-latest",
		NoteES:       "API oficial compatible con OpenAI.",
		NoteEN:       "Official OpenAI-compatible API.",
	},
	{
		ID: "xai", Name: "xAI",
		BaseURL: "https://api.x.ai/v1", KeyEnv: "XAI_API_KEY",
		DefaultCheap: "grok-3-mini",
		NoteES:       "API oficial compatible con OpenAI; modelo editable.",
		NoteEN:       "Official OpenAI-compatible API; editable model.",
	},
	{
		ID: "omniroute", Name: "OmniRoute (local/self-hosted)",
		BaseURL: "http://127.0.0.1:20128/v1", KeyEnv: "OMNIROUTE_API_KEY",
		DefaultCheap: "auto", Local: true,
		NoteES: "Gateway local distinto de OmniRouter.app; debe estar corriendo y usa el mismo puerto que 9Router.",
		NoteEN: "Local gateway distinct from OmniRouter.app; it must be running and shares 9Router's default port.",
	},
	{
		ID: "litellm", Name: "LiteLLM Proxy (local/self-hosted)",
		BaseURL: "http://127.0.0.1:4000/v1", KeyEnv: "LITELLM_API_KEY",
		DefaultCheap: "auto", Local: true,
		NoteES: "Proxy propio; el modelo es el alias que definiste en LiteLLM.",
		NoteEN: "Self-hosted proxy; the model is the alias you defined in LiteLLM.",
	},
	{
		ID: "ollama-cloud", Name: "Ollama Cloud",
		BaseURL: "https://ollama.com/v1", KeyEnv: "OLLAMA_API_KEY",
		DefaultCheap: "gpt-oss:20b",
		NoteES:       "Ollama alojado, compatible con OpenAI; modelo editable desde su catálogo.",
		NoteEN:       "Hosted Ollama, OpenAI-compatible; editable model from its catalog.",
	},
	{
		ID: "ollama", Name: "Ollama (local, sin clave / local, no key)",
		BaseURL: "http://127.0.0.1:11434/v1", KeyEnv: "OLLAMA_API_KEY",
		DefaultCheap: "llama3.1", Local: true,
		NoteES: "Modelo en tu propio equipo; 0 costo de API si el hardware alcanza.",
		NoteEN: "Model on your own machine; zero API cost if the hardware suffices.",
	},
	{
		ID: "lmstudio", Name: "LM Studio (local, sin clave / local, no key)",
		BaseURL: "http://127.0.0.1:1234/v1", KeyEnv: "LMSTUDIO_API_KEY",
		DefaultCheap: "local-model", Local: true,
		NoteES: "Servidor local compatible con OpenAI; usa el nombre del modelo cargado.",
		NoteEN: "Local OpenAI-compatible server; use the loaded model's name.",
	},
	{
		ID: "freellm", Name: "FreeLLM (local/self-hosted)",
		BaseURL: "http://127.0.0.1:3001/v1", KeyEnv: "FREELLM_API_KEY",
		DefaultCheap: "auto", Local: true,
		NoteES: "Gateway local que une tiers gratis con tu clave unificada; debe estar corriendo. Si tu FreeLLM usa otro puerto (3000), edita CHASE_API_BASE.",
		NoteEN: "Local gateway joining free tiers behind your unified key; it must be running. If your FreeLLM uses another port (3000), edit CHASE_API_BASE.",
	},
	{
		ID: "freelm", Name: "freelm (local/self-hosted)",
		BaseURL: "http://127.0.0.1:4000/v1", KeyEnv: "FREELM_API_KEY",
		DefaultCheap: "auto", Local: true,
		NoteES: "Router local de tiers gratis (freelm serve); modelo auto o alias suyo. Comparte puerto 4000 con LiteLLM.",
		NoteEN: "Local free-tier router (freelm serve); model auto or one of its aliases. Shares port 4000 with LiteLLM.",
	},
	{
		ID: "llamacpp", Name: "llama.cpp (local, sin clave / local, no key)",
		BaseURL: "http://127.0.0.1:8080/v1", KeyEnv: "LLAMACPP_API_KEY",
		DefaultCheap: "local-model", Local: true,
		NoteES: "llama-server en tu equipo; usa el modelo GGUF cargado, 0 costo de API.",
		NoteEN: "llama-server on your machine; use the loaded GGUF model, zero API cost.",
	},
	{
		ID: "localai", Name: "LocalAI (local/self-hosted)",
		BaseURL: "http://127.0.0.1:8080/v1", KeyEnv: "LOCALAI_API_KEY",
		DefaultCheap: "local-model", Local: true,
		NoteES: "Servidor local compatible con OpenAI; comparte puerto 8080 con llama.cpp.",
		NoteEN: "Local OpenAI-compatible server; shares port 8080 with llama.cpp.",
	},
	{
		ID: "vllm", Name: "vLLM (local/self-hosted)",
		BaseURL: "http://127.0.0.1:8000/v1", KeyEnv: "VLLM_API_KEY",
		DefaultCheap: "local-model", Local: true,
		NoteES: "Motor local/servidor propio; usa el modelo servido por vLLM.",
		NoteEN: "Local/self-hosted engine; use the model vLLM is serving.",
	},
	{
		ID: "jan", Name: "Jan (local, sin clave / local, no key)",
		BaseURL: "http://127.0.0.1:1337/v1", KeyEnv: "JAN_API_KEY",
		DefaultCheap: "local-model", Local: true,
		NoteES: "App local con servidor compatible con OpenAI; usa el modelo cargado.",
		NoteEN: "Local app with an OpenAI-compatible server; use the loaded model.",
	},
	{
		ID: "gpt4all", Name: "GPT4All (local, sin clave / local, no key)",
		BaseURL: "http://127.0.0.1:4891/v1", KeyEnv: "GPT4ALL_API_KEY",
		DefaultCheap: "local-model", Local: true,
		NoteES: "App local; activa su servidor API y usa el modelo cargado.",
		NoteEN: "Local app; enable its API server and use the loaded model.",
	},
	{
		ID: "custom", Name: "Custom — configurar mi propio proveedor / Custom — set up my own provider",
		BaseURL: "", KeyEnv: "CHASE_API_KEY",
		NoteES: "Tú pones la dirección, tu clave oculta y el nombre del modelo, paso a paso con ejemplos.",
		NoteEN: "You enter the address, your hidden key and the model name, step by step with examples.",
	},
}

// Backward compatibility for existing configurations. Lucas
// ordered on 2026-12-18 that 7API appears in the guided setup
// preconfigured (URL set, owner only pastes the key), reversing
// the earlier 2026-12-15 rule that kept it unlisted; the preset
// above is that visible entry and the identifiers below keep old
// configurations resolving to the same endpoint.
const legacyProviderID = "7api"
const legacyBaseURL = "https://7api.st/v1"
const legacyKeyEnv = "SEVENAPI_API_KEY"

var legacyProvider = ProviderPreset{
	ID:      legacyProviderID,
	Name:    "7API",
	BaseURL: legacyBaseURL, KeyEnv: legacyKeyEnv,
	DefaultCheap: "glm-5.3-flash", DefaultStrong: "gpt-6.3-astra",
}

// ModelOption is one entry in a provider model selector.
type ModelOption struct {
	ID     string
	NoteES string
	NoteEN string
}

// OpenRouterDailyModels is the short selector `chase setup` shows
// for the daily (cheap) model. Enter keeps openrouter/auto, so
// choosing is optional; the last setup option is always a custom
// ID typed by the owner (full catalog at openrouter.ai/models).
var OpenRouterDailyModels = []ModelOption{
	{ID: "openrouter/auto", NoteES: "automático, sin pensar (recomendado si no quieres escoger)", NoteEN: "automatic, no thinking needed (recommended if you do not want to pick)"},
	{ID: "deepseek/deepseek-v4.1-flash", NoteES: "barato y rápido para el día a día", NoteEN: "cheap and fast for everyday use"},
	{ID: "google/gemini-3.5-flash", NoteES: "rápido, contexto amplio", NoteEN: "fast, wide context"},
	{ID: "openai/gpt-4o-mini", NoteES: "clásico económico de OpenAI", NoteEN: "OpenAI's classic budget model"},
	{ID: "anthropic/claude-haiku-5.5", NoteES: "ligero de Anthropic, buena redacción", NoteEN: "Anthropic's light model, good writing"},
}

// OpenRouterStrongModels is the selector for the optional strong
// model, used only when the owner asks for it explicitly.
var OpenRouterStrongModels = []ModelOption{
	{ID: "deepseek/deepseek-v4-pro", NoteES: "fuerte y todavía económico", NoteEN: "strong and still economical"},
	{ID: "anthropic/claude-sonnet-5.5", NoteES: "redacción y razonamiento serios", NoteEN: "serious writing and reasoning"},
	{ID: "google/gemini-2.5-pro", NoteES: "contexto enorme, análisis largo", NoteEN: "huge context, long analysis"},
	{ID: "openai/gpt-5.5", NoteES: "tope de OpenAI en el router", NoteEN: "OpenAI's top tier on the router"},
}

var providerAliases = map[string]string{
	"7api": "7api", "sevenapi": "7api",
	"openrouter": "openrouter", "open-router": "openrouter",
	"9router": "9router", "9-router": "9router", "ninerouter": "9router",
	"omnirouter": "omnirouter", "omni-router": "omnirouter", "omni": "omnirouter", "omniroute": "omniroute", "omni-route": "omniroute", "litellm": "litellm", "ollama-cloud": "ollama-cloud",
	"google": "google", "gemini": "google", "google-gemini": "google",
	"openai": "openai", "groq": "groq", "together": "together", "huggingface": "huggingface", "hf": "huggingface",
	"deepseek": "deepseek", "mistral": "mistral", "xai": "xai", "grok": "xai",
	"ollama": "ollama", "lmstudio": "lmstudio", "lm-studio": "lmstudio",
	"freellm": "freellm", "free-llm": "freellm", "freelm": "freelm",
	"llamacpp": "llamacpp", "llama-cpp": "llamacpp", "llama.cpp": "llamacpp",
	"localai": "localai", "local-ai": "localai", "vllm": "vllm",
	"jan": "jan", "gpt4all": "gpt4all", "gpt-4-all": "gpt4all",
	"custom": "custom", "otro": "custom", "other": "custom",
}

// NormalizeProviderID maps owner-typed names to canonical preset IDs.
func NormalizeProviderID(v string) string {
	v = strings.ToLower(strings.TrimSpace(v))
	v = strings.ReplaceAll(v, "_", "-")
	v = strings.ReplaceAll(v, " ", "-")
	if id, ok := providerAliases[v]; ok {
		return id
	}
	return v
}

// ProviderByID returns the preset for an ID or alias.
func ProviderByID(id string) (ProviderPreset, bool) {
	id = NormalizeProviderID(id)
	if id == legacyProviderID {
		return legacyProvider, true
	}
	for _, p := range ProviderPresets {
		if p.ID == id {
			return p, true
		}
	}
	return ProviderPreset{}, false
}

// ProviderForBase infers the preset from a configured base URL host,
// so existing installs that only set CHASE_API_BASE still get the
// right display name and provider-specific headers.
func ProviderForBase(base string) (ProviderPreset, bool) {
	u, err := url.Parse(strings.TrimSpace(base))
	if err != nil || u.Host == "" {
		return ProviderPreset{}, false
	}
	host := strings.ToLower(u.Hostname())
	port := u.Port()
	for _, p := range ProviderPresets {
		if p.BaseURL == "" {
			continue
		}
		pu, err := url.Parse(p.BaseURL)
		if err != nil {
			continue
		}
		if strings.EqualFold(pu.Hostname(), host) && (pu.Port() == "" || pu.Port() == port) {
			return p, true
		}
	}
	// Self-hosted routers keep their identity by host name even on
	// a custom domain/port the owner configured.
	switch {
	case strings.Contains(host, "openrouter"):
		return ProviderByID("openrouter")
	case strings.Contains(host, "9router"):
		return ProviderByID("9router")
	case strings.Contains(host, "omnirouter"):
		return ProviderByID("omnirouter")
	case strings.Contains(host, legacyProviderID):
		return legacyProvider, true
	}
	return ProviderPreset{}, false
}

// IsLegacyBase reports whether a base URL belongs to the 7API
// endpoint, kept for existing configurations and display code.
func IsLegacyBase(base string) bool {
	u, err := url.Parse(strings.TrimSpace(base))
	return err == nil && strings.Contains(strings.ToLower(u.Hostname()), legacyProviderID)
}

// ProviderName is the human display name for a base URL, without
// ever exposing a key: "OpenRouter (openrouter.ai)".
func ProviderName(base string) string {
	host := strings.TrimSpace(base)
	if u, err := url.Parse(host); err == nil && u.Host != "" {
		host = u.Host
	}
	if p, ok := ProviderForBase(base); ok {
		if p.ID == legacyProviderID {
			return p.Name
		}
		name := p.Name
		if i := strings.Index(name, " ("); i >= 0 {
			name = name[:i]
		}
		if host != "" && !strings.Contains(name, host) {
			return name + " (" + host + ")"
		}
		return name
	}
	return host
}

func isLoopbackBase(base string) bool {
	u, err := url.Parse(strings.TrimSpace(base))
	if err != nil {
		return false
	}
	switch strings.ToLower(u.Hostname()) {
	case "localhost", "127.0.0.1", "::1":
		return true
	}
	return false
}

// headersFor returns provider-specific optional headers. OpenRouter
// uses HTTP-Referer/X-Title for app attribution; owners can override
// or blank them with CHASE_HTTP_REFERER / CHASE_APP_TITLE.
func headersFor(base string) map[string]string {
	p, ok := ProviderForBase(base)
	if !ok || p.ID != "openrouter" {
		return nil
	}
	referer, refererSet := os.LookupEnv("CHASE_HTTP_REFERER")
	if !refererSet {
		referer = "https://github.com/iglm/chase"
	}
	title, titleSet := os.LookupEnv("CHASE_APP_TITLE")
	if !titleSet {
		title = "Chase"
	}
	out := map[string]string{}
	if strings.TrimSpace(referer) != "" {
		out["HTTP-Referer"] = strings.TrimSpace(referer)
	}
	if strings.TrimSpace(title) != "" {
		out["X-OpenRouter-Title"] = strings.TrimSpace(title)
		out["X-Title"] = strings.TrimSpace(title)
	}
	return out
}
