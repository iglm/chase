package estadistica

import (
	"fmt"
	"math"
)

// Funciones de distribución implementadas propias sobre las funciones
// beta y gamma incompletas regularizadas (fracción continua de Lentz y
// serie/fracción continua clásicas, cf. Numerical Recipes §6.2-6.4).

const (
	epsDist  = 3e-14
	fpMin    = 1e-300
	maxIterD = 500
)

// BetaIncompletaRegularizada devuelve I_x(a,b).
func BetaIncompletaRegularizada(x, a, b float64) (float64, error) {
	if x < 0 || x > 1 || a <= 0 || b <= 0 {
		return 0, fmt.Errorf("%w: beta incompleta x=%v a=%v b=%v", ErrParametro, x, a, b)
	}
	if x == 0 || x == 1 {
		return x, nil
	}
	lg, _ := math.Lgamma(a + b)
	la, _ := math.Lgamma(a)
	lb, _ := math.Lgamma(b)
	bt := math.Exp(lg - la - lb + a*math.Log(x) + b*math.Log1p(-x))
	if x < (a+1)/(a+b+2) {
		return bt * fraccionContinuaBeta(x, a, b) / a, nil
	}
	return 1 - bt*fraccionContinuaBeta(1-x, b, a)/b, nil
}

func fraccionContinuaBeta(x, a, b float64) float64 {
	qab, qap, qam := a+b, a+1, a-1
	c := 1.0
	d := 1 - qab*x/qap
	if math.Abs(d) < fpMin {
		d = fpMin
	}
	d = 1 / d
	h := d
	for m := 1; m <= maxIterD; m++ {
		mf := float64(m)
		m2 := 2 * mf
		aa := mf * (b - mf) * x / ((qam + m2) * (a + m2))
		d = 1 + aa*d
		if math.Abs(d) < fpMin {
			d = fpMin
		}
		c = 1 + aa/c
		if math.Abs(c) < fpMin {
			c = fpMin
		}
		d = 1 / d
		h *= d * c
		aa = -(a + mf) * (qab + mf) * x / ((a + m2) * (qap + m2))
		d = 1 + aa*d
		if math.Abs(d) < fpMin {
			d = fpMin
		}
		c = 1 + aa/c
		if math.Abs(c) < fpMin {
			c = fpMin
		}
		d = 1 / d
		del := d * c
		h *= del
		if math.Abs(del-1) < epsDist {
			break
		}
	}
	return h
}

// GammaIncompletaRegularizadaP devuelve P(a,x) = γ(a,x)/Γ(a).
func GammaIncompletaRegularizadaP(a, x float64) (float64, error) {
	if a <= 0 || x < 0 {
		return 0, fmt.Errorf("%w: gamma incompleta a=%v x=%v", ErrParametro, a, x)
	}
	if x == 0 {
		return 0, nil
	}
	if x < a+1 {
		return serieGammaP(a, x), nil
	}
	return 1 - fraccionContinuaGammaQ(a, x), nil
}

// GammaIncompletaRegularizadaQ devuelve Q(a,x) = 1-P(a,x).
func GammaIncompletaRegularizadaQ(a, x float64) (float64, error) {
	if a <= 0 || x < 0 {
		return 0, fmt.Errorf("%w: gamma incompleta a=%v x=%v", ErrParametro, a, x)
	}
	if x == 0 {
		return 1, nil
	}
	if x < a+1 {
		return 1 - serieGammaP(a, x), nil
	}
	return fraccionContinuaGammaQ(a, x), nil
}

func serieGammaP(a, x float64) float64 {
	lg, _ := math.Lgamma(a)
	ap := a
	suma := 1 / a
	del := suma
	for i := 0; i < maxIterD; i++ {
		ap++
		del *= x / ap
		suma += del
		if math.Abs(del) < math.Abs(suma)*epsDist {
			break
		}
	}
	return suma * math.Exp(-x+a*math.Log(x)-lg)
}

func fraccionContinuaGammaQ(a, x float64) float64 {
	lg, _ := math.Lgamma(a)
	b := x + 1 - a
	c := 1 / fpMin
	d := 1 / b
	h := d
	for i := 1; i <= maxIterD; i++ {
		an := -float64(i) * (float64(i) - a)
		b += 2
		d = an*d + b
		if math.Abs(d) < fpMin {
			d = fpMin
		}
		c = b + an/c
		if math.Abs(c) < fpMin {
			c = fpMin
		}
		d = 1 / d
		del := d * c
		h *= del
		if math.Abs(del-1) < epsDist {
			break
		}
	}
	return math.Exp(-x+a*math.Log(x)-lg) * h
}

// CDFNormal devuelve Φ(z).
func CDFNormal(z float64) float64 {
	return 0.5 * math.Erfc(-z/math.Sqrt2)
}

// CuantilNormal devuelve Φ⁻¹(p) por bisección sobre CDFNormal.
func CuantilNormal(p float64) (float64, error) {
	if p <= 0 || p >= 1 {
		return 0, fmt.Errorf("%w: p=%v fuera de (0,1)", ErrParametro, p)
	}
	return cuantilPorBiseccion(p, -40, 40, CDFNormal), nil
}

// CDFT devuelve P(T<=t) para t de Student con gl grados de libertad.
func CDFT(t, gl float64) (float64, error) {
	if gl <= 0 {
		return 0, fmt.Errorf("%w: gl=%v", ErrParametro, gl)
	}
	x := gl / (gl + t*t)
	ib, err := BetaIncompletaRegularizada(x, gl/2, 0.5)
	if err != nil {
		return 0, err
	}
	if t >= 0 {
		return 1 - 0.5*ib, nil
	}
	return 0.5 * ib, nil
}

// ValorPBilateralT devuelve P(|T|>=|t|).
func ValorPBilateralT(t, gl float64) (float64, error) {
	if gl <= 0 {
		return 0, fmt.Errorf("%w: gl=%v", ErrParametro, gl)
	}
	return BetaIncompletaRegularizada(gl/(gl+t*t), gl/2, 0.5)
}

// CuantilT devuelve el cuantil p de la t de Student.
func CuantilT(p, gl float64) (float64, error) {
	if p <= 0 || p >= 1 || gl <= 0 {
		return 0, fmt.Errorf("%w: p=%v gl=%v", ErrParametro, p, gl)
	}
	cdf := func(t float64) float64 { v, _ := CDFT(t, gl); return v }
	lo, hi := -1.0, 1.0
	for cdf(lo) > p {
		lo *= 2
	}
	for cdf(hi) < p {
		hi *= 2
	}
	return cuantilPorBiseccion(p, lo, hi, cdf), nil
}

// CDFF devuelve P(F<=f) con gl1, gl2 grados de libertad.
func CDFF(f, gl1, gl2 float64) (float64, error) {
	if gl1 <= 0 || gl2 <= 0 {
		return 0, fmt.Errorf("%w: gl1=%v gl2=%v", ErrParametro, gl1, gl2)
	}
	if f <= 0 {
		return 0, nil
	}
	return BetaIncompletaRegularizada(gl1*f/(gl1*f+gl2), gl1/2, gl2/2)
}

// SupervivenciaF devuelve P(F>=f), calculada sin cancelación.
func SupervivenciaF(f, gl1, gl2 float64) (float64, error) {
	if gl1 <= 0 || gl2 <= 0 {
		return 0, fmt.Errorf("%w: gl1=%v gl2=%v", ErrParametro, gl1, gl2)
	}
	if f <= 0 {
		return 1, nil
	}
	return BetaIncompletaRegularizada(gl2/(gl2+gl1*f), gl2/2, gl1/2)
}

// CuantilF devuelve el cuantil p de la distribución F.
func CuantilF(p, gl1, gl2 float64) (float64, error) {
	if p <= 0 || p >= 1 || gl1 <= 0 || gl2 <= 0 {
		return 0, fmt.Errorf("%w: p=%v gl1=%v gl2=%v", ErrParametro, p, gl1, gl2)
	}
	cdf := func(f float64) float64 { v, _ := CDFF(f, gl1, gl2); return v }
	hi := 1.0
	for cdf(hi) < p {
		hi *= 2
		if hi > 1e15 {
			break
		}
	}
	return cuantilPorBiseccion(p, 0, hi, cdf), nil
}

// CDFChiCuadrado devuelve P(X<=x) con gl grados de libertad.
func CDFChiCuadrado(x, gl float64) (float64, error) {
	if gl <= 0 {
		return 0, fmt.Errorf("%w: gl=%v", ErrParametro, gl)
	}
	if x <= 0 {
		return 0, nil
	}
	return GammaIncompletaRegularizadaP(gl/2, x/2)
}

// SupervivenciaChiCuadrado devuelve P(X>=x), sin cancelación.
func SupervivenciaChiCuadrado(x, gl float64) (float64, error) {
	if gl <= 0 {
		return 0, fmt.Errorf("%w: gl=%v", ErrParametro, gl)
	}
	if x <= 0 {
		return 1, nil
	}
	return GammaIncompletaRegularizadaQ(gl/2, x/2)
}

// CuantilChiCuadrado devuelve el cuantil p de chi-cuadrado.
func CuantilChiCuadrado(p, gl float64) (float64, error) {
	if p <= 0 || p >= 1 || gl <= 0 {
		return 0, fmt.Errorf("%w: p=%v gl=%v", ErrParametro, p, gl)
	}
	cdf := func(x float64) float64 { v, _ := CDFChiCuadrado(x, gl); return v }
	hi := math.Max(gl, 1)
	for cdf(hi) < p {
		hi *= 2
		if hi > 1e15 {
			break
		}
	}
	return cuantilPorBiseccion(p, 0, hi, cdf), nil
}

func cuantilPorBiseccion(p, lo, hi float64, cdf func(float64) float64) float64 {
	for i := 0; i < 200; i++ {
		mid := 0.5 * (lo + hi)
		if cdf(mid) < p {
			lo = mid
		} else {
			hi = mid
		}
		if hi-lo <= 1e-13*math.Max(1, math.Abs(mid)) {
			break
		}
	}
	return 0.5 * (lo + hi)
}
