package ui

import (
	"bytes"
	_ "embed"
	"fmt"
	"image"
	_ "image/jpeg"
	"os"
	"strings"
)

// PhotoJPEG es la foto grande y colorida de Chase (Shih Tzu con
// moño rojo y turquesa sobre fondo verde y dorado), incrustada en
// el binario: se ve en el desktop y, renderizada en color
// verdadero, al arrancar en terminal. Orden de Lucas 2026-12-15:
// nada de carita ASCII fea; algo genial, grande y colorido, que
// parezca una foto de un perro. 0 tokens, sin red.
//
//go:embed chase-foto.jpg
var PhotoJPEG []byte

// PhotoANSI renders the embedded photo as truecolor half-blocks
// (▀ with foreground = top pixel, background = bottom pixel), so
// a modern terminal (Windows Terminal, PowerShell, GNOME Terminal,
// Termux) shows a big colorful photo-like dog, not ASCII art.
func PhotoANSI(width int) string {
	if width < 16 {
		width = 16
	}
	if width > 96 {
		width = 96
	}
	img, _, err := image.Decode(bytes.NewReader(PhotoJPEG))
	if err != nil {
		return ""
	}
	b := img.Bounds()
	// Square photo: width columns x width pixel rows, paired into
	// width/2 terminal rows.
	px := make([][][3]int, width)
	for y := 0; y < width; y++ {
		px[y] = make([][3]int, width)
		for x := 0; x < width; x++ {
			// Box-average the source region for this cell so fur
			// detail survives the downscale instead of aliasing.
			x0 := b.Min.X + x*b.Dx()/width
			x1 := b.Min.X + (x+1)*b.Dx()/width
			y0 := b.Min.Y + y*b.Dy()/width
			y1 := b.Min.Y + (y+1)*b.Dy()/width
			if x1 <= x0 {
				x1 = x0 + 1
			}
			if y1 <= y0 {
				y1 = y0 + 1
			}
			var r, g, bl, n int
			for sy := y0; sy < y1; sy++ {
				for sx := x0; sx < x1; sx++ {
					cr, cg, cb, _ := img.At(sx, sy).RGBA()
					r += int(cr >> 8)
					g += int(cg >> 8)
					bl += int(cb >> 8)
					n++
				}
			}
			px[y][x] = [3]int{vivid(r/n, g/n, bl/n, 0), vivid(r/n, g/n, bl/n, 1), vivid(r/n, g/n, bl/n, 2)}
		}
	}
	var sb strings.Builder
	for y := 0; y+1 < width; y += 2 {
		for x := 0; x < width; x++ {
			top, bot := px[y][x], px[y+1][x]
			fmt.Fprintf(&sb, "\x1b[38;2;%d;%d;%dm\x1b[48;2;%d;%d;%dm▀",
				top[0], top[1], top[2], bot[0], bot[1], bot[2])
		}
		sb.WriteString("\x1b[0m\n")
	}
	return strings.TrimRight(sb.String(), "\n")
}

// vivid boosts saturation a touch so the photo pops in a terminal.
func vivid(r, g, b, ch int) int {
	mean := (r + g + b) / 3
	v := [3]int{r, g, b}[ch]
	v = mean + (v-mean)*118/100
	if v < 0 {
		v = 0
	}
	if v > 255 {
		v = 255
	}
	return v
}

func colorEnabled() bool {
	if os.Getenv("NO_COLOR") != "" || os.Getenv("CHASE_NO_COLOR") != "" ||
		os.Getenv("TERM") == "dumb" {
		return false
	}
	if v := os.Getenv("CHASE_COLOR"); v == "1" || v == "true" {
		return true
	}
	fi, err := os.Stdout.Stat()
	return err == nil && fi.Mode()&os.ModeCharDevice != 0
}

// Banner is the startup greeting: the big colorful photo of Chase
// in truecolor when the terminal supports it, clean text otherwise
// (piped output, logs, NO_COLOR). Never ASCII art again.
func Banner(subtitle string) string {
	title := "🐶 Chase"
	if subtitle != "" {
		title += " — " + subtitle
	}
	if !colorEnabled() {
		return title
	}
	photo := PhotoANSI(68)
	if photo == "" {
		return title
	}
	return photo + "\n\x1b[1;38;2;126;224;143m" + title + "\x1b[0m"
}
