package tools

import (
	"strings"
	"testing"
	"time"
)

// TestUniversalToolContract verifies catalog integrity and ensures
// Try() never panics or hangs on edge-case inputs.
func TestUniversalToolContract(t *testing.T) {
	cat := Catalog()
	if len(cat) == 0 {
		t.Fatal("catálogo de herramientas vacío")
	}
	seen := make(map[string]bool, len(cat))
	for _, tool := range cat {
		if strings.TrimSpace(tool.Name) == "" {
			t.Fatalf("herramienta sin nombre: %+v", tool)
		}
		if seen[tool.Name] {
			t.Fatalf("nombre de herramienta duplicado: %q", tool.Name)
		}
		seen[tool.Name] = true
	}
	if err := ValidateRegistry(Registry()); err != nil {
		t.Fatalf("registro inválido: %v", err)
	}

	edgeInputs := []string{
		"",
		"   ",
		"calc: 2+2",
		"🚀 café \x00\xff",
		strings.Repeat("a", 64*1024),
	}
	for _, in := range edgeInputs {
		start := time.Now()
		_, _ = Try(in)
		if dur := time.Since(start); dur > 2*time.Second {
			t.Errorf("Try(%d bytes) tardó %v (>2s)", len(in), dur)
		}
	}
}
