// Package telegram is Chase's Telegram channel: long polling against
// the Bot API with the standard library only, an allowlist of user
// IDs that fails closed, and private chats only. The bot token comes
// from the environment, never from files in this repo.
//
// A bot token can be polled by exactly one process: reusing the token
// of another running bot (Hermes, a shop bot, ...) makes Telegram
// answer 409 Conflict to both. Chase needs its own bot from BotFather.
package telegram

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/iglm/chase/internal/agent"
)

// Config for the channel. Token and allowlist come from the
// environment: CHASE_TELEGRAM_BOT_TOKEN and
// CHASE_TELEGRAM_ALLOWED_IDS (comma-separated numeric user IDs).
type Config struct {
	Token      string
	AllowedIDs map[int64]bool
	OffsetPath string // persists the getUpdates offset across restarts
	APIBase    string // default https://api.telegram.org
	HTTP       *http.Client
}

// FromEnv reads the channel configuration from the environment only.
func FromEnv(offsetPath string) Config {
	return Config{
		Token:      os.Getenv("CHASE_TELEGRAM_BOT_TOKEN"),
		AllowedIDs: ParseAllowedIDs(os.Getenv("CHASE_TELEGRAM_ALLOWED_IDS")),
		OffsetPath: offsetPath,
		APIBase:    "https://api.telegram.org",
		HTTP:       &http.Client{Timeout: 70 * time.Second},
	}
}

// ParseAllowedIDs parses "123,456" into a set. Empty means nobody is
// allowed: the channel fails closed until the owner enrolls an ID.
func ParseAllowedIDs(s string) map[int64]bool {
	out := map[int64]bool{}
	for _, part := range strings.Split(s, ",") {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		if id, err := strconv.ParseInt(part, 10, 64); err == nil {
			out[id] = true
		}
	}
	return out
}

// Allowed reports whether a Telegram user ID may talk to Chase.
func (c Config) Allowed(userID int64) bool { return c.AllowedIDs[userID] }

type update struct {
	UpdateID int64 `json:"update_id"`
	Message  *struct {
		Text string `json:"text"`
		Chat struct {
			ID   int64  `json:"id"`
			Type string `json:"type"`
		} `json:"chat"`
		From *struct {
			ID int64 `json:"id"`
		} `json:"from"`
	} `json:"message"`
}

// Bot polls Telegram and answers through the shared agent core.
type Bot struct {
	cfg   Config
	agent *agent.Agent
	log   *log.Logger
}

func New(cfg Config, a *agent.Agent) *Bot {
	return &Bot{cfg: cfg, agent: a, log: log.New(os.Stderr, "chase-telegram ", log.LstdFlags)}
}

func (b *Bot) api(method string, payload any) (json.RawMessage, error) {
	body, _ := json.Marshal(payload)
	url := b.cfg.APIBase + "/bot" + b.cfg.Token + "/" + method
	resp, err := b.cfg.HTTP.Post(url, "application/json", bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	data, _ := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	var env struct {
		OK          bool            `json:"ok"`
		Result      json.RawMessage `json:"result"`
		Description string          `json:"description"`
	}
	if err := json.Unmarshal(data, &env); err != nil {
		return nil, fmt.Errorf("telegram %s: respuesta ilegible", method)
	}
	if !env.OK {
		// Never include the URL: it carries the token.
		return nil, fmt.Errorf("telegram %s: %d %s", method, resp.StatusCode, env.Description)
	}
	return env.Result, nil
}

// Me verifies the token and returns the bot username.
func (b *Bot) Me() (string, error) {
	raw, err := b.api("getMe", map[string]any{})
	if err != nil {
		return "", err
	}
	var me struct {
		Username string `json:"username"`
	}
	_ = json.Unmarshal(raw, &me)
	return me.Username, nil
}

func (b *Bot) send(chatID int64, text string) {
	for _, chunk := range chunkText(text, 4000) {
		if _, err := b.api("sendMessage", map[string]any{"chat_id": chatID, "text": chunk}); err != nil {
			b.log.Printf("sendMessage chat=%d: %v", chatID, err)
			return
		}
	}
}

// chunkText splits a reply under Telegram's 4096-char message limit.
func chunkText(s string, max int) []string {
	if len(s) <= max {
		return []string{s}
	}
	var out []string
	for len(s) > max {
		cut := strings.LastIndex(s[:max], "\n")
		if cut < max/2 {
			cut = max
		}
		out = append(out, s[:cut])
		s = strings.TrimLeft(s[cut:], "\n")
	}
	if s != "" {
		out = append(out, s)
	}
	return out
}

// handle applies the allowlist before any token is spent. /start from
// an unknown ID only reveals that ID, so the owner can enroll it in
// CHASE_TELEGRAM_ALLOWED_IDS; everything else from strangers is
// ignored silently. Group chats are ignored: private only.
func (b *Bot) handle(u update) {
	if u.Message == nil || u.Message.From == nil || u.Message.Text == "" {
		return
	}
	if u.Message.Chat.Type != "private" {
		return
	}
	uid := u.Message.From.ID
	text := strings.TrimSpace(u.Message.Text)
	if !b.cfg.Allowed(uid) {
		if text == "/start" {
			b.send(u.Message.Chat.ID, fmt.Sprintf(
				"Soy Chase. Todavía no estás en mi lista. Tu ID de Telegram es %d: "+
					"pídele al dueño que lo agregue a CHASE_TELEGRAM_ALLOWED_IDS y reinicie el servicio.", uid))
		}
		b.log.Printf("ignorado user=%d (fuera de allowlist)", uid)
		return
	}
	if text == "/start" {
		b.send(u.Message.Chat.ID, "Soy Chase, tu agente liviano. Pregúntame; lo frecuente cuesta 0 tokens. Escribe «ayuda».")
		return
	}
	_, _ = b.api("sendChatAction", map[string]any{"chat_id": u.Message.Chat.ID, "action": "typing"})
	rep, err := b.agent.Answer(text, false)
	if err != nil {
		b.log.Printf("answer user=%d: %v", uid, err)
		b.send(u.Message.Chat.ID, "No pude responder: "+err.Error())
		return
	}
	b.log.Printf("user=%d ruta=%s tokens=%d+%d", uid, rep.Route, rep.Input, rep.Output)
	b.send(u.Message.Chat.ID, rep.Text)
}

func (b *Bot) loadOffset() int64 {
	if b.cfg.OffsetPath == "" {
		return 0
	}
	data, err := os.ReadFile(b.cfg.OffsetPath)
	if err != nil {
		return 0
	}
	n, _ := strconv.ParseInt(strings.TrimSpace(string(data)), 10, 64)
	return n
}

func (b *Bot) saveOffset(n int64) {
	if b.cfg.OffsetPath == "" {
		return
	}
	_ = os.MkdirAll(filepath.Dir(b.cfg.OffsetPath), 0o755)
	_ = os.WriteFile(b.cfg.OffsetPath, []byte(strconv.FormatInt(n, 10)), 0o644)
}

// Run long-polls until ctx is cancelled. Without a token it refuses
// to start (fail closed) instead of crash-looping under systemd.
func (b *Bot) Run(ctx context.Context) error {
	if b.cfg.Token == "" {
		return fmt.Errorf("falta CHASE_TELEGRAM_BOT_TOKEN en el entorno: crea un bot propio con BotFather (no reutilices el token de otro bot en marcha)")
	}
	username, err := b.Me()
	if err != nil {
		return err
	}
	b.log.Printf("bot @%s en marcha, allowlist=%d ids", username, len(b.cfg.AllowedIDs))
	offset := b.loadOffset()
	backoff := time.Second
	for {
		select {
		case <-ctx.Done():
			return nil
		default:
		}
		raw, err := b.api("getUpdates", map[string]any{
			"offset": offset, "timeout": 50, "allowed_updates": []string{"message"},
		})
		if err != nil {
			b.log.Printf("getUpdates: %v (reintento en %s)", err, backoff)
			select {
			case <-ctx.Done():
				return nil
			case <-time.After(backoff):
			}
			if backoff < 30*time.Second {
				backoff *= 2
			}
			continue
		}
		backoff = time.Second
		var updates []update
		if err := json.Unmarshal(raw, &updates); err != nil {
			continue
		}
		for _, u := range updates {
			offset = u.UpdateID + 1
			b.handle(u)
		}
		if len(updates) > 0 {
			b.saveOffset(offset)
		}
	}
}
