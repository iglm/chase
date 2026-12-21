package cienciageneral

import (
	"fmt"
	"math"
	"strings"
)

// MetodoTau2 es el estimador de la varianza entre estudios.
type MetodoTau2 string

const (
	Tau2DL   MetodoTau2 = "DL"   // DerSimonian-Laird
	Tau2REML MetodoTau2 = "REML" // máxima verosimilitud restringida (perfil)
	Tau2Fijo MetodoTau2 = "fijo" // efecto fijo (tau2 = 0)
)

// ResultadoMetaanalisis resume un metaanálisis de efectos aleatorios.
type ResultadoMetaanalisis struct {
	K             int
	Efecto        float64 // efecto combinado
	ErrorEstandar float64
	ICInferior    float64
	ICSuperior    float64
	Z             float64
	P             float64
	Tau2          float64
	Q             float64 // heterogeneidad de Cochran
	GLQ           int
	PQ            float64
	I2            float64 // % de variación por heterogeneidad
	H2            float64
	// Intervalo de predicción (efecto en un estudio nuevo); NaN si k<3.
	PredInferior float64
	PredSuperior float64
	Pesos        []float64 // pesos % de cada estudio
	Metodo       MetodoTau2
	// Hartung-Knapp: error estándar e IC ajustados (NaN si no se pidió).
	EEHartungKnapp float64
	ICHKInferior   float64
	ICHKSuperior   float64
}

// Metaanalisis combina efectos yi con varianzas vi (o errores estándar si
// se pasa es=true vía MetaanalisisES). alfa para el IC (0.05 típico).
func Metaanalisis(yi, vi []float64, metodo MetodoTau2, alfa float64, hartungKnapp bool) (*ResultadoMetaanalisis, error) {
	k := len(yi)
	if k < 2 || len(vi) != k {
		return nil, errf("se necesitan >= 2 estudios con yi y vi")
	}
	for i := range yi {
		if vi[i] <= 0 || math.IsNaN(yi[i]) {
			return nil, errf("estudio %d con varianza no positiva o efecto NaN", i)
		}
	}
	if alfa <= 0 || alfa >= 1 {
		return nil, errf("alfa fuera de (0,1)")
	}
	// Efecto fijo y Q.
	w := make([]float64, k)
	sumaW, sumaWY := 0.0, 0.0
	for i := range yi {
		w[i] = 1 / vi[i]
		sumaW += w[i]
		sumaWY += w[i] * yi[i]
	}
	muFijo := sumaWY / sumaW
	Q := 0.0
	for i := range yi {
		Q += w[i] * (yi[i] - muFijo) * (yi[i] - muFijo)
	}
	gl := k - 1
	var tau2 float64
	switch metodo {
	case Tau2Fijo:
		tau2 = 0
	case Tau2DL:
		sumaW2 := 0.0
		for _, wi := range w {
			sumaW2 += wi * wi
		}
		c := sumaW - sumaW2/sumaW
		tau2 = math.Max(0, (Q-float64(gl))/c)
	case Tau2REML:
		tau2 = tau2REML(yi, vi)
	default:
		return nil, errf("método tau2 desconocido %q", metodo)
	}
	// Combinado aleatorio.
	wr := make([]float64, k)
	sumaWr, sumaWrY := 0.0, 0.0
	for i := range yi {
		wr[i] = 1 / (vi[i] + tau2)
		sumaWr += wr[i]
		sumaWrY += wr[i] * yi[i]
	}
	mu := sumaWrY / sumaWr
	ee := math.Sqrt(1 / sumaWr)
	z := NormalCuantil(1 - alfa/2)
	res := &ResultadoMetaanalisis{
		K: k, Efecto: mu, ErrorEstandar: ee,
		ICInferior: mu - z*ee, ICSuperior: mu + z*ee,
		Z: mu / ee, P: 2 * (1 - NormalCDF(math.Abs(mu/ee))),
		Tau2: tau2, Q: Q, GLQ: gl, PQ: 1 - Chi2CDF(Q, float64(gl)),
		Metodo: metodo, Pesos: make([]float64, k),
		EEHartungKnapp: math.NaN(), ICHKInferior: math.NaN(), ICHKSuperior: math.NaN(),
		PredInferior: math.NaN(), PredSuperior: math.NaN(),
	}
	if Q > 0 {
		res.I2 = math.Max(0, (Q-float64(gl))/Q) * 100
		res.H2 = Q / float64(gl)
	}
	for i := range wr {
		res.Pesos[i] = 100 * wr[i] / sumaWr
	}
	if k >= 3 {
		t := TCuantil(1-alfa/2, float64(k-2))
		ancho := t * math.Sqrt(tau2+ee*ee)
		res.PredInferior = mu - ancho
		res.PredSuperior = mu + ancho
	}
	if hartungKnapp && k >= 2 {
		qhk := 0.0
		for i := range yi {
			qhk += wr[i] * (yi[i] - mu) * (yi[i] - mu)
		}
		qhk /= float64(k - 1)
		eeHK := math.Sqrt(qhk / sumaWr)
		t := TCuantil(1-alfa/2, float64(k-1))
		res.EEHartungKnapp = eeHK
		res.ICHKInferior = mu - t*eeHK
		res.ICHKSuperior = mu + t*eeHK
	}
	return res, nil
}

// tau2REML maximiza la verosimilitud restringida perfilada sobre tau2>=0
// por búsqueda dorada en log(1+tau2) con borde en 0.
func tau2REML(yi, vi []float64) float64 {
	reml := func(tau2 float64) float64 {
		sumaW, sumaWY := 0.0, 0.0
		for i := range yi {
			wi := 1 / (vi[i] + tau2)
			sumaW += wi
			sumaWY += wi * yi[i]
		}
		mu := sumaWY / sumaW
		ll := 0.0
		for i := range yi {
			v := vi[i] + tau2
			ll += math.Log(v) + (yi[i]-mu)*(yi[i]-mu)/v
		}
		ll += math.Log(sumaW)
		return -0.5 * ll
	}
	mejorTau, mejorLL := 0.0, reml(0)
	// Rejilla + refinamiento dorado en escala log.
	lo, hi := math.Log(1e-8), math.Log(1e4)
	invPhi := (math.Sqrt(5) - 1) / 2
	a, b := lo, hi
	c := b - invPhi*(b-a)
	d := a + invPhi*(b-a)
	for i := 0; i < 200; i++ {
		if reml(math.Exp(c)) < reml(math.Exp(d)) {
			a = c
		} else {
			b = d
		}
		c = b - invPhi*(b-a)
		d = a + invPhi*(b-a)
	}
	tau := math.Exp(0.5 * (a + b))
	if ll := reml(tau); ll > mejorLL {
		mejorTau, mejorLL = tau, ll
	}
	return mejorTau
}

// EggerPrueba: regresión de yi/ee_i sobre 1/ee_i; el intercepto distinto
// de cero sugiere sesgo de publicación (prueba de Egger).
func EggerPrueba(yi, vi []float64) (intercepto, eeIntercepto, p float64, err error) {
	k := len(yi)
	if k < 3 || len(vi) != k {
		return 0, 0, 0, errf("Egger necesita >= 3 estudios")
	}
	X := make([][]float64, k)
	z := make([]float64, k)
	for i := range yi {
		if vi[i] <= 0 {
			return 0, 0, 0, errf("varianza no positiva en %d", i)
		}
		ee := math.Sqrt(vi[i])
		X[i] = []float64{1, 1 / ee}
		z[i] = yi[i] / ee
	}
	beta, xtxInv, err := minimosCuadrados(X, z)
	if err != nil {
		return 0, 0, 0, err
	}
	sse := 0.0
	for i := range z {
		pred := beta[0] + beta[1]*X[i][1]
		sse += (z[i] - pred) * (z[i] - pred)
	}
	s2 := sse / float64(k-2)
	eeIntercepto = math.Sqrt(s2 * xtxInv[0][0])
	t := beta[0] / eeIntercepto
	p = 2 * (1 - TCDF(math.Abs(t), float64(k-2)))
	return beta[0], eeIntercepto, p, nil
}

// ForestPlotSVG dibuja el gráfico de bosque: efecto e IC por estudio y el
// rombo del combinado. Etiquetas opcionales.
func ForestPlotSVG(etiquetas []string, yi, vi []float64, res *ResultadoMetaanalisis, ancho int) (string, error) {
	k := len(yi)
	if k == 0 || len(vi) != k || res == nil {
		return "", errf("forest plot sin estudios o sin resultado")
	}
	if ancho <= 0 {
		ancho = 720
	}
	altoFila := 26
	alto := (k+2)*altoFila + 30
	minX, maxX := math.Inf(1), math.Inf(-1)
	for i := range yi {
		ee := math.Sqrt(vi[i])
		minX = math.Min(minX, yi[i]-1.96*ee)
		maxX = math.Max(maxX, yi[i]+1.96*ee)
	}
	minX = math.Min(minX, res.ICInferior)
	maxX = math.Max(maxX, res.ICSuperior)
	if minX > 0 {
		minX = 0
	}
	if maxX < 0 {
		maxX = 0
	}
	margenIzq, margenDer := 170.0, 30.0
	esc := func(v float64) float64 {
		return margenIzq + (v-minX)/(maxX-minX)*(float64(ancho)-margenIzq-margenDer)
	}
	var sb strings.Builder
	fmt.Fprintf(&sb, `<svg xmlns="http://www.w3.org/2000/svg" width="%d" height="%d" viewBox="0 0 %d %d">`, ancho, alto, ancho, alto)
	sb.WriteString(`<rect width="100%" height="100%" fill="white"/>`)
	x0 := esc(0)
	fmt.Fprintf(&sb, `<line x1="%.1f" y1="10" x2="%.1f" y2="%d" stroke="#999" stroke-dasharray="4 3"/>`, x0, x0, alto-20)
	for i := range yi {
		y := float64(20 + i*altoFila)
		ee := math.Sqrt(vi[i])
		etq := fmt.Sprintf("Estudio %d", i+1)
		if i < len(etiquetas) && etiquetas[i] != "" {
			etq = etiquetas[i]
		}
		fmt.Fprintf(&sb, `<text x="8" y="%.1f" font-family="sans-serif" font-size="12">%s</text>`, y+4, escaparXML(etq))
		fmt.Fprintf(&sb, `<line x1="%.1f" y1="%.1f" x2="%.1f" y2="%.1f" stroke="#1565c0" stroke-width="2"/>`,
			esc(yi[i]-1.96*ee), y, esc(yi[i]+1.96*ee), y)
		lado := 4 + res.Pesos[i]/8
		fmt.Fprintf(&sb, `<rect x="%.1f" y="%.1f" width="%.1f" height="%.1f" fill="#1565c0"/>`,
			esc(yi[i])-lado/2, y-lado/2, lado, lado)
	}
	y := float64(20 + k*altoFila)
	cx, lx, rx := esc(res.Efecto), esc(res.ICInferior), esc(res.ICSuperior)
	fmt.Fprintf(&sb, `<polygon points="%.1f,%.1f %.1f,%.1f %.1f,%.1f %.1f,%.1f" fill="#2e7d32"/>`,
		lx, y, cx, y-8, rx, y, cx, y+8)
	fmt.Fprintf(&sb, `<text x="8" y="%.1f" font-family="sans-serif" font-size="12" font-weight="bold">Combinado (I²=%.0f%%)</text>`, y+4, res.I2)
	sb.WriteString("</svg>")
	return sb.String(), nil
}
