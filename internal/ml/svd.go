package ml

import (
	"math"
	"sort"
)

// SVD truncada (capacidad 59) por iteración de potencias con deflación,
// inicialización sembrada y signo canónico. No centra (como
// TruncatedSVD de sklearn): sirve para recomendación sobre matrices
// usuario×ítem o documento×término dispersas en espíritu, densas aquí.
type SVDTruncada struct {
	U                 [][]float64 // [fila][componente]
	ValoresSingulares []float64
	Vt                [][]float64 // [componente][columna]
	d                 int
}

func AjustarSVDTruncada(X [][]float64, nComponentes int, semilla int64) (*SVDTruncada, error) {
	n, d, err := validarMatriz(X, false)
	if err != nil {
		return nil, err
	}
	maxC := n
	if d < maxC {
		maxC = d
	}
	if nComponentes < 1 || nComponentes > maxC {
		return nil, errf("nComponentes=%d fuera de [1,%d]", nComponentes, maxC)
	}
	r := nuevoRNG(semilla)
	residual := copiarMatriz(X)
	s := &SVDTruncada{d: d, U: make([][]float64, n)}
	for i := range s.U {
		s.U[i] = make([]float64, nComponentes)
	}
	for c := 0; c < nComponentes; c++ {
		v := make([]float64, d)
		for j := range v {
			v[j] = r.float64() - 0.5
		}
		normalizar(v)
		for iter := 0; iter < 1000; iter++ {
			// w = A^T (A v)
			Av := make([]float64, n)
			for i := 0; i < n; i++ {
				for j := 0; j < d; j++ {
					Av[i] += residual[i][j] * v[j]
				}
			}
			w := make([]float64, d)
			for i := 0; i < n; i++ {
				for j := 0; j < d; j++ {
					w[j] += residual[i][j] * Av[i]
				}
			}
			norma := math.Sqrt(dist2(w, make([]float64, d)))
			if norma == 0 {
				break
			}
			for j := range w {
				w[j] /= norma
			}
			// convergencia salvo signo
			dif, difSigno := 0.0, 0.0
			for j := range v {
				dif = math.Max(dif, math.Abs(w[j]-v[j]))
				difSigno = math.Max(difSigno, math.Abs(w[j]+v[j]))
			}
			v = w
			if math.Min(dif, difSigno) < 1e-13 {
				break
			}
		}
		signoCanonico(v)
		Av := make([]float64, n)
		for i := 0; i < n; i++ {
			for j := 0; j < d; j++ {
				Av[i] += residual[i][j] * v[j]
			}
		}
		sigma := math.Sqrt(dist2(Av, make([]float64, n)))
		u := make([]float64, n)
		if sigma > 0 {
			for i := range u {
				u[i] = Av[i] / sigma
			}
		}
		for i := 0; i < n; i++ {
			s.U[i][c] = u[i]
			for j := 0; j < d; j++ {
				residual[i][j] -= sigma * u[i] * v[j]
			}
		}
		s.ValoresSingulares = append(s.ValoresSingulares, sigma)
		s.Vt = append(s.Vt, v)
	}
	return s, nil
}

func normalizar(v []float64) {
	norma := math.Sqrt(dist2(v, make([]float64, len(v))))
	if norma > 0 {
		for i := range v {
			v[i] /= norma
		}
	}
}

// Transformar proyecta filas nuevas: X · V.
func (s *SVDTruncada) Transformar(X [][]float64) ([][]float64, error) {
	_, d, err := validarMatriz(X, false)
	if err != nil {
		return nil, err
	}
	if d != s.d {
		return nil, errf("dimensión distinta a la ajustada")
	}
	out := make([][]float64, len(X))
	for i := range X {
		out[i] = make([]float64, len(s.Vt))
		for c, v := range s.Vt {
			for j := 0; j < d; j++ {
				out[i][c] += X[i][j] * v[j]
			}
		}
	}
	return out, nil
}

// Reconstruir devuelve U·Σ·Vt (aproximación de rango retenido).
func (s *SVDTruncada) Reconstruir() [][]float64 {
	n := len(s.U)
	out := make([][]float64, n)
	for i := 0; i < n; i++ {
		out[i] = make([]float64, s.d)
		for c, v := range s.Vt {
			coef := s.U[i][c] * s.ValoresSingulares[c]
			for j := 0; j < s.d; j++ {
				out[i][j] += coef * v[j]
			}
		}
	}
	return out
}

// Recomendacion es un ítem sugerido con su puntaje reconstruido.
type Recomendacion struct {
	Item    int
	Puntaje float64
}

// Recomendar sugiere los ítems no valorados con mayor valor reconstruido
// para la fila (usuario) indicada. valorados marca lo ya conocido.
func (s *SVDTruncada) Recomendar(fila int, valorados []bool, cuantos int) ([]Recomendacion, error) {
	if fila < 0 || fila >= len(s.U) {
		return nil, errf("fila fuera de rango")
	}
	if len(valorados) != s.d {
		return nil, errf("valorados no coincide con las columnas")
	}
	if cuantos < 1 {
		return nil, errf("cuantos debe ser >= 1")
	}
	rec := s.Reconstruir()[fila]
	var out []Recomendacion
	for j := 0; j < s.d; j++ {
		if !valorados[j] {
			out = append(out, Recomendacion{Item: j, Puntaje: rec[j]})
		}
	}
	sort.Slice(out, func(a, b int) bool {
		if out[a].Puntaje != out[b].Puntaje {
			return out[a].Puntaje > out[b].Puntaje
		}
		return out[a].Item < out[b].Item
	})
	if cuantos < len(out) {
		out = out[:cuantos]
	}
	return out, nil
}

// SimilaresCoseno devuelve los índices más similares (coseno) a la fila
// dada dentro de una matriz de factores (p. ej. U·Σ o Vt transpuesta).
func SimilaresCoseno(factores [][]float64, indice, cuantos int) ([]Recomendacion, error) {
	n, _, err := validarMatriz(factores, false)
	if err != nil {
		return nil, err
	}
	if indice < 0 || indice >= n || cuantos < 1 {
		return nil, errf("índice o cuantos inválidos")
	}
	a := factores[indice]
	na := math.Sqrt(dist2(a, make([]float64, len(a))))
	var out []Recomendacion
	for i := 0; i < n; i++ {
		if i == indice {
			continue
		}
		nb := math.Sqrt(dist2(factores[i], make([]float64, len(a))))
		sim := 0.0
		if na > 0 && nb > 0 {
			punto := 0.0
			for j := range a {
				punto += a[j] * factores[i][j]
			}
			sim = punto / (na * nb)
		}
		out = append(out, Recomendacion{Item: i, Puntaje: sim})
	}
	sort.Slice(out, func(x, y int) bool {
		if out[x].Puntaje != out[y].Puntaje {
			return out[x].Puntaje > out[y].Puntaje
		}
		return out[x].Item < out[y].Item
	})
	if cuantos < len(out) {
		out = out[:cuantos]
	}
	return out, nil
}
