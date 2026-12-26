package tools

import (
	"sort"
	"strings"
	"unicode"
)

// FuzzyMatch representa una coincidencia devuelta por FuzzyTopK.
type FuzzyMatch struct {
	Text     string  `json:"text"`
	Score    float64 `json:"score"`
	Distance int     `json:"distance"`
	Index    int     `json:"index"`
}

// LevenshteinDistance calcula la distancia de edición de Levenshtein entre dos
// cadenas operando sobre runas (seguro para Unicode y acentos).
func LevenshteinDistance(a, b string) int {
	ra := []rune(a)
	rb := []rune(b)
	if len(ra) == 0 {
		return len(rb)
	}
	if len(rb) == 0 {
		return len(ra)
	}
	// Asegurar que rb sea la secuencia más corta para usar O(min(len(a), len(b))) memoria.
	if len(ra) < len(rb) {
		ra, rb = rb, ra
	}

	prev := make([]int, len(rb)+1)
	for j := range prev {
		prev[j] = j
	}

	for i := 1; i <= len(ra); i++ {
		prevDiag := prev[0]
		prev[0] = i
		for j := 1; j <= len(rb); j++ {
			tmp := prev[j]
			cost := 1
			if ra[i-1] == rb[j-1] {
				cost = 0
			}
			del := prev[j] + 1
			ins := prev[j-1] + 1
			sub := prevDiag + cost
			m := del
			if ins < m {
				m = ins
			}
			if sub < m {
				m = sub
			}
			prev[j] = m
			prevDiag = tmp
		}
	}
	return prev[len(rb)]
}

// LevenshteinRatio devuelve la similitud normalizada de Levenshtein en [0, 1],
// definida como 1 - dist / max(len(runes(a)), len(runes(b))).
// Dos cadenas vacías tienen similitud 1.0.
func LevenshteinRatio(a, b string) float64 {
	ra := []rune(a)
	rb := []rune(b)
	maxLen := len(ra)
	if len(rb) > maxLen {
		maxLen = len(rb)
	}
	if maxLen == 0 {
		return 1.0
	}
	d := LevenshteinDistance(a, b)
	return 1.0 - float64(d)/float64(maxLen)
}

// JaroWinkler calcula la similitud Jaro-Winkler en [0, 1] entre dos cadenas
// operando sobre runas (seguro para Unicode).
func JaroWinkler(a, b string) float64 {
	ra := []rune(a)
	rb := []rune(b)
	la, lb := len(ra), len(rb)
	if la == 0 && lb == 0 {
		return 1.0
	}
	if la == 0 || lb == 0 {
		return 0.0
	}
	if a == b {
		return 1.0
	}

	matchDist := la
	if lb > matchDist {
		matchDist = lb
	}
	matchDist = matchDist/2 - 1
	if matchDist < 0 {
		matchDist = 0
	}

	aMatches := make([]bool, la)
	bMatches := make([]bool, lb)
	matches := 0

	for i := 0; i < la; i++ {
		start := i - matchDist
		if start < 0 {
			start = 0
		}
		end := i + matchDist + 1
		if end > lb {
			end = lb
		}
		for j := start; j < end; j++ {
			if bMatches[j] || ra[i] != rb[j] {
				continue
			}
			aMatches[i] = true
			bMatches[j] = true
			matches++
			break
		}
	}

	if matches == 0 {
		return 0.0
	}

	transpositions := 0
	k := 0
	for i := 0; i < la; i++ {
		if !aMatches[i] {
			continue
		}
		for !bMatches[k] {
			k++
		}
		if ra[i] != rb[k] {
			transpositions++
		}
		k++
	}

	m := float64(matches)
	t := float64(transpositions) / 2.0
	jaro := (m/float64(la) + m/float64(lb) + (m-t)/m) / 3.0

	prefix := 0
	maxPrefix := 4
	if la < maxPrefix {
		maxPrefix = la
	}
	if lb < maxPrefix {
		maxPrefix = lb
	}
	for i := 0; i < maxPrefix; i++ {
		if ra[i] == rb[i] {
			prefix++
		} else {
			break
		}
	}

	const scaling = 0.1
	score := jaro + float64(prefix)*scaling*(1.0-jaro)
	if score > 1.0 {
		return 1.0
	}
	if score < 0.0 {
		return 0.0
	}
	return score
}

// Soundex calcula el código Soundex americano (4 caracteres) de una cadena.
// Pliega diacríticos comunes del español y otras lenguas latinas antes de codificar.
// Devuelve "" si la cadena no contiene letras válidas.
func Soundex(s string) string {
	var letters []byte
	for _, r := range s {
		folded := foldLatinRune(unicode.ToLower(r))
		if folded >= 'a' && folded <= 'z' {
			letters = append(letters, byte(folded-'a'+'A'))
		}
	}
	if len(letters) == 0 {
		return ""
	}

	out := [4]byte{'0', '0', '0', '0'}
	out[0] = letters[0]
	prev := soundexCode(letters[0])
	idx := 1

	for i := 1; i < len(letters) && idx < 4; i++ {
		ch := letters[i]
		// H y W no separan consonantes idénticas en Soundex americano.
		if ch == 'H' || ch == 'W' {
			continue
		}
		code := soundexCode(ch)
		if code == 0 {
			// Las vocales e Y sí separan consonantes con el mismo código.
			prev = 0
			continue
		}
		if code != prev {
			out[idx] = code
			idx++
		}
		prev = code
	}

	return string(out[:])
}

func soundexCode(b byte) byte {
	switch b {
	case 'B', 'F', 'P', 'V':
		return '1'
	case 'C', 'G', 'J', 'K', 'Q', 'S', 'X', 'Z':
		return '2'
	case 'D', 'T':
		return '3'
	case 'L':
		return '4'
	case 'M', 'N':
		return '5'
	case 'R':
		return '6'
	default:
		return 0
	}
}

func foldLatinRune(r rune) rune {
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
	default:
		return r
	}
}

func normalizeForFuzzy(s string) string {
	var b strings.Builder
	b.Grow(len(s))
	for _, r := range s {
		b.WriteRune(foldLatinRune(unicode.ToLower(r)))
	}
	return b.String()
}

// FuzzyTopK devuelve hasta k candidatos más parecidos a query ordenados de mayor
// a menor similitud (combinando Jaro-Winkler y LevenshteinRatio sobre texto
// normalizado en minúsculas y sin diacríticos latinos comunes).
func FuzzyTopK(query string, candidates []string, k int) []FuzzyMatch {
	if k <= 0 || len(candidates) == 0 {
		return nil
	}

	qNorm := normalizeForFuzzy(query)
	type scoredMatch struct {
		match   FuzzyMatch
		rawDist int
	}

	results := make([]scoredMatch, len(candidates))
	for i, c := range candidates {
		cNorm := normalizeForFuzzy(c)
		dist := LevenshteinDistance(qNorm, cNorm)
		ratio := LevenshteinRatio(qNorm, cNorm)
		jw := JaroWinkler(qNorm, cNorm)
		score := 0.6*jw + 0.4*ratio
		rawDist := LevenshteinDistance(query, c)
		results[i] = scoredMatch{
			match: FuzzyMatch{
				Text:     c,
				Score:    score,
				Distance: dist,
				Index:    i,
			},
			rawDist: rawDist,
		}
	}

	sort.SliceStable(results, func(i, j int) bool {
		if results[i].match.Score != results[j].match.Score {
			return results[i].match.Score > results[j].match.Score
		}
		if results[i].match.Distance != results[j].match.Distance {
			return results[i].match.Distance < results[j].match.Distance
		}
		if results[i].rawDist != results[j].rawDist {
			return results[i].rawDist < results[j].rawDist
		}
		return results[i].match.Index < results[j].match.Index
	})

	if k > len(results) {
		k = len(results)
	}
	out := make([]FuzzyMatch, k)
	for i := 0; i < k; i++ {
		out[i] = results[i].match
	}
	return out
}
