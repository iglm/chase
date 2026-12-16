package ta

// Indicadores que faltaban en el paquete (M-316): OBV, CCI,
// Williams %R, ROC, MFI, Donchian, Keltner, puntos pivote y
// Supertrend. Mismas convenciones que ta.go: series alineadas con
// la entrada, NaN en el calentamiento, periodo inválido = todo
// NaN, nunca panic. Son herramientas de análisis: ninguna es una
// señal de compra ni promete resultados.

import (
	"math"

	"github.com/iglm/chase/internal/trading/broker"
)

// OBV (On-Balance Volume): suma el volumen cuando el cierre sube,
// lo resta cuando baja y lo ignora si cierra igual. Empieza en 0.
func OBV(candles []broker.Candle) []float64 {
	out := make([]float64, len(candles))
	acc := 0.0
	for i, c := range candles {
		if i > 0 {
			switch {
			case c.Close > candles[i-1].Close:
				acc += c.Volume
			case c.Close < candles[i-1].Close:
				acc -= c.Volume
			}
		}
		out[i] = acc
	}
	return out
}

func typicalPrices(candles []broker.Candle) []float64 {
	out := make([]float64, len(candles))
	for i, c := range candles {
		out[i] = (c.High + c.Low + c.Close) / 3
	}
	return out
}

// CCI (Commodity Channel Index) de periodo period sobre el precio
// típico. Serie constante (desviación media 0) da 0, declarado:
// no hay desviación que medir.
func CCI(candles []broker.Candle, period int) []float64 {
	out := nanSlice(len(candles))
	if period <= 0 || period > len(candles) {
		return out
	}
	tp := typicalPrices(candles)
	for i := period - 1; i < len(candles); i++ {
		sum := 0.0
		for j := i - period + 1; j <= i; j++ {
			sum += tp[j]
		}
		mean := sum / float64(period)
		dev := 0.0
		for j := i - period + 1; j <= i; j++ {
			dev += math.Abs(tp[j] - mean)
		}
		dev /= float64(period)
		if dev == 0 {
			out[i] = 0
		} else {
			out[i] = (tp[i] - mean) / (0.015 * dev)
		}
	}
	return out
}

// WilliamsR (%R de Williams): -100*(máx-cierre)/(máx-mín) de la
// ventana. Rango plano (máx=mín) da -50, el punto neutro.
func WilliamsR(candles []broker.Candle, period int) []float64 {
	out := nanSlice(len(candles))
	if period <= 0 || period > len(candles) {
		return out
	}
	for i := period - 1; i < len(candles); i++ {
		hh, ll := candles[i].High, candles[i].Low
		for j := i - period + 1; j <= i; j++ {
			hh = math.Max(hh, candles[j].High)
			ll = math.Min(ll, candles[j].Low)
		}
		if hh == ll {
			out[i] = -50
		} else {
			out[i] = -100 * (hh - candles[i].Close) / (hh - ll)
		}
	}
	return out
}

// ROC (Rate of Change) en %: (valor/valor de hace period - 1)*100.
// Base en cero da NaN en esa posición, no infinito.
func ROC(values []float64, period int) []float64 {
	out := nanSlice(len(values))
	if period <= 0 || period >= len(values) {
		return out
	}
	for i := period; i < len(values); i++ {
		if values[i-period] != 0 {
			out[i] = (values[i]/values[i-period] - 1) * 100
		}
	}
	return out
}

// MFI (Money Flow Index): RSI ponderado por volumen sobre el
// precio típico. Sin flujo negativo da 100; sin flujo alguno
// (serie plana o volumen 0) da 50 neutro.
func MFI(candles []broker.Candle, period int) []float64 {
	out := nanSlice(len(candles))
	if period <= 0 || period >= len(candles) {
		return out
	}
	tp := typicalPrices(candles)
	for i := period; i < len(candles); i++ {
		pos, neg := 0.0, 0.0
		for j := i - period + 1; j <= i; j++ {
			flow := tp[j] * candles[j].Volume
			switch {
			case tp[j] > tp[j-1]:
				pos += flow
			case tp[j] < tp[j-1]:
				neg += flow
			}
		}
		switch {
		case neg == 0 && pos > 0:
			out[i] = 100
		case pos == 0 && neg > 0:
			out[i] = 0
		case pos == 0 && neg == 0:
			out[i] = 50
		default:
			out[i] = 100 - 100/(1+pos/neg)
		}
	}
	return out
}

// Donchian: canal de máximos/mínimos de la ventana y su punto medio.
func Donchian(candles []broker.Candle, period int) (upper, lower, mid []float64) {
	upper, lower, mid = nanSlice(len(candles)), nanSlice(len(candles)), nanSlice(len(candles))
	if period <= 0 || period > len(candles) {
		return upper, lower, mid
	}
	for i := period - 1; i < len(candles); i++ {
		hh, ll := candles[i].High, candles[i].Low
		for j := i - period + 1; j <= i; j++ {
			hh = math.Max(hh, candles[j].High)
			ll = math.Min(ll, candles[j].Low)
		}
		upper[i], lower[i], mid[i] = hh, ll, (hh+ll)/2
	}
	return upper, lower, mid
}

// Keltner: EMA(period) ± mult*ATR(period). NaN hasta que EMA y
// ATR existen (el ATR de Wilder aparece en el índice period).
func Keltner(candles []broker.Candle, period int, mult float64) (upper, mid, lower []float64) {
	upper, mid, lower = nanSlice(len(candles)), nanSlice(len(candles)), nanSlice(len(candles))
	if period <= 0 || mult < 0 {
		return upper, mid, lower
	}
	ema := EMA(closes(candles), period)
	atr := ATR(candles, period)
	for i := range candles {
		if math.IsNaN(ema[i]) || math.IsNaN(atr[i]) {
			continue
		}
		mid[i] = ema[i]
		upper[i] = ema[i] + mult*atr[i]
		lower[i] = ema[i] - mult*atr[i]
	}
	return upper, mid, lower
}

// PivotPoints clásicos desde la vela anterior (día/semana previo):
// P=(H+L+C)/3, R1=2P-L, S1=2P-H, R2=P+(H-L), S2=P-(H-L),
// R3=H+2(P-L), S3=L-2(H-P). Niveles de referencia, no promesas.
func PivotPoints(prev broker.Candle) (pivot, r1, s1, r2, s2, r3, s3 float64) {
	pivot = (prev.High + prev.Low + prev.Close) / 3
	r1 = 2*pivot - prev.Low
	s1 = 2*pivot - prev.High
	r2 = pivot + (prev.High - prev.Low)
	s2 = pivot - (prev.High - prev.Low)
	r3 = prev.High + 2*(pivot-prev.Low)
	s3 = prev.Low - 2*(prev.High-pivot)
	return pivot, r1, s1, r2, s2, r3, s3
}

// Supertrend: banda ATR sobre el precio medio con memoria de
// tendencia. Devuelve la línea y si la tendencia es alcista en
// cada vela (up). NaN/false en el calentamiento del ATR.
func Supertrend(candles []broker.Candle, period int, mult float64) (line []float64, up []bool) {
	line = nanSlice(len(candles))
	up = make([]bool, len(candles))
	if period <= 0 || mult <= 0 {
		return line, up
	}
	atr := ATR(candles, period)
	var finalUpper, finalLower float64
	started := false
	trendUp := true
	for i, c := range candles {
		if math.IsNaN(atr[i]) {
			continue
		}
		midPrice := (c.High + c.Low) / 2
		basicUpper := midPrice + mult*atr[i]
		basicLower := midPrice - mult*atr[i]
		if !started {
			finalUpper, finalLower = basicUpper, basicLower
			trendUp = c.Close >= midPrice
			started = true
		} else {
			prevClose := candles[i-1].Close
			if basicUpper < finalUpper || prevClose > finalUpper {
				finalUpper = basicUpper
			}
			if basicLower > finalLower || prevClose < finalLower {
				finalLower = basicLower
			}
			if trendUp && c.Close < finalLower {
				trendUp = false
			} else if !trendUp && c.Close > finalUpper {
				trendUp = true
			}
		}
		up[i] = trendUp
		if trendUp {
			line[i] = finalLower
		} else {
			line[i] = finalUpper
		}
	}
	return line, up
}
