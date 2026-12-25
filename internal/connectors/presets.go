package connectors

import (
	"fmt"
	"strings"
)

// MCPPresets returns curated, disabled-by-default templates for diverse MCP
// servers and HTTP/stdio connectors. No secrets are stored; TokenEnv holds
// only the environment variable name.
func MCPPresets() []Entry {
	return []Entry{
		{
			ID: "filesystem-ro", Name: "Filesystem MCP (solo lectura)",
			Kind: KindMCP, Transport: "mcp-stdio",
			Description: "Inspecciona una carpeta local permitida vía MCP stdio (configura ruta en args).",
			Platforms:   desk, Command: "npx", Args: []string{"-y", "@modelcontextprotocol/server-filesystem", "."},
			Enabled: boolp(false), Setup: "Ajusta el último arg a la carpeta permitida antes de activar.",
		},
		{
			ID: "git-ro", Name: "Git MCP (solo lectura)",
			Kind: KindMCP, Transport: "mcp-stdio",
			Description: "Consulta status, diff y log de un repositorio Git vía MCP stdio.",
			Platforms:   desk, Command: "uvx", Args: []string{"mcp-server-git", "--repository", "."},
			Enabled: boolp(false), Setup: "Ajusta --repository a tu repo local.",
		},
		{
			ID: "sqlite-ro", Name: "SQLite MCP (solo lectura)",
			Kind: KindMCP, Transport: "mcp-stdio",
			Description: "Consultas de solo lectura sobre una base SQLite local.",
			Platforms:   desk, Command: "uvx", Args: []string{"mcp-server-sqlite", "--db-path", "datos.db"},
			Enabled: boolp(false), Setup: "Reemplaza datos.db por la ruta de tu archivo SQLite.",
		},
		{
			ID: "github-mcp", Name: "GitHub MCP",
			Kind: KindMCP, Transport: "mcp-http",
			Description: "Issues, PRs y repositorios de GitHub por Streamable HTTP.",
			Platforms:   all, URL: "https://api.githubcopilot.com/mcp/", TokenEnv: "GITHUB_TOKEN",
			Enabled: boolp(false), Setup: "Exporta GITHUB_TOKEN en tu entorno (nunca en connectors.json).",
		},
		{
			ID: "fetch-http", Name: "Fetch Web MCP",
			Kind: KindMCP, Transport: "mcp-stdio",
			Description: "Descarga y resume páginas web limpias vía MCP stdio.",
			Platforms:   desk, Command: "uvx", Args: []string{"mcp-server-fetch"},
			Enabled: boolp(false), Setup: "Requiere uvx/Python si decides activarlo.",
		},
		{
			ID: "postgres-ro", Name: "PostgreSQL MCP (solo lectura)",
			Kind: KindMCP, Transport: "mcp-stdio",
			Description: "Inspección de esquema y consultas read-only en PostgreSQL.",
			Platforms:   desk, Command: "npx", Args: []string{"-y", "@modelcontextprotocol/server-postgres"},
			EnvFrom: []string{"POSTGRES_URL"}, Enabled: boolp(false),
			Setup: "Exporta POSTGRES_URL con usuario de solo lectura.",
		},
		{
			ID: "brave-search", Name: "Brave Search MCP",
			Kind: KindMCP, Transport: "mcp-stdio",
			Description: "Búsqueda web y noticias vía API de Brave.",
			Platforms:   desk, Command: "npx", Args: []string{"-y", "@modelcontextprotocol/server-brave-search"},
			EnvFrom: []string{"BRAVE_API_KEY"}, Enabled: boolp(false),
			Setup: "Exporta BRAVE_API_KEY en tu entorno.",
		},
		{
			ID: "http-mcp-custom", Name: "MCP HTTP propio",
			Kind: KindMCP, Transport: "mcp-http",
			Description: "Cualquier servidor MCP Streamable HTTP (JSON-RPC 2.0) propio o de terceros.",
			Platforms:   all, URL: "http://127.0.0.1:8080/mcp", TokenEnv: "MCP_API_TOKEN",
			Enabled: boolp(false), Setup: "Pasa tu URL y el nombre de la variable de entorno del token.",
		},
	}
}

// FindPreset returns a preset entry by ID (case-insensitive).
func FindPreset(id string) (Entry, bool) {
	want := strings.ToLower(strings.TrimSpace(id))
	for _, p := range MCPPresets() {
		if p.ID == want {
			return p, true
		}
	}
	return Entry{}, false
}

// FormatPresets lists available MCP presets concisely (0 tokens).
func FormatPresets() string {
	var b strings.Builder
	b.WriteString("Plantillas MCP diversas (se guardan desactivadas en connectors.json, sin secretos):\n")
	for _, p := range MCPPresets() {
		envNote := ""
		if p.TokenEnv != "" {
			envNote = " [token_env=" + p.TokenEnv + "]"
		} else if len(p.EnvFrom) > 0 {
			envNote = " [env=" + strings.Join(p.EnvFrom, ",") + "]"
		}
		fmt.Fprintf(&b, "- %s (%s): %s%s\n", p.ID, p.Transport, p.Description, envNote)
	}
	b.WriteString("Para agregar una: `mcp agregar <id> [url] [TOKEN_ENV]` · Para quitar: `mcp quitar <id>`.")
	return b.String()
}

// AddPreset validates and saves a preset into the owner's connectors.json.
// If overrideURL or tokenEnv are provided, they override the template defaults.
func AddPreset(id, overrideURL, tokenEnv string) (Entry, error) {
	e, ok := FindPreset(id)
	if !ok {
		return Entry{}, fmt.Errorf("preset MCP desconocido %q (usa `mcp presets`)", id)
	}
	if u := strings.TrimSpace(overrideURL); u != "" {
		e.URL = u
		e.Transport = "mcp-http"
	}
	if te := strings.TrimSpace(tokenEnv); te != "" {
		e.TokenEnv = strings.ToUpper(te)
	}
	e.Enabled = boolp(false)
	return SaveUserEntry(e)
}
