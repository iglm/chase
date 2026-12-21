package cienciageneral

import "math"

// ResultadoRegresionRegularizada reúne ridge/lasso/Huber/cuantílica.
// X sin intercepto (se añade internamente, sin penalizar).
type ResultadoRegresionRegularizada struct {
	Metodo     string
	Intercepto float64
	Beta       []float64
	Lambda     float64 // ridge/lasso elegido (0 en Huber/cuantílica)
	Ajustados  []float64
	Residuos   []float64
	R2         float64
}

func prepararRegresion(X [][]float64, y []float64) (n, d int, mediasX []float64, mediaY float64, err error) {
	n, d, err = validarMatriz(X, "X")
	if err != nil {
		return 0, 0, nil, 0, err
	}
	if len(y) != n {
		return 0, 0, nil, 0, errf("y con %d valores para %d filas", len(y), n)
	}
	mediasX = make([]float64, d)
	for i := range X {
		for j := range X[i] {
			mediasX[j] += X[i][j] / float64(n)
		}
	}
	return n, d, mediasX, media(y), nil
}

func cerrarRegresion(metodo string, X [][]float64, y, beta []float64, mediasX []float64, mediaY, lambda float64) *ResultadoRegresionRegularizada {
	n := len(y)
	intercepto := mediaY
	for j := range beta {
		intercepto -= mediasX[j] * beta[j]
	}
	res := &ResultadoRegresionRegularizada{
		Metodo: metodo, Intercepto: intercepto, Beta: beta, Lambda: lambda,
		Ajustados: make([]float64, n), Residuos: make([]float64, n),
	}
	rss, tss := 0.0, 0.0
	for i := 0; i < n; i++ {
		pred := intercepto
		for j := range beta {
			pred += X[i][j] * beta[j]
		}
		res.Ajustados[i] = pred
		res.Residuos[i] = y[i] - pred
		rss += res.Residuos[i] * res.Residuos[i]
		tss += (y[i] - mediaY) * (y[i] - mediaY)
	}
	if tss > 0 {
		res.R2 = 1 - rss/tss
	}
	return res
}

// Ridge ajusta regresión ridge con lambda dado; lambda<0 lo elige por GCV
// sobre rejilla logarítmica.
func Ridge(X [][]float64, y []float64, lambda float64) (*ResultadoRegresionRegularizada, error) {
	n, d, mediasX, mediaY, err := prepararRegresion(X, y)
	if err != nil {
		return nil, err
	}
	// Centrar.
	Xc := make([][]float64, n)
	yc := make([]float64, n)
	for i := range Xc {
		Xc[i] = make([]float64, d)
		for j := range Xc[i] {
			Xc[i][j] = X[i][j] - mediasX[j]
		}
		yc[i] = y[i] - mediaY
	}
	XtX := multiplicar(transpuesta(Xc), Xc)
	Xty := multiplicarVector(transpuesta(Xc), yc)
	ajustar := func(lam float64) ([]float64, float64) {
		A := copiarMatriz(XtX)
		for j := 0; j < d; j++ {
			A[j][j] += lam
		}
		beta, _, _, err := resolver(A, Xty)
		if err != nil {
			return nil, math.Inf(1)
		}
		Ainv, err := inversa(A)
		if err != nil {
			return beta, math.Inf(1)
		}
		edf := 0.0
		for a := 0; a < d; a++ {
			for b := 0; b < d; b++ {
				edf += Ainv[a][b] * XtX[b][a]
			}
		}
		rss := 0.0
		for i := 0; i < n; i++ {
			pred := 0.0
			for j := 0; j < d; j++ {
				pred += Xc[i][j] * beta[j]
			}
			rss += (yc[i] - pred) * (yc[i] - pred)
		}
		den := 1 - edf/float64(n)
		if den <= 0.01 {
			return beta, math.Inf(1)
		}
		return beta, (rss / float64(n)) / (den * den)
	}
	if lambda < 0 {
		mejorGCV := math.Inf(1)
		for logL := -6.0; logL <= 8.01; logL += 0.25 {
			lam := math.Pow(10, logL)
			if _, gcv := ajustar(lam); gcv < mejorGCV {
				mejorGCV, lambda = gcv, lam
			}
		}
	}
	beta, _ := ajustar(lambda)
	if beta == nil {
		return nil, errf("ridge singular")
	}
	return cerrarRegresion("ridge", X, y, beta, mediasX, mediaY, lambda), nil
}

// Lasso ajusta por descenso por coordenadas sobre X estandarizada
// (penalización lambda * sum|beta_std|; la escala se declara: lambda en
// unidades de la respuesta por desviación de cada predictor, objetivo
// (1/2n) RSS + lambda ||beta_std||_1). lambda<0 elige por validación
// cruzada 5-fold sembrada sobre rejilla descendente.
func Lasso(X [][]float64, y []float64, lambda float64, semilla int64) (*ResultadoRegresionRegularizada, error) {
	n, d, mediasX, mediaY, err := prepararRegresion(X, y)
	if err != nil {
		return nil, err
	}
	desv := make([]float64, d)
	for j := 0; j < d; j++ {
		col := make([]float64, n)
		for i := 0; i < n; i++ {
			col[i] = X[i][j]
		}
		desv[j] = math.Sqrt(varianzaMuestral(col))
		if desv[j] == 0 {
			desv[j] = 1
		}
	}
	estandarizar := func(Xin [][]float64, medias, desvios []float64) [][]float64 {
		out := make([][]float64, len(Xin))
		for i := range Xin {
			out[i] = make([]float64, d)
			for j := 0; j < d; j++ {
				out[i][j] = (Xin[i][j] - medias[j]) / desvios[j]
			}
		}
		return out
	}
	ajustarStd := func(Xs [][]float64, yc []float64, lam float64) []float64 {
		nn := len(yc)
		beta := make([]float64, d)
		residuo := append([]float64(nil), yc...)
		normas := make([]float64, d)
		for j := 0; j < d; j++ {
			for i := 0; i < nn; i++ {
				normas[j] += Xs[i][j] * Xs[i][j]
			}
			normas[j] /= float64(nn)
		}
		for iter := 0; iter < 2000; iter++ {
			cambioMax := 0.0
			for j := 0; j < d; j++ {
				if normas[j] == 0 {
					continue
				}
				// residuo parcial: residuo + Xs_j * beta_j
				rho := 0.0
				for i := 0; i < nn; i++ {
					rho += Xs[i][j] * (residuo[i] + Xs[i][j]*beta[j])
				}
				rho /= float64(nn)
				nuevo := umbralSuave(rho, lam) / normas[j]
				if nuevo != beta[j] {
					dif := beta[j] - nuevo
					for i := 0; i < nn; i++ {
						residuo[i] += Xs[i][j] * dif
					}
					cambioMax = math.Max(cambioMax, math.Abs(dif))
					beta[j] = nuevo
				}
			}
			if cambioMax < 1e-10 {
				break
			}
		}
		return beta
	}
	Xs := estandarizar(X, mediasX, desv)
	yc := make([]float64, n)
	for i := range yc {
		yc[i] = y[i] - mediaY
	}
	if lambda < 0 {
		// lambda_max: menor lambda que anula todo.
		lambdaMax := 0.0
		for j := 0; j < d; j++ {
			s := 0.0
			for i := 0; i < n; i++ {
				s += Xs[i][j] * yc[i]
			}
			lambdaMax = math.Max(lambdaMax, math.Abs(s)/float64(n))
		}
		if lambdaMax == 0 {
			lambda = 0
		} else {
			r := nuevoRNG(semilla)
			idx := make([]int, n)
			for i := range idx {
				idx[i] = i
			}
			r.shuffle(idx)
			const pliegues = 5
			mejorError := math.Inf(1)
			for paso := 0; paso <= 40; paso++ {
				lam := lambdaMax * math.Pow(10, -3*float64(paso)/40)
				errorCV := 0.0
				for f := 0; f < pliegues; f++ {
					var Xtr, Xte [][]float64
					var ytr []float64
					var yte []float64
					for pos, id := range idx {
						if pos%pliegues == f {
							Xte = append(Xte, Xs[id])
							yte = append(yte, yc[id])
						} else {
							Xtr = append(Xtr, Xs[id])
							ytr = append(ytr, yc[id])
						}
					}
					betaStd := ajustarStd(Xtr, ytr, lam)
					for i := range Xte {
						pred := 0.0
						for j := 0; j < d; j++ {
							pred += Xte[i][j] * betaStd[j]
						}
						errorCV += (yte[i] - pred) * (yte[i] - pred)
					}
				}
				if errorCV < mejorError {
					mejorError, lambda = errorCV, lam
				}
			}
		}
	}
	betaStd := ajustarStd(Xs, yc, lambda)
	beta := make([]float64, d)
	for j := range beta {
		beta[j] = betaStd[j] / desv[j]
	}
	return cerrarRegresion("lasso", X, y, beta, mediasX, mediaY, lambda), nil
}

func umbralSuave(z, lam float64) float64 {
	if z > lam {
		return z - lam
	}
	if z < -lam {
		return z + lam
	}
	return 0
}

// Huber ajusta regresión robusta M de Huber por IRLS con escala MAD
// (constante de ajuste c=1.345 por defecto si c<=0).
func Huber(X [][]float64, y []float64, c float64) (*ResultadoRegresionRegularizada, error) {
	n, d, mediasX, mediaY, err := prepararRegresion(X, y)
	if err != nil {
		return nil, err
	}
	if c <= 0 {
		c = 1.345
	}
	// Diseño con intercepto.
	diseno := make([][]float64, n)
	for i := range diseno {
		diseno[i] = append([]float64{1}, X[i]...)
	}
	betaCompleto, _, err := minimosCuadrados(diseno, y)
	if err != nil {
		return nil, err
	}
	for iter := 0; iter < 100; iter++ {
		residuos := make([]float64, n)
		for i := 0; i < n; i++ {
			pred := 0.0
			for j := range betaCompleto {
				pred += diseno[i][j] * betaCompleto[j]
			}
			residuos[i] = y[i] - pred
		}
		med := mediana(residuos)
		desvAbs := make([]float64, n)
		for i := range residuos {
			desvAbs[i] = math.Abs(residuos[i] - med)
		}
		escala := 1.4826 * mediana(desvAbs)
		if escala <= 0 {
			break
		}
		// IRLS ponderado.
		p := d + 1
		XtWX := make([][]float64, p)
		XtWy := make([]float64, p)
		for a := 0; a < p; a++ {
			XtWX[a] = make([]float64, p)
		}
		for i := 0; i < n; i++ {
			u := residuos[i] / escala
			w := 1.0
			if math.Abs(u) > c {
				w = c / math.Abs(u)
			}
			for a := 0; a < p; a++ {
				for b := 0; b < p; b++ {
					XtWX[a][b] += w * diseno[i][a] * diseno[i][b]
				}
				XtWy[a] += w * diseno[i][a] * y[i]
			}
		}
		nuevo, _, _, err := resolver(XtWX, XtWy)
		if err != nil {
			return nil, err
		}
		cambio := 0.0
		for j := range nuevo {
			cambio = math.Max(cambio, math.Abs(nuevo[j]-betaCompleto[j]))
		}
		betaCompleto = nuevo
		if cambio < 1e-10 {
			break
		}
	}
	_ = mediasX
	_ = mediaY
	res := &ResultadoRegresionRegularizada{
		Metodo: "huber", Intercepto: betaCompleto[0],
		Beta:      append([]float64(nil), betaCompleto[1:]...),
		Ajustados: make([]float64, n), Residuos: make([]float64, n),
	}
	rss, tss := 0.0, 0.0
	for i := 0; i < n; i++ {
		pred := res.Intercepto
		for j := range res.Beta {
			pred += X[i][j] * res.Beta[j]
		}
		res.Ajustados[i] = pred
		res.Residuos[i] = y[i] - pred
		rss += res.Residuos[i] * res.Residuos[i]
		tss += (y[i] - mediaY) * (y[i] - mediaY)
	}
	if tss > 0 {
		res.R2 = 1 - rss/tss
	}
	return res, nil
}

// Cuantilica ajusta regresión cuantilíca (tau en (0,1)) minimizando la
// pérdida de verificación suavizada con recocido del suavizado
// (BFGS, gradiente numérico); el límite declarado es la aproximación
// suavizada final con epsilon = 1e-4 * escala de y.
func Cuantilica(X [][]float64, y []float64, tau float64) (*ResultadoRegresionRegularizada, error) {
	n, d, _, mediaY, err := prepararRegresion(X, y)
	if err != nil {
		return nil, err
	}
	if tau <= 0 || tau >= 1 {
		return nil, errf("tau fuera de (0,1)")
	}
	diseno := make([][]float64, n)
	for i := range diseno {
		diseno[i] = append([]float64{1}, X[i]...)
	}
	beta, _, err := minimosCuadrados(diseno, y)
	if err != nil {
		return nil, err
	}
	escalaY := math.Sqrt(varianzaMuestral(y))
	if escalaY == 0 {
		escalaY = 1
	}
	// Pérdida suavizada: rho_tau(u) aprox con Huber asimétrico.
	for _, epsRel := range []float64{0.1, 0.01, 0.001, 0.0001} {
		eps := epsRel * escalaY
		objetivo := func(b []float64) float64 {
			suma := 0.0
			for i := 0; i < n; i++ {
				pred := 0.0
				for j := range b {
					pred += diseno[i][j] * b[j]
				}
				u := y[i] - pred
				// Suavizado cuadrático cerca de 0.
				var rho float64
				if math.Abs(u) <= eps {
					rho = u*u/(4*eps) + (tau-0.5)*u + eps/4
				} else if u > 0 {
					rho = tau * u
				} else {
					rho = (tau - 1) * u
				}
				suma += rho
			}
			return suma
		}
		beta, _, _ = bfgs(objetivo, beta, 400)
	}
	res := &ResultadoRegresionRegularizada{
		Metodo: "cuantilica", Intercepto: beta[0],
		Beta:      append([]float64(nil), beta[1:]...),
		Ajustados: make([]float64, n), Residuos: make([]float64, n),
	}
	rss, tss := 0.0, 0.0
	for i := 0; i < n; i++ {
		pred := res.Intercepto
		for j := range res.Beta {
			pred += X[i][j] * res.Beta[j]
		}
		res.Ajustados[i] = pred
		res.Residuos[i] = y[i] - pred
		rss += res.Residuos[i] * res.Residuos[i]
		tss += (y[i] - mediaY) * (y[i] - mediaY)
	}
	if tss > 0 {
		res.R2 = 1 - rss/tss
	}
	_ = d
	return res, nil
}

// PrediceRegresion aplica intercepto + X beta.
func (r *ResultadoRegresionRegularizada) PrediceRegresion(X [][]float64) []float64 {
	out := make([]float64, len(X))
	for i := range X {
		v := r.Intercepto
		for j, b := range r.Beta {
			v += X[i][j] * b
		}
		out[i] = v
	}
	return out
}
