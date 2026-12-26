package trading

// Simulación Monte Carlo de drawdown por bootstrap solo-paper (sin red, sin órdenes reales).

import (
	"fmt"
	"math"
	"math/rand"
	"sort"
)

// DrawdownMCResult resume la distribución de drawdown máximo obtenida por bootstrap.
// Todos los valores de drawdown son fracciones positivas en [0, 1] (ej. 0.25 = 25%).
type DrawdownMCResult struct {
	Runs     int
	Seed     int64
	MedianDD float64
	P95DD    float64
	WorstDD  float64
}

// BootstrapDrawdown ejecuta una simulación Monte Carlo solo-paper en Go puro
// para estimar la distribución del drawdown máximo a partir de retornos por operación.
//
// Cada corrida remuestrea con reemplazo len(tradeReturns) operaciones usando un
// generador determinista inicializado con seed, construye la curva de capital
// compuesta desde 1.0 y calcula su drawdown máximo.
func BootstrapDrawdown(tradeReturns []float64, runs int, seed int64) (DrawdownMCResult, error) {
	if len(tradeReturns) == 0 {
		return DrawdownMCResult{}, fmt.Errorf("mc_dd: tradeReturns no puede estar vacío")
	}
	if runs <= 0 {
		return DrawdownMCResult{}, fmt.Errorf("mc_dd: runs (%d) debe ser > 0", runs)
	}
	for i, r := range tradeReturns {
		if isInvalidFloat(r) || r < -1 {
			return DrawdownMCResult{}, fmt.Errorf("mc_dd: retorno inválido en índice %d: %v (debe ser finito y >= -1)", i, r)
		}
	}

	rng := rand.New(rand.NewSource(seed))
	n := len(tradeReturns)
	dds := make([]float64, runs)

	for i := 0; i < runs; i++ {
		equity := 1.0
		peak := 1.0
		maxDD := 0.0

		for j := 0; j < n; j++ {
			r := tradeReturns[rng.Intn(n)]
			equity *= 1 + r
			if equity < 0 {
				equity = 0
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

		dds[i] = maxDD
	}

	sort.Float64s(dds)

	return DrawdownMCResult{
		Runs:     runs,
		Seed:     seed,
		MedianDD: percentileSorted(dds, 0.50),
		P95DD:    percentileSorted(dds, 0.95),
		WorstDD:  dds[len(dds)-1],
	}, nil
}

func percentileSorted(sorted []float64, p float64) float64 {
	if len(sorted) == 0 {
		return 0
	}
	if len(sorted) == 1 {
		return sorted[0]
	}
	pos := p * float64(len(sorted)-1)
	lo := int(math.Floor(pos))
	hi := int(math.Ceil(pos))
	if lo == hi {
		return sorted[lo]
	}
	frac := pos - float64(lo)
	return sorted[lo]*(1-frac) + sorted[hi]*frac
}
