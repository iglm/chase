package nlp

import (
	"strings"
	"unicode"
)

// abreviaturas tras las que un punto no cierra oración (sin el punto,
// en minúsculas y sin diacríticos).
var abreviaturas = map[string]bool{
	"dr": true, "dra": true, "sr": true, "sra": true, "srta": true,
	"ing": true, "lic": true, "mtro": true, "prof": true, "etc": true,
	"ej": true, "pag": true, "pags": true, "cap": true, "fig": true,
	"num": true, "vol": true, "ed": true, "aprox": true, "min": true,
	"max": true, "ud": true, "uds": true, "vs": true, "art": true,
	"inc": true, "ltda": true, "cia": true, "depto": true, "gral": true,
	"ee": true, "uu": true, "ph": true,
}

func esTerminador(r rune) bool {
	return r == '.' || r == '!' || r == '?' || r == '…'
}

// SplitSentences segmenta un texto en oraciones. Respeta abreviaturas
// comunes (Dr., etc.), decimales (2.5) e iniciales (J. R.). Los signos
// de cierre tras el terminador (comillas, paréntesis) quedan dentro.
func SplitSentences(text string) []string {
	runes := []rune(strings.TrimSpace(text))
	var out []string
	start := 0
	i := 0
	for i < len(runes) {
		if !esTerminador(runes[i]) {
			i++
			continue
		}
		// Decimal: dígito '.' dígito no cierra.
		if runes[i] == '.' && i > 0 && i+1 < len(runes) &&
			unicode.IsDigit(runes[i-1]) && unicode.IsDigit(runes[i+1]) {
			i++
			continue
		}
		// Consume terminadores repetidos (... ?! …).
		j := i
		for j < len(runes) && esTerminador(runes[j]) {
			j++
		}
		// Abreviatura o inicial antes de un solo punto.
		if runes[i] == '.' && j == i+1 {
			k := i - 1
			for k >= 0 && unicode.IsLetter(runes[k]) {
				k--
			}
			palabra := Fold(string(runes[k+1 : i]))
			if abreviaturas[palabra] || len([]rune(palabra)) == 1 {
				i = j
				continue
			}
		}
		// Cierres que pertenecen a la oración.
		for j < len(runes) && strings.ContainsRune(`"»”’)]`, runes[j]) {
			j++
		}
		// Debe seguir espacio o fin; si sigue letra pegada no es cierre.
		if j < len(runes) && !unicode.IsSpace(runes[j]) {
			i = j
			continue
		}
		// Siguiente contenido: mayúscula, dígito, apertura o fin.
		m := j
		for m < len(runes) && unicode.IsSpace(runes[m]) {
			m++
		}
		if m < len(runes) {
			r := runes[m]
			if !(unicode.IsUpper(r) || unicode.IsDigit(r) ||
				strings.ContainsRune(`¿¡"«“(`, r)) {
				i = j
				continue
			}
		}
		oracion := strings.TrimSpace(string(runes[start:j]))
		if oracion != "" {
			out = append(out, oracion)
		}
		start = m
		i = m
	}
	if resto := strings.TrimSpace(string(runes[start:])); resto != "" {
		out = append(out, resto)
	}
	return out
}

// SplitParagraphs divide por líneas en blanco y recorta cada párrafo.
func SplitParagraphs(text string) []string {
	text = strings.ReplaceAll(text, "\r\n", "\n")
	var out []string
	actual := []string{}
	flush := func() {
		if len(actual) > 0 {
			out = append(out, strings.TrimSpace(strings.Join(actual, " ")))
			actual = nil
		}
	}
	for _, linea := range strings.Split(text, "\n") {
		if strings.TrimSpace(linea) == "" {
			flush()
		} else {
			actual = append(actual, strings.TrimSpace(linea))
		}
	}
	flush()
	return out
}

// Chunk parte el texto en trozos de a lo sumo maxChars caracteres
// (runas), sin cortar oraciones salvo que una sola oración exceda el
// límite (entonces se corta por palabras). overlap es el número de
// oraciones finales del trozo anterior que se repiten al inicio del
// siguiente (0 = sin solape). Pensado para preparar búsqueda/resumen.
func Chunk(text string, maxChars, overlap int) []string {
	if maxChars < 1 {
		maxChars = 1
	}
	if overlap < 0 {
		overlap = 0
	}
	oraciones := SplitSentences(text)
	// Oraciones demasiado largas se parten por palabras.
	var piezas []string
	for _, o := range oraciones {
		if len([]rune(o)) <= maxChars {
			piezas = append(piezas, o)
			continue
		}
		actual := ""
		for _, w := range strings.Fields(o) {
			if actual == "" {
				actual = w
			} else if len([]rune(actual))+1+len([]rune(w)) <= maxChars {
				actual += " " + w
			} else {
				piezas = append(piezas, actual)
				actual = w
			}
		}
		if actual != "" {
			piezas = append(piezas, actual)
		}
	}
	var out []string
	i := 0
	for i < len(piezas) {
		j := i
		largo := 0
		for j < len(piezas) {
			extra := len([]rune(piezas[j]))
			if j > i {
				extra++
			}
			if largo+extra > maxChars && j > i {
				break
			}
			largo += extra
			j++
		}
		out = append(out, strings.Join(piezas[i:j], " "))
		if j >= len(piezas) {
			break
		}
		// Avanza dejando `overlap` piezas de solape, pero siempre progresa.
		siguiente := j - overlap
		if siguiente <= i {
			siguiente = i + 1
		}
		i = siguiente
	}
	return out
}
