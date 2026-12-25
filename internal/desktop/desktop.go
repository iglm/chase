// Package desktop is Chase's local desktop chat: a tiny embedded
// web UI served only on 127.0.0.1. No Telegram, no
// server, no account. The same agent core answers, so tools,
// memory, budget and citations behave exactly as in terminal.
//
// Layout, like a real chat app: a sidebar with search, the main
// chat ("Chat principal"), channels (terminal/Telegram
// threads, view-only here) and parallel chats ("Chats paralelos").
// Parallel chats are real: each has its own session thread and its
// own agent clone, so several can answer at the same time without
// crossing context or permission confirmations. Switching chats
// never waits for a pending answer; a dot marks new replies.
package desktop

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"sync"
	"time"
	"unicode"

	"github.com/iglm/chase/internal/agent"
	"github.com/iglm/chase/internal/buildinfo"
	"github.com/iglm/chase/internal/comandos"
	"github.com/iglm/chase/internal/connectors"
	"github.com/iglm/chase/internal/cosechagithub"
	"github.com/iglm/chase/internal/graph"
	"github.com/iglm/chase/internal/procgroup"
	"github.com/iglm/chase/internal/ramguard"
	"github.com/iglm/chase/internal/sandbox"
	"github.com/iglm/chase/internal/session"
	"github.com/iglm/chase/internal/turnlog"
	"github.com/iglm/chase/internal/ui"
)

// MainChatID is the desktop main chat's session id. It predates
// parallel chats, so existing desktop history stays the main chat.
const MainChatID = "desktop:local"

const parallelPrefix = "desktop:chat:"

type Server struct {
	Agent *agent.Agent
	Token string
	// AgentAPIToken is the Bearer token for the OpenAI-compatible
	// /v1 API (CHASE_AGENT_API_TOKEN). Empty = loopback only.
	AgentAPIToken string
	// Traces keeps bounded local-only timing/token traces per turn.
	Traces  *turnlog.Ring
	started time.Time
	// modeloMu serializa cambiar proveedor/modelo contra leer su
	// estado (status/modelo): el Client compartido no tiene mutex
	// propio y el sondeo del inspector corría contra el cambio.
	modeloMu sync.Mutex
	sessOnce sync.Once
}

func New(a *agent.Agent) *Server {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		// Sin azar no hay token: abortar es mejor que servir un
		// token predecible (hallazgo B1).
		panic("desktop: sin aleatoriedad para el token: " + err.Error())
	}
	tracePath := ""
	if a != nil && a.Cerebro != "" {
		tracePath = filepath.Join(a.Cerebro, ".chase", "traces.jsonl")
	}
	return &Server{Agent: a, Token: hex.EncodeToString(b),
		AgentAPIToken: agentTokenFromEnv(),
		Traces:        turnlog.NewRing(200, tracePath),
		started:       time.Now()}
}

// loopbackHost reports whether a Host/Origin authority names this
// same computer. A DNS-rebinding page arrives with the attacker's
// domain in Host even though it resolved to 127.0.0.1, so checking
// the name (not the resolved IP) is what closes C1.
func loopbackHost(authority string) bool {
	host := authority
	if h, _, err := net.SplitHostPort(authority); err == nil {
		host = h
	}
	host = strings.Trim(strings.ToLower(strings.TrimSpace(host)), "[]")
	return host == "127.0.0.1" || host == "::1" || host == "localhost"
}

// allowedDesktopHost reports whether authority's host is one
// the owner declared theirs in CHASE_DESKTOP_ALLOW_HOSTS
// (comma-separated hostnames, no scheme/port): their HTTPS
// proxy or tailnet name for the iPhone PWA. Empty (default) =
// nobody, the loopback-only rule stands untouched.
func allowedDesktopHost(authority string) bool {
	host := authority
	if h, _, err := net.SplitHostPort(authority); err == nil {
		host = h
	}
	host = strings.Trim(strings.ToLower(strings.TrimSpace(host)), "[]")
	if host == "" {
		return false
	}
	for _, want := range strings.Split(os.Getenv("CHASE_DESKTOP_ALLOW_HOSTS"), ",") {
		if strings.Trim(strings.ToLower(strings.TrimSpace(want)), "[]") == host {
			return true
		}
	}
	return false
}

// guard rejects any request whose Host is not loopback, and any
// cross-origin request (Origin present and not loopback). It wraps
// the whole mux: page, API and health alike.
func (s *Server) guard(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// The /v1 agent API is meant for other platforms/machines:
		// its own auth decides (Bearer token, or loopback-only
		// without one), the desktop Host guard would only break
		// legitimate callers and turn strict API errors (404 JSON
		// on unknown routes) into plain-text 403s.
		if r.URL.Path == "/v1" || strings.HasPrefix(r.URL.Path, "/v1/") {
			next.ServeHTTP(w, r)
			return
		}
		// PWA (iPhone): icono y service worker son publicos y sin
		// secretos. El resto sigue con la regla de siempre (C1):
		// Host no-loopback se rechaza AUN con token. La unica
		// excepcion es el host que el dueno declara suyo en
		// CHASE_DESKTOP_ALLOW_HOSTS (su proxy HTTPS / tailnet
		// para la PWA) Y con token valido; sin declarar, cerrado.
		if r.URL.Path == "/icon.png" || r.URL.Path == "/sw.js" {
			next.ServeHTTP(w, r)
			return
		}
		allowed := allowedDesktopHost(r.Host) &&
			(s.tokenOK(r.URL.Query().Get("token")) || s.tokenOK(s.requestToken(r)))
		if !loopbackHost(r.Host) && !allowed {
			http.Error(w, "host no local", http.StatusForbidden)
			return
		}
		if origin := r.Header.Get("Origin"); origin != "" {
			authority := strings.TrimPrefix(strings.TrimPrefix(origin, "http://"), "https://")
			if i := strings.Index(authority, "/"); i >= 0 {
				authority = authority[:i]
			}
			if !loopbackHost(authority) && !(allowed && allowedDesktopHost(authority)) {
				http.Error(w, "origen no local", http.StatusForbidden)
				return
			}
		}
		next.ServeHTTP(w, r)
	})
}

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(v)
}

func (s *Server) sessions() *session.Store {
	// Una sola inicialización perezosa: dos peticiones a la vez
	// con Sessions nil escribían el campo en carrera.
	s.sessOnce.Do(func() {
		if s.Agent.Sessions == nil {
			s.Agent.Sessions = session.New("")
		}
	})
	return s.Agent.Sessions
}

func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/", s.index)
	mux.HandleFunc("/manifest.webmanifest", s.manifest)
	mux.HandleFunc("/sw.js", s.serviceWorker)
	mux.HandleFunc("/icon.png", s.icon)
	mux.HandleFunc("/api/chat", s.chat)
	mux.HandleFunc("/api/chat/stream", s.chatStream)
	mux.HandleFunc("/api/chats", s.chats)
	mux.HandleFunc("/api/chats/new", s.newChat)
	mux.HandleFunc("/api/chats/rename", s.renameChat)
	mux.HandleFunc("/api/chats/delete", s.deleteChat)
	mux.HandleFunc("/api/connectors", s.connectors)
	mux.HandleFunc("/api/connectors/save", s.connectorsSave)
	mux.HandleFunc("/api/connectors/delete", s.connectorsDelete)
	mux.HandleFunc("/api/connectors/test", s.connectorsTest)
	mux.HandleFunc("/api/graph", s.graph)
	mux.HandleFunc("/api/status", s.status)
	mux.HandleFunc("/api/traces", s.traces)
	mux.HandleFunc("/api/modelo", s.modeloEstado)
	mux.HandleFunc("/api/modelo/proveedor", s.modeloProveedor)
	mux.HandleFunc("/api/modelo/modelo", s.modeloModelo)
	mux.HandleFunc("/api/modelo/probar", s.modeloProbar)
	mux.HandleFunc("/api/modelo/fuentes", s.modeloFuentes)
	mux.HandleFunc("/api/modelo/fuente", s.modeloFuente)
	mux.HandleFunc("/api/notes", s.notes)
	mux.HandleFunc("/api/notes/read", s.readNote)
	mux.HandleFunc("/api/export", s.exportChat)
	mux.HandleFunc("/api/chats/duplicar", s.duplicarChat)
	mux.HandleFunc("/api/chats/limpiar", s.limpiarChat)
	mux.HandleFunc("/api/herramientas", s.herramientas)
	mux.HandleFunc("/api/herramientas/probar", s.herramientasProbar)
	mux.HandleFunc("/api/presupuesto", s.presupuesto)
	mux.HandleFunc("/api/memoria", s.memoria)
	mux.HandleFunc("/api/archivos", s.archivos)
	mux.HandleFunc("/api/archivos/leer", s.archivoLeer)
	mux.HandleFunc("/api/archivos/descargar", s.archivoDescargar)
	mux.HandleFunc("/api/archivos/crear", s.archivoCrear)
	mux.HandleFunc("/api/memoria/nota", s.memoriaNota)
	mux.HandleFunc("/api/herramientas/habilidad", s.habilidadVer)
	mux.HandleFunc("/api/filita", s.filita)
	mux.HandleFunc("/api/filita/agregar", s.filitaAgregar)
	mux.HandleFunc("/api/filita/estado", s.filitaEstado)
	mux.HandleFunc("/api/primer-exito/visto", s.primerExitoMarcarVisto)
	mux.HandleFunc("/v1/chat/completions", s.openAIChat)
	mux.HandleFunc("/v1/models", s.openAIModels)
	// Strict API: every other /v1/* route is 404 JSON (OpenAI
	// shape), never the desktop index or plain-text NotFound.
	mux.HandleFunc("/v1", s.openAIUnknown)
	mux.HandleFunc("/v1/", s.openAIUnknown)
	mux.HandleFunc("/api/cosecha/doctor", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(cosechagithub.Doctor())
	})
	mux.HandleFunc("/api/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprintf(w, `{"ok":true,"version":%q}`, buildinfo.Version)
	})
	return s.guard(mux)
}

const sessionCookieName = "chase_session"

func (s *Server) requestToken(r *http.Request) string {
	if t := r.Header.Get("X-Chase-Token"); t != "" {
		return t
	}
	if c, err := r.Cookie(sessionCookieName); err == nil && c.Value != "" {
		return c.Value
	}
	return ""
}

func (s *Server) tokenOK(got string) bool {
	return subtle.ConstantTimeCompare([]byte(got), []byte(s.Token)) == 1
}

func (s *Server) authed(w http.ResponseWriter, r *http.Request) bool {
	if !s.tokenOK(s.requestToken(r)) {
		http.Error(w, "token", http.StatusForbidden)
		return false
	}
	return true
}

func setSessionCookie(w http.ResponseWriter, r *http.Request, token string) {
	secure := r.TLS != nil || strings.EqualFold(r.Header.Get("X-Forwarded-Proto"), "https")
	http.SetCookie(w, &http.Cookie{
		Name:     sessionCookieName,
		Value:    token,
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteStrictMode,
		Secure:   secure,
	})
}

func newCSPNonce() string {
	var b [16]byte
	_, _ = rand.Read(b[:])
	return hex.EncodeToString(b[:])
}

// index serves the page only to whoever already holds the token
// (Run opens the browser with ?token=…): the page embeds the token,
// so serving it unauthenticated handed control to any local process
// or rebound web page (C1). Sets an HttpOnly SameSite=Strict session
// cookie and applies a per-request CSP nonce (no unsafe-inline scripts).
func (s *Server) index(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}
	qTok := r.URL.Query().Get("token")
	if !s.tokenOK(qTok) && !s.tokenOK(s.requestToken(r)) {
		http.Error(w, "token", http.StatusForbidden)
		return
	}
	setSessionCookie(w, r, s.Token)
	nonce := newCSPNonce()
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Referrer-Policy", "no-referrer")
	w.Header().Set("X-Frame-Options", "DENY")
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Content-Security-Policy",
		"default-src 'self'; script-src 'self' 'nonce-"+nonce+"'; style-src 'self' 'nonce-"+nonce+"'; style-src-attr 'unsafe-inline'; img-src 'self' data: blob:; connect-src 'self'; worker-src 'self'; manifest-src 'self'; frame-ancestors 'none'; base-uri 'self'; form-action 'self'")
	html := strings.ReplaceAll(page, "__TOKEN__", s.Token)
	html = strings.ReplaceAll(html, "__NONCE__", nonce)
	// Bienvenida solo para instalación nueva sin proveedor y sin
	// «ya visto» en el servidor; si no, ni se inyecta.
	html = s.inyectarPrimerExito(html)
	// Tarjetas/plantillas slash desde el registro central de
	// comandos: el desktop nunca queda atrás de los canales.
	if data, err := json.Marshal(comandos.TarjetasDesktop()); err == nil {
		html = strings.ReplaceAll(html, "__COMANDOS_JSON__", string(data))
	}
	fmt.Fprint(w, html)
}

// graph serves the knowledge graph of the cerebro (notes,
// wikilinks, tags) built locally at 0 tokens for the Grafo section.
func (s *Server) graph(w http.ResponseWriter, r *http.Request) {
	if !s.authed(w, r) || !requireMethod(w, r, http.MethodGet) {
		return
	}
	g, err := graph.Build(s.Agent.Cerebro)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(g)
}

func (s *Server) connectors(w http.ResponseWriter, r *http.Request) {
	if !s.authed(w, r) || !requireMethod(w, r, http.MethodGet) {
		return
	}
	filter := r.URL.Query().Get("filter")
	writeJSON(w, map[string]any{
		"text": connectors.List(filter), "platform": connectors.Platform(),
		"entries": connectors.Views(filter),
	})
}

// connectorsSave includes or edits one owner connector/MCP/CLI
// from the desktop form. Validation and persistence live in the
// connectors package; secrets never pass through here (only the
// NAME of the token variable).
func (s *Server) connectorsSave(w http.ResponseWriter, r *http.Request) {
	if !s.authed(w, r) {
		return
	}
	if r.Method != http.MethodPost {
		http.Error(w, "method", http.StatusMethodNotAllowed)
		return
	}
	var e connectors.Entry
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 64*1024)).Decode(&e); err != nil {
		http.Error(w, "datos inválidos", http.StatusBadRequest)
		return
	}
	saved, err := connectors.SaveUserEntry(e)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	writeJSON(w, map[string]any{"ok": true, "id": saved.ID,
		"message": "✅ «" + saved.Name + "» guardado en este computador. Ya lo puedes probar aquí o usarlo en el chat."})
}

func (s *Server) connectorsDelete(w http.ResponseWriter, r *http.Request) {
	if !s.authed(w, r) {
		return
	}
	if r.Method != http.MethodPost {
		http.Error(w, "method", http.StatusMethodNotAllowed)
		return
	}
	var req struct {
		ID string `json:"id"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 16*1024)).Decode(&req); err != nil {
		http.Error(w, "datos inválidos", http.StatusBadRequest)
		return
	}
	if err := connectors.DeleteUserEntry(req.ID); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	writeJSON(w, map[string]any{"ok": true, "message": "🗑 «" + req.ID + "» borrado de tus conectores guardados."})
}

// connectorsTest proves one entry for real (MCP tools/list, CLI
// installed, built-in active) without executing tools or commands.
func (s *Server) connectorsTest(w http.ResponseWriter, r *http.Request) {
	if !s.authed(w, r) {
		return
	}
	if r.Method != http.MethodPost {
		http.Error(w, "method", http.StatusMethodNotAllowed)
		return
	}
	var req struct {
		ID string `json:"id"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 16*1024)).Decode(&req); err != nil {
		http.Error(w, "datos inválidos", http.StatusBadRequest)
		return
	}
	text, err := connectors.Test(req.ID)
	if err != nil {
		writeJSON(w, map[string]any{"ok": false, "message": "⚠️ " + err.Error()})
		return
	}
	writeJSON(w, map[string]any{"ok": true, "message": text})
}

// chatKind classifies a session for the sidebar. Legacy sessions
// (no Kind) are classified by ID prefix.
func chatKind(sess *session.Session) string {
	if sess.Kind != "" {
		return sess.Kind
	}
	switch {
	case sess.ID == MainChatID:
		return "principal"
	case strings.HasPrefix(sess.ID, parallelPrefix):
		return "paralelo"
	default:
		return "canal"
	}
}

func channelName(id string) string {
	switch {
	case strings.HasPrefix(id, "telegram:"):
		return "Telegram"
	case strings.HasPrefix(id, "whatsapp:"):
		return "Canal anterior"
	case strings.HasPrefix(id, "terminal:"):
		return "Terminal"
	default:
		if i := strings.Index(id, ":"); i > 0 {
			return strings.ToUpper(id[:1]) + id[1:i]
		}
		return "Canal"
	}
}

func chatTitle(sess *session.Session) string {
	if sess.Title != "" {
		return sess.Title
	}
	switch chatKind(sess) {
	case "principal":
		return "Chat principal"
	case "canal":
		return channelName(sess.ID)
	}
	if sess.LastTopic != "" {
		return sess.LastTopic
	}
	if len(sess.Turns) > 0 {
		return sess.Turns[0].User
	}
	return "Nuevo chat"
}

type chatInfo struct {
	ID       string         `json:"id"`
	Title    string         `json:"title"`
	Kind     string         `json:"kind"` // principal | paralelo | canal
	Channel  string         `json:"channel,omitempty"`
	ReadOnly bool           `json:"readonly"`
	Updated  time.Time      `json:"updated"`
	Preview  string         `json:"preview,omitempty"`
	Turns    []session.Turn `json:"turns,omitempty"`
	Summary  string         `json:"summary,omitempty"`
}

func toInfo(sess *session.Session, withTurns bool) chatInfo {
	kind := chatKind(sess)
	info := chatInfo{
		ID: sess.ID, Title: chatTitle(sess), Kind: kind,
		ReadOnly: kind == "canal", Updated: sess.Updated,
	}
	if kind == "canal" {
		info.Channel = channelName(sess.ID)
	}
	if n := len(sess.Turns); n > 0 {
		info.Preview = sess.Turns[n-1].User
	}
	if withTurns {
		info.Turns = sess.Turns
		info.Summary = sess.Summary
	}
	return info
}

// fold lowercases and strips accents so search finds "cafe" in
// "café" and vice versa. Deterministic, 0 tokens.
func fold(s string) string {
	var b strings.Builder
	for _, r := range strings.ToLower(s) {
		switch r {
		case 'á', 'à', 'ä', 'â':
			r = 'a'
		case 'é', 'è', 'ë', 'ê':
			r = 'e'
		case 'í', 'ì', 'ï', 'î':
			r = 'i'
		case 'ó', 'ò', 'ö', 'ô':
			r = 'o'
		case 'ú', 'ù', 'ü', 'û':
			r = 'u'
		case 'ñ':
			r = 'n'
		}
		if unicode.IsPrint(r) {
			b.WriteRune(r)
		}
	}
	return b.String()
}

func matches(sess *session.Session, q string) bool {
	if q == "" {
		return true
	}
	hay := fold(chatTitle(sess) + " " + sess.LastTopic + " " + sess.Summary)
	if strings.Contains(hay, q) {
		return true
	}
	for _, t := range sess.Turns {
		if strings.Contains(fold(t.User+" "+t.Assistant), q) {
			return true
		}
	}
	return false
}

// chats lists the sidebar (GET /api/chats?q=buscar) or one chat with
// its turns (GET /api/chats?id=...). The main chat always exists.
func (s *Server) chats(w http.ResponseWriter, r *http.Request) {
	if !s.authed(w, r) || !requireMethod(w, r, http.MethodGet) {
		return
	}
	store := s.sessions()
	store.Ensure(MainChatID, "Chat principal", "principal")
	w.Header().Set("Content-Type", "application/json")
	if id := r.URL.Query().Get("id"); id != "" {
		sess := store.Get(id)
		if sess == nil {
			http.Error(w, "chat no encontrado", http.StatusNotFound)
			return
		}
		_ = json.NewEncoder(w).Encode(toInfo(sess, true))
		return
	}
	q := fold(strings.TrimSpace(r.URL.Query().Get("q")))
	var principal, canales, paralelos []chatInfo
	for _, sess := range store.List() {
		if !matches(sess, q) {
			continue
		}
		info := toInfo(sess, false)
		switch info.Kind {
		case "principal":
			principal = append(principal, info)
		case "canal":
			canales = append(canales, info)
		default:
			paralelos = append(paralelos, info)
		}
	}
	// Parallel chats: most recently used first (List already is).
	sort.SliceStable(paralelos, func(i, j int) bool { return paralelos[i].Updated.After(paralelos[j].Updated) })
	_ = json.NewEncoder(w).Encode(map[string]any{
		"principal": principal, "canales": canales, "paralelos": paralelos,
	})
}

func (s *Server) newChat(w http.ResponseWriter, r *http.Request) {
	if !s.authed(w, r) || !requireMethod(w, r, http.MethodPost) {
		return
	}
	var req struct {
		Title string `json:"title"`
	}
	_ = json.NewDecoder(http.MaxBytesReader(w, r.Body, 16*1024)).Decode(&req)
	b := make([]byte, 6)
	_, _ = rand.Read(b)
	id := parallelPrefix + hex.EncodeToString(b)
	sess := s.sessions().Ensure(id, strings.TrimSpace(req.Title), "paralelo")
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(toInfo(sess, true))
}

func (s *Server) renameChat(w http.ResponseWriter, r *http.Request) {
	if !s.authed(w, r) || !requireMethod(w, r, http.MethodPost) {
		return
	}
	var req struct {
		ID    string `json:"id"`
		Title string `json:"title"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 16*1024)).Decode(&req); err != nil ||
		(req.ID != MainChatID && !strings.HasPrefix(req.ID, parallelPrefix)) ||
		strings.TrimSpace(req.Title) == "" {
		http.Error(w, "solo se renombran el chat principal y los paralelos, con título", http.StatusBadRequest)
		return
	}
	if req.ID != MainChatID && s.sessions().Get(req.ID) == nil {
		http.Error(w, "chat no encontrado", http.StatusNotFound)
		return
	}
	s.sessions().SetTitle(req.ID, req.Title, false)
	w.Header().Set("Content-Type", "application/json")
	fmt.Fprint(w, `{"ok":true}`)
}

func (s *Server) deleteChat(w http.ResponseWriter, r *http.Request) {
	if !s.authed(w, r) || !requireMethod(w, r, http.MethodPost) {
		return
	}
	var req struct {
		ID string `json:"id"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 16*1024)).Decode(&req); err != nil ||
		!strings.HasPrefix(req.ID, parallelPrefix) {
		http.Error(w, "solo se borran chats paralelos; el principal y los canales no", http.StatusBadRequest)
		return
	}
	s.sessions().Clear(req.ID)
	w.Header().Set("Content-Type", "application/json")
	fmt.Fprint(w, `{"ok":true}`)
}

type chatAttachment struct {
	Name    string `json:"name"`
	Content string `json:"content"`
}

type chatReq struct {
	ChatID      string           `json:"chat_id"`
	Message     string           `json:"message"`
	Strong      bool             `json:"strong"`
	Attachments []chatAttachment `json:"attachments,omitempty"`
}

func (s *Server) traces(w http.ResponseWriter, r *http.Request) {
	if !s.authed(w, r) || !requireMethod(w, r, http.MethodGet) {
		return
	}
	writeJSON(w, map[string]any{"summary": s.Traces.Stats(), "traces": s.Traces.List(50)})
}

func (s *Server) chat(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method", http.StatusMethodNotAllowed)
		return
	}
	if !s.authed(w, r) {
		return
	}
	var req chatReq
	// Techo declarado de entrada (0.38): CHASE_MAX_INPUT_MIB,
	// defecto 16 MiB. Un prompt larguísimo entra completo; más
	// allá se rechaza declarado (413), nunca se come sin cota.
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, ramguard.InputCapBytes(nil))).Decode(&req); err != nil {
		var maxErr *http.MaxBytesError
		if errors.As(err, &maxErr) {
			http.Error(w, "mensaje demasiado grande: techo de entrada declarado (CHASE_MAX_INPUT_MIB)", http.StatusRequestEntityTooLarge)
			return
		}
		http.Error(w, "mensaje vacío", http.StatusBadRequest)
		return
	}
	if strings.TrimSpace(req.Message) == "" {
		http.Error(w, "mensaje vacío", http.StatusBadRequest)
		return
	}
	chatID := req.ChatID
	if chatID == "" {
		chatID = MainChatID
	}
	// Channels are view-only in desktop: answering from here into a
	// another channel thread would impersonate that channel.
	if chatID != MainChatID && !strings.HasPrefix(chatID, parallelPrefix) {
		http.Error(w, "los canales son solo visualización en desktop", http.StatusForbidden)
		return
	}
	msg := req.Message
	if len(req.Attachments) > 0 {
		sbRoot := filepath.Join(s.Agent.Cerebro, ".chase", "sandbox")
		sandbox.Sweep(sbRoot, time.Now(), 24*time.Hour)
		var b strings.Builder
		b.WriteString(msg)
		for _, att := range req.Attachments {
			saved, err := sandbox.Ingest(sbRoot, chatID, att.Name, []byte(att.Content), sandbox.DefaultLimits(), 24*time.Hour)
			if err != nil {
				http.Error(w, "adjunto rechazado por sandbox: "+err.Error(), http.StatusBadRequest)
				return
			}
			clean := sandbox.StripInjections(att.Content)
			b.WriteString("\n\n")
			b.WriteString(sandbox.Fence(saved.Name, clean))
		}
		msg = b.String()
	}
	kind := "paralelo"
	if chatID == MainChatID {
		kind = "principal"
	}
	s.sessions().Ensure(chatID, "", kind)
	// Real parallelism: own agent clone per chat request, so a slow
	// model answer in one chat never blocks or crosses another.
	t0 := time.Now()
	rep, err := s.Agent.CloneForParallelChat().AnswerInSessionContext(r.Context(), chatID, msg, req.Strong)
	tr := turnlog.Trace{
		ChatID:    chatID,
		Route:     rep.Route,
		TotalMs:   time.Since(t0).Milliseconds(),
		TokensIn:  rep.Input,
		TokensOut: rep.Output,
		CacheHit:  rep.Input == 0 && rep.Output == 0 && err == nil,
	}
	if err != nil {
		tr.Error = err.Error()
	}
	s.Traces.Record(tr)
	if err == nil && kind == "paralelo" {
		// First message names the chat, unless the user named it.
		s.sessions().SetTitle(chatID, req.Message, true)
	}
	w.Header().Set("Content-Type", "application/json")
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		_ = json.NewEncoder(w).Encode(map[string]any{"error": err.Error(), "chat_id": chatID})
		return
	}
	_ = json.NewEncoder(w).Encode(map[string]any{
		"text": rep.Text, "route": rep.Route, "input": rep.Input, "output": rep.Output,
		"chat_id": chatID,
	})
}

// chatStream streams Server-Sent Events (status + final result) while
// running the turn in a goroutine bound to r.Context().
func (s *Server) chatStream(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method", http.StatusMethodNotAllowed)
		return
	}
	if !s.authed(w, r) {
		return
	}
	flusher, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "streaming no soportado", http.StatusInternalServerError)
		return
	}
	var req chatReq
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, ramguard.InputCapBytes(nil))).Decode(&req); err != nil {
		http.Error(w, "petición inválida", http.StatusBadRequest)
		return
	}
	if strings.TrimSpace(req.Message) == "" {
		http.Error(w, "mensaje vacío", http.StatusBadRequest)
		return
	}
	chatID := req.ChatID
	if chatID == "" {
		chatID = MainChatID
	}
	if chatID != MainChatID && !strings.HasPrefix(chatID, parallelPrefix) {
		http.Error(w, "los canales son solo visualización en desktop", http.StatusForbidden)
		return
	}
	w.Header().Set("Content-Type", "text/event-stream; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Connection", "keep-alive")
	sendEvent := func(event string, payload any) {
		b, _ := json.Marshal(payload)
		fmt.Fprintf(w, "event: %s\ndata: %s\n\n", event, b)
		flusher.Flush()
	}
	sendEvent("status", map[string]string{"stage": "iniciando"})
	type outMsg struct {
		rep agent.Reply
		err error
	}
	ch := make(chan outMsg, 1)
	t0 := time.Now()
	go func() {
		defer func() {
			if rec := recover(); rec != nil {
				ch <- outMsg{err: fmt.Errorf("pánico interno: %v", rec)}
			}
		}()
		rep, err := s.Agent.CloneForParallelChat().AnswerInSessionContext(r.Context(), chatID, req.Message, req.Strong)
		ch <- outMsg{rep: rep, err: err}
	}()
	ticker := time.NewTicker(1500 * time.Millisecond)
	defer ticker.Stop()
	for {
		select {
		case <-r.Context().Done():
			return
		case <-ticker.C:
			sendEvent("status", map[string]string{"stage": "procesando"})
		case res := <-ch:
			tr := turnlog.Trace{
				ChatID:    chatID,
				Route:     res.rep.Route,
				TotalMs:   time.Since(t0).Milliseconds(),
				TokensIn:  res.rep.Input,
				TokensOut: res.rep.Output,
				CacheHit:  res.rep.Input == 0 && res.rep.Output == 0 && res.err == nil,
			}
			if res.err != nil {
				tr.Error = res.err.Error()
				s.Traces.Record(tr)
				sendEvent("error", map[string]string{"error": res.err.Error()})
				return
			}
			s.Traces.Record(tr)
			sendEvent("result", map[string]any{
				"text": res.rep.Text, "route": res.rep.Route,
				"input": res.rep.Input, "output": res.rep.Output,
				"chat_id": chatID,
			})
			return
		}
	}
}

// Run listens on loopback only and opens the browser unless
// CHASE_DESKTOP_NO_OPEN=1. Port: CHASE_DESKTOP_PORT or 8765,
// falling back to a free port.
func (s *Server) Run(openBrowser bool) error {
	return s.RunContext(context.Background(), openBrowser)
}

// RunContext is Run under a caller context (daemon mode: one
// process, desktop as one goroutine among channels).
func (s *Server) RunContext(ctx context.Context, openBrowser bool) error {
	port := os.Getenv("CHASE_DESKTOP_PORT")
	if port == "" {
		port = "8765"
	}
	ln, err := net.Listen("tcp", "127.0.0.1:"+port)
	if err != nil {
		ln, err = net.Listen("tcp", "127.0.0.1:0")
		if err != nil {
			return err
		}
	}
	url := "http://" + ln.Addr().String() + "/?token=" + s.Token
	fmt.Println(ui.Banner("Desktop en " + url + " — solo en este computador. Ctrl+C para salir."))
	fmt.Println("   Chat principal, canales y chats paralelos en la barra lateral.")
	fmt.Println("   Sin Telegram: habla aquí o en terminal con: chase")
	if openBrowser {
		OpenBrowser(url)
	}
	srv := newHTTPServer(s.Handler())
	return serveGracefulCtx(ctx, srv, ln)
}

func OpenBrowser(url string) {
	// Abridor con contexto y reap: sin Wait el hijo quedaba zombi;
	// el plazo mata solo al abridor si se cuelga, nunca al
	// navegador que abrió (nieto, debe sobrevivir).
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "windows":
		cmd = exec.CommandContext(ctx, "rundll32", "url.dll,FileProtocolHandler", url)
	case "darwin":
		cmd = exec.CommandContext(ctx, "open", url)
	default:
		cmd = exec.CommandContext(ctx, "xdg-open", url)
	}
	if err := cmd.Start(); err != nil {
		cancel()
		return
	}
	go func() { <-procgroup.Reap(cmd, 0); cancel() }()
}
