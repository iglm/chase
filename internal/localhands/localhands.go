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
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/iglm/chase/internal/procgroup"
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
	if i := strings.IndexAny(name, `/\`); i > 0 {
		if base, ok := h.KnownFolder(name[:i]); ok {
			return filepath.Join(base, name[i+1:]), true
		}
		return "", false
	}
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
		if strings.Contains(key, stem) && !strings.HasPrefix(key, "documenta") && !strings.HasPrefix(key, "descargab") && !strings.HasPrefix(key, "escritura") {
			key = canon
			break
		}
	}
	aliases := map[string][]string{
		"descargas": {"Descargas", "Downloads"}, "downloads": {"Downloads"},
		"documentos": {"Documentos", "Documents"}, "documents": {"Documents"},
		"escritorio": {"Escritorio", "Desktop"}, "desktop": {"Desktop"},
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
	".docker/config.json", ".pgpass", "login data", "key4.db",
	"credentials", "chase.env", "id_rsa", "id_ed25519", ".netrc"}

func sensitive(path string) bool {
	low := strings.ToLower(filepath.ToSlash(path))
	for _, s := range sensitiveParts {
		if strings.Contains(low, "/"+s) || strings.HasSuffix(low, s) {
			return true
		}
	}
	base := strings.ToLower(filepath.Base(path))
	if base == ".env" || strings.HasPrefix(base, ".env.") && base != ".env.example" ||
		strings.HasSuffix(base, ".pem") || strings.HasSuffix(base, ".key") ||
		strings.HasSuffix(base, ".kdbx") || base == ".envrc" || strings.HasSuffix(base, ".p12") || strings.HasSuffix(base, ".pfx") || strings.HasSuffix(base, ".keystore") || strings.HasSuffix(base, ".jks") || base == ".npmrc" || base == ".git-credentials" ||
		base == "id_ecdsa" || base == "id_dsa" ||
		strings.Contains(base, "credentials") ||
		(strings.Contains(base, "secret") && !strings.HasPrefix(base, "secretaria")) ||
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
	// Resolve the deepest existing ancestor: a symlinked ancestor
	// with a not-yet-existing tail must not smuggle writes outside.
	{
		probe, tail := abs, []string{}
		for {
			if real, err := filepath.EvalSymlinks(probe); err == nil {
				abs = real
				for i := len(tail) - 1; i >= 0; i-- {
					abs = filepath.Join(abs, tail[i])
				}
				break
			}
			parent := filepath.Dir(probe)
			if parent == probe {
				break
			}
			tail = append(tail, filepath.Base(probe))
			probe = parent
		}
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

// openInRoot opens abs relative to its owning authorized root using
// os.OpenRoot (Go 1.24+), preventing TOCTOU symlink swaps between
// Resolve and the actual syscall open.
func (h *Hands) openInRoot(abs string, flag int, perm os.FileMode) (*os.File, error) {
	for _, root := range h.Roots {
		r := root
		if real, err := filepath.EvalSymlinks(r); err == nil {
			r = real
		}
		if rel, err := filepath.Rel(r, abs); err == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
			rt, err := os.OpenRoot(r)
			if err != nil {
				return nil, err
			}
			defer rt.Close()
			return rt.OpenFile(rel, flag, perm)
		}
	}
	return nil, fmt.Errorf("fuera de tus carpetas autorizadas")
}

func (h *Hands) readFileInRoot(abs string, maxBytes int64) ([]byte, error) {
	f, err := h.openInRoot(abs, os.O_RDONLY, 0)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	if maxBytes <= 0 {
		return io.ReadAll(f)
	}
	return io.ReadAll(io.LimitReader(f, maxBytes))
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
	if !info.Mode().IsRegular() {
		return "", fmt.Errorf("eso no es un archivo regular (tubo/dispositivo): no lo abro")
	}
	if info.Size() > 2*1024*1024 {
		return "", fmt.Errorf("archivo grande (%s); pídeme buscar dentro o leer una parte", humanSize(info.Size()))
	}
	// Read regular file via os.OpenRoot to block TOCTOU symlink races.
	data, err := h.readFileInRoot(abs, 2*1024*1024+1)
	if err != nil {
		return "", err
	}
	if int64(len(data)) > 2*1024*1024 {
		return "", fmt.Errorf("archivo grande (>2 MB); pídeme buscar dentro o leer una parte")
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
		if d.Type()&os.ModeSymlink != 0 {
			return nil // never follow links: content oracle for secrets
		}
		if sensitive(path) {
			return nil
		}
		if strings.Contains(strings.ToLower(d.Name()), termLow) {
			hits = append(hits, path)
			return nil
		}
		if info, err := d.Info(); err == nil && info.Mode().IsRegular() && info.Size() < 512*1024 {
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
	if old, err := h.readFileInRoot(abs, 8*1024*1024); err == nil {
		if st, lerr := os.Lstat(abs + ".bak-chase"); lerr != nil || st.Mode()&os.ModeSymlink == 0 {
			_ = os.WriteFile(abs+".bak-chase", old, 0o600)
		}
		note = "actualizado (respaldo en " + filepath.Base(abs) + ".bak-chase)"
	}
	tf, err := os.CreateTemp(filepath.Dir(abs), ".chase-tmp-*")
	if err != nil {
		return "", err
	}
	tmp := tf.Name()
	if _, err := tf.Write([]byte(content)); err != nil {
		tf.Close()
		os.Remove(tmp)
		return "", err
	}
	if err := tf.Close(); err != nil {
		os.Remove(tmp)
		return "", err
	}
	if err := os.Rename(tmp, abs); err != nil {
		os.Remove(tmp)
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
	info, err := os.Stat(s)
	if err != nil {
		return "", err
	}
	if info.IsDir() {
		return "", fmt.Errorf("copiar carpetas enteras no; copia archivo por archivo")
	}
	if _, err := os.Stat(d); err == nil {
		return "", fmt.Errorf("el destino ya existe y no lo sobrescribo en silencio: %s", d)
	}
	if err := os.MkdirAll(filepath.Dir(d), 0o755); err != nil {
		return "", err
	}
	in, err := h.openInRoot(s, os.O_RDONLY, 0)
	if err != nil {
		return "", err
	}
	defer in.Close()
	out, err := h.openInRoot(d, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o644)
	if err != nil {
		return "", err
	}
	buf := make([]byte, 64*1024)
	var total int64
	for {
		n, rerr := in.Read(buf)
		if n > 0 {
			if _, werr := out.Write(buf[:n]); werr != nil {
				out.Close()
				os.Remove(d)
				return "", werr
			}
			total += int64(n)
		}
		if rerr != nil {
			break
		}
	}
	if err := out.Close(); err != nil {
		os.Remove(d)
		return "", err
	}
	return fmt.Sprintf("📋 Copiado %s → %s (%s)", s, d, humanSize(total)), nil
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
	if _, err := os.Stat(d); err == nil {
		return "", fmt.Errorf("el destino ya existe y no lo sobrescribo en silencio: %s", d)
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
	if fi, err := os.Lstat(filepath.Join(base, ".chase-trash")); err == nil && fi.Mode()&os.ModeSymlink != 0 {
		return "", fmt.Errorf("la papelera .chase-trash es un symlink y no muevo nada a través de él")
	}
	dir := filepath.Join(base, ".chase-trash", time.Now().Format("20060102-150405"))
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	dst := filepath.Join(dir, filepath.Base(abs))
	for i := 1; ; i++ {
		if _, err := os.Stat(dst); os.IsNotExist(err) {
			break
		}
		ext := filepath.Ext(abs)
		dst = filepath.Join(dir, fmt.Sprintf("%s-%d%s", strings.TrimSuffix(filepath.Base(abs), ext), i, ext))
	}
	if err := os.Rename(abs, dst); err != nil {
		// Cross-volume: copy then remove original (still recoverable).
		if _, cerr := h.Copy(abs, dst); cerr != nil {
			return "", err
		}
		if rerr := os.Remove(abs); rerr != nil {
			return "", rerr
		}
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
		// Aplicación legítima de vida larga: contexto sin plazo
		// (cancelarla sería cerrarle la calculadora a Lucas) pero
		// con reap, para que al cerrarla no quede zombi.
		cmd := exec.CommandContext(context.Background(), argv[0], argv[1:]...)
		if err := cmd.Start(); err != nil {
			return "", fmt.Errorf("no pude abrir %s en %s: %w", target, runtime.GOOS, err)
		}
		procgroup.Reap(cmd, 0)
		return "🚀 Abierto: " + target, nil
	}
	if strings.HasPrefix(low, "http://") || strings.HasPrefix(low, "https://") {
		return h.openWithOS(target)
	}
	abs, err := h.Resolve(target)
	if err != nil {
		return "", err
	}
	switch strings.ToLower(filepath.Ext(abs)) {
	case ".exe", ".bat", ".cmd", ".msi", ".lnk", ".scr", ".ps1", ".sh", ".com", ".jar", ".desktop", ".appimage", ".vbs", ".js", ".reg", ".deb", ".rpm", ".dmg", ".pkg",
		".py", ".pl", ".rb", ".command", ".hta", ".url", ".webloc", ".scpt":
		return "", fmt.Errorf("eso es un ejecutable, no un documento: abrirlo sería ejecutarlo; pídeme «ejecuta ...» si de verdad quieres correrlo con confirmación")
	}
	return h.openWithOS(abs)
}

func (h *Hands) openWithOS(target string) (string, error) {
	// Abridor del sistema con plazo: debe salir tras entregar el
	// destino; si se cuelga se mata solo él, no lo que abrió.
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	var cmd *exec.Cmd
	if os.Getenv("TERMUX_VERSION") != "" || strings.Contains(os.Getenv("PREFIX"), "com.termux") {
		// Termux binary is linux/arm64; xdg-open does not exist there.
		cmd = exec.CommandContext(ctx, "termux-open", target)
	} else {
		switch runtime.GOOS {
		case "windows":
			cmd = exec.CommandContext(ctx, "rundll32", "url.dll,FileProtocolHandler", target)
		case "darwin":
			cmd = exec.CommandContext(ctx, "open", target)
		case "android":
			cmd = exec.CommandContext(ctx, "am", "start", "-a", "android.intent.action.VIEW", "-d", target)
		default:
			cmd = exec.CommandContext(ctx, "xdg-open", target)
		}
	}
	if err := cmd.Start(); err != nil {
		cancel()
		return "", err
	}
	go func() { <-procgroup.Reap(cmd, 0); cancel() }()
	return "🚀 Abierto: " + target, nil
}

var deniedPrograms = map[string]bool{
	"rm": true, "del": true, "erase": true, "format": true, "mkfs": true,
	"shutdown": true, "reboot": true, "sudo": true, "su": true,
	"chmod": true, "chown": true, "dd": true, "reg": true, "regedit": true,
	"powershell": true, "pwsh": true, "cmd": true, "bash": true, "sh": true, "zsh": true,
	"curl": true, "wget": true, "ssh": true, "scp": true,
	// Interpreters / env dumpers / indirect executors are shell by
	// another name and can read secrets: never through Run.
	"python": true, "python3": true, "node": true, "deno": true, "bun": true,
	"perl": true, "ruby": true, "php": true, "lua": true, "wscript": true,
	"cscript": true, "rundll32": true, "certutil": true, "mshta": true,
	"printenv": true, "env": true, "set": true, "export": true,
	"find": true, "xargs": true, "awk": true, "sed": true,
	"cat": true, "head": true, "tail": true, "grep": true, "cp": true,
	"mv": true, "ls": true, "tar": true, "zip": true, "unzip": true,
	// Builders, package managers and container tools execute
	// arbitrary code from the working tree (build scripts, hooks,
	// postinstall, Dockerfiles): denied by design, and no env
	// allowlist extension can re-enable them.
	"go": true, "gofmt": true, "make": true, "gmake": true,
	"cmake": true, "ninja": true, "bazel": true,
	"docker": true, "docker-compose": true, "podman": true,
	"kubectl": true, "helm": true,
	"npm": true, "npx": true, "yarn": true, "pnpm": true,
	"pip": true, "pip3": true, "cargo": true, "rustc": true,
	"gcc": true, "g++": true, "clang": true, "cc": true,
	"dotnet": true, "msbuild": true, "java": true, "javac": true,
	"mvn": true, "gradle": true, "terraform": true, "ansible": true,
	"systemctl": true, "service": true, "kill": true, "killall": true,
	"taskkill": true, "netsh": true, "sc": true,
}

// allowedPrograms is the Run allowlist: deny by default. Only
// read-only, no-code-execution programs run through the hands;
// anything else is refused even with owner confirmation (the
// confirmation authorises the action, not a new program). The
// owner may extend it with CHASE_LOCAL_EXEC_ALLOW="prog1,prog2",
// but deniedPrograms always wins over that extension.
var allowedPrograms = map[string]bool{
	"git": true, "echo": true, "whoami": true, "hostname": true,
	"date": true, "uname": true, "id": true, "pwd": true,
	"ver": true, "systeminfo": true,
}

func programAllowed(prog string) bool {
	if deniedPrograms[prog] {
		return false
	}
	if allowedPrograms[prog] {
		return true
	}
	for _, extra := range strings.FieldsFunc(os.Getenv("CHASE_LOCAL_EXEC_ALLOW"), func(r rune) bool {
		return r == ',' || r == ';' || r == ' '
	}) {
		if strings.EqualFold(strings.TrimSuffix(strings.ToLower(extra), ".exe"), prog) {
			return true
		}
	}
	return false
}

// gitReadOnlySubcommands: git is allowed only to look, never to
// write config, run hooks/pagers/external diff, or move refs.
// Flags that smuggle execution or file writes (-c, --exec,
// --output, --ext-diff, pager config) are refused anywhere.
var gitReadOnlySubcommands = map[string]bool{
	"status": true, "log": true, "diff": true, "branch": true,
	"rev-parse": true, "describe": true, "ls-files": true,
	"version": true, "--version": true, "--help": true,
}

func checkAllowedArgs(prog string, argv []string) error {
	switch prog {
	case "git":
		if len(argv) < 2 || !gitReadOnlySubcommands[strings.ToLower(argv[1])] {
			return fmt.Errorf("git solo en lectura (status, log, diff, branch, rev-parse, describe, ls-files); ese subcomando no corre por mis manos")
		}
		for _, arg := range argv[1:] {
			low := strings.ToLower(arg)
			if low == "-c" || strings.HasPrefix(low, "-c") && len(low) > 2 ||
				strings.Contains(low, "pager") || strings.Contains(low, "exec") ||
				strings.HasPrefix(low, "--output") || strings.HasPrefix(low, "--ext-diff") ||
				strings.HasPrefix(low, "--textconv") || strings.HasPrefix(low, "--upload-pack") ||
				strings.HasPrefix(low, "--receive-pack") || strings.HasPrefix(low, "--config") ||
				low == "-o" || strings.HasPrefix(low, "--open-files") {
				return fmt.Errorf("ese argumento de git puede ejecutar o escribir y no lo acepto: %s", arg)
			}
		}
		if strings.EqualFold(argv[1], "branch") {
			for _, arg := range argv[2:] {
				switch strings.ToLower(arg) {
				case "-a", "-r", "-v", "-vv", "--list", "--show-current", "--all", "--remotes":
				default:
					return fmt.Errorf("git branch solo para listar; «%s» movería o borraría ramas", arg)
				}
			}
		}
	case "date":
		for _, arg := range argv[1:] {
			if !strings.HasPrefix(arg, "+") {
				return fmt.Errorf("date solo para consultar la hora, no para cambiarla")
			}
		}
	case "whoami", "hostname", "id", "pwd", "ver":
		if len(argv) > 1 {
			return fmt.Errorf("«%s» corre sin argumentos por mis manos", prog)
		}
	}
	return nil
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
	if strings.ContainsAny(argv[0], `/\`) {
		return "", fmt.Errorf("no ejecuto programas por ruta; solo programas del sistema por nombre")
	}
	prog := strings.ToLower(filepath.Base(argv[0]))
	prog = strings.TrimSuffix(prog, ".exe")
	if deniedPrograms[prog] {
		return "", fmt.Errorf("«%s» está prohibido por diseño (destructivo, shell o ejecuta código del árbol: builders/gestores/contenedores); ni con confirmación corre por mis manos", prog)
	}
	if !programAllowed(prog) {
		return "", fmt.Errorf("«%s» no está en mi lista permitida de programas (git en lectura, echo, whoami, hostname, date, uname, id, pwd); lo demás no corre por mis manos ni con confirmación. El dueño puede ampliarla con CHASE_LOCAL_EXEC_ALLOW, salvo los prohibidos por diseño", prog)
	}
	if err := checkAllowedArgs(prog, argv); err != nil {
		return "", err
	}
	dir := ""
	if len(h.Roots) > 0 {
		dir = h.Roots[0]
		if real, err := filepath.EvalSymlinks(dir); err == nil {
			dir = real
		}
	}
	if cwd != "" {
		if dir, err = h.Resolve(cwd); err != nil {
			return "", err
		}
	}
	// Arguments must not point at sensitive paths or outside roots
	// (including relative symlinks without "..").
	for _, arg := range argv[1:] {
		if sensitive(arg) {
			return "", fmt.Errorf("ese argumento apunta a una ruta sensible y no lo toco")
		}
		if filepath.IsAbs(arg) || strings.Contains(arg, "..") || strings.ContainsAny(arg, `/\`) {
			cand := arg
			if !filepath.IsAbs(cand) && dir != "" {
				cand = filepath.Join(dir, cand)
			}
			if _, err := h.Resolve(cand); err != nil {
				return "", err
			}
		} else if !strings.HasPrefix(arg, "-") && dir != "" {
			cand := filepath.Join(dir, arg)
			if _, err := os.Lstat(cand); err == nil {
				if _, rerr := h.Resolve(cand); rerr != nil {
					return "", rerr
				}
			}
		}
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, argv[0], argv[1:]...)
	cmd.Dir = dir
	// Sanitized environment: child never inherits API keys/tokens.
	for _, kv := range os.Environ() {
		k, _, _ := strings.Cut(kv, "=")
		ku := strings.ToUpper(k)
		if strings.Contains(ku, "KEY") || strings.Contains(ku, "TOKEN") ||
			strings.Contains(ku, "SECRET") || strings.Contains(ku, "PASSWORD") ||
			strings.Contains(ku, "CREDENTIAL") || strings.Contains(ku, "AUTH") ||
			strings.Contains(ku, "BEARER") || strings.Contains(ku, "SESSION") ||
			strings.Contains(ku, "COOKIE") || strings.Contains(ku, "PRIVATE") ||
			strings.HasPrefix(ku, "GIT_CONFIG") || ku == "GIT_EXTERNAL_DIFF" ||
			ku == "GIT_PAGER" || ku == "PAGER" {
			continue
		}
		cmd.Env = append(cmd.Env, kv)
	}
	// Pagers/external diff never execute under the hands.
	cmd.Env = append(cmd.Env, "GIT_PAGER=cat", "PAGER=cat", "GIT_TERMINAL_PROMPT=0")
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
		"• Sin shell arbitrario y con lista permitida de programas (git en lectura, echo, whoami, hostname, date, uname, id, pwd): go, make, docker, npm y demás builders/gestores están prohibidos por diseño, ni con confirmación. Un programa por vez, sin tuberías, con tiempo límite y salida recortada.\n" +
		"En el celular igual, dentro de las carpetas que la app puede ver. Dime qué quieres hacer en tu equipo y lo hago."
}
