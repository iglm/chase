// Package config provides a typed, validated view of Chase's
// environment configuration with typo detection for unknown CHASE_*
// variables and secret-safe reporting for `chase doctor`.
package config

import (
	"fmt"
	"os"
	"sort"
	"strconv"
	"strings"
)

// VarSpec documents one supported environment variable.
type VarSpec struct {
	Name        string `json:"name"`
	Type        string `json:"type"` // "string", "int", "bool", "url", "list"
	Default     string `json:"default,omitempty"`
	Secret      bool   `json:"secret,omitempty"`
	Description string `json:"description"`
}

// Config holds the validated core settings parsed from the environment.
type Config struct {
	DesktopPort       int      `json:"desktop_port"`
	DesktopNoOpen     bool     `json:"desktop_no_open"`
	DesktopAllowHosts []string `json:"desktop_allow_hosts,omitempty"`
	LocalHandsOff     bool     `json:"local_hands_off"`
	LocalRoots        []string `json:"local_roots,omitempty"`
	LocalExecAllow    []string `json:"local_exec_allow,omitempty"`
	MaxInputMiB       int      `json:"max_input_mib"`
	AgentAPITokenSet  bool     `json:"agent_api_token_set"`
	UnknownVars       []string `json:"unknown_vars,omitempty"`
	Warnings          []string `json:"warnings,omitempty"`
}

// KnownSpecs lists the core validated CHASE_* variables.
func KnownSpecs() []VarSpec {
	return []VarSpec{
		{Name: "CHASE_DESKTOP_PORT", Type: "int", Default: "8765", Description: "Puerto loopback para chase desktop"},
		{Name: "CHASE_DESKTOP_NO_OPEN", Type: "bool", Default: "0", Description: "No abrir el navegador al lanzar desktop"},
		{Name: "CHASE_DESKTOP_ALLOW_HOSTS", Type: "list", Description: "Hostnames HTTPS/tailnet autorizados para PWA"},
		{Name: "CHASE_AGENT_API_TOKEN", Type: "string", Secret: true, Description: "Bearer token para /v1 fuera de loopback"},
		{Name: "CHASE_PUBLIC_API_URL", Type: "url", Description: "URL pública anunciada en /api"},
		{Name: "CHASE_LOCAL_HANDS", Type: "string", Default: "on", Description: "off desactiva manos locales"},
		{Name: "CHASE_LOCAL_ROOTS", Type: "list", Description: "Carpetas autorizadas (separadas por ;)"},
		{Name: "CHASE_LOCAL_EXEC_ALLOW", Type: "list", Description: "Programas extra permitidos en localhands.Run"},
		{Name: "CHASE_MAX_INPUT_MIB", Type: "int", Default: "16", Description: "Techo de entrada HTTP en MiB"},
		{Name: "CHASE_NO_SETUP", Type: "bool", Default: "0", Description: "Omitir configuración guiada tras instalar"},
		{Name: "CHASE_UPDATE_API_URL", Type: "url", Description: "Endpoint alternativo para comprobación de actualizaciones"},
		{Name: "CHASE_UPDATE_TARGET", Type: "string", Description: "Ruta destino del binario en autoupdater"},
		{Name: "CHASE_UPDATE_STAGING_DIR", Type: "string", Description: "Carpeta temporal de staging del autoupdater"},
		{Name: "CHASE_RELEASE_PUBKEY_PEM", Type: "string", Description: "Ruta PEM pública Ed25519 opcional en install.sh"},
		{Name: "CHASE_TASKER_EMIT", Type: "string", Description: "Envoltorio local opcional para eventos Tasker"},
		{Name: "CHASE_EFECTOS_DIR", Type: "string", Description: "Directorio del WAL durable de efectos inciertos"},
		{Name: "CHASE_DEV_VERIFY_ROOT", Type: "string", Description: "Carpeta habilitada para verificar_codigo (opt-in)"},
		{Name: "CHASE_RELEASE_SIGNING_KEY", Type: "string", Secret: true, Description: "Clave privada Ed25519 para firmar releases en CI"},
	}
}

// knownPrefixes covers specialized CHASE_* namespaces configured by
// optional integrations/channels so doctor does not flag them as typos.
var knownPrefixes = []string{
	"CHASE_MODEL_",
	"CHASE_PROVIDER_",
	"CHASE_TELEGRAM_",
	"CHASE_WHATSAPP_",
	"CHASE_BINANCE_",
	"CHASE_GEMBRIDGE_",
	"CHASE_MCP_",
	"CHASE_FIELD_",
	"CHASE_OFFLINE_",
	"CHASE_RAM_",
	"CHASE_SWARM_",
	"CHASE_POTENCIA_",
}

// Load parses and validates the current environment map.
func Load(environ []string) Config {
	env := make(map[string]string, len(environ))
	for _, kv := range environ {
		k, v, ok := strings.Cut(kv, "=")
		if ok {
			env[k] = v
		}
	}
	cfg := Config{
		DesktopPort: 8765,
		MaxInputMiB: 16,
	}
	if v := strings.TrimSpace(env["CHASE_DESKTOP_PORT"]); v != "" {
		p, err := strconv.Atoi(v)
		if err != nil || p < 1 || p > 65535 {
			cfg.Warnings = append(cfg.Warnings, fmt.Sprintf("CHASE_DESKTOP_PORT inválido (%q); usando %d", v, cfg.DesktopPort))
		} else {
			cfg.DesktopPort = p
		}
	}
	if v := strings.TrimSpace(env["CHASE_MAX_INPUT_MIB"]); v != "" {
		m, err := strconv.Atoi(v)
		if err != nil || m < 1 || m > 256 {
			cfg.Warnings = append(cfg.Warnings, fmt.Sprintf("CHASE_MAX_INPUT_MIB fuera de rango 1..256 (%q); usando %d", v, cfg.MaxInputMiB))
		} else {
			cfg.MaxInputMiB = m
		}
	}
	cfg.DesktopNoOpen = parseBool(env["CHASE_DESKTOP_NO_OPEN"])
	cfg.DesktopAllowHosts = splitCSV(env["CHASE_DESKTOP_ALLOW_HOSTS"], ",")
	cfg.LocalHandsOff = strings.EqualFold(strings.TrimSpace(env["CHASE_LOCAL_HANDS"]), "off")
	cfg.LocalRoots = splitCSV(env["CHASE_LOCAL_ROOTS"], ";")
	cfg.LocalExecAllow = splitCSV(env["CHASE_LOCAL_EXEC_ALLOW"], ",")
	cfg.AgentAPITokenSet = strings.TrimSpace(env["CHASE_AGENT_API_TOKEN"]) != ""

	known := make(map[string]bool)
	for _, s := range KnownSpecs() {
		known[s.Name] = true
	}
	for k := range env {
		if !strings.HasPrefix(k, "CHASE_") || known[k] {
			continue
		}
		if hasKnownPrefix(k) {
			continue
		}
		cfg.UnknownVars = append(cfg.UnknownVars, k)
	}
	sort.Strings(cfg.UnknownVars)
	return cfg
}

// FromOS loads configuration from os.Environ().
func FromOS() Config { return Load(os.Environ()) }

func hasKnownPrefix(k string) bool {
	for _, p := range knownPrefixes {
		if strings.HasPrefix(k, p) {
			return true
		}
	}
	return false
}

func parseBool(v string) bool {
	switch strings.ToLower(strings.TrimSpace(v)) {
	case "1", "true", "yes", "si", "sí", "on":
		return true
	default:
		return false
	}
}

func splitCSV(raw, sep string) []string {
	if strings.TrimSpace(raw) == "" {
		return nil
	}
	parts := strings.Split(raw, sep)
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		if s := strings.TrimSpace(p); s != "" {
			out = append(out, s)
		}
	}
	return out
}

// SuggestVar returns the closest KnownSpecs variable name when edit distance <= 3.
func SuggestVar(unknown string) string {
	best, bestDist := "", 4
	for _, s := range KnownSpecs() {
		if d := levenshtein(strings.ToUpper(unknown), s.Name); d < bestDist {
			best, bestDist = s.Name, d
		}
	}
	return best
}

func levenshtein(a, b string) int {
	ra, rb := []rune(a), []rune(b)
	prev := make([]int, len(rb)+1)
	for j := range prev {
		prev[j] = j
	}
	for i := 1; i <= len(ra); i++ {
		cur := make([]int, len(rb)+1)
		cur[0] = i
		for j := 1; j <= len(rb); j++ {
			cost := 1
			if ra[i-1] == rb[j-1] {
				cost = 0
			}
			del := prev[j] + 1
			ins := cur[j-1] + 1
			sub := prev[j-1] + cost
			m := del
			if ins < m {
				m = ins
			}
			if sub < m {
				m = sub
			}
			cur[j] = m
		}
		prev = cur
	}
	return prev[len(rb)]
}
