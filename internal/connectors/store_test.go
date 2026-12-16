package connectors

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Lucas 2026-12-16: el frontend debe poder incluir conectores y
// MCP, no solo listarlos. Guardar persiste en el archivo del
// dueño, Configured lo ve, y la validación frena shell/secretos.
func TestSaveUserEntryPersisteYSeVe(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("CHASE_CONNECTORS_FILE", filepath.Join(dir, "connectors.json"))
	t.Setenv("CHASE_CONNECTORS_JSON", "")
	t.Setenv("CHASE_MCP_SERVERS", "")
	enabled := true
	saved, err := SaveUserEntry(Entry{
		ID: "mi-mcp", Name: "Mi MCP", Kind: KindMCP, Transport: "mcp-http",
		URL: "https://example.com/mcp", TokenEnv: "MI_MCP_TOKEN", Enabled: &enabled,
	})
	if err != nil {
		t.Fatal(err)
	}
	if saved.ID != "mi-mcp" {
		t.Fatalf("saved %+v", saved)
	}
	fi, err := os.Stat(filepath.Join(dir, "connectors.json"))
	if err != nil || fi.Mode().Perm() != 0o600 {
		t.Fatalf("archivo del dueño debe ser 0600: %v %v", fi, err)
	}
	e, ok := Find("mi-mcp")
	if !ok || e.URL != "https://example.com/mcp" {
		t.Fatalf("Configured no ve el guardado: %+v ok=%v", e, ok)
	}
	views := Views("mi-mcp")
	if len(views) != 1 || !views[0].User || views[0].Status != "configurado" {
		t.Fatalf("views %+v", views)
	}
	// Apagar y borrar desde la interfaz.
	off := false
	e.Enabled = &off
	if _, err := SaveUserEntry(e); err != nil {
		t.Fatal(err)
	}
	if v := Views("mi-mcp"); len(v) != 1 || v[0].Enabled {
		t.Fatalf("apagado no persiste: %+v", v)
	}
	if err := DeleteUserEntry("mi-mcp"); err != nil {
		t.Fatal(err)
	}
	if _, ok := Find("mi-mcp"); ok {
		t.Fatal("borrado sigue en la lista")
	}
	if err := DeleteUserEntry("gembridge"); err == nil {
		t.Fatal("el catálogo no se borra, solo se apaga")
	}
}

func TestValidateEntryFrenaShellSecretosYBuiltins(t *testing.T) {
	t.Setenv("CHASE_CONNECTORS_FILE", filepath.Join(t.TempDir(), "connectors.json"))
	bad := []Entry{
		{ID: "x1", Kind: KindMCP, Transport: "mcp-http", URL: "https://user:clave@example.com/mcp"},
		{ID: "x2", Kind: KindMCP, Transport: "mcp-http", URL: "https://example.com/mcp", TokenEnv: "sk-secreto-real"},
		{ID: "x3", Kind: KindMCP, Transport: "mcp-stdio", Command: "bash"},
		{ID: "x4", Kind: KindCLI, Transport: "cli", Command: "git; rm -rf /"},
		{ID: "x5", Kind: KindCLI, Transport: "cli", Command: "git", Args: []string{"status", "|", "cat"}},
		{ID: "archivos", Kind: KindMCP, Transport: "mcp-http", URL: "https://example.com/mcp"},
		{ID: "ID MALO", Kind: KindMCP, Transport: "mcp-http", URL: "https://example.com/mcp"},
		{ID: "x6", Kind: KindMCP, Transport: "cli", Command: "git"},
	}
	for _, e := range bad {
		if _, err := SaveUserEntry(e); err == nil {
			t.Fatalf("debió rechazar %+v", e)
		}
	}
	// Una plantilla sí se puede incluir/activar desde la interfaz.
	enabled := true
	if _, err := SaveUserEntry(Entry{
		ID: "mcp-filesystem", Name: "MCP Filesystem", Kind: KindMCP,
		Transport: "mcp-stdio", Command: "npx",
		Args:    []string{"-y", "@modelcontextprotocol/server-filesystem", "/tmp"},
		Enabled: &enabled,
	}); err != nil {
		t.Fatalf("plantilla activable: %v", err)
	}
	if v := Views("mcp-filesystem"); len(v) != 1 || !v[0].User || !v[0].Enabled {
		t.Fatalf("plantilla incluida no se ve: %+v", v)
	}
}

func TestListFiltroTextoLibre(t *testing.T) {
	// La caja de búsqueda del desktop promete «correo, nube, git…».
	for filter, want := range map[string]string{
		"correo": "Correo", "git": "Git", "nube": "Nube", "gembridge": "GemBridge",
	} {
		if got := List(filter); !strings.Contains(got, want) {
			t.Fatalf("List(%q) sin %q:\n%s", filter, want, got)
		}
	}
	if got := List("correo"); strings.Contains(got, "Filtro no conocido") {
		t.Fatalf("filtro libre rechazado:\n%s", got)
	}
}

func TestTestConectorSinEjecutar(t *testing.T) {
	out, err := Test("archivos")
	if err != nil || !strings.Contains(out, "activo") {
		t.Fatalf("builtin: %q %v", out, err)
	}
	out, err = Test("git")
	if err != nil || !strings.Contains(out, "instalado") {
		t.Fatalf("cli git: %q %v", out, err)
	}
	if _, err := Test("mcp-filesystem"); err == nil {
		t.Fatal("plantilla apagada debe explicar, no fingir OK")
	}
	if _, err := Test("no-existe"); err == nil {
		t.Fatal("inexistente debe fallar")
	}
}
