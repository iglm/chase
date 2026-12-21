package cienciageneral

import "math"

// PotenciaDosMedias calcula la potencia de la prueba t de dos muestras
// independientes (n por grupo, diferencia delta, desviación sigma, alfa
// bilateral) integrando la t no central sobre la ji escalada.
func PotenciaDosMedias(n int, delta, sigma, alfa float64) (float64, error) {
	if n < 2 || sigma <= 0 || alfa <= 0 || alfa >= 1 {
		return 0, errf("n>=2, sigma>0 y alfa en (0,1)")
	}
	gl := float64(2*n - 2)
	ncp := math.Abs(delta) / (sigma * math.Sqrt(2/float64(n)))
	tcrit := TCuantil(1-alfa/2, gl)
	return potenciaTNoCentral(ncp, gl, tcrit), nil
}

// potenciaTNoCentral: P(|T| > tcrit) con T = (Z+ncp)/s, s=sqrt(chi2_gl/gl),
// por cuadratura Simpson sobre s.
func potenciaTNoCentral(ncp, gl, tcrit float64) float64 {
	lg, _ := math.Lgamma(gl / 2)
	logC := (gl/2)*math.Log(gl) - (gl/2-1)*math.Log(2) - lg
	sMax := math.Sqrt(Chi2Cuantil(0.9999999, gl) / gl)
	const ns = 400
	hs := sMax / ns
	suma := 0.0
	for i := 0; i <= ns; i++ {
		s := float64(i) * hs
		var dens float64
		if s > 0 {
			dens = math.Exp(logC + (gl-1)*math.Log(s) - gl*s*s/2)
		}
		prob := 1 - NormalCDF(tcrit*s-ncp) + NormalCDF(-tcrit*s-ncp)
		peso := 1.0
		if i > 0 && i < ns {
			if i%2 == 1 {
				peso = 4
			} else {
				peso = 2
			}
		}
		suma += peso * dens * prob
	}
	return suma * hs / 3
}

// TamanoMuestraDosMedias busca el menor n por grupo que alcanza la
// potencia objetivo (búsqueda creciente acotada a 100000).
func TamanoMuestraDosMedias(delta, sigma, alfa, potenciaObjetivo float64) (int, float64, error) {
	if delta == 0 || sigma <= 0 || potenciaObjetivo <= 0 || potenciaObjetivo >= 1 {
		return 0, 0, errf("delta != 0, sigma > 0, potencia en (0,1)")
	}
	for n := 2; n <= 100000; n++ {
		p, err := PotenciaDosMedias(n, delta, sigma, alfa)
		if err != nil {
			return 0, 0, err
		}
		if p >= potenciaObjetivo {
			return n, p, nil
		}
		// Salto seguro cuando aún falta mucho (aprox normal).
		if p < potenciaObjetivo-0.2 && n > 10 {
			n += n / 4
		}
	}
	return 0, 0, errf("no se alcanzó la potencia con n<=100000")
}

// fNoCentralCDF: CDF F no central por mezcla Poisson de betas incompletas.
func fNoCentralCDF(f, gl1, gl2, lambda float64) float64 {
	if f <= 0 {
		return 0
	}
	x := gl1 * f / (gl1*f + gl2)
	suma := 0.0
	// Pesos Poisson(lambda/2) por recurrencia desde la moda.
	mediaP := lambda / 2
	peso := math.Exp(-mediaP)
	for j := 0; j < 10000; j++ {
		suma += peso * betaIncompleta(x, gl1/2+float64(j), gl2/2)
		if j > int(mediaP)+10 && peso < 1e-14 {
			break
		}
		peso *= mediaP / float64(j+1)
	}
	return suma
}

// PotenciaANOVA: potencia de la F de un factor con k grupos, n por grupo
// y efecto f de Cohen (desviación de medias / sigma).
func PotenciaANOVA(k, n int, fCohen, alfa float64) (float64, error) {
	if k < 2 || n < 2 || fCohen < 0 || alfa <= 0 || alfa >= 1 {
		return 0, errf("k>=2, n>=2, f>=0, alfa en (0,1)")
	}
	gl1 := float64(k - 1)
	gl2 := float64(k * (n - 1))
	lambda := fCohen * fCohen * float64(k*n)
	fcrit := FCuantil(1-alfa, gl1, gl2)
	return 1 - fNoCentralCDF(fcrit, gl1, gl2, lambda), nil
}

// TamanoMuestraANOVA busca el menor n por grupo para la potencia objetivo.
func TamanoMuestraANOVA(k int, fCohen, alfa, potenciaObjetivo float64) (int, float64, error) {
	if fCohen <= 0 {
		return 0, 0, errf("f de Cohen debe ser > 0")
	}
	for n := 2; n <= 100000; n++ {
		p, err := PotenciaANOVA(k, n, fCohen, alfa)
		if err != nil {
			return 0, 0, err
		}
		if p >= potenciaObjetivo {
			return n, p, nil
		}
		if p < potenciaObjetivo-0.2 && n > 10 {
			n += n / 4
		}
	}
	return 0, 0, errf("no se alcanzó la potencia con n<=100000")
}

// PotenciaProporciones: dos proporciones, n por grupo, aproximación
// normal con varianza bajo H0 agrupada (declarada).
func PotenciaProporciones(n int, p1, p2, alfa float64) (float64, error) {
	if n < 1 || p1 <= 0 || p1 >= 1 || p2 <= 0 || p2 >= 1 || alfa <= 0 || alfa >= 1 {
		return 0, errf("proporciones y alfa en (0,1), n>=1")
	}
	pbar := 0.5 * (p1 + p2)
	se0 := math.Sqrt(2 * pbar * (1 - pbar) / float64(n))
	se1 := math.Sqrt((p1*(1-p1) + p2*(1-p2)) / float64(n))
	z := NormalCuantil(1 - alfa/2)
	d := math.Abs(p1 - p2)
	return NormalCDF((d-z*se0)/se1) + NormalCDF((-d-z*se0)/se1), nil
}

// TamanoMuestraProporciones busca el menor n por grupo.
func TamanoMuestraProporciones(p1, p2, alfa, potenciaObjetivo float64) (int, float64, error) {
	if p1 == p2 {
		return 0, 0, errf("p1 y p2 iguales: sin efecto que detectar")
	}
	for n := 2; n <= 1000000; n++ {
		p, err := PotenciaProporciones(n, p1, p2, alfa)
		if err != nil {
			return 0, 0, err
		}
		if p >= potenciaObjetivo {
			return n, p, nil
		}
		if p < potenciaObjetivo-0.2 && n > 10 {
			n += n / 4
		}
	}
	return 0, 0, errf("no se alcanzó la potencia")
}

// PotenciaCorrelacion: correlación r con n pares, vía Fisher z.
func PotenciaCorrelacion(n int, r, alfa float64) (float64, error) {
	if n < 4 || math.Abs(r) >= 1 || alfa <= 0 || alfa >= 1 {
		return 0, errf("n>=4, |r|<1, alfa en (0,1)")
	}
	zr := 0.5 * math.Log((1+r)/(1-r))
	se := 1 / math.Sqrt(float64(n-3))
	z := NormalCuantil(1 - alfa/2)
	return NormalCDF(math.Abs(zr)/se-z) + NormalCDF(-math.Abs(zr)/se-z), nil
}

// TamanoMuestraCorrelacion busca el menor n.
func TamanoMuestraCorrelacion(r, alfa, potenciaObjetivo float64) (int, float64, error) {
	if r == 0 {
		return 0, 0, errf("r = 0: sin efecto que detectar")
	}
	for n := 4; n <= 1000000; n++ {
		p, err := PotenciaCorrelacion(n, r, alfa)
		if err != nil {
			return 0, 0, err
		}
		if p >= potenciaObjetivo {
			return n, p, nil
		}
	}
	return 0, 0, errf("no se alcanzó la potencia")
}

// RepeticionesDBCA sugiere repeticiones (bloques) para detectar delta con
// coeficiente de variación cv (fracción) sobre la media: sigma = cv*media,
// y usa la potencia t de dos medias como aproximación declarada del
// contraste entre dos tratamientos del DBCA.
func RepeticionesDBCA(media, cv, delta, alfa, potenciaObjetivo float64) (int, float64, error) {
	if media == 0 || cv <= 0 {
		return 0, 0, errf("media != 0 y cv > 0")
	}
	return TamanoMuestraDosMedias(delta, math.Abs(media)*cv, alfa, potenciaObjetivo)
}
