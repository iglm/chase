package cienciageneral

import (
	"math"
	"testing"
)

// Generador sintético determinista para las pruebas.
func datosSinteticos(n int, semilla int64) *rng { return nuevoRNG(semilla) }

func TestModeloMixtoRecuperaVarianzas(t *testing.T) {
	// y = 10 + 2 x + u_finca + e, sigma_finca=1.5, sigma=1.
	r := datosSinteticos(0, 99)
	nFincas, porFinca := 12, 10
	n := nFincas * porFinca
	u := make([]float64, nFincas)
	for i := range u {
		u[i] = 1.5 * r.normal()
	}
	X := make([][]float64, n)
	y := make([]float64, n)
	grupo := make([]int, n)
	idx := 0
	for f := 0; f < nFincas; f++ {
		for k := 0; k < porFinca; k++ {
			x := r.normal()
			X[idx] = []float64{1, x}
			y[idx] = 10 + 2*x + u[f] + r.normal()
			grupo[idx] = f
			idx++
		}
	}
	res, err := ModeloLinealMixto(X, y, [][]int{grupo})
	if err != nil {
		t.Fatal(err)
	}
	cerca(t, "mixto intercepto", res.Beta[0], 10, 0.8)
	cerca(t, "mixto pendiente", res.Beta[1], 2, 0.35)
	if res.VarianzasGrupo[0] < 0.8 || res.VarianzasGrupo[0] > 5.5 {
		t.Errorf("varianza finca %.2f (verdadera 2.25)", res.VarianzasGrupo[0])
	}
	if res.VarianzaResidual < 0.6 || res.VarianzaResidual > 1.6 {
		t.Errorf("varianza residual %.2f (verdadera 1)", res.VarianzaResidual)
	}
	// BLUPs correlacionan con los u verdaderos.
	corr := correlacion(res.BLUPs[0], u)
	if corr < 0.85 {
		t.Errorf("correlación BLUP-u %.3f", corr)
	}
	// Cruzado: finca y año.
	grupoAnio := make([]int, n)
	for i := range grupoAnio {
		grupoAnio[i] = i % 3
	}
	res2, err := ModeloLinealMixto(X, y, [][]int{grupo, grupoAnio})
	if err != nil {
		t.Fatal(err)
	}
	if len(res2.VarianzasGrupo) != 2 {
		t.Errorf("varianzas cruzadas: %v", res2.VarianzasGrupo)
	}
}

func correlacion(a, b []float64) float64 {
	ma, mb := media(a), media(b)
	num, da, db := 0.0, 0.0, 0.0
	for i := range a {
		num += (a[i] - ma) * (b[i] - mb)
		da += (a[i] - ma) * (a[i] - ma)
		db += (b[i] - mb) * (b[i] - mb)
	}
	return num / math.Sqrt(da*db)
}

func TestGLMPoissonYBinomialNegativa(t *testing.T) {
	// log mu = 0.5 + 0.8 x, Poisson.
	r := nuevoRNG(1234)
	n := 400
	X := make([][]float64, n)
	y := make([]float64, n)
	for i := 0; i < n; i++ {
		x := r.normal()
		X[i] = []float64{1, x}
		mu := math.Exp(0.5 + 0.8*x)
		y[i] = float64(poissonMuestra(r, mu))
	}
	res, err := GLMConteos(X, y, nil, GLMPoisson)
	if err != nil {
		t.Fatal(err)
	}
	cerca(t, "Poisson beta0", res.Beta[0], 0.5, 0.15)
	cerca(t, "Poisson beta1", res.Beta[1], 0.8, 0.15)
	if !res.Convergio {
		t.Error("Poisson no convergió")
	}
	// Sobredisperso: mezcla gamma-Poisson con theta=2.
	yNB := make([]float64, n)
	for i := 0; i < n; i++ {
		mu := math.Exp(0.5 + 0.8*X[i][1])
		// Gamma(theta, mu/theta) vía suma de exponenciales si theta entero.
		g := 0.0
		for k := 0; k < 2; k++ {
			g += -math.Log(1-r.float64()) * (mu / 2)
		}
		yNB[i] = float64(poissonMuestra(r, g))
	}
	resP, err := GLMConteos(X, yNB, nil, GLMPoisson)
	if err != nil {
		t.Fatal(err)
	}
	if resP.DispersionPearson < 1.3 {
		t.Errorf("dispersión Pearson %.2f debería delatar sobredispersión", resP.DispersionPearson)
	}
	resNB, err := GLMConteos(X, yNB, nil, GLMBinomialNegativa)
	if err != nil {
		t.Fatal(err)
	}
	cerca(t, "NB beta1", resNB.Beta[1], 0.8, 0.2)
	if resNB.Theta < 0.8 || resNB.Theta > 6 {
		t.Errorf("theta NB %.2f (verdadero 2)", resNB.Theta)
	}
	if !(resNB.AIC < resP.AIC) {
		t.Errorf("AIC NB %.1f debería ganar a Poisson %.1f en datos sobredispersos", resNB.AIC, resP.AIC)
	}
	// Offset: exposición doble duplica mu.
	offset := make([]float64, n)
	for i := range offset {
		offset[i] = math.Log(2)
	}
	resOff, err := GLMConteos(X, y, offset, GLMPoisson)
	if err != nil {
		t.Fatal(err)
	}
	cerca(t, "Poisson con offset beta0", resOff.Beta[0], res.Beta[0]-math.Log(2), 0.05)
}

func poissonMuestra(r *rng, mu float64) int {
	// Knuth para mu moderado; normal redondeada para mu grande.
	if mu > 60 {
		v := int(math.Round(mu + math.Sqrt(mu)*r.normal()))
		if v < 0 {
			return 0
		}
		return v
	}
	L := math.Exp(-mu)
	k := 0
	p := 1.0
	for {
		k++
		p *= r.float64()
		if p <= L {
			return k - 1
		}
	}
}

func TestGAMRecuperaCurva(t *testing.T) {
	// y = sin(2 pi x / 10) * 3 + 0.5 z + ruido, x en [0,10].
	r := nuevoRNG(77)
	n := 200
	suaves := make([][]float64, n)
	lineales := make([][]float64, n)
	y := make([]float64, n)
	for i := 0; i < n; i++ {
		x := 10 * r.float64()
		z := r.normal()
		suaves[i] = []float64{x}
		lineales[i] = []float64{z}
		y[i] = 3*math.Sin(2*math.Pi*x/10) + 0.5*z + 0.4*r.normal()
	}
	res, err := GAM(suaves, lineales, y, 12)
	if err != nil {
		t.Fatal(err)
	}
	if res.R2Ajustado < 0.9 {
		t.Errorf("GAM R2 ajustado %.3f", res.R2Ajustado)
	}
	cerca(t, "GAM beta lineal", res.BetaLineal[0], 0.5, 0.15)
	// Efecto suave en x=2.5 (máximo del seno, centrado ~ +3) y x=7.5 (~ -3).
	dif := res.EfectoSuave(0, 2.5) - res.EfectoSuave(0, 7.5)
	if dif < 4.5 || dif > 6.5 {
		t.Errorf("amplitud del suave %.2f (esperada ~6)", dif)
	}
	if res.GradosLibertadEfectivos <= 2 || res.GradosLibertadEfectivos >= 14 {
		t.Errorf("edf %.2f fuera de rango", res.GradosLibertadEfectivos)
	}
	pred, err := res.PrediceGAM([][]float64{{2.5}, {7.5}}, [][]float64{{0}, {0}})
	if err != nil {
		t.Fatal(err)
	}
	if !(pred[0] > pred[1]) {
		t.Error("predicción GAM no respeta la curva")
	}
}

func TestSupervivenciaCoxYAFT(t *testing.T) {
	// Riesgo basal exponencial, HR = exp(0.7) para x=1.
	r := nuevoRNG(2024)
	n := 500
	X := make([][]float64, n)
	tiempos := make([]float64, n)
	evento := make([]bool, n)
	for i := 0; i < n; i++ {
		x := float64(i % 2)
		X[i] = []float64{x}
		tasa := 0.1 * math.Exp(0.7*x)
		tEvento := -math.Log(1-r.float64()) / tasa
		tCensura := 15 * r.float64()
		if tEvento <= tCensura {
			tiempos[i] = tEvento
			evento[i] = true
		} else {
			tiempos[i] = tCensura
			evento[i] = false
		}
	}
	cox, err := CoxPH(X, tiempos, evento)
	if err != nil {
		t.Fatal(err)
	}
	cerca(t, "Cox beta", cox.Beta[0], 0.7, 0.3)
	if cox.RazonRiesgo[0] < 1.4 || cox.RazonRiesgo[0] > 2.9 {
		t.Errorf("HR %.2f (verdadero 2.01)", cox.RazonRiesgo[0])
	}
	if cox.Concordancia < 0.55 || cox.Concordancia > 0.75 {
		t.Errorf("concordancia %.3f", cox.Concordancia)
	}
	s0 := cox.SupervivenciaCox([]float64{0}, 5)
	s1 := cox.SupervivenciaCox([]float64{1}, 5)
	if !(s0 > s1) {
		t.Errorf("S(5|x=0)=%.3f debe superar S(5|x=1)=%.3f", s0, s1)
	}
	// Log-rank entre grupos.
	grupo := make([]int, n)
	for i := range grupo {
		grupo[i] = i % 2
	}
	chi2, p, err := LogRank(tiempos, evento, grupo)
	if err != nil {
		t.Fatal(err)
	}
	if chi2 <= 0 || p > 0.01 {
		t.Errorf("log-rank chi2=%.1f p=%.4f, esperaba significancia", chi2, p)
	}
	// AFT Weibull sobre los mismos datos (con intercepto).
	Xa := make([][]float64, n)
	for i := range Xa {
		Xa[i] = []float64{1, X[i][0]}
	}
	aft, err := AFT(Xa, tiempos, evento, AFTWeibull)
	if err != nil {
		t.Fatal(err)
	}
	// En AFT, beta1 = -0.7 (tiempo acelerado) para riesgo exponencial.
	cerca(t, "AFT beta1", aft.Beta[1], -0.7, 0.35)
	cerca(t, "AFT sigma", aft.Sigma, 1, 0.25)
	aftLN, err := AFT(Xa, tiempos, evento, AFTLognormal)
	if err != nil {
		t.Fatal(err)
	}
	if math.IsNaN(aftLN.LogVerosimilitud) {
		t.Error("AFT lognormal sin verosimilitud")
	}
	km, err := KaplanMeier(tiempos, evento)
	if err != nil {
		t.Fatal(err)
	}
	if km.SupervivenciaEn(0) != 1 || km.SupervivenciaEn(100) >= km.SupervivenciaEn(1) {
		t.Error("KM no monótona en extremos")
	}
}

func TestMetaanalisisREMLYForest(t *testing.T) {
	yi := []float64{0.85, 0.10, 0.95, 0.25, 0.70, 0.05}
	vi := []float64{0.04, 0.09, 0.0625, 0.0225, 0.16, 0.05}
	reml, err := Metaanalisis(yi, vi, Tau2REML, 0.05, true)
	if err != nil {
		t.Fatal(err)
	}
	if reml.Tau2 <= 0 {
		t.Errorf("tau2 REML %.4f debería ser > 0", reml.Tau2)
	}
	if math.IsNaN(reml.PredInferior) || !(reml.PredInferior < reml.ICInferior) {
		t.Error("intervalo de predicción debe ser más ancho que el IC")
	}
	if math.IsNaN(reml.EEHartungKnapp) {
		t.Error("Hartung-Knapp ausente")
	}
	svg, err := ForestPlotSVG([]string{"A", "B", "C", "D", "E", "F"}, yi, vi, reml, 720)
	if err != nil {
		t.Fatal(err)
	}
	if len(svg) < 500 {
		t.Error("forest plot demasiado corto")
	}
	_, _, pEgger, err := EggerPrueba(yi, vi)
	if err != nil {
		t.Fatal(err)
	}
	if pEgger < 0 || pEgger > 1 {
		t.Errorf("p Egger %.3f", pEgger)
	}
}

func TestRegresionesRobustas(t *testing.T) {
	r := nuevoRNG(555)
	n := 200
	X := make([][]float64, n)
	y := make([]float64, n)
	for i := 0; i < n; i++ {
		x1 := r.normal()
		x2 := 0.9*x1 + 0.44*r.normal() // colineal
		x3 := r.normal()               // ruido puro
		X[i] = []float64{x1, x2, x3}
		y[i] = 1 + 2*x1 + 0*x2 + 0*x3 + 0.5*r.normal()
	}
	// Atípicos para Huber.
	ySucio := append([]float64(nil), y...)
	for i := 0; i < n; i += 20 {
		ySucio[i] += 15
	}
	huber, err := Huber(X, ySucio, 0)
	if err != nil {
		t.Fatal(err)
	}
	if math.Abs(huber.Beta[0]-2) > 0.5 {
		t.Errorf("Huber beta1 %.2f (verdadero 2 con atípicos)", huber.Beta[0])
	}
	ridge, err := Ridge(X, y, -1)
	if err != nil {
		t.Fatal(err)
	}
	if ridge.Lambda <= 0 || ridge.R2 < 0.85 {
		t.Errorf("ridge lambda=%.4g R2=%.3f", ridge.Lambda, ridge.R2)
	}
	lasso, err := Lasso(X, y, -1, 42)
	if err != nil {
		t.Fatal(err)
	}
	if lasso.R2 < 0.85 {
		t.Errorf("lasso R2 %.3f", lasso.R2)
	}
	// Lasso debería encoger el ruido x3 más que la señal combinada.
	if math.Abs(lasso.Beta[2]) > 0.3 {
		t.Errorf("lasso beta ruido %.3f no encogido", lasso.Beta[2])
	}
	// Cuantílica mediana y tau=0.9 con ruido heterocedástico simple.
	med, err := Cuantilica(X, y, 0.5)
	if err != nil {
		t.Fatal(err)
	}
	if math.Abs(med.Beta[0]+med.Beta[1]*0.9-2) > 0.6 {
		t.Errorf("cuantílica mediana efecto combinado %.2f", med.Beta[0]+0.9*med.Beta[1])
	}
	q90, err := Cuantilica(X, y, 0.9)
	if err != nil {
		t.Fatal(err)
	}
	if !(q90.Intercepto > med.Intercepto) {
		t.Errorf("cuantil 0.9 intercepto %.2f debe superar mediana %.2f", q90.Intercepto, med.Intercepto)
	}
}

func TestBoostingYExplicabilidad(t *testing.T) {
	// y = 3*I(x1>0) + 2 x2 + ruido; x3 ruido.
	r := nuevoRNG(31)
	n := 500
	X := make([][]float64, n)
	y := make([]float64, n)
	for i := 0; i < n; i++ {
		x1, x2, x3 := r.normal(), r.normal(), r.normal()
		X[i] = []float64{x1, x2, x3}
		efecto := 0.0
		if x1 > 0 {
			efecto = 3
		}
		y[i] = efecto + 2*x2 + 0.5*r.normal()
	}
	modelo, err := BoostingHistogramas(X, y, OpcionesBoosting{
		Arboles: 250, ProfundidadMax: 3, TasaAprendizaje: 0.1, MinHojas: 10, Semilla: 1,
	})
	if err != nil {
		t.Fatal(err)
	}
	pred, err := modelo.PrediceBoosting(X)
	if err != nil {
		t.Fatal(err)
	}
	rss, tss := 0.0, 0.0
	my := media(y)
	for i := range y {
		rss += (y[i] - pred[i]) * (y[i] - pred[i])
		tss += (y[i] - my) * (y[i] - my)
	}
	r2 := 1 - rss/tss
	if r2 < 0.9 {
		t.Errorf("boosting R2 entrenamiento %.3f", r2)
	}
	if modelo.Importancias[2] > modelo.Importancias[0] || modelo.Importancias[2] > modelo.Importancias[1] {
		t.Errorf("importancias: ruido x3 no es el menor: %v", modelo.Importancias)
	}
	if !(modelo.PerdidaEntrenamiento[len(modelo.PerdidaEntrenamiento)-1] < modelo.PerdidaEntrenamiento[0]) {
		t.Error("pérdida de boosting no decrece")
	}
	// Clasificación.
	yc := make([]float64, n)
	for i := range yc {
		if y[i] > media(y) {
			yc[i] = 1
		}
	}
	clasif, err := BoostingHistogramas(X, yc, OpcionesBoosting{
		Arboles: 150, ProfundidadMax: 3, TasaAprendizaje: 0.1, Clasificacion: true, Semilla: 2,
	})
	if err != nil {
		t.Fatal(err)
	}
	probs, err := clasif.ProbabilidadBoosting(X)
	if err != nil {
		t.Fatal(err)
	}
	aciertos := 0
	for i := range yc {
		predClase := 0.0
		if probs[i] > 0.5 {
			predClase = 1
		}
		if predClase == yc[i] {
			aciertos++
		}
	}
	if float64(aciertos)/float64(n) < 0.85 {
		t.Errorf("exactitud clasificación %.3f", float64(aciertos)/float64(n))
	}
	// Explicabilidad sobre el regresor.
	predecir := func(fila []float64) float64 {
		p, _ := modelo.PrediceBoosting([][]float64{fila})
		return p[0]
	}
	imp, mseBase, err := ImportanciaPermutacion(predecir, X, y, 3, 9)
	if err != nil {
		t.Fatal(err)
	}
	if mseBase <= 0 || imp[2] > imp[0] || imp[2] > imp[1] {
		t.Errorf("importancia permutación: base %.3f imp %v", mseBase, imp)
	}
	pdp, err := DependenciaParcial(predecir, X, 0, []float64{-2, -0.5, 0.5, 2})
	if err != nil {
		t.Fatal(err)
	}
	if !(pdp.Valores[3]-pdp.Valores[0] > 2) {
		t.Errorf("PDP x1 salto %.2f (esperado ~3)", pdp.Valores[3]-pdp.Valores[0])
	}
	pdp2, err := DependenciaParcial2D(predecir, X, 0, 1, []float64{-1, 1}, []float64{-1, 1})
	if err != nil {
		t.Fatal(err)
	}
	if !(pdp2[1][1] > pdp2[0][0]) {
		t.Error("PDP 2D no crece con x1 y x2")
	}
}
