package cienciageneral

import "math"

// FamiliaGLM es la familia de conteos del GLM.
type FamiliaGLM string

const (
	GLMPoisson          FamiliaGLM = "poisson"
	GLMBinomialNegativa FamiliaGLM = "binomial-negativa"
)

// ResultadoGLM es un GLM de conteos con enlace log por IRLS.
type ResultadoGLM struct {
	Familia       FamiliaGLM
	Beta          []float64
	ErrorEstandar []float64
	Z             []float64
	P             []float64
	// Theta de dispersión NB (Var = mu + mu^2/theta); +Inf en Poisson.
	Theta            float64
	Desviancia       float64
	DesvianciaNula   float64
	LogVerosimilitud float64
	AIC              float64
	// Dispersion de Pearson (chi2/gl): >1 sugiere sobredispersión.
	DispersionPearson float64
	Ajustados         []float64 // mu
	Iteraciones       int
	Convergio         bool
}

// GLMConteos ajusta Poisson o binomial negativa (theta por perfil:
// alterna IRLS de beta con Newton sobre theta) con enlace log y offset
// opcional (log-exposición; nil = sin offset). X incluye intercepto.
func GLMConteos(X [][]float64, y []float64, offset []float64, familia FamiliaGLM) (*ResultadoGLM, error) {
	n, p, err := validarMatriz(X, "X")
	if err != nil {
		return nil, err
	}
	if len(y) != n {
		return nil, errf("y con %d valores para %d filas", len(y), n)
	}
	for i, v := range y {
		if v < 0 {
			return nil, errf("conteo negativo en %d", i)
		}
	}
	if offset == nil {
		offset = make([]float64, n)
	}
	if len(offset) != n {
		return nil, errf("offset con %d valores", len(offset))
	}
	if familia != GLMPoisson && familia != GLMBinomialNegativa {
		return nil, errf("familia desconocida %q", familia)
	}
	theta := math.Inf(1)
	if familia == GLMBinomialNegativa {
		theta = 1
	}
	beta := make([]float64, p)
	// Inicio: intercepto en log(media) si la primera columna es constante.
	mediaY := math.Max(media(y), 0.1)
	beta[0] = math.Log(mediaY)
	var mu []float64
	convergio := false
	iterTotal := 0
	for ronda := 0; ronda < 30; ronda++ {
		var it int
		beta, mu, it, convergio = irlsConteos(X, y, offset, beta, theta)
		iterTotal += it
		if familia == GLMPoisson {
			break
		}
		nuevoTheta := thetaNB(y, mu, theta)
		if math.Abs(math.Log(nuevoTheta/theta)) < 1e-8 {
			theta = nuevoTheta
			break
		}
		theta = nuevoTheta
	}
	// Covarianza: (X' W X)^-1 con pesos IRLS finales.
	W := pesosConteos(mu, theta)
	XtWX := make([][]float64, p)
	for a := 0; a < p; a++ {
		XtWX[a] = make([]float64, p)
		for b := 0; b < p; b++ {
			s := 0.0
			for i := 0; i < n; i++ {
				s += X[i][a] * W[i] * X[i][b]
			}
			XtWX[a][b] = s
		}
	}
	cov, err := inversa(XtWX)
	if err != nil {
		return nil, err
	}
	res := &ResultadoGLM{
		Familia: familia, Beta: beta, Theta: theta, Ajustados: mu,
		Iteraciones: iterTotal, Convergio: convergio,
		ErrorEstandar: make([]float64, p), Z: make([]float64, p), P: make([]float64, p),
	}
	for j := 0; j < p; j++ {
		res.ErrorEstandar[j] = math.Sqrt(math.Max(cov[j][j], 0))
		if res.ErrorEstandar[j] > 0 {
			res.Z[j] = beta[j] / res.ErrorEstandar[j]
			res.P[j] = 2 * (1 - NormalCDF(math.Abs(res.Z[j])))
		}
	}
	res.LogVerosimilitud = logLikConteos(y, mu, theta)
	// Modelo nulo: solo intercepto con el mismo offset (mu proporcional).
	sumaY, sumaExp := 0.0, 0.0
	for i := range y {
		sumaY += y[i]
		sumaExp += math.Exp(offset[i])
	}
	muNulo := make([]float64, n)
	for i := range muNulo {
		muNulo[i] = sumaY / sumaExp * math.Exp(offset[i])
	}
	llNulo := logLikConteos(y, muNulo, theta)
	res.Desviancia = 2 * (logLikConteos(y, y, theta) - res.LogVerosimilitud)
	res.DesvianciaNula = 2 * (logLikConteos(y, y, theta) - llNulo)
	k := p
	if familia == GLMBinomialNegativa {
		k++
	}
	res.AIC = -2*res.LogVerosimilitud + 2*float64(k)
	chi2 := 0.0
	for i := range y {
		varMu := mu[i]
		if !math.IsInf(theta, 1) {
			varMu += mu[i] * mu[i] / theta
		}
		chi2 += (y[i] - mu[i]) * (y[i] - mu[i]) / varMu
	}
	if n > p {
		res.DispersionPearson = chi2 / float64(n-p)
	}
	return res, nil
}

func pesosConteos(mu []float64, theta float64) []float64 {
	W := make([]float64, len(mu))
	for i, m := range mu {
		if math.IsInf(theta, 1) {
			W[i] = m
		} else {
			W[i] = m / (1 + m/theta)
		}
	}
	return W
}

func irlsConteos(X [][]float64, y, offset, beta []float64, theta float64) ([]float64, []float64, int, bool) {
	n, p := len(X), len(X[0])
	beta = append([]float64(nil), beta...)
	mu := make([]float64, n)
	for iter := 0; iter < 100; iter++ {
		eta := multiplicarVector(X, beta)
		for i := range mu {
			mu[i] = math.Exp(math.Min(700, eta[i]+offset[i]))
		}
		W := pesosConteos(mu, theta)
		// z = eta + (y-mu)/mu  (respuesta de trabajo, sin offset)
		XtWX := make([][]float64, p)
		XtWz := make([]float64, p)
		for a := 0; a < p; a++ {
			XtWX[a] = make([]float64, p)
			for b := 0; b < p; b++ {
				s := 0.0
				for i := 0; i < n; i++ {
					s += X[i][a] * W[i] * X[i][b]
				}
				XtWX[a][b] = s
			}
			s := 0.0
			for i := 0; i < n; i++ {
				z := eta[i] + (y[i]-mu[i])/mu[i]
				s += X[i][a] * W[i] * z
			}
			XtWz[a] = s
		}
		nuevo, _, _, err := resolver(XtWX, XtWz)
		if err != nil {
			return beta, mu, iter, false
		}
		// Amortiguación si la verosimilitud empeora.
		llViejo := logLikConteos(y, mu, theta)
		paso := 1.0
		for paso > 1e-6 {
			candidato := make([]float64, p)
			for j := range candidato {
				candidato[j] = beta[j] + paso*(nuevo[j]-beta[j])
			}
			etaC := multiplicarVector(X, candidato)
			muC := make([]float64, n)
			for i := range muC {
				muC[i] = math.Exp(math.Min(700, etaC[i]+offset[i]))
			}
			if logLikConteos(y, muC, theta) >= llViejo-1e-10 {
				nuevo = candidato
				break
			}
			paso *= 0.5
		}
		cambio := 0.0
		for j := range beta {
			cambio = math.Max(cambio, math.Abs(nuevo[j]-beta[j]))
		}
		beta = nuevo
		if cambio < 1e-10 {
			eta := multiplicarVector(X, beta)
			for i := range mu {
				mu[i] = math.Exp(math.Min(700, eta[i]+offset[i]))
			}
			return beta, mu, iter + 1, true
		}
	}
	eta := multiplicarVector(X, beta)
	for i := range mu {
		mu[i] = math.Exp(math.Min(700, eta[i]+offset[i]))
	}
	return beta, mu, 100, false
}

// thetaNB estima theta por Newton sobre la log-verosimilitud perfilada
// (con mu fijo), en escala log theta.
func thetaNB(y, mu []float64, theta0 float64) float64 {
	f := func(lt []float64) float64 {
		return -logLikConteos(y, mu, math.Exp(lt[0]))
	}
	x, _, _ := bfgs(f, []float64{math.Log(math.Max(theta0, 1e-3))}, 100)
	theta := math.Exp(x[0])
	if theta > 1e6 {
		theta = 1e6
	}
	if theta < 1e-4 {
		theta = 1e-4
	}
	return theta
}

func logLikConteos(y, mu []float64, theta float64) float64 {
	ll := 0.0
	for i := range y {
		m := math.Max(mu[i], 1e-12)
		if math.IsInf(theta, 1) {
			lg, _ := math.Lgamma(y[i] + 1)
			ll += y[i]*math.Log(m) - m - lg
		} else {
			lg1, _ := math.Lgamma(y[i] + theta)
			lg2, _ := math.Lgamma(theta)
			lg3, _ := math.Lgamma(y[i] + 1)
			ll += lg1 - lg2 - lg3 + theta*math.Log(theta/(theta+m)) +
				y[i]*math.Log(m/(theta+m))
		}
	}
	return ll
}
