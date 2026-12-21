// Package nlp cosecha en Go (solo biblioteca estándar) las capacidades
// 17, 18, 19, 20, 21 y 23 de la evaluación Python→Go para Chase:
// TF-IDF, segmentación, resumen extractivo TextRank, entidades por
// reglas, similitud difusa y sílabas/legibilidad Fernández-Huerta.
package nlp

import (
	"strings"
	"unicode"
)

// foldRune quita diacríticos de letras latinas comunes (á→a, ñ→n, ü→u).
func foldRune(r rune) rune {
	switch r {
	case 'á', 'à', 'ä', 'â', 'ã', 'å', 'ā':
		return 'a'
	case 'é', 'è', 'ë', 'ê', 'ē':
		return 'e'
	case 'í', 'ì', 'ï', 'î', 'ī':
		return 'i'
	case 'ó', 'ò', 'ö', 'ô', 'õ', 'ō':
		return 'o'
	case 'ú', 'ù', 'ü', 'û', 'ū':
		return 'u'
	case 'ñ':
		return 'n'
	case 'ç':
		return 'c'
	case 'ý', 'ÿ':
		return 'y'
	}
	return r
}

// Fold pasa a minúsculas y quita diacríticos, para búsqueda insensible
// a acentos en español.
func Fold(s string) string {
	var b strings.Builder
	b.Grow(len(s))
	for _, r := range s {
		b.WriteRune(foldRune(unicode.ToLower(r)))
	}
	return b.String()
}

// Tokenize extrae tokens de letras y dígitos, en minúsculas y sin
// diacríticos. Descarta tokens de un solo carácter salvo dígitos.
func Tokenize(text string) []string {
	var out []string
	var cur []rune
	flush := func() {
		if len(cur) == 0 {
			return
		}
		if len(cur) >= 2 || unicode.IsDigit(cur[0]) {
			out = append(out, string(cur))
		}
		cur = cur[:0]
	}
	for _, r := range text {
		r = foldRune(unicode.ToLower(r))
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			cur = append(cur, r)
		} else {
			flush()
		}
	}
	flush()
	return out
}

// StopwordsES es la lista de palabras vacías del español usada por
// TF-IDF y TextRank cuando se pide filtrarlas.
var StopwordsES = map[string]bool{
	"a": true, "al": true, "ante": true, "bajo": true, "como": true,
	"con": true, "contra": true, "cuando": true, "de": true, "del": true,
	"desde": true, "donde": true, "durante": true, "e": true, "el": true,
	"ella": true, "ellos": true, "en": true, "entre": true, "era": true,
	"es": true, "esa": true, "ese": true, "eso": true, "esta": true,
	"este": true, "esto": true, "estos": true, "estas": true, "fue": true,
	"ha": true, "han": true, "hasta": true, "hay": true, "la": true,
	"las": true, "le": true, "les": true, "lo": true, "los": true,
	"mas": true, "me": true, "mi": true, "muy": true, "ni": true,
	"no": true, "nos": true, "o": true, "para": true, "pero": true,
	"por": true, "que": true, "se": true, "ser": true, "si": true,
	"sin": true, "sobre": true, "son": true, "su": true, "sus": true,
	"tambien": true, "te": true, "todo": true, "todos": true, "tu": true,
	"u": true, "un": true, "una": true, "uno": true, "unos": true,
	"unas": true, "y": true, "ya": true,
}

// TokensFiltrados tokeniza y, si stop es true, quita palabras vacías.
func TokensFiltrados(text string, stop bool) []string {
	toks := Tokenize(text)
	if !stop {
		return toks
	}
	out := toks[:0]
	for _, t := range toks {
		if !StopwordsES[t] {
			out = append(out, t)
		}
	}
	return out
}
