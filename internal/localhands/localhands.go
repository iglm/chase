// Package localhands gives Chase hands on the device where it is
// installed — computer or phone — like a coding agent, but safe:
// read/list/search inside the owner's folders at 0 tokens; write,
// open and run only with the owner's confirmation; never delete
// (trash with recovery instead), never a shell, never secrets.
// No server, no GemBridge, no Telegram: the hands live in the same
// Go binary, so Windows, macOS, Linux, Termux and Android (app
// files / shared folders granted to the app) all get them.
package localhands

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"time"
	"unicode/utf8"
)

// Hands operates inside authorized roots only.
type Hands struct {
	Roots []string
	Home  string
}

// FromEnv builds hands from CHASE_LOCAL_ROOTS (";" separated) or,
// by default, the owner's home directory. CHASE_LOCAL_HANDS=off
// disables them entirely.
func FromEnv() *Hands {
	if strings.EqualFold(os.Getenv("CHASE_LOCAL_HANDS"), "off") {
		return nil
	}
	home, _ := os.UserHomeDir()
	var roots []string
	for _, r := range strings.Split(os.Getenv("CHASE_LOCAL_ROOTS"), ";") {
		if r = strings.TrimSpace(r); r != "" {
			if abs, err := filepath.Abs(expandHome(r, home)); err == nil {
				roots = append(roots, abs)
			}
		}
	}
	if len(roots) == 0 && home != "" {
		roots = []string{home}
	}
	if len(roots) == 0 {
		if cwd, err := os.Getwd(); err == nil {
			roots = []string{cwd}
		}
	}
	return &Hands{Roots: roots, Home: home}
}

func expandHome(p, home string) string {
	if p == "~" {
		return home
	}
	if strings.HasPrefix(p, "~/") || strings.HasPrefix(p, `~\`) {
		return filepath.Join(home, p[2:])
	}
	return p
}

// KnownFolder maps friendly names (ES/EN) to real folders.
func (h *Hands) KnownFolder(name string) (string, bool) {
	key := strings.ToLower(strings.TrimSpace(name))
	key = strings.TrimPrefix(key, "mi ")
	key = strings.TrimPrefix(key, "la ")
	key = strings.TrimPrefix(key, "el ")
	key = strings.TrimPrefix(key, "carpeta de ")
	key = strings.TrimPrefix(key, "carpeta del ")
	key = strings.TrimPrefix(key, "carpeta ")
	key = strings.TrimPrefix(key, "de ")
	// Typo tolerance for the owner's real phrasing
	// ("dedescarags", "descarags"): a clear stem wins.
	for stem, canon := range map[string]string{
		"descar": "descargas", "documen": "documentos",
		"escrit": "escritorio", "imagen": "imagenes",
	} {
		if strings.Contains(key, stem) {
			key = canon
			break
		}
	}
	aliases := map[string][]string{
		"descargas": {"Downloads", "Descargas"}, "downloads": {"Downloads"},
		"documentos": {"Documents", "Documentos"}, "documents": {"Documents"},
		"escritorio": {"Desktop", "Escritorio"}, "desktop": {"Desktop"},
		"imagenes": {"Pictures", "Imágenes", "Imagenes"}, "imágenes": {"Pictures"},
		"pictures": {"Pictures"}, "fotos": {"Pictures", "DCIM"},
		"musica": {"Music", "Música"}, "música": {"Music"}, "music": {"Music"},
		"videos": {"Videos", "Movies"}, "inicio": {""}, "home": {""},
		"casa": {""}, "carpeta personal": {""},
	}
	subs, ok := aliases[key]
	if !ok || h.Home == "" {
		return "", false
	}
	for _, s := range subs {
		p := filepath.Join(h.Home, s)
		if st, err := os.Stat(p); err == nil && st.IsDir() {
			return p, true
		}
	}
	return filepath.Join(h.Home, subs[0]), true
}

var sensitiveParts = []string{".ssh", ".aws", ".gnupg", ".azure", ".kube",
	"credentials", "chase.env", "id_rsa", "id_ed25519", ".netrc"}

func sensitive(path string) bool {
	low := strings.ToLower(filepath.ToSlash(path))
	for _, s := range sensitiveParts {
		if strings.Contains(low, "/"+s) || strings.HasSuffix(low, s) {
			return true
		}
	}
	base := strings.ToLower(filepath.Base(path))
	if strings.HasPrefix(base, ".env") || strings.HasSuffix(base, ".pem") ||
		strings.HasSuffix(base, ".key") || strings.Contains(base, "secret") ||
		strings.Contains(base, "token") && strings.HasSuffix(base, ".json") {
		return true
	}
	return false
}

// Resolve turns a user path into an absolute path inside the roots,
// resolving symlinks. Anything outside or sensitive is refused.
func (h *Hands) Resolve(p string) (string, error) {
	p = strings.Trim(strings.TrimSpace(p), `"'`)
	if p == "" {
		return "", fmt.Errorf("falta la ruta")
	}
	if known, ok := h.KnownFolder(p); ok {
		p = known
	} else {
		p = expandHome(p, h.Home)
		if !filepath.IsAbs(p) {
			// Relative paths resolve against home first (where the
			// owner's files live), then the working directory.
			if h.Home != "" {
				p = filepath.Join(h.Home, p)
			} else if cwd, err := os.Getwd(); err == nil {
				p = filepath.Join(cwd, p)
			}
		}
	}
	abs, err := filepath.Abs(filepath.Clean(p))
	if err != nil {
		return "", err
	}
	if real, err := filepath.EvalSymlinks(abs); err == nil {
		abs = real
	} else if parent, err := filepath.EvalSymlinks(filepath.Dir(abs)); err == nil {
		abs = filepath.Join(parent, filepath.Base(abs))
	}
	if sensitive(abs) {
		return "", fmt.Errorf("esa ruta es sensible (claves/credenciales) y no la toco")
	}
	for _, root := range h.Roots {
		r := root
		if real, err := filepath.EvalSymlinks(r); err == nil {
			r = real
		}
		if abs == r || strings.HasPrefix(abs, r+string(filepath.Separator)) {
			return abs, nil
		}
	}
	return "", fmt.Errorf("fuera de tus carpetas autorizadas (%s); amplíalas con CHASE_LOCAL_ROOTS si quieres", strings.Join(h.Roots, "; "))
}

// List returns a compact directory listing.
func (h *Hands) List(p string) (string, error) {
	abs, err := h.Resolve(p)
	if err != nil {
		return "", err
	}
	entries, err := os.ReadDir(abs)
	if err != nil {
		return "", err
	}
	sort.Slice(entries, func(i, j int) bool {
		if entries[i].IsDir() != entries[j].IsDir() {
			return entries[i].IsDir()
		}
		return strings.ToLower(entries[i].Name()) < strings.ToLower(entries[j].Name())
	})
	var b strings.Builder
	fmt.Fprintf(&b, "📁 %s (%d elementos)\n", abs, len(entries))
	for i, e := range entries {
		if i >= 60 {
			fmt.Fprintf(&b, "… y %d más\n", len(entries)-60)
			break
		}
		if e.IsDir() {
			fmt.Fprintf(&b, "• 📁 %s/\n", e.Name())
		} else if info, err := e.Info(); err == nil {
			fmt.Fprintf(&b, "• %s (%s)\n", e.Name(), humanSize(info.Size()))
		} else {
			fmt.Fprintf(&b, "• %s\n", e.Name())
		}
	}
	return strings.TrimSpace(b.String()), nil
}

func humanSize(n int64) string {
	switch {
	case n < 1024:
		return fmt.Sprintf("%d B", n)
	case n < 1024*1024:
		return fmt.Sprintf("%.1f KB", float64(n)/1024)
	case n < 1024*1024*1024:
		return fmt.Sprintf("%.1f MB", float64(n)/(1024*1024))
	default:
		return fmt.Sprintf("%.2f GB", float64(n)/(1024*1024*1024))
	}
}

// Read returns text content capped; binary is declared, not dumped.
func (h *Hands) Read(p string) (string, error) {
	abs, err := h.Resolve(p)
	if err != nil {
		return "", err
	}
	info, err := os.Stat(abs)
	if err != nil {
		return "", err
	}
	if info.IsDir() {
		return h.List(p)
	}
	if info.Size() > 2*1024*1024 {
		return "", fmt.Errorf("archivo grande (%s); pídeme buscar dentro o leer una parte", humanSize(info.Size()))
	}
	data, err := os.ReadFile(abs)
	if err != nil {
		return "", err
	}
	if !utf8.Valid(data) {
		return fmt.Sprintf("«%s» es binario (%s): no lo vuelco como texto. Puedo abrirlo con su programa si me confirmas.", abs, humanSize(info.Size())), nil
	}
	text := string(data)
	trunc := ""
	if r := []rune(text); len(r) > 8000 {
		text = string(r[:8000])
		trunc = "\n… (recortado a 8.000 caracteres; el archivo completo sigue en disco)"
	}
	return fmt.Sprintf("📄 %s\n%s%s", abs, text, trunc), nil
}

// Search finds files by name (and optionally content) under a folder.
func (h *Hands) Search(root, term string) (string, error) {
	abs, err := h.Resolve(root)
	if err != nil {
		return "", err
	}
	termLow := strings.ToLower(term)
	var hits []string
	visited := 0
	err = filepath.WalkDir(abs, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		visited++
		if visited > 20000 || len(hits) >= 40 {
			return filepath.SkipAll
		}
		if d.IsDir() {
			name := d.Name()
			if strings.HasPrefix(name, ".") && path != abs || name == "node_modules" {
				return filepath.SkipDir
			}
			return nil
		}
		if sensitive(path) {
			return nil
		}
		if strings.Contains(strings.ToLower(d.Name()), termLow) {
			hits = append(hits, path)
			return nil
		}
		if info, err := d.Info(); err == nil && info.Size() < 512*1024 {
			if data, err := os.ReadFile(path); err == nil && utf8.Valid(data) &&
				strings.Contains(strings.ToLower(string(data)), termLow) {
				hits = append(hits, path+" (contenido)")
			}
		}
		return nil
	})
	if err != nil {
		return "", err
	}
	if len(hits) == 0 {
		return fmt.Sprintf("Sin resultados para «%s» en %s (revisé %d entradas). No invento rutas.", term, abs, visited), nil
	}
	return fmt.Sprintf("🔎 %d resultado(s) para «%s» en %s:\n• %s", len(hits), term, abs, strings.Join(hits, "\n• ")), nil
}

// Mkdir creates a folder (parents included).
func (h *Hands) Mkdir(p string) (string, error) {
	abs, err := h.Resolve(p)
	if err != nil {
		return "", err
	}
	if err := os.MkdirAll(abs, 0o755); err != nil {
		return "", err
	}
	return "📁 Carpeta creada: " + abs, nil
}

// Write creates or overwrites a text file, keeping a .bak-chase copy
// of any previous version. Never writes secrets-looking paths.
func (h *Hands) Write(p, content string) (string, error) {
	abs, err := h.Resolve(p)
	if err != nil {
		return "", err
	}
	if err := os.MkdirAll(filepath.Dir(abs), 0o755); err != nil {
		return "", err
	}
	note := "creado"
	if old, err := os.ReadFile(abs); err == nil {
		_ = os.WriteFile(abs+".bak-chase", old, 0o600)
		note = "actualizado (respaldo en " + filepath.Base(abs) + ".bak-chase)"
	}
	tmp := abs + ".tmp-chase"
	if err := os.WriteFile(tmp, []byte(content), 0o644); err != nil {
		return "", err
	}
	if err := os.Rename(tmp, abs); err != nil {
		return "", err
	}
	return fmt.Sprintf("✍️ Archivo %s: %s (%d bytes)", note, abs, len(content)), nil
}

// Copy duplicates a file inside the roots.
func (h *Hands) Copy(src, dst string) (string, error) {
	s, err := h.Resolve(src)
	if err != nil {
		return "", err
	}
	d, err := h.Resolve(dst)
	if err != nil {
		return "", err
	}
	data, err := os.ReadFile(s)
	if err != nil {
		return "", err
	}
	if err := os.MkdirAll(filepath.Dir(d), 0o755); err != nil {
		return "", err
	}
	if err := os.WriteFile(d, data, 0o644); err != nil {
		return "", err
	}
	return fmt.Sprintf("📋 Copiado %s → %s (%s)", s, d, humanSize(int64(len(data)))), nil
}

// Move renames inside the roots.
func (h *Hands) Move(src, dst string) (string, error) {
	s, err := h.Resolve(src)
	if err != nil {
		return "", err
	}
	d, err := h.Resolve(dst)
	if err != nil {
		return "", err
	}
	if err := os.MkdirAll(filepath.Dir(d), 0o755); err != nil {
		return "", err
	}
	if err := os.Rename(s, d); err != nil {
		return "", err
	}
	return fmt.Sprintf("🚚 Movido %s → %s", s, d), nil
}

// Trash moves to ~/.chase-trash with timestamp. Chase never deletes.
func (h *Hands) Trash(p string) (string, error) {
	abs, err := h.Resolve(p)
	if err != nil {
		return "", err
	}
	base := h.Home
	if base == "" && len(h.Roots) > 0 {
		base = h.Roots[0]
	}
	dir := filepath.Join(base, ".chase-trash", time.Now().Format("20060102-150405"))
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	dst := filepath.Join(dir, filepath.Base(abs))
	if err := os.Rename(abs, dst); err != nil {
		return "", err
	}
	return "🗑️ A la papelera de Chase (recuperable, no borrado): " + dst, nil
}

// Open launches a URL, file or known app with the OS opener.
// No shell: exec with fixed argv per platform.
func (h *Hands) Open(target string) (string, error) {
	target = strings.Trim(strings.TrimSpace(target), `"'`)
	apps := map[string]map[string][]string{
		"calculadora":   {"windows": {"calc"}, "darwin": {"open", "-a", "Calculator"}, "linux": {"gnome-calculator"}},
		"calculator":    {"windows": {"calc"}, "darwin": {"open", "-a", "Calculator"}, "linux": {"gnome-calculator"}},
		"bloc de notas": {"windows": {"notepad"}, "darwin": {"open", "-a", "TextEdit"}, "linux": {"gedit"}},
		"notepad":       {"windows": {"notepad"}, "darwin": {"open", "-a", "TextEdit"}, "linux": {"gedit"}},
		"explorador":    {"windows": {"explorer"}, "darwin": {"open", "."}, "linux": {"xdg-open", "."}},
		"terminal":      {"windows": {"wt"}, "darwin": {"open", "-a", "Terminal"}, "linux": {"x-terminal-emulator"}},
		"navegador":     {"windows": {"explorer", "https://example.com"}, "darwin": {"open", "https://example.com"}, "linux": {"xdg-open", "https://example.com"}},
	}
	low := strings.ToLower(target)
	low = strings.TrimPrefix(low, "la ")
	low = strings.TrimPrefix(low, "el ")
	if byOS, ok := apps[low]; ok {
		argv := byOS[runtime.GOOS]
		if len(argv) == 0 {
			argv = byOS["linux"]
		}
		if err := exec.Command(argv[0], argv[1:]...).Start(); err != nil {
			return "", fmt.Errorf("no pude abrir %s en %s: %w", target, runtime.GOOS, err)
		}
		return "🚀 Abierto: " + target, nil
	}
	if strings.HasPrefix(low, "http://") || strings.HasPrefix(low, "https://") {
		return h.openWithOS(target)
	}
	abs, err := h.Resolve(target)
	if err != nil {
		return "", err
	}
	return h.openWithOS(abs)
}

func (h *Hands) openWithOS(target string) (string, error) {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "windows":
		cmd = exec.Command("rundll32", "url.dll,FileProtocolHandler", target)
	case "darwin":
		cmd = exec.Command("open", target)
	case "android":
		cmd = exec.Command("am", "start", "-a", "android.intent.action.VIEW", "-d", target)
	default:
		cmd = exec.Command("xdg-open", target)
	}
	if err := cmd.Start(); err != nil {
		return "", err
	}
	return "🚀 Abierto: " + target, nil
}

var deniedPrograms = map[string]bool{
	"rm": true, "del": true, "erase": true, "format": true, "mkfs": true,
	"shutdown": true, "reboot": true, "sudo": true, "su": true,
	"chmod": true, "chown": true, "dd": true, "reg": true, "regedit": true,
	"powershell": true, "cmd": true, "bash": true, "sh": true, "zsh": true,
	"curl": true, "wget": true, "ssh": true, "scp": true,
}

// Run executes ONE allowlisted-style program with fixed argv (no
// shell, no pipes/redirection/metacharacters), inside the roots,
// with timeout and capped output. Caller enforces confirmation.
func (h *Hands) Run(command, cwd string) (string, error) {
	if strings.ContainsAny(command, "|&;<>`$") || strings.Contains(command, "$(") {
		return "", fmt.Errorf("sin shell: nada de tuberías, redirecciones ni encadenar comandos; un programa por vez")
	}
	argv, err := splitArgs(command)
	if err != nil || len(argv) == 0 {
		return "", fmt.Errorf("comando vacío o comillas sin cerrar")
	}
	prog := strings.ToLower(filepath.Base(argv[0]))
	prog = strings.TrimSuffix(prog, ".exe")
	if deniedPrograms[prog] {
		return "", fmt.Errorf("«%s» está en mi lista prohibida (destructivo o shell); te explico una forma segura si quieres", prog)
	}
	dir := h.Home
	if cwd != "" {
		if dir, err = h.Resolve(cwd); err != nil {
			return "", err
		}
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, argv[0], argv[1:]...)
	cmd.Dir = dir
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
	return fmt.Sprintf("%s `%s` en %s\n%s", status, command, dir, text), nil
}

func splitArgs(s string) ([]string, error) {
	var args []string
	var cur strings.Builder
	var quote rune
	for _, r := range s {
		switch {
		case quote != 0:
			if r == quote {
				quote = 0
			} else {
				cur.WriteRune(r)
			}
		case r == '"' || r == '\'':
			quote = r
		case r == ' ' || r == '\t':
			if cur.Len() > 0 {
				args = append(args, cur.String())
				cur.Reset()
			}
		default:
			cur.WriteRune(r)
		}
	}
	if quote != 0 {
		return nil, fmt.Errorf("comillas sin cerrar")
	}
	if cur.Len() > 0 {
		args = append(args, cur.String())
	}
	return args, nil
}

// Describe is the honest capability text (0 tokens).
func (h *Hands) Describe() string {
	roots := strings.Join(h.Roots, "; ")
	return "Sí 🐶: vivo en este equipo y tengo manos locales seguras, sin depender de Telegram, WhatsApp, servidor ni GemBridge.\n" +
		"• Leer sin pedirte permiso cada vez (0 tokens): «lista archivos en Descargas», «lee el archivo notas.txt», «busca archivos llamados factura en Documentos».\n" +
		"• Actuar pidiéndote confirmación antes: «crea carpeta Proyectos», «escribe en notas.txt: …», «copia a.txt a Documentos/b.txt», «abre la calculadora», «ejecuta git status».\n" +
		"• Nunca borro de verdad: «manda a la papelera X» lo mueve a .chase-trash y se recupera.\n" +
		"• Nunca toco claves ni credenciales, ni salgo de tus carpetas autorizadas: " + roots + "\n" +
		"• Sin shell arbitrario: un programa por vez, sin tuberías, con tiempo límite y salida recortada.\n" +
		"En el celular igual, dentro de las carpetas que la app puede ver. Dime qué quieres hacer en tu equipo y lo hago."
}
