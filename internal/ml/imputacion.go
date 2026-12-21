package ml

import (
	"math"
	"sort"
)

// Imputación de faltantes (capacidad 41): NaN marca el faltante.

// EstrategiaImputacion simple por columna.
type EstrategiaImputacion int

const (
	ImputarMedia EstrategiaImputacion = iota
	ImputarMediana
	ImputarModa // valor más frecuente; desempate: el menor
	ImputarConstante
)

// ImputadorSimple aprende un relleno por columna.
type ImputadorSimple struct {
	Rellenos []float64
}

func AjustarImputadorSimple(X [][]float64, estrategia EstrategiaImputacion, constante float64) (*ImputadorSimple, error) {
	_, d, err := validarMatriz(X, true)
	if err != nil {
		return nil, err
	}
	imp := &ImputadorSimple{Rellenos: make([]float64, d)}
	for j := 0; j < d; j++ {
		var obs []float64
		for i := range X {
			if !math.IsNaN(X[i][j]) {
				obs = append(obs, X[i][j])
			}
		}
		if len(obs) == 0 {
			if estrategia == ImputarConstante {
				imp.Rellenos[j] = constante
				continue
			}
			return nil, errf("columna %d toda faltante: use constante o elimínela", j)
		}
		switch estrategia {
		case ImputarMedia:
			imp.Rellenos[j] = media(obs)
		case ImputarMediana:
			imp.Rellenos[j] = mediana(obs)
		case ImputarModa:
			conteo := map[float64]int{}
			for _, v := range obs {
				conteo[v]++
			}
			valores := make([]float64, 0, len(conteo))
			for v := range conteo {
				valores = append(valores, v)
			}
			sort.Float64s(valores)
			mejor, mejorN := valores[0], -1
			for _, v := range valores {
				if conteo[v] > mejorN {
					mejor, mejorN = v, conteo[v]
				}
			}
			imp.Rellenos[j] = mejor
		case ImputarConstante:
			imp.Rellenos[j] = constante
		default:
			return nil, errf("estrategia desconocida")
		}
	}
	return imp, nil
}

func (imp *ImputadorSimple) Transformar(X [][]float64) ([][]float64, error) {
	_, d, err := validarMatriz(X, true)
	if err != nil {
		return nil, err
	}
	if d != len(imp.Rellenos) {
		return nil, errf("dimensión distinta a la ajustada")
	}
	out := copiarMatriz(X)
	for i := range out {
		for j := 0; j < d; j++ {
			if math.IsNaN(out[i][j]) {
				out[i][j] = imp.Rellenos[j]
			}
		}
	}
	return out, nil
}

// ImputarKNN rellena cada NaN con la media de esa columna entre los k
// vecinos más cercanos por distancia euclidiana sobre coordenadas
// observadas en ambas filas, reescalada por d/observadas (como
// KNNImputer de sklearn). Si no hay vecino con la columna observada,
// cae a la media de la columna; columna toda faltante es error.
func ImputarKNN(X [][]float64, k int) ([][]float64, error) {
	n, d, err := validarMatriz(X, true)
	if err != nil {
		return nil, err
	}
	if k < 1 {
		return nil, errf("k debe ser >= 1")
	}
	medias := make([]float64, d)
	for j := 0; j < d; j++ {
		s, c := 0.0, 0
		for i := 0; i < n; i++ {
			if !math.IsNaN(X[i][j]) {
				s += X[i][j]
				c++
			}
		}
		if c == 0 {
			return nil, errf("columna %d toda faltante", j)
		}
		medias[j] = s / float64(c)
	}
	out := copiarMatriz(X)
	for i := 0; i < n; i++ {
		for j := 0; j < d; j++ {
			if !math.IsNaN(X[i][j]) {
				continue
			}
			type cand struct {
				dist  float64
				valor float64
				idx   int
			}
			var cands []cand
			for o := 0; o < n; o++ {
				if o == i || math.IsNaN(X[o][j]) {
					continue
				}
				suma, obs := 0.0, 0
				for t := 0; t < d; t++ {
					if !math.IsNaN(X[i][t]) && !math.IsNaN(X[o][t]) {
						dif := X[i][t] - X[o][t]
						suma += dif * dif
						obs++
					}
				}
				if obs == 0 {
					continue
				}
				cands = append(cands, cand{math.Sqrt(float64(d) / float64(obs) * suma), X[o][j], o})
			}
			if len(cands) == 0 {
				out[i][j] = medias[j]
				continue
			}
			sort.Slice(cands, func(a, b int) bool {
				if cands[a].dist != cands[b].dist {
					return cands[a].dist < cands[b].dist
				}
				return cands[a].idx < cands[b].idx
			})
			m := k
			if m > len(cands) {
				m = len(cands)
			}
			s := 0.0
			for t := 0; t < m; t++ {
				s += cands[t].valor
			}
			out[i][j] = s / float64(m)
		}
	}
	return out, nil
}
