package ml

import "math"

// OpcionesLogistica configura la regresión logística (capacidad 35):
// descenso de gradiente por lote completo, determinista (sin aleatoriedad),
// pesos iniciales en cero. Conviene escalar antes (EscaladorRobusto).
type OpcionesLogistica struct {
	TasaAprendizaje float64 // defecto 0.1
	Iteraciones     int     // defecto 1000
	L2              float64 // penalización sobre pesos, no sobre intercepto
	SinIntercepto   bool
}

func (op *OpcionesLogistica) normalizar() {
	if op.TasaAprendizaje <= 0 {
		op.TasaAprendizaje = 0.1
	}
	if op.Iteraciones <= 0 {
		op.Iteraciones = 1000
	}
}

// LogisticaBinaria: P(y=ClasePositiva) = sigmoide(w·x + b).
type LogisticaBinaria struct {
	Pesos         []float64
	Intercepto    float64
	ClasePositiva int
	ClaseNegativa int
}

func sigmoide(z float64) float64 {
	if z >= 0 {
		return 1 / (1 + math.Exp(-z))
	}
	e := math.Exp(z)
	return e / (1 + e)
}

func AjustarLogisticaBinaria(X [][]float64, y []int, op OpcionesLogistica) (*LogisticaBinaria, error) {
	n, d, err := validarXY(X, y)
	if err != nil {
		return nil, err
	}
	cs, _ := clases(y)
	if len(cs) != 2 {
		return nil, errf("logística binaria necesita 2 clases, hay %d", len(cs))
	}
	op.normalizar()
	m := &LogisticaBinaria{Pesos: make([]float64, d), ClaseNegativa: cs[0], ClasePositiva: cs[1]}
	yb := make([]float64, n)
	for i, v := range y {
		if v == cs[1] {
			yb[i] = 1
		}
	}
	for it := 0; it < op.Iteraciones; it++ {
		grad := make([]float64, d)
		gradB := 0.0
		for i := 0; i < n; i++ {
			z := m.Intercepto
			for j := 0; j < d; j++ {
				z += m.Pesos[j] * X[i][j]
			}
			dif := sigmoide(z) - yb[i]
			for j := 0; j < d; j++ {
				grad[j] += dif * X[i][j]
			}
			gradB += dif
		}
		for j := 0; j < d; j++ {
			grad[j] = grad[j]/float64(n) + op.L2*m.Pesos[j]
			m.Pesos[j] -= op.TasaAprendizaje * grad[j]
		}
		if !op.SinIntercepto {
			m.Intercepto -= op.TasaAprendizaje * gradB / float64(n)
		}
	}
	return m, nil
}

// PredecirProbaPositiva devuelve P(clase positiva) por fila.
func (m *LogisticaBinaria) PredecirProbaPositiva(X [][]float64) ([]float64, error) {
	_, d, err := validarMatriz(X, false)
	if err != nil {
		return nil, err
	}
	if d != len(m.Pesos) {
		return nil, errf("dimensión distinta a la ajustada")
	}
	out := make([]float64, len(X))
	for i := range X {
		z := m.Intercepto
		for j := 0; j < d; j++ {
			z += m.Pesos[j] * X[i][j]
		}
		out[i] = sigmoide(z)
	}
	return out, nil
}

func (m *LogisticaBinaria) Predecir(X [][]float64) ([]int, error) {
	p, err := m.PredecirProbaPositiva(X)
	if err != nil {
		return nil, err
	}
	out := make([]int, len(p))
	for i, v := range p {
		if v >= 0.5 {
			out[i] = m.ClasePositiva
		} else {
			out[i] = m.ClaseNegativa
		}
	}
	return out, nil
}

// LogisticaMulticlase: uno contra resto, probas normalizadas a suma 1.
type LogisticaMulticlase struct {
	Clases  []int
	modelos []*LogisticaBinaria // uno por clase, positiva = esa clase
	d       int
}

func AjustarLogisticaMulticlase(X [][]float64, y []int, op OpcionesLogistica) (*LogisticaMulticlase, error) {
	_, d, err := validarXY(X, y)
	if err != nil {
		return nil, err
	}
	cs, _ := clases(y)
	if len(cs) < 2 {
		return nil, errf("se necesitan al menos 2 clases")
	}
	m := &LogisticaMulticlase{Clases: cs, d: d}
	for _, c := range cs {
		yb := make([]int, len(y))
		for i, v := range y {
			if v == c {
				yb[i] = 1
			}
		}
		// clases {0,1}: la positiva interna es 1
		bin, err := AjustarLogisticaBinaria(X, yb, op)
		if err != nil {
			return nil, err
		}
		m.modelos = append(m.modelos, bin)
	}
	return m, nil
}

func (m *LogisticaMulticlase) PredecirProbas(X [][]float64) ([][]float64, error) {
	_, d, err := validarMatriz(X, false)
	if err != nil {
		return nil, err
	}
	if d != m.d {
		return nil, errf("dimensión distinta a la ajustada")
	}
	out := make([][]float64, len(X))
	for i := range out {
		out[i] = make([]float64, len(m.Clases))
	}
	for ci, bin := range m.modelos {
		p, err := bin.PredecirProbaPositiva(X)
		if err != nil {
			return nil, err
		}
		for i := range p {
			out[i][ci] = p[i]
		}
	}
	for i := range out {
		s := 0.0
		for _, v := range out[i] {
			s += v
		}
		if s > 0 {
			for j := range out[i] {
				out[i][j] /= s
			}
		}
	}
	return out, nil
}

func (m *LogisticaMulticlase) Predecir(X [][]float64) ([]int, error) {
	probas, err := m.PredecirProbas(X)
	if err != nil {
		return nil, err
	}
	out := make([]int, len(X))
	for i := range probas {
		out[i] = m.Clases[argmax(probas[i])]
	}
	return out, nil
}
