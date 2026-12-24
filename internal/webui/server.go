package webui

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"html/template"
	"net"
	"net/http"
	"strings"

	"github.com/iglm/chase/internal/httpx"
)

const DefaultListenAddr = "127.0.0.1:8080"

// MaxFormBytes acota el cuerpo de cualquier POST del panel
// (M-398): el comparador admite dos textos de 8 MiB, así que el
// techo es 20 MiB con el sobre del formulario; más que eso no se
// carga en RAM, se rechaza con 413.
const MaxFormBytes = 20 << 20

// Config inyecta los servicios existentes; todo es opcional y
// degrada honesto (sin fingir datos) si falta una pieza.
type Config struct {
	Addr           string
	DoctorRun      func(ctx context.Context) (string, error)
	UsageSummary   func(sessionID, provider string) (string, error)
	DiffAudit      func(basePath, targetPath string) (any, error)
	GetProfile     func() (string, error)
	SetProfile     func(profile string) error
	DiffBasePath   string
	DiffTargetPath string
	// Profundidad real, no juguete de tres botones (Lucas):
	// chat con el agente de verdad, aprobaciones y mantenimiento.
	Chat        func(ctx context.Context, msg string) (string, error)
	Approvals   func() (string, error)
	Maintenance func(ctx context.Context) (string, error)
}

type Server struct {
	cfg  Config
	tmpl *template.Template
}

type pageData struct {
	ActiveProfile string
	Doctor        string
	Usage         string
	Notice        string
	Profiles      []string
}

var panelTemplate = template.Must(template.New("panel").Parse(`<!doctype html>
<html lang="es"><head><meta charset="utf-8">
<meta name="viewport" content="width=device-width,initial-scale=1">
<title>Chase — Panel local</title>
<style>
body{margin:0;font-family:system-ui,sans-serif;background:#0f172a;color:#f8fafc;padding:16px}
.wrap{max-width:860px;margin:0 auto;display:grid;gap:14px}
.card{background:#1e293b;border-radius:14px;padding:16px;border:1px solid #334155}
.btn{display:inline-block;text-decoration:none;background:#38bdf8;color:#04101c;font-weight:700;padding:14px;border-radius:10px;border:0;cursor:pointer;font-size:1.05rem}
.sec{background:#334155;color:#f8fafc}
.row{display:flex;flex-wrap:wrap;gap:8px;align-items:center}
select{padding:13px;border-radius:10px;font-size:1.05rem}
pre{white-space:pre-wrap;word-break:break-word}
.muted{color:#94a3b8}.notice{background:#14532d;padding:10px;border-radius:10px}
</style></head><body><div class="wrap">
<div class="card"><h1>🐶 Chase — campo y ciudad</h1>
<p>Perfil activo: <strong>{{.ActiveProfile}}</strong></p>
{{if .Notice}}<p class="notice">{{.Notice}}</p>{{end}}
<pre>{{.Doctor}}</pre></div>
<div class="card"><h2>Modo de motor</h2>
<form class="row" method="post" action="/profile">
<select name="profile" aria-label="Perfil de motor">
{{range .Profiles}}<option value="{{.}}" {{if eq . $.ActiveProfile}}selected{{end}}>{{.}}</option>{{end}}
</select><button class="btn" type="submit">Aplicar</button></form>
<p class="muted">offline_only: solo local. fast: local primero y salto libre a la nube. code/long_context: nube primero. auto: según hardware y señal. Ningún perfil bloquea proveedores: el router usa el catálogo vivo completo.</p></div>
<div class="card"><h2>¿Qué necesitas?</h2><div class="row">
<a class="btn" href="/chat">💬 Preguntar</a>
<a class="btn sec" href="/diff">📄 Comparar documentos</a>
<a class="btn sec" href="/approvals">✅ Aprobaciones</a>
<a class="btn sec" href="/maintenance">🩺 Diagnóstico y mantenimiento</a>
<a class="btn sec" href="/start">🚀 Empezar aquí</a></div>
<p class="muted">Profundidad real detrás de cada tarjeta: el chat es el agente completo, comparar caza contradicciones, aprobaciones consume una sola vez y mantenimiento poda solo terminales viejas.</p></div>
<pre>{{.Usage}}</pre></div>
</div></body></html>`))

// NewServer valida loopback de verdad: el panel nunca se expone
// en la red local por accidente (el desktop completo ya tiene su
// propio token; este panel ligero es solo para el propio equipo).
func NewServer(cfg Config) (*Server, error) {
	if strings.TrimSpace(cfg.Addr) == "" {
		cfg.Addr = DefaultListenAddr
	}
	host, port, err := net.SplitHostPort(cfg.Addr)
	if err != nil {
		return nil, fmt.Errorf("dirección inválida %q: %w", cfg.Addr, err)
	}
	if host == "" || host == "localhost" {
		host = "127.0.0.1"
	}
	ip := net.ParseIP(host)
	if ip == nil || !ip.IsLoopback() {
		return nil, fmt.Errorf("webui solo escucha en loopback, no en %q", cfg.Addr)
	}
	cfg.Addr = net.JoinHostPort(host, port)
	if cfg.GetProfile == nil {
		cfg.GetProfile = func() (string, error) { return "auto", nil }
	}
	if cfg.SetProfile == nil {
		cfg.SetProfile = func(string) error { return nil }
	}
	return &Server{cfg: cfg, tmpl: panelTemplate}, nil
}

func (s *Server) Addr() string { return s.cfg.Addr }

func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/", s.handleIndex)
	mux.HandleFunc("/profile", s.handleProfile)
	mux.HandleFunc("/api/doctor", s.handleDoctor)
	mux.HandleFunc("/api/usage-summary", s.handleUsage)
	mux.HandleFunc("/api/docdiff", s.handleDocDiff)
	mux.HandleFunc("/chat", s.handleChat)
	mux.HandleFunc("/diff", s.handleDiffView)
	mux.HandleFunc("/approvals", s.handleApprovals)
	mux.HandleFunc("/maintenance", s.handleMaintenance)
	mux.HandleFunc("/start", s.handleStart)
	mux.HandleFunc("/onboarding", s.handleOnboarding)
	return loopbackOnly(mux)
}

// parseForm acota y parsea el formulario declarando el error:
// cuerpo demasiado grande es 413, formulario roto es 400. Antes
// varios handlers ignoraban el error de ParseForm y seguían con
// valores vacíos o truncados en silencio.
func parseForm(w http.ResponseWriter, r *http.Request) bool {
	if err := r.ParseForm(); err != nil {
		var maxErr *http.MaxBytesError
		if errors.As(err, &maxErr) {
			http.Error(w, "formulario demasiado grande (tope 20 MiB)", http.StatusRequestEntityTooLarge)
		} else {
			http.Error(w, "formulario inválido", http.StatusBadRequest)
		}
		return false
	}
	return true
}

// loopbackOnly es el guard anti-CSRF del panel (B2, M-398):
// Host y remoto loopback (anti DNS-rebinding), Origin/Sec-Fetch
// de navegador solo locales en métodos que cambian estado —una
// página ajena abierta en el navegador ya no puede hacer POST a
// /profile, /chat o /maintenance— y cuerpo acotado a MaxFormBytes.
func loopbackOnly(next http.Handler) http.Handler {
	return httpx.LoopbackCSRFGuard(MaxFormBytes, next)
}

func (s *Server) ListenAndServe() error {
	// Timeouts de cabecera/idle + semáforo de concurrencia: el
	// panel es residente y un cliente lento no debe acumular
	// goroutines. Sin WriteTimeout: el chat del panel puede
	// tardar lo que tarde el modelo.
	srv := httpx.Server(s.cfg.Addr, s.Handler(), 32)
	return srv.ListenAndServe()
}

func (s *Server) doctorText(ctx context.Context) string {
	if s.cfg.DoctorRun == nil {
		return "Diagnóstico no configurado en este arranque; usa «chase doctor» o /doctor."
	}
	out, err := s.cfg.DoctorRun(ctx)
	if err != nil {
		return "Diagnóstico no disponible: " + err.Error()
	}
	return out
}

func (s *Server) usageText(session, provider string) (string, error) {
	if s.cfg.UsageSummary == nil {
		return "Consumo no configurado en este arranque; usa «chase usage-summary».", nil
	}
	return s.cfg.UsageSummary(session, provider)
}

func (s *Server) handleIndex(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		http.Error(w, "método no permitido", http.StatusMethodNotAllowed)
		return
	}
	active, err := s.cfg.GetProfile()
	if err != nil || !PerfilValido(active) {
		active = "auto"
	}
	usage, uerr := s.usageText("", "")
	if uerr != nil {
		usage = "Consumo no disponible: " + uerr.Error()
	}
	notice := ""
	if r.URL.Query().Get("saved") == "1" {
		notice = "Perfil actualizado; ningún proveedor quedó bloqueado."
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if r.Method == http.MethodHead {
		return
	}
	data := pageData{ActiveProfile: active, Doctor: s.doctorText(r.Context()),
		Usage: usage, Notice: notice, Profiles: Perfiles}
	if err := s.tmpl.Execute(w, data); err != nil {
		http.Error(w, "error renderizando panel", http.StatusInternalServerError)
	}
}

func (s *Server) handleProfile(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "método no permitido", http.StatusMethodNotAllowed)
		return
	}
	if !parseForm(w, r) {
		return
	}
	prof := strings.ToLower(strings.TrimSpace(r.FormValue("profile")))
	if prof == "" {
		prof = "auto"
	}
	if !PerfilValido(prof) {
		http.Error(w, "perfil no soportado", http.StatusBadRequest)
		return
	}
	if err := s.cfg.SetProfile(prof); err != nil {
		http.Error(w, "error guardando perfil: "+err.Error(), http.StatusInternalServerError)
		return
	}
	http.Redirect(w, r, "/?saved=1", http.StatusSeeOther)
}

func (s *Server) handleDoctor(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "método no permitido", http.StatusMethodNotAllowed)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"doctor": s.doctorText(r.Context())})
}

func (s *Server) handleUsage(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "método no permitido", http.StatusMethodNotAllowed)
		return
	}
	q := r.URL.Query()
	out, err := s.usageText(q.Get("session"), q.Get("provider"))
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"usage": out})
}

func (s *Server) handleDocDiff(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "método no permitido", http.StatusMethodNotAllowed)
		return
	}
	if s.cfg.DiffAudit == nil {
		writeJSON(w, http.StatusNotImplemented, map[string]string{"error": "diff-audit no configurado"})
		return
	}
	base := r.URL.Query().Get("base")
	if base == "" {
		base = s.cfg.DiffBasePath
	}
	target := r.URL.Query().Get("target")
	if target == "" {
		target = s.cfg.DiffTargetPath
	}
	if strings.TrimSpace(base) == "" || strings.TrimSpace(target) == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "faltan rutas base y target"})
		return
	}
	rep, err := s.cfg.DiffAudit(base, target)
	if err != nil {
		status := http.StatusBadRequest
		if errors.Is(err, context.Canceled) {
			status = http.StatusRequestTimeout
		}
		writeJSON(w, status, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, rep)
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

var viewTemplate = template.Must(template.New("view").Parse(`<!doctype html>
<html lang="es"><head><meta charset="utf-8">
<meta name="viewport" content="width=device-width,initial-scale=1">
<title>Chase — {{.Title}}</title>
<style>body{margin:0;font-family:system-ui,sans-serif;background:#0f172a;color:#f8fafc;padding:16px}
.wrap{max-width:860px;margin:0 auto;display:grid;gap:14px}
.card{background:#1e293b;border-radius:14px;padding:16px;border:1px solid #334155}
.btn{display:inline-block;background:#38bdf8;color:#04101c;font-weight:700;padding:14px;border-radius:10px;border:0;cursor:pointer;font-size:1.05rem;text-decoration:none}
input,textarea{width:100%;box-sizing:border-box;padding:13px;border-radius:10px;font-size:1.05rem;margin:6px 0}
pre{white-space:pre-wrap;word-break:break-word}a{color:#38bdf8}</style></head>
<body><div class="wrap"><div class="card">
<p><a href="/">← Chase</a></p><h1>{{.Title}}</h1>{{.Body}}
{{if .Result}}<pre>{{.Result}}</pre>{{end}}
</div></div></body></html>`))

type viewData struct {
	Title  string
	Body   template.HTML
	Result string
}

func (s *Server) renderView(w http.ResponseWriter, title, body, result string) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_ = viewTemplate.Execute(w, viewData{Title: title, Body: template.HTML(body), Result: result})
}

func (s *Server) handleChat(w http.ResponseWriter, r *http.Request) {
	active, _ := s.cfg.GetProfile()
	form := `<form method="post" action="/chat"><label>Motor para esta consulta: <select name="profile">`
	for _, p := range Perfiles {
		sel := ""
		if p == active {
			sel = " selected"
		}
		form += `<option value="` + p + `"` + sel + `>` + p + `</option>`
	}
	form += `</select></label><textarea name="msg" rows="4" placeholder="Pregunta en palabras ordinarias…"></textarea><button class="btn" type="submit">Preguntar</button></form><p>Sin señal responde lo determinista y el modelo local; con señal escala a cualquier proveedor del catálogo vivo.</p>`
	if r.Method == http.MethodGet {
		s.renderView(w, "💬 Preguntar", form, "")
		return
	}
	if r.Method != http.MethodPost {
		http.Error(w, "método no permitido", http.StatusMethodNotAllowed)
		return
	}
	if !parseForm(w, r) {
		return
	}
	msg := strings.TrimSpace(r.FormValue("msg"))
	if prof := strings.ToLower(strings.TrimSpace(r.FormValue("profile"))); PerfilValido(prof) {
		_ = s.cfg.SetProfile(prof)
	}
	if msg == "" {
		s.renderView(w, "💬 Preguntar", form, "Escribe tu pregunta.")
		return
	}
	if s.cfg.Chat == nil {
		s.renderView(w, "💬 Preguntar", form, "Chat no configurado en este arranque; usa el desktop, la APK o Telegram.")
		return
	}
	out, err := s.cfg.Chat(r.Context(), msg)
	if err != nil {
		out = "No pude responder: " + err.Error()
	}
	s.renderView(w, "💬 Preguntar", form, out)
}

func (s *Server) handleDiffView(w http.ResponseWriter, r *http.Request) {
	form := `<form method="post" action="/diff"><textarea name="base_text" rows="6" placeholder="Pega la versión anterior…"></textarea><textarea name="target_text" rows="6" placeholder="Pega la versión nueva…"></textarea><button class="btn" type="submit">Comparar textos</button></form><form method="get" action="/diff"><input name="base" placeholder="Ruta documento A"><input name="target" placeholder="Ruta documento B"><button class="btn" type="submit">Comparar archivos</button></form><p>Determinista, 0 tokens, lectura acotada a 8 MiB: cambios de línea y contradicciones de clave.</p>`
	if r.Method == http.MethodPost {
		if !parseForm(w, r) {
			return
		}
		a, b := r.FormValue("base_text"), r.FormValue("target_text")
		if strings.TrimSpace(a) == "" && strings.TrimSpace(b) == "" {
			s.renderView(w, "📄 Comparar documentos", form, "Pega al menos un texto para comparar.")
			return
		}
		if len(a) > int(DefaultWebDiffMaxBytes) || len(b) > int(DefaultWebDiffMaxBytes) {
			s.renderView(w, "📄 Comparar documentos", form, "Texto demasiado grande (tope 8 MiB).")
			return
		}
		s.renderView(w, "📄 Comparar documentos", form, campohibridoDiff(a, b))
		return
	}
	base, target := r.URL.Query().Get("base"), r.URL.Query().Get("target")
	if base == "" || target == "" || s.cfg.DiffAudit == nil {
		s.renderView(w, "📄 Comparar documentos", form, "")
		return
	}
	rep, err := s.cfg.DiffAudit(base, target)
	if err != nil {
		s.renderView(w, "📄 Comparar documentos", form, "Error: "+err.Error())
		return
	}
	if dr, ok := rep.(DiffResult); ok {
		s.renderView(w, "📄 Comparar documentos", form, dr.Report)
		return
	}
	raw, _ := json.MarshalIndent(rep, "", "  ")
	s.renderView(w, "📄 Comparar documentos", form, string(raw))
}

func (s *Server) handleApprovals(w http.ResponseWriter, r *http.Request) {
	out := "Aprobaciones no configuradas en este arranque; usa «chase approvals list»."
	if s.cfg.Approvals != nil {
		if txt, err := s.cfg.Approvals(); err == nil {
			out = txt
		} else {
			out = "Error: " + err.Error()
		}
	}
	s.renderView(w, "✅ Aprobaciones", `<p>La cola local es la fuente de verdad. Aprobar consume una sola vez, anti-replay. Aprueba o rechaza en palabras ordinarias en el chat («aprueba &lt;id&gt;») o con <code>chase approvals approve &lt;id&gt;</code>.</p>`, out)
}

func (s *Server) handleMaintenance(w http.ResponseWriter, r *http.Request) {
	out := s.doctorText(r.Context())
	if usage, err := s.usageText("", ""); err == nil {
		out += "\n" + usage
	}
	if r.Method == http.MethodPost {
		if !parseForm(w, r) {
			return
		}
		if r.FormValue("mode") == "dry" {
			out += "\nSimulación: no se borró nada. La poda real solo quita aprobaciones terminales viejas."
		} else if s.cfg.Maintenance != nil {
			if txt, err := s.cfg.Maintenance(r.Context()); err == nil {
				out += "\n" + txt
			} else {
				out += "\nMantenimiento: " + err.Error()
			}
		}
	}
	s.renderView(w, "🩺 Diagnóstico y mantenimiento",
		`<form method="post" action="/maintenance"><button class="btn" type="submit" name="mode" value="run">Podar terminales viejas (seguro)</button> <button class="btn" type="submit" name="mode" value="dry">Simular (sin borrar)</button></form><p>Solo borra aprobaciones terminales viejas; pendientes intactas. Nada se publica ni se gasta.</p>`, out)
}

func (s *Server) handleStart(w http.ResponseWriter, r *http.Request) {
	s.renderView(w, "🚀 Empezar aquí", `<ol>
<li><strong>Instala y abre</strong> — un comando o la APK; en Termux, «Abrir Chase».</li>
<li><strong>Elige tu motor</strong> — «descárgalo» para el modelo local offline, o /provider para cualquiera del catálogo vivo de proveedores.</li>
<li><strong>Primera tarea real</strong> — pregunta en el chat, compara documentos o captura una nota de campo.</li></ol>`, "")
}

// handleOnboarding: bienvenida de 3 pasos (equipo, conexión,
// motor). Guarda el perfil elegido; nunca bloquea proveedores.
func (s *Server) handleOnboarding(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodPost {
		if !parseForm(w, r) {
			return
		}
		prof := strings.ToLower(strings.TrimSpace(r.FormValue("profile")))
		if !PerfilValido(prof) {
			prof = "auto"
		}
		if err := s.cfg.SetProfile(prof); err != nil {
			s.renderView(w, "🚀 Bienvenida", "", "Error guardando: "+err.Error())
			return
		}
		http.Redirect(w, r, "/?saved=1", http.StatusSeeOther)
		return
	}
	s.renderView(w, "🚀 Bienvenida en 3 pasos", `<form method="post" action="/onboarding">
<p><strong>1. Tu equipo:</strong> <select name="device"><option value="termux">Celular / Termux</option><option value="pc">Computador</option><option value="server">Servidor</option></select></p>
<p><strong>2. Tu conexión:</strong> <select name="connection"><option value="hybrid">A veces sin señal (híbrido)</option><option value="offline">Casi nunca hay señal</option><option value="online">Siempre hay internet</option></select></p>
<p><strong>3. Tu motor:</strong> <select name="profile"><option value="auto">Automático según equipo y señal</option><option value="offline_only">Solo local, sin nube</option><option value="fast">Local primero, nube libre</option><option value="code">Nube primero (código)</option><option value="long_context">Nube primero (documentos largos)</option></select></p>
<button class="btn" type="submit">Guardar y abrir Chase</button></form>
<p>Con cualquier proveedor del catálogo vivo; puedes cambiarlo cuando quieras.</p>`, "")
}
