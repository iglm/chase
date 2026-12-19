package localmodel

// Engines: Lucas's correction 2026-12-16. Chase must not bias the
// local-model story to "download a GGUF for llama.cpp" only. Three
// different layers exist and the UI must name them honestly:
//
//  1. Source of models: Hugging Face Hub is the big public library
//     where almost every open model lives (GGUF, safetensors, ONNX).
//     Our tested Qwen GGUFs already download from there. Hugging Face
//     is a library, not an engine; its cloud Inference Providers are
//     an API route (token), not local.
//  2. Local engines/apps that run a model on your machine and expose
//     an OpenAI-compatible server: llama.cpp, Ollama, LM Studio, Jan,
//     GPT4All, LocalAI, vLLM (heavy/GPU), KoboldCpp.
//  3. Local gateways/routers that join free tiers behind one local
//     endpoint: FreeLLM, freelm, LiteLLM. They are not offline and
//     usually need your own keys; never sell them as "sin internet".
//
// If an engine is already running on the machine, using it beats
// downloading anything: zero extra disk, zero extra cost.

import (
	"context"
	"fmt"
	"net/http"
	"sort"
	"strings"
	"sync"
	"time"
)

// Engine is one local way to run/serve a model.
type Engine struct {
	ID           string // CHASE_PROVIDER id (matches internal/model presets)
	Name         string
	Kind         string // "motor" (runs model) | "pasarela" (gateway)
	BaseURL      string // OpenAI-compatible base
	ProbePath    string // GET path that answers when running
	DefaultModel string
	Offline      bool // true: works with no internet once model present
	NeedsKey     bool // true: needs owner's keys (gateways)
	BestForES    string
	BestForEN    string
	SourceES     string // where its models come from (HF etc.)
	SourceEN     string
}

// Engines ordered for the general public on modest hardware first:
// light engines, friendly apps, heavy server, then gateways.
var Engines = []Engine{
	{ID: "llamacpp", Name: "llama.cpp (llama-server)", Kind: "motor",
		BaseURL: "http://127.0.0.1:8080/v1", ProbePath: "/v1/models",
		DefaultModel: "local-model", Offline: true,
		BestForES: "el más liviano; PCs viejos y ChaseOS/USB, modelo GGUF directo",
		BestForEN: "the lightest; old PCs and ChaseOS/USB, direct GGUF model",
		SourceES:  "GGUF descargado de Hugging Face (lo que Chase baja por ti)",
		SourceEN:  "GGUF downloaded from Hugging Face (what Chase fetches for you)"},
	{ID: "ollama", Name: "Ollama", Kind: "motor",
		BaseURL: "http://127.0.0.1:11434/v1", ProbePath: "/v1/models",
		DefaultModel: "qwen2.5:1.5b", Offline: true,
		BestForES: "el más fácil en PC normal: un comando baja y corre el modelo",
		BestForEN: "easiest on a normal PC: one command pulls and runs the model",
		SourceES:  "su biblioteca propia (modelos abiertos, muchos desde Hugging Face)",
		SourceEN:  "its own library (open models, many from Hugging Face)"},
	{ID: "lmstudio", Name: "LM Studio", Kind: "motor",
		BaseURL: "http://127.0.0.1:1234/v1", ProbePath: "/v1/models",
		DefaultModel: "local-model", Offline: true,
		BestForES: "app con ventana para quien no quiere terminal; busca y baja modelos",
		BestForEN: "windowed app for non-terminal users; searches and downloads models",
		SourceES:  "busca directamente en Hugging Face desde la app",
		SourceEN:  "searches Hugging Face directly from the app"},
	{ID: "jan", Name: "Jan", Kind: "motor",
		BaseURL: "http://127.0.0.1:1337/v1", ProbePath: "/v1/models",
		DefaultModel: "local-model", Offline: true,
		BestForES: "app abierta y simple, servidor local compatible",
		BestForEN: "simple open app, compatible local server",
		SourceES:  "catálogo propio + modelos de Hugging Face",
		SourceEN:  "own catalog + Hugging Face models"},
	{ID: "gpt4all", Name: "GPT4All", Kind: "motor",
		BaseURL: "http://127.0.0.1:4891/v1", ProbePath: "/v1/models",
		DefaultModel: "local-model", Offline: true,
		BestForES: "app veterana para equipos modestos; activa su servidor API",
		BestForEN: "veteran app for modest machines; enable its API server",
		SourceES:  "su catálogo (GGUF de la comunidad/Hugging Face)",
		SourceEN:  "its catalog (community/Hugging Face GGUF)"},
	{ID: "localai", Name: "LocalAI", Kind: "motor",
		BaseURL: "http://127.0.0.1:8080/v1", ProbePath: "/v1/models",
		DefaultModel: "local-model", Offline: true,
		BestForES: "servidor local completo (texto, voz, imagen) en equipo/servidor propio",
		BestForEN: "full local server (text, voice, image) on your own machine/server",
		SourceES:  "galería propia y modelos de Hugging Face",
		SourceEN:  "own gallery and Hugging Face models"},
	{ID: "vllm", Name: "vLLM", Kind: "motor",
		BaseURL: "http://127.0.0.1:8000/v1", ProbePath: "/v1/models",
		DefaultModel: "local-model", Offline: true,
		BestForES: "alta gama con GPU: el más rápido sirviendo modelos grandes",
		BestForEN: "high-end with GPU: fastest serving large models",
		SourceES:  "carga el modelo directo de Hugging Face (safetensors)",
		SourceEN:  "loads the model straight from Hugging Face (safetensors)"},
	{ID: "freellm", Name: "FreeLLM", Kind: "pasarela",
		BaseURL: "http://127.0.0.1:3001/v1", ProbePath: "/v1/models",
		DefaultModel: "auto", Offline: false, NeedsKey: true,
		BestForES: "une tiers gratis con tu clave unificada; no es offline",
		BestForEN: "joins free tiers behind your unified key; not offline",
		SourceES:  "proveedores en la nube, no modelos locales",
		SourceEN:  "cloud providers, not local models"},
	{ID: "freelm", Name: "freelm", Kind: "pasarela",
		BaseURL: "http://127.0.0.1:4000/v1", ProbePath: "/v1/models",
		DefaultModel: "auto", Offline: false, NeedsKey: true,
		BestForES: "router local de tiers gratis; no es offline",
		BestForEN: "local free-tier router; not offline",
		SourceES:  "proveedores en la nube, no modelos locales",
		SourceEN:  "cloud providers, not local models"},
}

// EngineByID finds an engine/gateway by provider id.
func EngineByID(id string) (Engine, bool) {
	for _, e := range Engines {
		if e.ID == id {
			return e, true
		}
	}
	return Engine{}, false
}

// EnvLines are the chase.env lines to use this already-running engine.
func (e Engine) EnvLines() []string {
	return []string{
		"CHASE_PROVIDER=" + e.ID,
		"CHASE_API_BASE=" + e.BaseURL,
		"CHASE_MODEL_CHEAP=" + e.DefaultModel,
	}
}

// Probe checks which engines answer on this machine right now.
// Short timeout, localhost only: this never leaves the machine and
// never sends any key. baseOverride lets tests point at a fake.
//
// Cuadrilla (auditoría de goroutines 2026-12-19): antes tocaba
// puerta por puerta en fila, hasta 9 x 700 ms si un firewall o
// Termux retenía la conexión, y consultaba dos veces la dirección
// compartida de llamacpp/localai. Ahora cada dirección única se
// sondea una sola vez y todas a la vez; el orden del catálogo se
// conserva al recoger.
func Probe(ctx context.Context, baseOverride map[string]string) []Engine {
	client := &http.Client{Timeout: 700 * time.Millisecond}
	type target struct {
		url string
	}
	var targets []*target
	byURL := map[string]*target{}
	engineURL := map[string]string{}
	for _, e := range Engines {
		base := e.BaseURL
		if baseOverride != nil {
			if b, ok := baseOverride[e.ID]; ok {
				base = b
			} else {
				continue
			}
		}
		url := strings.TrimSuffix(base, "/") + "/models"
		engineURL[e.ID] = url
		t, ok := byURL[url]
		if !ok {
			t = &target{url: url}
			byURL[url] = t
			targets = append(targets, t)
		}
	}
	alive := make([]bool, len(targets))
	var wg sync.WaitGroup
	for i, t := range targets {
		wg.Add(1)
		go func(i int, t *target) {
			defer wg.Done()
			req, err := http.NewRequestWithContext(ctx, http.MethodGet, t.url, nil)
			if err != nil {
				return
			}
			resp, err := client.Do(req)
			if err != nil {
				return
			}
			resp.Body.Close()
			alive[i] = resp.StatusCode >= 200 && resp.StatusCode < 500
		}(i, t)
	}
	wg.Wait()
	aliveURL := map[string]bool{}
	for i, t := range targets {
		aliveURL[t.url] = alive[i]
	}
	var found []Engine
	for _, e := range Engines {
		if url, ok := engineURL[e.ID]; ok && aliveURL[url] {
			found = append(found, e)
		}
	}
	// Motors before gateways, catalog order preserved inside each kind.
	sort.SliceStable(found, func(i, j int) bool {
		return found[i].Kind == "motor" && found[j].Kind != "motor"
	})
	return found
}

// DescribeEngines renders the honest map for the general public:
// Hugging Face = library, engines = run it, gateways = not offline.
func DescribeEngines(lang string, running []Engine) string {
	en := strings.HasPrefix(strings.ToLower(lang), "en")
	var b strings.Builder
	if en {
		b.WriteString("Where local models come from and what runs them:\n")
		b.WriteString("• Hugging Face is the big public library of open models (GGUF, safetensors). Chase already downloads its tested model from there. It is a library, not an engine; its cloud inference is an API route.\n")
	} else {
		b.WriteString("De dónde salen los modelos locales y qué los corre:\n")
		b.WriteString("• Hugging Face es la gran biblioteca pública de modelos abiertos (GGUF, safetensors). Chase ya descarga de ahí su modelo probado. Es biblioteca, no motor; su inferencia en la nube es ruta API.\n")
	}
	runningIDs := map[string]bool{}
	for _, e := range running {
		runningIDs[e.ID] = true
	}
	for _, e := range Engines {
		mark := ""
		if runningIDs[e.ID] {
			if en {
				mark = "  ← RUNNING on this machine"
			} else {
				mark = "  ← CORRIENDO en este equipo"
			}
		}
		if en {
			kind := "engine, offline"
			if e.Kind == "pasarela" {
				kind = "gateway, NOT offline, needs your keys"
			}
			fmt.Fprintf(&b, "• %s (%s): %s. Models: %s.%s\n", e.Name, kind, e.BestForEN, e.SourceEN, mark)
		} else {
			kind := "motor, sin internet"
			if e.Kind == "pasarela" {
				kind = "pasarela, NO offline, usa tus claves"
			}
			fmt.Fprintf(&b, "• %s (%s): %s. Modelos: %s.%s\n", e.Name, kind, e.BestForES, e.SourceES, mark)
		}
	}
	if en {
		b.WriteString("Rule: if an engine already runs here, use it and download nothing. If none runs, Chase downloads the tested Hugging Face model for your RAM (llama.cpp route, lightest). Heavy GPU machines can serve bigger Hugging Face models with vLLM/LocalAI.\n")
	} else {
		b.WriteString("Regla: si un motor ya corre aquí, se usa ese y no se descarga nada. Si ninguno corre, Chase descarga el modelo probado de Hugging Face según tu RAM (ruta llama.cpp, la más liviana). Equipos con GPU pueden servir modelos grandes de Hugging Face con vLLM/LocalAI.\n")
	}
	return b.String()
}
