package biz

// Cálculos financieros puros (NPV, IRR por bisección) y simulación Monte Carlo
// determinista de presupuestos. Sin dependencias externas ni red; solo biblioteca estándar.

import (
	"fmt"
	"math"
	"math/rand"
	"sort"
)

// MCResult contiene las estadísticas resumen de una simulación Monte Carlo de presupuesto.
type MCResult struct {
	Mean float64
	P10  float64
	P50  float64
	P90  float64
}

// NPV calcula el valor actual neto de una serie de flujos de caja descontados a rate:
// sum_{t=0}^{n-1} cashflows[t] / (1 + rate)^t.
func NPV(rate float64, cashflows []float64) float64 {
	if len(cashflows) == 0 {
		return 0
	}
	factor := 1 + rate
	discount := 1.0
	total := 0.0
	for _, cf := range cashflows {
		total += cf / discount
		discount *= factor
	}
	return total
}

// IRR calcula la tasa interna de retorno (donde NPV == 0) mediante bisección.
// Devuelve error si los flujos no son válidos o no presentan un cambio de signo.
func IRR(cashflows []float64) (float64, error) {
	if len(cashflows) < 2 {
		return 0, fmt.Errorf("fin_mc: se requieren al menos 2 flujos de caja")
	}

	hasPos := false
	hasNeg := false
	for i, cf := range cashflows {
		if math.IsNaN(cf) || math.IsInf(cf, 0) {
			return 0, fmt.Errorf("fin_mc: flujo de caja inválido en índice %d", i)
		}
		if cf > 0 {
			hasPos = true
		} else if cf < 0 {
			hasNeg = true
		}
	}
	if !hasPos || !hasNeg {
		return 0, fmt.Errorf("fin_mc: los flujos deben incluir al menos un valor positivo y uno negativo")
	}

	const (
		tol     = 1e-12
		maxIter = 200
		minLow  = -0.999999
		maxHigh = 1e6
	)

	// Buscar un intervalo [low, high] con cambio de signo en NPV.
	low := -0.99
	high := 1.0
	fLow := NPV(low, cashflows)
	fHigh := NPV(high, cashflows)

	bracketed := false
	if fLow == 0 {
		return low, nil
	}
	if fHigh == 0 {
		return high, nil
	}
	if !math.IsNaN(fLow) && !math.IsInf(fLow, 0) && !math.IsNaN(fHigh) && !math.IsInf(fHigh, 0) && fLow*fHigh < 0 {
		bracketed = true
	}

	// Expandir high si aún no hay cambio de signo.
	for !bracketed && high < maxHigh {
		high *= 2
		fHigh = NPV(high, cashflows)
		if math.IsNaN(fHigh) || math.IsInf(fHigh, 0) {
			break
		}
		if fHigh == 0 {
			return high, nil
		}
		if !math.IsNaN(fLow) && !math.IsInf(fLow, 0) && fLow*fHigh < 0 {
			bracketed = true
		}
	}

	// Acercar low hacia -1 si todavía no hay cambio de signo.
	for !bracketed && low > minLow {
		low = -1 + (1+low)/10
		fLow = NPV(low, cashflows)
		if math.IsNaN(fLow) || math.IsInf(fLow, 0) {
			break
		}
		if fLow == 0 {
			return low, nil
		}
		if !math.IsNaN(fHigh) && !math.IsInf(fHigh, 0) && fLow*fHigh < 0 {
			bracketed = true
		}
	}

	if !bracketed {
		return 0, fmt.Errorf("fin_mc: no se pudo acotar la raíz de IRR en [%g, %g]", low, high)
	}

	for i := 0; i < maxIter; i++ {
		mid := 0.5 * (low + high)
		fMid := NPV(mid, cashflows)
		if fMid == 0 || math.Abs(fMid) <= tol || (high-low) <= tol {
			return mid, nil
		}
		if (fLow < 0 && fMid < 0) || (fLow > 0 && fMid > 0) {
			low = mid
			fLow = fMid
		} else {
			high = mid
		}
	}

	return 0.5 * (low + high), nil
}

// MonteCarloBudget ejecuta una simulación Monte Carlo determinista (con semilla fija)
// sumando partidas normales independientes N(means[i], stds[i]^2) durante runs iteraciones.
func MonteCarloBudget(means, stds []float64, runs int, seed int64) (MCResult, error) {
	if len(means) == 0 {
		return MCResult{}, fmt.Errorf("fin_mc: means no puede estar vacío")
	}
	if len(means) != len(stds) {
		return MCResult{}, fmt.Errorf("fin_mc: means (%d) y stds (%d) deben tener la misma longitud", len(means), len(stds))
	}
	if runs <= 0 {
		return MCResult{}, fmt.Errorf("fin_mc: runs debe ser > 0")
	}
	for i := range means {
		if math.IsNaN(means[i]) || math.IsInf(means[i], 0) {
			return MCResult{}, fmt.Errorf("fin_mc: means[%d] debe ser finito", i)
		}
		if math.IsNaN(stds[i]) || math.IsInf(stds[i], 0) || stds[i] < 0 {
			return MCResult{}, fmt.Errorf("fin_mc: stds[%d] debe ser finito y >= 0", i)
		}
	}

	rng := rand.New(rand.NewSource(seed))
	samples := make([]float64, runs)
	sum := 0.0
	for r := 0; r < runs; r++ {
		total := 0.0
		for i := range means {
			if stds[i] == 0 {
				total += means[i]
			} else {
				total += means[i] + stds[i]*rng.NormFloat64()
			}
		}
		samples[r] = total
		sum += total
	}

	sort.Float64s(samples)
	return MCResult{
		Mean: sum / float64(runs),
		P10:  percentileSorted(samples, 0.10),
		P50:  percentileSorted(samples, 0.50),
		P90:  percentileSorted(samples, 0.90),
	}, nil
}
