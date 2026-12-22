// Package connectors is Chase's diverse connector/MCP/CLI registry:
// one catalog and one safe execution surface shared by terminal,
// desktop, Android, Termux and Linux. Built-ins work at 0 tokens;
// MCP HTTP and MCP stdio servers and local CLIs are explicit,
// read-only by default for MCP, confirmation-gated by the agent for
// anything that acts, and never a shell. Nothing here is a
// dependency: with no connector configured Chase stays complete.
package connectors

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"time"

	"github.com/iglm/chase/internal/efectos"
	"github.com/iglm/chase/internal/gembridge"
)

type Kind string

const (
	KindConnector Kind = "conector"
	KindMCP       Kind = "mcp"
	KindCLI       Kind = "cli"
)

// Entry is one catalog/configured connector. Secrets never live in
// the catalog: TokenEnv names the environment variable holding a
// bearer token, EnvFrom names variables inherited by a stdio MCP.
type Entry struct {
	ID          string   `json:"id"`
	Name        string   `json:"name"`
	Kind        Kind     `json:"kind"`
	Transport   string   `json:"transport"` // builtin|api|mcp-http|mcp-stdio|cli|channel
	Description string   `json:"description"`
	Platforms   []string `json:"platforms"` // desktop|linux|windows|macos|android|termux|all
	URL         string   `json:"url,omitempty"`
	TokenEnv    string   `json:"token_env,omitempty"`
	Command     string   `json:"command,omitempty"`
	Args        []string `json:"args,omitempty"`
	EnvFrom     []string `json:"env_from,omitempty"`
	Tools       []string `json:"tools,omitempty"` // MCP allowlist; empty = read-only heuristic
	Enabled     *bool    `json:"enabled,omitempty"`
	Setup       string   `json:"setup,omitempty"`
	EnvKeys     []string `json:"-"` // any set = configured
	Builtin     bool     `json:"-"`
}

func boolp(b bool) *bool { return &b }

var all = []string{"all"}
var desk = []string{"desktop", "linux", "windows", "macos", "termux"}

// Catalog is the diverse built-in list. Templates (filesystem,
// GitHub, memory, fetch, sqlite MCP) ship disabled: Chase never
// installs or runs a third-party server the owner did not configure.
func Catalog() []Entry {
	return []Entry{
		{ID: "archivos", Name: "Manos locales / archivos", Kind: KindConnector, Transport: "builtin", Platforms: all, Builtin: true, Enabled: boolp(true), Description: "Leer/listar/buscar en tus carpetas a 0 tokens; escribir/abrir/ejecutar con tu confirmación"},
		{ID: "memoria", Name: "Memoria cerebro", Kind: KindConnector, Transport: "builtin", Platforms: all, Builtin: true, Enabled: boolp(true), Description: "Memoria Markdown local con búsqueda y citas, sin servidor"},
		{ID: "web", Name: "Web (buscar y leer enlaces)", Kind: KindConnector, Transport: "builtin", Platforms: all, Builtin: true, Enabled: boolp(true), Description: "Búsqueda y lectura pública citada, sin cookies ni navegador pesado", EnvKeys: []string{"CHASE_SEARXNG_URL", "CHASE_BRAVE_API_KEY", "CHASE_TAVILY_API_KEY"}, Setup: "Opcional: CHASE_SEARXNG_URL, CHASE_BRAVE_API_KEY o CHASE_TAVILY_API_KEY"},
		{ID: "documentos", Name: "Documentos, agenda, notas y correo local", Kind: KindConnector, Transport: "builtin", Platforms: all, Builtin: true, Enabled: boolp(true), Description: "PDF/Office/CSV, agenda, notas, recordatorios y borradores locales"},
		{ID: "correo", Name: "Correo (IMAP solo lectura)", Kind: KindConnector, Transport: "api", Platforms: all, Description: "Revisa tu correo sin marcar leído ni enviar: «revisa mi correo»", EnvKeys: []string{"CHASE_MAIL_USER"}, Setup: "CHASE_MAIL_USER + CHASE_MAIL_PASSWORD (clave de aplicación); Gmail/Outlook/Yahoo/iCloud/Zoho se detectan solos"},
		{ID: "nube-webdav", Name: "Nube WebDAV (Nextcloud/ownCloud)", Kind: KindConnector, Transport: "api", Platforms: all, Description: "Lista y lee tu nube solo lectura: «lista mi nube»", EnvKeys: []string{"CHASE_WEBDAV_URL"}, Setup: "CHASE_WEBDAV_URL + CHASE_WEBDAV_USER + CHASE_WEBDAV_PASSWORD"},
		{ID: "nubes-rclone", Name: "Nubes vía rclone (Drive/OneDrive/Dropbox/S3)", Kind: KindCLI, Transport: "cli", Platforms: desk, Command: "rclone", Description: "Tus remotos rclone solo lectura: «lista mis nubes»", Setup: "Instala rclone y corre «rclone config» una vez"},
		{ID: "tailscale", Name: "Tailscale", Kind: KindConnector, Transport: "cli", Platforms: all, Command: "tailscale", Description: "Tus dispositivos e IPs 100.x: «estado de tailscale» (CLI local o API oficial)", EnvKeys: []string{"CHASE_TAILSCALE_API_KEY"}, Setup: "CLI tailscale conectado, o CHASE_TAILSCALE_API_KEY + CHASE_TAILSCALE_TAILNET"},
		{ID: "telegram", Name: "Telegram", Kind: KindConnector, Transport: "channel", Platforms: all, Description: "Canal opcional con bot propio y pairing del dueño", EnvKeys: []string{"CHASE_TELEGRAM_BOT_TOKEN"}, Setup: "chase setup (bot propio de BotFather)"},
		{ID: "github-api", Name: "GitHub API", Kind: KindConnector, Transport: "api", Platforms: all, Description: "Repos, issues y PR por API oficial con tu token", EnvKeys: []string{"GITHUB_TOKEN", "GH_TOKEN"}, Setup: "GITHUB_TOKEN en el entorno (nunca en el repo)"},
		{ID: "zenodo", Name: "Zenodo", Kind: KindConnector, Transport: "api", Platforms: all, Description: "Depósitos y registros de obras por API oficial", EnvKeys: []string{"ZENODO_TOKEN"}, Setup: "ZENODO_TOKEN en el entorno"},
		{ID: "binance", Name: "Binance (Spot, solo lectura)", Kind: KindConnector, Transport: "api", Platforms: all, Description: "Precios, saldos y órdenes a 0 tokens; testnet y solo lectura por defecto, retiros bloqueados en código: «saldo binance», «precio binance BTCUSDT»", EnvKeys: []string{"BINANCE_API_KEY"}, Setup: "BINANCE_API_KEY + BINANCE_API_SECRET en entorno o archivo 0600 (docs/BINANCE.md); clave sin retiros"},
		{ID: "x", Name: "X (API oficial)", Kind: KindConnector, Transport: "api", Platforms: all, Description: "Lectura oficial con bearer propio; sin cookies de sesión", EnvKeys: []string{"CHASE_X_BEARER_TOKEN"}, Setup: "CHASE_X_BEARER_TOKEN"},
		{ID: "facebook", Name: "Facebook (Graph API)", Kind: KindConnector, Transport: "api", Platforms: all, Description: "Lectura de tu Página con token de Página oficial", EnvKeys: []string{"CHASE_FB_PAGE_TOKEN"}, Setup: "CHASE_FB_PAGE_ID + CHASE_FB_PAGE_TOKEN"},
		{ID: "rss", Name: "RSS / titulares", Kind: KindConnector, Transport: "builtin", Platforms: all, Builtin: true, Enabled: boolp(true), Description: "Fuentes RSS y resumen diario local", EnvKeys: []string{"CHASE_RSS_FEEDS"}},
		{ID: "voz-ocr", Name: "Voz y OCR del teléfono", Kind: KindConnector, Transport: "builtin", Platforms: []string{"android"}, Builtin: true, Enabled: boolp(true), Description: "Dictado, lectura en voz alta y OCR en el dispositivo (APK)"},

		{ID: "correo-imap", Name: "Correo IMAP (solo lectura)", Kind: KindConnector, Transport: "api", Platforms: all, Description: "Gmail/Outlook/Yahoo/iCloud/Zoho detectados por dominio; nunca envía ni borra", EnvKeys: []string{"CHASE_MAIL_USER"}, Setup: "CHASE_MAIL_USER + clave de aplicación en chase.env"},
		{ID: "nube-webdav", Name: "Nube WebDAV (Nextcloud/ownCloud)", Kind: KindConnector, Transport: "api", Platforms: all, Description: "Listar tu nube en solo lectura", EnvKeys: []string{"CHASE_WEBDAV_URL"}, Setup: "CHASE_WEBDAV_URL/USER/PASSWORD en chase.env"},
		{ID: "nubes-rclone", Name: "Nubes vía rclone (Drive/OneDrive/Dropbox/S3)", Kind: KindConnector, Transport: "cli", Platforms: desk, Command: "rclone", Description: "Remotos que ya configuraste con rclone, solo lectura", Setup: "Instala rclone y corre rclone config una vez"},
		{ID: "tailscale", Name: "Tailscale", Kind: KindConnector, Transport: "api", Platforms: all, Description: "Estado de tu red privada por CLI local o API oficial", EnvKeys: []string{"CHASE_TAILSCALE_API_KEY"}, Setup: "CLI tailscale conectado, o CHASE_TAILSCALE_API_KEY + TAILNET"},

		{ID: "gembridge", Name: "GemBridge (MCP HTTP)", Kind: KindMCP, Transport: "mcp-http", Platforms: all, Description: "Manos opcionales en tu servidor vía MCP, solo lectura y fallback local", EnvKeys: []string{"CHASE_GEMBRIDGE_URL"}, Setup: "CHASE_GEMBRIDGE_URL + token opcional; o chase setup"},
		{ID: "mcp-http", Name: "MCP HTTP genérico", Kind: KindMCP, Transport: "mcp-http", Platforms: all, Description: "Cualquier servidor MCP streamable-HTTP que configures", Setup: "CHASE_CONNECTORS_JSON o archivo CHASE_CONNECTORS_FILE"},
		{ID: "mcp-stdio", Name: "MCP stdio genérico", Kind: KindMCP, Transport: "mcp-stdio", Platforms: desk, Description: "Servidor MCP local por proceso (sin shell); en Android APK no aplica, en Termux sí", Setup: "CHASE_CONNECTORS_JSON con command+args"},
		{ID: "mcp-filesystem", Name: "MCP Filesystem (plantilla)", Kind: KindMCP, Transport: "mcp-stdio", Platforms: desk, Command: "npx", Args: []string{"-y", "@modelcontextprotocol/server-filesystem", "."}, Enabled: boolp(false), Description: "Plantilla oficial de archivos; actívala solo con tu carpeta", Setup: "Copia la plantilla a tu config y cambia la carpeta"},
		{ID: "mcp-github", Name: "MCP GitHub (plantilla)", Kind: KindMCP, Transport: "mcp-stdio", Platforms: desk, Command: "npx", Args: []string{"-y", "@modelcontextprotocol/server-github"}, EnvFrom: []string{"GITHUB_TOKEN"}, Enabled: boolp(false), Description: "Plantilla GitHub; token solo por entorno", Setup: "GITHUB_TOKEN + activa la plantilla en tu config"},
		{ID: "mcp-memory", Name: "MCP Memory (plantilla)", Kind: KindMCP, Transport: "mcp-stdio", Platforms: desk, Command: "npx", Args: []string{"-y", "@modelcontextprotocol/server-memory"}, Enabled: boolp(false), Description: "Plantilla de memoria MCP local", Setup: "Actívala en tu config si la quieres"},
		{ID: "mcp-fetch", Name: "MCP Fetch (plantilla)", Kind: KindMCP, Transport: "mcp-stdio", Platforms: desk, Command: "uvx", Args: []string{"mcp-server-fetch"}, Enabled: boolp(false), Description: "Plantilla de lectura web MCP", Setup: "Actívala en tu config si la quieres"},
		{ID: "mcp-rustyard", Name: "MCP Rustyard (plantilla)", Kind: KindMCP, Transport: "mcp-stdio", Platforms: desk, Command: "rustyard", Args: []string{"mcp"}, Enabled: boolp(false), Description: "Tienda de apps Rust por MCP local: buscar/comparar lectura libre, instalar solo con aprobación del dueño y checksum verificado por Rustyard", Setup: "Instala la CLI de Rustyard y activa la plantilla en tu config; la vía principal es la capacidad rustyard de Chase con frase exacta"},
		{ID: "mcp-sqlite", Name: "MCP SQLite (plantilla)", Kind: KindMCP, Transport: "mcp-stdio", Platforms: desk, Command: "uvx", Args: []string{"mcp-server-sqlite", "--db-path", "chase.db"}, Enabled: boolp(false), Description: "Plantilla de base SQLite local", Setup: "Cambia la ruta y actívala en tu config"},

		cli("git", "Git", "Repos locales: status, log, diff (actuar con confirmación)"),
		cli("gh", "GitHub CLI", "Issues, PR y releases con tu sesión gh"),
		cli("go", "Go", "Compilar y probar programas Go"),
		cli("python3", "Python 3", "Scripts y datos locales"),
		cli("node", "Node.js", "JavaScript local y servidores MCP stdio"),
		cli("npm", "npm / npx", "Paquetes JS y MCP stdio (npx)"),
		cli("ffmpeg", "FFmpeg", "Audio y video locales"),
		cli("pandoc", "Pandoc", "Convertir documentos"),
		cli("soffice", "LibreOffice", "Office a PDF y conversiones"),
		cli("sqlite3", "SQLite", "Bases locales"),
		cli("jq", "jq", "JSON en terminal"),
		cli("rustyard", "Rustyard", "Alternativas Rust: buscar/comparar lectura libre, instalar solo con frase exacta del dueño"),
		cli("docker", "Docker", "Contenedores locales (confirmación siempre)"),
		cli("adb", "ADB", "Android desde el computador"),
		{ID: "termux-api", Name: "Termux:API", Kind: KindCLI, Transport: "cli", Platforms: []string{"termux"}, Command: "termux-notification", Description: "Notificaciones, portapapeles y sensores en Termux", Setup: "pkg install termux-api + app Termux:API"},
		{ID: "winget", Name: "winget", Kind: KindCLI, Transport: "cli", Platforms: []string{"windows", "desktop"}, Command: "winget", Description: "Instalar/actualizar programas en Windows (confirmación)"},
		{ID: "brew", Name: "Homebrew", Kind: KindCLI, Transport: "cli", Platforms: []string{"macos", "desktop"}, Command: "brew", Description: "Paquetes en macOS (confirmación)"},
	}
}

func cli(id, name, desc string) Entry {
	return Entry{ID: id, Name: name, Kind: KindCLI, Transport: "cli", Platforms: desk, Command: id, Description: desc}
}

// Platform names this device: android (APK), termux, windows,
// macos, linux, desktop. Termux reports GOOS=android, so the
// Termux environment decides.
func Platform() string {
	if os.Getenv("TERMUX_VERSION") != "" || strings.Contains(os.Getenv("PREFIX"), "com.termux") {
		return "termux"
	}
	switch runtime.GOOS {
	case "android":
		return "android"
	case "windows":
		return "windows"
	case "darwin":
		return "macos"
	default:
		return "linux"
	}
}

func applies(e Entry, platform string) bool {
	for _, p := range e.Platforms {
		if p == "all" || p == platform {
			return true
		}
		if p == "desktop" && (platform == "windows" || platform == "macos" || platform == "linux") {
			return true
		}
	}
	return false
}

// Configured merges catalog + owner config. Sources, in order:
// CHASE_CONNECTORS_FILE (JSON array or {"connectors":[...]}),
// CHASE_CONNECTORS_JSON (same, inline; Android settings field),
// CHASE_MCP_SERVERS (JSON array of MCP entries). Same ID replaces.
func Configured() []Entry {
	byID := map[string]Entry{}
	var order []string
	add := func(e Entry) {
		e.ID = strings.ToLower(strings.TrimSpace(e.ID))
		if e.ID == "" {
			return
		}
		if _, ok := byID[e.ID]; !ok {
			order = append(order, e.ID)
		}
		byID[e.ID] = e
	}
	for _, e := range Catalog() {
		add(e)
	}
	// GemBridge env becomes a real configured MCP entry.
	if u := strings.TrimSpace(os.Getenv("CHASE_GEMBRIDGE_URL")); u != "" {
		e := byID["gembridge"]
		e.URL, e.TokenEnv = u, "CHASE_GEMBRIDGE_TOKEN"
		for _, t := range strings.Split(os.Getenv("CHASE_GEMBRIDGE_TOOLS"), ",") {
			if t = strings.TrimSpace(t); t != "" {
				e.Tools = append(e.Tools, t)
			}
		}
		add(e)
	}
	// Owner file saved from the desktop form (connectors.json next
	// to chase.env) always counts, even without any env var: that
	// is what "incluir un MCP desde la interfaz" persists to.
	if b, err := os.ReadFile(UserFilePath()); err == nil {
		for _, e := range parseEntries(string(b)) {
			normalize(&e)
			add(e)
		}
	}
	for _, raw := range []string{os.Getenv("CHASE_CONNECTORS_JSON"), os.Getenv("CHASE_MCP_SERVERS")} {
		for _, e := range parseEntries(raw) {
			normalize(&e)
			add(e)
		}
	}
	out := make([]Entry, 0, len(order))
	for _, id := range order {
		out = append(out, byID[id])
	}
	return out
}

func normalize(e *Entry) {
	if e.Kind == "" {
		e.Kind = KindMCP
	}
	if e.Transport == "" {
		if e.URL != "" {
			e.Transport = "mcp-http"
		} else if e.Command != "" {
			e.Transport = "mcp-stdio"
		}
	}
	if len(e.Platforms) == 0 {
		e.Platforms = all
	}
	if e.Name == "" {
		e.Name = e.ID
	}
}

func readFileEnv(key string) string {
	p := strings.TrimSpace(os.Getenv(key))
	if p == "" {
		return ""
	}
	b, err := os.ReadFile(p)
	if err != nil {
		return ""
	}
	return string(b)
}

func parseEntries(raw string) []Entry {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil
	}
	var arr []Entry
	if json.Unmarshal([]byte(raw), &arr) == nil {
		return arr
	}
	var obj struct {
		Connectors []Entry `json:"connectors"`
	}
	if json.Unmarshal([]byte(raw), &obj) == nil {
		return obj.Connectors
	}
	return nil
}

func (e Entry) status(platform string) string {
	if !applies(e, platform) {
		return "no aplica aquí"
	}
	if e.Enabled != nil && !*e.Enabled {
		return "plantilla apagada"
	}
	for _, k := range e.EnvKeys {
		if strings.TrimSpace(os.Getenv(k)) != "" {
			return "configurado"
		}
	}
	if e.URL != "" || (e.Kind == KindMCP && e.Command != "" && e.Enabled == nil) {
		return "configurado"
	}
	if e.Builtin {
		return "activo"
	}
	if e.Kind == KindCLI && e.Command != "" {
		if _, err := exec.LookPath(e.Command); err == nil {
			return "instalado"
		}
		return "no instalado"
	}
	if e.Transport == "mcp-stdio" && e.Command != "" {
		if _, err := exec.LookPath(e.Command); err == nil {
			return "disponible"
		}
		return "falta " + e.Command
	}
	if e.Command != "" {
		if _, err := exec.LookPath(e.Command); err == nil {
			return "instalado"
		}
	}
	return "sin configurar"
}

// List renders the grouped catalog for this device (0 tokens).
// filter: "" all, or conector|mcp|cli.
func List(filter string) string {
	filter = strings.ToLower(strings.TrimSpace(filter))
	switch filter {
	case "conectores", "connectors", "connector":
		filter = string(KindConnector)
	}
	// Any other filter is free text (correo, git, nube…): the
	// desktop search box promises it, so the list must honor it.
	platform := Platform()
	entries := Configured()
	var b strings.Builder
	fmt.Fprintf(&b, "🔌 Conectores, MCP y CLI de Chase en este equipo (%s) — 0 tokens\n", platform)
	b.WriteString("Nada es obligatorio: sin configurar ninguno, Chase sigue completo en local.\n")
	groups := []struct {
		kind  Kind
		title string
	}{
		{KindConnector, "Conectores"}, {KindMCP, "MCP"}, {KindCLI, "CLI local"},
	}
	for _, g := range groups {
		if filter != "" && (filter == string(KindConnector) || filter == string(KindMCP) || filter == string(KindCLI)) && string(g.kind) != filter {
			continue
		}
		var group []Entry
		for _, e := range entries {
			if e.Kind != g.kind {
				continue
			}
			if filter != "" && string(e.Kind) != filter &&
				!strings.Contains(strings.ToLower(e.ID+" "+e.Name+" "+e.Description+" "+e.Transport), filter) {
				continue
			}
			group = append(group, e)
		}
		if len(group) == 0 {
			continue
		}
		fmt.Fprintf(&b, "\n%s:\n", g.title)
		for _, e := range group {
			fmt.Fprintf(&b, "• %s [%s · %s] %s — %s\n", e.Name, e.ID, e.status(platform), e.Transport, e.Description)
			if e.Setup != "" && e.status(platform) != "configurado" && e.status(platform) != "activo" {
				fmt.Fprintf(&b, "  Configurar: %s\n", e.Setup)
			}
		}
	}
	b.WriteString("\nUsar: «mcp gembridge» lista herramientas · «mcp <id> <herramienta> {json}» llama una (solo lectura salvo tu sí) · «cli git status» ejecuta un CLI con tu confirmación.")
	if platform == "android" {
		b.WriteString("\nEn Android APK: conectores y MCP HTTP sí; MCP stdio y CLI del sistema no (sandbox), para eso Termux o desktop.")
	}
	if platform == "termux" {
		b.WriteString("\nEn Termux: MCP stdio y CLI sí, dentro de Termux; instala con pkg lo que falte.")
	}
	return b.String()
}

// Find returns one entry by ID.
func Find(id string) (Entry, bool) {
	id = strings.ToLower(strings.TrimSpace(id))
	for _, e := range Configured() {
		if e.ID == id {
			return e, true
		}
	}
	return Entry{}, false
}

// MCPClient is the surface both MCP transports share.
type MCPClient interface {
	ListTools(ctx context.Context) ([]string, error)
	CallTool(ctx context.Context, name string, args map[string]any) (string, error)
	AllowedTool(name string) bool
}

// MCP builds a client for a configured MCP entry. allowExtra is one
// exact tool the owner just confirmed (write tools ask first).
func MCP(e Entry, allowExtra string) (MCPClient, error) {
	if e.Kind != KindMCP {
		return nil, fmt.Errorf("%s no es MCP", e.ID)
	}
	if e.Enabled != nil && !*e.Enabled {
		return nil, fmt.Errorf("%s es plantilla apagada: actívala en tu config primero", e.ID)
	}
	if !applies(e, Platform()) {
		return nil, fmt.Errorf("%s no aplica en %s", e.ID, Platform())
	}
	tools := append([]string{}, e.Tools...)
	if allowExtra != "" {
		tools = append(tools, allowExtra)
	}
	switch e.Transport {
	case "mcp-http":
		if e.URL == "" {
			return nil, fmt.Errorf("%s sin URL: configúralo en CHASE_CONNECTORS_JSON", e.ID)
		}
		token := ""
		if e.TokenEnv != "" {
			token = os.Getenv(e.TokenEnv)
		}
		return gembridge.New(gembridge.Config{URL: e.URL, Token: token, Timeout: 15 * time.Second, AllowedTools: tools}), nil
	case "mcp-stdio":
		if e.Command == "" {
			return nil, fmt.Errorf("%s sin comando stdio configurado", e.ID)
		}
		return &stdioClient{entry: e, tools: tools}, nil
	}
	return nil, fmt.Errorf("transporte MCP no soportado: %s", e.Transport)
}

var deniedCLI = map[string]bool{
	"rm": true, "del": true, "erase": true, "format": true, "mkfs": true,
	"shutdown": true, "reboot": true, "sudo": true, "su": true, "dd": true,
	"powershell": true, "cmd": true, "bash": true, "sh": true, "zsh": true,
	"ssh": true, "scp": true, "reg": true, "regedit": true,
}

// RunCLI executes one catalog/configured CLI with fixed argv: no
// shell, no pipes, timeout, capped output. Caller confirms first.
func RunCLI(id string, args []string) (string, error) {
	e, ok := Find(id)
	if !ok || e.Kind != KindCLI {
		return "", fmt.Errorf("CLI no catalogado: %s (mira «lista cli»)", id)
	}
	if !applies(e, Platform()) {
		return "", fmt.Errorf("%s no aplica en %s", id, Platform())
	}
	prog := strings.ToLower(filepath.Base(e.Command))
	prog = strings.TrimSuffix(prog, ".exe")
	if deniedCLI[prog] {
		return "", fmt.Errorf("«%s» está prohibido (shell/destructivo)", prog)
	}
	for _, a := range args {
		if strings.ContainsAny(a, "|&;<>`") || strings.Contains(a, "$(") {
			return "", fmt.Errorf("sin shell: nada de tuberías ni encadenar")
		}
	}
	path, err := exec.LookPath(e.Command)
	if err != nil {
		return "", fmt.Errorf("%s no está instalado en este equipo", e.Command)
	}
	// Frente B: el CLI puede escribir fuera; se asienta en el
	// registro durable antes de correr (el llamador ya confirmó)
	// y un desenlace ambiguo queda en cuarentena.
	var texto string
	out, err := efectos.EjecutarExterno(context.Background(), efectos.Ficha{
		ID: efectos.NuevoID("cli"), Herramienta: "cli." + id,
		Destino: e.Command, Resumen: "CLI catalogado " + id,
		ArgsHash:         efectos.HashArgs(args...),
		ManualConfirmado: true, // el llamador confirma antes
	}, func(ctx context.Context, _ string) (string, error) {
		t, err := runCLIRaw(ctx, e, path, args)
		texto = t
		return t, err
	})
	if err != nil && texto != "" {
		// Superficie de siempre (⚠️ con la salida); el WAL ya
		// asentó el desenlace incierto en cuarentena.
		return texto, nil
	}
	return out, err
}

func runCLIRaw(ctx context.Context, e Entry, path string, args []string) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, 60*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, path, args...)
	if home, err := os.UserHomeDir(); err == nil {
		cmd.Dir = home
	}
	out, runErr := cmd.CombinedOutput()
	text := strings.TrimSpace(string(out))
	if r := []rune(text); len(r) > 6000 {
		text = string(r[:6000]) + "\n… (salida recortada)"
	}
	if text == "" {
		text = "(sin salida)"
	}
	status := "✅"
	if runErr != nil {
		status = "⚠️ terminó con error: " + runErr.Error()
	}
	// runErr sube como error para el WAL: un CLI que salió con
	// error pudo actuar a medias, desenlace incierto.
	return fmt.Sprintf("%s `%s %s`\n%s", status, e.Command, strings.Join(args, " "), text), runErr
}

// SortedIDs helps tests/docs stay honest about catalog size.
func SortedIDs() []string {
	var ids []string
	for _, e := range Catalog() {
		ids = append(ids, string(e.Kind)+":"+e.ID)
	}
	sort.Strings(ids)
	return ids
}
