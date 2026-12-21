// Package ml implementa aprendizaje ligero determinista solo con la
// biblioteca estándar de Go: k-medias, kNN, árbol CART, bosque aleatorio,
// regresión logística, Naive Bayes, PCA (Jacobi), escalado robusto,
// validación cruzada, métricas, imputación, atípicos MAD/IQR, clustering
// jerárquico, DBSCAN y SVD truncada para recomendación.
//
// Todo lo aleatorio usa un generador splitmix64 propio con semilla
// explícita: misma semilla y mismos datos dan exactamente el mismo
// resultado en cualquier plataforma y versión de Go. La referencia de
// paridad en Python puro (referencia.py) implementa el mismo generador
// y los mismos algoritmos; los fixtures generados se verifican en
// parity_test.go con tolerancias declaradas.
package ml

import (
	"errors"
	"fmt"
	"math"
	"sort"
)

// ErrDatos marca entradas inválidas (dimensiones, valores no finitos, etc.).
var ErrDatos = errors.New("ml: datos inválidos")

func errf(format string, args ...any) error {
	return fmt.Errorf("%w: %s", ErrDatos, fmt.Sprintf(format, args...))
}

// rng es splitmix64: determinista, sin estado global.
type rng struct{ estado uint64 }

func nuevoRNG(semilla int64) *rng { return &rng{estado: uint64(semilla)} }

func (r *rng) next() uint64 {
	r.estado += 0x9E3779B97F4A7C15
	z := r.estado
	z = (z ^ (z >> 30)) * 0xBF58476D1CE4E5B9
	z = (z ^ (z >> 27)) * 0x94D049BB133111EB
	return z ^ (z >> 31)
}

// intn devuelve [0,n). Sesgo de módulo despreciable para n pequeños y
// declarado: la referencia Python usa la misma regla para paridad exacta.
func (r *rng) intn(n int) int { return int(r.next() % uint64(n)) }

func (r *rng) float64() float64 { return float64(r.next()>>11) / (1 << 53) }

// shuffle Fisher-Yates de atrás hacia adelante.
func (r *rng) shuffle(idx []int) {
	for i := len(idx) - 1; i > 0; i-- {
		j := r.intn(i + 1)
		idx[i], idx[j] = idx[j], idx[i]
	}
}

// validarMatriz exige matriz no vacía, rectangular y finita (NaN solo
// donde se declara, p. ej. imputación).
func validarMatriz(X [][]float64, permitirNaN bool) (n, d int, err error) {
	if len(X) == 0 {
		return 0, 0, errf("matriz vacía")
	}
	d = len(X[0])
	if d == 0 {
		return 0, 0, errf("sin columnas")
	}
	for i, fila := range X {
		if len(fila) != d {
			return 0, 0, errf("fila %d con %d columnas, esperaba %d", i, len(fila), d)
		}
		for j, v := range fila {
			if math.IsInf(v, 0) || (math.IsNaN(v) && !permitirNaN) {
				return 0, 0, errf("valor no finito en [%d][%d]", i, j)
			}
		}
	}
	return len(X), d, nil
}

func validarXY(X [][]float64, y []int) (n, d int, err error) {
	n, d, err = validarMatriz(X, false)
	if err != nil {
		return 0, 0, err
	}
	if len(y) != n {
		return 0, 0, errf("y tiene %d elementos y X %d filas", len(y), n)
	}
	return n, d, nil
}

// clases devuelve las etiquetas ordenadas y el mapa etiqueta->índice.
func clases(y []int) ([]int, map[int]int) {
	visto := map[int]bool{}
	var cs []int
	for _, v := range y {
		if !visto[v] {
			visto[v] = true
			cs = append(cs, v)
		}
	}
	sort.Ints(cs)
	idx := make(map[int]int, len(cs))
	for i, c := range cs {
		idx[c] = i
	}
	return cs, idx
}

func dist2(a, b []float64) float64 {
	s := 0.0
	for i := range a {
		dif := a[i] - b[i]
		s += dif * dif
	}
	return s
}

func copiarMatriz(X [][]float64) [][]float64 {
	out := make([][]float64, len(X))
	for i, fila := range X {
		out[i] = append([]float64(nil), fila...)
	}
	return out
}

func media(v []float64) float64 {
	s := 0.0
	for _, x := range v {
		s += x
	}
	return s / float64(len(v))
}

// cuantil con interpolación lineal (tipo 7, como numpy por defecto).
// v debe venir ordenado.
func cuantilOrdenado(v []float64, q float64) float64 {
	if len(v) == 1 {
		return v[0]
	}
	pos := q * float64(len(v)-1)
	lo := int(math.Floor(pos))
	hi := int(math.Ceil(pos))
	if lo == hi {
		return v[lo]
	}
	return v[lo] + (pos-float64(lo))*(v[hi]-v[lo])
}

func mediana(v []float64) float64 {
	c := append([]float64(nil), v...)
	sort.Float64s(c)
	return cuantilOrdenado(c, 0.5)
}

func columna(X [][]float64, j int) []float64 {
	out := make([]float64, len(X))
	for i := range X {
		out[i] = X[i][j]
	}
	return out
}

// signoCanonico fija el signo de un vector: la componente de mayor valor
// absoluto queda positiva (desempate: la primera).
func signoCanonico(v []float64) {
	imax := 0
	for i := 1; i < len(v); i++ {
		if math.Abs(v[i]) > math.Abs(v[imax]) {
			imax = i
		}
	}
	if v[imax] < 0 {
		for i := range v {
			v[i] = -v[i]
		}
	}
}
