package cienciageneral

import "math"

// ResultadoMixto es un modelo lineal mixto con interceptos aleatorios
// (uno o varios factores de agrupación cruzados, p. ej. finca y año),
// ajustado por REML perfilado acotado: V = sigma2 (I + sum_k lambda_k
// Z_k Z_k'), lambda_k = sigma2_k / sigma2, optimizado en log-lambda por
// Nelder-Mead. Límite declarado: sin pendientes aleatorias y n moderado
// (la inversión de V es densa O(n^3) por evaluación).
type ResultadoMixto struct {
	Beta          []float64 // efectos fijos GLS
	ErrorEstandar []float64
	// Varianzas: residual y una por factor de agrupación.
	VarianzaResidual float64
	VarianzasGrupo   []float64
	// BLUPs por factor: BLUPs[k][nivel].
	BLUPs [][]float64
	// Niveles por factor (etiquetas ordenadas como aparecen codificadas).
	Niveles   [][]int
	LogREML   float64
	Ajustados []float64 // X beta + Z u
	Residuos  []float64
}

// ModeloLinealMixto ajusta y = X beta + sum_k Z_k u_k + e.
// grupos[k][i] es el código entero del nivel del factor k para la
// observación i (códigos arbitrarios; se recodifican por aparición).
// X debe incluir la columna de intercepto si se desea.
func ModeloLinealMixto(X [][]float64, y []float64, grupos [][]int) (*ResultadoMixto, error) {
	n, p, err := validarMatriz(X, "X")
	if err != nil {
		return nil, err
	}
	if len(y) != n {
		return nil, errf("y con %d valores para %d filas", len(y), n)
	}
	if len(grupos) == 0 {
		return nil, errf("sin factores de agrupación: use regresión ordinaria")
	}
	if n > 600 {
		return nil, errf("n=%d supera el límite acotado 600 del REML denso", n)
	}
	// Recodificar niveles.
	codigos := make([][]int, len(grupos))
	niveles := make([][]int, len(grupos))
	for k, g := range grupos {
		if len(g) != n {
			return nil, errf("grupo %d con %d códigos para %d observaciones", k, len(g), n)
		}
		mapa := map[int]int{}
		codigos[k] = make([]int, n)
		for i, c := range g {
			if _, ok := mapa[c]; !ok {
				mapa[c] = len(niveles[k])
				niveles[k] = append(niveles[k], c)
			}
			codigos[k][i] = mapa[c]
		}
		if len(niveles[k]) < 2 {
			return nil, errf("grupo %d con un solo nivel", k)
		}
	}
	// Matriz de covarianza escalada H(lambda) = I + sum lambda_k Z_k Z_k'.
	construirH := func(lambda []float64) [][]float64 {
		H := identidad(n)
		for k := range codigos {
			if lambda[k] == 0 {
				continue
			}
			for i := 0; i < n; i++ {
				for j := 0; j < n; j++ {
					if codigos[k][i] == codigos[k][j] {
						H[i][j] += lambda[k]
					}
				}
			}
		}
		return H
	}
	// REML perfilado: dado lambda, sigma2 = r' H^-1 r / (n-p).
	// Todo por Cholesky de H (definida positiva): sin inversa densa.
	evaluar := func(lambda []float64) (logREML float64, beta []float64, sigma2 float64, cholH [][]float64, XtHinvX [][]float64, ok bool) {
		H := construirH(lambda)
		cholH, err := cholesky(H)
		if err != nil {
			return math.Inf(-1), nil, 0, nil, nil, false
		}
		logDetH := 0.0
		for i := 0; i < n; i++ {
			logDetH += 2 * math.Log(cholH[i][i])
		}
		// H^-1 X por columnas y H^-1 y.
		HinvX := make([][]float64, n)
		for i := range HinvX {
			HinvX[i] = make([]float64, p)
		}
		for j := 0; j < p; j++ {
			col := make([]float64, n)
			for i := 0; i < n; i++ {
				col[i] = X[i][j]
			}
			sol := resolverConCholesky(cholH, col)
			for i := 0; i < n; i++ {
				HinvX[i][j] = sol[i]
			}
		}
		Hinvy := resolverConCholesky(cholH, y)
		XtHinvX = multiplicar(transpuesta(X), HinvX)
		XtHinvy := multiplicarVector(transpuesta(X), Hinvy)
		cholXt, err := cholesky(XtHinvX)
		if err != nil {
			return math.Inf(-1), nil, 0, nil, nil, false
		}
		beta = resolverConCholesky(cholXt, XtHinvy)
		logDetXtHinvX := 0.0
		for j := 0; j < p; j++ {
			logDetXtHinvX += 2 * math.Log(cholXt[j][j])
		}
		r := make([]float64, n)
		Xb := multiplicarVector(X, beta)
		for i := range r {
			r[i] = y[i] - Xb[i]
		}
		Hinvr := resolverConCholesky(cholH, r)
		quad := 0.0
		for i := range r {
			quad += r[i] * Hinvr[i]
		}
		if quad <= 0 {
			return math.Inf(-1), nil, 0, nil, nil, false
		}
		sigma2 = quad / float64(n-p)
		logREML = -0.5 * (float64(n-p)*math.Log(sigma2) + logDetH + logDetXtHinvX + float64(n-p))
		return logREML, beta, sigma2, cholH, XtHinvX, true
	}
	K := len(grupos)
	objetivo := func(logLambda []float64) float64 {
		lambda := make([]float64, K)
		for i, v := range logLambda {
			if v < -18 {
				v = -18
			}
			if v > 12 {
				v = 12
			}
			lambda[i] = math.Exp(v)
		}
		ll, _, _, _, _, ok := evaluar(lambda)
		if !ok {
			return 1e18
		}
		return -ll
	}
	inicio := make([]float64, K) // lambda = 1
	pasos := make([]float64, K)
	for i := range pasos {
		pasos[i] = 1
	}
	logLambdaOpt, _, _ := nelderMead(objetivo, inicio, pasos, 400)
	lambda := make([]float64, K)
	for i, v := range logLambdaOpt {
		lambda[i] = math.Exp(math.Max(-18, math.Min(12, v)))
		if lambda[i] < 1e-9 {
			lambda[i] = 0
		}
	}
	logREML, beta, sigma2, cholH, XtHinvX, ok := evaluar(lambda)
	if !ok {
		return nil, errf("REML no convergió a una solución válida")
	}
	// Errores estándar de beta: sigma2 (X' H^-1 X)^-1.
	invXtHinvX, err := inversa(XtHinvX)
	if err != nil {
		return nil, err
	}
	res := &ResultadoMixto{
		Beta: beta, VarianzaResidual: sigma2, LogREML: logREML,
		Niveles: niveles, ErrorEstandar: make([]float64, p),
		VarianzasGrupo: make([]float64, K),
	}
	for j := 0; j < p; j++ {
		res.ErrorEstandar[j] = math.Sqrt(sigma2 * invXtHinvX[j][j])
	}
	for k := range lambda {
		res.VarianzasGrupo[k] = lambda[k] * sigma2
	}
	// BLUPs: u_k = lambda_k Z_k' H^-1 r.
	Xb := multiplicarVector(X, beta)
	r := make([]float64, n)
	for i := range r {
		r[i] = y[i] - Xb[i]
	}
	Hinvr := resolverConCholesky(cholH, r)
	res.BLUPs = make([][]float64, K)
	ajustados := append([]float64(nil), Xb...)
	for k := range codigos {
		res.BLUPs[k] = make([]float64, len(niveles[k]))
		for i := 0; i < n; i++ {
			res.BLUPs[k][codigos[k][i]] += lambda[k] * Hinvr[i]
		}
		for i := 0; i < n; i++ {
			ajustados[i] += res.BLUPs[k][codigos[k][i]]
		}
	}
	res.Ajustados = ajustados
	res.Residuos = make([]float64, n)
	for i := range y {
		res.Residuos[i] = y[i] - ajustados[i]
	}
	return res, nil
}
