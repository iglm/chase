package nlp

import (
	"math"
	"sort"
)

// TextRankScores puntúa cada oración del texto con TextRank
// (PageRank sobre grafo de similitud coseno TF entre oraciones,
// amortiguación 0.85). Devuelve las oraciones y sus puntajes.
func TextRankScores(text string) ([]string, []float64) {
	oraciones := SplitSentences(text)
	n := len(oraciones)
	if n == 0 {
		return nil, nil
	}
	// Vectores TF (conteos, sin palabras vacías).
	vecs := make([]map[string]float64, n)
	for i, o := range oraciones {
		vecs[i] = map[string]float64{}
		for _, t := range TokensFiltrados(o, true) {
			vecs[i][t]++
		}
	}
	sim := make([][]float64, n)
	for i := range sim {
		sim[i] = make([]float64, n)
	}
	for i := 0; i < n; i++ {
		for j := i + 1; j < n; j++ {
			s := cosenoMapas(vecs[i], vecs[j])
			sim[i][j] = s
			sim[j][i] = s
		}
	}
	suma := make([]float64, n)
	for i := 0; i < n; i++ {
		for j := 0; j < n; j++ {
			suma[i] += sim[i][j]
		}
	}
	const d = 0.85
	scores := make([]float64, n)
	for i := range scores {
		scores[i] = 1
	}
	for iter := 0; iter < 100; iter++ {
		nuevos := make([]float64, n)
		maxDelta := 0.0
		for i := 0; i < n; i++ {
			acc := 0.0
			for j := 0; j < n; j++ {
				if j != i && suma[j] > 0 {
					acc += sim[j][i] / suma[j] * scores[j]
				}
			}
			nuevos[i] = (1 - d) + d*acc
			if delta := math.Abs(nuevos[i] - scores[i]); delta > maxDelta {
				maxDelta = delta
			}
		}
		scores = nuevos
		if maxDelta < 1e-6 {
			break
		}
	}
	return oraciones, scores
}

func cosenoMapas(a, b map[string]float64) float64 {
	if len(a) == 0 || len(b) == 0 {
		return 0
	}
	if len(a) > len(b) {
		a, b = b, a
	}
	dot := 0.0
	for k, va := range a {
		dot += va * b[k]
	}
	na, nb := 0.0, 0.0
	for _, v := range a {
		na += v * v
	}
	// nb debe ser del mapa original b; tras el posible intercambio a es
	// el menor, pero el producto es simétrico y las normas se calculan
	// sobre ambos mapas intercambiados: el cociente no cambia.
	for _, v := range b {
		nb += v * v
	}
	if na == 0 || nb == 0 {
		return 0
	}
	return dot / (math.Sqrt(na) * math.Sqrt(nb))
}

// Summarize devuelve las n oraciones más importantes según TextRank,
// en su orden original. Si n <= 0 o supera el total, devuelve todas.
func Summarize(text string, n int) []string {
	oraciones, scores := TextRankScores(text)
	if n <= 0 || n >= len(oraciones) {
		return oraciones
	}
	idx := make([]int, len(oraciones))
	for i := range idx {
		idx[i] = i
	}
	sort.Slice(idx, func(a, b int) bool {
		if scores[idx[a]] != scores[idx[b]] {
			return scores[idx[a]] > scores[idx[b]]
		}
		return idx[a] < idx[b]
	})
	elegidas := idx[:n]
	sort.Ints(elegidas)
	out := make([]string, n)
	for i, j := range elegidas {
		out[i] = oraciones[j]
	}
	return out
}
