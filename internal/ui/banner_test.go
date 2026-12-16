package ui

import (
	"strings"
	"testing"
)

// Regresión Lucas 2026-12-15: al iniciar, Chase muestra en código
// la carita de un perrito Shih Tzu.
func TestShihTzuBanner(t *testing.T) {
	if !strings.Contains(ShihTzuFace, "o  o") || !strings.Contains(ShihTzuFace, "(__)") {
		t.Fatalf("la carita perdió ojos u hocico:\n%s", ShihTzuFace)
	}
	lines := strings.Split(ShihTzuFace, "\n")
	if len(lines) < 5 {
		t.Fatalf("carita demasiado pequeña: %d líneas", len(lines))
	}
	for _, l := range lines {
		if len([]rune(l)) > 40 {
			t.Fatalf("línea de carita demasiado ancha para terminal/celular: %q", l)
		}
	}
	b := Banner("chat en terminal")
	if !strings.HasPrefix(b, ShihTzuFace) || !strings.Contains(b, "🐶 Chase — chat en terminal") {
		t.Fatalf("banner inesperado:\n%s", b)
	}
}
