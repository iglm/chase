package estadistica

import (
	"fmt"
	"math"
)

// MDEAbsolutoAB calcula el efecto mínimo detectable absoluto (MDE) para una
// prueba z bilateral de dos proporciones independientes con asignación 1:1,
// invirtiendo la fórmula de TamanoMuestraAB mediante bisección.
//
// Devuelve el menor mdeAbs en (0, 1-baseRate) tal que el tamaño de muestra
// continuo requerido para detectar baseRate -> baseRate+mdeAbs con nivel alpha
// y potencia power sea menor o igual que nPerVariant.
func MDEAbsolutoAB(baseRate float64, nPerVariant int, alpha, power float64) (float64, error) {
	if !esFinito(baseRate) || !esFinito(alpha) || !esFinito(power) {
		return 0, fmt.Errorf("%w: parámetros no finitos", ErrParametro)
	}
	if baseRate <= 0 || baseRate >= 1 {
		return 0, fmt.Errorf("%w: baseRate=%v fuera de (0,1)", ErrParametro, baseRate)
	}
	if nPerVariant <= 0 {
		return 0, fmt.Errorf("%w: nPerVariant=%d debe ser > 0", ErrParametro, nPerVariant)
	}
	if alpha <= 0 || alpha >= 1 {
		return 0, fmt.Errorf("%w: alpha=%v fuera de (0,1)", ErrParametro, alpha)
	}
	if power <= 0 || power >= 1 {
		return 0, fmt.Errorf("%w: power=%v fuera de (0,1)", ErrParametro, power)
	}

	zAlpha, err := CuantilNormal(1 - alpha/2)
	if err != nil {
		return 0, err
	}
	zBeta, err := CuantilNormal(power)
	if err != nil {
		return 0, err
	}
	if zAlpha+zBeta <= 0 {
		return 0, fmt.Errorf("%w: power=%v debe ser > alpha/2=%v", ErrParametro, power, alpha/2)
	}

	nNecesario := func(mde float64) float64 {
		p2 := baseRate + mde
		pBar := 0.5 * (baseRate + p2)
		termNull := zAlpha * math.Sqrt(2*pBar*(1-pBar))
		termAlt := zBeta * math.Sqrt(baseRate*(1-baseRate)+p2*(1-p2))
		suma := termNull + termAlt
		return (suma * suma) / (mde * mde)
	}

	hi := math.Nextafter(1-baseRate, 0)
	if hi <= 0 {
		return 0, fmt.Errorf("%w: baseRate=%v demasiado cercano a 1", ErrParametro, baseRate)
	}

	target := float64(nPerVariant)
	nMin := nNecesario(hi)
	if nMin > target {
		return 0, fmt.Errorf("%w: nPerVariant=%d insuficiente para baseRate=%v (mínimo > %.0f)", ErrInsuficiente, nPerVariant, baseRate, nMin)
	}
	if nMin == target {
		return hi, nil
	}

	lo := hi * 0.5
	for lo > 0 && nNecesario(lo) <= target {
		lo *= 0.5
	}
	if lo == 0 {
		return 0, fmt.Errorf("%w: nPerVariant=%d fuera de rango numérico", ErrParametro, nPerVariant)
	}

	const maxIter = 128
	for range maxIter {
		mid := lo + 0.5*(hi-lo)
		if mid == lo || mid == hi {
			break
		}
		if nNecesario(mid) > target {
			lo = mid
		} else {
			hi = mid
		}
	}

	return hi, nil
}
