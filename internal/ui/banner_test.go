package ui

import (
	"bytes"
	"image"
	_ "image/jpeg"
	"strings"
	"testing"
)

// Regresión Lucas 2026-12-15 noche: la carita ASCII era horrible.
// Al iniciar, Chase muestra su foto grande y colorida (truecolor
// en terminal, JPEG incrustado en desktop), nunca ASCII otra vez.
func TestPhotoBanner(t *testing.T) {
	if len(PhotoJPEG) < 20000 {
		t.Fatalf("foto incrustada demasiado pequeña: %d bytes", len(PhotoJPEG))
	}
	img, format, err := image.Decode(bytes.NewReader(PhotoJPEG))
	if err != nil || format != "jpeg" {
		t.Fatalf("foto no decodifica como jpeg: %v %q", err, format)
	}
	if b := img.Bounds(); b.Dx() < 512 || b.Dy() < 512 {
		t.Fatalf("foto demasiado pequeña para verse genial: %v", b)
	}
	art := PhotoANSI(56)
	lines := strings.Split(art, "\n")
	if len(lines) != 28 {
		t.Fatalf("foto terminal: %d filas, quiero 28 (grande)", len(lines))
	}
	if !strings.Contains(art, "\x1b[38;2;") || !strings.Contains(art, "\x1b[48;2;") ||
		!strings.Contains(art, "▀") {
		t.Fatal("foto terminal sin color verdadero de medios bloques")
	}
	if strings.Contains(art, "o  o") || strings.Contains(art, "(__)") {
		t.Fatal("volvió la carita ASCII")
	}
	// Many distinct colors: a photo, not a flat icon.
	colors := map[string]bool{}
	for _, part := range strings.Split(art, "\x1b[") {
		if strings.HasPrefix(part, "38;2;") {
			colors[strings.SplitN(part, "m", 2)[0]] = true
		}
	}
	if len(colors) < 200 {
		t.Fatalf("solo %d colores distintos; no parece foto", len(colors))
	}
	t.Setenv("CHASE_COLOR", "1")
	b := Banner("chat en terminal")
	if !strings.Contains(b, "▀") || !strings.Contains(b, "🐶 Chase — chat en terminal") {
		t.Fatalf("banner con foto inesperado")
	}
	t.Setenv("CHASE_NO_COLOR", "1")
	if b := Banner("chat en terminal"); b != "🐶 Chase — chat en terminal" {
		t.Fatalf("sin color debe ser texto limpio, sin ASCII: %q", b)
	}
}
