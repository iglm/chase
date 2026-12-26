package biz

// Detección de valores atípicos y acotamiento (winsorización) en Go puro.
// Determinista, sin red, sin mutar el slice de entrada.

import (
	"fmt"
	"math"
	"sort"
)

const (
	defaultIQRFactor = 1.5
	defaultMADThresh = 3.5
	madConsistency   = 0.6745 // ≈ Φ⁻¹(0.75), constante estándar de Iglewicz y Hoaglin
)

// OutlierResult contiene los límites calculados y los índices/valores
// atípicos detectados en el orden original del slice de entrada.
type OutlierResult struct {
	Lower   float64
	Upper   float64
	Indices []int
	Values  []float64
}

func sortedFiniteCopy(op string, values []float64) ([]float64, error) {
	if len(values) == 0 {
		return nil, fmt.Errorf("%s: no hay valores", op)
	}
	sorted := make([]float64, len(values))
	for i, v := range values {
		if math.IsNaN(v) || math.IsInf(v, 0) {
			return nil, fmt.Errorf("%s: valor no finito en posición %d", op, i)
		}
		sorted[i] = v
	}
	sort.Float64s(sorted)
	return sorted, nil
}

// percentileSorted calcula el percentil p ∈ [0,1] sobre un slice ya ordenado
// no vacío usando interpolación lineal (tipo 7 / PERCENTILE.INC).
func percentileSorted(sorted []float64, p float64) float64 {
	if len(sorted) == 1 {
		return sorted[0]
	}
	pos := p * float64(len(sorted)-1)
	lo := int(math.Floor(pos))
	hi := int(math.Ceil(pos))
	if lo == hi {
		return sorted[lo]
	}
	return sorted[lo] + (pos-float64(lo))*(sorted[hi]-sorted[lo])
}

// OutliersIQR detecta valores atípicos con cercas de Tukey:
// [Q1 - k*IQR, Q3 + k*IQR]. Si k == 0 usa 1.5 por defecto.
func OutliersIQR(values []float64, k float64) (OutlierResult, error) {
	if k < 0 || math.IsNaN(k) || math.IsInf(k, 0) {
		return OutlierResult{}, fmt.Errorf("iqr: factor k inválido (%v)", k)
	}
	if k == 0 {
		k = defaultIQRFactor
	}
	sorted, err := sortedFiniteCopy("iqr", values)
	if err != nil {
		return OutlierResult{}, err
	}
	q1 := percentileSorted(sorted, 0.25)
	q3 := percentileSorted(sorted, 0.75)
	iqr := q3 - q1
	res := OutlierResult{
		Lower: q1 - k*iqr,
		Upper: q3 + k*iqr,
	}
	for i, v := range values {
		if v < res.Lower || v > res.Upper {
			res.Indices = append(res.Indices, i)
			res.Values = append(res.Values, v)
		}
	}
	return res, nil
}

// OutliersMAD detecta valores atípicos con el puntaje Z modificado de
// Iglewicz y Hoaglin: M_i = 0.6745 * (x_i - mediana) / MAD.
// Si threshold == 0 usa 3.5 por defecto. Cuando MAD == 0 (más de la mitad
// de los datos son iguales), no hay dispersión robusta y no reporta atípicos.
func OutliersMAD(values []float64, threshold float64) (OutlierResult, error) {
	if threshold < 0 || math.IsNaN(threshold) || math.IsInf(threshold, 0) {
		return OutlierResult{}, fmt.Errorf("mad: umbral inválido (%v)", threshold)
	}
	if threshold == 0 {
		threshold = defaultMADThresh
	}
	sorted, err := sortedFiniteCopy("mad", values)
	if err != nil {
		return OutlierResult{}, err
	}
	med := percentileSorted(sorted, 0.5)
	absDevs := make([]float64, len(values))
	for i, v := range values {
		absDevs[i] = math.Abs(v - med)
	}
	sort.Float64s(absDevs)
	mad := percentileSorted(absDevs, 0.5)
	if mad == 0 {
		return OutlierResult{Lower: med, Upper: med}, nil
	}
	halfWidth := threshold * mad / madConsistency
	res := OutlierResult{
		Lower: med - halfWidth,
		Upper: med + halfWidth,
	}
	for i, v := range values {
		z := math.Abs(madConsistency * (v - med) / mad)
		if z > threshold {
			res.Indices = append(res.Indices, i)
			res.Values = append(res.Values, v)
		}
	}
	return res, nil
}

// Winsorize devuelve una copia de values con los valores acotados a los
// percentiles [lowerPct, upperPct] (ambos en [0,1], con lowerPct <= upperPct).
func Winsorize(values []float64, lowerPct, upperPct float64) ([]float64, error) {
	if math.IsNaN(lowerPct) || math.IsNaN(upperPct) ||
		lowerPct < 0 || upperPct > 1 || lowerPct > upperPct {
		return nil, fmt.Errorf("winsorize: percentiles inválidos [%v, %v]", lowerPct, upperPct)
	}
	sorted, err := sortedFiniteCopy("winsorize", values)
	if err != nil {
		return nil, err
	}
	lo := percentileSorted(sorted, lowerPct)
	hi := percentileSorted(sorted, upperPct)
	out := make([]float64, len(values))
	for i, v := range values {
		switch {
		case v < lo:
			out[i] = lo
		case v > hi:
			out[i] = hi
		default:
			out[i] = v
		}
	}
	return out, nil
}
