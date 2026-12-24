package desktop

// OpenAI-compatible agent API: POST /v1/chat/completions and
// GET /v1/models, so any multi-agent platform that speaks the
// OpenAI shape can plug Chase in as one more agent. Auth: Bearer
// token from CHASE_AGENT_API_TOKEN; with no token configured the
// API answers loopback callers only. The desktop UI keeps its own
// token and loopback guard untouched.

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
	"os/signal"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/iglm/chase/internal/agent"
	"github.com/iglm/chase/internal/httpx"
	"github.com/iglm/chase/internal/ramguard"
)

// AgentAPITokenEnv names the env var holding the Bearer token for
// the OpenAI-compatible API. Empty = loopback only.
const AgentAPITokenEnv = "CHASE_AGENT_API_TOKEN"

func agentTokenFromEnv() string {
	return strings.TrimSpace(os.Getenv(AgentAPITokenEnv))
}

func isLoopbackRemote(remoteAddr string) bool {
	host, _, err := net.SplitHostPort(remoteAddr)
	if err != nil {
		host = remoteAddr
	}
	ip := net.ParseIP(strings.Trim(host, "[]"))
	return ip != nil && ip.IsLoopback()
}

// agentAuthed enforces the API auth rule: token configured ->
// exact Bearer required (any origin); no token -> loopback only.
func (s *Server) agentAuthed(w http.ResponseWriter, r *http.Request) bool {
	if s.AgentAPIToken == "" {
		if isLoopbackRemote(r.RemoteAddr) && loopbackHost(r.Host) {
			return true
		}
		writeAPIError(w, http.StatusForbidden,
			"sin CHASE_AGENT_API_TOKEN la API solo responde en loopback", "permission_error")
		return false
	}
	// Bearer estricto (B4, M-398): sin el prefijo exacto
	// "Bearer " no hay token válido, aunque el valor coincida;
	// antes TrimPrefix dejaba pasar el token pelado.
	got, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
	if !ok || got == "" || strings.ContainsAny(got, " \t") ||
		subtle.ConstantTimeCompare([]byte(got), []byte(s.AgentAPIToken)) != 1 {
		writeAPIError(w, http.StatusUnauthorized,
			"token Bearer inválido o ausente", "authentication_error")
		return false
	}
	return true
}

func writeAPIError(w http.ResponseWriter, code int, msg, typ string) {
	writeAPIErrorFull(w, code, msg, typ, "", code)
}

// writeAPIErrorFull emits the OpenAI error shape, param/code
// included, so strict OpenAI clients surface the real cause
// instead of a generic failure.
func writeAPIErrorFull(w http.ResponseWriter, status int, msg, typ, param string, code any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	errObj := map[string]any{"message": msg, "type": typ, "code": code}
	if param != "" {
		errObj["param"] = param
	}
	_ = json.NewEncoder(w).Encode(map[string]any{"error": errObj})
}

// validAgentModel: the API is strict about model ids. "chase" is
// the listed model (it escalates internally); "chase-strong" is
// accepted as the explicit strong tier. Anything else is a
// client typo and must fail loudly with 400, never silently
// answer under a model name Chase does not have.
func validAgentModel(model string) bool {
	switch strings.TrimSpace(model) {
	case "", "chase", "chase-strong":
		return true
	}
	return false
}

// openAIUnknown: any other /v1/* route is a strict 404 in OpenAI
// JSON shape, never the desktop page or a plain-text NotFound.
func (s *Server) openAIUnknown(w http.ResponseWriter, r *http.Request) {
	writeAPIErrorFull(w, http.StatusNotFound,
		"ruta no encontrada: "+r.Method+" "+r.URL.Path+
			" (rutas válidas: POST /v1/chat/completions, GET /v1/models)",
		"invalid_request_error", "", "not_found")
}

func (s *Server) openAIModels(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeAPIError(w, http.StatusMethodNotAllowed, "method", "invalid_request_error")
		return
	}
	if !s.agentAuthed(w, r) {
		return
	}
	now := time.Now().Unix()
	writeJSON(w, map[string]any{
		"object": "list",
		"data": []map[string]any{
			{"id": "chase", "object": "model", "created": now, "owned_by": "chase"},
		},
	})
}

type oaMessage struct {
	Role    string          `json:"role"`
	Content json.RawMessage `json:"content"`
}

// text flattens OpenAI content: plain string or parts array.
func (m oaMessage) text() string {
	var s string
	if json.Unmarshal(m.Content, &s) == nil {
		return s
	}
	var parts []struct {
		Type string `json:"type"`
		Text string `json:"text"`
	}
	if json.Unmarshal(m.Content, &parts) == nil {
		var out []string
		for _, p := range parts {
			if p.Text != "" {
				out = append(out, p.Text)
			}
		}
		return strings.Join(out, "\n")
	}
	return ""
}

type oaRequest struct {
	Model    string      `json:"model"`
	Messages []oaMessage `json:"messages"`
	Stream   bool        `json:"stream"`
	User     string      `json:"user"`
	Session  string      `json:"session"`
}

// sanitizeSession keeps a caller-chosen session id safe as a
// session-store key: letters, digits and -_.: only, bounded.
func sanitizeSession(id string) string {
	id = strings.TrimSpace(id)
	var b strings.Builder
	for _, r := range id {
		if b.Len() >= 80 {
			break
		}
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9',
			r == '-', r == '_', r == '.', r == ':':
			b.WriteRune(r)
		default:
			b.WriteRune('-')
		}
	}
	return b.String()
}

func (s *Server) openAIChat(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeAPIError(w, http.StatusMethodNotAllowed, "method", "invalid_request_error")
		return
	}
	if !s.agentAuthed(w, r) {
		return
	}
	var req oaRequest
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, ramguard.InputCapBytes(nil))).Decode(&req); err != nil {
		var maxErr *http.MaxBytesError
		if errors.As(err, &maxErr) {
			writeAPIError(w, http.StatusRequestEntityTooLarge, "cuerpo demasiado grande: techo de entrada declarado (CHASE_MAX_INPUT_MIB)", "invalid_request_error")
			return
		}
		writeAPIError(w, http.StatusBadRequest, "JSON inválido", "invalid_request_error")
		return
	}
	if !validAgentModel(req.Model) {
		writeAPIErrorFull(w, http.StatusBadRequest,
			fmt.Sprintf("modelo inválido %q: el modelo de esta API es «chase» (GET /v1/models)", strings.TrimSpace(req.Model)),
			"invalid_request_error", "model", "model_not_found")
		return
	}
	// Last user message is the turn; system + earlier history only
	// seed a fresh session, so stateless clients that resend the
	// whole transcript do not duplicate context turn after turn.
	lastUser, prompt := -1, ""
	for i, m := range req.Messages {
		if m.Role == "user" && strings.TrimSpace(m.text()) != "" {
			lastUser, prompt = i, m.text()
		}
	}
	if lastUser < 0 {
		writeAPIError(w, http.StatusBadRequest, "falta un mensaje user", "invalid_request_error")
		return
	}
	sessionID := sanitizeSession(r.Header.Get("X-Chase-Session"))
	if sessionID == "" {
		sessionID = sanitizeSession(req.Session)
	}
	if sessionID == "" {
		sessionID = sanitizeSession(req.User)
	}
	if sessionID == "" {
		sessionID = "default"
	}
	chatID := "api:" + sessionID
	s.sessions().Ensure(chatID, "", "canal")
	if sess := s.sessions().Get(chatID); sess != nil && len(sess.Turns) == 0 && lastUser > 0 {
		var seed []string
		for _, m := range req.Messages[:lastUser] {
			if t := strings.TrimSpace(m.text()); t != "" {
				seed = append(seed, m.Role+": "+t)
			}
		}
		if len(seed) > 0 {
			prompt = "Contexto previo de esta conversación:\n" +
				strings.Join(seed, "\n") + "\n\nMensaje actual: " + prompt
		}
	}
	model := strings.TrimSpace(req.Model)
	strong := model == "chase-strong"
	if model == "" {
		model = "chase"
	}
	rep, err := s.Agent.CloneForParallelChat().AnswerInSessionContext(r.Context(), chatID, prompt, strong)
	if err != nil {
		writeAPIError(w, http.StatusInternalServerError, err.Error(), "server_error")
		return
	}
	idBytes := make([]byte, 8)
	_, _ = rand.Read(idBytes)
	id := "chatcmpl-" + hex.EncodeToString(idBytes)
	created := time.Now().Unix()
	if req.Stream {
		s.streamChat(r.Context(), w, id, created, model, rep.Text)
		return
	}
	writeJSON(w, map[string]any{
		"id": id, "object": "chat.completion", "created": created, "model": model,
		"choices": []map[string]any{{
			"index":         0,
			"message":       map[string]any{"role": "assistant", "content": rep.Text},
			"finish_reason": "stop",
		}},
		"usage": map[string]any{
			"prompt_tokens": rep.Input, "completion_tokens": rep.Output,
			"total_tokens": rep.Input + rep.Output,
		},
		"chase_route": rep.Route, "chase_session": sessionID,
	})
}

// streamChat emits the finished answer as SSE deltas (word-sized
// chunks) in the OpenAI chunk shape, ending with [DONE]. The
// answer is computed whole first: Chase verifies before sending,
// so streaming here is transport, not token-by-token generation.
func (s *Server) streamChat(ctx context.Context, w http.ResponseWriter, id string, created int64, model, text string) {
	flusher, ok := w.(http.Flusher)
	if !ok {
		writeAPIError(w, http.StatusInternalServerError, "streaming no soportado", "server_error")
		return
	}
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	// Desconexión del cliente (B4, M-398): si el contexto muere o
	// la escritura falla, el stream se corta ahí; antes se seguía
	// escribiendo a un socket muerto hasta agotar el texto.
	chunk := func(delta map[string]any, finish any) bool {
		if ctx.Err() != nil {
			return false
		}
		payload := map[string]any{
			"id": id, "object": "chat.completion.chunk", "created": created, "model": model,
			"choices": []map[string]any{{"index": 0, "delta": delta, "finish_reason": finish}},
		}
		b, _ := json.Marshal(payload)
		if _, err := fmt.Fprintf(w, "data: %s\n\n", b); err != nil {
			return false
		}
		flusher.Flush()
		return ctx.Err() == nil
	}
	if !chunk(map[string]any{"role": "assistant"}, nil) {
		return
	}
	for _, word := range strings.SplitAfter(text, " ") {
		if word != "" && !chunk(map[string]any{"content": word}, nil) {
			return
		}
	}
	if !chunk(map[string]any{}, "stop") {
		return
	}
	if _, err := fmt.Fprint(w, "data: [DONE]\n\n"); err != nil {
		return
	}
	flusher.Flush()
}

// RunAPI serves only the HTTP handler (desktop UI + /v1 API) on
// addr (CHASE_API_ADDR, default 127.0.0.1:8765). Binding beyond
// loopback requires CHASE_AGENT_API_TOKEN: an open agent API on a
// network without a token is never served.
func (s *Server) RunAPI(addr string) error {
	return s.RunAPIContext(context.Background(), addr)
}

// RunAPIContext is RunAPI under a caller context (daemon mode).
// The same server serves the desktop UI and /v1: in the daemon,
// api+desktop are one goroutine, not two processes.
func (s *Server) RunAPIContext(ctx context.Context, addr string) error {
	if addr == "" {
		addr = os.Getenv("CHASE_API_ADDR")
	}
	if addr == "" {
		addr = "127.0.0.1:8765"
	}
	host, _, err := net.SplitHostPort(addr)
	if err != nil {
		return fmt.Errorf("dirección inválida %q: %w", addr, err)
	}
	ip := net.ParseIP(strings.Trim(host, "[]"))
	loopback := host == "localhost" || (ip != nil && ip.IsLoopback())
	if !loopback && s.AgentAPIToken == "" {
		return fmt.Errorf("para escuchar fuera de loopback (%s) define %s primero", addr, AgentAPITokenEnv)
	}
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		return err
	}
	fmt.Printf("Chase API en http://%s/v1 (OpenAI-compatible: /v1/chat/completions, /v1/models)\n", ln.Addr())
	if s.AgentAPIToken == "" {
		fmt.Println("   Sin token: solo loopback. Define " + AgentAPITokenEnv + " para conectar otra plataforma.")
	} else {
		fmt.Println("   Auth: Bearer " + AgentAPITokenEnv + " (el token no se imprime).")
	}
	if !loopback {
		// PWA iPhone: la URL con token solo se imprime en la
		// terminal del dueno, igual que en `chase desktop`.
		// Abrirla en Safari y Anadir a pantalla de inicio.
		fmt.Printf("   Desktop/PWA (iPhone): http://%s/?token=%s\n", ln.Addr(), s.Token)
		fmt.Println("   Esa URL lleva tu token: no la compartas. Por HTTPS (Tailscale Serve/proxy) el service worker cachea el icono y avisa si Chase esta apagado.")
		fmt.Println("   Si abres por un proxy/tailnet, declara ese host: CHASE_DESKTOP_ALLOW_HOSTS=<tu-host> (sin declararlo, el guard lo rechaza aun con token).")
	}
	srv := newHTTPServer(s.Handler())
	return serveGracefulCtx(ctx, srv, ln)
}

// newHTTPServer bounds idle connections (0.38): a resident
// server must not accumulate dead keep-alive sockets forever.
// P1: además semáforo de concurrencia (64 en vuelo, 503 al
// saturar) — una avalancha no acumula goroutines sin cota.
// Sin WriteTimeout: chat/stream legítimos tardan minutos.
func newHTTPServer(h http.Handler) *http.Server {
	return httpx.Server("", h, 64)
}

// serveGraceful serves until SIGINT/SIGTERM, then shuts down and
// returns nil so main's defers run and the local-model engine
// process group is killed instead of orphaned. A signal used to
// kill the process mid-Serve, skipping every deferred cleanup.
func serveGraceful(srv *http.Server, ln net.Listener) error {
	return serveGracefulCtx(context.Background(), srv, ln)
}

func serveGracefulCtx(parent context.Context, srv *http.Server, ln net.Listener) error {
	ctx, stop := signal.NotifyContext(parent, os.Interrupt, syscall.SIGTERM)
	defer stop()
	errCh := make(chan error, 1)
	go func() { errCh <- srv.Serve(ln) }()
	select {
	case err := <-errCh:
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}
		return err
	case <-ctx.Done():
		shutCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = srv.Shutdown(shutCtx)
		<-errCh
		return nil
	}
}

// StartAgentAPI arranca la API en addr si no responde ya ahí
// (comando /api del dueño). Si otro proceso Chase ya la sirve
// (p. ej. el servicio chase-api), el sondeo con el token lo
// detecta y no se duplica. El token nunca se imprime.
// agentAPIServers registra las API arrancadas en este proceso
// para poder pararlas: antes StartAgentAPI lanzaba Serve en una
// goroutine huérfana sin forma de cerrarla.
var (
	agentAPIMu      sync.Mutex
	agentAPIServers = map[string]*http.Server{}
)

// StopAgentAPI cierra la API arrancada en proceso en addr, si la
// hay. Devuelve si había una.
func StopAgentAPI(addr string) bool {
	agentAPIMu.Lock()
	srv := agentAPIServers[addr]
	delete(agentAPIServers, addr)
	agentAPIMu.Unlock()
	if srv == nil {
		return false
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_ = srv.Shutdown(ctx)
	return true
}

func StartAgentAPI(a *agent.Agent, token, addr string) (bool, error) {
	if ProbeAgentAPI(addr, token) {
		return true, nil
	}
	s := New(a.CloneForParallelChat())
	s.AgentAPIToken = token
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		// Carrera o servicio ajeno: si responde con el token, vale.
		if ProbeAgentAPI(addr, token) {
			return true, nil
		}
		return false, err
	}
	srv := newHTTPServer(s.Handler())
	agentAPIMu.Lock()
	agentAPIServers[addr] = srv
	agentAPIMu.Unlock()
	serveDone := make(chan struct{})
	go func() {
		defer close(serveDone)
		_ = srv.Serve(ln)
		agentAPIMu.Lock()
		if agentAPIServers[addr] == srv {
			delete(agentAPIServers, addr)
		}
		agentAPIMu.Unlock()
	}()
	for i := 0; i < 30; i++ {
		if ProbeAgentAPI(addr, token) {
			return false, nil
		}
		select {
		case <-serveDone:
			return false, fmt.Errorf("la API se detuvo al arrancar en %s", addr)
		case <-time.After(100 * time.Millisecond):
		}
	}
	// Fuga cerrada (B4, M-398): si el sondeo nunca da por buena la
	// API, el listener y su goroutine no quedan huérfanos ocupando
	// el puerto; se cierra y se desregistra antes de declarar el
	// fallo, para que un reintento pueda volver a escuchar ahí.
	_ = srv.Close()
	agentAPIMu.Lock()
	if agentAPIServers[addr] == srv {
		delete(agentAPIServers, addr)
	}
	agentAPIMu.Unlock()
	<-serveDone
	return false, fmt.Errorf("la API no respondió tras arrancar en %s", addr)
}

// ProbeAgentAPI: GET /v1/models con el token; 200 = corriendo.
func ProbeAgentAPI(addr, token string) bool {
	host, port, err := net.SplitHostPort(addr)
	if err != nil {
		return false
	}
	if host == "" || host == "0.0.0.0" || host == "::" {
		host = "127.0.0.1"
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet,
		"http://"+net.JoinHostPort(host, port)+"/v1/models", nil)
	if err != nil {
		return false
	}
	req.Header.Set("Authorization", "Bearer "+token)
	client := &http.Client{Timeout: 2 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return false
	}
	defer resp.Body.Close()
	return resp.StatusCode == http.StatusOK
}
