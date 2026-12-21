package cienciageneral

import (
	"math"
	"sort"
)

// PuntoEspacial es una observación georreferenciada (coordenadas planas,
// p. ej. metros; el llamador proyecta).
type PuntoEspacial struct {
	X, Y, Valor float64
}

// ModeloVariograma es la forma de la semivarianza teórica.
type ModeloVariograma string

const (
	VariogramaEsferico    ModeloVariograma = "esferico"
	VariogramaExponencial ModeloVariograma = "exponencial"
	VariogramaGaussiano   ModeloVariograma = "gaussiano"
)

// VariogramaAjustado reúne pepita, meseta parcial y rango.
type VariogramaAjustado struct {
	Modelo        ModeloVariograma
	Pepita        float64 // nugget
	MesetaParcial float64 // sill parcial
	Rango         float64
	// Empírico usado en el ajuste.
	Distancias []float64
	Gamma      []float64
	Pares      []int
	SSE        float64 // suma ponderada de cuadrados del ajuste
}

// Semivarianza teórica gamma(h).
func (v *VariogramaAjustado) Semivarianza(h float64) float64 {
	if h <= 0 {
		return 0
	}
	var forma float64
	switch v.Modelo {
	case VariogramaEsferico:
		if h >= v.Rango {
			forma = 1
		} else {
			u := h / v.Rango
			forma = 1.5*u - 0.5*u*u*u
		}
	case VariogramaExponencial:
		forma = 1 - math.Exp(-3*h/v.Rango)
	case VariogramaGaussiano:
		forma = 1 - math.Exp(-3*(h/v.Rango)*(h/v.Rango))
	}
	return v.Pepita + v.MesetaParcial*forma
}

// Covarianza C(h) = meseta total - gamma(h), con C(0) = meseta total.
func (v *VariogramaAjustado) Covarianza(h float64) float64 {
	if h <= 0 {
		return v.Pepita + v.MesetaParcial
	}
	return v.MesetaParcial * (1 - (v.Semivarianza(h)-v.Pepita)/v.MesetaParcial)
}

// VariogramaEmpirico calcula gamma por clases de distancia (nClases hasta
// distanciaMaxima; 0 = mitad de la distancia máxima entre pares).
func VariogramaEmpirico(puntos []PuntoEspacial, nClases int, distanciaMaxima float64) (distancias, gamma []float64, pares []int, err error) {
	if len(puntos) < 4 {
		return nil, nil, nil, errf("se necesitan >= 4 puntos")
	}
	if nClases < 2 {
		nClases = 10
	}
	maxD := 0.0
	for i := range puntos {
		for j := i + 1; j < len(puntos); j++ {
			d := distancia(puntos[i], puntos[j])
			if d > maxD {
				maxD = d
			}
		}
	}
	if distanciaMaxima <= 0 {
		distanciaMaxima = maxD / 2
	}
	ancho := distanciaMaxima / float64(nClases)
	sumas := make([]float64, nClases)
	sumaD := make([]float64, nClases)
	pares = make([]int, nClases)
	for i := range puntos {
		for j := i + 1; j < len(puntos); j++ {
			d := distancia(puntos[i], puntos[j])
			if d > distanciaMaxima || d == 0 {
				continue
			}
			clase := int(d / ancho)
			if clase >= nClases {
				clase = nClases - 1
			}
			dif := puntos[i].Valor - puntos[j].Valor
			sumas[clase] += 0.5 * dif * dif
			sumaD[clase] += d
			pares[clase]++
		}
	}
	for c := 0; c < nClases; c++ {
		if pares[c] > 0 {
			distancias = append(distancias, sumaD[c]/float64(pares[c]))
			gamma = append(gamma, sumas[c]/float64(pares[c]))
		}
	}
	paresFiltrados := pares[:0]
	// Reconstruir pares alineados con las clases no vacías.
	paresFiltrados = nil
	idx := 0
	for c := 0; c < nClases; c++ {
		if pares[c] > 0 {
			paresFiltrados = append(paresFiltrados, pares[c])
			idx++
		}
	}
	_ = idx
	if len(distancias) < 3 {
		return nil, nil, nil, errf("variograma empírico con menos de 3 clases pobladas")
	}
	return distancias, gamma, paresFiltrados, nil
}

func distancia(a, b PuntoEspacial) float64 {
	return math.Hypot(a.X-b.X, a.Y-b.Y)
}

// AjustarVariograma ajusta pepita/meseta/rango por mínimos cuadrados
// ponderados por número de pares (BFGS en escala log, multirarranque).
func AjustarVariograma(puntos []PuntoEspacial, modelo ModeloVariograma, nClases int) (*VariogramaAjustado, error) {
	if modelo != VariogramaEsferico && modelo != VariogramaExponencial && modelo != VariogramaGaussiano {
		return nil, errf("modelo de variograma desconocido %q", modelo)
	}
	distancias, gamma, pares, err := VariogramaEmpirico(puntos, nClases, 0)
	if err != nil {
		return nil, err
	}
	valores := make([]float64, len(puntos))
	for i, p := range puntos {
		valores[i] = p.Valor
	}
	varTotal := varianzaMuestral(valores)
	if varTotal <= 0 {
		return nil, errf("valores constantes: sin variograma")
	}
	objetivo := func(params []float64) float64 {
		v := &VariogramaAjustado{
			Modelo: modelo,
			Pepita: math.Exp(params[0]), MesetaParcial: math.Exp(params[1]),
			Rango: math.Exp(params[2]),
		}
		sse := 0.0
		for i := range distancias {
			dif := gamma[i] - v.Semivarianza(distancias[i])
			sse += float64(pares[i]) * dif * dif
		}
		return sse
	}
	maxD := distancias[len(distancias)-1]
	mejorSSE := math.Inf(1)
	var mejorParams []float64
	for _, fracPepita := range []float64{0.01, 0.2, 0.5} {
		for _, fracRango := range []float64{0.25, 0.6, 1.2} {
			inicio := []float64{
				math.Log(fracPepita * varTotal),
				math.Log((1 - fracPepita) * varTotal),
				math.Log(fracRango * maxD),
			}
			params, sse, _ := bfgs(objetivo, inicio, 300)
			if sse < mejorSSE {
				mejorSSE, mejorParams = sse, params
			}
		}
	}
	return &VariogramaAjustado{
		Modelo: modelo,
		Pepita: math.Exp(mejorParams[0]), MesetaParcial: math.Exp(mejorParams[1]),
		Rango:      math.Exp(mejorParams[2]),
		Distancias: distancias, Gamma: gamma, Pares: pares, SSE: mejorSSE,
	}, nil
}

// PrediccionKriging es la predicción ordinaria con su varianza.
type PrediccionKriging struct {
	Valor    float64
	Varianza float64
}

// KrigingOrdinario predice en puntos destino con el variograma ajustado
// (media constante desconocida). VecinosMax>0 limita a los vecinos más
// cercanos (kriging local); 0 usa todos (n moderado).
func KrigingOrdinario(puntos []PuntoEspacial, v *VariogramaAjustado, destinos [][2]float64, vecinosMax int) ([]PrediccionKriging, error) {
	if len(puntos) < 3 || v == nil {
		return nil, errf("kriging necesita >= 3 puntos y variograma")
	}
	out := make([]PrediccionKriging, len(destinos))
	for di, destino := range destinos {
		// Selección de vecinos.
		idx := make([]int, len(puntos))
		for i := range idx {
			idx[i] = i
		}
		sort.Slice(idx, func(a, b int) bool {
			da := math.Hypot(puntos[idx[a]].X-destino[0], puntos[idx[a]].Y-destino[1])
			db := math.Hypot(puntos[idx[b]].X-destino[0], puntos[idx[b]].Y-destino[1])
			return da < db
		})
		if vecinosMax > 0 && vecinosMax < len(idx) {
			idx = idx[:vecinosMax]
		}
		m := len(idx)
		// Sistema [C 1; 1' 0] [w; mu] = [c; 1]
		A := make([][]float64, m+1)
		for i := range A {
			A[i] = make([]float64, m+1)
		}
		b := make([]float64, m+1)
		for i := 0; i < m; i++ {
			for j := 0; j < m; j++ {
				A[i][j] = v.Covarianza(distancia(puntos[idx[i]], puntos[idx[j]]))
			}
			A[i][m] = 1
			A[m][i] = 1
			b[i] = v.Covarianza(math.Hypot(puntos[idx[i]].X-destino[0], puntos[idx[i]].Y-destino[1]))
		}
		b[m] = 1
		sol, _, _, err := resolver(A, b)
		if err != nil {
			// Pepita numérica de rescate declarada.
			for i := 0; i < m; i++ {
				A[i][i] += 1e-9 * (v.Pepita + v.MesetaParcial)
			}
			sol, _, _, err = resolver(A, b)
			if err != nil {
				return nil, errf("kriging singular en destino %d", di)
			}
		}
		valor := 0.0
		for i := 0; i < m; i++ {
			valor += sol[i] * puntos[idx[i]].Valor
		}
		varianza := v.Covarianza(0)
		for i := 0; i < m; i++ {
			varianza -= sol[i] * b[i]
		}
		varianza -= sol[m]
		if varianza < 0 && varianza > -1e-9 {
			varianza = 0
		}
		out[di] = PrediccionKriging{Valor: valor, Varianza: varianza}
	}
	return out, nil
}

// KrigingValidacionCruzada: error dejando uno fuera (LOO) con el mismo
// variograma; devuelve RMSE y error medio.
func KrigingValidacionCruzada(puntos []PuntoEspacial, v *VariogramaAjustado, vecinosMax int) (rmse, sesgo float64, err error) {
	n := len(puntos)
	if n < 4 {
		return 0, 0, errf("se necesitan >= 4 puntos")
	}
	sumaCuad, suma := 0.0, 0.0
	for i := 0; i < n; i++ {
		resto := make([]PuntoEspacial, 0, n-1)
		for j := 0; j < n; j++ {
			if j != i {
				resto = append(resto, puntos[j])
			}
		}
		pred, err := KrigingOrdinario(resto, v, [][2]float64{{puntos[i].X, puntos[i].Y}}, vecinosMax)
		if err != nil {
			return 0, 0, err
		}
		e := pred[0].Valor - puntos[i].Valor
		suma += e
		sumaCuad += e * e
	}
	return math.Sqrt(sumaCuad / float64(n)), suma / float64(n), nil
}

// --- Moran / LISA ---

// PesosKNN construye pesos binarios de k vecinos más cercanos,
// estandarizados por fila. Coordenadas [][2]float64.
func PesosKNN(coords [][2]float64, k int) ([][]float64, error) {
	n := len(coords)
	if n < 3 || k < 1 || k >= n {
		return nil, errf("k en [1,n) y n>=3")
	}
	W := make([][]float64, n)
	for i := range W {
		W[i] = make([]float64, n)
		idx := make([]int, 0, n-1)
		for j := 0; j < n; j++ {
			if j != i {
				idx = append(idx, j)
			}
		}
		sort.Slice(idx, func(a, b int) bool {
			da := math.Hypot(coords[i][0]-coords[idx[a]][0], coords[i][1]-coords[idx[a]][1])
			db := math.Hypot(coords[i][0]-coords[idx[b]][0], coords[i][1]-coords[idx[b]][1])
			return da < db
		})
		for _, j := range idx[:k] {
			W[i][j] = 1 / float64(k)
		}
	}
	return W, nil
}

// PesosBandaDistancia: pesos binarios dentro de la banda (sin incluir
// auto), estandarizados por fila; filas sin vecinos quedan en cero.
func PesosBandaDistancia(coords [][2]float64, banda float64) ([][]float64, error) {
	n := len(coords)
	if n < 3 || banda <= 0 {
		return nil, errf("n>=3 y banda>0")
	}
	W := make([][]float64, n)
	for i := range W {
		W[i] = make([]float64, n)
		vecinos := 0
		for j := 0; j < n; j++ {
			if i != j && math.Hypot(coords[i][0]-coords[j][0], coords[i][1]-coords[j][1]) <= banda {
				W[i][j] = 1
				vecinos++
			}
		}
		if vecinos > 0 {
			for j := range W[i] {
				W[i][j] /= float64(vecinos)
			}
		}
	}
	return W, nil
}

// ResultadoMoran resume la I de Moran global.
type ResultadoMoran struct {
	I            float64
	Esperado     float64 // -1/(n-1) bajo aleatoriedad
	Varianza     float64 // bajo normalidad
	Z            float64
	P            float64 // bilateral normal
	PPermutacion float64 // unilateral (I_perm >= I), NaN si no se pidió
}

// MoranI calcula la I de Moran con pesos W (se usan tal cual; típico
// estandarizados por fila). permutaciones>0 añade p por permutación sembrada.
func MoranI(valores []float64, W [][]float64, permutaciones int, semilla int64) (*ResultadoMoran, error) {
	n := len(valores)
	if n < 3 || len(W) != n {
		return nil, errf("valores y W incompatibles")
	}
	calcular := func(v []float64) float64 {
		m := media(v)
		z := make([]float64, n)
		den := 0.0
		for i := range v {
			z[i] = v[i] - m
			den += z[i] * z[i]
		}
		if den == 0 {
			return math.NaN()
		}
		num, s0 := 0.0, 0.0
		for i := 0; i < n; i++ {
			for j := 0; j < n; j++ {
				num += W[i][j] * z[i] * z[j]
				s0 += W[i][j]
			}
		}
		if s0 == 0 {
			return math.NaN()
		}
		return (float64(n) / s0) * (num / den)
	}
	I := calcular(valores)
	if math.IsNaN(I) {
		return nil, errf("valores constantes o pesos nulos")
	}
	// Varianza bajo normalidad (Cliff & Ord).
	s0, s1, s2 := 0.0, 0.0, 0.0
	for i := 0; i < n; i++ {
		fila, col := 0.0, 0.0
		for j := 0; j < n; j++ {
			s0 += W[i][j]
			s1 += 0.5 * (W[i][j] + W[j][i]) * (W[i][j] + W[j][i])
			fila += W[i][j]
			col += W[j][i]
		}
		s2 += (fila + col) * (fila + col)
	}
	nf := float64(n)
	esperado := -1 / (nf - 1)
	// E[I^2] bajo aleatorización (Cliff & Ord) con curtosis empírica b2.
	m := media(valores)
	sumaZ2, sumaZ4 := 0.0, 0.0
	for _, v := range valores {
		z := v - m
		sumaZ2 += z * z
		sumaZ4 += z * z * z * z
	}
	b2 := (sumaZ4 / nf) / math.Pow(sumaZ2/nf, 2)
	eI2 := (nf*((nf*nf-3*nf+3)*s1-nf*s2+3*s0*s0) -
		b2*((nf*nf-nf)*s1-2*nf*s2+6*s0*s0)) /
		((nf - 1) * (nf - 2) * (nf - 3) * s0 * s0)
	varianza := eI2 - esperado*esperado
	if varianza < 0 || math.IsNaN(varianza) {
		varianza = 0
	}
	res := &ResultadoMoran{I: I, Esperado: esperado, Varianza: varianza, PPermutacion: math.NaN()}
	if varianza > 0 {
		res.Z = (I - esperado) / math.Sqrt(varianza)
		res.P = 2 * (1 - NormalCDF(math.Abs(res.Z)))
	}
	if permutaciones > 0 {
		r := nuevoRNG(semilla)
		conteo := 0
		for perm := 0; perm < permutaciones; perm++ {
			idx := make([]int, n)
			for i := range idx {
				idx[i] = i
			}
			r.shuffle(idx)
			vp := make([]float64, n)
			for i, id := range idx {
				vp[i] = valores[id]
			}
			if calcular(vp) >= I {
				conteo++
			}
		}
		res.PPermutacion = float64(conteo+1) / float64(permutaciones+1)
	}
	return res, nil
}

// ResultadoLISA por sitio.
type ResultadoLISA struct {
	Indice       int
	Ilocal       float64
	Cuadrante    string // "alto-alto", "bajo-bajo", "alto-bajo", "bajo-alto"
	PPermutacion float64
}

// LISA calcula la I local de Moran con p por permutación condicional
// (se permutan los demás valores manteniendo el del sitio).
func LISA(valores []float64, W [][]float64, permutaciones int, semilla int64) ([]ResultadoLISA, error) {
	n := len(valores)
	if n < 4 || len(W) != n {
		return nil, errf("valores y W incompatibles")
	}
	m := media(valores)
	z := make([]float64, n)
	sumaZ2 := 0.0
	for i := range valores {
		z[i] = valores[i] - m
		sumaZ2 += z[i] * z[i]
	}
	m2 := sumaZ2 / float64(n)
	if m2 == 0 {
		return nil, errf("valores constantes")
	}
	rezago := multiplicarVector(W, z)
	out := make([]ResultadoLISA, n)
	r := nuevoRNG(semilla)
	for i := 0; i < n; i++ {
		ilocal := z[i] / m2 * rezago[i]
		cuadrante := ""
		switch {
		case z[i] >= 0 && rezago[i] >= 0:
			cuadrante = "alto-alto"
		case z[i] < 0 && rezago[i] < 0:
			cuadrante = "bajo-bajo"
		case z[i] >= 0 && rezago[i] < 0:
			cuadrante = "alto-bajo"
		default:
			cuadrante = "bajo-alto"
		}
		p := math.NaN()
		if permutaciones > 0 {
			otros := make([]float64, 0, n-1)
			for j := 0; j < n; j++ {
				if j != i {
					otros = append(otros, z[j])
				}
			}
			conteo := 0
			for perm := 0; perm < permutaciones; perm++ {
				idx := make([]int, len(otros))
				for t := range idx {
					idx[t] = t
				}
				r.shuffle(idx)
				rez := 0.0
				pos := 0
				for j := 0; j < n; j++ {
					if j == i {
						continue
					}
					rez += W[i][j] * otros[idx[pos]]
					pos++
				}
				ilPerm := z[i] / m2 * rez
				if math.Abs(ilPerm) >= math.Abs(ilocal) {
					conteo++
				}
			}
			p = float64(conteo+1) / float64(permutaciones+1)
		}
		out[i] = ResultadoLISA{Indice: i, Ilocal: ilocal, Cuadrante: cuadrante, PPermutacion: p}
	}
	return out, nil
}
