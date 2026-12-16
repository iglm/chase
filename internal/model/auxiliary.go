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
	AuxText          AuxClass = "text"
	AuxVision        AuxClass = "vision"
	AuxImage         AuxClass = "image"
	AuxVideo         AuxClass = "video"
	AuxSpeech        AuxClass = "speech"
	AuxTranscription AuxClass = "transcription"
	AuxEmbeddings    AuxClass = "embeddings"
	AuxDecision      AuxClass = "decision"
	AuxRerank        AuxClass = "rerank"
	AuxAudioDecision AuxClass = "audio_decision"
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
				base = c.BaseURL
				if key == "" {
					key = c.APIKey // same API as primary: same key
				}
			}
			if modelID == "" && d.autoDaily {
				modelID, slot.Auto = c.Cheap, true
			}
			slot.Model, slot.BaseURL = modelID, base
			slot.Enabled, slot.Timeout, slot.MaxInputRunes, slot.MaxOutputTokens, slot.ConfigError = auxGuardrails(slot.Env)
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
	in := strings.Join(m.InputModalities, " ")
	out := strings.Join(m.OutputModalities, " ")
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
	if strings.Contains(in, "image") || strings.Contains(in, "file") {
		add(AuxVision)
	}
	if strings.Contains(in, "video") {
		add(AuxVideo)
	}
	if strings.Contains(out, "image") {
		add(AuxImage)
	}
	if strings.Contains(out, "audio") || strings.Contains(out, "speech") ||
		strings.Contains(id, "tts") || strings.Contains(id, "text-to-speech") {
		add(AuxSpeech)
	}
	if strings.Contains(in, "audio") && strings.Contains(out, "text") ||
		strings.Contains(id, "whisper") || strings.Contains(id, "transcribe") ||
		strings.Contains(id, "speech-to-text") || strings.Contains(id, "stt") {
		add(AuxTranscription)
	}
	if strings.Contains(id, "embed") {
		add(AuxEmbeddings)
	}
	if strings.Contains(id, "rerank") {
		add(AuxRerank)
	}
	if strings.Contains(in, "text") && strings.Contains(out, "text") {
		add(AuxText)
	}
	if strings.Contains(in, "audio") && (strings.Contains(id, "decision") || strings.Contains(id, "classif") || strings.Contains(id, "moderation")) {
		add(AuxAudioDecision)
	}
	if strings.Contains(id, "decision") || strings.Contains(id, "classif") ||
		strings.Contains(id, "moderation") {
		add(AuxDecision)
	}
	return classes
}

// AskAux runs one chat-shaped auxiliary call (vision/video/
// decision) on its slot. Local tools first: callers must only
// reach here when the deterministic local path cannot answer.
func (c *Client) AskAux(class AuxClass, system, user string, maxOutput int) (string, int, int, error) {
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
	answer, inTok, outTok, err := c.askOne(ep, system, user, maxOutput)
	if err == nil {
		c.LastUsed = ep.Model + "@aux-" + string(class)
	}
	return answer, inTok, outTok, err
}

func (c *Client) auxPost(class AuxClass, path string, payload any) ([]byte, string, error) {
	ep, slot := c.auxEndpoint(class)
	if !slot.Configured {
		return nil, "", fmt.Errorf("modelo auxiliar de %s sin configurar: pon %s en chase.env o dime /model %s <número>", class, slot.Env, class)
	}
	body, _ := json.Marshal(payload)
	ctx, cancel := context.WithTimeout(context.Background(), slot.Timeout)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodPost,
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
	httpc := c.HTTP
	if httpc == nil {
		httpc = httpx.Client(slot.Timeout)
	}
	resp, err := httpc.Do(req)
	if err != nil {
		return nil, "", err
	}
	defer resp.Body.Close()
	data, _ := io.ReadAll(io.LimitReader(resp.Body, 32<<20))
	if resp.StatusCode != http.StatusOK {
		return nil, "", &statusError{resp.StatusCode, string(data[:min(len(data), 300)])}
	}
	c.LastUsed = ep.Model + "@aux-" + string(class)
	return data, resp.Header.Get("Content-Type"), nil
}

// Embed returns one vector per input text from the embeddings
// slot (POST /embeddings). Local BM25/semantic memory stays the
// first path; this is for when the owner configured a real
// embeddings model on purpose.
func (c *Client) Embed(texts []string) ([][]float64, int, error) {
	ep, _ := c.auxEndpoint(AuxEmbeddings)
	data, _, err := c.auxPost(AuxEmbeddings, "/embeddings",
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
	ep, _ := c.auxEndpoint(AuxSpeech)
	if voice == "" {
		voice = "alloy"
	}
	return c.auxPost(AuxSpeech, "/audio/speech", map[string]any{
		"model": ep.Model, "input": text, "voice": voice,
	})
}

// GenerateImage asks the image slot for one image
// (POST /images/generations) and returns its URL or base64 data.
func (c *Client) GenerateImage(prompt string) (string, error) {
	ep, _ := c.auxEndpoint(AuxImage)
	data, _, err := c.auxPost(AuxImage, "/images/generations",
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
	ep, _ := c.auxEndpoint(AuxRerank)
	data, _, err := c.auxPost(AuxRerank, "/rerank", map[string]any{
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
