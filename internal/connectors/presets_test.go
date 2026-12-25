package connectors

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestMCPPresetsAddAndRemove(t *testing.T) {
	tmp := filepath.Join(t.TempDir(), "connectors.json")
	t.Setenv("CHASE_CONNECTORS_FILE", tmp)

	presets := MCPPresets()
	if len(presets) < 6 {
		t.Fatalf("expected >=6 MCP presets, got %d", len(presets))
	}
	out := FormatPresets()
	if !strings.Contains(out, "github-mcp") || !strings.Contains(out, "http-mcp-custom") {
		t.Fatalf("FormatPresets missing expected ids:\n%s", out)
	}
	saved, err := AddPreset("http-mcp-custom", "https://example.com/mcp", "MY_MCP_TOKEN")
	if err != nil {
		t.Fatalf("AddPreset failed: %v", err)
	}
	if saved.URL != "https://example.com/mcp" || saved.TokenEnv != "MY_MCP_TOKEN" {
		t.Fatalf("unexpected saved preset: %+v", saved)
	}
	if saved.Enabled != nil && *saved.Enabled {
		t.Fatal("preset must be saved disabled by default")
	}
	if _, err := os.Stat(tmp); err != nil {
		t.Fatalf("connectors.json not created: %v", err)
	}
	if err := DeleteUserEntry("http-mcp-custom"); err != nil {
		t.Fatalf("DeleteUserEntry failed: %v", err)
	}
}
