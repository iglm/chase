package cienciageneral

import (
	"math"
	"sort"
)

// PuntoKM es un escalón de la curva Kaplan-Meier.
type PuntoKM struct {
	Tiempo        float64
	EnRiesgo      int
	Eventos       int
	Censurados    int
	Supervivencia float64
	// Error estándar de Greenwood y IC log-log al 95%.
	ErrorEstandar float64
	ICInferior    float64
	ICSuperior    float64
}

// ResultadoKM resume Kaplan-Meier.
type ResultadoKM struct {
	Puntos  []PuntoKM
	Mediana float64 // primer tiempo con S<=0.5; NaN si no se alcanza
}

// KaplanMeier estima la supervivencia con censura a la derecha.
// evento[i]=true si ocurrió el evento, false si censurado.
func KaplanMeier(tiempos []float64, evento []bool) (*ResultadoKM, error) {
	if len(tiempos) != len(evento) || len(tiempos) == 0 {
		return nil, errf("tiempos y evento deben coincidir y no ser vacíos")
	}
	for i, t := range tiempos {
		if t < 0 || math.IsNaN(t) {
			return nil, errf("tiempo inválido en %d", i)
		}
	}
	unicos := map[float64]bool{}
	for _, t := range tiempos {
		unicos[t] = true
	}
	var ordenados []float64
	for t := range unicos {
		ordenados = append(ordenados, t)
	}
	sort.Float64s(ordenados)
	res := &ResultadoKM{Mediana: math.NaN()}
	S := 1.0
	sumaGreenwood := 0.0
	for _, t := range ordenados {
		enRiesgo, eventos, censurados := 0, 0, 0
		for i := range tiempos {
			if tiempos[i] >= t {
				enRiesgo++
			}
			if tiempos[i] == t {
				if evento[i] {
					eventos++
				} else {
					censurados++
				}
			}
		}
		if eventos > 0 {
			if enRiesgo > eventos {
				sumaGreenwood += float64(eventos) / (float64(enRiesgo) * float64(enRiesgo-eventos))
			}
			S *= 1 - float64(eventos)/float64(enRiesgo)
		}
		ee := S * math.Sqrt(sumaGreenwood)
		icInf, icSup := math.NaN(), math.NaN()
		if S > 0 && S < 1 && sumaGreenwood > 0 {
			// IC log-log.
			sigma := math.Sqrt(sumaGreenwood) / math.Abs(math.Log(S))
			factor := math.Exp(1.96 * sigma)
			icInf = math.Pow(S, factor)
			icSup = math.Pow(S, 1/factor)
		} else if S == 1 {
			icInf, icSup = 1, 1
		} else if S == 0 {
			icInf, icSup = 0, 0
		}
		res.Puntos = append(res.Puntos, PuntoKM{
			Tiempo: t, EnRiesgo: enRiesgo, Eventos: eventos, Censurados: censurados,
			Supervivencia: S, ErrorEstandar: ee, ICInferior: icInf, ICSuperior: icSup,
		})
		if math.IsNaN(res.Mediana) && S <= 0.5 {
			res.Mediana = t
		}
	}
	return res, nil
}

// SupervivenciaEn evalúa S(t) (escalón, continua por la derecha).
func (r *ResultadoKM) SupervivenciaEn(t float64) float64 {
	s := 1.0
	for _, p := range r.Puntos {
		if p.Tiempo <= t {
			s = p.Supervivencia
		} else {
			break
		}
	}
	return s
}

// LogRank compara dos grupos (grupo[i] en {0,1}); devuelve chi2 (1 gl) y p.
func LogRank(tiempos []float64, evento []bool, grupo []int) (chi2, p float64, err error) {
	n := len(tiempos)
	if n == 0 || len(evento) != n || len(grupo) != n {
		return 0, 0, errf("vectores de distinta longitud")
	}
	unicos := map[float64]bool{}
	for i, t := range tiempos {
		if grupo[i] != 0 && grupo[i] != 1 {
			return 0, 0, errf("grupo debe ser 0/1 en %d", i)
		}
		if evento[i] {
			unicos[t] = true
		}
	}
	var ordenados []float64
	for t := range unicos {
		ordenados = append(ordenados, t)
	}
	sort.Float64s(ordenados)
	var observadoMenosEsperado, varianza float64
	for _, t := range ordenados {
		var n0, n1, d0, d1 int
		for i := range tiempos {
			if tiempos[i] >= t {
				if grupo[i] == 0 {
					n0++
				} else {
					n1++
				}
			}
			if tiempos[i] == t && evento[i] {
				if grupo[i] == 0 {
					d0++
				} else {
					d1++
				}
			}
		}
		nt, dt := n0+n1, d0+d1
		if nt == 0 || dt == 0 {
			continue
		}
		esperado1 := float64(dt) * float64(n1) / float64(nt)
		observadoMenosEsperado += float64(d1) - esperado1
		if nt > 1 {
			varianza += float64(n0*n1*dt*(nt-dt)) / (float64(nt*nt) * float64(nt-1))
		}
	}
	if varianza <= 0 {
		return 0, 0, errf("varianza log-rank nula (sin eventos comparables)")
	}
	chi2 = observadoMenosEsperado * observadoMenosEsperado / varianza
	p = 1 - Chi2CDF(chi2, 1)
	return chi2, p, nil
}

// ResultadoCox es un modelo de riesgos proporcionales de Cox (Breslow
// para empates), ajustado por Newton-Raphson.
type ResultadoCox struct {
	Beta                    []float64
	ErrorEstandar           []float64
	RazonRiesgo             []float64 // exp(beta)
	Z                       []float64
	P                       []float64
	LogVerosimilitudParcial float64
	Concordancia            float64
	// Riesgo basal acumulado de Breslow en los tiempos de evento.
	TiemposEvento        []float64
	RiesgoBasalAcumulado []float64
	Iteraciones          int
	Convergio            bool
}

// CoxPH ajusta el modelo de Cox. X sin intercepto (lo absorbe el basal).
func CoxPH(X [][]float64, tiempos []float64, evento []bool) (*ResultadoCox, error) {
	n, p, err := validarMatriz(X, "X")
	if err != nil {
		return nil, err
	}
	if len(tiempos) != n || len(evento) != n {
		return nil, errf("tiempos/evento no coinciden con X")
	}
	nEventos := 0
	for _, e := range evento {
		if e {
			nEventos++
		}
	}
	if nEventos == 0 {
		return nil, errf("sin eventos")
	}
	// Orden descendente por tiempo para conjuntos de riesgo acumulados.
	orden := make([]int, n)
	for i := range orden {
		orden[i] = i
	}
	sort.Slice(orden, func(a, b int) bool { return tiempos[orden[a]] > tiempos[orden[b]] })

	evaluar := func(beta []float64) (ll float64, grad []float64, hess [][]float64) {
		riesgo := make([]float64, n)
		for i := 0; i < n; i++ {
			eta := 0.0
			for j := 0; j < p; j++ {
				eta += X[i][j] * beta[j]
			}
			riesgo[i] = math.Exp(math.Min(700, eta))
		}
		grad = make([]float64, p)
		hess = make([][]float64, p)
		for a := range hess {
			hess[a] = make([]float64, p)
		}
		// Acumuladores del conjunto de riesgo.
		s0 := 0.0
		s1 := make([]float64, p)
		s2 := make([][]float64, p)
		for a := range s2 {
			s2[a] = make([]float64, p)
		}
		i := 0
		for i < n {
			t := tiempos[orden[i]]
			// Añadir al riesgo todos con tiempo == t antes de eventos en t
			// (los censurados en t están en riesgo en t).
			j := i
			for j < n && tiempos[orden[j]] == t {
				idx := orden[j]
				s0 += riesgo[idx]
				for a := 0; a < p; a++ {
					s1[a] += riesgo[idx] * X[idx][a]
					for b := 0; b < p; b++ {
						s2[a][b] += riesgo[idx] * X[idx][a] * X[idx][b]
					}
				}
				j++
			}
			// Eventos en t (Breslow: mismo denominador para todos).
			d := 0
			sumaXEventos := make([]float64, p)
			for k := i; k < j; k++ {
				idx := orden[k]
				if evento[idx] {
					d++
					eta := 0.0
					for a := 0; a < p; a++ {
						eta += X[idx][a] * beta[a]
						sumaXEventos[a] += X[idx][a]
					}
					ll += eta
				}
			}
			if d > 0 {
				ll -= float64(d) * math.Log(s0)
				for a := 0; a < p; a++ {
					grad[a] += sumaXEventos[a] - float64(d)*s1[a]/s0
					for b := 0; b < p; b++ {
						hess[a][b] -= float64(d) * (s2[a][b]/s0 - s1[a]*s1[b]/(s0*s0))
					}
				}
			}
			i = j
		}
		return ll, grad, hess
	}
	beta := make([]float64, p)
	convergio := false
	iter := 0
	for ; iter < 100; iter++ {
		ll, grad, hess := evaluar(beta)
		negH := copiarMatriz(hess)
		for a := range negH {
			for b := range negH[a] {
				negH[a][b] = -negH[a][b]
			}
		}
		paso, _, _, err := resolver(negH, grad)
		if err != nil {
			return nil, errf("Cox: información singular (%v)", err)
		}
		// Amortiguación por verosimilitud parcial.
		escala := 1.0
		for escala > 1e-8 {
			candidato := make([]float64, p)
			for a := range candidato {
				candidato[a] = beta[a] + escala*paso[a]
			}
			llC, _, _ := evaluar(candidato)
			if llC >= ll-1e-10 {
				beta = candidato
				break
			}
			escala *= 0.5
		}
		cambio := 0.0
		for a := range paso {
			cambio = math.Max(cambio, math.Abs(escala*paso[a]))
		}
		if cambio < 1e-10 {
			convergio = true
			iter++
			break
		}
	}
	ll, _, hess := evaluar(beta)
	negH := copiarMatriz(hess)
	for a := range negH {
		for b := range negH[a] {
			negH[a][b] = -negH[a][b]
		}
	}
	cov, err := inversa(negH)
	if err != nil {
		return nil, err
	}
	res := &ResultadoCox{
		Beta: beta, LogVerosimilitudParcial: ll,
		Iteraciones: iter, Convergio: convergio,
		ErrorEstandar: make([]float64, p), RazonRiesgo: make([]float64, p),
		Z: make([]float64, p), P: make([]float64, p),
	}
	for a := 0; a < p; a++ {
		res.ErrorEstandar[a] = math.Sqrt(math.Max(cov[a][a], 0))
		res.RazonRiesgo[a] = math.Exp(beta[a])
		if res.ErrorEstandar[a] > 0 {
			res.Z[a] = beta[a] / res.ErrorEstandar[a]
			res.P[a] = 2 * (1 - NormalCDF(math.Abs(res.Z[a])))
		}
	}
	// Concordancia de Harrell.
	eta := multiplicarVector(X, beta)
	concordantes, comparables := 0.0, 0.0
	for i := 0; i < n; i++ {
		for j := 0; j < n; j++ {
			if tiempos[i] < tiempos[j] && evento[i] {
				comparables++
				if eta[i] > eta[j] {
					concordantes++
				} else if eta[i] == eta[j] {
					concordantes += 0.5
				}
			}
		}
	}
	if comparables > 0 {
		res.Concordancia = concordantes / comparables
	}
	// Basal de Breslow.
	unicos := map[float64]bool{}
	for i, t := range tiempos {
		if evento[i] {
			unicos[t] = true
		}
	}
	for t := range unicos {
		res.TiemposEvento = append(res.TiemposEvento, t)
	}
	sort.Float64s(res.TiemposEvento)
	acum := 0.0
	for _, t := range res.TiemposEvento {
		d, s0 := 0, 0.0
		for i := 0; i < n; i++ {
			if tiempos[i] >= t {
				s0 += math.Exp(math.Min(700, eta[i]))
			}
			if tiempos[i] == t && evento[i] {
				d++
			}
		}
		acum += float64(d) / s0
		res.RiesgoBasalAcumulado = append(res.RiesgoBasalAcumulado, acum)
	}
	return res, nil
}

// SupervivenciaCox predice S(t|x) = exp(-H0(t) exp(x beta)).
func (r *ResultadoCox) SupervivenciaCox(x []float64, t float64) float64 {
	eta := 0.0
	for j := range x {
		eta += x[j] * r.Beta[j]
	}
	h0 := 0.0
	for i, te := range r.TiemposEvento {
		if te <= t {
			h0 = r.RiesgoBasalAcumulado[i]
		} else {
			break
		}
	}
	return math.Exp(-h0 * math.Exp(eta))
}

// DistribucionAFT para el modelo de tiempo acelerado.
type DistribucionAFT string

const (
	AFTWeibull      DistribucionAFT = "weibull"
	AFTLognormal    DistribucionAFT = "lognormal"
	AFTLoglogistica DistribucionAFT = "loglogistica"
)

// ResultadoAFT: log T = X beta + sigma W.
type ResultadoAFT struct {
	Distribucion     DistribucionAFT
	Beta             []float64 // incluye intercepto
	Sigma            float64
	LogVerosimilitud float64
	AIC              float64
	Convergio        bool
}

// AFT ajusta un modelo de tiempo de falla acelerado por MLE (BFGS).
// X debe incluir intercepto.
func AFT(X [][]float64, tiempos []float64, evento []bool, dist DistribucionAFT) (*ResultadoAFT, error) {
	n, p, err := validarMatriz(X, "X")
	if err != nil {
		return nil, err
	}
	if len(tiempos) != n || len(evento) != n {
		return nil, errf("tiempos/evento no coinciden con X")
	}
	for i, t := range tiempos {
		if t <= 0 {
			return nil, errf("tiempo no positivo en %d", i)
		}
	}
	if dist != AFTWeibull && dist != AFTLognormal && dist != AFTLoglogistica {
		return nil, errf("distribución AFT desconocida %q", dist)
	}
	negLL := func(params []float64) float64 {
		beta := params[:p]
		sigma := math.Exp(params[p])
		ll := 0.0
		for i := 0; i < n; i++ {
			mu := 0.0
			for j := 0; j < p; j++ {
				mu += X[i][j] * beta[j]
			}
			z := (math.Log(tiempos[i]) - mu) / sigma
			switch dist {
			case AFTWeibull:
				// W valor extremo: log f = z - exp(z); log S = -exp(z)
				if evento[i] {
					ll += z - math.Exp(z) - math.Log(sigma) - math.Log(tiempos[i])
				} else {
					ll += -math.Exp(z)
				}
			case AFTLognormal:
				if evento[i] {
					ll += -0.5*z*z - math.Log(sigma) - math.Log(tiempos[i]) - 0.5*math.Log(2*math.Pi)
				} else {
					ll += math.Log(math.Max(1-NormalCDF(z), 1e-300))
				}
			case AFTLoglogistica:
				// log S = -log(1+exp(z)); log f = z - log sigma - log t - 2 log(1+exp(z))
				lse := log1pExp(z)
				if evento[i] {
					ll += z - math.Log(sigma) - math.Log(tiempos[i]) - 2*lse
				} else {
					ll += -lse
				}
			}
		}
		if math.IsNaN(ll) || math.IsInf(ll, 0) {
			return 1e18
		}
		return -ll
	}
	inicio := make([]float64, p+1)
	logT := make([]float64, n)
	for i, t := range tiempos {
		logT[i] = math.Log(t)
	}
	inicio[0] = media(logT)
	inicio[p] = math.Log(math.Max(math.Sqrt(varianzaMuestral(logT)), 0.1))
	params, valor, convergio := bfgs(negLL, inicio, 500)
	res := &ResultadoAFT{
		Distribucion: dist, Beta: append([]float64(nil), params[:p]...),
		Sigma: math.Exp(params[p]), LogVerosimilitud: -valor,
		Convergio: convergio,
	}
	res.AIC = -2*res.LogVerosimilitud + 2*float64(p+1)
	return res, nil
}

func log1pExp(z float64) float64 {
	if z > 35 {
		return z
	}
	return math.Log1p(math.Exp(z))
}

// SupervivenciaAFT predice S(t|x).
func (r *ResultadoAFT) SupervivenciaAFT(x []float64, t float64) float64 {
	mu := 0.0
	for j := range x {
		mu += x[j] * r.Beta[j]
	}
	z := (math.Log(t) - mu) / r.Sigma
	switch r.Distribucion {
	case AFTWeibull:
		return math.Exp(-math.Exp(z))
	case AFTLognormal:
		return 1 - NormalCDF(z)
	default:
		return 1 / (1 + math.Exp(z))
	}
}
