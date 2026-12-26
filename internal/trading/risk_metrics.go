package trading

// Métricas cuantitativas de riesgo puras y solo-paper (sin red, sin órdenes reales).

import (
	"errors"
	"math"
	"sort"
)

// HistoricalVaR calcula el Value at Risk (VaR) histórico al nivel de confianza alpha
// (por ejemplo, 0.95 o 0.99) usando la convención de pérdida positiva: un retorno
// en la cola de -0.05 devuelve 0.05.
// No modifica el slice de entrada.
func HistoricalVaR(returns []float64, alpha float64) (float64, error) {
	sorted, tailCount, err := validateAndSortTail(returns, alpha)
	if err != nil {
		return 0, err
	}
	return -sorted[tailCount-1], nil
}

// HistoricalCVaR calcula el Conditional Value at Risk (CVaR / Expected Shortfall)
// histórico al nivel de confianza alpha como la pérdida media de los peores casos
// en la cola (1 - alpha), usando la convención de pérdida positiva.
// Por construcción, HistoricalCVaR >= HistoricalVaR para toda entrada válida.
// No modifica el slice de entrada.
func HistoricalCVaR(returns []float64, alpha float64) (float64, error) {
	sorted, tailCount, err := validateAndSortTail(returns, alpha)
	if err != nil {
		return 0, err
	}
	var sum float64
	for i := 0; i < tailCount; i++ {
		sum += sorted[i]
	}
	return -(sum / float64(tailCount)), nil
}

// SharpeAnnualized calcula el ratio de Sharpe anualizado a partir de retornos por
// período, la tasa libre de riesgo por período (rfPerPeriod) y el número de períodos
// por año (periodsPerYear, p. ej. 252 para acciones o 365 para cripto).
// Utiliza la desviación estándar muestral (n - 1).
// Devuelve 0 ante entradas inválidas, menos de 2 retornos o desviación estándar 0.
func SharpeAnnualized(returns []float64, rfPerPeriod float64, periodsPerYear int) float64 {
	n := len(returns)
	if n < 2 || periodsPerYear <= 0 || isInvalidFloat(rfPerPeriod) {
		return 0
	}

	var sumExcess float64
	for _, r := range returns {
		if isInvalidFloat(r) {
			return 0
		}
		sumExcess += r - rfPerPeriod
	}
	meanExcess := sumExcess / float64(n)

	var sumSq float64
	for _, r := range returns {
		d := (r - rfPerPeriod) - meanExcess
		sumSq += d * d
	}
	std := math.Sqrt(sumSq / float64(n-1))
	if std == 0 || isInvalidFloat(std) {
		return 0
	}

	return (meanExcess / std) * math.Sqrt(float64(periodsPerYear))
}

func validateAndSortTail(returns []float64, alpha float64) ([]float64, int, error) {
	if len(returns) == 0 {
		return nil, 0, errors.New("returns vacío")
	}
	if isInvalidFloat(alpha) || alpha <= 0 || alpha >= 1 {
		return nil, 0, errors.New("alpha debe estar en (0, 1)")
	}

	sorted := make([]float64, len(returns))
	for i, r := range returns {
		if isInvalidFloat(r) {
			return nil, 0, errors.New("returns contiene valores no finitos")
		}
		sorted[i] = r
	}
	sort.Float64s(sorted)

	tailCount := int(math.Ceil((1-alpha)*float64(len(sorted)) - 1e-12))
	if tailCount < 1 {
		tailCount = 1
	} else if tailCount > len(sorted) {
		tailCount = len(sorted)
	}
	return sorted, tailCount, nil
}
