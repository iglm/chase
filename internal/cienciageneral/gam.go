package cienciageneral

import (
	"math"
	"sort"
)

// ResultadoGAM es un modelo aditivo generalizado acotado: términos suaves
// de splines B cúbicos penalizados (penalización de segundas diferencias)
// más términos lineales opcionales, respuesta gaussiana identidad.
// Lambda por término se elige por GCV con búsqueda por coordenadas sobre
// rejilla logarítmica. Límites declarados: <= 4 suaves, sin interacciones
// tensoriales ni familias no gaussianas.
type ResultadoGAM struct {
	Intercepto float64
	// Coeficientes lineales (si hubo términos lineales).
	BetaLineal []float64
	// Lambdas elegidos por suave.
	Lambdas []float64
	// GradosLibertadEfectivos totales (traza de la matriz sombrero).
	GradosLibertadEfectivos float64
	Sigma2                  float64
	GCV                     float64
	R2Ajustado              float64
	Ajustados               []float64
	Residuos                []float64

	suaves []suaveGAM
}

type suaveGAM struct {
	nudos     []float64 // nudos internos + borde repetido (vector completo)
	coefs     []float64
	mediaBase float64 // centrado para identificabilidad
	centro    []float64
}

// baseBSpline evalúa la base B-spline cúbica (grado 3) en x con el vector
// de nudos completo dado, por Cox-de Boor.
func baseBSpline(x float64, nudos []float64, grado int) []float64 {
	nBase := len(nudos) - grado - 1
	B := make([]float64, nBase)
	// Localizar intervalo.
	lo := nudos[grado]
	hi := nudos[len(nudos)-grado-1]
	if x < lo {
		x = lo
	}
	if x > hi {
		x = hi
	}
	// Grado 0.
	actual := make([]float64, len(nudos)-1)
	for i := 0; i < len(nudos)-1; i++ {
		if x >= nudos[i] && x < nudos[i+1] {
			actual[i] = 1
		}
	}
	if x == hi {
		// Último intervalo no degenerado.
		for i := len(nudos) - 2; i >= 0; i-- {
			if nudos[i] < nudos[i+1] {
				actual = make([]float64, len(nudos)-1)
				actual[i] = 1
				break
			}
		}
	}
	for g := 1; g <= grado; g++ {
		siguiente := make([]float64, len(nudos)-1-g)
		for i := range siguiente {
			den1 := nudos[i+g] - nudos[i]
			if den1 > 0 {
				siguiente[i] += (x - nudos[i]) / den1 * actual[i]
			}
			den2 := nudos[i+g+1] - nudos[i+1]
			if den2 > 0 {
				siguiente[i] += (nudos[i+g+1] - x) / den2 * actual[i+1]
			}
		}
		actual = siguiente
	}
	copy(B, actual)
	return B
}

func nudosCuantiles(x []float64, nBase int) []float64 {
	ordenado := append([]float64(nil), x...)
	sort.Float64s(ordenado)
	minX, maxX := ordenado[0], ordenado[len(ordenado)-1]
	// nBase = nudosInternos + grado + 1
	internos := nBase - 4
	nudos := []float64{minX, minX, minX, minX}
	for i := 1; i <= internos; i++ {
		p := float64(i) / float64(internos+1)
		nudos = append(nudos, cuantilOrdenado(ordenado, p))
	}
	nudos = append(nudos, maxX, maxX, maxX, maxX)
	return nudos
}

// GAM ajusta y ~ s(x1) + s(x2) + ... + lineales. suaves es la matriz de
// covariables suaves (n x m, m<=4); nBases por suave (<= 20); lineales
// puede ser nil.
func GAM(suaves [][]float64, lineales [][]float64, y []float64, nBases int) (*ResultadoGAM, error) {
	n, m, err := validarMatriz(suaves, "suaves")
	if err != nil {
		return nil, err
	}
	if m > 4 {
		return nil, errf("GAM acotado a <= 4 términos suaves (recibidos %d)", m)
	}
	if len(y) != n {
		return nil, errf("y con %d valores para %d filas", len(y), n)
	}
	if nBases < 4 || nBases > 20 {
		return nil, errf("nBases en [4,20]")
	}
	nLin := 0
	if lineales != nil {
		nl, dl, err := validarMatriz(lineales, "lineales")
		if err != nil {
			return nil, err
		}
		if nl != n {
			return nil, errf("lineales con %d filas", nl)
		}
		nLin = dl
	}
	// Diseño completo: intercepto | lineales | bases centradas por suave.
	type bloque struct{ inicio, ancho int }
	bloques := make([]bloque, m)
	suavesInfo := make([]suaveGAM, m)
	anchoTotal := 1 + nLin + m*nBases
	diseno := make([][]float64, n)
	for i := range diseno {
		diseno[i] = make([]float64, anchoTotal)
		diseno[i][0] = 1
		for j := 0; j < nLin; j++ {
			diseno[i][1+j] = lineales[i][j]
		}
	}
	for s := 0; s < m; s++ {
		col := make([]float64, n)
		for i := 0; i < n; i++ {
			col[i] = suaves[i][s]
		}
		nudos := nudosCuantiles(col, nBases)
		centro := make([]float64, nBases)
		bases := make([][]float64, n)
		for i := 0; i < n; i++ {
			bases[i] = baseBSpline(col[i], nudos, 3)
			for j := 0; j < nBases; j++ {
				centro[j] += bases[i][j] / float64(n)
			}
		}
		inicio := 1 + nLin + s*nBases
		bloques[s] = bloque{inicio, nBases}
		suavesInfo[s] = suaveGAM{nudos: nudos, centro: centro}
		for i := 0; i < n; i++ {
			for j := 0; j < nBases; j++ {
				diseno[i][inicio+j] = bases[i][j] - centro[j]
			}
		}
	}
	// Penalización D'D de segundas diferencias por bloque.
	penalizacion := func(lambdas []float64) [][]float64 {
		P := make([][]float64, anchoTotal)
		for i := range P {
			P[i] = make([]float64, anchoTotal)
		}
		for s, b := range bloques {
			for j := 0; j+2 < b.ancho; j++ {
				// fila de D: e_j - 2 e_{j+1} + e_{j+2}
				idx := []int{b.inicio + j, b.inicio + j + 1, b.inicio + j + 2}
				coef := []float64{1, -2, 1}
				for a := 0; a < 3; a++ {
					for c := 0; c < 3; c++ {
						P[idx[a]][idx[c]] += lambdas[s] * coef[a] * coef[c]
					}
				}
			}
		}
		return P
	}
	XtX := multiplicar(transpuesta(diseno), diseno)
	Xty := multiplicarVector(transpuesta(diseno), y)
	ajustar := func(lambdas []float64) (beta []float64, gcv, edf float64, ajustados []float64, ok bool) {
		P := penalizacion(lambdas)
		A := copiarMatriz(XtX)
		for i := range A {
			for j := range A[i] {
				A[i][j] += P[i][j]
			}
			A[i][i] += 1e-10
		}
		beta, _, _, err := resolver(A, Xty)
		if err != nil {
			return nil, math.Inf(1), 0, nil, false
		}
		Ainv, err := inversa(A)
		if err != nil {
			return nil, math.Inf(1), 0, nil, false
		}
		// edf = tr(X A^-1 X') = tr(A^-1 XtX)
		edf = 0
		for i := 0; i < anchoTotal; i++ {
			for j := 0; j < anchoTotal; j++ {
				edf += Ainv[i][j] * XtX[j][i]
			}
		}
		ajustados = multiplicarVector(diseno, beta)
		rss := 0.0
		for i := range y {
			rss += (y[i] - ajustados[i]) * (y[i] - ajustados[i])
		}
		den := 1 - edf/float64(n)
		if den <= 0.01 {
			return beta, math.Inf(1), edf, ajustados, false
		}
		gcv = (rss / float64(n)) / (den * den)
		return beta, gcv, edf, ajustados, true
	}
	// GCV por coordenadas sobre rejilla log10 lambda en [-4, 6].
	lambdas := make([]float64, m)
	for i := range lambdas {
		lambdas[i] = 1
	}
	_, mejorGCV, _, _, _ := ajustar(lambdas)
	for pasada := 0; pasada < 3; pasada++ {
		for s := 0; s < m; s++ {
			for logL := -4.0; logL <= 6.01; logL += 0.25 {
				candidato := append([]float64(nil), lambdas...)
				candidato[s] = math.Pow(10, logL)
				_, gcv, _, _, ok := ajustar(candidato)
				if ok && gcv < mejorGCV {
					mejorGCV = gcv
					lambdas = candidato
				}
			}
		}
	}
	beta, gcv, edf, ajustados, ok := ajustar(lambdas)
	if !ok {
		return nil, errf("GAM no convergió (GCV inválido)")
	}
	rss, tss := 0.0, 0.0
	my := media(y)
	for i := range y {
		rss += (y[i] - ajustados[i]) * (y[i] - ajustados[i])
		tss += (y[i] - my) * (y[i] - my)
	}
	res := &ResultadoGAM{
		Intercepto: beta[0], Lambdas: lambdas,
		GradosLibertadEfectivos: edf, GCV: gcv,
		Ajustados: ajustados, Residuos: make([]float64, n),
	}
	if nLin > 0 {
		res.BetaLineal = append([]float64(nil), beta[1:1+nLin]...)
	}
	if float64(n)-edf > 0 {
		res.Sigma2 = rss / (float64(n) - edf)
	}
	if tss > 0 {
		res.R2Ajustado = 1 - (rss/(float64(n)-edf))/(tss/float64(n-1))
	}
	for i := range y {
		res.Residuos[i] = y[i] - ajustados[i]
	}
	for s, b := range bloques {
		suavesInfo[s].coefs = append([]float64(nil), beta[b.inicio:b.inicio+b.ancho]...)
	}
	res.suaves = suavesInfo
	return res, nil
}

// EfectoSuave evalúa el término suave s (centrado) en x.
func (g *ResultadoGAM) EfectoSuave(s int, x float64) float64 {
	su := g.suaves[s]
	base := baseBSpline(x, su.nudos, 3)
	v := 0.0
	for j := range base {
		v += (base[j] - su.centro[j]) * su.coefs[j]
	}
	return v
}

// PrediceGAM predice para filas nuevas (suaves y lineales como en el ajuste).
func (g *ResultadoGAM) PrediceGAM(suaves, lineales [][]float64) ([]float64, error) {
	n, m, err := validarMatriz(suaves, "suaves")
	if err != nil {
		return nil, err
	}
	if m != len(g.suaves) {
		return nil, errf("se esperaban %d covariables suaves", len(g.suaves))
	}
	out := make([]float64, n)
	for i := 0; i < n; i++ {
		v := g.Intercepto
		for s := 0; s < m; s++ {
			v += g.EfectoSuave(s, suaves[i][s])
		}
		for j, b := range g.BetaLineal {
			if lineales == nil || j >= len(lineales[i]) {
				return nil, errf("faltan términos lineales en la fila %d", i)
			}
			v += b * lineales[i][j]
		}
		out[i] = v
	}
	return out, nil
}
