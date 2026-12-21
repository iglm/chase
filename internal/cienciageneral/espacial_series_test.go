package cienciageneral

import (
	"math"
	"strings"
	"testing"
)

func TestKrigingRecuperaSuperficie(t *testing.T) {
	// Campo suave: valor = 10 + 2x + 3y + ondulación; kriging debe
	// interpolar casi exacto en los puntos y bien entre ellos.
	r := nuevoRNG(8)
	var puntos []PuntoEspacial
	for i := 0; i < 60; i++ {
		x, y := 10*r.float64(), 10*r.float64()
		v := 10 + 2*x + 3*y + 2*math.Sin(x/2)*math.Cos(y/2)
		puntos = append(puntos, PuntoEspacial{X: x, Y: y, Valor: v})
	}
	variograma, err := AjustarVariograma(puntos, VariogramaEsferico, 12)
	if err != nil {
		t.Fatal(err)
	}
	if variograma.Rango <= 0 || variograma.MesetaParcial <= 0 {
		t.Errorf("variograma ajustado: %+v", variograma)
	}
	// Interpolación exacta (pepita pequeña) en un punto observado.
	pred, err := KrigingOrdinario(puntos, variograma, [][2]float64{{puntos[0].X, puntos[0].Y}}, 0)
	if err != nil {
		t.Fatal(err)
	}
	if math.Abs(pred[0].Valor-puntos[0].Valor) > 0.5 {
		t.Errorf("kriging en punto observado: %.2f vs %.2f", pred[0].Valor, puntos[0].Valor)
	}
	if pred[0].Varianza < -1e-9 {
		t.Errorf("varianza kriging negativa %.4g", pred[0].Varianza)
	}
	// Validación cruzada mejor que predecir la media.
	rmse, _, err := KrigingValidacionCruzada(puntos, variograma, 20)
	if err != nil {
		t.Fatal(err)
	}
	valores := make([]float64, len(puntos))
	for i, p := range puntos {
		valores[i] = p.Valor
	}
	de := math.Sqrt(varianzaMuestral(valores))
	if rmse > 0.5*de {
		t.Errorf("RMSE LOO kriging %.2f vs DE %.2f", rmse, de)
	}
	// Varianza crece lejos de los datos.
	lejos, err := KrigingOrdinario(puntos, variograma, [][2]float64{{100, 100}}, 0)
	if err != nil {
		t.Fatal(err)
	}
	if !(lejos[0].Varianza > pred[0].Varianza) {
		t.Error("varianza kriging no crece con la distancia")
	}
}

func TestMoranYLISA(t *testing.T) {
	// Rejilla 6x6: mitad oeste baja, mitad este alta -> Moran positivo.
	var coords [][2]float64
	var valores []float64
	r := nuevoRNG(4)
	for fila := 0; fila < 6; fila++ {
		for col := 0; col < 6; col++ {
			coords = append(coords, [2]float64{float64(col), float64(fila)})
			base := 1.0
			if col >= 3 {
				base = 5
			}
			valores = append(valores, base+0.3*r.normal())
		}
	}
	W, err := PesosBandaDistancia(coords, 1.01)
	if err != nil {
		t.Fatal(err)
	}
	res, err := MoranI(valores, W, 199, 12)
	if err != nil {
		t.Fatal(err)
	}
	if res.I < 0.4 {
		t.Errorf("Moran I %.3f, esperaba fuerte positivo", res.I)
	}
	if res.PPermutacion > 0.05 {
		t.Errorf("p permutación Moran %.3f", res.PPermutacion)
	}
	if res.Varianza <= 0 || res.Z < 2 {
		t.Errorf("Moran varianza %.4g z %.2f", res.Varianza, res.Z)
	}
	lisa, err := LISA(valores, W, 199, 13)
	if err != nil {
		t.Fatal(err)
	}
	// Esquina este (col 5, fila 0) debe ser alto-alto; oeste bajo-bajo.
	este := lisa[5]
	oeste := lisa[0]
	if este.Cuadrante != "alto-alto" || oeste.Cuadrante != "bajo-bajo" {
		t.Errorf("LISA cuadrantes este=%s oeste=%s", este.Cuadrante, oeste.Cuadrante)
	}
	// Aleatorio: Moran cercano al esperado.
	aleatorios := make([]float64, 36)
	for i := range aleatorios {
		aleatorios[i] = r.normal()
	}
	resAle, err := MoranI(aleatorios, W, 0, 1)
	if err != nil {
		t.Fatal(err)
	}
	if math.Abs(resAle.I-resAle.Esperado) > 0.35 {
		t.Errorf("Moran aleatorio %.3f lejos del esperado %.3f", resAle.I, resAle.Esperado)
	}
}

func TestETSAutomaticoEstacional(t *testing.T) {
	// Serie con tendencia y estacionalidad mensual aditiva.
	r := nuevoRNG(21)
	n := 72
	serie := make([]float64, n)
	for t := 0; t < n; t++ {
		serie[t] = 100 + 0.8*float64(t) + 12*math.Sin(2*math.Pi*float64(t)/12) + 2*r.normal()
	}
	res, err := ETSAutomatico(serie, 12)
	if err != nil {
		t.Fatal(err)
	}
	if res.Periodo != 12 {
		t.Errorf("periodo %d", res.Periodo)
	}
	_, _, conEst, _ := componentesETS(res.Modelo)
	if !conEst {
		t.Errorf("modelo elegido %s sin estacionalidad en serie estacional", res.Modelo)
	}
	if res.Sigma > 4 {
		t.Errorf("sigma ETS %.2f (ruido verdadero 2)", res.Sigma)
	}
	mediaPron, inf80, sup80, inf95, sup95, err := res.PronosticoETS(24, 5)
	if err != nil {
		t.Fatal(err)
	}
	// Misma fase estacional un año después: debe subir por la tendencia.
	if !(mediaPron[23] > mediaPron[11]+2) {
		t.Errorf("pronóstico sin tendencia: %.1f -> %.1f", mediaPron[11], mediaPron[23])
	}
	for i := 0; i < 12; i++ {
		if !(inf95[i] <= inf80[i] && inf80[i] <= mediaPron[i] && mediaPron[i] <= sup80[i] && sup80[i] <= sup95[i]) {
			t.Errorf("intervalos desordenados en h=%d", i)
		}
	}
	// Serie sin estacionalidad: no debe forzarla si periodo=1.
	plana := make([]float64, 40)
	for t := range plana {
		plana[t] = 50 + 0.3*float64(t) + r.normal()
	}
	resPlana, err := ETSAutomatico(plana, 1)
	if err != nil {
		t.Fatal(err)
	}
	if _, _, conEst, _ := componentesETS(resPlana.Modelo); conEst {
		t.Errorf("modelo %s estacional con periodo 1", resPlana.Modelo)
	}
}

func TestPELTYCCUSUM(t *testing.T) {
	r := nuevoRNG(64)
	n := 120
	serie := make([]float64, n)
	for i := 0; i < n; i++ {
		mu := 0.0
		if i >= 40 && i < 80 {
			mu = 3
		} else if i >= 80 {
			mu = 1
		}
		serie[i] = mu + 0.7*r.normal()
	}
	cambios, err := PELT(serie, 0, 5)
	if err != nil {
		t.Fatal(err)
	}
	if len(cambios) != 2 {
		t.Fatalf("PELT cambios %v, esperaba 2 cerca de 40 y 80", cambios)
	}
	if math.Abs(float64(cambios[0]-40)) > 3 || math.Abs(float64(cambios[1]-80)) > 3 {
		t.Errorf("PELT cambios %v lejos de 40/80", cambios)
	}
	medias := MediasSegmentos(serie, cambios)
	if len(medias) != 3 || math.Abs(medias[1]-3) > 0.5 {
		t.Errorf("medias de segmento %v", medias)
	}
	cusum, err := CUSUM(serie, 0.05, 199, 3, 8)
	if err != nil {
		t.Fatal(err)
	}
	if len(cusum) < 1 || len(cusum) > 4 {
		t.Errorf("CUSUM cambios %v", cusum)
	}
	encontrado := false
	for _, c := range cusum {
		if math.Abs(float64(c-40)) <= 5 || math.Abs(float64(c-80)) <= 5 {
			encontrado = true
		}
	}
	if !encontrado {
		t.Errorf("CUSUM no localizó ningún cambio real: %v", cusum)
	}
	// Sin cambios: PELT no inventa.
	plana := make([]float64, 80)
	for i := range plana {
		plana[i] = 2 + 0.5*r.normal()
	}
	sinCambios, err := PELT(plana, 0, 5)
	if err != nil {
		t.Fatal(err)
	}
	if len(sinCambios) > 1 {
		t.Errorf("PELT inventó cambios en serie plana: %v", sinCambios)
	}
}

func TestOrdenacionEcologica(t *testing.T) {
	// Dos grupos de sitios con especies opuestas.
	tabla := [][]float64{
		{20, 18, 1, 0}, {22, 15, 2, 1}, {19, 20, 0, 2},
		{1, 0, 20, 18}, {0, 2, 22, 15}, {2, 1, 19, 20},
	}
	D, err := MatrizDisimilitud(tabla)
	if err != nil {
		t.Fatal(err)
	}
	if !(D[0][1] < D[0][3]) {
		t.Error("Bray-Curtis intra-grupo debe ser menor que entre grupos")
	}
	pcoa, err := PCoA(D, 2)
	if err != nil {
		t.Fatal(err)
	}
	if pcoa.PorcentajeVarianza[0] < 80 {
		t.Errorf("PCoA eje1 %.1f%%", pcoa.PorcentajeVarianza[0])
	}
	// Los grupos se separan en el eje 1 (signo consistente por grupo).
	signo := func(v float64) float64 {
		if v >= 0 {
			return 1
		}
		return -1
	}
	if signo(pcoa.Puntajes[0][0]) != signo(pcoa.Puntajes[1][0]) ||
		signo(pcoa.Puntajes[0][0]) == signo(pcoa.Puntajes[3][0]) {
		t.Errorf("PCoA no separa grupos: %v", pcoa.Puntajes)
	}
	pca, err := PCAOrdenacion(tabla, 2, false)
	if err != nil {
		t.Fatal(err)
	}
	if pca.PorcentajeVarianza[0] < 80 {
		t.Errorf("PCA eje1 %.1f%%", pca.PorcentajeVarianza[0])
	}
	sitios, especies, err := Correspondencias(tabla, 2)
	if err != nil {
		t.Fatal(err)
	}
	if sitios.PorcentajeVarianza[0] < 80 || len(especies.Puntajes) != 4 {
		t.Errorf("CA eje1 %.1f%% especies %d", sitios.PorcentajeVarianza[0], len(especies.Puntajes))
	}
	nmds, err := NMDS(D, 2, 300)
	if err != nil {
		t.Fatal(err)
	}
	if nmds.Estres > 0.1 {
		t.Errorf("NMDS estrés %.3f", nmds.Estres)
	}
}

func TestGramaticaGraficos(t *testing.T) {
	r := nuevoRNG(2)
	n := 60
	x := make([]float64, n)
	y := make([]float64, n)
	color := make([]string, n)
	faceta := make([]string, n)
	for i := 0; i < n; i++ {
		x[i] = float64(i % 20)
		grupo := "A"
		if i >= 30 {
			grupo = "B"
		}
		color[i] = grupo
		if i%2 == 0 {
			faceta[i] = "2024"
		} else {
			faceta[i] = "2025"
		}
		base := 0.0
		if grupo == "B" {
			base = 5
		}
		y[i] = base + 0.5*x[i] + r.normal()
	}
	g := &Grafico{
		Titulo: "Rendimiento <ensayo>", EtiquetaX: "Dosis", EtiquetaY: "kg",
		X: x, Y: y, Color: color, Faceta: faceta,
		Capas: []CapaGrafico{CapaPuntos, CapaSuavizado},
	}
	svg, err := g.RenderSVG()
	if err != nil {
		t.Fatal(err)
	}
	for _, esperado := range []string{"<svg", "2024", "2025", "Dosis", "kg", "&lt;ensayo&gt;", "<circle", "stroke-dasharray"} {
		if !strings.Contains(svg, esperado) {
			t.Errorf("SVG sin %q", esperado)
		}
	}
	// Histograma, barras y caja.
	hist := &Grafico{X: y, Capas: []CapaGrafico{CapaHistograma}, Bins: 10}
	svgHist, err := hist.RenderSVG()
	if err != nil || !strings.Contains(svgHist, "<rect") {
		t.Errorf("histograma: %v", err)
	}
	cat := make([]float64, n)
	for i := range cat {
		cat[i] = float64(i % 3)
	}
	barras := &Grafico{X: cat, Y: y, Capas: []CapaGrafico{CapaBarras}}
	if _, err := barras.RenderSVG(); err != nil {
		t.Errorf("barras: %v", err)
	}
	caja := &Grafico{X: cat, Y: y, Capas: []CapaGrafico{CapaCaja, CapaPuntos}}
	svgCaja, err := caja.RenderSVG()
	if err != nil || !strings.Contains(svgCaja, "<circle") {
		t.Errorf("caja: %v", err)
	}
	linea := &Grafico{X: x, Y: y, Color: color, Capas: []CapaGrafico{CapaLinea}}
	svgLinea, err := linea.RenderSVG()
	if err != nil || !strings.Contains(svgLinea, "<polyline") {
		t.Errorf("línea: %v", err)
	}
}
