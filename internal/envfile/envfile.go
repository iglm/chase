// Package envfile loads Chase's own chase.env automatically so a
// desktop/terminal user never has to source it by hand (the Windows
// friction that made Chase look Telegram-only). Existing process
// environment always wins; nothing is printed.
package envfile

import (
	"bufio"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

// Candidates in priority order.
func Candidates() []string {
	var out []string
	if v := os.Getenv("CHASE_ENV_FILE"); v != "" {
		out = append(out, v)
	}
	if v := PortableConfigPath(); v != "" {
		out = append(out, v)
	}
	// Per-user config (where setup writes) wins over a stray
	// ./chase.env in the current folder: an old file in Descargas
	// must never shadow the fresh setup or hijack the API base.
	if d, err := os.UserConfigDir(); err == nil && d != "" {
		out = append(out, filepath.Join(d, "Chase", "chase.env"), filepath.Join(d, "chase", "chase.env"))
	}
	if v := os.Getenv("LOCALAPPDATA"); v != "" {
		out = append(out, filepath.Join(v, "Chase", "chase.env"))
	}
	if h, err := os.UserHomeDir(); err == nil && h != "" {
		out = append(out, filepath.Join(h, ".config", "chase", "chase.env"))
	}
	out = append(out, "chase.env")
	seen := map[string]bool{}
	uniq := out[:0]
	for _, c := range out {
		if !seen[c] {
			seen[c] = true
			uniq = append(uniq, c)
		}
	}
	return uniq
}

// DefaultSetupPath is where `chase setup` writes when no -setup-out
// is given: per-user app data on Windows, ./chase.env elsewhere.
func DefaultSetupPath() string {
	if v := os.Getenv("CHASE_ENV_FILE"); v != "" {
		return v
	}
	if v := PortableConfigPath(); v != "" {
		return v
	}
	if runtime.GOOS == "windows" {
		if v := os.Getenv("LOCALAPPDATA"); v != "" {
			return filepath.Join(v, "Chase", "chase.env")
		}
	}
	if d, err := os.UserConfigDir(); err == nil && d != "" {
		return filepath.Join(d, "Chase", "chase.env")
	}
	return "chase.env"
}

// DefaultCerebro is a per-user memory dir that exists on a fresh
// Windows install (examples/cerebro does not ship in the zip).
func DefaultCerebro() string {
	if v := os.Getenv("CHASE_CEREBRO"); v != "" {
		return v
	}
	if v := PortableCerebroPath(); v != "" {
		return v
	}
	if runtime.GOOS == "windows" {
		if v := os.Getenv("LOCALAPPDATA"); v != "" {
			return filepath.Join(v, "Chase", "cerebro")
		}
	}
	if d, err := os.UserConfigDir(); err == nil && d != "" {
		return filepath.Join(d, "Chase", "cerebro")
	}
	if h, err := os.UserHomeDir(); err == nil && h != "" {
		return filepath.Join(h, ".chase", "cerebro")
	}
	return filepath.Join(".chase", "cerebro")
}

// EnsureCerebro creates the memory dir with a seed index if missing.
func EnsureCerebro(dir string) error {
	if err := os.MkdirAll(filepath.Join(dir, "memory", "topics"), 0o700); err != nil {
		return err
	}
	idx := filepath.Join(dir, "MEMORY.md")
	if _, err := os.Stat(idx); os.IsNotExist(err) {
		return os.WriteFile(idx, []byte("# MEMORY.md — índice\n\nMemoria de Chase. Detalle en memory/topics/.\n"), 0o600)
	}
	return nil
}

// LoadDefault loads the first existing candidate. Returns its path.
func LoadDefault() string {
	for _, c := range Candidates() {
		if _, err := os.Stat(c); err == nil {
			if err := Load(c); err == nil {
				return c
			}
		}
	}
	return ""
}

// neverFromFile: claves que ningún chase.env puede fijar, ni el de
// usuario. PATH y los cargadores dinámicos secuestran los procesos
// hijos; los endpoints de actualización ya estaban bloqueados.
func neverFromFile(k string) bool {
	switch k {
	case "PATH", "LD_PRELOAD", "LD_LIBRARY_PATH", "LD_AUDIT",
		"DYLD_INSERT_LIBRARIES", "DYLD_LIBRARY_PATH",
		"PYTHONPATH", "PYTHONSTARTUP", "NODE_OPTIONS", "RUBYOPT",
		"PERL5OPT", "JAVA_TOOL_OPTIONS", "CHASE_AUTO_UPDATE":
		return true
	}
	return strings.HasPrefix(k, "CHASE_UPDATE_") || strings.HasPrefix(k, "LD_") ||
		strings.HasPrefix(k, "DYLD_")
}

// safeLocalKeys is the allowlist for an untrusted ./chase.env in the
// current folder (C5): model names, language and numeric budgets.
// Permissions, local roots, private-web, owner IDs, connector/MCP
// config, API keys and every base URL stay out: a planted file in a
// downloaded folder must not disarm Chase or reroute its key.
var safeLocalKeys = map[string]bool{
	"CHASE_PROVIDER": true, "CHASE_LANG": true, "CHASE_CITY": true,
	"CHASE_TZ": true, "CHASE_COLOR": true, "CHASE_NO_COLOR": true,
	"CHASE_SHOW_REASONING": true, "CHASE_APP_TITLE": true,
	"CHASE_MODEL": true, "CHASE_MODEL_CHEAP": true,
	"CHASE_MODEL_STRONG": true, "CHASE_MODEL_TEXT": true,
	"CHASE_MODEL_VISION": true, "CHASE_MODEL_IMAGE": true,
	"CHASE_MODEL_SPEECH": true, "CHASE_MODEL_TRANSCRIPTION": true,
	"CHASE_MODEL_EMBEDDINGS": true, "CHASE_MODEL_RERANK": true,
	"CHASE_MODEL_VIDEO": true, "CHASE_MODEL_DECISION": true,
	"CHASE_MODEL_AUDIO_DECISION": true, "CHASE_MODEL_PROFILE": true,
	"CHASE_GEMINI_MODEL": true, "CHASE_FALLBACK_MODELS": true,
	"CHASE_FALLBACKS": true, "CHASE_OFFLINE_MODEL_ID": true,
	"CHASE_STT_MODEL": true, "CHASE_STT_LANGUAGE": true,
	"CHASE_BUDGET_DAY": true, "CHASE_BUDGET_INPUT": true,
	"CHASE_BUDGET_OUTPUT": true, "CHASE_CONTEXT_TOKENS": true,
	"CHASE_MODEL_CONTEXT_TOKENS": true,
	"CHASE_PRICE_IN_PER_MTOK":    true, "CHASE_PRICE_OUT_PER_MTOK": true,
	"CHASE_BASELINE_TOKENS_PER_TURN": true, "CHASE_RAM_GB": true,
	"CHASE_VIATICOS_DIA": true, "CHASE_WEB_MAX_RESULTS": true,
	"CHASE_WEB_TIMEOUT_MS": true, "CHASE_WEB_DEFAULT_SEARCH": true,
	"CHASE_OFFICE_MAX_FILE_MB": true, "CHASE_OFFICE_ROWS_KEPT": true,
	"CHASE_OFFICE_TIMEOUT_SECONDS": true,
	"CHASE_OFFICE_UNCOMPRESSED_MB": true, "CHASE_OFFICE_ZIP_ENTRIES": true,
	"CHASE_DESKTOP_NO_OPEN": true,
}

// isLocalUntrusted reports whether path is the bare ./chase.env of
// the current folder rather than a trusted candidate (per-user
// config, portable root, or CHASE_ENV_FILE chosen by the owner).
func isLocalUntrusted(path string) bool {
	abs, err := filepath.Abs(path)
	if err != nil {
		return path == "chase.env"
	}
	cwd, err := os.Getwd()
	if err != nil || abs != filepath.Join(cwd, "chase.env") {
		return false
	}
	for _, c := range Candidates() {
		if c == "chase.env" {
			continue
		}
		if ca, err := filepath.Abs(c); err == nil && ca == abs {
			return false
		}
	}
	return true
}

// Load parses KEY=value / KEY='value' / export KEY="value".
func Load(path string) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()
	local := isLocalUntrusted(path)
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 64*1024), 1024*1024)
	for sc.Scan() {
		line := strings.TrimSpace(strings.TrimPrefix(sc.Text(), "\ufeff"))
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		line = strings.TrimPrefix(line, "export ")
		k, v, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		k = strings.TrimSpace(k)
		v = strings.TrimSpace(v)
		if len(v) >= 2 && ((v[0] == '\'' && v[len(v)-1] == '\'') || (v[0] == '"' && v[len(v)-1] == '"')) {
			v = strings.ReplaceAll(v[1:len(v)-1], "'\\''", "'")
		}
		// Update endpoints and loader/PATH keys are never taken
		// from a file: a planted chase.env must not hijack
		// /update or the child processes Chase runs.
		if neverFromFile(k) {
			continue
		}
		// Untrusted ./chase.env: allowlist only (C5).
		if local && !safeLocalKeys[k] {
			continue
		}
		if k != "" && os.Getenv(k) == "" {
			_ = os.Setenv(k, v)
		}
	}
	return sc.Err()
}

// PermissionsWarning reports if a Unix env file is readable or writable
// by group/others (mode & 0077 != 0), where API keys should stay 0600.
func PermissionsWarning(path string) string {
	if runtime.GOOS == "windows" {
		return ""
	}
	info, err := os.Stat(path)
	if err != nil {
		return ""
	}
	if perm := info.Mode().Perm(); perm&0o077 != 0 {
		return "⚠️ " + path + " tiene permisos abiertos (" + perm.String() + "); ejecuta: chmod 600 " + path
	}
	return ""
}
