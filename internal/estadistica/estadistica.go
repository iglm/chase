// Package estadistica implementa estadística descriptiva e inferencial
// usando únicamente la biblioteca estándar de Go, sin cgo.
//
// Convenciones declaradas:
//   - Percentil usa interpolación lineal tipo 7 (la de NumPy por defecto):
//     rango = p/100*(n-1) sobre los datos ordenados.
//   - Varianza/Desviacion sin sufijo son muestrales (denominador n-1);
//     las variantes Poblacional usan denominador n.
//   - Asimetria es el coeficiente ajustado de Fisher-Pearson G1
//     (equivalente a scipy.stats.skew con bias=False).
//   - Todos los valores p de pruebas t son bilaterales.
package estadistica

import (
	"errors"
	"fmt"
	"math"
	"sort"
)

var (
	ErrVacio        = errors.New("estadistica: datos vacíos")
	ErrLongitudes   = errors.New("estadistica: longitudes distintas")
	ErrInsuficiente = errors.New("estadistica: datos insuficientes")
	ErrSingular     = errors.New("estadistica: matriz singular (colinealidad o datos degenerados)")
	ErrParametro    = errors.New("estadistica: parámetro fuera de rango")
)

func validar(x []float64, minimo int) error {
	if len(x) == 0 {
		return ErrVacio
	}
	if len(x) < minimo {
		return fmt.Errorf("%w: se necesitan al menos %d, hay %d", ErrInsuficiente, minimo, len(x))
	}
	for _, v := range x {
		if math.IsNaN(v) || math.IsInf(v, 0) {
			return fmt.Errorf("%w: valor no finito %v", ErrParametro, v)
		}
	}
	return nil
}

func ordenado(x []float64) []float64 {
	s := make([]float64, len(x))
	copy(s, x)
	sort.Float64s(s)
	return s
}

// Media devuelve la media aritmética.
func Media(x []float64) (float64, error) {
	if err := validar(x, 1); err != nil {
		return 0, err
	}
	// Suma de Kahan para estabilidad numérica.
	suma, c := 0.0, 0.0
	for _, v := range x {
		y := v - c
		t := suma + y
		c = (t - suma) - y
		suma = t
	}
	return suma / float64(len(x)), nil
}

// Mediana devuelve la mediana (percentil 50, tipo 7).
func Mediana(x []float64) (float64, error) { return Percentil(x, 50) }

// Moda devuelve todos los valores con frecuencia máxima, ordenados.
// Si todos los valores son únicos devuelve todos (como statistics.multimode).
func Moda(x []float64) ([]float64, error) {
	if err := validar(x, 1); err != nil {
		return nil, err
	}
	frec := make(map[float64]int, len(x))
	maxF := 0
	for _, v := range x {
		frec[v]++
		if frec[v] > maxF {
			maxF = frec[v]
		}
	}
	var modas []float64
	for v, f := range frec {
		if f == maxF {
			modas = append(modas, v)
		}
	}
	sort.Float64s(modas)
	return modas, nil
}

// Percentil devuelve el percentil p (0..100) con interpolación lineal tipo 7.
func Percentil(x []float64, p float64) (float64, error) {
	if err := validar(x, 1); err != nil {
		return 0, err
	}
	if p < 0 || p > 100 || math.IsNaN(p) {
		return 0, fmt.Errorf("%w: percentil %v fuera de [0,100]", ErrParametro, p)
	}
	s := ordenado(x)
	if len(s) == 1 {
		return s[0], nil
	}
	rango := p / 100 * float64(len(s)-1)
	bajo := int(math.Floor(rango))
	alto := int(math.Ceil(rango))
	if bajo == alto {
		return s[bajo], nil
	}
	frac := rango - float64(bajo)
	return s[bajo]*(1-frac) + s[alto]*frac, nil
}

// Cuartiles devuelve Q1, Q2 (mediana) y Q3.
func Cuartiles(x []float64) (q1, q2, q3 float64, err error) {
	if q1, err = Percentil(x, 25); err != nil {
		return
	}
	if q2, err = Percentil(x, 50); err != nil {
		return
	}
	q3, err = Percentil(x, 75)
	return
}

// RangoIntercuartilico devuelve Q3-Q1.
func RangoIntercuartilico(x []float64) (float64, error) {
	q1, _, q3, err := Cuartiles(x)
	return q3 - q1, err
}

func sumaCuadradosDesviaciones(x []float64) (media, ssd float64, err error) {
	media, err = Media(x)
	if err != nil {
		return
	}
	for _, v := range x {
		d := v - media
		ssd += d * d
	}
	return
}

// VarianzaMuestral usa denominador n-1.
func VarianzaMuestral(x []float64) (float64, error) {
	if err := validar(x, 2); err != nil {
		return 0, err
	}
	_, ssd, err := sumaCuadradosDesviaciones(x)
	if err != nil {
		return 0, err
	}
	return ssd / float64(len(x)-1), nil
}

// Varianza es alias de VarianzaMuestral.
func Varianza(x []float64) (float64, error) { return VarianzaMuestral(x) }

// VarianzaPoblacional usa denominador n.
func VarianzaPoblacional(x []float64) (float64, error) {
	if err := validar(x, 1); err != nil {
		return 0, err
	}
	_, ssd, err := sumaCuadradosDesviaciones(x)
	if err != nil {
		return 0, err
	}
	return ssd / float64(len(x)), nil
}

// DesviacionMuestral es la raíz de la varianza muestral.
func DesviacionMuestral(x []float64) (float64, error) {
	v, err := VarianzaMuestral(x)
	return math.Sqrt(v), err
}

// Desviacion es alias de DesviacionMuestral.
func Desviacion(x []float64) (float64, error) { return DesviacionMuestral(x) }

// DesviacionPoblacional es la raíz de la varianza poblacional.
func DesviacionPoblacional(x []float64) (float64, error) {
	v, err := VarianzaPoblacional(x)
	return math.Sqrt(v), err
}

// Asimetria devuelve el coeficiente ajustado de Fisher-Pearson G1.
// Requiere n>=3 y varianza > 0.
func Asimetria(x []float64) (float64, error) {
	if err := validar(x, 3); err != nil {
		return 0, err
	}
	media, err := Media(x)
	if err != nil {
		return 0, err
	}
	var m2, m3 float64
	for _, v := range x {
		d := v - media
		m2 += d * d
		m3 += d * d * d
	}
	n := float64(len(x))
	m2 /= n
	m3 /= n
	if m2 == 0 {
		return 0, ErrSingular
	}
	g1 := m3 / math.Pow(m2, 1.5)
	return g1 * math.Sqrt(n*(n-1)) / (n - 2), nil
}

// CovarianzaMuestral usa denominador n-1.
func CovarianzaMuestral(x, y []float64) (float64, error) {
	if len(x) != len(y) {
		return 0, ErrLongitudes
	}
	if err := validar(x, 2); err != nil {
		return 0, err
	}
	if err := validar(y, 2); err != nil {
		return 0, err
	}
	mx, _ := Media(x)
	my, _ := Media(y)
	var s float64
	for i := range x {
		s += (x[i] - mx) * (y[i] - my)
	}
	return s / float64(len(x)-1), nil
}

// CorrelacionPearson devuelve r de Pearson.
func CorrelacionPearson(x, y []float64) (float64, error) {
	if len(x) != len(y) {
		return 0, ErrLongitudes
	}
	if err := validar(x, 2); err != nil {
		return 0, err
	}
	if err := validar(y, 2); err != nil {
		return 0, err
	}
	mx, _ := Media(x)
	my, _ := Media(y)
	var sxy, sxx, syy float64
	for i := range x {
		dx, dy := x[i]-mx, y[i]-my
		sxy += dx * dy
		sxx += dx * dx
		syy += dy * dy
	}
	if sxx == 0 || syy == 0 {
		return 0, ErrSingular
	}
	return sxy / math.Sqrt(sxx*syy), nil
}

// rangos asigna rangos promedio (1-based) ante empates.
func rangos(x []float64) []float64 {
	idx := make([]int, len(x))
	for i := range idx {
		idx[i] = i
	}
	sort.Slice(idx, func(a, b int) bool { return x[idx[a]] < x[idx[b]] })
	r := make([]float64, len(x))
	for i := 0; i < len(idx); {
		j := i
		for j+1 < len(idx) && x[idx[j+1]] == x[idx[i]] {
			j++
		}
		prom := float64(i+j)/2 + 1
		for k := i; k <= j; k++ {
			r[idx[k]] = prom
		}
		i = j + 1
	}
	return r
}

// CorrelacionSpearman devuelve rho de Spearman (Pearson sobre rangos promedio).
func CorrelacionSpearman(x, y []float64) (float64, error) {
	if len(x) != len(y) {
		return 0, ErrLongitudes
	}
	if err := validar(x, 2); err != nil {
		return 0, err
	}
	if err := validar(y, 2); err != nil {
		return 0, err
	}
	return CorrelacionPearson(rangos(x), rangos(y))
}

// Resumen agrupa las descriptivas básicas de una muestra.
type Resumen struct {
	N                 int
	Media, Mediana    float64
	Modas             []float64
	Q1, Q3, RIC       float64
	Minimo, Maximo    float64
	VarianzaMuestral  float64
	DesviacionMuestra float64
	Asimetria         float64 // NaN si n<3 o varianza nula
}

// Describir calcula el Resumen de x.
func Describir(x []float64) (Resumen, error) {
	if err := validar(x, 1); err != nil {
		return Resumen{}, err
	}
	s := ordenado(x)
	r := Resumen{N: len(x), Minimo: s[0], Maximo: s[len(s)-1], Asimetria: math.NaN()}
	var err error
	if r.Media, err = Media(x); err != nil {
		return r, err
	}
	if r.Mediana, err = Mediana(x); err != nil {
		return r, err
	}
	if r.Modas, err = Moda(x); err != nil {
		return r, err
	}
	if r.Q1, _, r.Q3, err = Cuartiles(x); err != nil {
		return r, err
	}
	r.RIC = r.Q3 - r.Q1
	if len(x) >= 2 {
		if r.VarianzaMuestral, err = VarianzaMuestral(x); err != nil {
			return r, err
		}
		r.DesviacionMuestra = math.Sqrt(r.VarianzaMuestral)
	}
	if a, errA := Asimetria(x); errA == nil {
		r.Asimetria = a
	}
	return r, nil
}
