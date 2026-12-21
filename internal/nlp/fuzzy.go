package nlp

// Levenshtein es la distancia de edición entre dos cadenas, por runas.
func Levenshtein(a, b string) int {
	ra, rb := []rune(a), []rune(b)
	if len(ra) == 0 {
		return len(rb)
	}
	if len(rb) == 0 {
		return len(ra)
	}
	prev := make([]int, len(rb)+1)
	cur := make([]int, len(rb)+1)
	for j := range prev {
		prev[j] = j
	}
	for i := 1; i <= len(ra); i++ {
		cur[0] = i
		for j := 1; j <= len(rb); j++ {
			costo := 1
			if ra[i-1] == rb[j-1] {
				costo = 0
			}
			cur[j] = min3(prev[j]+1, cur[j-1]+1, prev[j-1]+costo)
		}
		prev, cur = cur, prev
	}
	return prev[len(rb)]
}

func min3(a, b, c int) int {
	m := a
	if b < m {
		m = b
	}
	if c < m {
		m = c
	}
	return m
}

// Ratio es la similitud normalizada de Levenshtein en [0,1]:
// 1 - distancia/max(longitudes). Equivale al ratio de RapidFuzz / 100.
func Ratio(a, b string) float64 {
	la, lb := len([]rune(a)), len([]rune(b))
	if la == 0 && lb == 0 {
		return 1
	}
	m := la
	if lb > m {
		m = lb
	}
	return 1 - float64(Levenshtein(a, b))/float64(m)
}

// Jaro es la similitud de Jaro en [0,1], por runas.
func Jaro(a, b string) float64 {
	ra, rb := []rune(a), []rune(b)
	if len(ra) == 0 && len(rb) == 0 {
		return 1
	}
	if len(ra) == 0 || len(rb) == 0 {
		return 0
	}
	ventana := len(ra)
	if len(rb) > ventana {
		ventana = len(rb)
	}
	ventana = ventana/2 - 1
	if ventana < 0 {
		ventana = 0
	}
	ma := make([]bool, len(ra))
	mb := make([]bool, len(rb))
	coincidencias := 0
	for i := range ra {
		lo := i - ventana
		if lo < 0 {
			lo = 0
		}
		hi := i + ventana + 1
		if hi > len(rb) {
			hi = len(rb)
		}
		for j := lo; j < hi; j++ {
			if !mb[j] && ra[i] == rb[j] {
				ma[i], mb[j] = true, true
				coincidencias++
				break
			}
		}
	}
	if coincidencias == 0 {
		return 0
	}
	transposiciones := 0
	j := 0
	for i := range ra {
		if !ma[i] {
			continue
		}
		for !mb[j] {
			j++
		}
		if ra[i] != rb[j] {
			transposiciones++
		}
		j++
	}
	m := float64(coincidencias)
	return (m/float64(len(ra)) + m/float64(len(rb)) +
		(m-float64(transposiciones)/2)/m) / 3
}

// JaroWinkler añade el bono por prefijo común (hasta 4 runas, factor
// 0.1) cuando Jaro supera 0.7, como en la definición clásica.
func JaroWinkler(a, b string) float64 {
	j := Jaro(a, b)
	if j <= 0.7 {
		return j
	}
	ra, rb := []rune(a), []rune(b)
	prefijo := 0
	for prefijo < len(ra) && prefijo < len(rb) && prefijo < 4 &&
		ra[prefijo] == rb[prefijo] {
		prefijo++
	}
	return j + float64(prefijo)*0.1*(1-j)
}

// BestMatch devuelve el índice del candidato más parecido a la
// consulta según Ratio sobre texto plegado (minúsculas sin acentos),
// y su puntaje. Empates: el primero. Sin candidatos: (-1, 0).
func BestMatch(query string, candidates []string) (int, float64) {
	q := Fold(query)
	mejor, mejorScore := -1, -1.0
	for i, c := range candidates {
		s := Ratio(q, Fold(c))
		if s > mejorScore {
			mejor, mejorScore = i, s
		}
	}
	if mejor < 0 {
		return -1, 0
	}
	return mejor, mejorScore
}
