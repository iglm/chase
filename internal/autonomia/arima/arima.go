// Package arima ajusta ARIMA/SARIMA acotados (p,q,P,Q <= 3, d,D <= 2)
// por suma de cuadrados condicional (CSS) con Nelder-Mead propio.
// La estacionariedad e invertibilidad se garantizan por construcción:
// los parámetros libres pasan por tanh a autocorrelaciones parciales y de
// ahí, por la recursión de Levinson, a coeficientes AR/MA válidos.
// Selección de orden por AICc sobre una rejilla acotada declarada.
// Uso general: ventas, demanda eléctrica, visitas web, clima, precios.
// Límites: CSS no es máxima verosimilitud exacta de Kalman; sin regresores
// externos (ARIMAX fuera), sin valores faltantes. Solo biblioteca estándar.
package arima

import (
	"errors"
	"fmt"
	"math"
	"sort"
)

// Orden ARIMA(p,d,q)(P,D,Q)[Periodo].
type Orden struct {
	P, D, Q          int
	PEst, DEst, QEst int
	Periodo          int // 1 = sin estacionalidad
}

func (o Orden) validar() error {
	for _, v := range []struct {
		nombre string
		valor  int
		max    int
	}{{"p", o.P, 3}, {"q", o.Q, 3}, {"P", o.PEst, 3}, {"Q", o.QEst, 3}, {"d", o.D, 2}, {"D", o.DEst, 2}} {
		if v.valor < 0 || v.valor > v.max {
			return fmt.Errorf("arima: %s=%d fuera del límite acotado [0,%d]", v.nombre, v.valor, v.max)
		}
	}
	if o.Periodo < 1 || o.Periodo > 366 {
		return fmt.Errorf("arima: periodo %d fuera de [1,366]", o.Periodo)
	}
	if o.Periodo == 1 && (o.PEst > 0 || o.QEst > 0 || o.DEst > 0) {
		return errors.New("arima: orden estacional con periodo 1 no tiene sentido")
	}
	return nil
}

// Modelo ajustado.
type Modelo struct {
	Orden     Orden
	AR        []float64 // coeficientes AR no estacionales
	MA        []float64
	AREst     []float64
	MAEst     []float64
	Media     float64 // media de la serie diferenciada (deriva si d>0)
	Sigma2    float64
	AICc      float64
	N         int // observaciones efectivas tras diferenciar
	Residuos  []float64
	serieDif  []float64
	serieOrig []float64
}

// pacfACoeficientes convierte autocorrelaciones parciales en coeficientes
// AR (o MA) estacionarios/invertibles por la recursión de Levinson.
func pacfACoeficientes(pacf []float64) []float64 {
	k := len(pacf)
	if k == 0 {
		return nil
	}
	phi := []float64{pacf[0]}
	for orden := 2; orden <= k; orden++ {
		nuevo := make([]float64, orden)
		ultimo := pacf[orden-1]
		for j := 0; j < orden-1; j++ {
			nuevo[j] = phi[j] - ultimo*phi[orden-2-j]
		}
		nuevo[orden-1] = ultimo
		phi = nuevo
	}
	return phi
}

// polinomio combinado: (1 - a1 B - ...)(1 - A1 B^s - ...) expandido como
// coeficientes c donde el término es 1 - sum c_i B^i. Para MA el signo
// convencional es (1 + b1 B + ...): se maneja pasando coeficientes negados.
func combinar(noEst, est []float64, periodo int) []float64 {
	maxLag := len(noEst) + len(est)*periodo
	if maxLag == 0 {
		return nil
	}
	// polinomios en B con coeficiente constante 1
	a := make([]float64, len(noEst)+1)
	a[0] = 1
	for i, v := range noEst {
		a[i+1] = -v
	}
	b := make([]float64, len(est)*periodo+1)
	b[0] = 1
	for i, v := range est {
		b[(i+1)*periodo] = -v
	}
	prod := make([]float64, maxLag+1)
	for i, av := range a {
		for j, bv := range b {
			prod[i+j] += av * bv
		}
	}
	c := make([]float64, maxLag)
	for i := 1; i <= maxLag; i++ {
		c[i-1] = -prod[i]
	}
	return c
}

func diferenciar(y []float64, d, dEst, periodo int) []float64 {
	serie := append([]float64(nil), y...)
	for k := 0; k < dEst; k++ {
		nueva := make([]float64, 0, len(serie)-periodo)
		for i := periodo; i < len(serie); i++ {
			nueva = append(nueva, serie[i]-serie[i-periodo])
		}
		serie = nueva
	}
	for k := 0; k < d; k++ {
		nueva := make([]float64, 0, len(serie)-1)
		for i := 1; i < len(serie); i++ {
			nueva = append(nueva, serie[i]-serie[i-1])
		}
		serie = nueva
	}
	return serie
}

// residuosCSS calcula residuos condicionales: e_t = w_t - media
// - sum ar_i (w_{t-i}-media) - sum ma_j e_{t-j}, con pasado cero.
func residuosCSS(w []float64, arComb, maComb []float64, media float64) []float64 {
	e := make([]float64, len(w))
	for t := range w {
		v := w[t] - media
		for i, c := range arComb {
			if t-i-1 >= 0 {
				v -= c * (w[t-i-1] - media)
			}
		}
		for j, c := range maComb {
			if t-j-1 >= 0 {
				v -= c * e[t-j-1]
			}
		}
		e[t] = v
	}
	return e
}

// nelderMead minimiza f desde x0. Implementación clásica acotada.
func nelderMead(f func([]float64) float64, x0 []float64, maxIter int) ([]float64, float64) {
	n := len(x0)
	if n == 0 {
		return x0, f(x0)
	}
	simplex := make([][]float64, n+1)
	simplex[0] = append([]float64(nil), x0...)
	for i := 0; i < n; i++ {
		p := append([]float64(nil), x0...)
		p[i] += 0.25
		simplex[i+1] = p
	}
	valores := make([]float64, n+1)
	for i := range simplex {
		valores[i] = f(simplex[i])
	}
	for iter := 0; iter < maxIter; iter++ {
		idx := make([]int, n+1)
		for i := range idx {
			idx[i] = i
		}
		sort.Slice(idx, func(a, b int) bool { return valores[idx[a]] < valores[idx[b]] })
		ordenado := make([][]float64, n+1)
		valOrd := make([]float64, n+1)
		for i, id := range idx {
			ordenado[i], valOrd[i] = simplex[id], valores[id]
		}
		simplex, valores = ordenado, valOrd
		if math.Abs(valores[n]-valores[0]) < 1e-10*(math.Abs(valores[0])+1e-10) {
			break
		}
		centroide := make([]float64, n)
		for i := 0; i < n; i++ {
			for j := 0; j < n; j++ {
				centroide[j] += simplex[i][j] / float64(n)
			}
		}
		reflejo := make([]float64, n)
		for j := range reflejo {
			reflejo[j] = centroide[j] + (centroide[j] - simplex[n][j])
		}
		fRef := f(reflejo)
		switch {
		case fRef < valores[0]:
			expansion := make([]float64, n)
			for j := range expansion {
				expansion[j] = centroide[j] + 2*(centroide[j]-simplex[n][j])
			}
			if fExp := f(expansion); fExp < fRef {
				simplex[n], valores[n] = expansion, fExp
			} else {
				simplex[n], valores[n] = reflejo, fRef
			}
		case fRef < valores[n-1]:
			simplex[n], valores[n] = reflejo, fRef
		default:
			contraccion := make([]float64, n)
			for j := range contraccion {
				contraccion[j] = centroide[j] + 0.5*(simplex[n][j]-centroide[j])
			}
			if fCon := f(contraccion); fCon < valores[n] {
				simplex[n], valores[n] = contraccion, fCon
			} else {
				for i := 1; i <= n; i++ {
					for j := 0; j < n; j++ {
						simplex[i][j] = simplex[0][j] + 0.5*(simplex[i][j]-simplex[0][j])
					}
					valores[i] = f(simplex[i])
				}
			}
		}
	}
	mejor := 0
	for i := range valores {
		if valores[i] < valores[mejor] {
			mejor = i
		}
	}
	return simplex[mejor], valores[mejor]
}

// Ajustar ajusta el orden dado por CSS.
func Ajustar(y []float64, o Orden) (Modelo, error) {
	if err := o.validar(); err != nil {
		return Modelo{}, err
	}
	if len(y) < 20 {
		return Modelo{}, fmt.Errorf("arima: serie de %d puntos; mínimo acotado 20", len(y))
	}
	for _, v := range y {
		if math.IsNaN(v) || math.IsInf(v, 0) {
			return Modelo{}, errors.New("arima: la serie contiene NaN/Inf; valores faltantes no soportados")
		}
	}
	w := diferenciar(y, o.D, o.DEst, o.Periodo)
	if len(w) < 15 {
		return Modelo{}, errors.New("arima: tras diferenciar quedan menos de 15 puntos")
	}
	media := 0.0
	for _, v := range w {
		media += v
	}
	media /= float64(len(w))

	nPar := o.P + o.Q + o.PEst + o.QEst
	desempaquetar := func(theta []float64) (ar, ma, arEst, maEst []float64) {
		pos := 0
		tomar := func(k int) []float64 {
			if k == 0 {
				return nil
			}
			pacf := make([]float64, k)
			for i := 0; i < k; i++ {
				pacf[i] = math.Tanh(theta[pos+i])
			}
			pos += k
			return pacfACoeficientes(pacf)
		}
		ar = tomar(o.P)
		ma = tomar(o.Q)
		arEst = tomar(o.PEst)
		maEst = tomar(o.QEst)
		return
	}
	objetivo := func(theta []float64) float64 {
		ar, ma, arEst, maEst := desempaquetar(theta)
		arComb := combinar(ar, arEst, o.Periodo)
		// MA convencional w = ar + e + b1 e_{t-1}+...: combinar(ma,maEst) da c=b
		maComb := combinar(ma, maEst, o.Periodo)
		// residuosCSS: e_t = w_t - ar - sum b_j e_{t-j}. Correcto con maComb=b.
		e := residuosCSS(w, arComb, maComb, media)
		sse := 0.0
		for _, v := range e {
			sse += v * v
		}
		if math.IsNaN(sse) || math.IsInf(sse, 0) {
			return 1e300
		}
		return sse
	}
	theta, sse := nelderMead(objetivo, make([]float64, nPar), 2000)
	// segundo arranque desde el óptimo para pulir
	theta, sse = nelderMead(objetivo, theta, 2000)
	ar, ma, arEst, maEst := desempaquetar(theta)
	e := residuosCSS(w, combinar(ar, arEst, o.Periodo), combinar(ma, maEst, o.Periodo), media)
	n := len(w)
	sigma2 := sse / float64(n)
	k := float64(nPar + 2) // parámetros + media + sigma2
	aicc := float64(n)*math.Log(math.Max(sigma2, 1e-300)) + 2*k
	if float64(n)-k-1 > 0 {
		aicc += 2 * k * (k + 1) / (float64(n) - k - 1)
	}
	return Modelo{
		Orden: o, AR: ar, MA: ma, AREst: arEst, MAEst: maEst,
		Media: media, Sigma2: sigma2, AICc: aicc, N: n, Residuos: e,
		serieDif: w, serieOrig: append([]float64(nil), y...),
	}, nil
}

// Seleccionar busca el mejor orden por AICc en la rejilla acotada
// p,q <= maxPQ, P,Q <= maxEstPQ, d y D fijos dados por quien llama
// (la diferenciación se decide con criterio, no se automatiza a ciegas).
func Seleccionar(y []float64, d, dEst, periodo, maxPQ, maxEstPQ int) (Modelo, error) {
	if maxPQ > 3 || maxEstPQ > 3 || maxPQ < 0 || maxEstPQ < 0 {
		return Modelo{}, errors.New("arima: rejilla fuera del límite acotado p,q,P,Q <= 3")
	}
	var mejor *Modelo
	for p := 0; p <= maxPQ; p++ {
		for q := 0; q <= maxPQ; q++ {
			for P := 0; P <= maxEstPQ; P++ {
				for Q := 0; Q <= maxEstPQ; Q++ {
					m, err := Ajustar(y, Orden{P: p, D: d, Q: q, PEst: P, DEst: dEst, QEst: Q, Periodo: periodo})
					if err != nil {
						continue
					}
					if mejor == nil || m.AICc < mejor.AICc {
						copia := m
						mejor = &copia
					}
				}
			}
		}
	}
	if mejor == nil {
		return Modelo{}, errors.New("arima: ningún orden de la rejilla pudo ajustarse")
	}
	return *mejor, nil
}

// Pronostico con intervalos gaussianos por pesos psi.
type Pronostico struct {
	Media []float64
	Inf80 []float64
	Sup80 []float64
	Inf95 []float64
	Sup95 []float64
}

// Pronosticar proyecta h pasos (1..120) revirtiendo la diferenciación.
func (m Modelo) Pronosticar(h int) (Pronostico, error) {
	if h < 1 || h > 120 {
		return Pronostico{}, fmt.Errorf("arima: horizonte %d fuera de [1,120]", h)
	}
	o := m.Orden
	arComb := combinar(m.AR, m.AREst, o.Periodo)
	maComb := combinar(m.MA, m.MAEst, o.Periodo)

	// pronóstico de la serie diferenciada
	wExt := append(append([]float64(nil), m.serieDif...), make([]float64, h)...)
	eExt := append(append([]float64(nil), m.Residuos...), make([]float64, h)...)
	n := len(m.serieDif)
	for t := n; t < n+h; t++ {
		v := m.Media
		for i, c := range arComb {
			if t-i-1 >= 0 {
				v += c * (wExt[t-i-1] - m.Media)
			}
		}
		for j, c := range maComb {
			if t-j-1 >= 0 && t-j-1 < n {
				v += c * eExt[t-j-1]
			}
		}
		wExt[t] = v
	}
	// pesos psi del modelo diferenciado: psi_0=1,
	// e = w - ar(B)w - b(B)e  =>  w = ar(B)w + (1+b(B))e
	// psi_j = sum ar_i psi_{j-i} + b_j
	psi := make([]float64, h)
	psi[0] = 1
	for j := 1; j < h; j++ {
		v := 0.0
		for i, c := range arComb {
			if j-i-1 >= 0 {
				v += c * psi[j-i-1]
			}
		}
		if j-1 < len(maComb) {
			v += maComb[j-1]
		}
		psi[j] = v
	}
	// integrar psi según diferenciación para la varianza en escala original:
	// aplicar la inversa de (1-B)^d (1-B^s)^D como sumas acumuladas sobre psi.
	psiInt := append([]float64(nil), psi...)
	for k := 0; k < o.DEst; k++ {
		for j := o.Periodo; j < h; j++ {
			psiInt[j] += psiInt[j-o.Periodo]
		}
	}
	for k := 0; k < o.D; k++ {
		for j := 1; j < h; j++ {
			psiInt[j] += psiInt[j-1]
		}
	}
	// revertir diferenciación sobre la media pronosticada
	media := make([]float64, h)
	// reconstruir niveles: primero deshacer d sobre la serie tras D estacional
	serieTrasEst := diferenciar(m.serieOrig, 0, o.DEst, o.Periodo)
	// niveles de la serie tras estacional, extendidos
	niveles := append(append([]float64(nil), serieTrasEst...), make([]float64, h)...)
	base := len(serieTrasEst)
	if o.D == 0 {
		copy(niveles[base:], wExt[n:])
	} else {
		// w es diferencia d-ésima de serieTrasEst; reconstruir por sumas
		// Guardar las últimas d diferencias de cada orden.
		difs := make([][]float64, o.D+1)
		difs[0] = serieTrasEst
		for k := 1; k <= o.D; k++ {
			difs[k] = diferenciar(serieTrasEst, k, 0, 1)
		}
		// extender de arriba abajo
		ext := make([][]float64, o.D+1)
		ext[o.D] = append(append([]float64(nil), difs[o.D]...), wExt[n:]...)
		for k := o.D - 1; k >= 0; k-- {
			ext[k] = append(append([]float64(nil), difs[k]...), make([]float64, h)...)
			inicio := len(difs[k])
			for t := 0; t < h; t++ {
				ext[k][inicio+t] = ext[k][inicio+t-1] + ext[k+1][len(difs[k+1])+t]
			}
		}
		copy(niveles[base:], ext[0][base:])
	}
	if o.DEst == 0 {
		copy(media, niveles[base:])
	} else {
		// deshacer diferenciación estacional D veces
		actual := niveles
		// niveles aquí es la serie tras D diferenciaciones estacionales extendida;
		// hay que reconstruir paso a paso desde la original.
		series := make([][]float64, o.DEst+1)
		series[0] = m.serieOrig
		for k := 1; k <= o.DEst; k++ {
			series[k] = diferenciar(m.serieOrig, 0, k, o.Periodo)
		}
		ext := make([][]float64, o.DEst+1)
		ext[o.DEst] = actual
		for k := o.DEst - 1; k >= 0; k-- {
			ext[k] = append(append([]float64(nil), series[k]...), make([]float64, h)...)
			inicio := len(series[k])
			for t := 0; t < h; t++ {
				// ext[k][inicio+t] = ext[k][inicio+t-periodo] + ext[k+1][len(series[k+1])+t]
				ext[k][inicio+t] = ext[k][inicio+t-o.Periodo] + ext[k+1][len(series[k+1])+t]
			}
		}
		copy(media, ext[0][len(m.serieOrig):])
	}
	pr := Pronostico{Media: media, Inf80: make([]float64, h), Sup80: make([]float64, h),
		Inf95: make([]float64, h), Sup95: make([]float64, h)}
	acum := 0.0
	for j := 0; j < h; j++ {
		acum += psiInt[j] * psiInt[j]
		sd := math.Sqrt(m.Sigma2 * acum)
		pr.Inf80[j] = media[j] - 1.2816*sd
		pr.Sup80[j] = media[j] + 1.2816*sd
		pr.Inf95[j] = media[j] - 1.96*sd
		pr.Sup95[j] = media[j] + 1.96*sd
	}
	return pr, nil
}
