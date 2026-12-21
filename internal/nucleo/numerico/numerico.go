// Package numerico: base numérica selectiva estilo gonum, propia y solo
// stdlib: matrices densas, resolver Ax=b (Gauss con pivoteo), mínimos
// cuadrados (ecuaciones normales con regularización), eigen simétrico
// (Jacobi) y SVD por eigen de AᵀA. Suficiente para kriging/MCMC/ODE de
// oleadas siguientes; no pretende ser LAPACK.
package numerico

import (
	"errors"
	"math"
	"sort"
)

// Matriz densa por filas.
type Matriz [][]float64

func Dimensiones(a Matriz) (filas, cols int) {
	if len(a) == 0 {
		return 0, 0
	}
	return len(a), len(a[0])
}

// Multiplicar A·B.
func Multiplicar(a, b Matriz) (Matriz, error) {
	fa, ca := Dimensiones(a)
	fb, cb := Dimensiones(b)
	if ca != fb {
		return nil, errors.New("numerico: dimensiones incompatibles")
	}
	out := make(Matriz, fa)
	for i := range out {
		out[i] = make([]float64, cb)
		for k := 0; k < ca; k++ {
			if a[i][k] == 0 {
				continue
			}
			for j := 0; j < cb; j++ {
				out[i][j] += a[i][k] * b[k][j]
			}
		}
	}
	return out, nil
}

// Transpuesta.
func Transpuesta(a Matriz) Matriz {
	f, c := Dimensiones(a)
	out := make(Matriz, c)
	for j := range out {
		out[j] = make([]float64, f)
		for i := 0; i < f; i++ {
			out[j][i] = a[i][j]
		}
	}
	return out
}

// Resolver Ax=b por eliminación gaussiana con pivoteo parcial.
func Resolver(a Matriz, b []float64) ([]float64, error) {
	n, m := Dimensiones(a)
	if n != m || len(b) != n {
		return nil, errors.New("numerico: sistema no cuadrado")
	}
	// copia aumentada
	aug := make(Matriz, n)
	for i := range aug {
		aug[i] = append(append([]float64(nil), a[i]...), b[i])
	}
	for col := 0; col < n; col++ {
		piv := col
		for i := col + 1; i < n; i++ {
			if math.Abs(aug[i][col]) > math.Abs(aug[piv][col]) {
				piv = i
			}
		}
		if math.Abs(aug[piv][col]) < 1e-12 {
			return nil, errors.New("numerico: matriz singular")
		}
		aug[col], aug[piv] = aug[piv], aug[col]
		for i := col + 1; i < n; i++ {
			factor := aug[i][col] / aug[col][col]
			for j := col; j <= n; j++ {
				aug[i][j] -= factor * aug[col][j]
			}
		}
	}
	x := make([]float64, n)
	for i := n - 1; i >= 0; i-- {
		s := aug[i][n]
		for j := i + 1; j < n; j++ {
			s -= aug[i][j] * x[j]
		}
		x[i] = s / aug[i][i]
	}
	return x, nil
}

// MinimosCuadrados resuelve min||Ax-b||² con regularización ridge lambda>=0.
func MinimosCuadrados(a Matriz, b []float64, lambda float64) ([]float64, error) {
	at := Transpuesta(a)
	ata, err := Multiplicar(at, a)
	if err != nil {
		return nil, err
	}
	for i := range ata {
		ata[i][i] += lambda
	}
	atb := make([]float64, len(at))
	for i := range at {
		for j := range b {
			atb[i] += at[i][j] * b[j]
		}
	}
	return Resolver(ata, atb)
}

// EigenSimetrico por rotaciones de Jacobi. Devuelve valores propios
// descendentes y vectores propios por columnas (vectores[i] = vector i).
func EigenSimetrico(a Matriz) (valores []float64, vectores Matriz, err error) {
	n, m := Dimensiones(a)
	if n != m {
		return nil, nil, errors.New("numerico: no cuadrada")
	}
	m2 := make(Matriz, n)
	v := make(Matriz, n)
	for i := range m2 {
		m2[i] = append([]float64(nil), a[i]...)
		v[i] = make([]float64, n)
		v[i][i] = 1
	}
	for barrido := 0; barrido < 100; barrido++ {
		fuera := 0.0
		for i := 0; i < n; i++ {
			for j := i + 1; j < n; j++ {
				fuera += m2[i][j] * m2[i][j]
			}
		}
		if fuera < 1e-24 {
			break
		}
		for p := 0; p < n; p++ {
			for q := p + 1; q < n; q++ {
				if math.Abs(m2[p][q]) < 1e-15 {
					continue
				}
				theta := 0.5 * math.Atan2(2*m2[p][q], m2[q][q]-m2[p][p])
				c, s := math.Cos(theta), math.Sin(theta)
				for k := 0; k < n; k++ {
					akp, akq := m2[k][p], m2[k][q]
					m2[k][p] = c*akp - s*akq
					m2[k][q] = s*akp + c*akq
				}
				for k := 0; k < n; k++ {
					apk, aqk := m2[p][k], m2[q][k]
					m2[p][k] = c*apk - s*aqk
					m2[q][k] = s*apk + c*aqk
					vkp, vkq := v[k][p], v[k][q]
					v[k][p] = c*vkp - s*vkq
					v[k][q] = s*vkp + c*vkq
				}
			}
		}
	}
	type par struct {
		valor float64
		idx   int
	}
	pares := make([]par, n)
	for i := range pares {
		pares[i] = par{m2[i][i], i}
	}
	sort.Slice(pares, func(i, j int) bool { return pares[i].valor > pares[j].valor })
	valores = make([]float64, n)
	vectores = make(Matriz, n)
	for i, p := range pares {
		valores[i] = p.valor
		vectores[i] = make([]float64, n)
		for k := 0; k < n; k++ {
			vectores[i][k] = v[k][p.idx]
		}
	}
	return valores, vectores, nil
}

// ValoresSingulares de A vía eigen de AᵀA (descendentes, >=0).
func ValoresSingulares(a Matriz) ([]float64, error) {
	ata, err := Multiplicar(Transpuesta(a), a)
	if err != nil {
		return nil, err
	}
	valores, _, err := EigenSimetrico(ata)
	if err != nil {
		return nil, err
	}
	for i, v := range valores {
		if v < 0 {
			v = 0
		}
		valores[i] = math.Sqrt(v)
	}
	return valores, nil
}

// Cholesky descompone A simétrica definida positiva en L·Lᵀ.
func Cholesky(a Matriz) (Matriz, error) {
	n, m := Dimensiones(a)
	if n != m {
		return nil, errors.New("numerico: no cuadrada")
	}
	l := make(Matriz, n)
	for i := range l {
		l[i] = make([]float64, n)
		for j := 0; j <= i; j++ {
			s := a[i][j]
			for k := 0; k < j; k++ {
				s -= l[i][k] * l[j][k]
			}
			if i == j {
				if s <= 0 {
					return nil, errors.New("numerico: no definida positiva")
				}
				l[i][j] = math.Sqrt(s)
			} else {
				l[i][j] = s / l[j][j]
			}
		}
	}
	return l, nil
}
