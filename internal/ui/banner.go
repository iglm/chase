package ui

// Arranque sobrio y profesional (corrección de Lucas
// 2026-12-16): nada de foto del perrito repetida en terminal,
// desktop ni iconos; lo crucial es lo poderoso que es Chase.
// La foto oficial vive una sola vez, sobria, en el repo y la
// página (docs/assets/). Aquí solo texto limpio.

import (
	"os"
	"strings"
)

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

// Banner is the startup greeting: one clean, professional line
// naming Chase and what it does. No photo, no ASCII art, no spam.
func Banner(subtitle string) string {
	title := "Chase"
	if subtitle != "" {
		title += " — " + subtitle
	}
	line := title + "\nAgente local en Go · lo frecuente a 0 tokens · «cambia de proveedor» o «cambia de modelo» cuando la API falle"
	if !colorEnabled() {
		return line
	}
	parts := strings.SplitN(line, "\n", 2)
	return "\x1b[1;38;2;126;224;143m" + parts[0] + "\x1b[0m\n" + parts[1]
}
