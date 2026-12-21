package cienciageneral

import "math"

// ModeloETS identifica la forma estado-espacio (error aditivo siempre;
// tendencia N/A/Ad y estacionalidad N/A/M).
type ModeloETS string

const (
	ETSANN  ModeloETS = "ETS(A,N,N)"  // suavizado exponencial simple
	ETSAAN  ModeloETS = "ETS(A,A,N)"  // Holt
	ETSAAdN ModeloETS = "ETS(A,Ad,N)" // Holt amortiguado
	ETSANA  ModeloETS = "ETS(A,N,A)"  // estacional aditivo sin tendencia
	ETSAAA  ModeloETS = "ETS(A,A,A)"  // Holt-Winters aditivo
	ETSAAdA ModeloETS = "ETS(A,Ad,A)" // Holt-Winters amortiguado
	ETSAAM  ModeloETS = "ETS(A,A,M)"  // Holt-Winters multiplicativo estacional
	ETSAAdM ModeloETS = "ETS(A,Ad,M)"
)

// ResultadoETS es el ajuste ETS elegido automáticamente por AICc.
type ResultadoETS struct {
	Modelo    ModeloETS
	Alfa      float64 // nivel
	Beta      float64 // tendencia (0 si no aplica)
	Gamma     float64 // estacional (0 si no aplica)
	Phi       float64 // amortiguación (1 si no aplica)
	Sigma     float64 // desviación de innovaciones
	AICc      float64
	Ajustados []float64 // predicciones a un paso
	Residuos  []float64
	Periodo   int

	nivel, tendencia float64
	estacionales     []float64 // últimos `periodo` estados estacionales
	n                int
}

// ETSAutomatico prueba las formas ETS compatibles con los datos
// (periodo<=1: sin estacionalidad; valores no positivos excluyen la
// estacionalidad multiplicativa) y elige por AICc. Parámetros por
// Nelder-Mead con transformaciones acotadas; estados iniciales por
// heurística clásica (media / regresión / índices estacionales).
func ETSAutomatico(serie []float64, periodo int) (*ResultadoETS, error) {
	if err := validarVector(serie, "serie"); err != nil {
		return nil, err
	}
	n := len(serie)
	if n < 8 {
		return nil, errf("serie demasiado corta para ETS (n>=8)")
	}
	candidatos := []ModeloETS{ETSANN, ETSAAN, ETSAAdN}
	if periodo > 1 && n >= 2*periodo {
		candidatos = append(candidatos, ETSANA, ETSAAA, ETSAAdA)
		positivos := true
		for _, v := range serie {
			if v <= 0 {
				positivos = false
			}
		}
		if positivos {
			candidatos = append(candidatos, ETSAAM, ETSAAdM)
		}
	} else {
		periodo = 1
	}
	var mejor *ResultadoETS
	for _, modelo := range candidatos {
		ajuste, err := ajustarETS(serie, periodo, modelo)
		if err != nil {
			continue
		}
		if mejor == nil || ajuste.AICc < mejor.AICc {
			mejor = ajuste
		}
	}
	if mejor == nil {
		return nil, errf("ningún modelo ETS ajustó")
	}
	return mejor, nil
}

func componentesETS(modelo ModeloETS) (tendencia, amortiguada, estacional, multiplicativa bool) {
	switch modelo {
	case ETSAAN:
		return true, false, false, false
	case ETSAAdN:
		return true, true, false, false
	case ETSANA:
		return false, false, true, false
	case ETSAAA:
		return true, false, true, false
	case ETSAAdA:
		return true, true, true, false
	case ETSAAM:
		return true, false, true, true
	case ETSAAdM:
		return true, true, true, true
	}
	return false, false, false, false
}

// correrETS ejecuta las recursiones; devuelve SSE, ajustados, residuos y
// estados finales. params: alfa, beta, gamma, phi (ya transformados).
func correrETS(serie []float64, periodo int, modelo ModeloETS, alfa, beta, gamma, phi float64) (sse float64, ajustados, residuos []float64, nivel, tendencia float64, estacionales []float64) {
	n := len(serie)
	conTend, _, conEst, mult := componentesETS(modelo)
	// Estados iniciales heurísticos.
	if conEst {
		// Nivel: media del primer ciclo; tendencia: diferencia de ciclos.
		suma1, suma2 := 0.0, 0.0
		for i := 0; i < periodo; i++ {
			suma1 += serie[i]
			suma2 += serie[periodo+i]
		}
		nivel = suma1 / float64(periodo)
		if conTend {
			tendencia = (suma2 - suma1) / float64(periodo*periodo)
		}
		estacionales = make([]float64, periodo)
		for i := 0; i < periodo; i++ {
			if mult {
				estacionales[i] = serie[i] / nivel
			} else {
				estacionales[i] = serie[i] - nivel
			}
		}
		// Normalizar estacionales (suma 0 / media 1).
		if mult {
			m := media(estacionales)
			for i := range estacionales {
				estacionales[i] /= m
			}
			nivel *= m
		} else {
			m := media(estacionales)
			for i := range estacionales {
				estacionales[i] -= m
			}
			nivel += m
		}
	} else {
		nivel = serie[0]
		if conTend && n > 1 {
			// Pendiente inicial por regresión sobre los primeros puntos.
			k := min(n, 10)
			xs := make([]float64, k)
			for i := range xs {
				xs[i] = float64(i)
			}
			_, tendencia, _ = regresionSimple(xs, serie[:k])
			nivel = serie[0] - tendencia
		}
	}
	ajustados = make([]float64, n)
	residuos = make([]float64, n)
	// estacionales como cola circular: estacionales[t mod periodo] es el
	// estado que aplica en t (inicializado con el primer ciclo).
	for t := 0; t < n; t++ {
		base := nivel
		if conTend {
			base += phi * tendencia
		}
		var pred float64
		if conEst {
			s := estacionales[t%periodo]
			if mult {
				pred = base * s
			} else {
				pred = base + s
			}
		} else {
			pred = base
		}
		ajustados[t] = pred
		e := serie[t] - pred
		residuos[t] = e
		sse += e * e
		// Actualización de estados (forma de corrección de error).
		if conEst && mult {
			s := estacionales[t%periodo]
			nivel = base + alfa*e/s
			if conTend {
				tendencia = phi*tendencia + beta*e/s
			}
			estacionales[t%periodo] = s + gamma*e/base
		} else {
			nivel = base + alfa*e
			if conTend {
				tendencia = phi*tendencia + beta*e
			}
			if conEst {
				estacionales[t%periodo] += gamma * e
			}
		}
	}
	return sse, ajustados, residuos, nivel, tendencia, estacionales
}

func ajustarETS(serie []float64, periodo int, modelo ModeloETS) (*ResultadoETS, error) {
	conTend, amortiguada, conEst, _ := componentesETS(modelo)
	// Parámetros libres en escala logit (phi en [0.8, 0.99]).
	type espec struct{ nombre string }
	var libres []string
	libres = append(libres, "alfa")
	if conTend {
		libres = append(libres, "beta")
	}
	if conEst {
		libres = append(libres, "gamma")
	}
	if amortiguada {
		libres = append(libres, "phi")
	}
	desempaquetar := func(params []float64) (alfa, beta, gamma, phi float64) {
		phi = 1
		for i, nombre := range libres {
			v := 1 / (1 + math.Exp(-params[i]))
			switch nombre {
			case "alfa":
				alfa = 0.001 + 0.998*v
			case "beta":
				beta = 0.5 * v // beta* acotado (forma aditiva de Holt)
			case "gamma":
				gamma = 0.001 + 0.998*v
			case "phi":
				phi = 0.8 + 0.19*v
			}
		}
		return alfa, beta, gamma, phi
	}
	objetivo := func(params []float64) float64 {
		alfa, beta, gamma, phi := desempaquetar(params)
		sse, _, _, _, _, _ := correrETS(serie, periodo, modelo, alfa, beta, gamma, phi)
		if math.IsNaN(sse) || math.IsInf(sse, 0) {
			return 1e18
		}
		return sse
	}
	inicio := make([]float64, len(libres))
	pasos := make([]float64, len(libres))
	for i := range pasos {
		pasos[i] = 0.7
	}
	params, sse, _ := nelderMead(objetivo, inicio, pasos, 600)
	alfa, beta, gamma, phi := desempaquetar(params)
	sse, ajustados, residuos, nivel, tendencia, estacionales := correrETS(serie, periodo, modelo, alfa, beta, gamma, phi)
	n := len(serie)
	// k: parámetros de suavizado + estados iniciales + sigma.
	k := len(libres) + 1 + 1 // sigma + nivel
	if conTend {
		k++
	}
	if conEst {
		k += periodo - 1
	}
	sigma2 := sse / float64(n)
	aicc := float64(n)*math.Log(sigma2) + 2*float64(k)
	if n-k-1 > 0 {
		aicc += 2 * float64(k) * float64(k+1) / float64(n-k-1)
	} else {
		aicc = math.Inf(1)
	}
	return &ResultadoETS{
		Modelo: modelo, Alfa: alfa, Beta: beta, Gamma: gamma, Phi: phi,
		Sigma: math.Sqrt(sigma2), AICc: aicc,
		Ajustados: ajustados, Residuos: residuos, Periodo: periodo,
		nivel: nivel, tendencia: tendencia, estacionales: estacionales, n: n,
	}, nil
}

// PronosticoETS devuelve media e intervalos (simulación de innovaciones
// con semilla, 2000 trayectorias) para h pasos.
func (r *ResultadoETS) PronosticoETS(h int, semilla int64) (mediaPron, inf80, sup80, inf95, sup95 []float64, err error) {
	if h < 1 {
		return nil, nil, nil, nil, nil, errf("h debe ser >= 1")
	}
	conTend, _, conEst, mult := componentesETS(r.Modelo)
	const trayectorias = 2000
	rng := nuevoRNG(semilla)
	sims := make([][]float64, h)
	for i := range sims {
		sims[i] = make([]float64, trayectorias)
	}
	for tr := 0; tr < trayectorias; tr++ {
		nivel, tendencia := r.nivel, r.tendencia
		est := append([]float64(nil), r.estacionales...)
		for paso := 0; paso < h; paso++ {
			t := r.n + paso
			base := nivel
			if conTend {
				base += r.Phi * tendencia
			}
			var pred float64
			if conEst {
				s := est[t%r.Periodo]
				if mult {
					pred = base * s
				} else {
					pred = base + s
				}
			} else {
				pred = base
			}
			e := rng.normal() * r.Sigma
			sims[paso][tr] = pred + e
			if conEst && mult {
				s := est[t%r.Periodo]
				nivel = base + r.Alfa*e/s
				if conTend {
					tendencia = r.Phi*tendencia + r.Beta*e/s
				}
				est[t%r.Periodo] = s + r.Gamma*e/base
			} else {
				nivel = base + r.Alfa*e
				if conTend {
					tendencia = r.Phi*tendencia + r.Beta*e
				}
				if conEst {
					est[t%r.Periodo] += r.Gamma * e
				}
			}
		}
	}
	mediaPron = make([]float64, h)
	inf80, sup80 = make([]float64, h), make([]float64, h)
	inf95, sup95 = make([]float64, h), make([]float64, h)
	for paso := 0; paso < h; paso++ {
		mediaPron[paso] = media(sims[paso])
		inf80[paso] = cuantil(sims[paso], 0.10)
		sup80[paso] = cuantil(sims[paso], 0.90)
		inf95[paso] = cuantil(sims[paso], 0.025)
		sup95[paso] = cuantil(sims[paso], 0.975)
	}
	return mediaPron, inf80, sup80, inf95, sup95, nil
}

// --- Puntos de cambio ---

// PELT detecta cambios de media (costo gaussiano -2 log-verosimilitud con
// varianza estimada por segmento o global) con poda PELT exacta.
// penalizacion<=0 usa BIC: beta = 2 log(n) por cambio (en escala de costo
// SSE/sigma2 con sigma global robusta por diferencias). Devuelve los
// índices donde empieza cada segmento nuevo (sin el 0).
func PELT(serie []float64, penalizacion float64, minSegmento int) ([]int, error) {
	n := len(serie)
	if n < 4 {
		return nil, errf("serie demasiado corta")
	}
	if minSegmento < 1 {
		minSegmento = 2
	}
	// Sigma robusta por diferencias sucesivas (MAD).
	difs := make([]float64, n-1)
	for i := range difs {
		difs[i] = math.Abs(serie[i+1] - serie[i])
	}
	sigma := mediana(difs) / 0.954 // E|dif| para normal: sigma*sqrt2*0.798
	if sigma <= 0 {
		sigma = math.Sqrt(varianzaMuestral(serie))
	}
	if sigma <= 0 {
		return nil, errf("serie constante")
	}
	beta := penalizacion
	if beta <= 0 {
		beta = 2 * math.Log(float64(n))
	}
	// Sumas prefijas para costo SSE de segmento en O(1).
	pref, pref2 := make([]float64, n+1), make([]float64, n+1)
	for i, v := range serie {
		pref[i+1] = pref[i] + v
		pref2[i+1] = pref2[i] + v*v
	}
	costo := func(a, b int) float64 { // segmento [a,b)
		m := float64(b - a)
		sse := (pref2[b] - pref2[a]) - (pref[b]-pref[a])*(pref[b]-pref[a])/m
		return sse / (sigma * sigma)
	}
	// F[t] = costo óptimo hasta t; candidatos con poda PELT (K=0 válido
	// para costo SSE: C(a,c) >= C(a,b)+C(b,c)).
	F := make([]float64, n+1)
	previo := make([]int, n+1)
	for t := range F {
		F[t] = math.Inf(1)
	}
	F[0] = -beta
	candidatos := []int{0}
	for t := 1; t <= n; t++ {
		mejor, mejorTau := math.Inf(1), -1
		var restantes []int
		for _, tau := range candidatos {
			if t-tau < minSegmento && tau != 0 {
				restantes = append(restantes, tau)
				continue
			}
			if t-tau < 1 {
				restantes = append(restantes, tau)
				continue
			}
			valor := F[tau] + costo(tau, t) + beta
			if valor < mejor {
				mejor, mejorTau = valor, tau
			}
			// Poda: si F[tau]+C(tau,t) >= F[t] no puede ganar después.
			restantes = append(restantes, tau)
		}
		F[t] = mejor
		previo[t] = mejorTau
		// Aplicar poda con F[t] ya conocido.
		var podados []int
		for _, tau := range restantes {
			if F[tau]+costo(tau, t) < F[t] {
				podados = append(podados, tau)
			}
		}
		candidatos = append(podados, t)
	}
	// Reconstruir.
	var cambios []int
	for t := n; t > 0; {
		tau := previo[t]
		if tau < 0 {
			break
		}
		if tau > 0 {
			cambios = append([]int{tau}, cambios...)
		}
		t = tau
	}
	return cambios, nil
}

// CUSUM detecta cambios de media por segmentación binaria con estadístico
// CUSUM y umbral por permutación sembrada (alfa por segmento).
func CUSUM(serie []float64, alfa float64, permutaciones int, semilla int64, minSegmento int) ([]int, error) {
	n := len(serie)
	if n < 8 {
		return nil, errf("serie demasiado corta")
	}
	if alfa <= 0 || alfa >= 1 {
		return nil, errf("alfa fuera de (0,1)")
	}
	if permutaciones <= 0 {
		permutaciones = 199
	}
	if minSegmento < 2 {
		minSegmento = 5
	}
	r := nuevoRNG(semilla)
	estadistico := func(seg []float64) (float64, int) {
		m := media(seg)
		suma, mejor, mejorK := 0.0, 0.0, -1
		for k := 0; k < len(seg)-1; k++ {
			suma += seg[k] - m
			if k+1 >= minSegmento && len(seg)-k-1 >= minSegmento {
				if math.Abs(suma) > mejor {
					mejor = math.Abs(suma)
					mejorK = k + 1
				}
			}
		}
		// Escalar por sigma del segmento y sqrt(n).
		de := math.Sqrt(varianzaMuestral(seg))
		if de == 0 {
			return 0, -1
		}
		return mejor / (de * math.Sqrt(float64(len(seg)))), mejorK
	}
	var buscar func(a, b int) []int
	buscar = func(a, b int) []int {
		seg := serie[a:b]
		if len(seg) < 2*minSegmento {
			return nil
		}
		obs, k := estadistico(seg)
		if k < 0 {
			return nil
		}
		conteo := 0
		for perm := 0; perm < permutaciones; perm++ {
			idx := make([]int, len(seg))
			for i := range idx {
				idx[i] = i
			}
			r.shuffle(idx)
			permutado := make([]float64, len(seg))
			for i, id := range idx {
				permutado[i] = seg[id]
			}
			if est, _ := estadistico(permutado); est >= obs {
				conteo++
			}
		}
		p := float64(conteo+1) / float64(permutaciones+1)
		if p > alfa {
			return nil
		}
		izq := buscar(a, a+k)
		der := buscar(a+k, b)
		return append(append(izq, a+k), der...)
	}
	cambios := buscar(0, n)
	// Ordenar.
	for i := 1; i < len(cambios); i++ {
		for j := i; j > 0 && cambios[j] < cambios[j-1]; j-- {
			cambios[j], cambios[j-1] = cambios[j-1], cambios[j]
		}
	}
	return cambios, nil
}

// MediasSegmentos devuelve la media de cada segmento entre cambios.
func MediasSegmentos(serie []float64, cambios []int) []float64 {
	var medias []float64
	inicio := 0
	for _, c := range append(append([]int(nil), cambios...), len(serie)) {
		if c > inicio {
			medias = append(medias, media(serie[inicio:c]))
		}
		inicio = c
	}
	return medias
}
