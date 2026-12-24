package model

// Auxiliary models by class, Hermes-style (Lucas 2026-12-15): one
// main daily/strong text model is not enough — catalogs like
// OpenRouter split models into classes (text, image, video, speech,
// decisions, embeddings) and input modalities (text/image/file/
// audio/video). Chase therefore has one auxiliary slot per class,
// each configurable on the primary API or on its own base/key:
//
//	text           CHASE_MODEL_TEXT           (auxiliary text; auto=daily)
//	vision         CHASE_MODEL_VISION         (image/file in -> text)
//	image          CHASE_MODEL_IMAGE          (text -> image)
//	video          CHASE_MODEL_VIDEO          (video in -> text)
//	video_generation CHASE_MODEL_VIDEO_GENERATION (text/image -> video)
//	speech         CHASE_MODEL_SPEECH         (text -> voice, TTS)
//	transcription  CHASE_MODEL_TRANSCRIPTION  (voice -> text, STT;
//	                 alias of the historical CHASE_STT_MODEL)
//	embeddings     CHASE_MODEL_EMBEDDINGS     (text -> vectors)
//	decision       CHASE_MODEL_DECISION       (classify/score/yes-no)
//	audio_decision CHASE_MODEL_AUDIO_DECISION (audio -> classify/score)
//	rerank         CHASE_MODEL_RERANK         (reorder candidates)
// Per-class guardrails: _ENABLED, _TIMEOUT_SECONDS,
// _MAX_INPUT_RUNES and _MAX_OUTPUT_TOKENS. Invalid/disabled slots
// degrade to local-only and are never called.
//
// Per-class overrides: CHASE_MODEL_<CLASS>_BASE and
// CHASE_MODEL_<CLASS>_KEY point that slot at another provider
// (e.g. embeddings on a local Ollama, vision on OpenRouter) while
// the daily model stays on OpenRouter. A key is only ever sent to the
// base configured for that same slot.
//
// LOCAL TOOLS FIRST, ALWAYS (Lucas 2026-12-15): an auxiliary model
// is the last resort, never the first. Deterministic local tools,
// BM25/semantic local memory, local OCR/voice on the device and
// plain code run first at 0 tokens; the aux slot is consulted only
// when the local path cannot do the job, and its spend lands in
// the ledger like any model call.
//
// Auto slots: vision/video/decision are chat-shaped, so unset they
// fall back to the daily model on the primary API (declared as
// "auto", never disguised). image/speech/transcription/embeddings
// are NOT chat-shaped — a daily text model cannot do them — so
// unset they stay honestly unconfigured instead of failing weird.

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/iglm/chase/internal/httpx"
)

// AuxClass is one auxiliary model class.
type AuxClass string

const (
	AuxText            AuxClass = "text"
	AuxVision          AuxClass = "vision"
	AuxImage           AuxClass = "image"
	AuxVideo           AuxClass = "video"
	AuxVideoGeneration AuxClass = "video_generation"
	AuxSpeech          AuxClass = "speech"
	AuxTranscription   AuxClass = "transcription"
	AuxEmbeddings      AuxClass = "embeddings"
	AuxDecision        AuxClass = "decision"
	AuxRerank          AuxClass = "rerank"
	AuxAudioDecision   AuxClass = "audio_decision"
)

// AuxSlot describes one auxiliary class and its live configuration.
type AuxSlot struct {
	Class           AuxClass
	LabelES         string
	LabelEN         string
	Env             string // env var that sets the model ID
	Model           string // "" = not configured (and not auto)
	BaseURL         string
	Auto            bool // model inherited from the daily text model
	Local           bool // runs on this machine (loopback base: Chase's own managed engine or a local server the owner pointed at)
	Configured      bool // usable right now (model + key or loopback)
	ChatShaped      bool // callable through /chat/completions
	Enabled         bool
	Timeout         time.Duration
	MaxInputRunes   int
	MaxOutputTokens int
	ConfigError     string
}

var auxDefs = []struct {
	class      AuxClass
	es, en     string
	chatShaped bool
	autoDaily  bool
}{
	{AuxText, "texto auxiliar", "auxiliary text", true, true},
	{AuxVision, "visión (imagen/archivo → texto)", "vision (image/file → text)", true, true},
	{AuxImage, "imagen (texto → imagen)", "image (text → image)", false, false},
	{AuxVideo, "video (video → texto)", "video (video → text)", true, true},
	{AuxVideoGeneration, "generación de video (texto/imagen → video)", "video generation (text/image → video)", false, false},
	{AuxSpeech, "voz (texto → audio, TTS)", "speech (text → audio, TTS)", false, false},
	{AuxTranscription, "transcripción (audio → texto, STT)", "transcription (audio → text, STT)", false, false},
	{AuxEmbeddings, "embeddings (texto → vectores)", "embeddings (text → vectors)", false, false},
	{AuxDecision, "decisiones (clasificar/puntuar sí-no)", "decisions (classify/score yes-no)", true, true},
	{AuxRerank, "rerank (reordenar resultados por relevancia)", "rerank (reorder results by relevance)", false, false},
	{AuxAudioDecision, "decisión de audio (audio → clasificar/puntuar)", "audio decision (audio → classify/score)", true, false},
}

// AuxClasses lists every auxiliary class in display order.
func AuxClasses() []AuxClass {
	out := make([]AuxClass, len(auxDefs))
	for i, d := range auxDefs {
		out[i] = d.class
	}
	return out
}

func auxEnv(class AuxClass) string {
	return "CHASE_MODEL_" + strings.ToUpper(string(class))
}

// ParseAuxClass accepts the class names Lucas would type, in
// Spanish or English, with or without accents.
func ParseAuxClass(s string) (AuxClass, bool) {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "text", "texto", "texto-auxiliar":
		return AuxText, true
	case "audio_decision", "audio-decision", "decision-audio", "decisión-audio", "audio decision":
		return AuxAudioDecision, true
	case "vision", "visión", "visual", "imagenes", "imágenes":
		return AuxVision, true
	case "image", "imagen", "dibujo", "generar-imagen":
		return AuxImage, true
	case "video", "vídeo":
		return AuxVideo, true
	case "video_generation", "video-generation", "generar-video", "generacion-video", "generación-video":
		return AuxVideoGeneration, true
	case "speech", "voz", "tts", "audio", "habla":
		return AuxSpeech, true
	case "transcription", "transcripcion", "transcripción", "stt", "oido", "oído", "escucha":
		return AuxTranscription, true
	case "embeddings", "embedding", "vectores", "semantica", "semántica":
		return AuxEmbeddings, true
	case "decision", "decisiones", "decisión", "clasificar", "clasificacion", "clasificación":
		return AuxDecision, true
	case "rerank", "reordenar", "reordenamiento", "ranking":
		return AuxRerank, true
	}
	return "", false
}

// auxEndpoint resolves one slot: explicit model/base/key win;
// chat-shaped slots inherit the daily model (auto) when unset.
func (c *Client) auxEndpoint(class AuxClass) (Endpoint, AuxSlot) {
	_, cfgBase, cfgKey, cfgCheap, _ := c.config()
	var slot AuxSlot
	for _, d := range auxDefs {
		if d.class == class {
			slot = AuxSlot{Class: d.class, LabelES: d.es, LabelEN: d.en,
				Env: auxEnv(d.class), ChatShaped: d.chatShaped}
			modelID := strings.TrimSpace(os.Getenv(slot.Env))
			if modelID == "" && class == AuxTranscription {
				modelID = strings.TrimSpace(os.Getenv("CHASE_STT_MODEL"))
			}
			base := strings.TrimRight(strings.TrimSpace(os.Getenv(slot.Env+"_BASE")), "/")
			if base == "" && class == AuxTranscription {
				base = strings.TrimRight(strings.TrimSpace(os.Getenv("CHASE_STT_BASE")), "/")
			}
			key := os.Getenv(slot.Env + "_KEY")
			if key == "" && class == AuxTranscription {
				key = os.Getenv("CHASE_STT_KEY")
			}
			if base == "" {
				base = cfgBase
				if key == "" {
					key = cfgKey // same API as primary: same key
				}
			}
			slot.Local = isLoopbackBase(base)
			if modelID == "" && d.autoDaily {
				// Local auxiliaries (Lucas 2026-12-16): when the
				// daily model is Chase's own downloaded local
				// model, text/decision auxiliaries run on that
				// same managed engine, no API and no Ollama.
				// Vision/video must NOT inherit it: the tested
				// local catalog is text-only, and claiming sight
				// it does not have would be a lie. They stay
				// unconfigured until the owner points the slot
				// at a real vision model (local or API).
				if !(slot.Local && (class == AuxVision || class == AuxVideo)) {
					modelID, slot.Auto = cfgCheap, true
				}
			}
			if modelID == "" && class == AuxEmbeddings && slot.Local && cfgCheap != "" {
				// Embeddings on the managed engine: llama.cpp
				// serves /v1/embeddings for the same GGUF when
				// started with --embedding (StartEngine does).
				// Local vectors, 0 API tokens; BM25/semantic
				// local memory still runs first.
				modelID, slot.Auto = cfgCheap, true
			}
			slot.Model, slot.BaseURL = modelID, base
			slot.Enabled, slot.Timeout, slot.MaxInputRunes, slot.MaxOutputTokens, slot.ConfigError = auxGuardrails(slot.Env)
			switch AuxMode(class) {
			case "apagado":
				slot.Enabled = false
			case "local":
				if !slot.Local {
					slot.Configured = false
					slot.ConfigError = "modo local escogido y no hay motor local para " + string(class) + "; descarga el modelo local o cambia a OpenRouter"
				}
			}
			slot.Configured = slot.Enabled && slot.ConfigError == "" && modelID != "" && base != "" &&
				(key != "" || isLoopbackBase(base))
			return Endpoint{BaseURL: base, Model: modelID, APIKey: key}, slot
		}
	}
	return Endpoint{}, slot
}

func auxGuardrails(env string) (bool, time.Duration, int, int, string) {
	enabled := true
	switch strings.ToLower(strings.TrimSpace(os.Getenv(env + "_ENABLED"))) {
	case "", "1", "true", "si", "sí", "yes", "on":
	case "0", "false", "no", "off":
		enabled = false
	default:
		return false, 0, 0, 0, env + "_ENABLED inválido"
	}
	timeout, maxIn, maxOut := 90*time.Second, 8000, 0
	if v := strings.TrimSpace(os.Getenv(env + "_TIMEOUT_SECONDS")); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil || n < 1 || n > 600 {
			return enabled, 0, 0, 0, env + "_TIMEOUT_SECONDS fuera de 1..600"
		}
		timeout = time.Duration(n) * time.Second
	}
	if v := strings.TrimSpace(os.Getenv(env + "_MAX_INPUT_RUNES")); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil || n < 1 || n > 1000000 {
			return enabled, 0, 0, 0, env + "_MAX_INPUT_RUNES inválido"
		}
		maxIn = n
	}
	if v := strings.TrimSpace(os.Getenv(env + "_MAX_OUTPUT_TOKENS")); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil || n < 0 || n > 1000000 {
			return enabled, 0, 0, 0, env + "_MAX_OUTPUT_TOKENS inválido"
		}
		maxOut = n
	}
	return enabled, timeout, maxIn, maxOut, ""
}

// ShouldUseAuxiliary is the routing gate: local deterministic work
// always wins; disabled/unconfigured/oversized auxiliary work
// degrades cleanly to local-only instead of calling a model.
func (c *Client) ShouldUseAuxiliary(class AuxClass, localResolved bool, inputRunes int) (bool, string) {
	if localResolved {
		return false, "resuelto con herramienta local (0 tokens)"
	}
	_, slot := c.auxEndpoint(class)
	if !slot.Enabled {
		return false, "auxiliar " + string(class) + " deshabilitado; modo local"
	}
	if slot.ConfigError != "" {
		return false, slot.ConfigError + "; modo local"
	}
	if !slot.Configured {
		return false, "auxiliar " + string(class) + " sin configurar; modo local"
	}
	if inputRunes > slot.MaxInputRunes {
		return false, fmt.Sprintf("entrada de %d runas supera el tope %d de %s; prepara/filtra local primero", inputRunes, slot.MaxInputRunes, class)
	}
	return true, "herramienta local no alcanzó; auxiliar permitido"
}

// AuxModels reports every auxiliary slot with its live state, for
// status, /model auxiliares and setup. No keys, ever.
func (c *Client) AuxModels() []AuxSlot {
	if c == nil {
		c = &Client{}
	}
	out := make([]AuxSlot, 0, len(auxDefs))
	for _, d := range auxDefs {
		_, slot := c.auxEndpoint(d.class)
		out = append(out, slot)
	}
	return out
}

// SetAux switches one slot in the live process environment (the
// caller persists it in chase.env). Empty id clears the slot.
func (c *Client) SetAux(class AuxClass, id string) {
	_ = os.Setenv(auxEnv(class), id)
	if class == AuxTranscription {
		_ = os.Setenv("CHASE_STT_MODEL", id)
	}
}

// ClassifyModel tags a catalog entry with the auxiliary classes it
// can serve, from the modalities the API itself publishes
// (OpenRouter: architecture.input/output_modalities) plus clear ID
// hints for APIs that publish none. It never invents a class the
// catalog does not support: a plain text model is text-only.
func ClassifyModel(m ModelInfo) []AuxClass {
	inSet := map[string]bool{}
	for _, v := range m.InputModalities {
		inSet[strings.ToLower(strings.TrimSpace(v))] = true
	}
	outSet := map[string]bool{}
	for _, v := range m.OutputModalities {
		outSet[strings.ToLower(strings.TrimSpace(v))] = true
	}
	endpoints := strings.Join(m.Endpoints, " ")
	id := strings.ToLower(m.ID + " " + m.Name)
	var classes []AuxClass
	add := func(c AuxClass) {
		for _, x := range classes {
			if x == c {
				return
			}
		}
		classes = append(classes, c)
	}
	// Published output modalities are authoritative. This matters
	// on OpenRouter, where decisions/speech/transcription/
	// embeddings/rerank/image/video are separate catalog classes,
	// not chat models with suggestive names.
	if outSet["decisions"] || strings.Contains(endpoints, "/decisions") {
		add(AuxDecision)
		if inSet["audio"] {
			add(AuxAudioDecision)
		}
	}
	if outSet["speech"] || strings.Contains(endpoints, "/audio/speech") {
		add(AuxSpeech)
	}
	if outSet["transcription"] || strings.Contains(endpoints, "/audio/transcriptions") {
		add(AuxTranscription)
	}
	if outSet["embeddings"] || strings.Contains(endpoints, "/embeddings") {
		add(AuxEmbeddings)
	}
	if outSet["rerank"] || strings.Contains(endpoints, "/rerank") {
		add(AuxRerank)
	}
	if outSet["image"] || strings.Contains(endpoints, "/images") {
		add(AuxImage)
	}
	if outSet["video"] || strings.Contains(endpoints, "/videos") {
		add(AuxVideoGeneration)
	}
	if outSet["text"] {
		if inSet["image"] || inSet["file"] {
			add(AuxVision)
		}
		if inSet["video"] {
			add(AuxVideo)
		}
		// A text-output catalog entry is auxiliary text only when
		// it is chat-shaped (or the API publishes no endpoints).
		if len(m.Endpoints) == 0 || strings.Contains(endpoints, "/chat/completions") {
			add(AuxText)
		}
	}
	if len(classes) > 0 {
		return classes
	}
	// Fallback for APIs that publish no modalities/endpoints:
	// clear ID hints only, never a plain text model in disguise.
	switch {
	case strings.Contains(id, "embed"):
		add(AuxEmbeddings)
	case strings.Contains(id, "rerank"):
		add(AuxRerank)
	case strings.Contains(id, "tts") || strings.Contains(id, "text-to-speech"):
		add(AuxSpeech)
	case strings.Contains(id, "whisper") || strings.Contains(id, "transcribe") || strings.Contains(id, "speech-to-text"):
		add(AuxTranscription)
	case strings.Contains(id, "decision") || strings.Contains(id, "classif") || strings.Contains(id, "moderation"):
		add(AuxDecision)
	}
	return classes
}

// auxCtx deriva el contexto de una llamada auxiliar (M-450
// carril B, hallazgo P1 de la auditoría de goroutines): el
// contexto del llamador (idealmente el del turno,
// a.ctxTurno()) manda sobre la cancelación y el plazo del slot
// (slot.Timeout, guardarraíl _TIMEOUT_SECONDS) pone el techo
// propio de la clase. Antes AskAux llamaba con
// context.Background() y ni siquiera aplicaba slot.Timeout, así
// que un auxiliar colgado secuestraba el turno hasta el plazo
// general y cancelar el turno no cancelaba la petición. Un ctx
// nil se trata como fondo, igual que en el resto de la casa.
func auxCtx(ctx context.Context, slot AuxSlot) (context.Context, context.CancelFunc) {
	if ctx == nil {
		ctx = context.Background()
	}
	if slot.Timeout > 0 {
		return context.WithTimeout(ctx, slot.Timeout)
	}
	return ctx, func() {}
}

// auxHTTPClient devuelve el cliente HTTP de una llamada
// auxiliar sin mutar el compartido: el plazo que manda es el
// del contexto (slot.Timeout derivado en auxCtx), así que el
// Timeout del cliente queda solo como respaldo con margen. Sin
// esto, el cliente compartido de 60 s cortaba antes que un
// slot con plazo mayor (el defecto es 90 s) y, cuando ambos
// vencían a la vez, el error llegaba como «Client.Timeout» en
// vez de context.DeadlineExceeded clasificable.
func (c *Client) auxHTTPClient(slot AuxSlot) *http.Client {
	base := c.httpClient()
	if slot.Timeout <= 0 {
		if base != nil {
			return base
		}
		return httpx.Client(60 * time.Second)
	}
	respaldo := slot.Timeout + 5*time.Second
	if base == nil {
		return httpx.Client(respaldo)
	}
	if base.Timeout >= respaldo {
		return base
	}
	clon := *base
	clon.Timeout = respaldo
	return &clon
}

// AskAux runs one chat-shaped auxiliary call (vision/video/
// decision) on its slot. Local tools first: callers must only
// reach here when the deterministic local path cannot answer.
// Envoltura compatible: sin contexto del llamador, solo rige el
// plazo del slot; quien tenga contexto de turno debe usar
// AskAuxContext para que la cancelación se propague.
func (c *Client) AskAux(class AuxClass, system, user string, maxOutput int) (string, int, int, error) {
	return c.AskAuxContext(context.Background(), class, system, user, maxOutput)
}

// AskAuxContext es AskAux con el contexto del llamador: la
// cancelación del turno y el plazo del slot (slot.Timeout)
// acotan la petición HTTP de verdad, no solo la espera.
func (c *Client) AskAuxContext(ctx context.Context, class AuxClass, system, user string, maxOutput int) (string, int, int, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	if err := ctx.Err(); err != nil {
		return "", 0, 0, err
	}
	ep, slot := c.auxEndpoint(class)
	if !slot.ChatShaped {
		return "", 0, 0, fmt.Errorf("la clase %s no es de chat; usa su llamada propia", class)
	}
	if ok, why := c.ShouldUseAuxiliary(class, false, len([]rune(system+user))); !ok {
		return "", 0, 0, fmt.Errorf("%s", why)
	}
	if slot.MaxOutputTokens > 0 && (maxOutput <= 0 || maxOutput > slot.MaxOutputTokens) {
		maxOutput = slot.MaxOutputTokens
	}
	if maxOutput <= 0 {
		maxOutput = 1000 // never an uncapped auxiliary call
	}
	if !slot.Local {
		if bad, marker := SensitiveForAux(system + "\n" + user); bad {
			_ = RecordAuxAudit(AuxAuditRecord{Class: string(class), Model: ep.Model, CostUSD: -1, Result: "bloqueado", Detail: "privacidad: " + marker})
			return "", 0, 0, fmt.Errorf("dato sensible (%s) no sale a un auxiliar; sigo en modo local", marker)
		}
		if err := CheckAuxCap(class); err != nil {
			return "", 0, 0, err
		}
	}
	c.resetLastAux()
	start := time.Now()
	callCtx, cancel := auxCtx(ctx, slot)
	defer cancel()
	answer, inTok, outTok, err := c.askOneClient(callCtx, ep, system, user, maxOutput, "low", c.auxHTTPClient(slot))
	result := "ok"
	if err != nil {
		result = "error"
	} else {
		c.setLastUsed(ep.Model + "@aux-" + string(class))
	}
	_ = RecordAuxAudit(AuxAuditRecord{Class: string(class), Model: ep.Model, InputTok: inTok, OutputTok: outTok, CostUSD: -1, LatencyMS: time.Since(start).Milliseconds(), Result: result})
	return answer, inTok, outTok, err
}

// auxPostContext es el POST común de las clases no-chat
// (decisiones dedicadas, embeddings, voz, imagen, rerank,
// video): deriva del contexto del llamador y aplica
// slot.Timeout como techo propio (antes derivaba de
// context.Background(), así que el plazo del slot existía pero
// la cancelación del turno no llegaba a la petición).
func (c *Client) auxPostContext(ctx context.Context, class AuxClass, path string, payload any) ([]byte, string, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	if err := ctx.Err(); err != nil {
		return nil, "", err
	}
	ep, slot := c.auxEndpoint(class)
	if !slot.Configured {
		return nil, "", fmt.Errorf("modelo auxiliar de %s sin configurar: pon %s en chase.env o dime /model %s <número>", class, slot.Env, class)
	}
	// Privacy by default on OpenRouter: zero retention and no
	// training on the person's data, per provider endpoint.
	if strings.Contains(strings.ToLower(ep.BaseURL), "openrouter.ai") {
		if m, ok := payload.(map[string]any); ok {
			if _, has := m["provider"]; !has {
				m["provider"] = map[string]any{"data_collection": "deny", "zdr": true}
			}
		}
	}
	body, _ := json.Marshal(payload)
	if !slot.Local {
		if bad, marker := SensitiveForAux(string(body)); bad {
			_ = RecordAuxAudit(AuxAuditRecord{Class: string(class), Model: ep.Model, CostUSD: -1, Result: "bloqueado", Detail: "privacidad: " + marker})
			return nil, "", fmt.Errorf("dato sensible (%s) no sale a un auxiliar; sigo en modo local", marker)
		}
		if err := CheckAuxCap(class); err != nil {
			return nil, "", err
		}
	}
	start := time.Now()
	callCtx, cancel := auxCtx(ctx, slot)
	defer cancel()
	req, err := http.NewRequestWithContext(callCtx, http.MethodPost,
		strings.TrimRight(ep.BaseURL, "/")+path, bytes.NewReader(body))
	if err != nil {
		return nil, "", err
	}
	req.Header.Set("Content-Type", "application/json")
	if ep.APIKey != "" {
		req.Header.Set("Authorization", "Bearer "+ep.APIKey)
	}
	for k, v := range headersFor(ep.BaseURL) {
		req.Header.Set(k, v)
	}
	resp, err := c.auxHTTPClient(slot).Do(req)
	if err != nil {
		_ = RecordAuxAudit(AuxAuditRecord{Class: string(class), Model: ep.Model, CostUSD: -1, LatencyMS: time.Since(start).Milliseconds(), Result: "error", Detail: "red"})
		return nil, "", err
	}
	defer resp.Body.Close()
	data, _ := io.ReadAll(io.LimitReader(resp.Body, 32<<20))
	if resp.StatusCode != http.StatusOK {
		_ = RecordAuxAudit(AuxAuditRecord{Class: string(class), Model: ep.Model, CostUSD: -1, LatencyMS: time.Since(start).Milliseconds(), Result: "error", Detail: fmt.Sprintf("http %d", resp.StatusCode)})
		return nil, "", &statusError{resp.StatusCode, string(data[:min(len(data), 300)])}
	}
	c.setLastUsed(ep.Model + "@aux-" + string(class))
	// Audit with the usage the API itself reports (OpenRouter
	// returns usage.cost); unknown cost stays -1, never invented.
	rec := AuxAuditRecord{Class: string(class), Model: ep.Model, CostUSD: -1, LatencyMS: time.Since(start).Milliseconds(), Result: "ok"}
	var usage struct {
		Usage struct {
			PromptTokens     int      `json:"prompt_tokens"`
			CompletionTokens int      `json:"completion_tokens"`
			InputTokens      int      `json:"input_tokens"`
			OutputTokens     int      `json:"output_tokens"`
			Cost             *float64 `json:"cost"`
		} `json:"usage"`
	}
	if json.Unmarshal(data, &usage) == nil {
		rec.InputTok = max(usage.Usage.PromptTokens, usage.Usage.InputTokens)
		rec.OutputTok = max(usage.Usage.CompletionTokens, usage.Usage.OutputTokens)
		if usage.Usage.Cost != nil {
			rec.CostUSD = *usage.Usage.Cost
		}
	}
	_ = RecordAuxAudit(rec)
	return data, resp.Header.Get("Content-Type"), nil
}

// DecisionQuestion is one typed question for a dedicated
// decisions model (OpenRouter POST /decisions): noul (yes/no
// probability), choice (one of criteria) or score (ordered levels).
type DecisionQuestion struct {
	Type         string         `json:"type"`
	Instructions string         `json:"instructions"`
	Criteria     map[string]any `json:"criteria,omitempty"`
}

// DecisionAnswer is one typed answer; only the fields matching
// Type are populated.
type DecisionAnswer struct {
	Type          string             `json:"type"`
	Noul          *float64           `json:"noul,omitempty"`
	Choice        string             `json:"choice,omitempty"`
	Score         *float64           `json:"score,omitempty"`
	Probabilities map[string]float64 `json:"probabilities,omitempty"`
	Confidence    *float64           `json:"confidence,omitempty"`
}

// Decide calls the dedicated decision slot. It is deliberately
// separate from AskAux: decision models do not speak chat
// completions, they return calibrated typed answers in one call,
// which is why they are so cheap for routing/classification.
func (c *Client) Decide(state any, questions map[string]DecisionQuestion) (map[string]DecisionAnswer, int, int, error) {
	return c.DecideContext(context.Background(), state, questions)
}

// DecideContext es Decide con el contexto del llamador (la
// cancelación del turno y el plazo del slot acotan la llamada).
func (c *Client) DecideContext(ctx context.Context, state any, questions map[string]DecisionQuestion) (map[string]DecisionAnswer, int, int, error) {
	ep, slot := c.auxEndpoint(AuxDecision)
	if slot.Auto {
		return nil, 0, 0, fmt.Errorf("sin modelo de decisiones dedicado; el diario sigue en modo chat")
	}
	if ok, why := c.ShouldUseAuxiliary(AuxDecision, false, 0); !ok {
		return nil, 0, 0, fmt.Errorf("%s", why)
	}
	data, _, err := c.auxPostContext(ctx, AuxDecision, "/decisions", map[string]any{
		"model": ep.Model, "state": state, "questions": questions,
	})
	if err != nil {
		return nil, 0, 0, err
	}
	var r struct {
		Answers map[string]DecisionAnswer `json:"answers"`
		Usage   struct {
			InputTokens  int `json:"input_tokens"`
			OutputTokens int `json:"output_tokens"`
		} `json:"usage"`
	}
	if json.Unmarshal(data, &r) != nil || len(r.Answers) == 0 {
		return nil, 0, 0, fmt.Errorf("respuesta de decisiones ilegible")
	}
	return r.Answers, r.Usage.InputTokens, r.Usage.OutputTokens, nil
}

// Embed returns one vector per input text from the embeddings
// slot (POST /embeddings). Local BM25/semantic memory stays the
// first path; this is for when the owner configured a real
// embeddings model on purpose.
func (c *Client) Embed(texts []string) ([][]float64, int, error) {
	return c.EmbedContext(context.Background(), texts)
}

// EmbedContext es Embed con el contexto del llamador (la
// cancelación del turno y el plazo del slot acotan la llamada).
func (c *Client) EmbedContext(ctx context.Context, texts []string) ([][]float64, int, error) {
	ep, _ := c.auxEndpoint(AuxEmbeddings)
	data, _, err := c.auxPostContext(ctx, AuxEmbeddings, "/embeddings",
		map[string]any{"model": ep.Model, "input": texts})
	if err != nil {
		return nil, 0, err
	}
	var r struct {
		Data []struct {
			Embedding []float64 `json:"embedding"`
			Index     int       `json:"index"`
		} `json:"data"`
		Usage struct {
			PromptTokens int `json:"prompt_tokens"`
			TotalTokens  int `json:"total_tokens"`
		} `json:"usage"`
	}
	if json.Unmarshal(data, &r) != nil || len(r.Data) == 0 {
		return nil, 0, fmt.Errorf("respuesta de embeddings ilegible")
	}
	out := make([][]float64, len(texts))
	for _, d := range r.Data {
		if d.Index >= 0 && d.Index < len(out) {
			out[d.Index] = d.Embedding
		}
	}
	tok := r.Usage.TotalTokens
	if tok == 0 {
		tok = r.Usage.PromptTokens
	}
	return out, tok, nil
}

// Speech synthesizes voice audio from text on the speech slot
// (POST /audio/speech). Device TTS stays first where it exists.
func (c *Client) Speech(text, voice string) ([]byte, string, error) {
	return c.SpeechContext(context.Background(), text, voice)
}

// SpeechContext es Speech con el contexto del llamador (la
// cancelación del turno y el plazo del slot acotan la llamada).
func (c *Client) SpeechContext(ctx context.Context, text, voice string) ([]byte, string, error) {
	ep, _ := c.auxEndpoint(AuxSpeech)
	if voice == "" {
		voice = "alloy"
	}
	return c.auxPostContext(ctx, AuxSpeech, "/audio/speech", map[string]any{
		"model": ep.Model, "input": text, "voice": voice,
	})
}

// GenerateImage asks the image slot for one image
// (POST /images/generations) and returns its URL or base64 data.
func (c *Client) GenerateImage(prompt string) (string, error) {
	return c.GenerateImageContext(context.Background(), prompt)
}

// GenerateImageContext es GenerateImage con el contexto del
// llamador (la cancelación del turno y el plazo del slot
// acotan la llamada).
func (c *Client) GenerateImageContext(ctx context.Context, prompt string) (string, error) {
	ep, _ := c.auxEndpoint(AuxImage)
	path := "/images/generations"
	if strings.Contains(strings.ToLower(ep.BaseURL), "openrouter.ai") {
		path = "/images" // endpoint real del catálogo OpenRouter
	}
	data, _, err := c.auxPostContext(ctx, AuxImage, path,
		map[string]any{"model": ep.Model, "prompt": prompt, "n": 1})
	if err != nil {
		return "", err
	}
	var r struct {
		Data []struct {
			URL     string `json:"url"`
			B64JSON string `json:"b64_json"`
		} `json:"data"`
	}
	if json.Unmarshal(data, &r) != nil || len(r.Data) == 0 {
		return "", fmt.Errorf("respuesta de imagen ilegible")
	}
	if r.Data[0].URL != "" {
		return r.Data[0].URL, nil
	}
	return r.Data[0].B64JSON, nil
}

// Rerank reorders candidate documents by relevance to the query
// on the rerank slot (POST /rerank, Cohere/OpenRouter shape).
// Local BM25 ranking stays first; this only refines when the
// owner configured a rerank model on purpose. Returns document
// indexes best-first with their relevance scores.
func (c *Client) Rerank(query string, documents []string) ([]int, []float64, error) {
	return c.RerankContext(context.Background(), query, documents)
}

// RerankContext es Rerank con el contexto del llamador: rige
// tanto en la ruta dedicada /rerank como en el rerank local
// vía chat de decisión, con el plazo del slot que corresponda
// a cada ruta.
func (c *Client) RerankContext(ctx context.Context, query string, documents []string) ([]int, []float64, error) {
	if _, slot := c.auxEndpoint(AuxRerank); !slot.Configured {
		// Local rerank (Lucas 2026-12-16): no dedicated rerank
		// model configured, but a chat-shaped auxiliary is —
		// on the owner's machine that is Chase's own managed
		// engine. Ask it to order the candidates; validate the
		// permutation locally before trusting it. BM25 local
		// ranking still runs first at the call site.
		return c.rerankViaChatContext(ctx, query, documents)
	}
	ep, _ := c.auxEndpoint(AuxRerank)
	data, _, err := c.auxPostContext(ctx, AuxRerank, "/rerank", map[string]any{
		"model": ep.Model, "query": query, "documents": documents,
	})
	if err != nil {
		return nil, nil, err
	}
	var r struct {
		Results []struct {
			Index          int     `json:"index"`
			RelevanceScore float64 `json:"relevance_score"`
		} `json:"results"`
	}
	if json.Unmarshal(data, &r) != nil || len(r.Results) == 0 {
		return nil, nil, fmt.Errorf("respuesta de rerank ilegible")
	}
	idx := make([]int, len(r.Results))
	scores := make([]float64, len(r.Results))
	for i, x := range r.Results {
		idx[i], scores[i] = x.Index, x.RelevanceScore
	}
	return idx, scores, nil
}

// rerankViaChat orders documents by relevance using the decision
// auxiliary (chat-shaped; locally that is the managed engine).
// The model must answer ONLY a JSON array of indexes; anything
// that is not an exact permutation of 0..n-1 is rejected and the
// caller keeps its local BM25 order. Scores are synthetic
// descending values, declared as such by the caller.
func (c *Client) rerankViaChatContext(ctx context.Context, query string, documents []string) ([]int, []float64, error) {
	if len(documents) == 0 {
		return nil, nil, fmt.Errorf("rerank sin documentos")
	}
	var b strings.Builder
	b.WriteString("Consulta: " + query + "\n\nDocumentos:\n")
	for i, d := range documents {
		r := []rune(d)
		if len(r) > 400 {
			r = r[:400]
		}
		fmt.Fprintf(&b, "[%d] %s\n", i, string(r))
	}
	answer, _, _, err := c.AskAuxContext(ctx, AuxDecision,
		"Ordena los documentos de más a menos relevante para la consulta. Responde SOLO un arreglo JSON de índices, sin texto ni explicación. Ejemplo: [2,0,1]",
		b.String(), 200)
	if err != nil {
		return nil, nil, err
	}
	start := strings.Index(answer, "[")
	end := strings.LastIndex(answer, "]")
	if start < 0 || end <= start {
		return nil, nil, fmt.Errorf("rerank local: respuesta sin arreglo JSON")
	}
	var idx []int
	if json.Unmarshal([]byte(answer[start:end+1]), &idx) != nil || len(idx) != len(documents) {
		return nil, nil, fmt.Errorf("rerank local: arreglo inválido")
	}
	seen := make([]bool, len(documents))
	for _, i := range idx {
		if i < 0 || i >= len(documents) || seen[i] {
			return nil, nil, fmt.Errorf("rerank local: no es una permutación válida")
		}
		seen[i] = true
	}
	scores := make([]float64, len(idx))
	for i := range idx {
		scores[i] = float64(len(idx)-i) / float64(len(idx))
	}
	return idx, scores, nil
}

// GenerateVideo asks the video-generation slot for one video
// (POST /videos, the endpoint OpenRouter's catalog publishes).
// Video generation is asynchronous on most providers: the answer
// may be a job id/status instead of a finished URL, and Chase
// declares exactly that instead of pretending it is done.
func (c *Client) GenerateVideo(prompt string) (string, error) {
	return c.GenerateVideoContext(context.Background(), prompt)
}

// GenerateVideoContext es GenerateVideo con el contexto del
// llamador (la cancelación del turno y el plazo del slot
// acotan la llamada; el trabajo asíncrono del proveedor, una
// vez aceptado, sigue su curso en el servidor).
func (c *Client) GenerateVideoContext(ctx context.Context, prompt string) (string, error) {
	ep, _ := c.auxEndpoint(AuxVideoGeneration)
	data, _, err := c.auxPostContext(ctx, AuxVideoGeneration, "/videos", map[string]any{
		"model": ep.Model, "prompt": prompt,
	})
	if err != nil {
		return "", err
	}
	var r struct {
		ID     string `json:"id"`
		Status string `json:"status"`
		URL    string `json:"url"`
		Data   []struct {
			URL string `json:"url"`
		} `json:"data"`
	}
	if json.Unmarshal(data, &r) != nil {
		return "", fmt.Errorf("respuesta de video ilegible")
	}
	if r.URL != "" {
		return r.URL, nil
	}
	if len(r.Data) > 0 && r.Data[0].URL != "" {
		return r.Data[0].URL, nil
	}
	if r.ID != "" {
		st := r.Status
		if st == "" {
			st = "en proceso"
		}
		return fmt.Sprintf("trabajo de video %s (%s): la API lo genera en segundo plano, todavía no es un enlace", r.ID, st), nil
	}
	return "", fmt.Errorf("respuesta de video sin enlace ni trabajo")
}
