package estadistica

import (
	"fmt"
	"math"
)

// ResultadoPruebaT es el resultado de una prueba t (p bilateral).
type ResultadoPruebaT struct {
	Estadistico     float64
	GradosLibertad  float64
	ValorP          float64 // bilateral
	Diferencia      float64 // media - mu0, o media1-media2, o media de diferencias
	ErrorEstandar   float64
	IntervaloConf95 [2]float64 // para Diferencia
}

func resultadoT(diferencia, se, gl float64) (ResultadoPruebaT, error) {
	if se <= 0 || gl <= 0 {
		return ResultadoPruebaT{}, ErrSingular
	}
	t := diferencia / se
	p, err := ValorPBilateralT(t, gl)
	if err != nil {
		return ResultadoPruebaT{}, err
	}
	tCrit, err := CuantilT(0.975, gl)
	if err != nil {
		return ResultadoPruebaT{}, err
	}
	return ResultadoPruebaT{
		Estadistico: t, GradosLibertad: gl, ValorP: p,
		Diferencia: diferencia, ErrorEstandar: se,
		IntervaloConf95: [2]float64{diferencia - tCrit*se, diferencia + tCrit*se},
	}, nil
}

// PruebaTUnaMuestra contrasta media(x) = mu0.
func PruebaTUnaMuestra(x []float64, mu0 float64) (ResultadoPruebaT, error) {
	if err := validar(x, 2); err != nil {
		return ResultadoPruebaT{}, err
	}
	media, _ := Media(x)
	sd, _ := DesviacionMuestral(x)
	return resultadoT(media-mu0, sd/math.Sqrt(float64(len(x))), float64(len(x)-1))
}

// PruebaTDosMuestras contrasta media(x) = media(y). Con varianzasIguales
// usa la varianza agrupada (Student); si no, Welch con gl de
// Welch-Satterthwaite.
func PruebaTDosMuestras(x, y []float64, varianzasIguales bool) (ResultadoPruebaT, error) {
	if err := validar(x, 2); err != nil {
		return ResultadoPruebaT{}, err
	}
	if err := validar(y, 2); err != nil {
		return ResultadoPruebaT{}, err
	}
	mx, _ := Media(x)
	my, _ := Media(y)
	vx, _ := VarianzaMuestral(x)
	vy, _ := VarianzaMuestral(y)
	nx, ny := float64(len(x)), float64(len(y))
	if varianzasIguales {
		sp2 := ((nx-1)*vx + (ny-1)*vy) / (nx + ny - 2)
		return resultadoT(mx-my, math.Sqrt(sp2*(1/nx+1/ny)), nx+ny-2)
	}
	ax, ay := vx/nx, vy/ny
	gl := (ax + ay) * (ax + ay) / (ax*ax/(nx-1) + ay*ay/(ny-1))
	return resultadoT(mx-my, math.Sqrt(ax+ay), gl)
}

// PruebaTPareada contrasta media(x-y) = 0 con pares alineados.
func PruebaTPareada(x, y []float64) (ResultadoPruebaT, error) {
	if len(x) != len(y) {
		return ResultadoPruebaT{}, ErrLongitudes
	}
	if err := validar(x, 2); err != nil {
		return ResultadoPruebaT{}, err
	}
	if err := validar(y, 2); err != nil {
		return ResultadoPruebaT{}, err
	}
	d := make([]float64, len(x))
	for i := range x {
		d[i] = x[i] - y[i]
	}
	return PruebaTUnaMuestra(d, 0)
}

// IntervaloConfianzaMedia devuelve el IC de nivel dado (p. ej. 0.95) para
// la media usando la t de Student.
func IntervaloConfianzaMedia(x []float64, nivel float64) (inferior, superior float64, err error) {
	if nivel <= 0 || nivel >= 1 {
		return 0, 0, fmt.Errorf("%w: nivel=%v fuera de (0,1)", ErrParametro, nivel)
	}
	if err := validar(x, 2); err != nil {
		return 0, 0, err
	}
	media, _ := Media(x)
	sd, _ := DesviacionMuestral(x)
	tCrit, err := CuantilT(0.5+nivel/2, float64(len(x)-1))
	if err != nil {
		return 0, 0, err
	}
	margen := tCrit * sd / math.Sqrt(float64(len(x)))
	return media - margen, media + margen, nil
}

// IntervaloConfianzaMediaSigma es el IC con desviación poblacional conocida (z).
func IntervaloConfianzaMediaSigma(x []float64, sigma, nivel float64) (inferior, superior float64, err error) {
	if nivel <= 0 || nivel >= 1 || sigma <= 0 {
		return 0, 0, fmt.Errorf("%w: sigma=%v nivel=%v", ErrParametro, sigma, nivel)
	}
	if err := validar(x, 1); err != nil {
		return 0, 0, err
	}
	media, _ := Media(x)
	z, err := CuantilNormal(0.5 + nivel/2)
	if err != nil {
		return 0, 0, err
	}
	margen := z * sigma / math.Sqrt(float64(len(x)))
	return media - margen, media + margen, nil
}

// ResultadoANOVA es el resultado de un ANOVA de un factor.
type ResultadoANOVA struct {
	F                   float64
	ValorP              float64
	GLEntre, GLDentro   int
	SumaCuadradosEntre  float64
	SumaCuadradosDentro float64
	SumaCuadradosTotal  float64
	CuadradoMedioEntre  float64
	CuadradoMedioDentro float64
	MediasGrupos        []float64
	MediaGlobal         float64
	N                   int
	EtaCuadrado         float64 // SC_entre / SC_total
}

// ANOVAUnFactor contrasta la igualdad de medias entre k>=2 grupos.
func ANOVAUnFactor(grupos ...[]float64) (ResultadoANOVA, error) {
	k := len(grupos)
	if k < 2 {
		return ResultadoANOVA{}, fmt.Errorf("%w: se necesitan al menos 2 grupos", ErrInsuficiente)
	}
	n := 0
	sumaTotal := 0.0
	medias := make([]float64, k)
	for i, g := range grupos {
		if err := validar(g, 1); err != nil {
			return ResultadoANOVA{}, err
		}
		medias[i], _ = Media(g)
		n += len(g)
		for _, v := range g {
			sumaTotal += v
		}
	}
	if n <= k {
		return ResultadoANOVA{}, fmt.Errorf("%w: n=%d debe superar grupos=%d", ErrInsuficiente, n, k)
	}
	mediaGlobal := sumaTotal / float64(n)
	var scEntre, scDentro float64
	for i, g := range grupos {
		d := medias[i] - mediaGlobal
		scEntre += float64(len(g)) * d * d
		for _, v := range g {
			dv := v - medias[i]
			scDentro += dv * dv
		}
	}
	glEntre, glDentro := k-1, n-k
	cmEntre := scEntre / float64(glEntre)
	cmDentro := scDentro / float64(glDentro)
	if cmDentro == 0 {
		return ResultadoANOVA{}, ErrSingular
	}
	f := cmEntre / cmDentro
	p, err := SupervivenciaF(f, float64(glEntre), float64(glDentro))
	if err != nil {
		return ResultadoANOVA{}, err
	}
	scTotal := scEntre + scDentro
	eta := 0.0
	if scTotal > 0 {
		eta = scEntre / scTotal
	}
	return ResultadoANOVA{
		F: f, ValorP: p, GLEntre: glEntre, GLDentro: glDentro,
		SumaCuadradosEntre: scEntre, SumaCuadradosDentro: scDentro,
		SumaCuadradosTotal: scTotal, CuadradoMedioEntre: cmEntre,
		CuadradoMedioDentro: cmDentro, MediasGrupos: medias,
		MediaGlobal: mediaGlobal, N: n, EtaCuadrado: eta,
	}, nil
}

// ResultadoChiCuadrado es el resultado de chi-cuadrado de independencia.
type ResultadoChiCuadrado struct {
	Estadistico    float64
	GradosLibertad int
	ValorP         float64
	Esperados      [][]float64
	N              float64
}

// ChiCuadradoIndependencia contrasta independencia en una tabla de
// contingencia r×c (r,c>=2), sin corrección de Yates.
func ChiCuadradoIndependencia(tabla [][]float64) (ResultadoChiCuadrado, error) {
	r := len(tabla)
	if r < 2 {
		return ResultadoChiCuadrado{}, fmt.Errorf("%w: tabla con menos de 2 filas", ErrInsuficiente)
	}
	c := len(tabla[0])
	if c < 2 {
		return ResultadoChiCuadrado{}, fmt.Errorf("%w: tabla con menos de 2 columnas", ErrInsuficiente)
	}
	sumaFilas := make([]float64, r)
	sumaCols := make([]float64, c)
	total := 0.0
	for i, fila := range tabla {
		if len(fila) != c {
			return ResultadoChiCuadrado{}, ErrLongitudes
		}
		for j, v := range fila {
			if v < 0 || math.IsNaN(v) || math.IsInf(v, 0) {
				return ResultadoChiCuadrado{}, fmt.Errorf("%w: celda [%d][%d]=%v", ErrParametro, i, j, v)
			}
			sumaFilas[i] += v
			sumaCols[j] += v
			total += v
		}
	}
	if total == 0 {
		return ResultadoChiCuadrado{}, ErrSingular
	}
	esperados := make([][]float64, r)
	chi2 := 0.0
	for i := range tabla {
		esperados[i] = make([]float64, c)
		for j := range tabla[i] {
			e := sumaFilas[i] * sumaCols[j] / total
			if e == 0 {
				return ResultadoChiCuadrado{}, ErrSingular
			}
			esperados[i][j] = e
			d := tabla[i][j] - e
			chi2 += d * d / e
		}
	}
	gl := (r - 1) * (c - 1)
	p, err := SupervivenciaChiCuadrado(chi2, float64(gl))
	if err != nil {
		return ResultadoChiCuadrado{}, err
	}
	return ResultadoChiCuadrado{
		Estadistico: chi2, GradosLibertad: gl, ValorP: p,
		Esperados: esperados, N: total,
	}, nil
}
