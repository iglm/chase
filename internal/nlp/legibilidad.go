package nlp

import (
	"strings"
	"unicode"
)

// Clase de vocal para el silabeo español.
const (
	vocalFuerte     = iota // a e o (con o sin tilde)
	vocalDebil             // i u ü sin tilde
	vocalDebilTilde        // í ú: rompen diptongo (hiato)
)

func claseVocal(r rune) (int, bool) {
	switch r {
	case 'a', 'e', 'o', 'á', 'é', 'ó':
		return vocalFuerte, true
	case 'i', 'u', 'ü':
		return vocalDebil, true
	case 'í', 'ú':
		return vocalDebilTilde, true
	}
	return 0, false
}

// CountSyllables cuenta las sílabas de una palabra en español con las
// reglas de diptongo/triptongo/hiato: vocales fuertes juntas o débil
// con tilde forman hiato; la u de que/qui/gue/gui es muda; la y final
// tras vocal (o la palabra "y") cuenta como vocal débil. Una palabra
// sin vocales cuenta 1; cadena sin letras cuenta 0.
func CountSyllables(word string) int {
	letras := []rune(strings.ToLower(strings.TrimSpace(word)))
	// Solo letras.
	filtradas := letras[:0]
	for _, r := range letras {
		if unicode.IsLetter(r) {
			filtradas = append(filtradas, r)
		}
	}
	letras = filtradas
	if len(letras) == 0 {
		return 0
	}
	// Marca la u muda: qu-, gu- ante e/i (no gü).
	muda := make([]bool, len(letras))
	for i, r := range letras {
		if r != 'u' || i == 0 {
			continue
		}
		prev := letras[i-1]
		if prev == 'q' {
			muda[i] = true
		} else if prev == 'g' && i+1 < len(letras) &&
			strings.ContainsRune("eiéí", letras[i+1]) {
			muda[i] = true
		}
	}
	// Secuencia de clases vocálicas; -1 = consonante separadora.
	clases := make([]int, len(letras))
	for i, r := range letras {
		clases[i] = -1
		if muda[i] {
			continue
		}
		if c, ok := claseVocal(r); ok {
			clases[i] = c
		} else if r == 'y' {
			// y vocálica: palabra sola o tras vocal al final de sílaba
			// (no seguida de vocal).
			siguienteVocal := false
			if i+1 < len(letras) {
				_, siguienteVocal = claseVocal(letras[i+1])
			}
			if !siguienteVocal && (len(letras) == 1 ||
				(i > 0 && clases[i-1] >= 0)) {
				clases[i] = vocalDebil
			}
		}
	}
	silabas := 0
	i := 0
	for i < len(clases) {
		if clases[i] < 0 {
			i++
			continue
		}
		// Grupo vocálico contiguo: se reparte en núcleos.
		j := i
		for j < len(clases) && clases[j] >= 0 {
			j++
		}
		silabas += nucleos(clases[i:j])
		i = j
	}
	if silabas == 0 {
		return 1
	}
	return silabas
}

// nucleos cuenta núcleos silábicos en un grupo de vocales contiguas.
func nucleos(g []int) int {
	n := 0
	i := 0
	for i < len(g) {
		n++
		if g[i] == vocalDebilTilde {
			i++
			continue
		}
		// Intenta extender el núcleo con la siguiente vocal.
		if i+1 < len(g) && g[i+1] != vocalDebilTilde {
			par := [2]int{g[i], g[i+1]}
			dip := par == [2]int{vocalDebil, vocalFuerte} ||
				par == [2]int{vocalFuerte, vocalDebil} ||
				par == [2]int{vocalDebil, vocalDebil}
			if dip {
				// Triptongo débil+fuerte+débil.
				if i+2 < len(g) && g[i] == vocalDebil &&
					g[i+1] == vocalFuerte && g[i+2] == vocalDebil {
					i += 3
				} else {
					i += 2
				}
				continue
			}
		}
		i++
	}
	return n
}

// ReadabilityStats resume un texto para legibilidad.
type ReadabilityStats struct {
	Words     int
	Syllables int
	Sentences int
}

// Stats cuenta palabras (secuencias de letras), sílabas y oraciones.
func Stats(text string) ReadabilityStats {
	var st ReadabilityStats
	for _, campo := range strings.Fields(text) {
		// Quita puntuación de los bordes; cuenta si queda alguna letra.
		palabra := strings.TrimFunc(campo, func(r rune) bool {
			return !unicode.IsLetter(r) && !unicode.IsDigit(r)
		})
		tieneLetra := false
		for _, r := range palabra {
			if unicode.IsLetter(r) {
				tieneLetra = true
				break
			}
		}
		if !tieneLetra {
			continue
		}
		st.Words++
		st.Syllables += CountSyllables(palabra)
	}
	st.Sentences = len(SplitSentences(text))
	if st.Words > 0 && st.Sentences == 0 {
		st.Sentences = 1
	}
	return st
}

// FernandezHuerta es el índice de legibilidad de Fernández-Huerta:
// 206.84 - 0.60*P - 1.02*F, con P sílabas por 100 palabras y F
// oraciones por 100 palabras. Mayor = más fácil. Sin palabras: 0.
func FernandezHuerta(text string) float64 {
	st := Stats(text)
	if st.Words == 0 {
		return 0
	}
	p := float64(st.Syllables) / float64(st.Words) * 100
	f := float64(st.Sentences) / float64(st.Words) * 100
	return 206.84 - 0.60*p - 1.02*f
}
