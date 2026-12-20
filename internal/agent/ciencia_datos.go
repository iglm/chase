package agent

// Ciencia de datos local (oleada 1, 0.28): estadística inferencial,
// series de tiempo, geo de finca y gráficos PNG/SVG/caja ejecutados
// en Go a 0 tokens. Doctrina intacta: el modelo decide si invoca
// estas herramientas (toolloop) y sintetiza; el respaldo
// determinista (cienciaDatosAnswer) solo reclama verbo explícito
// con datos completos, detrás de templateAllowed, nunca en el
// fast-path ni antes de modelo-primero con modelo sano; sin
// modelo o en degradado (reserva/fallo local) reclama antes del
// degradado declarado (0.29), porque es sintaxis cerrada con
// datos, no charla interpretada. La observación es resumen
// acotado (pruneObs, máx. 6000 runas), nunca volcado; los archivos
// PNG/SVG/CSV salen como adjuntos en a.pendingFiles, como
// crear_excel. Entradas acotadas en el cableado: listas, filas,
// dimensiones y tamaño de archivo tienen tope declarado.

import (
	"bytes"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/iglm/chase/internal/datatable"
	"github.com/iglm/chase/internal/estadistica"
	"github.com/iglm/chase/internal/geo"
	"github.com/iglm/chase/internal/graficos"
	"github.com/iglm/chase/internal/office"
	"github.com/iglm/chase/internal/series"
)

const (
	cienciaMaxValores    = 10000 // por lista/grupo inline
	cienciaMaxGrupos     = 20
	cienciaMaxArchivo    = 32 << 20
	cienciaMaxPronostico = 60
)

// cienciaDatosTool ejecuta una de las cinco herramientas del
// toolloop. Devuelve observación resumida o error clasificado.
func (a *Agent) cienciaDatosTool(tool, consulta string) (string, string) {
	var out string
	var err error
	switch tool {
	case "analizar_tabla":
		out, err = a.analizarTabla(consulta)
	case "prueba_estadistica":
		out, err = pruebaEstadistica(consulta)
	case "serie_tiempo":
		out, err = serieTiempo(consulta)
	case "geo_finca":
		out, err = a.geoFinca(consulta)
	case "graficar_datos":
		out, err = a.graficarDatos(consulta)
	default:
		return "", "PERMISSION_DENIED: herramienta de ciencia de datos desconocida"
	}
	if err != nil {
		return "", "INVALID_ARGS: " + err.Error()
	}
	return pruneObs(out), ""
}

// cienciaDatosAnswer es el respaldo determinista estrecho: solo
// verbo explícito + datos completos. Si faltan datos devuelve
// false y la conversación sigue con el modelo; no secuestra
// charla sobre estadística, opiniones ni seguimientos.
func (a *Agent) cienciaDatosAnswer(msg string) (Reply, bool) {
	tool, consulta, ok := cienciaDatosIntencion(msg)
	if !ok {
		return Reply{}, false
	}
	out, classErr := a.cienciaDatosTool(tool, consulta)
	if classErr != "" {
		// Datos incompletos o inválidos: no reclamar; el modelo
		// pide lo que falta conversando.
		return Reply{}, false
	}
	return det(out, "ciencia-datos")
}

var (
	cienciaOpinionRe = regexp.MustCompile(`(?i)^(que opinas|que piensas|hablame de|cuentame de|que sabes de|opinion sobre|y eso|y que|entonces)\b`)
	cienciaFechaRe   = regexp.MustCompile(`\d{4}-\d{2}-\d{2}`)
	cienciaCoordRe   = regexp.MustCompile(`-?\d{1,2}[.,]\d+\s*[,;]\s*-?\d{1,3}[.,]\d+`)
)

// cienciaDatosIntencion clasifica el respaldo: verbo explícito y
// datos completos en el mismo mensaje, o no reclama.
func cienciaDatosIntencion(msg string) (tool, consulta string, ok bool) {
	low := normLow(strings.TrimSpace(msg))
	if cienciaOpinionRe.MatchString(low) {
		return "", "", false
	}
	// Prefijo explícito de la entrada de catálogo.
	if strings.HasPrefix(low, "ciencia-datos:") || strings.HasPrefix(low, "ciencia de datos:") {
		rest := strings.TrimSpace(msg[strings.Index(msg, ":")+1:])
		return cienciaDatosIntencion(rest)
	}
	grupos := parseGrupos(msg)
	switch {
	case (strings.Contains(low, "prueba t") || strings.Contains(low, "t de student") ||
		strings.Contains(low, "anova") || strings.Contains(low, "chi-cuadrado") ||
		strings.Contains(low, "chi cuadrado") || strings.Contains(low, "intervalo de confianza") ||
		strings.Contains(low, "regresion multiple") || strings.Contains(low, "regresion lineal")) &&
		len(grupos) >= 1 && totalValores(grupos) >= 4:
		return "prueba_estadistica", msg, true
	case (strings.Contains(low, "pronostica") || strings.Contains(low, "pronostico") ||
		strings.Contains(low, "serie de tiempo") || strings.Contains(low, "estacionalidad") ||
		strings.Contains(low, "remuestrea")) && len(cienciaFechaRe.FindAllString(msg, -1)) >= 3:
		return "serie_tiempo", msg, true
	case (strings.Contains(low, "area del lote") || strings.Contains(low, "area de lote") ||
		strings.Contains(low, "hectareas del lote") || strings.Contains(low, "perimetro del lote") ||
		strings.Contains(low, "mapa idw") || strings.Contains(low, "interpolacion idw")) &&
		(len(cienciaCoordRe.FindAllString(msg, -1)) >= 3 || dataPathRe.MatchString(msg)):
		return "geo_finca", msg, true
	case (strings.Contains(low, "grafico de caja") || strings.Contains(low, "diagrama de caja") ||
		strings.Contains(low, "boxplot") || strings.Contains(low, "barras agrupadas") ||
		strings.Contains(low, "grafico png") || strings.Contains(low, "grafica png")) &&
		len(grupos) >= 1 && totalValores(grupos) >= 3:
		return "graficar_datos", msg, true
	case (strings.Contains(low, "analiza la tabla") || strings.Contains(low, "analizar tabla") ||
		strings.Contains(low, "describe la tabla") || strings.Contains(low, "faltantes de la tabla") ||
		strings.Contains(low, "rellena los faltantes") || strings.Contains(low, "descarta los faltantes")) &&
		(strings.Contains(msg, "\n") || dataPathRe.MatchString(msg)):
		return "analizar_tabla", msg, true
	}
	return "", "", false
}

func totalValores(grupos []grupoDatos) int {
	n := 0
	for _, g := range grupos {
		n += len(g.Valores)
	}
	return n
}

// --- parseo de listas y grupos (números colombianos) ---

type grupoDatos struct {
	Nombre  string
	Valores []float64
}

// parseNumeros lee una lista separada por espacios, punto y coma o
// comas entre enteros; la coma decimal colombiana (1,5) y los
// miles con punto (1.234,5) se respetan vía chartNum.
func parseNumeros(s string) []float64 {
	s = strings.TrimSpace(s)
	if s == "" {
		return nil
	}
	var fields []string
	if strings.ContainsAny(s, " \t\n") {
		fields = strings.FieldsFunc(s, func(r rune) bool {
			return r == ' ' || r == '\t' || r == '\n' || r == ';'
		})
	} else if strings.Count(s, ",") >= 2 && !regexp.MustCompile(`^-?\d+,\d+$`).MatchString(s) {
		fields = strings.Split(s, ",")
	} else {
		fields = []string{s}
	}
	var out []float64
	for _, f := range fields {
		f = strings.Trim(f, "[]()")
		if v, ok := chartNum(f); ok {
			out = append(out, v)
			if len(out) > cienciaMaxValores {
				return out
			}
		}
	}
	return out
}

var grupoEtiquetaRe = regexp.MustCompile(`^([\p{L}][\p{L}\d _-]{0,24}?)\s*[:=]\s*(.+)$`)

// parseGrupos parte por ';', '|' o saltos de línea y lee grupos
// «Nombre: 1 2 3» o listas sueltas. El preámbulo con verbo y dos
// puntos («prueba t: A: …») no se confunde con un grupo porque su
// resto no es solo números.
func parseGrupos(msg string) []grupoDatos {
	// Quita el preámbulo hasta el primer ':' si lo que sigue trae
	// grupos etiquetados o la frase es un comando conocido.
	rest := msg
	if i := strings.Index(rest, ":"); i >= 0 {
		head := normLow(rest[:i])
		if strings.Contains(head, "prueba") || strings.Contains(head, "anova") ||
			strings.Contains(head, "chi") || strings.Contains(head, "intervalo") ||
			strings.Contains(head, "regresion") || strings.Contains(head, "serie") ||
			strings.Contains(head, "grafico") || strings.Contains(head, "grafica") ||
			strings.Contains(head, "caja") || strings.Contains(head, "boxplot") ||
			strings.Contains(head, "barras") || strings.Contains(head, "describe") ||
			strings.Contains(head, "idw") || strings.Contains(head, "lote") {
			rest = rest[i+1:]
		}
	}
	var partes []string
	for _, p := range strings.FieldsFunc(rest, func(r rune) bool { return r == ';' || r == '|' || r == '\n' }) {
		if strings.TrimSpace(p) != "" {
			partes = append(partes, strings.TrimSpace(p))
		}
	}
	var grupos []grupoDatos
	for _, p := range partes {
		nombre, cuerpo := "", p
		if m := grupoEtiquetaRe.FindStringSubmatch(p); m != nil {
			// Solo es etiqueta si el resto son números.
			if nums := parseNumeros(m[2]); len(nums) > 0 && soloNumeros(m[2]) {
				nombre, cuerpo = strings.TrimSpace(m[1]), m[2]
			}
		}
		nums := parseNumeros(cuerpo)
		if len(nums) == 0 {
			continue
		}
		if nombre == "" {
			nombre = fmt.Sprintf("grupo %d", len(grupos)+1)
		}
		grupos = append(grupos, grupoDatos{Nombre: nombre, Valores: nums})
		if len(grupos) > cienciaMaxGrupos {
			break
		}
	}
	return grupos
}

func soloNumeros(s string) bool {
	for _, f := range strings.FieldsFunc(s, func(r rune) bool {
		return r == ' ' || r == '\t' || r == ',' || r == ';'
	}) {
		if _, ok := chartNum(strings.Trim(f, "[]()")); !ok {
			return false
		}
	}
	return true
}

func fmtP(p float64) string {
	if p < 0.001 {
		return fmt.Sprintf("%.3g", p)
	}
	return chartFmt(math.Round(p*10000) / 10000)
}

func veredictoP(p float64) string {
	if p < 0.05 {
		return "con α=0,05 se rechaza la hipótesis nula"
	}
	return "con α=0,05 no se rechaza la hipótesis nula (eso no prueba que sea cierta)"
}

// --- prueba_estadistica ---

func pruebaEstadistica(consulta string) (string, error) {
	low := normLow(consulta)
	grupos := parseGrupos(consulta)
	if len(grupos) == 0 {
		return "", fmt.Errorf("prueba_estadistica necesita datos: «prueba t: A: 10 12 11; B: 14 15 13», «anova: A: …; B: …; C: …», «chi-cuadrado: 10 20; 30 40», «intervalo de confianza: 10 12 11 13» o «regresión múltiple: y: …; x1: …; x2: …»")
	}
	for _, g := range grupos {
		if len(g.Valores) > cienciaMaxValores {
			return "", fmt.Errorf("grupo %q con más de %d valores", g.Nombre, cienciaMaxValores)
		}
	}
	switch {
	case strings.Contains(low, "chi"):
		tabla := make([][]float64, len(grupos))
		for i, g := range grupos {
			tabla[i] = g.Valores
		}
		res, err := estadistica.ChiCuadradoIndependencia(tabla)
		if err != nil {
			return "", err
		}
		return fmt.Sprintf("Chi-cuadrado de independencia (0 tokens): χ²=%s, gl=%d, p=%s, n=%s; %s. Esperados mínimos y supuestos: celdas esperadas ≥5 para que la aproximación sea confiable.",
			chartFmt(res.Estadistico), res.GradosLibertad, fmtP(res.ValorP), chartFmt(res.N), veredictoP(res.ValorP)), nil
	case strings.Contains(low, "anova"):
		gs := make([][]float64, len(grupos))
		nombres := make([]string, len(grupos))
		for i, g := range grupos {
			gs[i], nombres[i] = g.Valores, g.Nombre
		}
		res, err := estadistica.ANOVAUnFactor(gs...)
		if err != nil {
			return "", err
		}
		medias := make([]string, len(grupos))
		for i := range grupos {
			medias[i] = fmt.Sprintf("%s=%s (n=%d)", nombres[i], chartFmt(res.MediasGrupos[i]), len(gs[i]))
		}
		return fmt.Sprintf("ANOVA de un factor (0 tokens): F(%d,%d)=%s, p=%s, η²=%s; %s. Medias: %s.",
			res.GLEntre, res.GLDentro, chartFmt(res.F), fmtP(res.ValorP), chartFmt(res.EtaCuadrado),
			veredictoP(res.ValorP), strings.Join(medias, ", ")), nil
	case strings.Contains(low, "regresion"):
		return regresionConsulta(low, grupos)
	case strings.Contains(low, "intervalo de confianza") || strings.Contains(low, "describe"):
		x := grupos[0].Valores
		r, err := estadistica.Describir(x)
		if err != nil {
			return "", err
		}
		lo, hi, err := estadistica.IntervaloConfianzaMedia(x, 0.95)
		if err != nil {
			return "", err
		}
		return fmt.Sprintf("Descripción e IC 95%% de la media (0 tokens): n=%d, media %s, mediana %s, desv. muestral %s, mín. %s, Q1 %s, Q3 %s, máx. %s; IC 95%% [%s, %s].",
			r.N, chartFmt(r.Media), chartFmt(r.Mediana), chartFmt(r.DesviacionMuestra),
			chartFmt(r.Minimo), chartFmt(r.Q1), chartFmt(r.Q3), chartFmt(r.Maximo),
			chartFmt(lo), chartFmt(hi)), nil
	default: // prueba t
		if strings.Contains(low, "pareada") {
			if len(grupos) < 2 {
				return "", fmt.Errorf("prueba t pareada necesita dos grupos alineados: «prueba t pareada: antes: …; después: …»")
			}
			res, err := estadistica.PruebaTPareada(grupos[0].Valores, grupos[1].Valores)
			if err != nil {
				return "", err
			}
			return fmt.Sprintf("Prueba t pareada %s−%s (0 tokens): diferencia media %s, t(%s)=%s, p bilateral=%s, IC 95%% de la diferencia [%s, %s]; %s.",
				grupos[0].Nombre, grupos[1].Nombre, chartFmt(res.Diferencia), chartFmt(res.GradosLibertad),
				chartFmt(res.Estadistico), fmtP(res.ValorP), chartFmt(res.IntervaloConf95[0]),
				chartFmt(res.IntervaloConf95[1]), veredictoP(res.ValorP)), nil
		}
		if len(grupos) >= 2 {
			iguales := strings.Contains(low, "varianzas iguales") || strings.Contains(low, "student")
			res, err := estadistica.PruebaTDosMuestras(grupos[0].Valores, grupos[1].Valores, iguales)
			if err != nil {
				return "", err
			}
			metodo := "Welch (varianzas no supuestas iguales)"
			if iguales {
				metodo = "Student (varianzas iguales)"
			}
			ma, _ := estadistica.Media(grupos[0].Valores)
			mb, _ := estadistica.Media(grupos[1].Valores)
			return fmt.Sprintf("Prueba t de dos muestras %s (0 tokens): %s media %s (n=%d), %s media %s (n=%d), diferencia %s, t(%s)=%s, p bilateral=%s, IC 95%% [%s, %s]; %s.",
				metodo, grupos[0].Nombre, chartFmt(ma), len(grupos[0].Valores),
				grupos[1].Nombre, chartFmt(mb), len(grupos[1].Valores), chartFmt(res.Diferencia),
				chartFmt(res.GradosLibertad), chartFmt(res.Estadistico), fmtP(res.ValorP),
				chartFmt(res.IntervaloConf95[0]), chartFmt(res.IntervaloConf95[1]), veredictoP(res.ValorP)), nil
		}
		mu := 0.0
		if m := regexp.MustCompile(`(?i)(?:mu|contra|media hipotetica)\s*=?\s*(-?[\d][\d.,]*)`).FindStringSubmatch(consulta); m != nil {
			mu, _ = chartNum(m[1])
		}
		res, err := estadistica.PruebaTUnaMuestra(grupos[0].Valores, mu)
		if err != nil {
			return "", err
		}
		media, _ := estadistica.Media(grupos[0].Valores)
		return fmt.Sprintf("Prueba t de una muestra contra μ₀=%s (0 tokens): n=%d, media %s, t(%s)=%s, p bilateral=%s, IC 95%% de la diferencia [%s, %s]; %s.",
			chartFmt(mu), len(grupos[0].Valores), chartFmt(media), chartFmt(res.GradosLibertad),
			chartFmt(res.Estadistico), fmtP(res.ValorP), chartFmt(res.IntervaloConf95[0]),
			chartFmt(res.IntervaloConf95[1]), veredictoP(res.ValorP)), nil
	}
}

func regresionConsulta(low string, grupos []grupoDatos) (string, error) {
	// y es el grupo llamado y/respuesta o el primero; el resto, predictores.
	yi := 0
	for i, g := range grupos {
		n := normLow(g.Nombre)
		if n == "y" || n == "respuesta" || n == "dependiente" {
			yi = i
		}
	}
	if len(grupos) < 2 {
		return "", fmt.Errorf("regresión necesita y y al menos un predictor: «regresión múltiple: y: …; x1: …; x2: …»")
	}
	y := grupos[yi].Valores
	var preds []grupoDatos
	for i, g := range grupos {
		if i != yi {
			preds = append(preds, g)
		}
	}
	X := make([][]float64, len(y))
	nombres := make([]string, len(preds))
	for j, p := range preds {
		nombres[j] = p.Nombre
		if len(p.Valores) != len(y) {
			return "", fmt.Errorf("predictor %q con %d valores y y con %d: deben alinearse", p.Nombre, len(p.Valores), len(y))
		}
	}
	for i := range y {
		X[i] = make([]float64, len(preds))
		for j, p := range preds {
			X[i][j] = p.Valores[i]
		}
	}
	res, err := estadistica.RegresionLinealMultipleConOpciones(X, y, estadistica.OpcionesRegresion{Nombres: nombres})
	if err != nil {
		return "", err
	}
	var b strings.Builder
	fmt.Fprintf(&b, "Regresión lineal %s (0 tokens): n=%d, R²=%s, R² ajustado=%s, sigma=%s",
		map[bool]string{true: "múltiple", false: "simple"}[len(preds) > 1],
		res.N, chartFmt(res.R2), chartFmt(res.R2Ajustado), chartFmt(res.Sigma))
	if !math.IsNaN(res.F) {
		fmt.Fprintf(&b, ", F=%s, p(F)=%s", chartFmt(res.F), fmtP(res.ValorPF))
	}
	b.WriteString(".\n")
	for i, nombre := range res.Nombres {
		fmt.Fprintf(&b, "- %s: coef. %s (EE %s, t=%s, p=%s, IC 95%% [%s, %s])\n",
			nombre, chartFmt(res.Coeficientes[i]), chartFmt(res.ErroresEstandar[i]),
			chartFmt(res.EstadisticosT[i]), fmtP(res.ValoresP[i]),
			chartFmt(res.IntervalosConfianza[i][0]), chartFmt(res.IntervalosConfianza[i][1]))
	}
	b.WriteString("Correlación no es causalidad: el modelo describe asociación en estos datos.")
	return b.String(), nil
}

// --- serie_tiempo ---

var serieParRe = regexp.MustCompile(`(\d{4}-\d{2}-\d{2})\s*[=,;\t ]\s*(-?[\d][\d.,]*)`)

func serieTiempo(consulta string) (string, error) {
	low := normLow(consulta)
	var pts []series.Point
	for _, m := range serieParRe.FindAllStringSubmatch(consulta, -1) {
		t, err := time.Parse("2006-01-02", m[1])
		if err != nil {
			continue
		}
		if v, ok := chartNum(m[2]); ok {
			pts = append(pts, series.Point{Time: t, Value: v})
		}
		if len(pts) > cienciaMaxValores {
			return "", fmt.Errorf("serie con más de %d puntos", cienciaMaxValores)
		}
	}
	if len(pts) < 3 {
		return "", fmt.Errorf("serie_tiempo necesita pares fecha=valor: «serie: 2026-01-01=10 2026-02-01=12 2026-03-01=11 pronostica 3 mensual»")
	}
	s, err := series.New(pts)
	if err != nil {
		return "", err
	}
	freq, freqNombre := series.Monthly, "mensual"
	switch {
	case strings.Contains(low, "semanal"):
		freq, freqNombre = series.Weekly, "semanal"
	case strings.Contains(low, "diario") || strings.Contains(low, "diaria"):
		freq, freqNombre = series.Daily, "diario"
	}
	var b strings.Builder
	fmt.Fprintf(&b, "Serie de tiempo (0 tokens): %d puntos, %s a %s.\n",
		s.Len(), s.Points[0].Time.Format("2006-01-02"), s.Points[s.Len()-1].Time.Format("2006-01-02"))
	if strings.Contains(low, "remuestrea") || strings.Contains(low, "remuestreo") {
		agg, aggNombre := series.AggMean, "media"
		if strings.Contains(low, "suma") {
			agg, aggNombre = series.AggSum, "suma"
		}
		rs, err := s.Resample(freq, agg)
		if err != nil {
			return "", err
		}
		fmt.Fprintf(&b, "Remuestreo %s (%s): %d periodos con datos", freqNombre, aggNombre, rs.Len())
		for i, p := range rs.Points {
			if i >= 24 {
				fmt.Fprintf(&b, " … y %d más", rs.Len()-24)
				break
			}
			fmt.Fprintf(&b, "; %s=%s", p.Time.Format("2006-01-02"), chartFmt(p.Value))
		}
		b.WriteString(".\n")
		s = rs
	}
	tr, err := s.LinearTrend()
	if err == nil {
		fmt.Fprintf(&b, "Tendencia lineal: pendiente %s/día, R²=%s, desviación residual %s.\n",
			chartFmt(tr.SlopePerDay), chartFmt(tr.RSquared), chartFmt(tr.ResidualStdDev))
	}
	if strings.Contains(low, "estacional") {
		kind, nombre := series.ByMonth, "mes"
		if strings.Contains(low, "dia de semana") || strings.Contains(low, "semana") && freq == series.Daily {
			kind, nombre = series.ByWeekday, "día de semana"
		}
		idx, err := s.SeasonalIndices(kind)
		if err != nil {
			return "", err
		}
		keys := make([]int, 0, len(idx))
		for k := range idx {
			keys = append(keys, k)
		}
		sort.Ints(keys)
		parts := make([]string, len(keys))
		for i, k := range keys {
			parts[i] = fmt.Sprintf("%d:%s", k, chartFmt(idx[k]))
		}
		fmt.Fprintf(&b, "Índices estacionales por %s (1 = promedio): %s.\n", nombre, strings.Join(parts, ", "))
	}
	pasos := 3
	if m := regexp.MustCompile(`(?i)pronost\w*\s+(\d+)`).FindStringSubmatch(consulta); m != nil {
		pasos, _ = strconv.Atoi(m[1])
	}
	if pasos < 1 || pasos > cienciaMaxPronostico {
		return "", fmt.Errorf("pronóstico entre 1 y %d pasos", cienciaMaxPronostico)
	}
	fc, err := s.ForecastLinear(pasos, freq, 1.96)
	if err != nil {
		return "", err
	}
	fmt.Fprintf(&b, "Pronóstico lineal %s con intervalo 95%% (supone que la tendencia sigue; no es promesa):", freqNombre)
	for _, f := range fc {
		fmt.Fprintf(&b, "\n- %s: %s [%s, %s]", f.Time.Format("2006-01-02"),
			chartFmt(f.Value), chartFmt(f.Lower), chartFmt(f.Upper))
	}
	return strings.TrimRight(b.String(), "\n"), nil
}

// --- analizar_tabla ---

func (a *Agent) analizarTabla(consulta string) (string, error) {
	low := normLow(consulta)
	tbl, fuente, err := a.tablaDesdeConsulta(consulta)
	if err != nil {
		return "", err
	}
	var b strings.Builder
	fmt.Fprintf(&b, "Tabla %s (0 tokens): %d filas × %d columnas (%s).\n",
		fuente, tbl.NumRows(), tbl.NumCols(), strings.Join(tbl.Headers(), ", "))
	faltantes := tbl.ContarFaltantes()
	partes := make([]string, 0, len(tbl.Columns))
	for _, c := range tbl.Columns {
		partes = append(partes, fmt.Sprintf("%s:%d", c.Name, faltantes[c.Name]))
	}
	fmt.Fprintf(&b, "Faltantes por columna: %s.\n", strings.Join(partes, ", "))
	for i, st := range tbl.DescribirColumnas() {
		if i >= 12 {
			fmt.Fprintf(&b, "… y %d columnas numéricas más (resumen acotado).\n", len(tbl.DescribirColumnas())-12)
			break
		}
		fmt.Fprintf(&b, "- %s: n=%d, faltantes=%d, media %s, mediana %s, desv. %s, mín. %s, Q1 %s, Q3 %s, máx. %s\n",
			st.Column, st.Count, st.Nulls, chartFmt(st.Mean), chartFmt(st.Median),
			chartFmt(st.StdDev), chartFmt(st.Min), chartFmt(st.Q1), chartFmt(st.Q3), chartFmt(st.Max))
	}
	// Transformaciones explícitas: CSV adjunto, original intacto.
	if strings.Contains(low, "rellena") || strings.Contains(low, "rellenar") {
		out := tbl
		for _, c := range tbl.Columns {
			if faltantes[c.Name] == 0 {
				continue
			}
			if next, err := out.RellenarConMedia(c.Name); err == nil {
				out = next
			}
		}
		path, err := a.adjuntarCSV("tabla-rellenada-media.csv", out)
		if err != nil {
			return "", err
		}
		fmt.Fprintf(&b, "Faltantes numéricos rellenados con la media de su columna; CSV adjunto: %s (el original no se tocó).\n", path)
	}
	if strings.Contains(low, "descarta") || strings.Contains(low, "descartar") {
		out, err := tbl.DescartarFaltantes()
		if err != nil {
			return "", err
		}
		path, err := a.adjuntarCSV("tabla-sin-faltantes.csv", out)
		if err != nil {
			return "", err
		}
		fmt.Fprintf(&b, "Filas con faltantes descartadas: quedan %d de %d; CSV adjunto: %s.\n", out.NumRows(), tbl.NumRows(), path)
	}
	return strings.TrimRight(b.String(), "\n"), nil
}

// tablaDesdeConsulta: archivo confinado (csv/tsv/json) o tabla
// inline pegada. Archivo grande: la compuerta de dataAnswer /
// streaming office manda; aquí solo entra lo que datatable acota.
func (a *Agent) tablaDesdeConsulta(consulta string) (*datatable.Table, string, error) {
	if m := dataPathRe.FindStringSubmatch(consulta); m != nil {
		ext := strings.ToLower(filepath.Ext(m[1]))
		if ext == ".csv" || ext == ".tsv" || ext == ".json" {
			path, err := a.resolverLecturaConfinada(m[1])
			if err != nil {
				// Sin manos confinadas, solo rutas que ya existen
				// dentro del cerebro/datos: CheckPath de geo.
				root := a.Cerebro
				if root == "" {
					return nil, "", fmt.Errorf("no leo esa ruta: %v", err)
				}
				path, err = geo.CheckPath(root, m[1])
				if err != nil {
					return nil, "", fmt.Errorf("no leo esa ruta: %v", err)
				}
			}
			info, err := os.Stat(path)
			if err != nil || !info.Mode().IsRegular() {
				return nil, "", fmt.Errorf("archivo no legible: %s", m[1])
			}
			if info.Size() > cienciaMaxArchivo {
				// Grande: streaming office, sin cargar en RAM.
				doc, err := office.Extract(path)
				if err != nil {
					return nil, "", err
				}
				return nil, "", fmt.Errorf("archivo de %d MB: va por streaming office, no por tabla en memoria. %s",
					info.Size()>>20, doc.Info.FichaCompact())
			}
			f, err := os.Open(path)
			if err != nil {
				return nil, "", err
			}
			defer f.Close()
			tbl, err := datatable.Parse(f, strings.TrimPrefix(ext, "."), datatable.ParseOptions{})
			if err != nil {
				return nil, "", err
			}
			return tbl, filepath.Base(path), nil
		}
	}
	// Inline: líneas con separador ; , \t o | (encabezado primero).
	var lineas []string
	for _, l := range strings.Split(consulta, "\n") {
		l = strings.TrimSpace(l)
		if strings.ContainsAny(l, ";,\t|") && !strings.HasSuffix(l, ":") {
			lineas = append(lineas, l)
		}
	}
	if len(lineas) < 2 {
		return nil, "", fmt.Errorf("analizar_tabla necesita una tabla pegada (encabezado y filas separadas por ; , o |) o una ruta .csv/.tsv/.json autorizada")
	}
	if len(lineas) > cienciaMaxValores+1 {
		return nil, "", fmt.Errorf("tabla inline con más de %d filas", cienciaMaxValores)
	}
	sep := ";"
	for _, cand := range []string{";", "\t", "|", ","} {
		if strings.Contains(lineas[0], cand) {
			sep = cand
			break
		}
	}
	formato := "csv"
	if sep == "\t" {
		formato = "tsv"
	}
	texto := strings.Join(lineas, "\n")
	if sep == "|" {
		texto = strings.ReplaceAll(texto, "|", ";")
	}
	tbl, err := datatable.Parse(strings.NewReader(texto), formato, datatable.ParseOptions{})
	if err != nil {
		return nil, "", err
	}
	return tbl, "pegada", nil
}

func (a *Agent) adjuntarArchivo(nombre string, data []byte, caption string) (string, error) {
	dir := os.Getenv("CHASE_OUTPUT_DIR")
	if dir == "" && a.Cerebro != "" {
		dir = filepath.Join(a.Cerebro, "salidas")
	}
	if dir == "" {
		dir = filepath.Join(os.TempDir(), "chase-salidas")
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	// Nunca pisar un adjunto anterior del mismo nombre.
	path := filepath.Join(dir, nombre)
	ext := filepath.Ext(nombre)
	base := strings.TrimSuffix(nombre, ext)
	for i := 2; ; i++ {
		f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
		if err == nil {
			_, werr := f.Write(data)
			cerr := f.Close()
			if werr != nil {
				return "", werr
			}
			if cerr != nil {
				return "", cerr
			}
			break
		}
		if !os.IsExist(err) {
			return "", err
		}
		path = filepath.Join(dir, fmt.Sprintf("%s-%d%s", base, i, ext))
	}
	a.pendingFiles = append(a.pendingFiles, ReplyFile{Path: path, Name: filepath.Base(path), Caption: caption})
	return path, nil
}

func (a *Agent) adjuntarCSV(nombre string, tbl *datatable.Table) (string, error) {
	data, err := tbl.CSV(datatable.ExportOptions{})
	if err != nil {
		return "", err
	}
	return a.adjuntarArchivo(nombre, data, "Tabla procesada en Go a 0 tokens")
}

// --- geo_finca ---

var geoMuestraRe = regexp.MustCompile(`(-?\d{1,2}[.,]\d+)\s*[,;]\s*(-?\d{1,3}[.,]\d+)(?:\s*[,;=]\s*(-?[\d][\d.,]*))?`)

func (a *Agent) geoFinca(consulta string) (string, error) {
	low := normLow(consulta)
	// Archivo GPX/KML confinado: geo con puerta anti-XXE.
	if m := dataPathRe.FindStringSubmatch(consulta); m != nil {
		ext := strings.ToLower(filepath.Ext(m[1]))
		if ext == ".gpx" || ext == ".kml" {
			path, err := a.resolverLecturaConfinada(m[1])
			if err != nil {
				if a.Cerebro == "" {
					return "", fmt.Errorf("no leo esa ruta: %v", err)
				}
				path, err = geo.CheckPath(a.Cerebro, m[1])
				if err != nil {
					return "", fmt.Errorf("no leo esa ruta: %v", err)
				}
			}
			info, err := os.Stat(path)
			if err != nil || !info.Mode().IsRegular() || info.Size() > cienciaMaxArchivo {
				return "", fmt.Errorf("archivo geo no legible o sobre %d MB: %s", cienciaMaxArchivo>>20, m[1])
			}
			f, err := os.Open(path)
			if err != nil {
				return "", err
			}
			defer f.Close()
			var doc geo.Document
			if ext == ".gpx" {
				doc, err = geo.ReadGPX(f)
			} else {
				doc, err = geo.ReadKML(f)
			}
			if err != nil {
				return "", err
			}
			return geoResumenDoc(filepath.Base(path), doc), nil
		}
	}
	// Coordenadas inline: lat,lon[,valor] por punto.
	var pts []geo.Point
	var muestras []geo.Sample
	for _, m := range geoMuestraRe.FindAllStringSubmatch(consulta, -1) {
		lat, ok1 := chartNum(m[1])
		lon, ok2 := chartNum(m[2])
		if !ok1 || !ok2 {
			continue
		}
		p := geo.Point{Lat: lat, Lon: lon}
		if err := p.Validate(); err != nil {
			return "", err
		}
		pts = append(pts, p)
		if m[3] != "" {
			if v, ok := chartNum(m[3]); ok {
				muestras = append(muestras, geo.Sample{Point: p, Value: v})
			}
		}
		if len(pts) > cienciaMaxValores {
			return "", fmt.Errorf("más de %d coordenadas", cienciaMaxValores)
		}
	}
	if strings.Contains(low, "idw") {
		if len(muestras) < 3 {
			return "", fmt.Errorf("mapa IDW necesita muestras lat,lon,valor: «mapa idw: 4,60,-75,70,5,5 4,61,-75,69,6,1 4,59,-75,71,4,8» (lat,lon,valor por muestra, decimales con punto si la coma separa)")
		}
		bounds, err := geo.Bounds(pts)
		if err != nil {
			return "", err
		}
		// Expande un poco para que las muestras no queden en el borde.
		padLat := math.Max((bounds.MaxLat-bounds.MinLat)*0.1, 0.0005)
		padLon := math.Max((bounds.MaxLon-bounds.MinLon)*0.1, 0.0005)
		bounds.MinLat -= padLat
		bounds.MaxLat += padLat
		bounds.MinLon -= padLon
		bounds.MaxLon += padLon
		grid, err := geo.IDWGrid(muestras, geo.GridSpec{Bounds: bounds, NX: 24, NY: 24, Power: 2})
		if err != nil {
			return "", err
		}
		var svg, csv bytes.Buffer
		if err := geo.WriteGridSVG(&svg, grid, "Mapa IDW de suelos", 800); err != nil {
			return "", err
		}
		if err := geo.WriteGridCSV(&csv, grid); err != nil {
			return "", err
		}
		pSVG, err := a.adjuntarArchivo("mapa-idw.svg", svg.Bytes(), "Mapa IDW (interpolación de suelos)")
		if err != nil {
			return "", err
		}
		pCSV, err := a.adjuntarArchivo("mapa-idw.csv", csv.Bytes(), "Grilla IDW lat,lon,valor")
		if err != nil {
			return "", err
		}
		return fmt.Sprintf("Mapa IDW de suelos (0 tokens): %d muestras, grilla 24×24, rango interpolado [%s, %s]. Adjuntos: %s y %s. IDW interpola cercanía, no mide: entre muestras lejanas es estimación.",
			len(muestras), chartFmt(grid.Min), chartFmt(grid.Max), pSVG, pCSV), nil
	}
	if len(pts) < 3 {
		return "", fmt.Errorf("geo_finca necesita un lote (≥3 coordenadas lat,lon), un .gpx/.kml autorizado o muestras para IDW")
	}
	poly := geo.Polygon{Name: "lote", Ring: pts}
	sum, err := geo.Summarize(poly)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("Lote medido en Go (0 tokens): %d vértices, área esférica %s ha (%s m²), perímetro %s m, centroide %s,%s. Área sobre esfera WGS84; no reemplaza levantamiento topográfico.",
		sum.Vertices, chartFmt(sum.AreaSphericalHa), chartFmt(sum.AreaSphericalHa*10000),
		chartFmt(sum.PerimeterM), chartFmt(sum.Centroid.Lat), chartFmt(sum.Centroid.Lon)), nil
}

func geoResumenDoc(nombre string, doc geo.Document) string {
	var b strings.Builder
	fmt.Fprintf(&b, "%s medido en Go (0 tokens, puerta anti-XXE): %d waypoints, %d tracks, %d polígonos.\n",
		nombre, len(doc.Waypoints), len(doc.Tracks), len(doc.Polygons))
	for i, tr := range doc.Tracks {
		if i >= 10 {
			fmt.Fprintf(&b, "… y %d tracks más.\n", len(doc.Tracks)-10)
			break
		}
		d, _ := geo.TrackDistanceM(tr)
		fmt.Fprintf(&b, "- Track %s: %d puntos en %d segmento(s), distancia %s m, desnivel positivo con histéresis %s m.\n",
			tr.Name, len(tr.Points), maxInt(len(tr.Segments), 1), chartFmt(d), chartFmt(geo.TrackElevationGainM(tr, 3)))
	}
	for i, poly := range doc.Polygons {
		if i >= 10 {
			fmt.Fprintf(&b, "… y %d polígonos más.\n", len(doc.Polygons)-10)
			break
		}
		sum, err := geo.Summarize(poly)
		if err != nil {
			fmt.Fprintf(&b, "- Polígono %s: %s\n", poly.Name, shortErr(err))
			continue
		}
		fmt.Fprintf(&b, "- Lote %s: área %s ha, perímetro %s m, centroide %s,%s.\n",
			poly.Name, chartFmt(sum.AreaSphericalHa), chartFmt(sum.PerimeterM),
			chartFmt(sum.Centroid.Lat), chartFmt(sum.Centroid.Lon))
	}
	return strings.TrimRight(b.String(), "\n")
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}

// --- graficar_datos ---

func (a *Agent) graficarDatos(consulta string) (string, error) {
	low := normLow(consulta)
	grupos := parseGrupos(consulta)
	if len(grupos) == 0 {
		return "", fmt.Errorf("graficar_datos necesita grupos: «gráfico de caja: A: 10 12 11; B: 14 15 13», «barras agrupadas: Ene: 10 14; Feb: 12 16» o «gráfico png de barras: Café: 120; Plátano: 80»")
	}
	op := graficos.Opciones{Titulo: "Gráfico de datos", Ancho: 800, Alto: 500, Leyenda: len(grupos) > 1}
	quierePNG := strings.Contains(low, "png")
	switch {
	case strings.Contains(low, "caja") || strings.Contains(low, "boxplot"):
		gs := make([]graficos.Grupo, len(grupos))
		for i, g := range grupos {
			gs[i] = graficos.Grupo{Nombre: g.Nombre, Valores: g.Valores}
		}
		op.Titulo = "Diagrama de caja"
		svg, err := graficos.CajaSVG(gs, op)
		if err != nil {
			return "", err
		}
		path, err := a.adjuntarArchivo("grafico-caja.svg", svg, op.Titulo)
		if err != nil {
			return "", err
		}
		var resumen []string
		for _, g := range grupos {
			if r, err := graficos.ResumenCaja(g.Valores); err == nil {
				resumen = append(resumen, fmt.Sprintf("%s mediana %s, Q1 %s, Q3 %s, atípicos %d",
					g.Nombre, chartFmt(r.Mediana), chartFmt(r.Q1), chartFmt(r.Q3), len(r.Atipicos)))
			}
		}
		return fmt.Sprintf("Diagrama de caja hecho en Go (0 tokens), SVG adjunto: %s. %s.", path, strings.Join(resumen, "; ")), nil
	case strings.Contains(low, "agrupadas") || (len(grupos) > 1 && len(grupos[0].Valores) > 1 && !strings.Contains(low, "torta")):
		// Barras agrupadas: cada grupo es una categoría y sus
		// valores son las series (o al revés si las series vienen
		// etiquetadas con igual largo: se declara la lectura).
		nSeries := len(grupos[0].Valores)
		etiquetas := make([]string, len(grupos))
		series := make([]graficos.Serie, nSeries)
		for j := range series {
			series[j].Nombre = fmt.Sprintf("serie %d", j+1)
		}
		for i, g := range grupos {
			if len(g.Valores) != nSeries {
				return "", fmt.Errorf("barras agrupadas: cada categoría necesita %d valores y %q trae %d", nSeries, g.Nombre, len(g.Valores))
			}
			etiquetas[i] = g.Nombre
			for j, v := range g.Valores {
				series[j].Valores = append(series[j].Valores, v)
			}
		}
		op.Titulo = "Barras agrupadas"
		if quierePNG {
			png, err := graficos.BarrasPNG(etiquetas, series, op)
			if err != nil {
				return "", err
			}
			path, err := a.adjuntarArchivo("barras-agrupadas.png", png, op.Titulo)
			if err != nil {
				return "", err
			}
			return fmt.Sprintf("Barras agrupadas en PNG hechas en Go (0 tokens), adjunto: %s (%d categorías × %d series).", path, len(etiquetas), nSeries), nil
		}
		svg, err := graficos.BarrasSVG(etiquetas, series, op)
		if err != nil {
			return "", err
		}
		path, err := a.adjuntarArchivo("barras-agrupadas.svg", svg, op.Titulo)
		if err != nil {
			return "", err
		}
		return fmt.Sprintf("Barras agrupadas hechas en Go (0 tokens), SVG adjunto: %s (%d categorías × %d series).", path, len(etiquetas), nSeries), nil
	default:
		// Un valor por grupo: barras simples o torta, PNG o SVG.
		etiquetas := make([]string, len(grupos))
		valores := make([]float64, len(grupos))
		for i, g := range grupos {
			etiquetas[i] = g.Nombre
			if len(g.Valores) == 1 {
				valores[i] = g.Valores[0]
			} else {
				suma := 0.0
				for _, v := range g.Valores {
					suma += v
				}
				valores[i] = suma / float64(len(g.Valores))
			}
		}
		if strings.Contains(low, "torta") || strings.Contains(low, "pastel") {
			op.Titulo = "Gráfico de torta"
			svg, err := graficos.TortaSVG(etiquetas, valores, op)
			if err != nil {
				return "", err
			}
			path, err := a.adjuntarArchivo("grafico-torta.svg", svg, op.Titulo)
			if err != nil {
				return "", err
			}
			return fmt.Sprintf("Torta hecha en Go (0 tokens), SVG adjunto: %s.", path), nil
		}
		op.Titulo = "Gráfico de barras"
		if quierePNG {
			png, err := graficos.BarrasPNG(etiquetas, []graficos.Serie{{Nombre: "valor", Valores: valores}}, op)
			if err != nil {
				return "", err
			}
			path, err := a.adjuntarArchivo("grafico-barras.png", png, op.Titulo)
			if err != nil {
				return "", err
			}
			return fmt.Sprintf("Gráfico de barras en PNG hecho en Go (0 tokens), adjunto: %s.", path), nil
		}
		svg, err := graficos.BarrasSVG(etiquetas, []graficos.Serie{{Nombre: "valor", Valores: valores}}, op)
		if err != nil {
			return "", err
		}
		path, err := a.adjuntarArchivo("grafico-barras.svg", svg, op.Titulo)
		if err != nil {
			return "", err
		}
		return fmt.Sprintf("Gráfico de barras hecho en Go (0 tokens), SVG adjunto: %s.", path), nil
	}
}
