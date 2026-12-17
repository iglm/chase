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
	"github.com/iglm/chase/internal/httpx"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/iglm/chase/internal/agent"
	"github.com/iglm/chase/internal/envfile"
	"github.com/iglm/chase/internal/inbox"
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
	UpdateID      int64 `json:"update_id"`
	CallbackQuery *struct {
		ID   string `json:"id"`
		Data string `json:"data"`
		From *struct {
			ID    int64 `json:"id"`
			IsBot bool  `json:"is_bot"`
		} `json:"from"`
		Message *struct {
			Chat struct {
				ID   int64  `json:"id"`
				Type string `json:"type"`
			} `json:"chat"`
		} `json:"message"`
	} `json:"callback_query"`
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
}

func New(cfg Config, a *agent.Agent) *Bot {
	b := &Bot{
		cfg: cfg, agent: a,
		log:   log.New(os.Stderr, "chase-telegram ", log.LstdFlags),
		store: &AccessStore{Path: cfg.StorePath},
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
		id, err := strconv.ParseInt(strings.TrimPrefix(chat, "telegram:"), 10, 64)
		if err != nil {
			b.log.Printf("filita: chat inválido %q", chat)
			return
		}
		if rep.Route != "filita" {
			b.log.Printf("chat=%d ruta=%s tokens=%d+%d", id, rep.Route, rep.Input, rep.Output)
		}
		b.send(id, rep.Text)
		b.sendButtons(id, rep.Buttons)
	})
	return b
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

// --- Botones inline (cambio fácil de proveedor/modelo) --------
// El texto siempre va completo y durable por send(); los botones
// van en un mensaje corto aparte, best-effort: si ese envío
// falla, responder el número o la frase sigue funcionando igual.

type inlineButton struct {
	Text         string `json:"text"`
	CallbackData string `json:"callback_data"`
}

// keyboardFromButtons arma el teclado inline: callback_data es
// "say:<frase>", la misma frase que el dueño escribiría. Frases
// que no caben en los 64 bytes de Telegram se omiten.
func keyboardFromButtons(buttons []agent.ReplyButton) [][]inlineButton {
	var rows [][]inlineButton
	var row []inlineButton
	flush := func() {
		if len(row) > 0 {
			rows = append(rows, row)
			row = nil
		}
	}
	for _, btn := range buttons {
		data := "say:" + btn.Say
		if btn.Label == "" || btn.Say == "" || len(data) > 64 {
			continue
		}
		label := btn.Label
		if r := []rune(label); len(r) > 48 {
			label = string(r[:47]) + "…"
		}
		row = append(row, inlineButton{Text: label, CallbackData: data})
		if len(row) == 2 || len([]rune(label)) > 22 {
			flush()
		}
	}
	flush()
	return rows
}

func (b *Bot) sendButtons(chatID int64, buttons []agent.ReplyButton) {
	kb := keyboardFromButtons(buttons)
	if len(kb) == 0 {
		return
	}
	if _, err := b.api("sendMessage", map[string]any{
		"chat_id":      chatID,
		"text":         "Toca una opción 👇 (o escríbelo normal, igual funciona)",
		"reply_markup": map[string]any{"inline_keyboard": kb},
	}); err != nil {
		b.log.Printf("botones chat=%d: %v", chatID, err)
	}
}

// validButtonSay: solo frases de cambio de proveedor/modelo que
// Chase mismo pone en botones. Un callback con otra cosa se
// ignora: tocar un botón nunca ejecuta texto arbitrario.
func validButtonSay(say string) bool {
	switch say {
	case "cambia de proveedor", "cambia de modelo", "prueba la api",
		"que proveedor usas":
		return true
	}
	if strings.HasPrefix(say, "usa el proveedor ") {
		id := strings.TrimPrefix(say, "usa el proveedor ")
		return id != "" && !strings.ContainsAny(id, " /")
	}
	if strings.HasPrefix(say, "/model ") {
		n, err := strconv.Atoi(strings.TrimPrefix(say, "/model "))
		return err == nil && n >= 1 && n <= 99
	}
	return false
}

// handleCallback: tocar un botón equivale a escribir su frase.
// Solo dueño, solo chat privado: cambiar proveedor/modelo es
// configuración de Chase, no de un aprobado ni de un grupo.
func (b *Bot) handleCallback(u update) {
	cb := u.CallbackQuery
	if cb == nil || cb.From == nil || cb.Message == nil {
		return
	}
	chatID := cb.Message.Chat.ID
	answer := func(text string) {
		_, _ = b.api("answerCallbackQuery", map[string]any{
			"callback_query_id": cb.ID, "text": text,
		})
	}
	if cb.Message.Chat.Type != "private" || !b.isOwner(b.state(), cb.From.ID) {
		answer("Eso lo hace solo el dueño 🐶.")
		return
	}
	say, ok := strings.CutPrefix(cb.Data, "say:")
	if !ok || !validButtonSay(say) {
		answer("Ese botón ya no vale; dime «cambia de proveedor».")
		return
	}
	answer("Va 🐶")
	b.filita.Submit(fmt.Sprintf("telegram:%d", chatID),
		fmt.Sprintf("telegram:%d", chatID), say, false)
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
			b.send(userChat, "El dueño te aprobó. Soy Chase, tu agente liviano: pregúntame, lo frecuente cuesta 0 tokens.")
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
	if u.CallbackQuery != nil {
		b.handleCallback(u)
		return
	}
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
		msg := "¡Hola! Soy Chase 🐶, tu agente liviano. Sin comandos que aprender, prueba copiando una de estas:\n• recuérdame en 2 minutos tomar agua\n• anota que mi talla es M\n• ¿cuánto llevo hoy?\nLo frecuente cuesta 0 tokens."
		if b.isOwner(st, uid) {
			msg += "\nComo dueño puedes: /pending, /approve <código o ID>, /deny <código o ID>, /revoke <ID>, /users."
		}
		b.send(chatID, msg)
		if b.isOwner(st, uid) {
			b.sendButtons(chatID, []agent.ReplyButton{
				{Label: "🔀 Cambiar proveedor", Say: "cambia de proveedor"},
				{Label: "🧠 Cambiar modelo", Say: "cambia de modelo"},
				{Label: "❓ Qué modelo usas", Say: "que proveedor usas"},
			})
		}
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
	_, _ = b.api("sendChatAction", map[string]any{"chat_id": u.Message.Chat.ID, "action": "typing"})
	if u.Message.Voice != nil {
		v := *u.Message.Voice
		b.filita.SubmitJob(fmt.Sprintf("telegram:%d", chatID), "tu nota de voz", func() (agent.Reply, error) {
			b.handleVoice(chatID, v)
			return agent.Reply{}, nil
		})
		return
	}
	if u.Message.Audio != nil {
		v := *u.Message.Audio
		b.filita.SubmitJob(fmt.Sprintf("telegram:%d", chatID), "tu audio", func() (agent.Reply, error) {
			b.handleVoice(chatID, v)
			return agent.Reply{}, nil
		})
		return
	}
	if u.Message.Document != nil {
		d, caption := *u.Message.Document, u.Message.Caption
		b.filita.SubmitJob(fmt.Sprintf("telegram:%d", chatID), "tu documento", func() (agent.Reply, error) {
			b.handleDocument(chatID, d, caption)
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
		b.send(chatID, "🖼️ Recibí la foto. ¿La guardo como nota, leo el texto que trae o te la describo? Dime en una frase.")
		return
	}
	if text == "" {
		// Sticker/location/contact/etc.: a short honest ack beats
		// silence that reads as "Chase is dead".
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
	offset := b.loadOffset()
	backoff := time.Second
	for {
		select {
		case <-ctx.Done():
			return nil
		default:
		}
		raw, err := b.api("getUpdates", map[string]any{
			"offset": offset, "timeout": 50, "allowed_updates": []string{"message", "callback_query"},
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
			// el offset y de procesar; dedup por update_id.
			b.processUpdate(u)
			offset = u.UpdateID + 1
		}
	}
}
