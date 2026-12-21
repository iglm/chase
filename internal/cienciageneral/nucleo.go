// Package cienciageneral implementa la oleada 6 de la exploración de potencia
// para Chase: estadística y ciencia general, aplicable a cualquier
// dominio —salud, educación, industria, ambiente, negocios,
// investigación social y también agricultura, que es un dominio de
// aplicación más y aparece como ejemplo, no como límite—. Incluye diseño
// experimental con croquis y registro de unidades, comparaciones
// múltiples con letras (Tukey/LSD/Duncan), potencia y tamaño de muestra,
// AMMI/GGE sobre SVD propia, modelo lineal mixto REML acotado, GLM
// Poisson/binomial negativa por IRLS, GAM de splines penalizados acotado,
// supervivencia Kaplan-Meier/Cox/AFT, área bajo curva de progreso,
// kriging con variograma, Moran/LISA, ETS automático, puntos de cambio
// PELT/CUSUM, diversidad y ordenación, metaanálisis de efectos
// aleatorios, regresión ridge/lasso/Huber/cuantílica, gradient boosting
// por histogramas acotado, explicabilidad por permutación y PDP,
// gramática de gráficos por capas a SVG, ODE con RK adaptativo y
// Rosenbrock acotado, SDE/DDE básico, MCMC con diagnósticos,
// optimización global y multiobjetivo y comunidades Louvain.
//
// De R, Python y Julia se toma solo la idea y el algoritmo clásico
// publicado; todo el código es propio y usa únicamente la biblioteca
// estándar de Go, sin cgo ni dependencias. MILP/HiGHS queda fuera
// declarado: exige un plásmido Wasm firmado verificado que aún no existe
// (ver milp.go).
//
// Todo lo aleatorio usa un generador splitmix64 propio con semilla
// explícita: misma semilla y mismos datos dan el mismo resultado en
// cualquier plataforma. La referencia de paridad en Python puro
// (referencia.py, solo stdlib) calcula los mismos casos cerrados y
// genera fixtures.json, verificado en paridad_test.go.
package cienciageneral

import (
	"errors"
	"fmt"
	"math"
	"sort"
	"sync"
)

// ErrDatos marca entradas inválidas (dimensiones, valores no finitos,
// parámetros fuera de rango).
var ErrDatos = errors.New("oleada6: datos inválidos")

// ErrFuera marca una capacidad declarada fuera de esta oleada.
var ErrFuera = errors.New("oleada6: capacidad fuera declarada")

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

func (r *rng) intn(n int) int { return int(r.next() % uint64(n)) }

func (r *rng) float64() float64 { return float64(r.next()>>11) / (1 << 53) }

// normal devuelve una N(0,1) por Box-Muller (sin caché: paridad simple).
func (r *rng) normal() float64 {
	u1 := 1 - r.float64()
	u2 := r.float64()
	return math.Sqrt(-2*math.Log(u1)) * math.Cos(2*math.Pi*u2)
}

func (r *rng) shuffle(idx []int) {
	for i := len(idx) - 1; i > 0; i-- {
		j := r.intn(i + 1)
		idx[i], idx[j] = idx[j], idx[i]
	}
}

func validarVector(v []float64, nombre string) error {
	if len(v) == 0 {
		return errf("%s vacío", nombre)
	}
	for i, x := range v {
		if math.IsNaN(x) || math.IsInf(x, 0) {
			return errf("%s[%d] no finito", nombre, i)
		}
	}
	return nil
}

func validarMatriz(X [][]float64, nombre string) (n, d int, err error) {
	if len(X) == 0 || len(X[0]) == 0 {
		return 0, 0, errf("%s vacía", nombre)
	}
	d = len(X[0])
	for i, fila := range X {
		if len(fila) != d {
			return 0, 0, errf("%s fila %d con %d columnas, esperaba %d", nombre, i, len(fila), d)
		}
		for j, x := range fila {
			if math.IsNaN(x) || math.IsInf(x, 0) {
				return 0, 0, errf("%s[%d][%d] no finito", nombre, i, j)
			}
		}
	}
	return len(X), d, nil
}

func media(v []float64) float64 {
	s := 0.0
	for _, x := range v {
		s += x
	}
	return s / float64(len(v))
}

func varianzaMuestral(v []float64) float64 {
	if len(v) < 2 {
		return 0
	}
	m := media(v)
	s := 0.0
	for _, x := range v {
		s += (x - m) * (x - m)
	}
	return s / float64(len(v)-1)
}

func cuantilOrdenado(ordenado []float64, p float64) float64 {
	if len(ordenado) == 1 {
		return ordenado[0]
	}
	pos := p * float64(len(ordenado)-1)
	lo := int(math.Floor(pos))
	hi := int(math.Ceil(pos))
	if lo == hi {
		return ordenado[lo]
	}
	return ordenado[lo] + (pos-float64(lo))*(ordenado[hi]-ordenado[lo])
}

func cuantil(v []float64, p float64) float64 {
	c := append([]float64(nil), v...)
	sort.Float64s(c)
	return cuantilOrdenado(c, p)
}

func mediana(v []float64) float64 { return cuantil(v, 0.5) }

// --- Álgebra lineal densa propia (matrices [][]float64, tamaños de campo) ---

func identidad(n int) [][]float64 {
	I := make([][]float64, n)
	for i := range I {
		I[i] = make([]float64, n)
		I[i][i] = 1
	}
	return I
}

func transpuesta(A [][]float64) [][]float64 {
	n, d := len(A), len(A[0])
	T := make([][]float64, d)
	for j := range T {
		T[j] = make([]float64, n)
		for i := range A {
			T[j][i] = A[i][j]
		}
	}
	return T
}

func multiplicar(A, B [][]float64) [][]float64 {
	n, k, m := len(A), len(B), len(B[0])
	C := make([][]float64, n)
	for i := range C {
		C[i] = make([]float64, m)
		for kk := 0; kk < k; kk++ {
			a := A[i][kk]
			if a == 0 {
				continue
			}
			for j := 0; j < m; j++ {
				C[i][j] += a * B[kk][j]
			}
		}
	}
	return C
}

func multiplicarVector(A [][]float64, v []float64) []float64 {
	out := make([]float64, len(A))
	for i, fila := range A {
		s := 0.0
		for j, x := range fila {
			s += x * v[j]
		}
		out[i] = s
	}
	return out
}

func copiarMatriz(A [][]float64) [][]float64 {
	C := make([][]float64, len(A))
	for i := range A {
		C[i] = append([]float64(nil), A[i]...)
	}
	return C
}

// resolver resuelve A x = b por eliminación gaussiana con pivote parcial.
// Devuelve también log|det A| y el signo del determinante.
func resolver(A [][]float64, b []float64) (x []float64, logDet float64, signo float64, err error) {
	n := len(A)
	if n == 0 || len(b) != n {
		return nil, 0, 0, errf("resolver: dimensiones incompatibles")
	}
	M := copiarMatriz(A)
	y := append([]float64(nil), b...)
	signo = 1
	for col := 0; col < n; col++ {
		piv := col
		for i := col + 1; i < n; i++ {
			if math.Abs(M[i][col]) > math.Abs(M[piv][col]) {
				piv = i
			}
		}
		if math.Abs(M[piv][col]) < 1e-13 {
			return nil, 0, 0, errf("matriz singular (columna %d)", col)
		}
		if piv != col {
			M[col], M[piv] = M[piv], M[col]
			y[col], y[piv] = y[piv], y[col]
			signo = -signo
		}
		logDet += math.Log(math.Abs(M[col][col]))
		if M[col][col] < 0 {
			signo = -signo
		}
		for i := col + 1; i < n; i++ {
			f := M[i][col] / M[col][col]
			if f == 0 {
				continue
			}
			for j := col; j < n; j++ {
				M[i][j] -= f * M[col][j]
			}
			y[i] -= f * y[col]
		}
	}
	x = make([]float64, n)
	for i := n - 1; i >= 0; i-- {
		s := y[i]
		for j := i + 1; j < n; j++ {
			s -= M[i][j] * x[j]
		}
		x[i] = s / M[i][i]
	}
	return x, logDet, signo, nil
}

func inversa(A [][]float64) ([][]float64, error) {
	n := len(A)
	if n == 0 {
		return nil, errf("inversa de matriz vacía")
	}
	// Gauss-Jordan con pivote parcial sobre [A | I], O(n^3).
	M := make([][]float64, n)
	for i := range M {
		M[i] = make([]float64, 2*n)
		copy(M[i], A[i])
		M[i][n+i] = 1
	}
	for col := 0; col < n; col++ {
		piv := col
		for i := col + 1; i < n; i++ {
			if math.Abs(M[i][col]) > math.Abs(M[piv][col]) {
				piv = i
			}
		}
		if math.Abs(M[piv][col]) < 1e-13 {
			return nil, errf("matriz singular (columna %d)", col)
		}
		M[col], M[piv] = M[piv], M[col]
		divisor := M[col][col]
		for j := 0; j < 2*n; j++ {
			M[col][j] /= divisor
		}
		for i := 0; i < n; i++ {
			if i == col {
				continue
			}
			f := M[i][col]
			if f == 0 {
				continue
			}
			for j := 0; j < 2*n; j++ {
				M[i][j] -= f * M[col][j]
			}
		}
	}
	inv := make([][]float64, n)
	for i := range inv {
		inv[i] = append([]float64(nil), M[i][n:]...)
	}
	return inv, nil
}

// resolverConCholesky resuelve A x = b dado L con A = L L^T.
func resolverConCholesky(L [][]float64, b []float64) []float64 {
	n := len(L)
	y := make([]float64, n)
	for i := 0; i < n; i++ {
		s := b[i]
		for j := 0; j < i; j++ {
			s -= L[i][j] * y[j]
		}
		y[i] = s / L[i][i]
	}
	x := make([]float64, n)
	for i := n - 1; i >= 0; i-- {
		s := y[i]
		for j := i + 1; j < n; j++ {
			s -= L[j][i] * x[j]
		}
		x[i] = s / L[i][i]
	}
	return x
}

func logDeterminante(A [][]float64) (float64, error) {
	n := len(A)
	e := make([]float64, n)
	_, ld, signo, err := resolver(A, e)
	if err != nil {
		return 0, err
	}
	if signo <= 0 {
		return 0, errf("determinante no positivo")
	}
	return ld, nil
}

// cholesky devuelve L tal que A = L L^T; exige definida positiva.
func cholesky(A [][]float64) ([][]float64, error) {
	n := len(A)
	L := make([][]float64, n)
	for i := range L {
		L[i] = make([]float64, n)
	}
	for i := 0; i < n; i++ {
		for j := 0; j <= i; j++ {
			s := A[i][j]
			for k := 0; k < j; k++ {
				s -= L[i][k] * L[j][k]
			}
			if i == j {
				if s <= 0 {
					return nil, errf("matriz no definida positiva en %d", i)
				}
				L[i][j] = math.Sqrt(s)
			} else {
				L[i][j] = s / L[j][j]
			}
		}
	}
	return L, nil
}

// minimosCuadrados resuelve min ||X b - y|| con ecuaciones normales y
// una cresta numérica diminuta solo si el sistema es singular; devuelve
// también (X'X)^-1 para errores estándar.
func minimosCuadrados(X [][]float64, y []float64) (beta []float64, xtxInv [][]float64, err error) {
	n, d, err := validarMatriz(X, "X")
	if err != nil {
		return nil, nil, err
	}
	if len(y) != n {
		return nil, nil, errf("y con %d valores para %d filas", len(y), n)
	}
	Xt := transpuesta(X)
	XtX := multiplicar(Xt, X)
	Xty := multiplicarVector(Xt, y)
	beta, _, _, err = resolver(XtX, Xty)
	if err != nil {
		// Cresta de rescate declarada: 1e-8 * traza/d.
		tr := 0.0
		for i := 0; i < d; i++ {
			tr += XtX[i][i]
		}
		for i := 0; i < d; i++ {
			XtX[i][i] += 1e-8 * tr / float64(d)
		}
		beta, _, _, err = resolver(XtX, Xty)
		if err != nil {
			return nil, nil, err
		}
	}
	xtxInv, err = inversa(XtX)
	if err != nil {
		return nil, nil, err
	}
	return beta, xtxInv, nil
}

// EigenSimetrica diagonaliza una matriz simétrica por Jacobi cíclico.
// Devuelve valores propios descendentes y vectores propios por columna
// (vectores[i][k] es la componente i del vector k), con signo canónico:
// la componente de mayor magnitud de cada vector queda positiva.
func EigenSimetrica(A [][]float64) (valores []float64, vectores [][]float64, err error) {
	n, d, err := validarMatriz(A, "A")
	if err != nil {
		return nil, nil, err
	}
	if n != d {
		return nil, nil, errf("A no es cuadrada")
	}
	a := copiarMatriz(A)
	V := identidad(n)
	for barrido := 0; barrido < 100; barrido++ {
		fuera := 0.0
		for i := 0; i < n; i++ {
			for j := i + 1; j < n; j++ {
				fuera += a[i][j] * a[i][j]
			}
		}
		if fuera < 1e-24 {
			break
		}
		for p := 0; p < n; p++ {
			for q := p + 1; q < n; q++ {
				if math.Abs(a[p][q]) < 1e-15 {
					continue
				}
				theta := 0.5 * math.Atan2(2*a[p][q], a[q][q]-a[p][p])
				c, s := math.Cos(theta), math.Sin(theta)
				for k := 0; k < n; k++ {
					akp, akq := a[k][p], a[k][q]
					a[k][p] = c*akp - s*akq
					a[k][q] = s*akp + c*akq
				}
				for k := 0; k < n; k++ {
					apk, aqk := a[p][k], a[q][k]
					a[p][k] = c*apk - s*aqk
					a[q][k] = s*apk + c*aqk
				}
				for k := 0; k < n; k++ {
					vkp, vkq := V[k][p], V[k][q]
					V[k][p] = c*vkp - s*vkq
					V[k][q] = s*vkp + c*vkq
				}
			}
		}
	}
	orden := make([]int, n)
	for i := range orden {
		orden[i] = i
	}
	sort.Slice(orden, func(i, j int) bool { return a[orden[i]][orden[i]] > a[orden[j]][orden[j]] })
	valores = make([]float64, n)
	vectores = make([][]float64, n)
	for i := range vectores {
		vectores[i] = make([]float64, n)
	}
	for k, idx := range orden {
		valores[k] = a[idx][idx]
		mayor := 0
		for i := 0; i < n; i++ {
			vectores[i][k] = V[i][idx]
			if math.Abs(V[i][idx]) > math.Abs(V[mayor][idx]) {
				mayor = i
			}
		}
		if vectores[mayor][k] < 0 {
			for i := 0; i < n; i++ {
				vectores[i][k] = -vectores[i][k]
			}
		}
	}
	return valores, vectores, nil
}

// SVDPropia calcula la descomposición en valores singulares A = U S V^T
// por eigen de A^T A (o A A^T si es más ancha). Adecuada para matrices
// de campo moderadas; valores singulares muy pequeños pierden precisión
// relativa, límite declarado. Signo canónico por columna de V.
func SVDPropia(A [][]float64) (U [][]float64, s []float64, V [][]float64, err error) {
	n, d, err := validarMatriz(A, "A")
	if err != nil {
		return nil, nil, nil, err
	}
	AtA := multiplicar(transpuesta(A), A)
	valores, vectores, err := EigenSimetrica(AtA)
	if err != nil {
		return nil, nil, nil, err
	}
	V = vectores
	s = make([]float64, d)
	U = make([][]float64, n)
	for i := range U {
		U[i] = make([]float64, d)
	}
	for k := 0; k < d; k++ {
		if valores[k] > 0 {
			s[k] = math.Sqrt(valores[k])
		}
		if s[k] > 1e-12 {
			for i := 0; i < n; i++ {
				suma := 0.0
				for j := 0; j < d; j++ {
					suma += A[i][j] * V[j][k]
				}
				U[i][k] = suma / s[k]
			}
		}
	}
	return U, s, V, nil
}

// --- Distribuciones ---

// NormalCDF es la función de distribución N(0,1).
func NormalCDF(z float64) float64 { return 0.5 * (1 + math.Erf(z/math.Sqrt2)) }

// NormalCuantil invierte NormalCDF por bisección (precisión ~1e-12).
func NormalCuantil(p float64) float64 {
	if p <= 0 {
		return math.Inf(-1)
	}
	if p >= 1 {
		return math.Inf(1)
	}
	lo, hi := -12.0, 12.0
	for i := 0; i < 200; i++ {
		mid := 0.5 * (lo + hi)
		if NormalCDF(mid) < p {
			lo = mid
		} else {
			hi = mid
		}
	}
	return 0.5 * (lo + hi)
}

// betaIncompleta regularizada I_x(a,b) por fracción continua (Lentz).
func betaIncompleta(x, a, b float64) float64 {
	if x <= 0 {
		return 0
	}
	if x >= 1 {
		return 1
	}
	lg, _ := math.Lgamma(a + b)
	la, _ := math.Lgamma(a)
	lb, _ := math.Lgamma(b)
	bt := math.Exp(lg - la - lb + a*math.Log(x) + b*math.Log(1-x))
	if x < (a+1)/(a+b+2) {
		return bt * betaFraccion(x, a, b) / a
	}
	return 1 - bt*betaFraccion(1-x, b, a)/b
}

func betaFraccion(x, a, b float64) float64 {
	const maxIter = 300
	qab, qap, qam := a+b, a+1, a-1
	c := 1.0
	d := 1 - qab*x/qap
	if math.Abs(d) < 1e-300 {
		d = 1e-300
	}
	d = 1 / d
	h := d
	for m := 1; m <= maxIter; m++ {
		m2 := 2 * m
		aa := float64(m) * (b - float64(m)) * x / ((qam + float64(m2)) * (a + float64(m2)))
		d = 1 + aa*d
		if math.Abs(d) < 1e-300 {
			d = 1e-300
		}
		c = 1 + aa/c
		if math.Abs(c) < 1e-300 {
			c = 1e-300
		}
		d = 1 / d
		h *= d * c
		aa = -(a + float64(m)) * (qab + float64(m)) * x / ((a + float64(m2)) * (qap + float64(m2)))
		d = 1 + aa*d
		if math.Abs(d) < 1e-300 {
			d = 1e-300
		}
		c = 1 + aa/c
		if math.Abs(c) < 1e-300 {
			c = 1e-300
		}
		d = 1 / d
		delta := d * c
		h *= delta
		if math.Abs(delta-1) < 3e-14 {
			break
		}
	}
	return h
}

// gammaIncompletaP es P(a,x) regularizada (serie / fracción continua).
func gammaIncompletaP(a, x float64) float64 {
	if x <= 0 {
		return 0
	}
	lg, _ := math.Lgamma(a)
	if x < a+1 {
		ap := a
		suma := 1 / a
		delta := suma
		for i := 0; i < 500; i++ {
			ap++
			delta *= x / ap
			suma += delta
			if math.Abs(delta) < math.Abs(suma)*1e-14 {
				break
			}
		}
		return suma * math.Exp(-x+a*math.Log(x)-lg)
	}
	// Q por fracción continua.
	tiny := 1e-300
	b := x + 1 - a
	c := 1 / tiny
	d := 1 / b
	h := d
	for i := 1; i < 500; i++ {
		an := -float64(i) * (float64(i) - a)
		b += 2
		d = an*d + b
		if math.Abs(d) < tiny {
			d = tiny
		}
		c = b + an/c
		if math.Abs(c) < tiny {
			c = tiny
		}
		d = 1 / d
		delta := d * c
		h *= delta
		if math.Abs(delta-1) < 1e-14 {
			break
		}
	}
	return 1 - math.Exp(-x+a*math.Log(x)-lg)*h
}

// TCDF es la CDF t de Student con gl grados de libertad.
func TCDF(t, gl float64) float64 {
	x := gl / (gl + t*t)
	ib := betaIncompleta(x, gl/2, 0.5)
	if t >= 0 {
		return 1 - 0.5*ib
	}
	return 0.5 * ib
}

// TCuantil invierte TCDF por bisección.
func TCuantil(p, gl float64) float64 {
	if p <= 0 || p >= 1 || gl <= 0 {
		return math.NaN()
	}
	lo, hi := -100.0, 100.0
	for i := 0; i < 200; i++ {
		mid := 0.5 * (lo + hi)
		if TCDF(mid, gl) < p {
			lo = mid
		} else {
			hi = mid
		}
	}
	return 0.5 * (lo + hi)
}

// FCDF es la CDF F de Fisher.
func FCDF(f, gl1, gl2 float64) float64 {
	if f <= 0 {
		return 0
	}
	x := gl1 * f / (gl1*f + gl2)
	return betaIncompleta(x, gl1/2, gl2/2)
}

// FCuantil invierte FCDF por bisección en log.
func FCuantil(p, gl1, gl2 float64) float64 {
	lo, hi := -30.0, 30.0
	for i := 0; i < 200; i++ {
		mid := 0.5 * (lo + hi)
		if FCDF(math.Exp(mid), gl1, gl2) < p {
			lo = mid
		} else {
			hi = mid
		}
	}
	return math.Exp(0.5 * (lo + hi))
}

// Chi2CDF es la CDF ji-cuadrado.
func Chi2CDF(x, gl float64) float64 { return gammaIncompletaP(gl/2, x/2) }

// Chi2Cuantil invierte Chi2CDF por bisección.
func Chi2Cuantil(p, gl float64) float64 {
	lo, hi := 0.0, gl+40*math.Sqrt(2*gl)+100
	for i := 0; i < 200; i++ {
		mid := 0.5 * (lo + hi)
		if Chi2CDF(mid, gl) < p {
			lo = mid
		} else {
			hi = mid
		}
	}
	return 0.5 * (lo + hi)
}

// rangoEstudiantizadoCDF calcula P(Q <= q) para k medias y gl grados de
// libertad del error por cuadratura doble (Simpson): integral sobre la
// desviación estándar escalada s y sobre z normal.
func rangoEstudiantizadoCDF(q float64, k int, gl float64) float64 {
	if q <= 0 {
		return 0
	}
	if k < 2 {
		return 1
	}
	// Integral interna sobre z en [-8, 8].
	const nz = 120
	hz := 16.0 / nz
	phiZ := make([]float64, nz+1)
	cdfZ := make([]float64, nz+1)
	for i := 0; i <= nz; i++ {
		z := -8 + float64(i)*hz
		phiZ[i] = math.Exp(-0.5*z*z) / math.Sqrt(2*math.Pi)
		cdfZ[i] = NormalCDF(z)
	}
	interna := func(w float64) float64 {
		suma := 0.0
		for i := 0; i <= nz; i++ {
			z := -8 + float64(i)*hz
			phi := phiZ[i]
			dif := cdfZ[i] - NormalCDF(z-w)
			if dif < 0 {
				dif = 0
			}
			termino := phi * math.Pow(dif, float64(k-1))
			peso := 1.0
			if i > 0 && i < nz {
				if i%2 == 1 {
					peso = 4
				} else {
					peso = 2
				}
			}
			suma += peso * termino
		}
		return float64(k) * suma * hz / 3
	}
	if gl > 5000 || math.IsInf(gl, 1) {
		return interna(q)
	}
	// s = sqrt(chi2_gl/gl); densidad de s.
	lg, _ := math.Lgamma(gl / 2)
	logC := (gl/2)*math.Log(gl) - (gl/2-1)*math.Log(2) - lg
	// Rango práctico de s.
	sMax := math.Sqrt(Chi2Cuantil(0.999999, gl) / gl)
	if sMax < 1.5 {
		sMax = 1.5
	}
	const ns = 80
	hs := sMax / ns
	suma := 0.0
	for i := 0; i <= ns; i++ {
		s := float64(i) * hs
		var dens float64
		if s > 0 {
			dens = math.Exp(logC + (gl-1)*math.Log(s) - gl*s*s/2)
		}
		termino := dens * interna(q*s)
		peso := 1.0
		if i > 0 && i < ns {
			if i%2 == 1 {
				peso = 4
			} else {
				peso = 2
			}
		}
		suma += peso * termino
	}
	return suma * hs / 3
}

// RangoEstudiantizadoCuantil es q_{p}(k, gl), el cuantil del rango
// estudiantizado usado por Tukey y Duncan.
var cacheRangoEstudiantizado sync.Map // clave [3]float64 -> float64

func RangoEstudiantizadoCuantil(p float64, k int, gl float64) float64 {
	if k < 2 || p <= 0 || p >= 1 {
		return math.NaN()
	}
	clave := [3]float64{p, float64(k), gl}
	if v, ok := cacheRangoEstudiantizado.Load(clave); ok {
		return v.(float64)
	}
	lo, hi := 0.0, 20.0
	for i := 0; i < 32; i++ {
		mid := 0.5 * (lo + hi)
		if rangoEstudiantizadoCDF(mid, k, gl) < p {
			lo = mid
		} else {
			hi = mid
		}
	}
	q := 0.5 * (lo + hi)
	cacheRangoEstudiantizado.Store(clave, q)
	return q
}

// --- Optimización genérica interna ---

// nelderMead minimiza f desde x0 con pasos dados; devuelve x, f(x), iter.
func nelderMead(f func([]float64) float64, x0, pasos []float64, maxIter int) ([]float64, float64, int) {
	n := len(x0)
	simplex := make([][]float64, n+1)
	simplex[0] = append([]float64(nil), x0...)
	for i := 0; i < n; i++ {
		p := append([]float64(nil), x0...)
		p[i] += pasos[i]
		simplex[i+1] = p
	}
	valores := make([]float64, n+1)
	for i := range simplex {
		valores[i] = f(simplex[i])
	}
	ordenar := func() {
		idx := make([]int, n+1)
		for i := range idx {
			idx[i] = i
		}
		sort.Slice(idx, func(a, b int) bool { return valores[idx[a]] < valores[idx[b]] })
		ns := make([][]float64, n+1)
		nv := make([]float64, n+1)
		for i, id := range idx {
			ns[i], nv[i] = simplex[id], valores[id]
		}
		simplex, valores = ns, nv
	}
	for iter := 0; iter < maxIter; iter++ {
		ordenar()
		// Criterio: dispersión del simplex.
		disp := 0.0
		for i := 1; i <= n; i++ {
			for j := 0; j < n; j++ {
				if d := math.Abs(simplex[i][j] - simplex[0][j]); d > disp {
					disp = d
				}
			}
		}
		if disp < 1e-10 {
			ordenar()
			return simplex[0], valores[0], iter
		}
		centroide := make([]float64, n)
		for i := 0; i < n; i++ {
			for j := 0; j < n; j++ {
				centroide[j] += simplex[i][j] / float64(n)
			}
		}
		reflejado := make([]float64, n)
		for j := range reflejado {
			reflejado[j] = centroide[j] + (centroide[j] - simplex[n][j])
		}
		fr := f(reflejado)
		if fr < valores[0] {
			expandido := make([]float64, n)
			for j := range expandido {
				expandido[j] = centroide[j] + 2*(centroide[j]-simplex[n][j])
			}
			if fe := f(expandido); fe < fr {
				simplex[n], valores[n] = expandido, fe
			} else {
				simplex[n], valores[n] = reflejado, fr
			}
			continue
		}
		if fr < valores[n-1] {
			simplex[n], valores[n] = reflejado, fr
			continue
		}
		contraido := make([]float64, n)
		if fr < valores[n] {
			for j := range contraido {
				contraido[j] = centroide[j] + 0.5*(reflejado[j]-centroide[j])
			}
		} else {
			for j := range contraido {
				contraido[j] = centroide[j] - 0.5*(centroide[j]-simplex[n][j])
			}
		}
		if fc := f(contraido); fc < math.Min(fr, valores[n]) {
			simplex[n], valores[n] = contraido, fc
			continue
		}
		for i := 1; i <= n; i++ {
			for j := 0; j < n; j++ {
				simplex[i][j] = simplex[0][j] + 0.5*(simplex[i][j]-simplex[0][j])
			}
			valores[i] = f(simplex[i])
		}
	}
	ordenar()
	return simplex[0], valores[0], maxIter
}

// gradienteNumerico por diferencias centrales.
func gradienteNumerico(f func([]float64) float64, x []float64) []float64 {
	g := make([]float64, len(x))
	for i := range x {
		h := 1e-6 * math.Max(1, math.Abs(x[i]))
		xp := append([]float64(nil), x...)
		xm := append([]float64(nil), x...)
		xp[i] += h
		xm[i] -= h
		g[i] = (f(xp) - f(xm)) / (2 * h)
	}
	return g
}

// bfgs minimiza f con gradiente numérico y búsqueda de línea backtracking.
func bfgs(f func([]float64) float64, x0 []float64, maxIter int) ([]float64, float64, bool) {
	n := len(x0)
	x := append([]float64(nil), x0...)
	fx := f(x)
	g := gradienteNumerico(f, x)
	H := identidad(n)
	for iter := 0; iter < maxIter; iter++ {
		gn := 0.0
		for _, v := range g {
			gn += v * v
		}
		if math.Sqrt(gn) < 1e-7 {
			return x, fx, true
		}
		dir := multiplicarVector(H, g)
		for i := range dir {
			dir[i] = -dir[i]
		}
		pendiente := 0.0
		for i := range dir {
			pendiente += g[i] * dir[i]
		}
		if pendiente >= 0 {
			H = identidad(n)
			for i := range dir {
				dir[i] = -g[i]
			}
			pendiente = -gn
		}
		paso := 1.0
		var xn []float64
		var fn float64
		aceptado := false
		for ls := 0; ls < 60; ls++ {
			xn = make([]float64, n)
			for i := range xn {
				xn[i] = x[i] + paso*dir[i]
			}
			fn = f(xn)
			if !math.IsNaN(fn) && fn <= fx+1e-4*paso*pendiente {
				aceptado = true
				break
			}
			paso *= 0.5
		}
		if !aceptado {
			return x, fx, false
		}
		gn2 := gradienteNumerico(f, xn)
		s := make([]float64, n)
		yv := make([]float64, n)
		sy := 0.0
		for i := range s {
			s[i] = xn[i] - x[i]
			yv[i] = gn2[i] - g[i]
			sy += s[i] * yv[i]
		}
		if sy > 1e-12 {
			Hy := multiplicarVector(H, yv)
			yHy := 0.0
			for i := range yv {
				yHy += yv[i] * Hy[i]
			}
			for i := 0; i < n; i++ {
				for j := 0; j < n; j++ {
					H[i][j] += ((sy+yHy)*s[i]*s[j])/(sy*sy) - (Hy[i]*s[j]+s[i]*Hy[j])/sy
				}
			}
		}
		x, fx, g = xn, fn, gn2
	}
	return x, fx, false
}
