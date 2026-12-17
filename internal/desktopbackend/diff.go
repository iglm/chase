// Package desktopbackend es el núcleo backend desktop de la tanda 2 de Chase:
// notas con diff por partes (D14), vista previa PDF/Excel/GPX (D18), fuente y
// certeza por afirmación (D20), proyecto por carpeta (D22), versiones de
// documentos (D24), adjuntos grandes con pausa/reanudación (D26),
// colecciones/etiquetas/favoritos (D27), sincronización local con conflictos
// visibles (D30), memoria editable (D41), perfiles (D43), incógnito sin
// guardar sesión (D46), corrección/olvido con propagación (D47) e historial
// de memoria con diff (D48). Solo biblioteca estándar de Go.
package desktopbackend

import "strings"

// LineaDiff es una línea de un diff: Tipo ' ' (igual), '-' (sale) o '+' (entra).
type LineaDiff struct {
	Tipo  byte   `json:"tipo"`
	Texto string `json:"texto"`
}

// Hunk es un bloque contiguo de cambios aceptable o rechazable por separado (D14).
type Hunk struct {
	Indice int         `json:"indice"`
	Lineas []LineaDiff `json:"lineas"`
}

// DiffLineas calcula el diff por líneas (LCS) entre antes y despues.
func DiffLineas(antes, despues string) []LineaDiff {
	a := partirLineas(antes)
	b := partirLineas(despues)
	// Tabla LCS clásica; documentos de notas son pequeños.
	lcs := make([][]int, len(a)+1)
	for i := range lcs {
		lcs[i] = make([]int, len(b)+1)
	}
	for i := len(a) - 1; i >= 0; i-- {
		for j := len(b) - 1; j >= 0; j-- {
			if a[i] == b[j] {
				lcs[i][j] = lcs[i+1][j+1] + 1
			} else if lcs[i+1][j] >= lcs[i][j+1] {
				lcs[i][j] = lcs[i+1][j]
			} else {
				lcs[i][j] = lcs[i][j+1]
			}
		}
	}
	var out []LineaDiff
	i, j := 0, 0
	for i < len(a) && j < len(b) {
		switch {
		case a[i] == b[j]:
			out = append(out, LineaDiff{' ', a[i]})
			i++
			j++
		case lcs[i+1][j] >= lcs[i][j+1]:
			out = append(out, LineaDiff{'-', a[i]})
			i++
		default:
			out = append(out, LineaDiff{'+', b[j]})
			j++
		}
	}
	for ; i < len(a); i++ {
		out = append(out, LineaDiff{'-', a[i]})
	}
	for ; j < len(b); j++ {
		out = append(out, LineaDiff{'+', b[j]})
	}
	return out
}

func partirLineas(s string) []string {
	if s == "" {
		return nil
	}
	return strings.Split(strings.TrimSuffix(s, "\n"), "\n")
}

// Hunks agrupa el diff en bloques de cambio separados por líneas iguales.
func Hunks(diff []LineaDiff) []Hunk {
	var hunks []Hunk
	var actual []LineaDiff
	flush := func() {
		if len(actual) > 0 {
			hunks = append(hunks, Hunk{Indice: len(hunks), Lineas: actual})
			actual = nil
		}
	}
	for _, l := range diff {
		if l.Tipo == ' ' {
			flush()
		} else {
			actual = append(actual, l)
		}
	}
	flush()
	return hunks
}

// AplicarSeleccion reconstruye el texto aceptando solo los hunks indicados:
// los aceptados toman las líneas '+', los rechazados conservan las '-'. Así
// una propuesta («actualiza totales») no pisa la edición manual (D14).
func AplicarSeleccion(diff []LineaDiff, aceptados map[int]bool) string {
	var out []string
	hunk := -1
	enHunk := false
	for _, l := range diff {
		if l.Tipo == ' ' {
			enHunk = false
			out = append(out, l.Texto)
			continue
		}
		if !enHunk {
			hunk++
			enHunk = true
		}
		if aceptados[hunk] && l.Tipo == '+' {
			out = append(out, l.Texto)
		}
		if !aceptados[hunk] && l.Tipo == '-' {
			out = append(out, l.Texto)
		}
	}
	if len(out) == 0 {
		return ""
	}
	return strings.Join(out, "\n") + "\n"
}

// DiffLegible rinde el diff como texto con prefijos ' ', '-', '+' (D24/D48).
func DiffLegible(diff []LineaDiff) string {
	var sb strings.Builder
	for _, l := range diff {
		sb.WriteByte(l.Tipo)
		sb.WriteString(l.Texto)
		sb.WriteByte('\n')
	}
	return sb.String()
}
