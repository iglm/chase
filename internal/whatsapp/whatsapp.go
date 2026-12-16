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
	"fmt"
	"github.com/iglm/chase/internal/httpx"
	"io"
	"log"
	"net/http"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/iglm/chase/internal/agent"
	"github.com/iglm/chase/internal/voice"
)

// Config from the environment only.
type Config struct {
	Addr           string // default 127.0.0.1:18123 (localhost; expose via reverse proxy)
	AllowedNumbers map[string]bool
	VerifyToken    string // Cloud API webhook verification
	AppSecret      string // optional X-Hub-Signature-256 check
	AccessToken    string // Cloud API send
	PhoneNumberID  string // Cloud API send
	EvolutionURL   string // e.g. http://127.0.0.1:8080
	EvolutionInst  string
	EvolutionKey   string
	GraphBase      string // default https://graph.facebook.com/v21.0
	HTTP           *http.Client
	FilitaPath     string // persist queued text jobs across restarts (0600)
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
		VerifyToken:    os.Getenv("CHASE_WHATSAPP_VERIFY_TOKEN"),
		AppSecret:      os.Getenv("CHASE_WHATSAPP_APP_SECRET"),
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
	ch := &Channel{cfg: cfg, agent: a, log: log.New(os.Stderr, "chase-whatsapp ", log.LstdFlags), seen: map[string]bool{}}
	// Filita tipo persona (Lucas 2026-12-16): una misión larga no
	// bloquea el webhook ni deja la siguiente petición sin acuse.
	ch.filita = agent.NewFilita(a, cfg.FilitaPath, func(chat string, rep agent.Reply) {
		if rep.Route != "filita" {
			ch.log.Printf("numero=%s ruta=%s tokens=%d+%d", chat, rep.Route, rep.Input, rep.Output)
		}
		if err := ch.sender().Send(chat, rep.Text); err != nil {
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
		return cloudSender{cfg: ch.cfg}
	}
	if ch.cfg.EvolutionURL != "" && ch.cfg.EvolutionInst != "" {
		return evolutionSender{cfg: ch.cfg}
	}
	return logSender{ch.log}
}

type cloudSender struct{ cfg Config }

func (s cloudSender) Send(number, text string) error {
	body, _ := json.Marshal(map[string]any{
		"messaging_product": "whatsapp", "to": Digits(number),
		"type": "text", "text": map[string]any{"body": text},
	})
	req, err := http.NewRequest("POST", s.cfg.GraphBase+"/"+s.cfg.PhoneNumberID+"/messages", bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+s.cfg.AccessToken)
	resp, err := s.cfg.HTTP.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode/100 != 2 {
		data, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
		return fmt.Errorf("cloud api %d: %s", resp.StatusCode, data)
	}
	return nil
}

type evolutionSender struct{ cfg Config }

func (s evolutionSender) Send(number, text string) error {
	body, _ := json.Marshal(map[string]any{"number": Digits(number), "text": text})
	req, err := http.NewRequest("POST", s.cfg.EvolutionURL+"/message/sendText/"+s.cfg.EvolutionInst, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	if s.cfg.EvolutionKey != "" {
		req.Header.Set("apikey", s.cfg.EvolutionKey)
	}
	resp, err := s.cfg.HTTP.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode/100 != 2 {
		data, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
		return fmt.Errorf("evolution %d: %s", resp.StatusCode, data)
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
				if m.Text != nil && strings.TrimSpace(m.Text.Body) != "" {
					out = append(out, Message{ID: m.ID, From: Digits(m.From),
						Text: strings.TrimSpace(m.Text.Body), Timestamp: parseTimestamp(m.Timestamp)})
				}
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
		ch.filita.SubmitJob(m.From, "tu nota de voz", func() (agent.Reply, error) {
			ch.handleVoice(m)
			return agent.Reply{}, nil
		})
		return
	}
	if m.Forwarded {
		m.Text = voice.FrameUntrusted(voice.SourceForwarded, "whatsapp", m.Text)
	}
	// Filita: devuelve de una; si hay misión en curso, acusa y
	// encola en orden (o resuelve lo rápido/local sin parar).
	ch.filita.Submit(m.From, "whatsapp:"+m.From, m.Text, false)
}

func (ch *Channel) validSignature(body []byte, header string) bool {
	if ch.cfg.AppSecret == "" {
		return true // not configured: allowlist still fails closed
	}
	mac := hmac.New(sha256.New, []byte(ch.cfg.AppSecret))
	mac.Write(body)
	want := "sha256=" + hex.EncodeToString(mac.Sum(nil))
	return hmac.Equal([]byte(want), []byte(header))
}

// Handler exposes /health and /webhook (GET verify + POST events).
func (ch *Channel) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, "ok allowlist=%d\n", len(ch.cfg.AllowedNumbers))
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
			body, _ := io.ReadAll(io.LimitReader(r.Body, 1<<20))
			if !ch.validSignature(body, r.Header.Get("X-Hub-Signature-256")) {
				http.Error(w, "bad signature", http.StatusForbidden)
				return
			}
			msgs := ParseCloud(body)
			if len(msgs) == 0 {
				msgs = ParseEvolution(body)
			}
			for _, m := range msgs {
				go ch.Handle(m) // ack fast; webhooks retry on slow 200s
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
	srv := &http.Server{Addr: ch.cfg.Addr, Handler: ch.Handler()}
	go func() { <-ctx.Done(); _ = srv.Close() }()
	ch.log.Printf("escuchando en %s, allowlist=%d numeros", ch.cfg.Addr, len(ch.cfg.AllowedNumbers))
	if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		return err
	}
	return nil
}

// handleVoice downloads a WhatsApp voice note (hard caps first) and
// runs it through transcription + the natural 0-token router.
func (ch *Channel) handleVoice(m Message) {
	if m.AudioSeconds > 180 {
		_ = ch.sender().Send(m.From, "🎙️ Esa nota pasa de 3 minutos; mándame una más corta o escríbemelo.")
		return
	}
	url := m.AudioURL
	if url == "" && m.AudioID != "" && ch.cfg.AccessToken != "" {
		req, _ := http.NewRequest("GET", ch.cfg.GraphBase+"/"+m.AudioID, nil)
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
		_ = ch.sender().Send(m.From, "🎙️ No pude bajar la nota de voz. Escríbemelo y lo hago igual.")
		return
	}
	req, _ := http.NewRequest("GET", url, nil)
	if ch.cfg.AccessToken != "" {
		req.Header.Set("Authorization", "Bearer "+ch.cfg.AccessToken)
	}
	resp, err := ch.cfg.HTTP.Do(req)
	if err != nil {
		_ = ch.sender().Send(m.From, "🎙️ No pude bajar la nota de voz. Escríbemelo y lo hago igual.")
		return
	}
	defer resp.Body.Close()
	data, err := voice.ReadLimited(resp.Body)
	if err != nil {
		_ = ch.sender().Send(m.From, "🎙️ "+err.Error())
		return
	}
	rep, err := ch.agent.AnswerVoice(context.Background(), "whatsapp:"+m.From, voice.Note{
		Audio: data, Filename: "nota.ogg", ContentType: "audio/ogg",
		DeclaredDuration: time.Duration(m.AudioSeconds) * time.Second})
	if err != nil {
		_ = ch.sender().Send(m.From, "🎙️ No pude responder eso. Escríbemelo y lo hago igual.")
		return
	}
	_ = ch.sender().Send(m.From, rep.Text)
}
