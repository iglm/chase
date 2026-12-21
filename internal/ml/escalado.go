package ml

import (
	"math"
	"sort"
)

// EscaladorRobusto (capacidad 38): (x - mediana) / IQR por columna,
// como RobustScaler de sklearn. IQR 0 se trata como 1 (columna constante
// queda en 0 tras centrar), declarado para no dividir por cero.
type EscaladorRobusto struct {
	Mediana []float64
	IQR     []float64
}

func AjustarEscaladorRobusto(X [][]float64) (*EscaladorRobusto, error) {
	_, d, err := validarMatriz(X, false)
	if err != nil {
		return nil, err
	}
	e := &EscaladorRobusto{Mediana: make([]float64, d), IQR: make([]float64, d)}
	for j := 0; j < d; j++ {
		col := columna(X, j)
		sort.Float64s(col)
		e.Mediana[j] = cuantilOrdenado(col, 0.5)
		iqr := cuantilOrdenado(col, 0.75) - cuantilOrdenado(col, 0.25)
		if iqr == 0 {
			iqr = 1
		}
		e.IQR[j] = iqr
	}
	return e, nil
}

func (e *EscaladorRobusto) Transformar(X [][]float64) ([][]float64, error) {
	_, d, err := validarMatriz(X, false)
	if err != nil {
		return nil, err
	}
	if d != len(e.Mediana) {
		return nil, errf("dimensión distinta a la ajustada")
	}
	out := copiarMatriz(X)
	for i := range out {
		for j := 0; j < d; j++ {
			out[i][j] = (out[i][j] - e.Mediana[j]) / e.IQR[j]
		}
	}
	return out, nil
}

func (e *EscaladorRobusto) Invertir(X [][]float64) ([][]float64, error) {
	_, d, err := validarMatriz(X, false)
	if err != nil {
		return nil, err
	}
	if d != len(e.Mediana) {
		return nil, errf("dimensión distinta a la ajustada")
	}
	out := copiarMatriz(X)
	for i := range out {
		for j := 0; j < d; j++ {
			out[i][j] = out[i][j]*e.IQR[j] + e.Mediana[j]
		}
	}
	return out, nil
}

// EscaladorEstandar: (x - media) / desviación poblacional (ddof=0,
// como StandardScaler). Desviación 0 se trata como 1.
type EscaladorEstandar struct {
	Media      []float64
	Desviacion []float64
}

func AjustarEscaladorEstandar(X [][]float64) (*EscaladorEstandar, error) {
	_, d, err := validarMatriz(X, false)
	if err != nil {
		return nil, err
	}
	e := &EscaladorEstandar{Media: make([]float64, d), Desviacion: make([]float64, d)}
	for j := 0; j < d; j++ {
		col := columna(X, j)
		m := media(col)
		v := 0.0
		for _, x := range col {
			v += (x - m) * (x - m)
		}
		sd := math.Sqrt(v / float64(len(col)))
		if sd == 0 {
			sd = 1
		}
		e.Media[j], e.Desviacion[j] = m, sd
	}
	return e, nil
}

func (e *EscaladorEstandar) Transformar(X [][]float64) ([][]float64, error) {
	_, d, err := validarMatriz(X, false)
	if err != nil {
		return nil, err
	}
	if d != len(e.Media) {
		return nil, errf("dimensión distinta a la ajustada")
	}
	out := copiarMatriz(X)
	for i := range out {
		for j := 0; j < d; j++ {
			out[i][j] = (out[i][j] - e.Media[j]) / e.Desviacion[j]
		}
	}
	return out, nil
}
