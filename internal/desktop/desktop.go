// Package desktop is Chase's local desktop chat: a tiny embedded
// web UI served only on 127.0.0.1. No Telegram, no WhatsApp, no
// server, no account. The same agent core answers, so tools,
// memory, budget and citations behave exactly as in terminal.
package desktop

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"os/exec"
	"runtime"
	"strings"
	"time"

	"github.com/iglm/chase/internal/agent"
	"github.com/iglm/chase/internal/buildinfo"
	"github.com/iglm/chase/internal/connectors"
	"github.com/iglm/chase/internal/ui"
)

type Server struct {
	Agent *agent.Agent
	Token string
}

func New(a *agent.Agent) *Server {
	b := make([]byte, 16)
	_, _ = rand.Read(b)
	return &Server{Agent: a, Token: hex.EncodeToString(b)}
}

func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/", s.index)
	mux.HandleFunc("/api/chat", s.chat)
	mux.HandleFunc("/api/connectors", s.connectors)
	mux.HandleFunc("/api/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprintf(w, `{"ok":true,"version":%q}`, buildinfo.Version)
	})
	return mux
}

func (s *Server) index(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	fmt.Fprint(w, strings.ReplaceAll(page, "__TOKEN__", s.Token))
}

func (s *Server) connectors(w http.ResponseWriter, r *http.Request) {
	if r.Header.Get("X-Chase-Token") != s.Token {
		http.Error(w, "token", http.StatusForbidden)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]any{"text": connectors.List(r.URL.Query().Get("filter")), "platform": connectors.Platform()})
}

type chatReq struct {
	Message string `json:"message"`
	Strong  bool   `json:"strong"`
}

func (s *Server) chat(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method", http.StatusMethodNotAllowed)
		return
	}
	if r.Header.Get("X-Chase-Token") != s.Token {
		http.Error(w, "token", http.StatusForbidden)
		return
	}
	var req chatReq
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 64*1024)).Decode(&req); err != nil || strings.TrimSpace(req.Message) == "" {
		http.Error(w, "mensaje vacío", http.StatusBadRequest)
		return
	}
	rep, err := s.Agent.AnswerInSession("desktop:local", req.Message, req.Strong)
	w.Header().Set("Content-Type", "application/json")
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		_ = json.NewEncoder(w).Encode(map[string]any{"error": err.Error()})
		return
	}
	_ = json.NewEncoder(w).Encode(map[string]any{
		"text": rep.Text, "route": rep.Route, "input": rep.Input, "output": rep.Output,
	})
}

// Run listens on loopback only and opens the browser unless
// CHASE_DESKTOP_NO_OPEN=1. Port: CHASE_DESKTOP_PORT or 8765,
// falling back to a free port.
func (s *Server) Run(openBrowser bool) error {
	port := "8765"
	ln, err := net.Listen("tcp", "127.0.0.1:"+port)
	if err != nil {
		ln, err = net.Listen("tcp", "127.0.0.1:0")
		if err != nil {
			return err
		}
	}
	url := "http://" + ln.Addr().String() + "/"
	fmt.Println(ui.Banner("Desktop en " + url + " — solo en este computador. Ctrl+C para salir."))
	fmt.Println("   Sin Telegram ni WhatsApp: habla aquí o en terminal con: chase")
	if openBrowser {
		OpenBrowser(url)
	}
	srv := &http.Server{Handler: s.Handler(), ReadHeaderTimeout: 5 * time.Second}
	return srv.Serve(ln)
}

func OpenBrowser(url string) {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "windows":
		cmd = exec.Command("rundll32", "url.dll,FileProtocolHandler", url)
	case "darwin":
		cmd = exec.Command("open", url)
	default:
		cmd = exec.Command("xdg-open", url)
	}
	_ = cmd.Start()
}

const page = `<!doctype html><html lang="es"><head><meta charset="utf-8">
<meta name="viewport" content="width=device-width,initial-scale=1">
<title>Chase Desktop</title><style>
body{font-family:system-ui,Segoe UI,Arial,sans-serif;margin:0;background:#101613;color:#eef3ee}
main{max-width:860px;margin:0 auto;padding:20px}h1{font-size:28px;margin:8px 0}
.sub{color:#b9c8bb}#log{display:flex;flex-direction:column;gap:12px;margin:20px 0}
.msg{padding:14px 16px;border-radius:16px;white-space:pre-wrap;line-height:1.5;max-width:88%}
.me{align-self:flex-end;background:#245c36}.chase{align-self:flex-start;background:#1d2620;border:1px solid #33453a}
.meta{font-size:12px;color:#9fb3a4;margin-top:6px}form{display:flex;gap:10px;position:sticky;bottom:16px}
textarea{flex:1;min-height:54px;border-radius:14px;border:1px solid #3a4d40;background:#16201a;color:#fff;padding:14px;font-size:16px}
button{border:0;border-radius:14px;background:#57b96e;color:#07130b;font-weight:700;padding:0 22px;cursor:pointer}
.chips button{background:#223128;color:#dce9de;font-weight:500;padding:9px 12px;margin:0 6px 8px 0}
</style></head><body><main>
<h1>🐶 Chase Desktop</h1><div class="sub">Chat local en tu computador. Sin Telegram, sin WhatsApp, sin servidor. Lo frecuente cuesta 0 tokens.</div>
<div id="log"><div class="msg chase">Hola, Lucas. Pregúntame normal, sin comandos. Prueba: «convierte 2 cargas a kilos» o «busca fertilización en café con fuentes».</div></div>
<div class="chips">
<button data-q="herramientas">Herramientas</button><button data-q="conectores">Conectores/MCP/CLI</button><button data-q="cuánto llevo hoy">¿Cuánto llevo hoy?</button>
<button data-q="convierte 2 cargas a kilos">2 cargas a kilos</button><button data-q="qué puedes hacer">¿Qué puedes hacer?</button>
</div>
<form id="f"><textarea id="m" placeholder="Escríbele a Chase…" autofocus></textarea><button>Enviar</button></form>
</main><script>
const log=document.getElementById('log'),m=document.getElementById('m');
function add(t,cls,meta){const d=document.createElement('div');d.className='msg '+cls;d.textContent=t;
if(meta){const s=document.createElement('div');s.className='meta';s.textContent=meta;d.appendChild(s)}
log.appendChild(d);d.scrollIntoView({behavior:'smooth'});return d}
async function send(q){if(!q.trim())return;add(q,'me');m.value='';const wait=add('Chase está pensando…','chase');
try{const r=await fetch('/api/chat',{method:'POST',headers:{'Content-Type':'application/json','X-Chase-Token':'__TOKEN__'},
body:JSON.stringify({message:q})});const j=await r.json();wait.textContent=j.text||j.error||'Sin respuesta';
if(j.route){const s=document.createElement('div');s.className='meta';
s.textContent='ruta '+j.route+' · '+(j.input||0)+'+'+(j.output||0)+' tokens';wait.appendChild(s)}}
catch(e){wait.textContent='Error local: '+e}}
document.getElementById('f').onsubmit=e=>{e.preventDefault();send(m.value)};
m.onkeydown=e=>{if(e.key==='Enter'&&!e.shiftKey){e.preventDefault();send(m.value)}};
document.querySelectorAll('[data-q]').forEach(b=>b.onclick=()=>send(b.dataset.q));
</script></body></html>`
