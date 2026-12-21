package cienciageneral

import "math"

// LogPosterior es log p(theta|datos) salvo constante.
type LogPosterior func(theta []float64) float64

// OpcionesMCMC controla el muestreo.
type OpcionesMCMC struct {
	Cadenas       int // defecto 4
	Iteraciones   int // por cadena tras calentamiento, defecto 4000
	Calentamiento int // defecto 1000
	Semilla       int64
	// EscalaPropuesta inicial por dimensión (Metropolis); 0 = 0.1.
	EscalaPropuesta []float64
}

// ResumenMCMC por parámetro con diagnósticos.
type ResumenMCMC struct {
	Media      []float64
	Desviacion []float64
	Cuantiles  [][]float64 // [param][2.5%, 25%, 50%, 75%, 97.5%]
	Rhat       []float64   // R-hat partido (split)
	ESS        []float64   // tamaño efectivo (bulk, autocorrelación de Geyer)
	MCSE       []float64
	// Muestras[cadena][iteración][parámetro]
	Muestras       [][][]float64
	TasaAceptacion float64
	Metodo         string
}

func prepararMCMC(inicios [][]float64, opciones OpcionesMCMC) (cadenas, iteraciones, calentamiento int, err error) {
	cadenas = opciones.Cadenas
	if cadenas <= 0 {
		cadenas = 4
	}
	iteraciones = opciones.Iteraciones
	if iteraciones <= 0 {
		iteraciones = 4000
	}
	calentamiento = opciones.Calentamiento
	if calentamiento < 0 {
		calentamiento = 0
	} else if calentamiento == 0 {
		calentamiento = 1000
	}
	if len(inicios) != cadenas {
		return 0, 0, 0, errf("se necesitan %d puntos iniciales (uno por cadena)", cadenas)
	}
	d := len(inicios[0])
	if d == 0 {
		return 0, 0, 0, errf("parámetros vacíos")
	}
	for _, ini := range inicios {
		if len(ini) != d {
			return 0, 0, 0, errf("inicios de distinta dimensión")
		}
	}
	return cadenas, iteraciones, calentamiento, nil
}

// MetropolisAdaptativo: Metropolis-Hastings de paseo aleatorio con
// adaptación de escala por cadena durante el calentamiento (objetivo de
// aceptación 0.44 en 1D, 0.234 en multidimensional) y adaptación de
// covarianza empírica (Haario) tras el primer tercio del calentamiento.
func MetropolisAdaptativo(logPost LogPosterior, inicios [][]float64, opciones OpcionesMCMC) (*ResumenMCMC, error) {
	cadenas, iteraciones, calentamiento, err := prepararMCMC(inicios, opciones)
	if err != nil {
		return nil, err
	}
	d := len(inicios[0])
	objetivoAcept := 0.234
	if d == 1 {
		objetivoAcept = 0.44
	}
	muestras := make([][][]float64, cadenas)
	aceptadas, propuestas := 0, 0
	for c := 0; c < cadenas; c++ {
		r := nuevoRNG(opciones.Semilla + int64(c)*1000003)
		theta := append([]float64(nil), inicios[c]...)
		lp := logPost(theta)
		if math.IsNaN(lp) || math.IsInf(lp, -1) {
			return nil, errf("log-posterior no finita en el inicio de la cadena %d", c)
		}
		escala := make([]float64, d)
		for j := range escala {
			escala[j] = 0.1
			if j < len(opciones.EscalaPropuesta) && opciones.EscalaPropuesta[j] > 0 {
				escala[j] = opciones.EscalaPropuesta[j]
			}
		}
		// Covarianza de propuesta (empieza diagonal).
		covProp := identidad(d)
		for j := 0; j < d; j++ {
			covProp[j][j] = escala[j] * escala[j]
		}
		factorGlobal := 1.0
		var historia [][]float64
		aceptadasCadena := 0
		total := calentamiento + iteraciones
		muestras[c] = make([][]float64, 0, iteraciones)
		for iter := 0; iter < total; iter++ {
			// Propuesta N(theta, factor^2 * covProp) vía Cholesky.
			L, errChol := cholesky(covProp)
			if errChol != nil {
				// Regularizar.
				for j := 0; j < d; j++ {
					covProp[j][j] += 1e-8
				}
				L, errChol = cholesky(covProp)
				if errChol != nil {
					return nil, errf("covarianza de propuesta no definida positiva")
				}
			}
			z := make([]float64, d)
			for j := range z {
				z[j] = r.normal()
			}
			candidato := append([]float64(nil), theta...)
			for i := 0; i < d; i++ {
				suma := 0.0
				for j := 0; j < d; j++ {
					suma += L[i][j] * z[j]
				}
				candidato[i] += factorGlobal * suma
			}
			lpCandidato := logPost(candidato)
			acepta := false
			if !math.IsNaN(lpCandidato) && math.Log(1-r.float64()) < lpCandidato-lp {
				acepta = true
			}
			if acepta {
				theta, lp = candidato, lpCandidato
				aceptadasCadena++
				if iter >= calentamiento {
					aceptadas++
				}
			}
			if iter >= calentamiento {
				propuestas++
				muestras[c] = append(muestras[c], append([]float64(nil), theta...))
			} else {
				historia = append(historia, append([]float64(nil), theta...))
				// Adaptación de escala (Robbins-Monro) y covarianza.
				tasa := 0.0
				if acepta {
					tasa = 1
				}
				factorGlobal *= math.Exp((tasa - objetivoAcept) / math.Sqrt(float64(iter+10)))
				if iter > calentamiento/3 && iter%50 == 0 && len(historia) > 20 {
					cov := covarianzaMuestral(historia)
					// Escala óptima 2.38^2/d.
					esc := 2.38 * 2.38 / float64(d)
					for i := 0; i < d; i++ {
						for j := 0; j < d; j++ {
							covProp[i][j] = esc * cov[i][j]
						}
						covProp[i][i] += 1e-8
					}
					factorGlobal = 1
				}
			}
		}
		_ = aceptadasCadena
	}
	resumen := resumirMCMC(muestras)
	resumen.Metodo = "Metropolis adaptativo (Haario)"
	if propuestas > 0 {
		resumen.TasaAceptacion = float64(aceptadas) / float64(propuestas)
	}
	return resumen, nil
}

func covarianzaMuestral(muestras [][]float64) [][]float64 {
	n := len(muestras)
	d := len(muestras[0])
	medias := make([]float64, d)
	for _, fila := range muestras {
		for j := range fila {
			medias[j] += fila[j] / float64(n)
		}
	}
	cov := make([][]float64, d)
	for i := range cov {
		cov[i] = make([]float64, d)
	}
	for _, fila := range muestras {
		for i := 0; i < d; i++ {
			for j := 0; j < d; j++ {
				cov[i][j] += (fila[i] - medias[i]) * (fila[j] - medias[j]) / float64(n-1)
			}
		}
	}
	return cov
}

// HMC muestrea con Hamiltoniano Monte Carlo (leapfrog, gradiente numérico
// si grad es nil, masa identidad, adaptación del tamaño de paso en el
// calentamiento por aceptación dual simplificada).
func HMC(logPost LogPosterior, gradiente func(theta []float64) []float64, inicios [][]float64, opciones OpcionesMCMC, pasosLeapfrog int, pasoInicial float64) (*ResumenMCMC, error) {
	cadenas, iteraciones, calentamiento, err := prepararMCMC(inicios, opciones)
	if err != nil {
		return nil, err
	}
	if pasosLeapfrog < 1 {
		pasosLeapfrog = 10
	}
	if pasoInicial <= 0 {
		pasoInicial = 0.05
	}
	grad := gradiente
	if grad == nil {
		grad = func(theta []float64) []float64 {
			return gradienteNumerico(logPost, theta)
		}
	}
	d := len(inicios[0])
	muestras := make([][][]float64, cadenas)
	aceptadas, propuestas := 0, 0
	for c := 0; c < cadenas; c++ {
		r := nuevoRNG(opciones.Semilla + int64(c)*7919)
		theta := append([]float64(nil), inicios[c]...)
		lp := logPost(theta)
		if math.IsNaN(lp) || math.IsInf(lp, -1) {
			return nil, errf("log-posterior no finita en el inicio de la cadena %d", c)
		}
		eps := pasoInicial
		muestras[c] = make([][]float64, 0, iteraciones)
		total := calentamiento + iteraciones
		for iter := 0; iter < total; iter++ {
			p := make([]float64, d)
			for j := range p {
				p[j] = r.normal()
			}
			thetaNuevo := append([]float64(nil), theta...)
			pNuevo := append([]float64(nil), p...)
			g := grad(thetaNuevo)
			for j := range pNuevo {
				pNuevo[j] += 0.5 * eps * g[j]
			}
			for paso := 0; paso < pasosLeapfrog; paso++ {
				for j := range thetaNuevo {
					thetaNuevo[j] += eps * pNuevo[j]
				}
				g = grad(thetaNuevo)
				if paso < pasosLeapfrog-1 {
					for j := range pNuevo {
						pNuevo[j] += eps * g[j]
					}
				}
			}
			for j := range pNuevo {
				pNuevo[j] += 0.5 * eps * g[j]
			}
			lpNuevo := logPost(thetaNuevo)
			energiaVieja, energiaNueva := -lp, -lpNuevo
			for j := range p {
				energiaVieja += 0.5 * p[j] * p[j]
				energiaNueva += 0.5 * pNuevo[j] * pNuevo[j]
			}
			probAcept := math.Min(1, math.Exp(energiaVieja-energiaNueva))
			if math.IsNaN(probAcept) {
				probAcept = 0
			}
			acepta := r.float64() < probAcept
			if acepta {
				theta, lp = thetaNuevo, lpNuevo
			}
			if iter < calentamiento {
				// Adaptación simple hacia aceptación 0.8.
				eps *= math.Exp(0.05 * (probAcept - 0.8) / (1 + float64(iter)/100))
				eps = math.Min(1, math.Max(1e-4, eps))
			} else {
				propuestas++
				if acepta {
					aceptadas++
				}
				muestras[c] = append(muestras[c], append([]float64(nil), theta...))
			}
		}
	}
	resumen := resumirMCMC(muestras)
	resumen.Metodo = "HMC (leapfrog, masa identidad)"
	if propuestas > 0 {
		resumen.TasaAceptacion = float64(aceptadas) / float64(propuestas)
	}
	return resumen, nil
}

// resumirMCMC calcula media, desviación, cuantiles, R-hat partido, ESS y
// MCSE por parámetro.
func resumirMCMC(muestras [][][]float64) *ResumenMCMC {
	cadenas := len(muestras)
	n := len(muestras[0])
	d := len(muestras[0][0])
	res := &ResumenMCMC{
		Media: make([]float64, d), Desviacion: make([]float64, d),
		Cuantiles: make([][]float64, d), Rhat: make([]float64, d),
		ESS: make([]float64, d), MCSE: make([]float64, d),
		Muestras: muestras,
	}
	for j := 0; j < d; j++ {
		var todas []float64
		for c := 0; c < cadenas; c++ {
			for i := 0; i < n; i++ {
				todas = append(todas, muestras[c][i][j])
			}
		}
		res.Media[j] = media(todas)
		res.Desviacion[j] = math.Sqrt(varianzaMuestral(todas))
		res.Cuantiles[j] = []float64{
			cuantil(todas, 0.025), cuantil(todas, 0.25), cuantil(todas, 0.5),
			cuantil(todas, 0.75), cuantil(todas, 0.975),
		}
		// R-hat partido: cada cadena en dos mitades.
		mitad := n / 2
		var mediasMitad []float64
		var varianzasMitad []float64
		for c := 0; c < cadenas; c++ {
			for _, rango := range [][2]int{{0, mitad}, {n - mitad, n}} {
				var seg []float64
				for i := rango[0]; i < rango[1]; i++ {
					seg = append(seg, muestras[c][i][j])
				}
				mediasMitad = append(mediasMitad, media(seg))
				varianzasMitad = append(varianzasMitad, varianzaMuestral(seg))
			}
		}
		W := media(varianzasMitad)
		B := float64(mitad) * varianzaMuestral(mediasMitad)
		if W > 0 {
			varHat := (float64(mitad-1)/float64(mitad))*W + B/float64(mitad)
			res.Rhat[j] = math.Sqrt(varHat / W)
		} else {
			res.Rhat[j] = math.NaN()
		}
		// ESS por autocorrelación agrupada (pares de Geyer).
		res.ESS[j] = essParametro(muestras, j)
		if res.ESS[j] > 0 {
			res.MCSE[j] = res.Desviacion[j] / math.Sqrt(res.ESS[j])
		}
	}
	return res
}

func essParametro(muestras [][][]float64, j int) float64 {
	cadenas := len(muestras)
	n := len(muestras[0])
	// Autocorrelación media entre cadenas por rezago, suma de pares.
	mediasCadena := make([]float64, cadenas)
	varianzasCadena := make([]float64, cadenas)
	for c := 0; c < cadenas; c++ {
		var serie []float64
		for i := 0; i < n; i++ {
			serie = append(serie, muestras[c][i][j])
		}
		mediasCadena[c] = media(serie)
		varianzasCadena[c] = varianzaMuestral(serie)
	}
	autocorr := func(rezago int) float64 {
		if rezago == 0 {
			return 1
		}
		suma := 0.0
		for c := 0; c < cadenas; c++ {
			if varianzasCadena[c] == 0 {
				continue
			}
			cov := 0.0
			for i := 0; i+rezago < n; i++ {
				cov += (muestras[c][i][j] - mediasCadena[c]) * (muestras[c][i+rezago][j] - mediasCadena[c])
			}
			cov /= float64(n - rezago)
			suma += cov / varianzasCadena[c]
		}
		return suma / float64(cadenas)
	}
	tau := -1.0
	previo := math.Inf(1)
	for rezago := 0; rezago+1 < n && rezago < 1000; rezago += 2 {
		par := autocorr(rezago) + autocorr(rezago+1)
		if par < 0 {
			break
		}
		if par > previo {
			par = previo
		}
		previo = par
		tau += 2 * par
	}
	if tau <= 0 {
		tau = 1
	}
	ess := float64(cadenas*n) / tau
	if ess > float64(cadenas*n) {
		ess = float64(cadenas * n)
	}
	return ess
}
