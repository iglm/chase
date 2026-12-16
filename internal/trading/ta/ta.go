// Package ta implementa indicadores de análisis técnico en Go puro
// (solo biblioteca estándar), pensados para el escáner/vigía local de Chase.
//
// Convenciones de todas las series devueltas:
//   - Tienen la misma longitud que la entrada (alineadas por índice).
//   - Las posiciones de calentamiento (warmup), donde aún no hay datos
//     suficientes, valen math.NaN().
//   - Un periodo inválido (<= 0) o mayor que los datos disponibles produce
//     una serie completa de NaN, nunca un panic.
//
// RSI, ATR y ADX usan el suavizado de Wilder. ATR y ADX siembran su primer
// valor como lo hace TA-Lib: el ATR de periodo p aparece por primera vez en
// el índice p (promedio de los p rangos verdaderos de las velas 1..p) y el
// ADX de periodo p en el índice 2p-1.
package ta

import (
	"math"
	"sort"
	"strings"

	"github.com/iglm/chase/internal/trading/broker"
)

// ---------------------------------------------------------------------------
// Utilidades internas
// ---------------------------------------------------------------------------

func nanSlice(n int) []float64 {
	out := make([]float64, n)
	for i := range out {
		out[i] = math.NaN()
	}
	return out
}

func closes(candles []broker.Candle) []float64 {
	out := make([]float64, len(candles))
	for i, c := range candles {
		out[i] = c.Close
	}
	return out
}

func volumes(candles []broker.Candle) []float64 {
	out := make([]float64, len(candles))
	for i, c := range candles {
		out[i] = c.Volume
	}
	return out
}

// lastValid devuelve el último valor finito de la serie, o 0 si no hay
// ninguno. Es la pieza NaN-safe que usa Analyze.
func lastValid(series []float64) float64 {
	for i := len(series) - 1; i >= 0; i-- {
		if !math.IsNaN(series[i]) && !math.IsInf(series[i], 0) {
			return series[i]
		}
	}
	return 0
}

// trueRange es el rango verdadero de la vela i (i >= 1 usa el cierre previo).
func trueRange(candles []broker.Candle, i int) float64 {
	c := candles[i]
	tr := c.High - c.Low
	if i > 0 {
		prevClose := candles[i-1].Close
		tr = math.Max(tr, math.Abs(c.High-prevClose))
		tr = math.Max(tr, math.Abs(c.Low-prevClose))
	}
	return tr
}

// ---------------------------------------------------------------------------
// Medias móviles
// ---------------------------------------------------------------------------

// SMA es la media móvil simple de periodo period, alineada con values y con
// NaN en las primeras period-1 posiciones.
func SMA(values []float64, period int) []float64 {
	out := nanSlice(len(values))
	if period <= 0 || period > len(values) {
		return out
	}
	sum := 0.0
	for i, v := range values {
		sum += v
		if i >= period {
			sum -= values[i-period]
		}
		if i >= period-1 {
			out[i] = sum / float64(period)
		}
	}
	return out
}

// EMA es la media móvil exponencial de periodo period, sembrada con la SMA
// de los primeros period valores en el índice period-1 y con factor
// k = 2/(period+1). NaN en el warmup.
func EMA(values []float64, period int) []float64 {
	out := nanSlice(len(values))
	if period <= 0 || period > len(values) {
		return out
	}
	if period == 1 {
		copy(out, values)
		return out
	}
	sum := 0.0
	for i := 0; i < period; i++ {
		sum += values[i]
	}
	prev := sum / float64(period)
	out[period-1] = prev
	k := 2.0 / float64(period+1)
	for i := period; i < len(values); i++ {
		prev = values[i]*k + prev*(1-k)
		out[i] = prev
	}
	return out
}

// WMA es la media móvil ponderada linealmente (pesos 1..period, el peso
// mayor para el valor más reciente), alineada y con NaN en el warmup.
func WMA(values []float64, period int) []float64 {
	out := nanSlice(len(values))
	if period <= 0 || period > len(values) {
		return out
	}
	denom := float64(period*(period+1)) / 2
	for i := period - 1; i < len(values); i++ {
		sum := 0.0
		for j := 0; j < period; j++ {
			sum += values[i-period+1+j] * float64(j+1)
		}
		out[i] = sum / denom
	}
	return out
}

// ---------------------------------------------------------------------------
// RSI (Wilder)
// ---------------------------------------------------------------------------

// RSI es el índice de fuerza relativa de Wilder sobre los cierres. El primer
// valor aparece en el índice period. Una serie plana da 50, una que solo
// sube da 100 y una que solo baja da 0.
func RSI(candles []broker.Candle, period int) []float64 {
	out := nanSlice(len(candles))
	if period <= 0 || len(candles) <= period {
		return out
	}
	gain, loss := 0.0, 0.0
	for i := 1; i <= period; i++ {
		diff := candles[i].Close - candles[i-1].Close
		if diff > 0 {
			gain += diff
		} else {
			loss -= diff
		}
	}
	avgGain := gain / float64(period)
	avgLoss := loss / float64(period)
	out[period] = rsiFromAverages(avgGain, avgLoss)
	for i := period + 1; i < len(candles); i++ {
		diff := candles[i].Close - candles[i-1].Close
		g, l := 0.0, 0.0
		if diff > 0 {
			g = diff
		} else {
			l = -diff
		}
		avgGain = (avgGain*float64(period-1) + g) / float64(period)
		avgLoss = (avgLoss*float64(period-1) + l) / float64(period)
		out[i] = rsiFromAverages(avgGain, avgLoss)
	}
	return out
}

func rsiFromAverages(avgGain, avgLoss float64) float64 {
	if avgLoss == 0 {
		if avgGain == 0 {
			return 50
		}
		return 100
	}
	rs := avgGain / avgLoss
	return 100 - 100/(1+rs)
}

// ---------------------------------------------------------------------------
// MACD
// ---------------------------------------------------------------------------

// MACD devuelve la línea MACD (EMA rápida menos EMA lenta sobre cierres), la
// línea de señal (EMA de periodo signal sobre la línea MACD, sembrada con su
// SMA) y el histograma (MACD menos señal). Todo alineado, NaN en warmup:
// la línea MACD nace en el índice slow-1 y la señal en slow+signal-2.
func MACD(candles []broker.Candle, fast, slow, signal int) (macd, signalLine, hist []float64) {
	n := len(candles)
	macd = nanSlice(n)
	signalLine = nanSlice(n)
	hist = nanSlice(n)
	if fast <= 0 || slow <= 0 || signal <= 0 || fast >= slow {
		return macd, signalLine, hist
	}
	cls := closes(candles)
	emaFast := EMA(cls, fast)
	emaSlow := EMA(cls, slow)
	for i := slow - 1; i < n; i++ {
		macd[i] = emaFast[i] - emaSlow[i]
	}
	// Señal: EMA sobre el tramo válido de la línea MACD.
	start := slow - 1
	if start+signal > n {
		return macd, signalLine, hist
	}
	sum := 0.0
	for i := start; i < start+signal; i++ {
		sum += macd[i]
	}
	prev := sum / float64(signal)
	signalLine[start+signal-1] = prev
	k := 2.0 / float64(signal+1)
	for i := start + signal; i < n; i++ {
		prev = macd[i]*k + prev*(1-k)
		signalLine[i] = prev
	}
	for i := range hist {
		if !math.IsNaN(macd[i]) && !math.IsNaN(signalLine[i]) {
			hist[i] = macd[i] - signalLine[i]
		}
	}
	return macd, signalLine, hist
}

// ---------------------------------------------------------------------------
// Bandas de Bollinger
// ---------------------------------------------------------------------------

// Bollinger devuelve las bandas superior, media e inferior: SMA de periodo
// period sobre cierres ± mult desviaciones estándar poblacionales de la
// ventana. NaN en el warmup.
func Bollinger(candles []broker.Candle, period int, mult float64) (upper, mid, lower []float64) {
	n := len(candles)
	upper = nanSlice(n)
	mid = nanSlice(n)
	lower = nanSlice(n)
	if period <= 0 || period > n {
		return upper, mid, lower
	}
	cls := closes(candles)
	mid = SMA(cls, period)
	for i := period - 1; i < n; i++ {
		varSum := 0.0
		for j := i - period + 1; j <= i; j++ {
			d := cls[j] - mid[i]
			varSum += d * d
		}
		sd := math.Sqrt(varSum / float64(period))
		upper[i] = mid[i] + mult*sd
		lower[i] = mid[i] - mult*sd
	}
	return upper, mid, lower
}

// ---------------------------------------------------------------------------
// ATR (Wilder), VWAP, Stochastic, ADX, volumen relativo
// ---------------------------------------------------------------------------

// ATR es el rango verdadero medio de Wilder. El primer valor aparece en el
// índice period (promedio de los rangos verdaderos de las velas 1..period)
// y luego se suaviza con Wilder: ATR = (ATRprev*(period-1) + TR) / period.
func ATR(candles []broker.Candle, period int) []float64 {
	out := nanSlice(len(candles))
	if period <= 0 || len(candles) <= period {
		return out
	}
	sum := 0.0
	for i := 1; i <= period; i++ {
		sum += trueRange(candles, i)
	}
	prev := sum / float64(period)
	out[period] = prev
	for i := period + 1; i < len(candles); i++ {
		prev = (prev*float64(period-1) + trueRange(candles, i)) / float64(period)
		out[i] = prev
	}
	return out
}

// VWAP es el precio medio ponderado por volumen acumulado desde la primera
// vela, con precio típico (High+Low+Close)/3. Si el volumen acumulado es
// cero (pasa en forex e índices sin volumen real), cae al promedio acumulado
// del precio típico para seguir siendo útil en el escáner.
func VWAP(candles []broker.Candle) []float64 {
	out := nanSlice(len(candles))
	cumPV, cumVol, cumTypical := 0.0, 0.0, 0.0
	for i, c := range candles {
		typical := (c.High + c.Low + c.Close) / 3
		cumPV += typical * c.Volume
		cumVol += c.Volume
		cumTypical += typical
		if cumVol > 0 {
			out[i] = cumPV / cumVol
		} else {
			out[i] = cumTypical / float64(i+1)
		}
	}
	return out
}

// Stochastic devuelve %K (posición del cierre dentro del rango de las
// últimas k velas, 0-100) y %D (SMA de periodo d sobre %K). Un rango plano
// da %K = 50 (neutral). NaN en el warmup.
func Stochastic(candles []broker.Candle, k, d int) (kLine, dLine []float64) {
	n := len(candles)
	kLine = nanSlice(n)
	dLine = nanSlice(n)
	if k <= 0 || d <= 0 || k > n {
		return kLine, dLine
	}
	for i := k - 1; i < n; i++ {
		hh, ll := candles[i].High, candles[i].Low
		for j := i - k + 1; j < i; j++ {
			hh = math.Max(hh, candles[j].High)
			ll = math.Min(ll, candles[j].Low)
		}
		if hh == ll {
			kLine[i] = 50
		} else {
			kLine[i] = (candles[i].Close - ll) / (hh - ll) * 100
		}
	}
	for i := k + d - 2; i < n; i++ {
		sum := 0.0
		for j := i - d + 1; j <= i; j++ {
			sum += kLine[j]
		}
		dLine[i] = sum / float64(d)
	}
	return kLine, dLine
}

// ADX es el índice direccional medio de Wilder (fuerza de tendencia, 0-100,
// sin dirección). El primer valor aparece en el índice 2*period-1. Una serie
// plana da 0.
func ADX(candles []broker.Candle, period int) []float64 {
	n := len(candles)
	out := nanSlice(n)
	if period <= 0 || n < 2*period {
		return out
	}
	dx := nanSlice(n)
	var smoothTR, smoothPlus, smoothMinus float64
	for i := 1; i < n; i++ {
		up := candles[i].High - candles[i-1].High
		down := candles[i-1].Low - candles[i].Low
		plusDM, minusDM := 0.0, 0.0
		if up > down && up > 0 {
			plusDM = up
		}
		if down > up && down > 0 {
			minusDM = down
		}
		tr := trueRange(candles, i)
		if i <= period {
			smoothTR += tr
			smoothPlus += plusDM
			smoothMinus += minusDM
			if i < period {
				continue
			}
		} else {
			smoothTR = smoothTR - smoothTR/float64(period) + tr
			smoothPlus = smoothPlus - smoothPlus/float64(period) + plusDM
			smoothMinus = smoothMinus - smoothMinus/float64(period) + minusDM
		}
		plusDI, minusDI := 0.0, 0.0
		if smoothTR > 0 {
			plusDI = 100 * smoothPlus / smoothTR
			minusDI = 100 * smoothMinus / smoothTR
		}
		if plusDI+minusDI == 0 {
			dx[i] = 0
		} else {
			dx[i] = 100 * math.Abs(plusDI-minusDI) / (plusDI + minusDI)
		}
	}
	// Siembra: promedio de los primeros period valores de DX (índices
	// period..2*period-1); después, suavizado de Wilder.
	sum := 0.0
	for i := period; i < 2*period; i++ {
		sum += dx[i]
	}
	prev := sum / float64(period)
	out[2*period-1] = prev
	for i := 2 * period; i < n; i++ {
		prev = (prev*float64(period-1) + dx[i]) / float64(period)
		out[i] = prev
	}
	return out
}

// RelativeVolume es el volumen de cada vela dividido entre el volumen medio
// de las últimas period velas (incluida la actual): 1 es volumen normal,
// 2 es el doble de lo normal. NaN en el warmup y si el promedio es cero.
func RelativeVolume(candles []broker.Candle, period int) []float64 {
	out := nanSlice(len(candles))
	if period <= 0 || period > len(candles) {
		return out
	}
	avg := SMA(volumes(candles), period)
	for i := period - 1; i < len(candles); i++ {
		if avg[i] > 0 {
			out[i] = candles[i].Volume / avg[i]
		}
	}
	return out
}

// ---------------------------------------------------------------------------
// Soportes y resistencias por pivotes
// ---------------------------------------------------------------------------

// Level es un nivel de soporte o resistencia agrupado desde pivotes.
type Level struct {
	Price   float64
	Touches int
	Kind    string // "soporte" o "resistencia"
}

// pivotWindow es cuántas velas a cada lado debe dominar un pivote.
const pivotWindow = 2

// clusterTolerance agrupa pivotes que distan menos de esta fracción del
// precio (0,5 %) en un mismo nivel y suma sus toques.
const clusterTolerance = 0.005

// maxLevels limita cuántos niveles se devuelven por lado (los más cercanos
// al precio actual).
const maxLevels = 5

type pivot struct {
	index int
	price float64
}

// pivotHighs devuelve los índices de pivotes altos (máximos locales que
// dominan pivotWindow velas a cada lado) dentro de candles[from:to].
func pivotHighs(candles []broker.Candle, from, to int) []pivot {
	var out []pivot
	for i := from + pivotWindow; i < to-pivotWindow; i++ {
		ok, strict := true, false
		for j := i - pivotWindow; j <= i+pivotWindow; j++ {
			if j == i {
				continue
			}
			if candles[j].High > candles[i].High {
				ok = false
				break
			}
			if candles[j].High == candles[i].High && j < i {
				// Meseta: solo cuenta la primera vela del máximo repetido,
				// para no inflar los toques con velas vecinas iguales.
				ok = false
				break
			}
			if candles[j].High < candles[i].High {
				strict = true
			}
		}
		if ok && strict {
			out = append(out, pivot{index: i, price: candles[i].High})
		}
	}
	return out
}

func pivotLows(candles []broker.Candle, from, to int) []pivot {
	var out []pivot
	for i := from + pivotWindow; i < to-pivotWindow; i++ {
		ok, strict := true, false
		for j := i - pivotWindow; j <= i+pivotWindow; j++ {
			if j == i {
				continue
			}
			if candles[j].Low < candles[i].Low {
				ok = false
				break
			}
			if candles[j].Low == candles[i].Low && j < i {
				ok = false
				break
			}
			if candles[j].Low > candles[i].Low {
				strict = true
			}
		}
		if ok && strict {
			out = append(out, pivot{index: i, price: candles[i].Low})
		}
	}
	return out
}

// clusterLevels agrupa precios de pivotes cercanos en niveles con conteo de
// toques. El precio del nivel es el promedio de sus pivotes.
func clusterLevels(pivots []pivot, kind string) []Level {
	if len(pivots) == 0 {
		return []Level{}
	}
	prices := make([]float64, len(pivots))
	for i, p := range pivots {
		prices[i] = p.price
	}
	sort.Float64s(prices)
	levels := []Level{}
	groupSum, groupCount := prices[0], 1
	flush := func() {
		levels = append(levels, Level{
			Price:   groupSum / float64(groupCount),
			Touches: groupCount,
			Kind:    kind,
		})
	}
	for _, price := range prices[1:] {
		mean := groupSum / float64(groupCount)
		if mean != 0 && math.Abs(price-mean)/math.Abs(mean) <= clusterTolerance {
			groupSum += price
			groupCount++
		} else {
			flush()
			groupSum, groupCount = price, 1
		}
	}
	flush()
	return levels
}

// SupportResistance busca pivotes en las últimas lookback velas (lookback
// <= 0 o mayor que los datos usa todas), los agrupa en niveles y devuelve
// los soportes en o bajo el último cierre (del más cercano al más lejano) y
// las resistencias en o sobre el último cierre (de la más cercana a la más
// lejana), máximo maxLevels por lado. Sin pivotes devuelve listas vacías.
func SupportResistance(candles []broker.Candle, lookback int) (supports, resistances []Level) {
	supports = []Level{}
	resistances = []Level{}
	n := len(candles)
	if n < 2*pivotWindow+1 {
		return supports, resistances
	}
	from := 0
	if lookback > 0 && lookback < n {
		from = n - lookback
	}
	lastClose := candles[n-1].Close

	for _, lvl := range clusterLevels(pivotLows(candles, from, n), "soporte") {
		if lvl.Price <= lastClose {
			supports = append(supports, lvl)
		}
	}
	for _, lvl := range clusterLevels(pivotHighs(candles, from, n), "resistencia") {
		if lvl.Price >= lastClose {
			resistances = append(resistances, lvl)
		}
	}
	sort.Slice(supports, func(i, j int) bool { return supports[i].Price > supports[j].Price })
	sort.Slice(resistances, func(i, j int) bool { return resistances[i].Price < resistances[j].Price })
	if len(supports) > maxLevels {
		supports = supports[:maxLevels]
	}
	if len(resistances) > maxLevels {
		resistances = resistances[:maxLevels]
	}
	return supports, resistances
}

// ---------------------------------------------------------------------------
// Tendencia y divergencia
// ---------------------------------------------------------------------------

// Trend clasifica la tendencia como "alcista", "bajista" o "lateral" con
// las EMA 20/50/200 que alcancen los datos (con menos velas usa pares más
// cortos disponibles: 10/20, 5/10 o 2/4) más la pendiente de la EMA rápida.
// Puntúa alineación precio/EMA rápida/EMA lenta (y EMA200 si existe) y
// pendiente; exige una mayoría clara para no llamar tendencia al ruido.
func Trend(candles []broker.Candle) string {
	n := len(candles)
	if n < 4 {
		return "lateral"
	}
	var fastPeriod, slowPeriod int
	switch {
	case n >= 50:
		fastPeriod, slowPeriod = 20, 50
	case n >= 20:
		fastPeriod, slowPeriod = 10, 20
	case n >= 10:
		fastPeriod, slowPeriod = 5, 10
	default:
		fastPeriod, slowPeriod = 2, 4
	}
	cls := closes(candles)
	emaFast := EMA(cls, fastPeriod)
	emaSlow := EMA(cls, slowPeriod)
	price := cls[n-1]
	fast, slow := emaFast[n-1], emaSlow[n-1]

	score, components := 0, 0
	compare := func(a, b float64) {
		components++
		switch {
		case a > b:
			score++
		case a < b:
			score--
		}
	}
	compare(price, fast)
	compare(fast, slow)
	compare(price, slow)
	if n >= 200 {
		ema200 := EMA(cls, 200)[n-1]
		compare(slow, ema200)
		compare(price, ema200)
	}
	// Pendiente de la EMA rápida en las últimas 5 velas (o las que haya).
	back := 5
	if n-1-fastPeriod+1 < back {
		back = n - fastPeriod
	}
	if back >= 1 && !math.IsNaN(emaFast[n-1-back]) && price != 0 {
		slope := (fast - emaFast[n-1-back]) / math.Abs(price)
		components++
		switch {
		case slope > 0.0001:
			score++
		case slope < -0.0001:
			score--
		}
	}
	// Mayoría clara: al menos 3/4 de los componentes en la misma dirección.
	threshold := (3*components + 3) / 4
	if threshold < 2 {
		threshold = 2
	}
	switch {
	case score >= threshold:
		return "alcista"
	case score <= -threshold:
		return "bajista"
	default:
		return "lateral"
	}
}

// Divergence detecta divergencia precio/RSI(14) entre los dos últimos
// pivotes del mismo tipo en las últimas 60 velas: "alcista" si el precio
// hace un mínimo más bajo con RSI más alto, "bajista" si el precio hace un
// máximo más alto con RSI más bajo, y "ninguna" en cualquier otro caso. Si
// aparecen ambas, manda la cuyo segundo pivote es más reciente.
func Divergence(candles []broker.Candle) string {
	n := len(candles)
	if n < 20 {
		return "ninguna"
	}
	rsi := RSI(candles, 14)
	from := 0
	if n > 60 {
		from = n - 60
	}
	// Solo pivotes con RSI válido en su índice.
	valid := func(pivots []pivot) []pivot {
		out := pivots[:0]
		for _, p := range pivots {
			if !math.IsNaN(rsi[p.index]) {
				out = append(out, p)
			}
		}
		return out
	}
	lows := valid(pivotLows(candles, from, n))
	highs := valid(pivotHighs(candles, from, n))

	bullishAt, bearishAt := -1, -1
	if len(lows) >= 2 {
		a, b := lows[len(lows)-2], lows[len(lows)-1]
		if b.price < a.price && rsi[b.index] > rsi[a.index]+0.5 {
			bullishAt = b.index
		}
	}
	if len(highs) >= 2 {
		a, b := highs[len(highs)-2], highs[len(highs)-1]
		if b.price > a.price && rsi[b.index] < rsi[a.index]-0.5 {
			bearishAt = b.index
		}
	}
	switch {
	case bullishAt > bearishAt:
		return "alcista"
	case bearishAt > bullishAt:
		return "bajista"
	default:
		return "ninguna"
	}
}

// ---------------------------------------------------------------------------
// Patrones de la última vela
// ---------------------------------------------------------------------------

// Patterns reconoce patrones de vela japonesa en la última vela (la
// envolvente compara además con la anterior) y devuelve sus nombres en
// español: "envolvente alcista", "envolvente bajista", "pin bar",
// "martillo", "estrella fugaz" y "doji". Un martillo o una estrella fugaz
// también cuentan como pin bar. Sin patrón devuelve una lista vacía.
func Patterns(candles []broker.Candle) []string {
	out := []string{}
	n := len(candles)
	if n == 0 {
		return out
	}
	c := candles[n-1]
	rng := c.High - c.Low
	if rng <= 0 {
		return out
	}
	body := math.Abs(c.Close - c.Open)
	upper := c.High - math.Max(c.Open, c.Close)
	lower := math.Min(c.Open, c.Close) - c.Low

	if n >= 2 {
		prev := candles[n-2]
		switch {
		case prev.Close < prev.Open && c.Close > c.Open &&
			c.Close >= prev.Open && c.Open <= prev.Close:
			out = append(out, "envolvente alcista")
		case prev.Close > prev.Open && c.Close < c.Open &&
			c.Open >= prev.Close && c.Close <= prev.Open:
			out = append(out, "envolvente bajista")
		}
	}

	// Pin bar: una mecha domina el rango (al menos 2/3) y la otra es corta.
	pinBull := lower >= 2*rng/3 && upper <= rng/6
	pinBear := upper >= 2*rng/3 && lower <= rng/6
	if pinBull || pinBear {
		out = append(out, "pin bar")
	}
	// Martillo: mecha inferior larga (>= 2 cuerpos), cuerpo arriba.
	if lower >= 2*body && lower >= rng/2 && upper <= math.Max(body, rng/10) {
		out = append(out, "martillo")
	}
	// Estrella fugaz: mecha superior larga (>= 2 cuerpos), cuerpo abajo.
	if upper >= 2*body && upper >= rng/2 && lower <= math.Max(body, rng/10) {
		out = append(out, "estrella fugaz")
	}
	// Doji solo si no es ya pin bar/martillo/estrella: un martillo de
	// cuerpo diminuto se reporta como martillo, no también como doji.
	if body <= rng/10 && !pinBull && !pinBear {
		out = append(out, "doji")
	}
	return out
}

// ---------------------------------------------------------------------------
// Resumen y escáner local
// ---------------------------------------------------------------------------

// Summary reúne los últimos valores válidos de los indicadores estándar
// (RSI 14, MACD 12/26/9, ATR 14, ADX 14, volumen relativo 20, SMA/EMA 20,
// EMA 50, Bollinger 20x2) junto con tendencia, divergencia, patrones y
// niveles. Un indicador sin datos suficientes vale 0, nunca NaN.
type Summary struct {
	Close       float64
	RSI         float64
	MACD        float64
	MACDHist    float64
	ATR         float64
	VWAP        float64
	ADX         float64
	RelVol      float64
	SMA20       float64
	EMA20       float64
	EMA50       float64
	BollUpper   float64
	BollLower   float64
	Trend       string
	Divergence  string
	Patterns    []string
	Supports    []Level
	Resistances []Level
}

// Analyze calcula el Summary de las velas dadas. Con cero velas devuelve el
// resumen vacío con Trend "lateral", Divergence "ninguna" y listas vacías.
func Analyze(candles []broker.Candle) Summary {
	s := Summary{
		Trend:       "lateral",
		Divergence:  "ninguna",
		Patterns:    []string{},
		Supports:    []Level{},
		Resistances: []Level{},
	}
	if len(candles) == 0 {
		return s
	}
	cls := closes(candles)
	macd, _, hist := MACD(candles, 12, 26, 9)
	upper, _, lower := Bollinger(candles, 20, 2)
	s.Close = candles[len(candles)-1].Close
	s.RSI = lastValid(RSI(candles, 14))
	s.MACD = lastValid(macd)
	s.MACDHist = lastValid(hist)
	s.ATR = lastValid(ATR(candles, 14))
	s.VWAP = lastValid(VWAP(candles))
	s.ADX = lastValid(ADX(candles, 14))
	s.RelVol = lastValid(RelativeVolume(candles, 20))
	s.SMA20 = lastValid(SMA(cls, 20))
	s.EMA20 = lastValid(EMA(cls, 20))
	s.EMA50 = lastValid(EMA(cls, 50))
	s.BollUpper = lastValid(upper)
	s.BollLower = lastValid(lower)
	s.Trend = Trend(candles)
	s.Divergence = Divergence(candles)
	s.Patterns = Patterns(candles)
	s.Supports, s.Resistances = SupportResistance(candles, 100)
	return s
}

// Condition es una condición del escáner/vigía local: un indicador, un
// operador de comparación y un valor umbral.
type Condition struct {
	Indicator string // rsi, adx, relvol, close, macd_hist, atr
	Op        string // <, <=, >, >=, ==
	Value     float64
}

// Evaluate devuelve true si el resumen cumple TODAS las condiciones (AND).
// Sin condiciones devuelve true. Una condición con indicador u operador
// desconocido, o con valores NaN, hace el resultado false: un vigía mal
// configurado no debe disparar alertas.
func Evaluate(summary Summary, conds []Condition) bool {
	for _, cond := range conds {
		var actual float64
		switch strings.ToLower(strings.TrimSpace(cond.Indicator)) {
		case "rsi":
			actual = summary.RSI
		case "adx":
			actual = summary.ADX
		case "relvol":
			actual = summary.RelVol
		case "close":
			actual = summary.Close
		case "macd_hist":
			actual = summary.MACDHist
		case "atr":
			actual = summary.ATR
		default:
			return false
		}
		var ok bool
		switch strings.TrimSpace(cond.Op) {
		case "<":
			ok = actual < cond.Value
		case "<=":
			ok = actual <= cond.Value
		case ">":
			ok = actual > cond.Value
		case ">=":
			ok = actual >= cond.Value
		case "==":
			ok = actual == cond.Value
		default:
			return false
		}
		if !ok {
			return false
		}
	}
	return true
}
