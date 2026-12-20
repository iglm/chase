package estadistica

import (
	"fmt"
	"math"
	"strings"
)

// OpcionesRegresion ajusta RegresionLinealMultipleConOpciones.
type OpcionesRegresion struct {
	SinIntercepto bool     // no añadir columna de unos
	Nombres       []string // nombres de predictores (sin el intercepto)
}

// ResultadoRegresion es el informe de mínimos cuadrados ordinarios,
// análogo al resumen de statsmodels OLS.
type ResultadoRegresion struct {
	Nombres             []string // "const" primero si hay intercepto
	Coeficientes        []float64
	ErroresEstandar     []float64
	EstadisticosT       []float64
	ValoresP            []float64    // bilaterales
	IntervalosConfianza [][2]float64 // 95 %
	R2                  float64
	R2Ajustado          float64
	F                   float64 // NaN si no hay predictores o ajuste perfecto
	ValorPF             float64
	GLModelo            int // predictores (sin intercepto)
	GLResiduos          int
	N                   int
	Sigma               float64 // error estándar residual sqrt(SSE/GLResiduos)
	SumaCuadradosResid  float64
	SumaCuadradosTotal  float64 // respecto a la media (o a 0 sin intercepto)
	Predichos           []float64
	Residuos            []float64
	ConIntercepto       bool
}

// RegresionLinealSimple ajusta y = a + b·x.
func RegresionLinealSimple(x, y []float64) (*ResultadoRegresion, error) {
	if len(x) != len(y) {
		return nil, ErrLongitudes
	}
	X := make([][]float64, len(x))
	for i, v := range x {
		X[i] = []float64{v}
	}
	return RegresionLinealMultipleConOpciones(X, y, OpcionesRegresion{Nombres: []string{"x"}})
}

// RegresionLinealMultiple ajusta y sobre las columnas de X (filas =
// observaciones) añadiendo intercepto.
func RegresionLinealMultiple(X [][]float64, y []float64) (*ResultadoRegresion, error) {
	return RegresionLinealMultipleConOpciones(X, y, OpcionesRegresion{})
}

// RegresionLinealMultipleConOpciones resuelve las ecuaciones normales
// (XᵀX)β = Xᵀy por Gauss-Jordan con pivoteo parcial, obteniendo también
// (XᵀX)⁻¹ para los errores estándar.
func RegresionLinealMultipleConOpciones(X [][]float64, y []float64, op OpcionesRegresion) (*ResultadoRegresion, error) {
	n := len(y)
	if n == 0 || len(X) != n {
		return nil, ErrLongitudes
	}
	if err := validar(y, 1); err != nil {
		return nil, err
	}
	k := len(X[0]) // predictores
	for i, fila := range X {
		if len(fila) != k {
			return nil, fmt.Errorf("%w: fila %d tiene %d columnas, esperadas %d", ErrLongitudes, i, len(fila), k)
		}
		if err := validar(fila, 0); err != nil && k > 0 {
			return nil, err
		}
	}
	if k == 0 && op.SinIntercepto {
		return nil, ErrInsuficiente
	}
	p := k
	if !op.SinIntercepto {
		p++
	}
	if n <= p {
		return nil, fmt.Errorf("%w: n=%d debe superar parámetros=%d para inferencia", ErrInsuficiente, n, p)
	}
	// Matriz de diseño.
	D := make([][]float64, n)
	for i := range X {
		fila := make([]float64, 0, p)
		if !op.SinIntercepto {
			fila = append(fila, 1)
		}
		fila = append(fila, X[i]...)
		D[i] = fila
	}
	// Ecuaciones normales.
	xtx := make([][]float64, p)
	xty := make([]float64, p)
	for i := 0; i < p; i++ {
		xtx[i] = make([]float64, p)
		for j := 0; j < p; j++ {
			s := 0.0
			for r := 0; r < n; r++ {
				s += D[r][i] * D[r][j]
			}
			xtx[i][j] = s
		}
		for r := 0; r < n; r++ {
			xty[i] += D[r][i] * y[r]
		}
	}
	inv, err := invertirConPivoteo(xtx)
	if err != nil {
		return nil, err
	}
	beta := make([]float64, p)
	for i := 0; i < p; i++ {
		for j := 0; j < p; j++ {
			beta[i] += inv[i][j] * xty[j]
		}
	}
	res := &ResultadoRegresion{
		N: n, GLModelo: k, GLResiduos: n - p,
		Coeficientes: beta, ConIntercepto: !op.SinIntercepto,
		Predichos: make([]float64, n), Residuos: make([]float64, n),
	}
	// Nombres.
	if !op.SinIntercepto {
		res.Nombres = append(res.Nombres, "const")
	}
	for j := 0; j < k; j++ {
		nombre := fmt.Sprintf("x%d", j+1)
		if j < len(op.Nombres) && op.Nombres[j] != "" {
			nombre = op.Nombres[j]
		}
		res.Nombres = append(res.Nombres, nombre)
	}
	// Ajuste y sumas de cuadrados.
	mediaY, _ := Media(y)
	var sse, sst float64
	for i := 0; i < n; i++ {
		pred := 0.0
		for j := 0; j < p; j++ {
			pred += D[i][j] * beta[j]
		}
		res.Predichos[i] = pred
		res.Residuos[i] = y[i] - pred
		sse += res.Residuos[i] * res.Residuos[i]
		if op.SinIntercepto {
			sst += y[i] * y[i]
		} else {
			d := y[i] - mediaY
			sst += d * d
		}
	}
	res.SumaCuadradosResid = sse
	res.SumaCuadradosTotal = sst
	glRes := float64(res.GLResiduos)
	sigma2 := sse / glRes
	res.Sigma = math.Sqrt(sigma2)
	if sst > 0 {
		res.R2 = 1 - sse/sst
		// R² ajustado estilo statsmodels.
		glTot := float64(n - 1)
		if op.SinIntercepto {
			glTot = float64(n)
		}
		res.R2Ajustado = 1 - (1-res.R2)*glTot/glRes
	}
	// Errores estándar, t, p, IC 95 %.
	tCrit, _ := CuantilT(0.975, glRes)
	res.ErroresEstandar = make([]float64, p)
	res.EstadisticosT = make([]float64, p)
	res.ValoresP = make([]float64, p)
	res.IntervalosConfianza = make([][2]float64, p)
	for j := 0; j < p; j++ {
		varianza := sigma2 * inv[j][j]
		se := math.Sqrt(math.Max(varianza, 0))
		res.ErroresEstandar[j] = se
		if se > 0 {
			t := beta[j] / se
			res.EstadisticosT[j] = t
			pv, _ := ValorPBilateralT(t, glRes)
			res.ValoresP[j] = pv
		} else {
			res.EstadisticosT[j] = math.NaN()
			res.ValoresP[j] = math.NaN()
		}
		res.IntervalosConfianza[j] = [2]float64{beta[j] - tCrit*se, beta[j] + tCrit*se}
	}
	// F global: ((SST-SSE)/k) / (SSE/GLResiduos).
	res.F, res.ValorPF = math.NaN(), math.NaN()
	if k > 0 && sse > 0 {
		res.F = ((sst - sse) / float64(k)) / sigma2
		if res.F < 0 {
			res.F = 0
		}
		pf, err := SupervivenciaF(res.F, float64(k), glRes)
		if err == nil {
			res.ValorPF = pf
		}
	}
	return res, nil
}

// invertirConPivoteo invierte una matriz cuadrada por Gauss-Jordan con
// pivoteo parcial. Devuelve ErrSingular si algún pivote es ~0 en escala
// relativa a la mayor magnitud de la matriz.
func invertirConPivoteo(a [][]float64) ([][]float64, error) {
	n := len(a)
	// Matriz aumentada [a | I].
	m := make([][]float64, n)
	escala := 0.0
	for i := 0; i < n; i++ {
		m[i] = make([]float64, 2*n)
		copy(m[i], a[i])
		m[i][n+i] = 1
		for j := 0; j < n; j++ {
			if v := math.Abs(a[i][j]); v > escala {
				escala = v
			}
		}
	}
	if escala == 0 {
		return nil, ErrSingular
	}
	for col := 0; col < n; col++ {
		// Pivoteo parcial: mayor |valor| en la columna desde col.
		piv := col
		for r := col + 1; r < n; r++ {
			if math.Abs(m[r][col]) > math.Abs(m[piv][col]) {
				piv = r
			}
		}
		if math.Abs(m[piv][col]) <= 1e-12*escala {
			return nil, ErrSingular
		}
		m[col], m[piv] = m[piv], m[col]
		div := m[col][col]
		for j := 0; j < 2*n; j++ {
			m[col][j] /= div
		}
		for r := 0; r < n; r++ {
			if r == col {
				continue
			}
			factor := m[r][col]
			if factor == 0 {
				continue
			}
			for j := 0; j < 2*n; j++ {
				m[r][j] -= factor * m[col][j]
			}
		}
	}
	inv := make([][]float64, n)
	for i := 0; i < n; i++ {
		inv[i] = append([]float64(nil), m[i][n:]...)
	}
	return inv, nil
}

// Informe devuelve un resumen textual estilo statsmodels OLS.
func (r *ResultadoRegresion) Informe() string {
	var b strings.Builder
	fmt.Fprintf(&b, "OLS  n=%d  GL modelo=%d  GL residuos=%d\n", r.N, r.GLModelo, r.GLResiduos)
	fmt.Fprintf(&b, "R²=%.6f  R² ajustado=%.6f  F=%.6f  Prob(F)=%.6g  sigma=%.6f\n",
		r.R2, r.R2Ajustado, r.F, r.ValorPF, r.Sigma)
	fmt.Fprintf(&b, "%-16s %12s %12s %10s %12s %26s\n", "", "coef", "err.est.", "t", "P>|t|", "[0.025   0.975]")
	for j, nombre := range r.Nombres {
		fmt.Fprintf(&b, "%-16s %12.6f %12.6f %10.4f %12.6g   [%10.6f %10.6f]\n",
			nombre, r.Coeficientes[j], r.ErroresEstandar[j], r.EstadisticosT[j],
			r.ValoresP[j], r.IntervalosConfianza[j][0], r.IntervalosConfianza[j][1])
	}
	return b.String()
}
