package estadistica

import (
	"fmt"
	"math"
)

// ResultadoAB es el resultado de una prueba z bilateral para dos proporciones
// independientes (variante B frente a control A).
type ResultadoAB struct {
	ProporcionA     float64
	ProporcionB     float64
	Diferencia      float64 // pB - pA
	EstadisticoZ    float64
	ValorP          float64    // bilateral
	ErrorEstandar   float64    // error estándar no agrupado (Wald) para el IC
	IntervaloConf95 [2]float64 // IC 95% de Wald para pB - pA
}

// PruebaZDosProporciones ejecuta una prueba z bilateral de dos proporciones
// independientes usando la proporción agrupada para el estadístico z y el
// error estándar no agrupado (Wald) para el intervalo de confianza al 95%.
func PruebaZDosProporciones(convA, nA, convB, nB int) (ResultadoAB, error) {
	if nA <= 0 || nB <= 0 {
		return ResultadoAB{}, fmt.Errorf("%w: tamaños de muestra deben ser > 0 (nA=%d nB=%d)", ErrParametro, nA, nB)
	}
	if convA < 0 || convA > nA || convB < 0 || convB > nB {
		return ResultadoAB{}, fmt.Errorf("%w: conversiones fuera de rango (convA=%d/%d convB=%d/%d)", ErrParametro, convA, nA, convB, nB)
	}

	nfA, nfB := float64(nA), float64(nB)
	pA := float64(convA) / nfA
	pB := float64(convB) / nfB
	diff := pB - pA

	pPool := float64(convA+convB) / (nfA + nfB)
	sePool := math.Sqrt(pPool * (1 - pPool) * (1/nfA + 1/nfB))
	if sePool <= 0 {
		return ResultadoAB{}, ErrSingular
	}

	z := diff / sePool
	// Se evalúa en -|z| para evitar cancelación catastrófica en la cola derecha.
	pVal := 2 * CDFNormal(-math.Abs(z))

	seWald := math.Sqrt(pA*(1-pA)/nfA + pB*(1-pB)/nfB)
	zCrit, err := CuantilNormal(0.975)
	if err != nil {
		return ResultadoAB{}, err
	}

	return ResultadoAB{
		ProporcionA:     pA,
		ProporcionB:     pB,
		Diferencia:      diff,
		EstadisticoZ:    z,
		ValorP:          pVal,
		ErrorEstandar:   seWald,
		IntervaloConf95: [2]float64{diff - zCrit*seWald, diff + zCrit*seWald},
	}, nil
}

// TamanoMuestraAB calcula el tamaño de muestra mínimo por variante (asignación
// 1:1) para detectar un efecto mínimo absoluto mdeAbs sobre baseRate en una
// prueba z bilateral de dos proporciones con nivel alpha y potencia power.
func TamanoMuestraAB(baseRate, mdeAbs, alpha, power float64) (int, error) {
	if !esFinito(baseRate) || !esFinito(mdeAbs) || !esFinito(alpha) || !esFinito(power) {
		return 0, fmt.Errorf("%w: parámetros no finitos", ErrParametro)
	}
	if baseRate <= 0 || baseRate >= 1 {
		return 0, fmt.Errorf("%w: baseRate=%v fuera de (0,1)", ErrParametro, baseRate)
	}
	if mdeAbs <= 0 {
		return 0, fmt.Errorf("%w: mdeAbs=%v debe ser > 0", ErrParametro, mdeAbs)
	}
	p2 := baseRate + mdeAbs
	if p2 <= 0 || p2 >= 1 {
		return 0, fmt.Errorf("%w: baseRate+mdeAbs=%v fuera de (0,1)", ErrParametro, p2)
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

	pBar := 0.5 * (baseRate + p2)
	termNull := zAlpha * math.Sqrt(2*pBar*(1-pBar))
	termAlt := zBeta * math.Sqrt(baseRate*(1-baseRate)+p2*(1-p2))
	n := ((termNull + termAlt) * (termNull + termAlt)) / (mdeAbs * mdeAbs)
	return int(math.Ceil(n)), nil
}

func esFinito(v float64) bool {
	return !math.IsNaN(v) && !math.IsInf(v, 0)
}
