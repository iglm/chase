// Package voice turns voice notes into text cheaply and safely, and
// carries the trust/group guards that decide what that text (or any
// forwarded, quoted or group content) is allowed to do.
//
// Flow for a voice note, in this order, always:
//
//  1. Validate size and duration BEFORE any network call
//     (MaxBytes, MaxDuration). An oversized or overlong note costs
//     zero STT calls and zero model tokens: it is rejected locally
//     with a plain-language explanation.
//  2. Transcribe with an OpenAI-compatible speech-to-text endpoint
//     (POST {base}/audio/transcriptions, multipart). One small,
//     fixed-price-per-minute call; no chat model involved.
//  3. Echo back "Entendí: ..." so the sender sees exactly what was
//     heard before anything acts on it.
//  4. Hand the transcript to the deterministic 0-token router first
//     (see Process and RouteFunc). Only a transcript the router does
//     not handle may go on to a model, exactly like typed text.
//
// Configuration comes from the environment only; keys never live in
// files, chat or error messages:
//
//   - CHASE_STT_BASE: STT base URL. Default: CHASE_API_BASE if set,
//     else OpenRouter (the suggested preset in internal/model);
//     an existing legacy key alone keeps its legacy base silently.
//     The endpoint called is {base}/audio/transcriptions.
//   - CHASE_STT_MODEL: STT model name (default "whisper-1").
//   - CHASE_STT_KEY: STT API key. Fallback: the key matching the
//     configured base (OpenRouter key for OpenRouter, legacy key
//     only for a legacy base), then CHASE_API_KEY. A key is never
//     sent to a different host than the one it belongs to.
//   - CHASE_STT_LANGUAGE: optional language hint (default "es";
//     set the field directly to "" to let the STT auto-detect).
//
// Every error returned to a caller is plain Spanish meant to be shown
// to the user as-is: no HTTP status codes, no response bodies, no
// URLs, no keys. Callers that need to branch use errors.Is against
// the sentinel errors below.
package voice

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/textproto"
	"os"
	"path"
	"strings"
	"time"
)

// Hard local limits, checked before transcription. They exist to cap
// cost and latency: a voice note longer or heavier than this is a
// file, not a message, and the owner can split it or type instead.
const (
	// MaxBytes is the largest voice note accepted: 20 MiB (the
	// Telegram Bot API download ceiling; M-328 owner-first).
	MaxBytes = 20 << 20
	// MaxDuration is the longest voice note accepted: 15 minutes,
	// by declared duration when the platform reports one, else by
	// the size-based estimate in EstimateDuration.
	MaxDuration = 15 * time.Minute
	// AssumedBitrateBps is the bitrate assumed when neither a
	// declared duration nor a known bitrate is available. 64 kbps
	// is above typical Opus voice-note rates (16–32 kbps), so a
	// genuine 3-minute note passes, while a multi-megabyte file
	// of unknown length is rejected instead of billed blind.
	AssumedBitrateBps = 64_000
)

// Sentinel errors. Their text is already plain language for the
// user; wrapped detail, when present, is equally plain.
var (
	ErrEmpty          = errors.New("la nota de voz llegó vacía")
	ErrTooLarge       = errors.New("la nota de voz es demasiado pesada: el máximo es 20 MB, grábala más corta o mándala en partes")
	ErrTooLong        = errors.New("la nota de voz es demasiado larga: el máximo es 15 minutos, mándala en partes más cortas")
	ErrNotConfigured  = errors.New("la transcripción de notas de voz no está configurada todavía")
	ErrUnauthorized   = errors.New("el servicio de transcripción no aceptó la clave configurada; hay que revisar la configuración")
	ErrRateLimited    = errors.New("el servicio de transcripción está ocupado o llegó a su límite; espera un momento y reinténtalo")
	ErrUnavailable    = errors.New("no pude conectarme con el servicio de transcripción; revisa la conexión y reinténtalo")
	ErrUnintelligible = errors.New("no se entendió la nota de voz; grábala de nuevo, más cerca y sin ruido de fondo")
	ErrRejected       = errors.New("el servicio de transcripción no pudo procesar esa nota de voz; prueba grabándola de nuevo")
)

// Note is one voice note as downloaded by a connector (Telegram,
// WhatsApp, APK). Connectors must cap the download itself (see
// ReadLimited) so a huge file never lands in memory; Validate then
// re-checks everything before any STT call.
type Note struct {
	Audio       []byte
	Filename    string // e.g. "voice.ogg"; sanitized before sending
	ContentType string // e.g. "audio/ogg"; optional
	// DeclaredDuration is the duration the platform reports
	// (Telegram voice.duration, WhatsApp seconds). Zero = unknown,
	// in which case duration is estimated from size and bitrate.
	DeclaredDuration time.Duration
	// BitrateBps refines the estimate when the codec rate is known.
	// Zero = AssumedBitrateBps. Ignored when DeclaredDuration > 0.
	BitrateBps int
}

// EstimateDuration estimates playing time from size and bitrate.
// A non-positive bitrate falls back to AssumedBitrateBps.
func EstimateDuration(sizeBytes int64, bitrateBps int) time.Duration {
	if sizeBytes <= 0 {
		return 0
	}
	if bitrateBps <= 0 {
		bitrateBps = AssumedBitrateBps
	}
	return time.Duration(float64(sizeBytes) * 8 / float64(bitrateBps) * float64(time.Second))
}

// Duration returns the duration Validate will judge: the declared
// one when present, else the estimate.
func (n Note) Duration() time.Duration {
	if n.DeclaredDuration > 0 {
		return n.DeclaredDuration
	}
	return EstimateDuration(int64(len(n.Audio)), n.BitrateBps)
}

// Validate applies the local size/duration gate. It runs before any
// network or model spend, and its errors are ready to show the user.
func Validate(n Note) error {
	if len(n.Audio) == 0 {
		return ErrEmpty
	}
	if len(n.Audio) > MaxBytes {
		return ErrTooLarge
	}
	if n.DeclaredDuration < 0 {
		return ErrUnintelligible
	}
	if n.Duration() > MaxDuration {
		return ErrTooLong
	}
	return nil
}

// ReadLimited reads a voice-note download with a hard cap of
// MaxBytes: one byte more and it fails with ErrTooLarge without
// buffering the rest. Connectors wrap the platform download in this.
func ReadLimited(r io.Reader) ([]byte, error) {
	b, err := io.ReadAll(io.LimitReader(r, MaxBytes+1))
	if err != nil {
		return nil, ErrUnavailable
	}
	if len(b) > MaxBytes {
		return nil, ErrTooLarge
	}
	if len(b) == 0 {
		return nil, ErrEmpty
	}
	return b, nil
}

// Doer is the injectable HTTP seam: *http.Client satisfies it, and
// tests substitute httptest servers or failing stubs.
type Doer interface {
	Do(*http.Request) (*http.Response, error)
}

// Config is the STT endpoint configuration. Build it with FromEnv
// in production; construct it directly in tests.
type Config struct {
	BaseURL  string // e.g. https://openrouter.ai/api/v1 (no trailing slash needed)
	Model    string // e.g. whisper-1
	APIKey   string // secret: never logged, never in errors
	Language string // optional hint, e.g. "es"; "" = auto-detect
}

// String redacts the key so a stray %v of the config cannot leak it.
func (c Config) String() string {
	key := "sin clave"
	if c.APIKey != "" {
		key = "clave configurada"
	}
	return fmt.Sprintf("voice.Config{BaseURL:%s Model:%s Language:%s %s}",
		c.BaseURL, c.Model, c.Language, key)
}

// Configured reports whether transcription can be attempted at all.
// A whitespace-only key (a paste accident in the env file) counts
// as missing, so the user gets ErrNotConfigured instead of a
// confusing provider rejection.
func (c Config) Configured() bool {
	return strings.TrimSpace(c.BaseURL) != "" &&
		strings.TrimSpace(c.Model) != "" &&
		strings.TrimSpace(c.APIKey) != ""
}

// FromEnv reads CHASE_STT_BASE / CHASE_STT_MODEL / CHASE_STT_KEY
// (with the base-matched key fallbacks on the package). It never
// fails: an unconfigured result simply makes Transcribe return
// ErrNotConfigured, so voice notes degrade to a clear message
// instead of breaking the connector.
func FromEnv() Config {
	base := os.Getenv("CHASE_STT_BASE")
	if base == "" {
		base = os.Getenv("CHASE_MODEL_TRANSCRIPTION_BASE")
	}
	if base == "" {
		base = os.Getenv("CHASE_API_BASE")
	}
	if base == "" {
		if os.Getenv("OPENROUTER_API_KEY") == "" && os.Getenv("CHASE_API_KEY") == "" && os.Getenv("SEVENAPI_API_KEY") != "" {
			base = "https://7api.st/v1" // existing legacy config only
		} else {
			base = "https://openrouter.ai/api/v1"
		}
	}
	key := os.Getenv("CHASE_STT_KEY")
	if key == "" {
		key = os.Getenv("CHASE_MODEL_TRANSCRIPTION_KEY")
	}
	if key == "" && strings.Contains(base, "openrouter.ai") {
		key = os.Getenv("OPENROUTER_API_KEY")
	}
	if key == "" && strings.Contains(base, "7api.st") {
		key = os.Getenv("SEVENAPI_API_KEY")
	}
	if key == "" {
		key = os.Getenv("CHASE_API_KEY")
	}
	model := os.Getenv("CHASE_STT_MODEL")
	if model == "" {
		// Auxiliary-models slot (Hermes-style classes): the
		// transcription class is the same slot, one name.
		model = os.Getenv("CHASE_MODEL_TRANSCRIPTION")
	}
	if model == "" {
		model = "whisper-1"
	}
	lang := os.Getenv("CHASE_STT_LANGUAGE")
	if lang == "" {
		lang = "es"
	}
	return Config{
		BaseURL:  strings.TrimRight(base, "/"),
		Model:    model,
		APIKey:   key,
		Language: lang,
	}
}

// Client transcribes voice notes against one STT endpoint.
type Client struct {
	Config Config
	// HTTP is injectable for tests; nil means a default client
	// with a 60-second timeout (a 3-minute note transcribes in
	// seconds; longer means something is stuck).
	HTTP Doer
}

// New builds a Client from the environment.
func New() *Client { return &Client{Config: FromEnv()} }

func (c *Client) doer() Doer {
	if c.HTTP != nil {
		return c.HTTP
	}
	return &http.Client{Timeout: 60 * time.Second}
}

// Transcribe validates the note locally, then calls the
// OpenAI-compatible /audio/transcriptions endpoint (multipart form:
// file, model, response_format=json, language when set) and returns
// the transcript text. All failures are plain-language errors; the
// HTTP status, body, URL and key never reach the caller.
func (c *Client) Transcribe(ctx context.Context, n Note) (string, error) {
	text, err := c.transcribeOnce(ctx, n)
	if err == nil {
		return text, nil
	}
	// Reintento automático (Lucas, 2026-12-19): una nota rechazada
	// o un fallo transitorio no se devuelve al usuario a la primera.
	// La segunda vez va con nombre/tipo normalizados, que es lo que
	// varios endpoints exigen para ogg/opus de Telegram/WhatsApp.
	// Sin reintento si falta configuración, la clave no sirve o la
	// nota es inválida: eso no se arregla repitiendo.
	switch err {
	case ErrRejected, ErrUnavailable, ErrUnintelligible:
		n2 := n
		n2.Filename = "nota-de-voz.ogg"
		n2.ContentType = "audio/ogg"
		if text2, err2 := c.transcribeOnce(ctx, n2); err2 == nil {
			return text2, nil
		}
	}
	return "", err
}

func (c *Client) transcribeOnce(ctx context.Context, n Note) (string, error) {
	if err := Validate(n); err != nil {
		return "", err
	}
	if !c.Config.Configured() {
		return "", ErrNotConfigured
	}

	var body bytes.Buffer
	mw := multipart.NewWriter(&body)
	hdr := make(textproto.MIMEHeader)
	hdr.Set("Content-Disposition", fmt.Sprintf(
		`form-data; name="file"; filename="%s"`, safeFilename(n.Filename)))
	ct := safeContentType(n.ContentType)
	hdr.Set("Content-Type", ct)
	part, err := mw.CreatePart(hdr)
	if err != nil {
		return "", ErrRejected
	}
	if _, err := part.Write(n.Audio); err != nil {
		return "", ErrRejected
	}
	if err := mw.WriteField("model", strings.TrimSpace(c.Config.Model)); err != nil {
		return "", ErrRejected
	}
	if err := mw.WriteField("response_format", "json"); err != nil {
		return "", ErrRejected
	}
	if lang := strings.TrimSpace(c.Config.Language); lang != "" {
		if err := mw.WriteField("language", lang); err != nil {
			return "", ErrRejected
		}
	}
	if err := mw.Close(); err != nil {
		return "", ErrRejected
	}

	url := strings.TrimRight(strings.TrimSpace(c.Config.BaseURL), "/") + "/audio/transcriptions"
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, &body)
	if err != nil {
		return "", ErrNotConfigured
	}
	req.Header.Set("Content-Type", mw.FormDataContentType())
	req.Header.Set("Authorization", "Bearer "+strings.TrimSpace(c.Config.APIKey))

	resp, err := c.doer().Do(req)
	if err != nil {
		if ctx.Err() != nil {
			return "", ErrUnavailable
		}
		return "", ErrUnavailable
	}
	defer resp.Body.Close()
	// A transcript of a 3-minute note is a few KB; cap the read so a
	// misbehaving endpoint cannot flood memory.
	raw, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return "", ErrUnavailable
	}
	switch {
	case resp.StatusCode == http.StatusOK:
		// fall through to parsing
	case resp.StatusCode == http.StatusUnauthorized || resp.StatusCode == http.StatusForbidden:
		return "", ErrUnauthorized
	case resp.StatusCode == http.StatusRequestEntityTooLarge:
		return "", ErrTooLarge
	case resp.StatusCode == http.StatusTooManyRequests:
		return "", ErrRateLimited
	case resp.StatusCode >= 500:
		return "", ErrUnavailable
	default:
		return "", ErrRejected
	}
	var out struct {
		Text string `json:"text"`
	}
	if err := json.Unmarshal(raw, &out); err != nil {
		return "", ErrRejected
	}
	text := strings.TrimSpace(out.Text)
	if text == "" {
		return "", ErrUnintelligible
	}
	return text, nil
}

// safeFilename strips any path and header-breaking characters from
// a platform-supplied filename, defaulting to a voice-note name.
func safeFilename(name string) string {
	name = path.Base(strings.ReplaceAll(strings.TrimSpace(name), "\\", "/"))
	name = strings.Map(func(r rune) rune {
		if r == '"' || r == '\r' || r == '\n' || r < 0x20 {
			return '_'
		}
		return r
	}, name)
	if name == "" || name == "." || name == "/" {
		return "nota-de-voz.ogg"
	}
	return name
}

// safeContentType accepts only a plain "type/subtype" media type
// (parameters like "; codecs=opus" allowed). Anything else —
// header-breaking characters, spaces, a pasted URL — degrades to
// application/octet-stream instead of reaching the multipart part.
func safeContentType(ct string) string {
	ct = strings.TrimSpace(ct)
	base, _, _ := strings.Cut(ct, ";")
	typ, sub, ok := strings.Cut(strings.TrimSpace(base), "/")
	if !ok || typ == "" || sub == "" || strings.Contains(sub, "/") {
		return "application/octet-stream"
	}
	for _, part := range []string{typ, sub} {
		for _, r := range part {
			switch {
			case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9':
			case strings.ContainsRune("!#$&^_.+-", r):
			default:
				return "application/octet-stream"
			}
		}
	}
	if strings.ContainsAny(ct, "\r\n") {
		return "application/octet-stream"
	}
	return ct
}

// MaxEchoRunes caps the confirmation line. A 3-minute note is a
// few hundred words; an endpoint returning far more than this is
// misbehaving, and echoing it whole would flood the chat. The
// transcript itself is untouched — only the echo is capped, and
// the cut is declared with "…".
const MaxEchoRunes = 600

// Echo renders the confirmation shown to the sender before anything
// acts on a transcript: "Entendí: ..." on one clean line, so a
// mishearing is visible and correctable immediately.
func Echo(transcript string) string {
	clean := strings.Join(strings.Fields(transcript), " ")
	if clean == "" {
		return "Entendí: (nada; la nota llegó sin palabras claras)"
	}
	if r := []rune(clean); len(r) > MaxEchoRunes {
		clean = strings.TrimSpace(string(r[:MaxEchoRunes])) + "…"
	}
	return "Entendí: " + clean
}

// RouteFunc is the deterministic 0-token router seam. The agent
// wires it to internal/router (Router.Route) so a transcribed
// "¿qué hora es?" costs no model tokens, exactly like typed text.
// handled=false means the transcript still needs the model.
type RouteFunc func(transcript string) (answer string, handled bool)

// Outcome is the result of processing one voice note: what was
// heard, the echo to show first, and the router's answer when the
// deterministic router handled it (Handled=true, 0 model tokens).
type Outcome struct {
	Transcript string
	Echo       string
	Answer     string // router answer; empty when !Handled
	Handled    bool   // true = answered by the router, no model
}

// Process runs the full cheap path: validate, transcribe, echo,
// then try the 0-token router. When Handled is false the caller
// sends Echo first and then treats Transcript like a typed message
// for the model path. A nil route simply never handles.
func (c *Client) Process(ctx context.Context, n Note, route RouteFunc) (Outcome, error) {
	text, err := c.Transcribe(ctx, n)
	if err != nil {
		return Outcome{}, err
	}
	out := Outcome{Transcript: text, Echo: Echo(text)}
	if route != nil {
		if answer, handled := route(text); handled {
			out.Answer, out.Handled = answer, true
		}
	}
	return out, nil
}
