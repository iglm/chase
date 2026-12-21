package ml

import "math"

// Naive Bayes (capacidad 36): gaussiano y multinomial, en logaritmos.

// BayesGaussiano: por clase y característica, media y varianza poblacional
// con suavizado +1e-9 declarado (evita varianza cero).
type BayesGaussiano struct {
	Clases    []int
	Medias    [][]float64 // [clase][característica]
	Varianzas [][]float64
	LogPrior  []float64
	d         int
}

func AjustarBayesGaussiano(X [][]float64, y []int) (*BayesGaussiano, error) {
	n, d, err := validarXY(X, y)
	if err != nil {
		return nil, err
	}
	cs, idx := clases(y)
	m := &BayesGaussiano{Clases: cs, d: d,
		Medias: make([][]float64, len(cs)), Varianzas: make([][]float64, len(cs)),
		LogPrior: make([]float64, len(cs))}
	conteo := make([]int, len(cs))
	for _, v := range y {
		conteo[idx[v]]++
	}
	for ci := range cs {
		m.LogPrior[ci] = math.Log(float64(conteo[ci]) / float64(n))
		m.Medias[ci] = make([]float64, d)
		m.Varianzas[ci] = make([]float64, d)
		for j := 0; j < d; j++ {
			s := 0.0
			for i := 0; i < n; i++ {
				if idx[y[i]] == ci {
					s += X[i][j]
				}
			}
			mu := s / float64(conteo[ci])
			v := 0.0
			for i := 0; i < n; i++ {
				if idx[y[i]] == ci {
					v += (X[i][j] - mu) * (X[i][j] - mu)
				}
			}
			m.Medias[ci][j] = mu
			m.Varianzas[ci][j] = v/float64(conteo[ci]) + 1e-9
		}
	}
	return m, nil
}

func (m *BayesGaussiano) logProbas(X [][]float64) ([][]float64, error) {
	_, d, err := validarMatriz(X, false)
	if err != nil {
		return nil, err
	}
	if d != m.d {
		return nil, errf("dimensión distinta a la ajustada")
	}
	out := make([][]float64, len(X))
	for i := range X {
		out[i] = make([]float64, len(m.Clases))
		for ci := range m.Clases {
			s := m.LogPrior[ci]
			for j := 0; j < d; j++ {
				v := m.Varianzas[ci][j]
				dif := X[i][j] - m.Medias[ci][j]
				s += -0.5*math.Log(2*math.Pi*v) - dif*dif/(2*v)
			}
			out[i][ci] = s
		}
	}
	return out, nil
}

func normalizarLogProbas(lp [][]float64) [][]float64 {
	out := make([][]float64, len(lp))
	for i := range lp {
		mx := lp[i][argmax(lp[i])]
		s := 0.0
		out[i] = make([]float64, len(lp[i]))
		for j, v := range lp[i] {
			out[i][j] = math.Exp(v - mx)
			s += out[i][j]
		}
		for j := range out[i] {
			out[i][j] /= s
		}
	}
	return out
}

func (m *BayesGaussiano) PredecirProbas(X [][]float64) ([][]float64, error) {
	lp, err := m.logProbas(X)
	if err != nil {
		return nil, err
	}
	return normalizarLogProbas(lp), nil
}

func (m *BayesGaussiano) Predecir(X [][]float64) ([]int, error) {
	lp, err := m.logProbas(X)
	if err != nil {
		return nil, err
	}
	out := make([]int, len(X))
	for i := range lp {
		out[i] = m.Clases[argmax(lp[i])]
	}
	return out, nil
}

// BayesMultinomial para conteos no negativos (texto), alfa de Laplace.
type BayesMultinomial struct {
	Clases        []int
	LogProbCaract [][]float64 // [clase][característica]
	LogPrior      []float64
	d             int
}

func AjustarBayesMultinomial(X [][]float64, y []int, alfa float64) (*BayesMultinomial, error) {
	n, d, err := validarXY(X, y)
	if err != nil {
		return nil, err
	}
	if alfa <= 0 {
		alfa = 1
	}
	for i := range X {
		for j := range X[i] {
			if X[i][j] < 0 {
				return nil, errf("conteo negativo en [%d][%d]", i, j)
			}
		}
	}
	cs, idx := clases(y)
	m := &BayesMultinomial{Clases: cs, d: d,
		LogProbCaract: make([][]float64, len(cs)), LogPrior: make([]float64, len(cs))}
	conteo := make([]int, len(cs))
	sumas := make([][]float64, len(cs))
	for ci := range cs {
		sumas[ci] = make([]float64, d)
	}
	for i := 0; i < n; i++ {
		ci := idx[y[i]]
		conteo[ci]++
		for j := 0; j < d; j++ {
			sumas[ci][j] += X[i][j]
		}
	}
	for ci := range cs {
		m.LogPrior[ci] = math.Log(float64(conteo[ci]) / float64(n))
		total := 0.0
		for j := 0; j < d; j++ {
			total += sumas[ci][j]
		}
		m.LogProbCaract[ci] = make([]float64, d)
		for j := 0; j < d; j++ {
			m.LogProbCaract[ci][j] = math.Log((sumas[ci][j] + alfa) / (total + alfa*float64(d)))
		}
	}
	return m, nil
}

func (m *BayesMultinomial) logProbas(X [][]float64) ([][]float64, error) {
	_, d, err := validarMatriz(X, false)
	if err != nil {
		return nil, err
	}
	if d != m.d {
		return nil, errf("dimensión distinta a la ajustada")
	}
	out := make([][]float64, len(X))
	for i := range X {
		out[i] = make([]float64, len(m.Clases))
		for ci := range m.Clases {
			s := m.LogPrior[ci]
			for j := 0; j < d; j++ {
				s += X[i][j] * m.LogProbCaract[ci][j]
			}
			out[i][ci] = s
		}
	}
	return out, nil
}

func (m *BayesMultinomial) PredecirProbas(X [][]float64) ([][]float64, error) {
	lp, err := m.logProbas(X)
	if err != nil {
		return nil, err
	}
	return normalizarLogProbas(lp), nil
}

func (m *BayesMultinomial) Predecir(X [][]float64) ([]int, error) {
	lp, err := m.logProbas(X)
	if err != nil {
		return nil, err
	}
	out := make([]int, len(X))
	for i := range lp {
		out[i] = m.Clases[argmax(lp[i])]
	}
	return out, nil
}
