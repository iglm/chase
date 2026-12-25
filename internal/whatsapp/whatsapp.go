// Package whatsapp is Chase's WhatsApp channel: a webhook receiver
// with a phone-number allowlist that fails closed, private chats
// only, and two send transports chosen by environment:
//
//   - Official WhatsApp Cloud API (Meta): needs a Meta app, a phone
//     number ID and an access token. The durable, ban-safe route.
//   - Evolution API with a SEPARATE instance and number: unofficial,
//     QR-paired, ban risk. Never reuse Raquel's instance/number:
//     two agents answering the same chats would duplicate replies
//     and fight over the session.
//
// Credentials come from the environment only. Without an allowlist
// nobody gets a reply and no model tokens are spent. Without send
// credentials the channel still receives, routes deterministically
// and logs, which is how it is tested before a number exists.
package whatsapp

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/iglm/chase/internal/httpx"
	"io"
	"log"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/iglm/chase/internal/agent"
	"github.com/iglm/chase/internal/canal"
	"github.com/iglm/chase/internal/efectos"
	"github.com/iglm/chase/internal/reinicio"
	"github.com/iglm/chase/internal/voice"
)

// Config from the environment only.
type Config struct {
	Addr           string // default 127.0.0.1:18123 (localhost; expose via reverse proxy)
	AllowedNumbers map[string]bool
	OwnerNumbers   map[string]bool // CHASE_WHATSAPP_OWNER_NUMBERS; vacío = la allowlist es del dueño
	VerifyToken    string          // Cloud API webhook verification
	AppSecret      string          // REQUIRED for Cloud API: X-Hub-Signature-256 check
	// WebhookSecret is the explicit Evolution-mode alternative: a
	// shared secret Evolution must send in X-Chase-Webhook-Secret.
	// Without AppSecret and without this (plus Evolution configured)
	// the webhook fails closed: knowing the URL is not enough.
	WebhookSecret string
	AccessToken   string // Cloud API send
	PhoneNumberID string // Cloud API send
	EvolutionURL  string // e.g. http://127.0.0.1:8080
	EvolutionInst string
	EvolutionKey  string
	GraphBase     string // default https://graph.facebook.com/v21.0
	HTTP          *http.Client
	FilitaPath    string // persist queued text jobs across restarts (0600)
	// ReplayWindow bounds how old (or future-dated) a message
	// timestamp may be and still be answered: a webhook replayed
	// hours later must not spend tokens or re-send replies.
	// 0 = DefaultReplayWindow, negative = check disabled.
	ReplayWindow time.Duration
}

// DefaultReplayWindow is generous for webhook retries and clock
// skew, far too short for a captured-payload replay.
const DefaultReplayWindow = 10 * time.Minute

// FromEnv reads CHASE_WHATSAPP_* variables. Secrets never live in files.
func FromEnv() Config {
	addr := os.Getenv("CHASE_WHATSAPP_ADDR")
	if addr == "" {
		addr = "127.0.0.1:18123"
	}
	return Config{
		Addr:           addr,
		AllowedNumbers: ParseAllowedNumbers(os.Getenv("CHASE_WHATSAPP_ALLOWED_NUMBERS")),
		OwnerNumbers:   ParseAllowedNumbers(os.Getenv("CHASE_WHATSAPP_OWNER_NUMBERS")),
		VerifyToken:    os.Getenv("CHASE_WHATSAPP_VERIFY_TOKEN"),
		AppSecret:      os.Getenv("CHASE_WHATSAPP_APP_SECRET"),
		WebhookSecret:  os.Getenv("CHASE_WHATSAPP_WEBHOOK_SECRET"),
		AccessToken:    os.Getenv("CHASE_WHATSAPP_ACCESS_TOKEN"),
		PhoneNumberID:  os.Getenv("CHASE_WHATSAPP_PHONE_NUMBER_ID"),
		EvolutionURL:   strings.TrimRight(os.Getenv("CHASE_WHATSAPP_EVOLUTION_URL"), "/"),
		EvolutionInst:  os.Getenv("CHASE_WHATSAPP_EVOLUTION_INSTANCE"),
		EvolutionKey:   os.Getenv("CHASE_WHATSAPP_EVOLUTION_APIKEY"),
		GraphBase:      "https://graph.facebook.com/v21.0",
		HTTP:           httpx.Client(30 * time.Second),
		FilitaPath:     os.Getenv("CHASE_WHATSAPP_FILITA_PATH"),
	}
}

// Digits keeps only digits: "+57 300 123 4567" -> "573001234567".
func Digits(s string) string {
	var b strings.Builder
	for _, r := range s {
		if r >= '0' && r <= '9' {
			b.WriteRune(r)
		}
	}
	return b.String()
}

// ParseAllowedNumbers parses comma-separated numbers. Empty = nobody.
func ParseAllowedNumbers(s string) map[string]bool {
	out := map[string]bool{}
	for _, p := range strings.Split(s, ",") {
		if d := Digits(p); d != "" {
			out[d] = true
		}
	}
	return out
}

func (c Config) Allowed(number string) bool { return c.AllowedNumbers[Digits(number)] }

// Owner: con lista de dueños explícita manda ella; sin ella, la
// allowlist histórica es la del dueño.
func (c Config) Owner(number string) bool {
	if len(c.OwnerNumbers) > 0 {
		return c.OwnerNumbers[Digits(number)]
	}
	return c.Allowed(number)
}

// Sender delivers one reply. Injectable for tests.
type Sender interface {
	Send(number, text string) error
}

type logSender struct{ log *log.Logger }

func (s logSender) Send(number, text string) error {
	s.log.Printf("sin transporte de envío configurado; respuesta para %s (%d chars) solo registrada", number, len(text))
	return nil
}

// Channel wires the webhook to the shared agent core.
type Channel struct {
	cfg    Config
	agent  *agent.Agent
	Sender Sender           // nil = pick transport from config
	Now    func() time.Time // injectable for tests
	log    *log.Logger
	mu     sync.Mutex
	seen   map[string]bool
	order  []string
	filita *agent.Filita
	// efectos es el WAL de efectos externos (Frente B): cada
	// trozo se asienta antes de enviarse; un error ambiguo no
	// se reintenta a ciegas y queda en cuarentena visible.
	efectos *efectos.Store
	// Backpressure del webhook (P1): cupo adquirido ANTES de
	// atender cada mensaje; saturado, el webhook responde 503 y
	// el transporte reintenta, en vez de acumular goroutines.
	handleMu  sync.Mutex
	handleSem chan struct{}
	handleCap int // 0 = 16 (pruebas lo bajan)
	handleWG  sync.WaitGroup
	// Contexto real del Run: envíos, documentos y voz lo usan.
	ctxMu  sync.RWMutex
	runCtx context.Context
}

func (ch *Channel) ctx() context.Context {
	ch.ctxMu.RLock()
	defer ch.ctxMu.RUnlock()
	if ch.runCtx != nil {
		return ch.runCtx
	}
	return context.Background()
}

// ctxMision compone misión (Frente A) + canal (Frente C).
func (ch *Channel) ctxMision(mision context.Context) context.Context {
	ctx, cancel := context.WithCancel(mision)
	stop := context.AfterFunc(ch.ctx(), cancel)
	context.AfterFunc(ctx, func() { stop() })
	return ctx
}

func (ch *Channel) setCtx(ctx context.Context) {
	ch.ctxMu.Lock()
	ch.runCtx = ctx
	ch.ctxMu.Unlock()
}

func (ch *Channel) sem() chan struct{} {
	ch.handleMu.Lock()
	defer ch.handleMu.Unlock()
	if ch.handleSem == nil {
		n := ch.handleCap
		if n <= 0 {
			n = 16
		}
		ch.handleSem = make(chan struct{}, n)
	}
	return ch.handleSem
}

// handleOne atiende un mensaje con cupo, recover y contabilidad
// para que Run espere a los que estén en curso. false = sin cupo
// (el webhook responde 503 y el transporte reintenta).
func (ch *Channel) handleOne(ctx context.Context, m Message) (ok bool) {
	sem := ch.sem()
	select {
	case sem <- struct{}{}:
		ok = true // aceptado: un panic contenido no es «sin cupo»
	case <-ctx.Done():
		return false
	}
	ch.handleWG.Add(1)
	defer ch.handleWG.Done()
	defer func() { <-sem }()
	defer func() {
		if r := recover(); r != nil {
			ch.log.Printf("panic atendiendo numero=%s: %v", m.From, r)
		}
	}()
	ch.Handle(m)
	return ok
}

func (ch *Channel) now() time.Time {
	if ch.Now != nil {
		return ch.Now()
	}
	return time.Now()
}

// fresh applies the replay window when the message carries a
// timestamp. No timestamp = cannot judge, message passes (the
// allowlist and dedup still guard it).
func (ch *Channel) fresh(m Message) bool {
	if m.Timestamp <= 0 || ch.cfg.ReplayWindow < 0 {
		return true
	}
	window := ch.cfg.ReplayWindow
	if window == 0 {
		window = DefaultReplayWindow
	}
	skew := ch.now().Sub(time.Unix(m.Timestamp, 0))
	return skew <= window && skew >= -window
}

func New(cfg Config, a *agent.Agent) *Channel {
	// Persistence by default, like Telegram: queued text jobs live
	// next to the ledger and resume after a restart. An explicit
	// FilitaPath (CHASE_WHATSAPP_FILITA_PATH) still wins.
	if cfg.FilitaPath == "" && a != nil && a.LedgerPath != "" {
		cfg.FilitaPath = filepath.Join(filepath.Dir(a.LedgerPath), "whatsapp-filita.json")
	}
	ch := &Channel{cfg: cfg, agent: a, log: log.New(os.Stderr, "chase-whatsapp ", log.LstdFlags), seen: map[string]bool{}}
	// WAL de efectos junto a la filita (mismo directorio durable).
	if cfg.FilitaPath != "" {
		if ef, err := efectos.Open(filepath.Join(filepath.Dir(cfg.FilitaPath), "whatsapp-efectos"), efectos.Options{}); err == nil {
			ch.efectos = ef
			if cuarentena, err := ef.Cuarentena(); err == nil && len(cuarentena) > 0 {
				ch.log.Printf("efectos inciertos en cuarentena al arrancar: %d (chase efectos cuarentena)", len(cuarentena))
			}
		} else {
			ch.log.Printf("registro de efectos no disponible (%v): envío sin protección contra duplicado", err)
		}
	}
	// Filita tipo persona (Lucas 2026-12-16): una misión larga no
	// bloquea el webhook ni deja la siguiente petición sin acuse.
	ch.filita = agent.NewFilita(a, cfg.FilitaPath, func(chat string, rep agent.Reply) {
		if rep.Route != "filita" {
			ch.log.Printf("numero=%s ruta=%s tokens=%d+%d", chat, rep.Route, rep.Input, rep.Output)
		}
		if err := ch.sendReplyCompleta(chat, rep); err != nil {
			ch.log.Printf("send numero=%s: %v", chat, err)
		}
	})
	return ch
}

func (ch *Channel) sender() Sender {
	if ch.Sender != nil {
		return ch.Sender
	}
	if ch.cfg.AccessToken != "" && ch.cfg.PhoneNumberID != "" {
		return cloudSender{cfg: ch.cfg, ctx: ch.ctx()}
	}
	if ch.cfg.EvolutionURL != "" && ch.cfg.EvolutionInst != "" {
		return evolutionSender{cfg: ch.cfg, ctx: ch.ctx()}
	}
	return logSender{ch.log}
}

// maxWhatsAppChunk stays under the Cloud API 4096-char text limit
// with room for numbering; Evolution gets the same treatment.
const maxWhatsAppChunk = 3500

// chunkWhatsApp splits a long reply at paragraph/line boundaries
// (rune-safe) so reports are never dropped whole by the API limit.
func chunkWhatsApp(text string) []string {
	runes := []rune(text)
	if len(runes) <= maxWhatsAppChunk {
		return []string{text}
	}
	var chunks []string
	for len(runes) > maxWhatsAppChunk {
		window := runes[:maxWhatsAppChunk]
		cut := -1
		for i := len(window) - 1; i > maxWhatsAppChunk/2; i-- {
			if window[i] == '\n' {
				cut = i
				break
			}
		}
		if cut < 0 {
			cut = maxWhatsAppChunk
		}
		chunks = append(chunks, strings.TrimRight(string(runes[:cut]), "\n"))
		runes = []rune(strings.TrimLeft(string(runes[cut:]), "\n"))
	}
	if len(runes) > 0 {
		chunks = append(chunks, string(runes))
	}
	if len(chunks) > 1 {
		for i := range chunks {
			chunks[i] = fmt.Sprintf("(%d/%d)\n%s", i+1, len(chunks), chunks[i])
		}
	}
	return chunks
}

// errorEnvio clasifica el fallo de transporte para el registro
// de efectos: definitivo = el proveedor rechazó y el mensaje no
// salió (4xx); ambiguo = red/timeout/5xx, pudo haber salido.
type errorEnvio struct {
	msg        string
	definitivo bool
}

func (e *errorEnvio) Error() string { return e.msg }

func esDefinitivo(err error) bool {
	var ee *errorEnvio
	return err != nil && errors.As(err, &ee) && ee.definitivo
}

// sendReply delivers every chunk in order; one failed chunk stops
// the rest and reports, instead of silently losing the tail.
// Cada trozo pasa por el WAL de efectos (Frente B) con identidad
// de esta respuesta: si el desenlace es ambiguo queda en
// cuarentena y el llamador no debe reenviar la respuesta entera
// a ciegas (duplicaría los trozos ya aceptados).
func (ch *Channel) sendReply(number, text string) error {
	respuestaID := efectos.NuevoID("whatsapp")
	for i, chunk := range chunkWhatsApp(text) {
		if ch.efectos == nil {
			if err := ch.sender().Send(number, chunk); err != nil {
				return err
			}
			continue
		}
		ficha := efectos.Ficha{
			ID:          respuestaID + "-" + strconv.Itoa(i),
			Herramienta: "whatsapp.sendText",
			Destino:     Digits(number),
			Resumen:     "trozo de respuesta por WhatsApp",
			ArgsHash:    efectos.HashArgs(Digits(number), chunk),
		}
		_, err := ch.efectos.Execute(ch.ctx(), ficha,
			func(_ context.Context, _ string) (string, error) {
				if err := ch.sender().Send(number, chunk); err != nil {
					if esDefinitivo(err) {
						return "", efectos.Definitivo(err)
					}
					return "", err
				}
				return "aceptado por el transporte", nil
			}, nil)
		if err != nil {
			return err
		}
	}
	return nil
}

type cloudSender struct {
	cfg Config
	ctx context.Context
}

func (s cloudSender) context() context.Context {
	if s.ctx != nil {
		return s.ctx
	}
	return context.Background()
}

func (s cloudSender) Send(number, text string) error {
	body, _ := json.Marshal(map[string]any{
		"messaging_product": "whatsapp", "to": Digits(number),
		"type": "text", "text": map[string]any{"body": text},
	})
	req, err := http.NewRequestWithContext(s.context(), "POST", s.cfg.GraphBase+"/"+s.cfg.PhoneNumberID+"/messages", bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+s.cfg.AccessToken)
	resp, err := s.cfg.HTTP.Do(req)
	if err != nil {
		return &errorEnvio{msg: "cloud api: red caída, desenlace desconocido"}
	}
	defer resp.Body.Close()
	if resp.StatusCode/100 != 2 {
		data, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
		return &errorEnvio{
			msg:        fmt.Sprintf("cloud api %d: %s", resp.StatusCode, data),
			definitivo: resp.StatusCode < 500,
		}
	}
	return nil
}

type evolutionSender struct {
	cfg Config
	ctx context.Context
}

func (s evolutionSender) context() context.Context {
	if s.ctx != nil {
		return s.ctx
	}
	return context.Background()
}

func (s evolutionSender) Send(number, text string) error {
	body, _ := json.Marshal(map[string]any{"number": Digits(number), "text": text})
	req, err := http.NewRequestWithContext(s.context(), "POST", s.cfg.EvolutionURL+"/message/sendText/"+s.cfg.EvolutionInst, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	if s.cfg.EvolutionKey != "" {
		req.Header.Set("apikey", s.cfg.EvolutionKey)
	}
	resp, err := s.cfg.HTTP.Do(req)
	if err != nil {
		return &errorEnvio{msg: "evolution: red caída, desenlace desconocido"}
	}
	defer resp.Body.Close()
	if resp.StatusCode/100 != 2 {
		data, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
		return &errorEnvio{
			msg:        fmt.Sprintf("evolution %d: %s", resp.StatusCode, data),
			definitivo: resp.StatusCode < 500,
		}
	}
	return nil
}

// Message is one normalized inbound text. Timestamp is Unix
// seconds when the transport provides it, 0 when it does not.
type Message struct {
	ID, From, Text string
	Timestamp      int64
	AudioURL       string // Evolution direct URL
	AudioID        string // Cloud API media id
	AudioSeconds   int
	Forwarded      bool
}

// parseTimestamp accepts the shapes transports send: a JSON number,
// a numeric string (Cloud API), or Baileys' {low, high} object.
func parseTimestamp(raw json.RawMessage) int64 {
	if len(raw) == 0 {
		return 0
	}
	var n int64
	if json.Unmarshal(raw, &n) == nil {
		return n
	}
	var s string
	if json.Unmarshal(raw, &s) == nil {
		n, _ = strconv.ParseInt(strings.TrimSpace(s), 10, 64)
		return n
	}
	var obj struct {
		Low int64 `json:"low"`
	}
	if json.Unmarshal(raw, &obj) == nil {
		return obj.Low
	}
	return 0
}

// ParseCloud extracts texts from a WhatsApp Cloud API webhook body.
func ParseCloud(body []byte) []Message {
	var p struct {
		Entry []struct {
			Changes []struct {
				Value struct {
					Messages []struct {
						ID        string          `json:"id"`
						From      string          `json:"from"`
						Timestamp json.RawMessage `json:"timestamp"`
						Text      *struct {
							Body string `json:"body"`
						} `json:"text"`
						Audio *struct {
							ID string `json:"id"`
						} `json:"audio"`
						Image *struct {
							Caption string `json:"caption"`
						} `json:"image"`
						Document *struct {
							Caption  string `json:"caption"`
							Filename string `json:"filename"`
						} `json:"document"`
					} `json:"messages"`
				} `json:"value"`
			} `json:"changes"`
		} `json:"entry"`
	}
	if json.Unmarshal(body, &p) != nil {
		return nil
	}
	var out []Message
	for _, e := range p.Entry {
		for _, c := range e.Changes {
			for _, m := range c.Value.Messages {
				msg := Message{ID: m.ID, From: Digits(m.From), Timestamp: parseTimestamp(m.Timestamp)}
				switch {
				case m.Text != nil && strings.TrimSpace(m.Text.Body) != "":
					msg.Text = strings.TrimSpace(m.Text.Body)
				case m.Audio != nil && m.Audio.ID != "":
					msg.AudioID = m.Audio.ID // voice note: handleVoice downloads via Graph
				case m.Image != nil:
					// Never silence: the caption is the instruction,
					// and Chase says plainly it received a photo.
					msg.Text = strings.TrimSpace("[foto recibida por WhatsApp] " + m.Image.Caption)
				case m.Document != nil:
					msg.Text = strings.TrimSpace("[documento recibido por WhatsApp: " + m.Document.Filename + "] " + m.Document.Caption)
				default:
					continue
				}
				out = append(out, msg)
			}
		}
	}
	return out
}

// ParseEvolution extracts texts from an Evolution API messages.upsert
// body. Groups, status broadcasts and own messages are dropped here.
func ParseEvolution(body []byte) []Message {
	var p struct {
		Event string `json:"event"`
		Data  struct {
			MessageTimestamp json.RawMessage `json:"messageTimestamp"`
			Key              struct {
				RemoteJid string `json:"remoteJid"`
				FromMe    bool   `json:"fromMe"`
				ID        string `json:"id"`
			} `json:"key"`
			Message *struct {
				Conversation        string `json:"conversation"`
				ExtendedTextMessage *struct {
					Text string `json:"text"`
				} `json:"extendedTextMessage"`
				AudioMessage *struct {
					URL     string `json:"url"`
					Seconds int    `json:"seconds"`
				} `json:"audioMessage"`
			} `json:"message"`
		} `json:"data"`
	}
	if json.Unmarshal(body, &p) != nil || p.Data.Message == nil || p.Data.Key.FromMe {
		return nil
	}
	jid := p.Data.Key.RemoteJid
	if !strings.HasSuffix(jid, "@s.whatsapp.net") { // groups/broadcast out
		return nil
	}
	text := p.Data.Message.Conversation
	if text == "" && p.Data.Message.ExtendedTextMessage != nil {
		text = p.Data.Message.ExtendedTextMessage.Text
	}
	msg := Message{ID: p.Data.Key.ID, From: Digits(strings.Split(jid, "@")[0]),
		Text: strings.TrimSpace(text), Timestamp: parseTimestamp(p.Data.MessageTimestamp)}
	if p.Data.Message.AudioMessage != nil {
		msg.AudioURL = p.Data.Message.AudioMessage.URL
		msg.AudioSeconds = p.Data.Message.AudioMessage.Seconds
	}
	if msg.Text == "" && msg.AudioURL == "" {
		return nil
	}
	return []Message{msg}
}

// dedupKey scopes the ID to the sender (Evolution IDs are only
// unique per chat, so a bare ID could eat another sender's real
// message). Without an ID, sender+timestamp+text hash still
// catches a redelivered webhook; without ID or timestamp there is
// nothing safe to dedup on and the message passes.
func dedupKey(m Message) string {
	if m.ID != "" {
		return m.From + "|" + m.ID
	}
	if m.Timestamp > 0 {
		sum := sha256.Sum256([]byte(m.Text))
		return fmt.Sprintf("%s|ts:%d|%x", m.From, m.Timestamp, sum[:8])
	}
	return ""
}

func (ch *Channel) dedup(m Message) bool {
	key := dedupKey(m)
	if key == "" {
		return false
	}
	ch.mu.Lock()
	defer ch.mu.Unlock()
	if ch.seen[key] {
		return true
	}
	ch.seen[key] = true
	ch.order = append(ch.order, key)
	for len(ch.order) > 500 { // bounded memory, like everything in Chase
		delete(ch.seen, ch.order[0])
		ch.order = ch.order[1:]
	}
	return false
}

// Handle applies the replay window and the allowlist before any
// token is spent; strangers never burn dedup slots either, so a
// flood cannot evict the owner's IDs and reopen a replay.
func (ch *Channel) Handle(m Message) {
	if !ch.fresh(m) {
		ch.log.Printf("ignorado numero=%s id=%s (timestamp fuera de ventana, posible replay)", m.From, m.ID)
		return
	}
	if !ch.cfg.Allowed(m.From) {
		ch.log.Printf("ignorado numero=%s (fuera de allowlist)", m.From)
		return
	}
	if ch.dedup(m) {
		return
	}
	if m.Text == "" && (m.AudioURL != "" || m.AudioID != "") {
		ch.filita.SubmitJobContext(m.From, "tu nota de voz", func(ctx context.Context) (agent.Reply, error) {
			ch.handleVoice(ch.ctxMision(ctx), m)
			return agent.Reply{}, nil
		})
		return
	}
	// Bienvenida de 2 opciones (0 tokens): solo ante un saludo
	// pelado de un número ya autorizado; una pregunta real con
	// «hola» adelante sigue al agente sin interposición.
	if !m.Forwarded && canal.EsSaludo(m.Text) {
		_ = ch.sendReply(m.From, canal.Bienvenida)
		return
	}
	if !m.Forwarded && agent.IsOwnerOnlyCommand(m.Text) && !ch.cfg.Owner(m.From) {
		_ = ch.sendReply(m.From, "Eso lo hace solo el dueño 🐶.")
		return
	}
	if m.Forwarded {
		m.Text = voice.FrameUntrusted(voice.SourceForwarded, "whatsapp", m.Text)
	}
	// Filita: devuelve de una; si hay misión en curso, acusa y
	// encola en orden (o resuelve lo rápido/local sin parar).
	ch.filita.Submit(m.From, "whatsapp:"+m.From, m.Text, false)
}

// validSignature fails closed. Cloud API mode requires the app
// secret signature. The only alternative is explicit Evolution
// mode: Evolution configured AND a shared WebhookSecret sent in
// X-Chase-Webhook-Secret (configure that header in Evolution's
// webhook settings). No secret configured = nobody gets in, even
// with an allowed number: the URL alone must never be a credential.
func (ch *Channel) validSignature(body []byte, header string, r *http.Request) bool {
	if ch.cfg.AppSecret != "" {
		mac := hmac.New(sha256.New, []byte(ch.cfg.AppSecret))
		mac.Write(body)
		want := "sha256=" + hex.EncodeToString(mac.Sum(nil))
		return hmac.Equal([]byte(want), []byte(header))
	}
	if ch.cfg.EvolutionURL != "" && ch.cfg.EvolutionInst != "" && ch.cfg.WebhookSecret != "" && r != nil {
		got := r.Header.Get("X-Chase-Webhook-Secret")
		return got != "" && hmac.Equal([]byte(got), []byte(ch.cfg.WebhookSecret))
	}
	return false
}

// Handler exposes /health and /webhook (GET verify + POST events).
func (ch *Channel) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, "ok\n")
	})
	mux.HandleFunc("/webhook", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet: // Cloud API verification handshake
			q := r.URL.Query()
			if ch.cfg.VerifyToken != "" && q.Get("hub.mode") == "subscribe" &&
				hmac.Equal([]byte(q.Get("hub.verify_token")), []byte(ch.cfg.VerifyToken)) {
				fmt.Fprint(w, q.Get("hub.challenge"))
				return
			}
			http.Error(w, "forbidden", http.StatusForbidden)
		case http.MethodPost:
			body, _ := io.ReadAll(io.LimitReader(r.Body, (1<<20)+1))
			if len(body) > 1<<20 {
				http.Error(w, "payload too large", http.StatusRequestEntityTooLarge)
				return
			}
			if !ch.validSignature(body, r.Header.Get("X-Hub-Signature-256"), r) {
				http.Error(w, "bad signature", http.StatusForbidden)
				return
			}
			msgs := ParseCloud(body)
			if len(msgs) == 0 {
				msgs = ParseEvolution(body)
			}
			// Enqueue synchronously, in payload order, BEFORE the
			// 200: Handle only dedups and submits to the filita
			// (which persists queued text), so acking after it
			// never promises work that does not exist yet, and
			// "anota esto" + "bórralo" cannot swap order.
			for _, m := range msgs {
				if !ch.handleOne(r.Context(), m) {
					// Sin cupo o cliente ido: 503 para que el
					// transporte reintente; nada se promete
					// que no quedó encolado.
					w.Header().Set("Retry-After", "1")
					http.Error(w, "ocupado", http.StatusServiceUnavailable)
					return
				}
			}
			w.WriteHeader(http.StatusOK)
		default:
			http.Error(w, "method", http.StatusMethodNotAllowed)
		}
	})
	return mux
}

// Run serves until ctx is cancelled. It binds localhost by default:
// public exposure is a deliberate reverse-proxy step, never a default.
func (ch *Channel) Run(ctx context.Context) error {
	ch.setCtx(ctx)
	ch.avisarReinicio()
	// Webhook de peticiones cortas: timeouts completos y semáforo
	// de concurrencia; apagado con Shutdown (espera a los handlers
	// en curso) en vez de Close, y Run espera además los mensajes
	// que estén atendiéndose.
	srv := httpx.Server(ch.cfg.Addr, ch.Handler(), 32)
	srv.ReadTimeout = 15 * time.Second
	srv.WriteTimeout = 30 * time.Second
	go func() {
		<-ctx.Done()
		shutCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		_ = srv.Shutdown(shutCtx)
	}()
	ch.log.Printf("escuchando en %s, allowlist=%d numeros", ch.cfg.Addr, len(ch.cfg.AllowedNumbers))
	err := srv.ListenAndServe()
	ch.handleWG.Wait()
	if err != nil && err != http.ErrServerClosed {
		return err
	}
	return nil
}

// handleVoice downloads a WhatsApp voice note (hard caps first) and
// runs it through transcription + the natural 0-token router.
func (ch *Channel) handleVoice(ctx context.Context, m Message) {
	if m.AudioSeconds > 180 {
		_ = ch.sendReply(m.From, "🎙️ Esa nota pasa de 3 minutos; mándame una más corta o escríbemelo.")
		return
	}
	url := m.AudioURL
	if url == "" && m.AudioID != "" && ch.cfg.AccessToken != "" {
		req, _ := http.NewRequestWithContext(ctx, "GET", ch.cfg.GraphBase+"/"+m.AudioID, nil)
		req.Header.Set("Authorization", "Bearer "+ch.cfg.AccessToken)
		resp, err := ch.cfg.HTTP.Do(req)
		if err == nil {
			defer resp.Body.Close()
			var meta struct {
				URL string `json:"url"`
			}
			_ = json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&meta)
			url = meta.URL
		}
	}
	if url == "" {
		_ = ch.sendReply(m.From, "🎙️ No pude bajar la nota de voz. Escríbemelo y lo hago igual.")
		return
	}
	if !publicHTTPSURL(url) {
		_ = ch.sendReply(m.From, "🎙️ No pude bajar la nota de voz. Escríbemelo y lo hago igual.")
		return
	}
	req, _ := http.NewRequestWithContext(ctx, "GET", url, nil)
	// The Meta token travels ONLY to Meta hosts. An Evolution
	// payload pointing audioMessage.url elsewhere gets a plain
	// download with no Cloud credential attached.
	if ch.cfg.AccessToken != "" && isMetaHost(url) {
		req.Header.Set("Authorization", "Bearer "+ch.cfg.AccessToken)
	}
	resp, err := ch.audioClient().Do(req)
	if err != nil {
		_ = ch.sendReply(m.From, "🎙️ No pude bajar la nota de voz. Escríbemelo y lo hago igual.")
		return
	}
	defer resp.Body.Close()
	data, err := voice.ReadLimited(resp.Body)
	if err != nil {
		_ = ch.sendReply(m.From, "🎙️ "+err.Error())
		return
	}
	// Clon por misión, igual que el texto de la filita (M-450):
	// el agente base es compartido entre canales y misiones en
	// paralelo; usarlo directo cruzaba contexto de turno,
	// confirmaciones y adjuntos entre notas simultáneas.
	rep, err := ch.agent.CloneForParallelChat().AnswerVoice(ctx, "whatsapp:"+m.From, voice.Note{
		Audio: data, Filename: "nota.ogg", ContentType: "audio/ogg",
		DeclaredDuration: time.Duration(m.AudioSeconds) * time.Second})
	if err != nil {
		_ = ch.sendReply(m.From, "🎙️ No pude responder eso. Escríbemelo y lo hago igual.")
		return
	}
	_ = ch.sendReply(m.From, rep.Text)
}

// isMetaHost reports whether a URL belongs to Meta/WhatsApp media
// infrastructure, the only place the Cloud access token may go.
func isMetaHost(raw string) bool {
	u, err := url.Parse(raw)
	if err != nil || u.Scheme != "https" {
		return false
	}
	host := strings.ToLower(u.Hostname())
	for _, suffix := range []string{".facebook.com", ".fbsbx.com", ".fbcdn.net", ".whatsapp.net"} {
		if strings.HasSuffix(host, suffix) {
			return true
		}
	}
	return host == "facebook.com" || host == "whatsapp.net"
}

// publicHTTPSURL is the SSRF floor for payload-supplied media URLs:
// https only, no loopback/private/link-local IP literals, no
// localhost or .local names. (DNS rebinding beyond this needs a
// dialer-level guard; the token rule above limits the blast radius.)
func publicHTTPSURL(raw string) bool {
	u, err := url.Parse(raw)
	if err != nil || u.Scheme != "https" {
		return false
	}
	host := strings.ToLower(u.Hostname())
	if host == "" || host == "localhost" || strings.HasSuffix(host, ".local") {
		return false
	}
	if ip := net.ParseIP(host); ip != nil {
		return !(ip.IsLoopback() || ip.IsPrivate() || ip.IsLinkLocalUnicast() ||
			ip.IsLinkLocalMulticast() || ip.IsUnspecified())
	}
	return true
}

// audioClient caps redirects and revalidates every hop, so a media
// URL cannot bounce Chase into the LAN.
func (ch *Channel) audioClient() *http.Client {
	base := ch.cfg.HTTP
	if base == nil {
		base = &http.Client{Timeout: 30 * time.Second}
	}
	clone := *base
	clone.CheckRedirect = func(req *http.Request, via []*http.Request) error {
		if len(via) >= 3 {
			return fmt.Errorf("demasiadas redirecciones")
		}
		if !publicHTTPSURL(req.URL.String()) {
			return fmt.Errorf("redirección a destino no público")
		}
		return nil
	}
	return &clone
}

// avisarReinicio consume la marca de /restart y avisa «ya volví»
// al mismo número que lo pidió.
func (ch *Channel) avisarReinicio() {
	if ch.agent == nil || ch.agent.LedgerPath == "" {
		return
	}
	dir := filepath.Dir(ch.agent.LedgerPath)
	m, ok := reinicio.Pendiente(dir)
	if !ok || m.Canal != "whatsapp" {
		return
	}
	reinicio.Consumir(dir)
	_ = ch.sendReply(m.Destino, m.Aviso(time.Now()))
}
