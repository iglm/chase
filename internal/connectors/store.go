package connectors

// Owner-managed connector store: the desktop (and any future
// frontend) can include, activate, test and remove connectors/MCP
// without hand-editing JSON in chase.env. Entries live in one JSON
// file in the user's Chase config folder (0600), the same entries
// Configured() already reads, so chat/terminal/Android see them
// too. Secrets never enter this file or the UI: token_env and
// env_from carry only variable NAMES; values stay in the owner's
// environment.

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"time"
)

// UserFilePath is where owner-added entries persist. An explicit
// CHASE_CONNECTORS_FILE wins; otherwise the per-user Chase config
// folder next to chase.env.
func UserFilePath() string {
	if v := strings.TrimSpace(os.Getenv("CHASE_CONNECTORS_FILE")); v != "" {
		return v
	}
	if runtime.GOOS == "windows" {
		if v := os.Getenv("LOCALAPPDATA"); v != "" {
			return filepath.Join(v, "Chase", "connectors.json")
		}
	}
	if d, err := os.UserConfigDir(); err == nil && d != "" {
		return filepath.Join(d, "Chase", "connectors.json")
	}
	if h, err := os.UserHomeDir(); err == nil && h != "" {
		return filepath.Join(h, ".config", "chase", "connectors.json")
	}
	return "connectors.json"
}

// userEntries reads only the owner file (not catalog, not env JSON).
func userEntries() []Entry {
	b, err := os.ReadFile(UserFilePath())
	if err != nil {
		return nil
	}
	return parseEntries(string(b))
}

func isUserEntry(id string) bool {
	for _, e := range userEntries() {
		if strings.EqualFold(e.ID, id) {
			return true
		}
	}
	return false
}

var (
	idRe      = regexp.MustCompile(`^[a-z0-9][a-z0-9_-]{1,63}$`)
	envNameRe = regexp.MustCompile(`^[A-Z][A-Z0-9_]{1,63}$`)
)

// ValidateEntry checks one owner entry before it is saved or run.
// It is the same gate for the desktop form and any other frontend:
// no shell, no credentialed URLs, no secret values, no overwriting
// a built-in connector.
func ValidateEntry(e Entry) (Entry, error) {
	e.ID = strings.ToLower(strings.TrimSpace(e.ID))
	e.Name = strings.TrimSpace(e.Name)
	e.Description = strings.TrimSpace(e.Description)
	e.URL = strings.TrimSpace(e.URL)
	e.Command = strings.TrimSpace(e.Command)
	e.TokenEnv = strings.TrimSpace(e.TokenEnv)
	if !idRe.MatchString(e.ID) {
		return e, fmt.Errorf("id inválido: usa minúsculas, números, - o _ (ej. mi-mcp)")
	}
	if e.Name == "" {
		e.Name = e.ID
	}
	if len(e.Name) > 80 || len(e.Description) > 300 {
		return e, fmt.Errorf("nombre o descripción demasiado largos")
	}
	// Built-ins are Chase's own hands; the owner configures them by
	// environment, never replaces them from a form. Templates and
	// gembridge CAN be saved (that is how they get included).
	for _, c := range Catalog() {
		if c.ID == e.ID && c.Builtin {
			return e, fmt.Errorf("«%s» ya viene activo en Chase; no se reemplaza desde aquí", e.ID)
		}
	}
	switch e.Kind {
	case KindMCP, KindConnector, KindCLI:
	default:
		return e, fmt.Errorf("tipo inválido: conector, mcp o cli")
	}
	switch e.Transport {
	case "mcp-http", "api":
		if e.URL == "" {
			return e, fmt.Errorf("falta la URL (https://…/mcp)")
		}
		u, err := url.Parse(e.URL)
		if err != nil || (u.Scheme != "https" && u.Scheme != "http") || u.Host == "" {
			return e, fmt.Errorf("URL inválida: debe empezar por https:// (o http:// en tu red local)")
		}
		if u.User != nil {
			return e, fmt.Errorf("la URL no puede llevar usuario ni clave; usa «variable del token»")
		}
		if u.Fragment != "" {
			return e, fmt.Errorf("la URL no puede llevar fragmento (#…)")
		}
		e.Command, e.Args = "", nil
	case "mcp-stdio", "cli":
		if e.Command == "" {
			return e, fmt.Errorf("falta el comando (ej. npx, uvx, git)")
		}
		if strings.ContainsAny(e.Command, "|&;<>`$\"' \t") {
			return e, fmt.Errorf("comando sin shell: un solo programa, los argumentos van aparte, uno por línea")
		}
		prog := strings.TrimSuffix(strings.ToLower(filepath.Base(e.Command)), ".exe")
		if deniedCLI[prog] {
			return e, fmt.Errorf("«%s» está prohibido (shell/destructivo)", prog)
		}
		for _, a := range e.Args {
			if strings.ContainsAny(a, "|&;<>`") || strings.Contains(a, "$(") {
				return e, fmt.Errorf("sin shell: nada de tuberías ni encadenar en los argumentos")
			}
		}
		e.URL = ""
	default:
		return e, fmt.Errorf("transporte inválido: mcp-http, mcp-stdio, api o cli")
	}
	if e.Kind == KindMCP && e.Transport != "mcp-http" && e.Transport != "mcp-stdio" {
		return e, fmt.Errorf("un MCP va por mcp-http o mcp-stdio")
	}
	if e.Kind == KindCLI && e.Transport != "cli" {
		return e, fmt.Errorf("un CLI va por transporte cli")
	}
	if e.TokenEnv != "" && !envNameRe.MatchString(e.TokenEnv) {
		return e, fmt.Errorf("«variable del token» es el NOMBRE de la variable (ej. MI_MCP_TOKEN), nunca el token")
	}
	for _, n := range e.EnvFrom {
		if !envNameRe.MatchString(strings.TrimSpace(n)) {
			return e, fmt.Errorf("variables a heredar: solo nombres como GITHUB_TOKEN")
		}
	}
	if len(e.Platforms) == 0 {
		e.Platforms = []string{"all"}
	}
	return e, nil
}

// SaveUserEntry validates and persists one owner entry (create or
// replace by ID), 0600, creating the config folder if needed.
func SaveUserEntry(e Entry) (Entry, error) {
	e, err := ValidateEntry(e)
	if err != nil {
		return e, err
	}
	entries := userEntries()
	replaced := false
	for i := range entries {
		if strings.EqualFold(entries[i].ID, e.ID) {
			entries[i], replaced = e, true
		}
	}
	if !replaced {
		entries = append(entries, e)
	}
	if err := writeUserEntries(entries); err != nil {
		return e, err
	}
	return e, nil
}

// DeleteUserEntry removes one owner entry. Catalog entries and
// templates cannot be deleted, only deactivated.
func DeleteUserEntry(id string) error {
	id = strings.ToLower(strings.TrimSpace(id))
	entries := userEntries()
	out := entries[:0]
	found := false
	for _, e := range entries {
		if strings.EqualFold(e.ID, id) {
			found = true
			continue
		}
		out = append(out, e)
	}
	if !found {
		return fmt.Errorf("«%s» no es un conector tuyo guardado; los del catálogo solo se apagan", id)
	}
	return writeUserEntries(out)
}

func writeUserEntries(entries []Entry) error {
	path := UserFilePath()
	if dir := filepath.Dir(path); dir != "" && dir != "." {
		if err := os.MkdirAll(dir, 0o700); err != nil {
			return err
		}
	}
	b, err := json.MarshalIndent(map[string]any{"connectors": entries}, "", "  ")
	if err != nil {
		return err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, append(b, '\n'), 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

// View is the frontend-safe rendering of one entry: status on this
// device, whether the owner saved it, and no secret material (URL
// shown without query, token only as variable name).
type View struct {
	Entry
	Status  string `json:"status"`
	Applies bool   `json:"applies"`
	User    bool   `json:"user"`
	Enabled bool   `json:"enabled"`
}

func safeURL(raw string) string {
	u, err := url.Parse(raw)
	if err != nil {
		return ""
	}
	u.User, u.RawQuery, u.Fragment = nil, "", ""
	return u.String()
}

// Views returns every configured entry for a frontend, optionally
// filtered by kind (conector|mcp|cli) or free text (correo, git…).
func Views(filter string) []View {
	filter = strings.ToLower(strings.TrimSpace(filter))
	switch filter {
	case "conectores", "connectors", "connector":
		filter = string(KindConnector)
	}
	platform := Platform()
	var out []View
	for _, e := range Configured() {
		if filter != "" && string(e.Kind) != filter &&
			!strings.Contains(strings.ToLower(e.ID+" "+e.Name+" "+e.Description+" "+e.Transport), filter) {
			continue
		}
		v := View{Entry: e, Status: e.status(platform), Applies: applies(e, platform),
			User: isUserEntry(e.ID), Enabled: e.Enabled == nil || *e.Enabled}
		v.URL = safeURL(e.URL)
		out = append(out, v)
	}
	return out
}

// Test checks one entry for real without acting: MCP lists its
// tools, CLI checks it is installed, built-ins report their state.
// Nothing is executed beyond the MCP tools/list handshake.
func Test(id string) (string, error) {
	e, ok := Find(id)
	if !ok {
		return "", fmt.Errorf("no está en la lista: %s", id)
	}
	platform := Platform()
	if !applies(e, platform) {
		return "", fmt.Errorf("%s no aplica en este equipo (%s)", e.Name, platform)
	}
	switch {
	case e.Kind == KindMCP:
		client, err := MCP(e, "")
		if err != nil {
			return "", err
		}
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
		defer cancel()
		tools, err := client.ListTools(ctx)
		if err != nil {
			return "", fmt.Errorf("%s no respondió: %w", e.Name, err)
		}
		var b strings.Builder
		fmt.Fprintf(&b, "✅ %s respondió · %d herramientas:", e.Name, len(tools))
		for _, t := range tools {
			mark := "solo lectura"
			if !client.AllowedTool(t) {
				mark = "actúa: pide tu sí"
			}
			fmt.Fprintf(&b, "\n- %s (%s)", t, mark)
		}
		b.WriteString("\nÚsalo en el chat: «mcp " + e.ID + " <herramienta> {json}»")
		return b.String(), nil
	case e.Kind == KindCLI:
		if e.status(platform) == "instalado" || e.status(platform) == "configurado" {
			return "✅ " + e.Name + " está instalado en este equipo. Úsalo en el chat: «cli " + e.ID + " …» (Chase pide tu sí antes de ejecutar).", nil
		}
		return "⚠️ " + e.Name + " no está instalado aquí todavía. " + e.Setup, nil
	case e.Builtin:
		return "✅ " + e.Name + " ya viene activo en Chase, a 0 tokens. " + e.Description, nil
	default:
		st := e.status(platform)
		if st == "configurado" {
			return "✅ " + e.Name + " está configurado en este equipo. " + e.Description, nil
		}
		msg := "⚠️ " + e.Name + " está " + st + "."
		if e.Setup != "" {
			msg += " Configurar: " + e.Setup
		}
		return msg, nil
	}
}
