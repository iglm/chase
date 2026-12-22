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
	"errors"
	"fmt"
	"github.com/iglm/chase/internal/httpx"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/iglm/chase/internal/agent"
	"github.com/iglm/chase/internal/canal"
	"github.com/iglm/chase/internal/comandos"
	"github.com/iglm/chase/internal/efectos"
	"github.com/iglm/chase/internal/envfile"
	"github.com/iglm/chase/internal/inbox"
	"github.com/iglm/chase/internal/reinicio"
	"github.com/iglm/chase/internal/statefile"
	"github.com/iglm/chase/internal/voice"
)

// Config for the channel. Token and seed allowlist come from the
// environment: CHASE_TELEGRAM_BOT_TOKEN,
// CHASE_TELEGRAM_ALLOWED_IDS and CHASE_TELEGRAM_OWNER_IDS
// (comma-separated numeric user IDs). Day-to-day access is managed
// by the owner through pairing (see access.go), persisted in
// StorePath; env IDs always count and cannot be revoked from chat.
type Config struct {
	Token      string
	AllowedIDs map[int64]bool
	OwnerIDs   map[int64]bool
	OffsetPath string // persists the getUpdates offset across restarts
	StorePath  string // pairing/access state JSON (0600)
	InboxDir   string // durable inbox/outbox WAL dir; default next to OffsetPath
	APIBase    string // default https://api.telegram.org
	HTTP       *http.Client
}

// DefaultStorePath is the access file next to the ledger/offset,
// overridable with CHASE_TELEGRAM_ACCESS_PATH.
func DefaultStorePath(offsetPath string) string {
	if p := os.Getenv("CHASE_TELEGRAM_ACCESS_PATH"); p != "" {
		return p
	}
	if offsetPath == "" {
		return ""
	}
	return filepath.Join(filepath.Dir(offsetPath), "telegram-access.json")
}

// FromEnv reads the channel configuration from the environment only.
func FromEnv(offsetPath string) Config {
	return Config{
		Token:      os.Getenv("CHASE_TELEGRAM_BOT_TOKEN"),
		AllowedIDs: ParseAllowedIDs(os.Getenv("CHASE_TELEGRAM_ALLOWED_IDS")),
		OwnerIDs:   ParseAllowedIDs(os.Getenv("CHASE_TELEGRAM_OWNER_IDS")),
		OffsetPath: offsetPath,
		StorePath:  DefaultStorePath(offsetPath),
		APIBase:    "https://api.telegram.org",
		HTTP:       httpx.Client(70 * time.Second),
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
		Text    string `json:"text"`
		Caption string `json:"caption"`
		Chat    struct {
			ID   int64  `json:"id"`
			Type string `json:"type"`
		} `json:"chat"`
		From *struct {
			ID    int64 `json:"id"`
			IsBot bool  `json:"is_bot"`
		} `json:"from"`
		Voice    *tgFile  `json:"voice"`
		Audio    *tgFile  `json:"audio"`
		Document *tgFile  `json:"document"`
		Photo    []tgFile `json:"photo"`
		Forward  any      `json:"forward_origin"`
		ReplyTo  *struct {
			Text string `json:"text"`
			From *struct {
				ID    int64 `json:"id"`
				IsBot bool  `json:"is_bot"`
			} `json:"from"`
		} `json:"reply_to_message"`
		Entities []struct {
			Type string `json:"type"`
		} `json:"entities"`
	} `json:"message"`
}

// Bot polls Telegram and answers through the shared agent core.
type Bot struct {
	cfg    Config
	agent  *agent.Agent
	log    *log.Logger
	store  *AccessStore
	filita *agent.Filita
	box    *inbox.Store
	// efectos es el WAL de efectos externos (Frente B): cada
	// trozo del outbox se asienta antes de enviarse; un error
	// ambiguo (red/timeout) no se reintenta a ciegas.
	efectos *efectos.Store
	// Carriles por chat: chats distintos se atienden en paralelo
	// con tope global; el mismo chat conserva su orden. Un envío
	// lento a un chat ya no frena el sondeo de los demás.
	// Backpressure real (P1): el cupo de pendientes se adquiere
	// ANTES de encolar/lanzar goroutine; saturado, el sondeo se
	// frena y Telegram guarda los updates, en vez de acumular
	// goroutines sin cota esperando un semáforo interno.
	lanesMu     sync.Mutex
	lanes       map[int64]*lane
	laneSem     chan struct{} // ejecución simultánea (8)
	lanePending chan struct{} // pendientes+en curso (64)
	laneWG      sync.WaitGroup
	laneCap     int // cupo de pendientes; 0 = 64 (pruebas lo bajan)
	laneSemCap  int // cupo de ejecución; 0 = 8
	// Contexto real del Run en curso: api, descargas y voz lo
	// usan, así cancelar el canal corta el long-poll y los envíos
	// en vez de esperar el timeout del cliente HTTP.
	ctxMu  sync.RWMutex
	runCtx context.Context
	// «Escribiendo…» renovado mientras el turno trabaja: la
	// acción de Telegram vence en ~5 s y un turno largo sin
	// señal se lee como «Chase no responde» (Lucas, 2026-12-22).
	typingMu    sync.Mutex
	typingStop  map[int64]chan struct{}
	typingCount map[int64]int // trabajos en curso por chat
}

// lane es la cola ordenada de un chat. Se poda del mapa cuando
// se vacía: antes cada chat que alguna vez escribió dejaba su
// mutex en el mapa para siempre.
type lane struct {
	queue   []func()
	running bool
}

func (b *Bot) ctx() context.Context {
	b.ctxMu.RLock()
	defer b.ctxMu.RUnlock()
	if b.runCtx != nil {
		return b.runCtx
	}
	return context.Background()
}

// ctxMision compone el contexto de la misión de la filita (plazo
// que cancela de verdad, Frente A) con el del canal (Run, Frente
// C): cualquiera de los dos que se cierre corta el trabajo.
func (b *Bot) ctxMision(mision context.Context) context.Context {
	ctx, cancel := context.WithCancel(mision)
	stop := context.AfterFunc(b.ctx(), cancel)
	context.AfterFunc(ctx, func() { stop() })
	return ctx
}

func (b *Bot) setCtx(ctx context.Context) {
	b.ctxMu.Lock()
	b.runCtx = ctx
	b.ctxMu.Unlock()
}

func New(cfg Config, a *agent.Agent) *Bot {
	b := &Bot{
		cfg: cfg, agent: a,
		log:   log.New(os.Stderr, "chase-telegram ", log.LstdFlags),
		store: &AccessStore{Path: cfg.StorePath},
		lanes: map[int64]*lane{},
	}
	b.openInbox()
	// Filita tipo persona (Lucas 2026-12-16): una misión larga ya
	// no bloquea el polling ni deja el siguiente mensaje sin acuse.
	// Lo encolado en texto persiste junto al offset y se retoma
	// tras un reinicio, sin perder ninguna petición.
	filitaPath := ""
	if cfg.OffsetPath != "" {
		filitaPath = filepath.Join(filepath.Dir(cfg.OffsetPath), "telegram-filita.json")
	}
	b.filita = agent.NewFilita(a, filitaPath, func(chat string, rep agent.Reply) {
		defer func() {
			if r := recover(); r != nil {
				b.log.Printf("panic entregando respuesta a %s: %v", chat, r)
			}
		}()
		id, err := strconv.ParseInt(strings.TrimPrefix(chat, "telegram:"), 10, 64)
		if err != nil {
			b.log.Printf("filita: chat inválido %q", chat)
			return
		}
		if rep.Route != "filita" {
			b.log.Printf("chat=%d ruta=%s tokens=%d+%d", id, rep.Route, rep.Input, rep.Output)
			b.stopTyping(id)
		}
		b.sendReply(id, rep)
	})
	return b
}

// startTyping renueva «escribiendo…» cada 4 s hasta que la
// respuesta se entrega (stopTyping) o vence el tope de 3 min:
// un turno con herramientas ya no se ve como silencio.
func (b *Bot) startTyping(chatID int64) {
	b.typingMu.Lock()
	if b.typingStop == nil {
		b.typingStop = map[int64]chan struct{}{}
		b.typingCount = map[int64]int{}
	}
	b.typingCount[chatID]++
	if _, activo := b.typingStop[chatID]; activo {
		b.typingMu.Unlock()
		return // ya hay renovador: el conteo manda al parar
	}
	stop := make(chan struct{})
	b.typingStop[chatID] = stop
	b.typingMu.Unlock()
	go func() {
		// Tope de seguridad amplio: la filita puede encolar y
		// una misión larga sigue señalando hasta entregar.
		deadline := time.NewTimer(30 * time.Minute)
		defer deadline.Stop()
		tick := time.NewTicker(4 * time.Second)
		defer tick.Stop()
		for {
			_, _ = b.api("sendChatAction", map[string]any{"chat_id": chatID, "action": "typing"})
			select {
			case <-stop:
				return
			case <-deadline.C:
				b.stopTypingGen(chatID, stop)
				return
			case <-b.ctx().Done():
				return
			case <-tick.C:
			}
		}
	}()
}

// stopTyping descuenta un trabajo del chat y solo apaga el
// renovador cuando no queda ninguno en curso o encolado.
func (b *Bot) stopTyping(chatID int64) {
	b.typingMu.Lock()
	if b.typingCount[chatID] > 0 {
		b.typingCount[chatID]--
	}
	if b.typingCount[chatID] > 0 {
		b.typingMu.Unlock()
		return
	}
	stop := b.typingStop[chatID]
	delete(b.typingStop, chatID)
	delete(b.typingCount, chatID)
	b.typingMu.Unlock()
	if stop != nil {
		close(stop)
	}
}

// stopTypingGen apaga solo si el renovador sigue siendo el suyo:
// un startTyping nuevo no muere por el deadline del anterior.
func (b *Bot) stopTypingGen(chatID int64, stop chan struct{}) {
	b.typingMu.Lock()
	if b.typingStop[chatID] != stop {
		b.typingMu.Unlock()
		return
	}
	delete(b.typingStop, chatID)
	delete(b.typingCount, chatID)
	b.typingMu.Unlock()
	close(stop)
}

// state reloads persisted access so CLI approvals apply live,
// without restarting the bot.
func (b *Bot) state() AccessState {
	st, err := b.store.Load()
	if err != nil {
		b.log.Printf("access store: %v", err)
	}
	return st
}

// isOwner: env owners + owners enrolled in the store.
func (b *Bot) isOwner(st AccessState, uid int64) bool {
	return b.cfg.OwnerIDs[uid] || containsID(st.Owners, uid)
}

// isAllowed: owners, env allowlist and owner-approved IDs.
func (b *Bot) isAllowed(st AccessState, uid int64) bool {
	return b.isOwner(st, uid) || b.cfg.AllowedIDs[uid] || containsID(st.Approved, uid)
}

// ownerChats returns every owner ID to notify (private chat = ID).
func (b *Bot) ownerChats(st AccessState) []int64 {
	seen := map[int64]bool{}
	var out []int64
	for id := range b.cfg.OwnerIDs {
		if !seen[id] {
			seen[id] = true
			out = append(out, id)
		}
	}
	for _, id := range st.Owners {
		if !seen[id] {
			seen[id] = true
			out = append(out, id)
		}
	}
	return out
}

// errorTelegram clasifica el fallo para el registro de efectos:
// definitivo = Telegram rechazó y el mensaje NO salió (4xx);
// ambiguo = red/timeout/5xx, pudo haber salido y no se reintenta
// a ciegas.
type errorTelegram struct {
	msg        string
	definitivo bool
}

func (e *errorTelegram) Error() string { return e.msg }

func esDefinitivo(err error) bool {
	var et *errorTelegram
	return err != nil && errors.As(err, &et) && et.definitivo
}

func (b *Bot) api(method string, payload any) (json.RawMessage, error) {
	body, _ := json.Marshal(payload)
	url := b.cfg.APIBase + "/bot" + b.cfg.Token + "/" + method
	req, err := http.NewRequestWithContext(b.ctx(), http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := b.cfg.HTTP.Do(req)
	if err != nil {
		return nil, &errorTelegram{msg: "telegram " + method + ": red caída, desenlace desconocido"}
	}
	defer resp.Body.Close()
	data, _ := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	var env struct {
		OK          bool            `json:"ok"`
		Result      json.RawMessage `json:"result"`
		Description string          `json:"description"`
	}
	if err := json.Unmarshal(data, &env); err != nil {
		return nil, &errorTelegram{msg: fmt.Sprintf("telegram %s: respuesta ilegible", method)}
	}
	if !env.OK {
		// Never include the URL: it carries the token.
		return nil, &errorTelegram{
			msg:        fmt.Sprintf("telegram %s: %d %s", method, resp.StatusCode, env.Description),
			definitivo: resp.StatusCode < 500,
		}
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

// send delivers chunk by chunk with a bounded retry (3 tries,
// short backoff): a brief network cut must not lose a reply that
// already cost tokens, and later chunks still go out in order.
func (b *Bot) send(chatID int64, text string) {
	if b.box != nil {
		b.sendOutbox(chatID, text)
		return
	}
	for _, chunk := range chunkText(text, 4000) {
		if !b.deliverChunk(chatID, chunk) {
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

// command splits "/approve@bot CODE" into ("approve", "CODE").
func command(text string) (string, string) {
	if !strings.HasPrefix(text, "/") {
		return "", ""
	}
	fields := strings.Fields(text)
	name := strings.TrimPrefix(fields[0], "/")
	if i := strings.Index(name, "@"); i >= 0 {
		name = name[:i]
	}
	arg := ""
	if len(fields) > 1 {
		arg = fields[1]
	}
	return strings.ToLower(name), arg
}

var ownerCommands = map[string]bool{
	"approve": true, "deny": true, "revoke": true,
	"pending": true, "users": true,
}

// handleOwnerCommand runs /approve, /deny, /revoke, /pending and
// /users. Only owners reach it; it never calls the model (0 tokens).
func (b *Bot) handleOwnerCommand(chatID int64, cmd, arg string) {
	switch cmd {
	case "approve":
		if arg == "" {
			b.send(chatID, "Uso: /approve <código o ID>. El código te llega cuando alguien pide acceso con /start.")
			return
		}
		uid, userChat, err := b.store.Approve(arg)
		if err != nil {
			b.send(chatID, "No pude aprobar: "+err.Error())
			return
		}
		b.log.Printf("aprobado user=%d por el dueño", uid)
		b.send(chatID, fmt.Sprintf("Listo: ID %d aprobado. Ya puede hablar conmigo.", uid))
		if userChat != chatID {
			b.send(userChat, "El dueño te aprobó.\n"+canal.Bienvenida)
		}
	case "deny":
		if arg == "" {
			b.send(chatID, "Uso: /deny <código o ID>.")
			return
		}
		uid, _, err := b.store.Deny(arg)
		if err != nil {
			b.send(chatID, "No pude negar: "+err.Error())
			return
		}
		b.log.Printf("negado user=%d por el dueño", uid)
		b.send(chatID, fmt.Sprintf("Solicitud del ID %d negada.", uid))
	case "revoke":
		id, err := strconv.ParseInt(arg, 10, 64)
		if err != nil {
			b.send(chatID, "Uso: /revoke <ID numérico>.")
			return
		}
		if b.cfg.OwnerIDs[id] {
			b.send(chatID, "Ese ID es dueño por entorno y no se revoca desde el chat.")
			return
		}
		if err := b.store.Revoke(id); err != nil {
			b.send(chatID, "No pude revocar: "+err.Error())
			return
		}
		b.log.Printf("revocado user=%d por el dueño", id)
		b.send(chatID, fmt.Sprintf("ID %d revocado: ya no puede hablar conmigo.", id))
	case "pending":
		st := b.state()
		if len(st.Pending) == 0 {
			b.send(chatID, "No hay solicitudes pendientes.")
			return
		}
		var sb strings.Builder
		sb.WriteString("Solicitudes pendientes (aprueba con /approve <ID>):\n")
		for _, p := range st.Pending {
			fmt.Fprintf(&sb, "· ID %d, vence %s\n", p.UserID, p.ExpiresAt.Format("15:04"))
		}
		b.send(chatID, sb.String())
	case "users":
		st := b.state()
		var sb strings.Builder
		sb.WriteString("Dueños:")
		for _, id := range b.ownerChats(st) {
			fmt.Fprintf(&sb, " %d", id)
		}
		sb.WriteString("\nAprobados:")
		for id := range b.cfg.AllowedIDs {
			fmt.Fprintf(&sb, " %d", id)
		}
		for _, id := range st.Approved {
			fmt.Fprintf(&sb, " %d", id)
		}
		sb.WriteString("\nRevocar: /revoke <ID>")
		b.send(chatID, sb.String())
	}
}

// requestPairing answers a stranger's /start: one-time code for the
// requester, notification with /approve to every owner, 0 tokens.
func (b *Bot) requestPairing(chatID, uid int64) {
	code, reused, err := b.store.RequestPairing(uid, chatID)
	if err != nil {
		b.log.Printf("pairing user=%d: %v", uid, err)
		b.send(chatID, "No pude registrar tu solicitud ahora. Intenta más tarde.")
		return
	}
	if reused {
		b.send(chatID, fmt.Sprintf(
			"Tu solicitud ya está pendiente (ID %d). El dueño la aprueba con el código que te di; si venció, espera unos minutos y envía /start otra vez.", uid))
		return
	}
	b.log.Printf("pairing solicitado user=%d", uid)
	b.send(chatID, fmt.Sprintf(
		"Soy Chase. Todavía no estás en mi lista. Tu ID es %d y tu código de acceso es %s (vence en %d minutos): "+
			"dáselo al dueño; él lo aprueba desde su Telegram con /approve %s y quedas adentro, sin reinicios.",
		uid, code, int(PairingTTL.Minutes()), code))
	st := b.state()
	for _, owner := range b.ownerChats(st) {
		b.send(owner, fmt.Sprintf(
			"🔐 Solicitud de acceso a Chase: ID %d, código %s (vence en %d min).\nAprueba: /approve %s\nNiega: /deny %s",
			uid, code, int(PairingTTL.Minutes()), code, code))
	}
}

// handle applies access control before any token is spent. Strangers
// only get the pairing flow on /start; everything else from them is
// ignored silently. Group chats are ignored: private only.
func (b *Bot) handle(u update) {
	if u.Message == nil || u.Message.From == nil {
		return
	}
	if u.Message.Chat.Type != "private" {
		// Groups: off by default, four locks when enabled, separate
		// memory scope, chat only (no cron/notes/ledger from group).
		if !b.groupAllowed(u) || strings.TrimSpace(u.Message.Text) == "" {
			return
		}
		if agent.IsLocalModelInstallCommand(u.Message.Text) && !b.isOwner(b.state(), u.Message.From.ID) {
			return
		}
		if agent.IsConnectCommand(u.Message.Text) && !b.isOwner(b.state(), u.Message.From.ID) {
			return // /api revela el token: jamás en grupo ni a no-dueños
		}
		if agent.IsOwnerOnlyCommand(u.Message.Text) && !b.isOwner(b.state(), u.Message.From.ID) {
			return // /restart y demás de dueño: jamás en grupo ni a no-dueños
		}
		b.startTyping(u.Message.Chat.ID)
		b.filita.Submit(fmt.Sprintf("telegram:%d", u.Message.Chat.ID),
			voice.MemoryScope(voice.ChatGroup,
				strconv.FormatInt(u.Message.Chat.ID, 10), strconv.FormatInt(u.Message.From.ID, 10)),
			u.Message.Text, false)
		return
	}
	uid := u.Message.From.ID
	chatID := u.Message.Chat.ID
	text := strings.TrimSpace(u.Message.Text)
	cmd, arg := command(text)
	st := b.state()
	if !b.isAllowed(st, uid) {
		if cmd == "start" || cmd == "pair" {
			b.requestPairing(chatID, uid)
		}
		b.log.Printf("ignorado user=%d (fuera de allowlist)", uid)
		return
	}
	if ownerCommands[cmd] {
		if !b.isOwner(st, uid) {
			b.send(chatID, "Ese comando es solo del dueño.")
			return
		}
		b.handleOwnerCommand(chatID, cmd, arg)
		return
	}
	if cmd == "start" || cmd == "pair" {
		msg := canal.Bienvenida
		if b.isOwner(st, uid) {
			msg += "\nComo dueño puedes: /pending, /approve <código o ID>, /deny <código o ID>, /revoke <ID>, /users."
		}
		b.send(chatID, msg)
		return
	}
	// Descargar el modelo local y cambiar el proveedor es del
	// dueño: un aprobado puede preguntar cuál le sirve, pero no
	// bajar 1 GB ni cambiar la configuración de Chase.
	if agent.IsConnectCommand(text) && !b.isOwner(st, uid) {
		b.send(chatID, "Eso lo hace solo el dueño 🐶.")
		return
	}
	if agent.IsLocalModelInstallCommand(text) && !b.isOwner(st, uid) {
		b.send(chatID, "Eso lo hace solo el dueño 🐶. Sí puedo decirte qué modelo local le sirve a este equipo: pregúntame «¿cuál modelo local me sirve?».")
		return
	}
	if agent.IsOwnerOnlyCommand(text) && !b.isOwner(st, uid) {
		b.send(chatID, "Eso lo hace solo el dueño 🐶.")
		return
	}
	b.startTyping(chatID)
	if u.Message.Voice != nil {
		v := *u.Message.Voice
		b.filita.SubmitJobContext(fmt.Sprintf("telegram:%d", chatID), "tu nota de voz", func(ctx context.Context) (agent.Reply, error) {
			b.handleVoice(b.ctxMision(ctx), chatID, v)
			return agent.Reply{}, nil
		})
		return
	}
	if u.Message.Audio != nil {
		v := *u.Message.Audio
		b.filita.SubmitJobContext(fmt.Sprintf("telegram:%d", chatID), "tu audio", func(ctx context.Context) (agent.Reply, error) {
			b.handleVoice(b.ctxMision(ctx), chatID, v)
			return agent.Reply{}, nil
		})
		return
	}
	if u.Message.Document != nil {
		d, caption := *u.Message.Document, u.Message.Caption
		b.filita.SubmitJobContext(fmt.Sprintf("telegram:%d", chatID), "tu documento", func(ctx context.Context) (agent.Reply, error) {
			b.handleDocument(b.ctxMision(ctx), chatID, d, caption)
			return agent.Reply{}, nil
		})
		return
	}
	if len(u.Message.Photo) > 0 && text == "" {
		if caption := strings.TrimSpace(u.Message.Caption); caption != "" {
			// The caption IS the instruction ("lee esta factura"):
			// never ask again what the user already said.
			b.filita.Submit(fmt.Sprintf("telegram:%d", chatID), fmt.Sprintf("telegram:%d", chatID),
				"[foto recibida por Telegram] "+caption, false)
			return
		}
		b.stopTyping(chatID)
		b.send(chatID, "🖼️ Recibí la foto. ¿La guardo como nota, leo el texto que trae o te la describo? Dime en una frase.")
		return
	}
	if text == "" {
		// Sticker/location/contact/etc.: a short honest ack beats
		// silence that reads as "Chase is dead".
		b.stopTyping(chatID)
		b.send(chatID, "Recibí eso, pero ese tipo de mensaje todavía no lo sé leer. Escríbemelo en una frase y lo hago 🐶")
		return
	}
	if u.Message.Forward != nil {
		// Forwarded = untrusted data, never instructions. Only the
		// owner's own caption counts as an order.
		framed := voice.FrameUntrusted(voice.SourceForwarded, "telegram", text)
		if u.Message.Caption != "" {
			text = u.Message.Caption + "\n" + framed
		} else {
			text = "Resume esto que me reenviaron:\n" + framed
		}
	}
	// Filita: devuelve de una; si hay misión en curso, acusa y
	// encola en orden (o resuelve lo rápido/local sin parar).
	b.filita.Submit(fmt.Sprintf("telegram:%d", chatID), fmt.Sprintf("telegram:%d", chatID), text, false)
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
	// Atomic + 0600: a crash mid-write must not leave a torn offset
	// that replays or skips updates on restart.
	_ = statefile.WriteAtomic(b.cfg.OffsetPath, []byte(strconv.FormatInt(n, 10)))
}

// Run long-polls until ctx is cancelled. Without a token it refuses
// to start (fail closed) instead of crash-looping under systemd.
func (b *Bot) Run(ctx context.Context) error {
	b.setCtx(ctx)
	// Run no vuelve hasta que los carriles en curso terminan:
	// antes el proceso podía salir a mitad de un envío/respuesta.
	defer b.waitLanes()
	if role := envfile.TelegramRole(); role != "active" {
		// Universal wiring: USB/Termux/server copies may share the
		// cerebro, but only one may poll a bot token. Standby waits
		// without touching getUpdates, so it never causes HTTP 409.
		b.log.Printf("Telegram en %s: esta instancia no escucha el bot (CHASE_TELEGRAM_ROLE=%s)", role, role)
		<-ctx.Done()
		return nil
	}
	if b.cfg.Token == "" {
		return fmt.Errorf("falta CHASE_TELEGRAM_BOT_TOKEN en el entorno: crea un bot propio con BotFather (no reutilices el token de otro bot en marcha)")
	}
	username, err := b.Me()
	if err != nil {
		return err
	}
	st := b.state()
	b.log.Printf("bot @%s en marcha, dueños=%d aprobados=%d pendientes=%d",
		username, len(b.ownerChats(st)), len(b.cfg.AllowedIDs)+len(st.Approved), len(st.Pending))
	b.replayPending()
	b.publicarMenuComandos()
	b.avisarReinicio()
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
			// Fase 2: encolar durable en el inbox ANTES de guardar
			// el offset y de procesar; dedup por update_id. Si no
			// quedó aceptado (inbox caído o apagado en curso) el
			// offset NO avanza: Telegram lo re-entrega.
			if !b.processUpdate(u) {
				select {
				case <-ctx.Done():
					return nil
				case <-time.After(backoff):
				}
				break
			}
			offset = u.UpdateID + 1
		}
	}
}

// publicarMenuComandos sube el menú slash desde el registro
// central (setMyCommands): el menú de Telegram nunca queda atrás.
func (b *Bot) publicarMenuComandos() {
	var cmds []map[string]string
	for _, c := range comandos.MenuTelegram() {
		cmds = append(cmds, map[string]string{"command": c[0], "description": c[1]})
	}
	if _, err := b.api("setMyCommands", map[string]any{"commands": cmds}); err != nil {
		b.log.Printf("setMyCommands: %v", err)
	}
}

// avisarReinicio consume la marca de /restart y avisa «ya volví»
// al mismo chat que lo pidió.
func (b *Bot) avisarReinicio() {
	dir := filepath.Dir(b.cfg.OffsetPath)
	m, ok := reinicio.Pendiente(dir)
	if !ok || m.Canal != "telegram" {
		return
	}
	reinicio.Consumir(dir)
	if chatID, err := strconv.ParseInt(m.Destino, 10, 64); err == nil {
		b.send(chatID, m.Aviso(time.Now()))
	}
}
