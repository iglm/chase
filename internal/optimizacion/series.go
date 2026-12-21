package optimizacion

import (
	"fmt"
	"math"
	"sort"
)

// --- Capacidad 45: Holt-Winters aditivo ------------------------------------

// HoltWintersResult es el ajuste de Holt-Winters aditivo con tendencia
// lineal y estacionalidad aditiva (con period == 1 se reduce al método
// lineal de Holt, sin componente estacional).
type HoltWintersResult struct {
	Alpha    float64   // suavizado del nivel, en (0,1)
	Beta     float64   // suavizado de la tendencia, en (0,1)
	Gamma    float64   // suavizado estacional, en (0,1); 0 si period == 1
	Level    float64   // nivel al final de la serie
	Trend    float64   // tendencia por paso al final de la serie
	Seasonal []float64 // índices estacionales aditivos, longitud period
	SSE      float64   // suma de errores cuadráticos a un paso (desde t=period)
	Forecast []float64 // pronóstico de los próximos horizon pasos
}

// HoltWinters ajusta Holt-Winters aditivo buscando (alpha, beta, gamma) en
// la rejilla determinista 0.05, 0.10, …, 0.95 que minimiza la suma de
// errores cuadráticos de pronóstico a un paso; en empate gana la tupla
// lexicográficamente menor. Inicialización: nivel = media del primer
// periodo, tendencia = (media del segundo periodo − media del primero) /
// period, estacional[i] = y[i] − nivel. La recursión corre desde t=period.
//
// Alcance declarado: solo la forma aditiva (sin multiplicativa ni tendencia
// amortiguada, a diferencia de statsmodels), rejilla acotada en vez de
// optimización continua, y se exigen al menos dos periodos completos
// (o 3 puntos si period == 1). Es la herramienta para precio de café y
// demanda estacional con series cortas y regulares, sin huecos.
func HoltWinters(series []float64, period, horizon int) (HoltWintersResult, error) {
	if period < 1 {
		return HoltWintersResult{}, fmt.Errorf("period debe ser >= 1, no %d", period)
	}
	if horizon < 1 {
		return HoltWintersResult{}, fmt.Errorf("horizon debe ser >= 1, no %d", horizon)
	}
	minLen := 2 * period
	if period == 1 {
		minLen = 3
	}
	if len(series) < minLen {
		return HoltWintersResult{}, fmt.Errorf("serie de %d puntos; se necesitan al menos %d para periodo %d", len(series), minLen, period)
	}
	if err := checkFiniteSlice("series", series); err != nil {
		return HoltWintersResult{}, err
	}

	best := HoltWintersResult{SSE: math.Inf(1)}
	grid := make([]float64, 0, 19)
	for i := 1; i <= 19; i++ {
		grid = append(grid, float64(i)*0.05)
	}
	gammas := grid
	if period == 1 {
		gammas = []float64{0}
	}
	for _, a := range grid {
		for _, b := range grid {
			for _, g := range gammas {
				r := holtWintersRun(series, period, horizon, a, b, g)
				if r.SSE < best.SSE-1e-12 {
					best = r
				}
			}
		}
	}
	return best, nil
}

func holtWintersRun(y []float64, period, horizon int, alpha, beta, gamma float64) HoltWintersResult {
	n := len(y)
	level := mean(y[:period])
	var trend float64
	if period == 1 {
		trend = y[1] - y[0]
	} else {
		trend = (mean(y[period:2*period]) - level) / float64(period)
	}
	seasonal := make([]float64, period)
	if period > 1 {
		for i := 0; i < period; i++ {
			seasonal[i] = y[i] - level
		}
	}
	sse := 0.0
	for t := period; t < n; t++ {
		s := seasonal[t%period]
		err := y[t] - (level + trend + s)
		sse += err * err
		newLevel := alpha*(y[t]-s) + (1-alpha)*(level+trend)
		newTrend := beta*(newLevel-level) + (1-beta)*trend
		if period > 1 {
			seasonal[t%period] = gamma*(y[t]-newLevel) + (1-gamma)*s
		}
		level, trend = newLevel, newTrend
	}
	forecast := make([]float64, horizon)
	for h := 1; h <= horizon; h++ {
		forecast[h-1] = level + float64(h)*trend + seasonal[(n+h-1)%period]
	}
	return HoltWintersResult{
		Alpha: alpha, Beta: beta, Gamma: gamma,
		Level: level, Trend: trend, Seasonal: seasonal,
		SSE: sse, Forecast: forecast,
	}
}

func mean(xs []float64) float64 {
	s := 0.0
	for _, x := range xs {
		s += x
	}
	return s / float64(len(xs))
}

// --- Capacidad 47: anomalías en series -------------------------------------

// AnomalyResult trae los índices marcados y la puntuación robusta de cada
// punto (z modificado de Iglewicz–Hoaglin: 0.6745·(x−mediana)/MAD).
type AnomalyResult struct {
	Indices []int     // índices con |score| > threshold, en orden creciente
	Scores  []float64 // z modificado de cada punto (o de cada residuo estacional)
	Median  float64   // mediana usada como centro (de la serie o de los residuos)
	MAD     float64   // desviación absoluta mediana
}

// DetectAnomalies marca puntos atípicos con mediana y MAD, robustos frente
// a los propios atípicos. threshold <= 0 usa el valor clásico 3.5. Si
// MAD == 0 (más de la mitad de los puntos iguales a la mediana), todo punto
// distinto de la mediana se marca con score ±Inf.
//
// Alcance declarado: detección puntual global, sin modelo de tendencia; para
// series estacionales usar DetectSeasonalAnomalies. No es un detector de
// cambios de nivel ni de anomalías colectivas (subsecuencias).
func DetectAnomalies(series []float64, threshold float64) (AnomalyResult, error) {
	if len(series) == 0 {
		return AnomalyResult{}, errEmpty
	}
	if err := checkFiniteSlice("series", series); err != nil {
		return AnomalyResult{}, err
	}
	if threshold <= 0 {
		threshold = 3.5
	}
	return robustAnomalies(series, threshold), nil
}

// DetectSeasonalAnomalies resta a cada punto la mediana de su fase
// estacional (t mod period) y aplica el mismo criterio robusto a los
// residuos, de modo que un pico normal de cosecha no se marca y un pico
// fuera de temporada sí. Exige al menos dos periodos completos.
func DetectSeasonalAnomalies(series []float64, period int, threshold float64) (AnomalyResult, error) {
	if period < 1 {
		return AnomalyResult{}, fmt.Errorf("period debe ser >= 1, no %d", period)
	}
	if len(series) < 2*period {
		return AnomalyResult{}, fmt.Errorf("serie de %d puntos; se necesitan al menos %d para periodo %d", len(series), 2*period, period)
	}
	if err := checkFiniteSlice("series", series); err != nil {
		return AnomalyResult{}, err
	}
	if threshold <= 0 {
		threshold = 3.5
	}
	phaseMedian := make([]float64, period)
	for p := 0; p < period; p++ {
		var vals []float64
		for t := p; t < len(series); t += period {
			vals = append(vals, series[t])
		}
		phaseMedian[p] = median(vals)
	}
	residuals := make([]float64, len(series))
	for t, x := range series {
		residuals[t] = x - phaseMedian[t%period]
	}
	return robustAnomalies(residuals, threshold), nil
}

func robustAnomalies(xs []float64, threshold float64) AnomalyResult {
	med := median(xs)
	devs := make([]float64, len(xs))
	for i, x := range xs {
		devs[i] = math.Abs(x - med)
	}
	mad := median(devs)
	scores := make([]float64, len(xs))
	var indices []int
	for i, x := range xs {
		var s float64
		if mad == 0 {
			switch {
			case x > med:
				s = math.Inf(1)
			case x < med:
				s = math.Inf(-1)
			}
		} else {
			s = 0.6745 * (x - med) / mad
		}
		scores[i] = s
		if math.Abs(s) > threshold {
			indices = append(indices, i)
		}
	}
	if indices == nil {
		indices = []int{}
	}
	return AnomalyResult{Indices: indices, Scores: scores, Median: med, MAD: mad}
}

func median(xs []float64) float64 {
	sorted := append([]float64(nil), xs...)
	sort.Float64s(sorted)
	m := len(sorted) / 2
	if len(sorted)%2 == 1 {
		return sorted[m]
	}
	return (sorted[m-1] + sorted[m]) / 2
}
