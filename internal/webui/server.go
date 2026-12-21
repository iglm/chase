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
	"time"
)

const DefaultListenAddr = "127.0.0.1:8080"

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
<div class="card"><h2>Herramientas</h2><div class="row">
<a class="btn" href="/api/doctor">Diagnóstico</a>
<a class="btn sec" href="/api/usage-summary">Mi consumo</a>
<a class="btn sec" href="/api/docdiff">Comparar documentos</a></div>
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
	return loopbackOnly(mux)
}

// loopbackOnly rechaza Host no-loopback (DNS rebinding) y
// llamadores que no vengan del propio equipo.
func loopbackOnly(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		host := r.Host
		if h, _, err := net.SplitHostPort(host); err == nil {
			host = h
		}
		if host != "localhost" {
			if ip := net.ParseIP(host); ip == nil || !ip.IsLoopback() {
				http.Error(w, "solo loopback", http.StatusForbidden)
				return
			}
		}
		if ra, _, err := net.SplitHostPort(r.RemoteAddr); err == nil && ra != "" {
			if ip := net.ParseIP(ra); ip != nil && !ip.IsLoopback() {
				http.Error(w, "solo loopback", http.StatusForbidden)
				return
			}
		}
		next.ServeHTTP(w, r)
	})
}

func (s *Server) ListenAndServe() error {
	srv := &http.Server{
		Addr:              s.cfg.Addr,
		Handler:           s.Handler(),
		ReadHeaderTimeout: 5 * time.Second,
	}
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
	if err := r.ParseForm(); err != nil {
		http.Error(w, "formulario inválido", http.StatusBadRequest)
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
