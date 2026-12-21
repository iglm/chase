package ml

import (
	"math"
	"sort"
)

// Detección de atípicos (capacidad 42): MAD e IQR, robustos.

// PuntajesMAD devuelve el z modificado 0.6745*(x-mediana)/MAD por
// elemento. MAD=0 (más de la mitad iguales): puntaje 0 en la mediana e
// ±Inf fuera de ella, declarado.
func PuntajesMAD(v []float64) ([]float64, error) {
	if len(v) == 0 {
		return nil, errf("vector vacío")
	}
	for _, x := range v {
		if math.IsNaN(x) || math.IsInf(x, 0) {
			return nil, errf("valor no finito")
		}
	}
	med := mediana(v)
	desv := make([]float64, len(v))
	for i, x := range v {
		desv[i] = math.Abs(x - med)
	}
	mad := mediana(desv)
	out := make([]float64, len(v))
	for i, x := range v {
		if mad == 0 {
			if x == med {
				out[i] = 0
			} else if x > med {
				out[i] = math.Inf(1)
			} else {
				out[i] = math.Inf(-1)
			}
		} else {
			out[i] = 0.6745 * (x - med) / mad
		}
	}
	return out, nil
}

// AtipicosMAD marca |z modificado| > umbral (defecto clásico 3.5).
func AtipicosMAD(v []float64, umbral float64) ([]bool, error) {
	if umbral <= 0 {
		umbral = 3.5
	}
	p, err := PuntajesMAD(v)
	if err != nil {
		return nil, err
	}
	out := make([]bool, len(v))
	for i, s := range p {
		out[i] = math.Abs(s) > umbral
	}
	return out, nil
}

// CercasIQR devuelve [Q1 - f*IQR, Q3 + f*IQR] (f defecto 1.5).
func CercasIQR(v []float64, factor float64) (inferior, superior float64, err error) {
	if len(v) == 0 {
		return 0, 0, errf("vector vacío")
	}
	for _, x := range v {
		if math.IsNaN(x) || math.IsInf(x, 0) {
			return 0, 0, errf("valor no finito")
		}
	}
	if factor <= 0 {
		factor = 1.5
	}
	c := append([]float64(nil), v...)
	sort.Float64s(c)
	q1, q3 := cuantilOrdenado(c, 0.25), cuantilOrdenado(c, 0.75)
	iqr := q3 - q1
	return q1 - factor*iqr, q3 + factor*iqr, nil
}

// AtipicosIQR marca valores fuera de las cercas.
func AtipicosIQR(v []float64, factor float64) ([]bool, error) {
	inf, sup, err := CercasIQR(v, factor)
	if err != nil {
		return nil, err
	}
	out := make([]bool, len(v))
	for i, x := range v {
		out[i] = x < inf || x > sup
	}
	return out, nil
}

// AtipicosPorColumna aplica MAD por columna de una matriz y devuelve la
// máscara [fila][columna] y las filas con algún atípico.
func AtipicosPorColumna(X [][]float64, umbral float64) (mascara [][]bool, filas []int, err error) {
	n, d, err := validarMatriz(X, false)
	if err != nil {
		return nil, nil, err
	}
	mascara = make([][]bool, n)
	for i := range mascara {
		mascara[i] = make([]bool, d)
	}
	for j := 0; j < d; j++ {
		m, err := AtipicosMAD(columna(X, j), umbral)
		if err != nil {
			return nil, nil, err
		}
		for i := 0; i < n; i++ {
			mascara[i][j] = m[i]
		}
	}
	for i := 0; i < n; i++ {
		for j := 0; j < d; j++ {
			if mascara[i][j] {
				filas = append(filas, i)
				break
			}
		}
	}
	return mascara, filas, nil
}
