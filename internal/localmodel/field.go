package localmodel

// Field mode (Fase 3): the offline manager. It needs no Ollama and
// no internet: it probes only loopback OpenAI-compatible runtimes
// the owner already runs (llama.cpp server, LM Studio, Jan, GPT4All,
// LocalAI, vLLM), validates their /models answer, picks the model
// that fits the machine RAM and answers open questions against that
// local endpoint. Deterministic local tools keep answering first at
// 0 tokens. Nothing is ever downloaded here: downloading a model or
// an engine happens only on the owner's explicit order elsewhere
// (Download / EnsureEngine), never as a side effect of asking.

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

// fieldPreference orders runtimes for modest field hardware. Ollama
// is deliberately absent: field mode must work without it, and the
// managed llama.cpp route already covers the download-on-order path.
var fieldPreference = []string{"llamacpp", "lmstudio", "jan", "gpt4all", "localai", "vllm"}

// Runtime is one loopback engine that answered a valid OpenAI-style
// /models list, with the model chosen for this machine's RAM.
type Runtime struct {
	Engine  Engine
	BaseURL string // loopback OpenAI-compatible base actually probed
	Models  []string
	Model   string // chosen by RAM
	Tight   bool   // chosen model probably exceeds comfortable RAM
}

// EnvLines points Chase at this running runtime and chosen model.
func (r Runtime) EnvLines() []string {
	return []string{
		"CHASE_PROVIDER=" + r.Engine.ID,
		"CHASE_API_BASE=" + r.BaseURL,
		"CHASE_MODEL_CHEAP=" + r.Model,
	}
}

// isLoopbackBase reports whether base is an http(s) URL whose host
// is loopback. Field mode never talks to anything else: a base that
// is not loopback is rejected before any request is made.
func isLoopbackBase(base string) bool {
	u, err := url.Parse(strings.TrimSpace(base))
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") {
		return false
	}
	host := u.Hostname()
	if strings.EqualFold(host, "localhost") {
		return true
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}

type modelsResponse struct {
	Data []struct {
		ID string `json:"id"`
	} `json:"data"`
}

// probeOne validates one runtime: loopback only, bounded time,
// HTTP 200 and a parseable OpenAI /models list with at least one id.
// Any other service squatting on the port does not count.
func probeOne(ctx context.Context, client *http.Client, e Engine, base string) (Runtime, bool) {
	if !isLoopbackBase(base) {
		return Runtime{}, false
	}
	url := strings.TrimSuffix(base, "/") + "/models"
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return Runtime{}, false
	}
	resp, err := client.Do(req)
	if err != nil {
		return Runtime{}, false
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return Runtime{}, false
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, 256<<10))
	if err != nil {
		return Runtime{}, false
	}
	var mr modelsResponse
	if err := json.Unmarshal(body, &mr); err != nil {
		return Runtime{}, false
	}
	var models []string
	for _, d := range mr.Data {
		if id := strings.TrimSpace(d.ID); id != "" {
			models = append(models, id)
		}
	}
	if len(models) == 0 {
		return Runtime{}, false
	}
	return Runtime{Engine: e, BaseURL: strings.TrimSuffix(base, "/"), Models: models}, true
}

// ProbeRuntimes detects running offline runtimes with a bounded,
// concurrent loopback probe. Gateways (not offline) and Ollama are
// excluded by design. baseOverride restricts and repoints the probe
// (tests); a non-nil override probes only the listed engines.
// timeout bounds the whole sweep, not each engine.
func ProbeRuntimes(ctx context.Context, baseOverride map[string]string, timeout time.Duration) []Runtime {
	if timeout <= 0 {
		timeout = 900 * time.Millisecond
	}
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	client := &http.Client{Timeout: timeout}
	type candidate struct {
		engine Engine
		base   string
		rank   int
	}
	var cands []candidate
	for rank, id := range fieldPreference {
		e, ok := EngineByID(id)
		if !ok || e.Kind != "motor" || !e.Offline {
			continue
		}
		base := e.BaseURL
		if baseOverride != nil {
			b, ok := baseOverride[id]
			if !ok {
				continue
			}
			base = b
		}
		cands = append(cands, candidate{e, base, rank})
	}
	found := make([]Runtime, len(cands))
	okFlags := make([]bool, len(cands))
	var wg sync.WaitGroup
	for i, c := range cands {
		wg.Add(1)
		go func(i int, c candidate) {
			defer wg.Done()
			found[i], okFlags[i] = probeOne(ctx, client, c.engine, c.base)
		}(i, c)
	}
	wg.Wait()
	var out []Runtime
	for i := range cands {
		if okFlags[i] {
			out = append(out, found[i])
		}
	}
	return out // already in field-preference order
}

var paramsRe = regexp.MustCompile(`(?i)(\d+(?:\.\d+)?)\s*b\b`)

// modelParamsB extracts the parameter count in billions from a model
// id ("qwen2.5-1.5b-instruct" -> 1.5). 0 means unknown.
func modelParamsB(id string) float64 {
	m := paramsRe.FindStringSubmatch(id)
	if m == nil {
		return 0
	}
	f, err := strconv.ParseFloat(m[1], 64)
	if err != nil {
		return 0
	}
	return f
}

// ChooseModel picks, among the models a runtime serves, the largest
// whose estimated footprint fits the RAM. Q4 weights plus context
// run near 0.8 GB per billion parameters plus ~1 GB of runtime;
// the budget is 75% of total RAM so the system keeps breathing.
// Unknown-size ids are last resort. If nothing fits, the smallest
// is chosen and tight=true: it is already loaded by the runtime,
// but the owner deserves the honest warning. RAM unknown (<=0)
// picks the smallest known model.
func ChooseModel(models []string, ramGB float64) (model string, tight bool) {
	if len(models) == 0 {
		return "", false
	}
	type sized struct {
		id     string
		params float64
	}
	var known []sized
	for _, id := range models {
		if p := modelParamsB(id); p > 0 {
			known = append(known, sized{id, p})
		}
	}
	if len(known) == 0 {
		return models[0], false
	}
	sort.SliceStable(known, func(i, j int) bool { return known[i].params < known[j].params })
	if ramGB <= 0 {
		return known[0].id, false
	}
	budget := ramGB * 0.75
	best := ""
	for _, k := range known {
		if k.params*0.8+1 <= budget {
			best = k.id
		}
	}
	if best == "" {
		return known[0].id, true
	}
	return best, false
}

// FieldReply is one field-mode answer with its honest route.
type FieldReply struct {
	Text     string
	Route    string // "herramienta-local" | "modelo-local" | "sin-modelo"
	Runtime  string // engine id when Route == "modelo-local"
	Model    string
	Input    int // tokens reported by the local runtime (0 for tools)
	Output   int
	Degraded bool // true when no local model could answer
}

// FieldManager answers in field mode. Tool is the deterministic
// 0-token route (internal/tools.Try in production), injected so
// this package stays free of the tool catalog. The zero value is
// usable: it detects hardware and probes the classic ports.
type FieldManager struct {
	Hardware     Hardware
	BaseOverride map[string]string
	Tool         func(string) (string, bool)
	ProbeTimeout time.Duration
	ChatTimeout  time.Duration
	MaxOutput    int
}

// Answer resolves one message offline: local tool first at 0
// tokens; otherwise the best running loopback runtime; otherwise
// honest degradation. It never downloads anything and never leaves
// loopback.
func (m FieldManager) Answer(ctx context.Context, msg string) FieldReply {
	if m.Tool != nil {
		if text, ok := m.Tool(msg); ok {
			return FieldReply{Text: text, Route: "herramienta-local"}
		}
	}
	hw := m.Hardware
	if hw.RAMGB == 0 && hw.CPUs == 0 {
		hw = Detect()
	}
	runtimes := ProbeRuntimes(ctx, m.BaseOverride, m.ProbeTimeout)
	if len(runtimes) == 0 {
		return FieldReply{Text: m.noModelText(hw, ""), Route: "sin-modelo", Degraded: true}
	}
	rt := runtimes[0]
	rt.Model, rt.Tight = ChooseModel(rt.Models, hw.RAMGB)
	text, in, out, err := m.chat(ctx, rt, msg)
	if err != nil {
		return FieldReply{
			Text:     m.noModelText(hw, fmt.Sprintf("El motor local %s respondió al sondeo pero falló al contestar (%v).", rt.Engine.Name, err)),
			Route:    "sin-modelo",
			Runtime:  rt.Engine.ID,
			Model:    rt.Model,
			Degraded: true,
		}
	}
	if rt.Tight {
		text += fmt.Sprintf("\n\n(Aviso honesto: el modelo %s puede ir justo de RAM en este equipo; si va lento, uno más pequeño rinde mejor.)", rt.Model)
	}
	return FieldReply{Text: text, Route: "modelo-local", Runtime: rt.Engine.ID, Model: rt.Model, Input: in, Output: out}
}

// noModelText is the honest degradation: what is missing, that
// nothing was downloaded, the single next step that needs the
// owner's order, and that local tools keep working offline.
func (m FieldManager) noModelText(hw Hardware, cause string) string {
	var b strings.Builder
	b.WriteString("🐶 En modo campo no tengo un modelo local corriendo en este equipo, así que no te invento la respuesta.")
	if cause != "" {
		b.WriteString(" " + cause)
	}
	if rec, ok := Recommend(hw); ok {
		fmt.Fprintf(&b, " Con tu RAM (%.1f GB) el modelo probado que cabe es %s (descarga única de %.0f MB). No descargué nada: si quieres, dime «descárgalo» y lo bajo y lo dejo corriendo sin internet.", hw.RAMGB, rec.Name, float64(rec.SizeBytes)/1e6)
	} else if hw.RAMGB > 0 {
		fmt.Fprintf(&b, " Tu equipo tiene %.1f GB de RAM: muy poco para un modelo local honesto; no descargué nada.", hw.RAMGB)
	} else {
		b.WriteString(" No pude detectar tu RAM y no descargué nada.")
	}
	b.WriteString(" Mientras tanto, las herramientas locales (cálculos, fechas, archivos) siguen trabajando a 0 tokens y sin internet.")
	return b.String()
}

type chatRequest struct {
	Model    string `json:"model"`
	Messages []struct {
		Role    string `json:"role"`
		Content string `json:"content"`
	} `json:"messages"`
	MaxTokens int `json:"max_tokens,omitempty"`
}

type chatResponse struct {
	Choices []struct {
		Message struct {
			Content string `json:"content"`
		} `json:"message"`
	} `json:"choices"`
	Usage struct {
		PromptTokens     int `json:"prompt_tokens"`
		CompletionTokens int `json:"completion_tokens"`
	} `json:"usage"`
}

// chat asks the chosen loopback runtime. The base is re-validated
// as loopback right before the request: field mode has no external
// route even if a caller hands it a foreign base.
func (m FieldManager) chat(ctx context.Context, rt Runtime, msg string) (string, int, int, error) {
	if !isLoopbackBase(rt.BaseURL) {
		return "", 0, 0, fmt.Errorf("base no local rechazada")
	}
	timeout := m.ChatTimeout
	if timeout <= 0 {
		timeout = 3 * time.Minute // old PCs generate slowly
	}
	maxOut := m.MaxOutput
	if maxOut <= 0 {
		maxOut = 512
	}
	var reqBody chatRequest
	reqBody.Model = rt.Model
	reqBody.MaxTokens = maxOut
	reqBody.Messages = append(reqBody.Messages,
		struct {
			Role    string `json:"role"`
			Content string `json:"content"`
		}{"system", "Eres Chase, asistente local sin internet. Responde en español, breve y honesto: si no sabes un dato, dilo y no inventes cifras ni citas."},
		struct {
			Role    string `json:"role"`
			Content string `json:"content"`
		}{"user", msg},
	)
	payload, err := json.Marshal(reqBody)
	if err != nil {
		return "", 0, 0, err
	}
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodPost,
		strings.TrimSuffix(rt.BaseURL, "/")+"/chat/completions", bytes.NewReader(payload))
	if err != nil {
		return "", 0, 0, err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := (&http.Client{Timeout: timeout}).Do(req)
	if err != nil {
		return "", 0, 0, err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return "", 0, 0, err
	}
	if resp.StatusCode != http.StatusOK {
		return "", 0, 0, fmt.Errorf("HTTP %d del motor local", resp.StatusCode)
	}
	var cr chatResponse
	if err := json.Unmarshal(body, &cr); err != nil {
		return "", 0, 0, fmt.Errorf("respuesta ilegible del motor local")
	}
	if len(cr.Choices) == 0 || strings.TrimSpace(cr.Choices[0].Message.Content) == "" {
		return "", 0, 0, fmt.Errorf("el motor local devolvió una respuesta vacía")
	}
	return strings.TrimSpace(cr.Choices[0].Message.Content),
		cr.Usage.PromptTokens, cr.Usage.CompletionTokens, nil
}
