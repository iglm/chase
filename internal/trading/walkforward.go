package trading

// Evaluación walk-forward rolling pura y solo-paper (sin red, sin órdenes reales).

import (
	"fmt"

	"github.com/iglm/chase/internal/trading/ta"
)

const (
	overfitMinISReturn     = 0.05
	overfitSpreadThreshold = 0.05
	overfitRatioThreshold  = 2.0
)

// WalkForwardWindow resume una ventana deslizante in-sample (IS) y out-of-sample (OOS).
type WalkForwardWindow struct {
	Index           int     // índice 0-based de la ventana
	TrainStart      int     // índice inicial inclusivo de entrenamiento en closes
	TrainEnd        int     // índice final exclusivo de entrenamiento en closes
	TestStart       int     // índice inicial inclusivo de prueba en closes
	TestEnd         int     // índice final exclusivo de prueba en closes
	InSampleReturn  float64 // retorno compuesto IS en fracción (ej. 0.05 = +5%)
	OutSampleReturn float64 // retorno compuesto OOS en fracción
	OutSampleMaxDD  float64 // drawdown máximo OOS en fracción positiva [0, 1]
	Overfit         bool    // true si en esta ventana IS supera ampliamente a OOS
}

// WalkForwardResult agrega la evaluación walk-forward de la estrategia de cruce SMA.
type WalkForwardResult struct {
	Fast               int
	Slow               int
	TrainLen           int
	TestLen            int
	Windows            []WalkForwardWindow
	AvgInSampleReturn  float64
	AvgOutSampleReturn float64
	WorstOutSampleDD   float64
	OverfitWarning     bool   // true cuando el promedio IS supera ampliamente al promedio OOS
	OverfitReason      string // explicación breve cuando OverfitWarning es true
}

// WalkForwardSMACrossover ejecuta un evaluador rolling walk-forward solo-paper
// para una estrategia long-only de cruce de medias móviles simples (SMA).
//
// Por cada ventana deslizante [TrainStart, TrainEnd) / [TestStart, TestEnd) con
// paso testLen, la señal es estrictamente causal: la posición durante el cierre
// i se decide con fastSMA[i-1] > slowSMA[i-1] (sin look-ahead).
// Reutiliza ta.SMA e isInvalidFloat del propio paquete.
func WalkForwardSMACrossover(closes []float64, fast, slow, trainLen, testLen int) (WalkForwardResult, error) {
	if fast <= 0 || slow <= 0 || fast >= slow {
		return WalkForwardResult{}, fmt.Errorf("walkforward: periodos SMA inválidos (fast=%d, slow=%d): se requiere 0 < fast < slow", fast, slow)
	}
	if trainLen <= slow {
		return WalkForwardResult{}, fmt.Errorf("walkforward: trainLen (%d) debe ser mayor que slow (%d)", trainLen, slow)
	}
	if testLen <= 0 {
		return WalkForwardResult{}, fmt.Errorf("walkforward: testLen (%d) debe ser > 0", testLen)
	}
	if len(closes) < trainLen+testLen {
		return WalkForwardResult{}, fmt.Errorf("walkforward: datos insuficientes (len=%d, requerido>=%d)", len(closes), trainLen+testLen)
	}
	for i, c := range closes {
		if isInvalidFloat(c) || c <= 0 {
			return WalkForwardResult{}, fmt.Errorf("walkforward: precio inválido en índice %d: %v", i, c)
		}
	}

	fastSMA := ta.SMA(closes, fast)
	slowSMA := ta.SMA(closes, slow)

	res := WalkForwardResult{
		Fast:     fast,
		Slow:     slow,
		TrainLen: trainLen,
		TestLen:  testLen,
	}

	var sumIS, sumOOS float64
	for start := 0; start+trainLen+testLen <= len(closes); start += testLen {
		trainStart := start
		trainEnd := start + trainLen
		testStart := trainEnd
		testEnd := testStart + testLen

		isRet, _ := evalSMACrossoverSegment(closes, fastSMA, slowSMA, trainStart+1, trainEnd)
		oosRet, oosDD := evalSMACrossoverSegment(closes, fastSMA, slowSMA, testStart, testEnd)

		w := WalkForwardWindow{
			Index:           len(res.Windows),
			TrainStart:      trainStart,
			TrainEnd:        trainEnd,
			TestStart:       testStart,
			TestEnd:         testEnd,
			InSampleReturn:  isRet,
			OutSampleReturn: oosRet,
			OutSampleMaxDD:  oosDD,
			Overfit:         isOverfit(isRet, oosRet),
		}
		res.Windows = append(res.Windows, w)
		sumIS += isRet
		sumOOS += oosRet
		if oosDD > res.WorstOutSampleDD {
			res.WorstOutSampleDD = oosDD
		}
	}

	n := float64(len(res.Windows))
	res.AvgInSampleReturn = sumIS / n
	res.AvgOutSampleReturn = sumOOS / n

	if isOverfit(res.AvgInSampleReturn, res.AvgOutSampleReturn) {
		res.OverfitWarning = true
		res.OverfitReason = fmt.Sprintf(
			"posible sobreajuste: retorno medio IS (%.2f%%) supera ampliamente al OOS (%.2f%%)",
			res.AvgInSampleReturn*100,
			res.AvgOutSampleReturn*100,
		)
	}

	return res, nil
}

// evalSMACrossoverSegment simula una posición long-only causal en closes[start:end).
// Para cada vela i, usa el cruce en i-1 para decidir si está largo (1) o en liquidez (0).
func evalSMACrossoverSegment(closes, fastSMA, slowSMA []float64, start, end int) (ret, maxDD float64) {
	equity := 1.0
	peak := 1.0

	for i := start; i < end; i++ {
		if i <= 0 {
			continue
		}
		f := fastSMA[i-1]
		s := slowSMA[i-1]
		if !isInvalidFloat(f) && !isInvalidFloat(s) && f > s {
			barRet := (closes[i] - closes[i-1]) / closes[i-1]
			equity *= 1 + barRet
			if equity < 0 {
				equity = 0
			}
		}
		if equity > peak {
			peak = equity
		}
		if peak > 0 {
			dd := (peak - equity) / peak
			if dd > maxDD {
				maxDD = dd
			}
		}
	}
	return equity - 1.0, maxDD
}

// isOverfit marca posible sobreajuste cuando IS es materialmente positivo (>=5%),
// supera a OOS en al menos 5 puntos porcentuales y además OOS <= 0 o IS >= 2*OOS.
func isOverfit(isRet, oosRet float64) bool {
	if isRet < overfitMinISReturn {
		return false
	}
	if isRet-oosRet < overfitSpreadThreshold {
		return false
	}
	if oosRet <= 0 {
		return true
	}
	return isRet >= overfitRatioThreshold*oosRet
}
