package ui

import (
	"strings"
	"testing"
)

// Corrección Lucas 2026-12-16: arranque sobrio y profesional,
// sin spam de foto del perrito ni carita ASCII. Lo crucial es
// lo poderoso que es Chase; la foto vive solo en repo/página.
func TestBannerSobrioSinFoto(t *testing.T) {
	t.Setenv("CHASE_NO_COLOR", "1")
	b := Banner("chat en terminal")
	if !strings.Contains(b, "Chase — chat en terminal") {
		t.Fatalf("banner inesperado: %q", b)
	}
	if !strings.Contains(b, "cambia de proveedor") {
		t.Fatalf("banner sin salida de cambio de API: %q", b)
	}
	for _, banned := range []string{"▀", "o  o", "(__)", "chase-foto"} {
		if strings.Contains(b, banned) {
			t.Fatalf("banner con spam %q: %q", banned, b)
		}
	}
	if lines := strings.Split(b, "\n"); len(lines) != 2 {
		t.Fatalf("banner debe ser sobrio, 2 líneas: %d", len(lines))
	}
}
