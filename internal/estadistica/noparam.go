package estadistica

import (
	"fmt"
	"math"
	"sort"
)

type observacion struct {
	val float64
	esA bool
}

// MannWhitneyU calcula la prueba U de Mann-Whitney (suma de rangos de Wilcoxon)
// para dos muestras independientes a y b, con corrección por empates y
// aproximación normal bilateral (sin corrección de continuidad).
//
// Devuelve el estadístico u = U1 (respecto a la muestra a), el estadístico z
// normalizado y el valor p bilateral. Si todos los valores de ambas muestras
// son idénticos, devuelve z = 0 y p = 1.
func MannWhitneyU(a, b []float64) (u float64, z float64, p float64, err error) {
	if err := validar(a, 1); err != nil {
		return 0, 0, 0, fmt.Errorf("muestra a: %w", err)
	}
	if err := validar(b, 1); err != nil {
		return 0, 0, 0, fmt.Errorf("muestra b: %w", err)
	}

	n1, n2 := len(a), len(b)
	n := n1 + n2
	obs := make([]observacion, 0, n)
	for _, v := range a {
		obs = append(obs, observacion{val: v, esA: true})
	}
	for _, v := range b {
		obs = append(obs, observacion{val: v, esA: false})
	}

	sort.Slice(obs, func(i, j int) bool {
		return obs[i].val < obs[j].val
	})

	var r1, tieSum float64
	maxTie := 0
	for i := 0; i < n; {
		j := i + 1
		for j < n && obs[j].val == obs[i].val {
			j++
		}
		t := j - i
		if t > maxTie {
			maxTie = t
		}
		// Rango promedio 1-based para el bloque [i, j).
		rango := 0.5 * float64(i+1+j)
		for k := i; k < j; k++ {
			if obs[k].esA {
				r1 += rango
			}
		}
		if t > 1 {
			tf := float64(t)
			tieSum += tf*tf*tf - tf
		}
		i = j
	}

	n1f, n2f, nf := float64(n1), float64(n2), float64(n)
	u = r1 - 0.5*n1f*(n1f+1)
	if maxTie == n {
		// Todas las observaciones de ambas muestras son iguales.
		return u, 0, 1, nil
	}

	mu := 0.5 * n1f * n2f
	tieCorr := tieSum / (nf * (nf - 1))
	varianza := n1f * n2f * ((nf + 1) - tieCorr) / 12
	if varianza <= 0 {
		return u, 0, 1, nil
	}

	z = (u - mu) / math.Sqrt(varianza)
	// Se evalúa en -|z| para evitar cancelación catastrófica en la cola derecha.
	p = 2 * CDFNormal(-math.Abs(z))
	return u, z, p, nil
}

// FisherExact calcula el valor p bilateral de la prueba exacta de Fisher para
// una tabla de contingencia 2×2 [[a, b], [c, d]] usando log-factoriales.
//
// Suma las probabilidades hipergeométricas de todas las tablas con los mismos
// marginales cuya probabilidad sea menor o igual que la de la tabla observada.
func FisherExact(a, b, c, d int) (float64, error) {
	if a < 0 || b < 0 || c < 0 || d < 0 {
		return 0, fmt.Errorf("%w: celdas negativas (%d,%d,%d,%d)", ErrParametro, a, b, c, d)
	}
	r1 := a + b
	r2 := c + d
	c1 := a + c
	c2 := b + d
	n := r1 + r2
	if n == 0 {
		return 0, fmt.Errorf("%w: tabla 2x2 vacía", ErrParametro)
	}

	lo := 0
	if v := r1 + c1 - n; v > lo {
		lo = v
	}
	hi := r1
	if c1 < hi {
		hi = c1
	}

	logNum := logFactorial(r1) + logFactorial(r2) + logFactorial(c1) + logFactorial(c2) - logFactorial(n)
	logP := func(x int) float64 {
		return logNum -
			logFactorial(x) -
			logFactorial(r1-x) -
			logFactorial(c1-x) -
			logFactorial(n-r1-c1+x)
	}

	logPObs := logP(a)
	tol := 1e-12 * math.Max(1, math.Abs(logPObs))
	umbral := logPObs + tol

	p := 0.0
	for x := lo; x <= hi; x++ {
		lp := logP(x)
		if lp <= umbral {
			p += math.Exp(lp)
		}
	}
	if p > 1 {
		p = 1
	}
	return p, nil
}

func logFactorial(k int) float64 {
	lg, _ := math.Lgamma(float64(k + 1))
	return lg
}
