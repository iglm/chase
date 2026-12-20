package agent

// Gráficos estadísticos locales (0 tokens): la biblioteca
// internal/graficos (barras agrupadas, líneas, histograma, torta,
// dispersión con regresión, caja y PNG; chartsvg se retiró en la
// 0.28 y su torta migró a graficos.TortaSVG) cableada al chat en
// lenguaje natural. El SVG se
// guarda en <cerebro>/graficos/ y la respuesta trae el resumen
// estadístico y una vista ASCII, para que sirva también en
// terminal/Telegram sin abrir el archivo. Nada sale del equipo.

import (
	"fmt"
	"math"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/iglm/chase/internal/graficos"
)

var (
	chartPairRe  = regexp.MustCompile(`([^,;:=()]+?)\s*=\s*(-?[\d][\d.,]*)`)
	chartPointRe = regexp.MustCompile(`\(\s*(-?[\d][\d.,]*)\s*[,;]\s*(-?[\d][\d.,]*)\s*\)`)
	chartBinsRe  = regexp.MustCompile(`(?i)\bbins?\s*=\s*(\d+)`)
	chartCSVRe   = regexp.MustCompile(`(?i)([^\s"']+\.csv)\b`)
)

const chartHelp = "📊 Sí: gráficos estadísticos locales a 0 tokens (Go, sin internet ni modelo). " +
	"Guardo el SVG en la carpeta graficos de mi cerebro y te muestro el resumen aquí mismo.\n" +
	"- Barras: «grafica de barras: Café=120, Plátano=80, Maíz=45»\n" +
	"- Líneas: «grafica de líneas: ene=10, feb=14, mar=12» (o solo números)\n" +
	"- Histograma: «histograma: 1, 2, 2, 3, 4, 5, 6, 9» (opcional bins=5)\n" +
	"- Torta: «grafica de torta: Café=60, Plátano=40» (con porcentajes)\n" +
	"- Dispersión: «grafica de dispersión: (1,2) (2,4) (3,6)» (con línea de tendencia y correlación)\n" +
	"- Caja y bigotes: «gráfico de caja: A: 10 12 11; B: 14 15 13»\n" +
	"- PNG: «gráfico png de barras: Café=120, Plátano=80» (adjunto)\n" +
	"- Desde archivo: «grafica de barras desde /ruta/datos.csv» (primera columna etiqueta, segunda valor)\n" +
	"Números colombianos bienvenidos: 1.234,5. Mapas de calor de suelos: «mapa idw» con muestras lat,lon,valor."

func (a *Agent) chartAnswer(msg string) (Reply, bool) {
	low := normLow(msg)
	kind := ""
	switch {
	case strings.Contains(low, "caja") || strings.Contains(low, "boxplot"):
		// La caja con grupos la despacha cienciaDatosAnswer; aquí
		// solo se declara para no caer en barras por defecto.
		return Reply{}, false
	case strings.Contains(low, "histograma"):
		kind = "histograma"
	case strings.Contains(low, "dispersion") || strings.Contains(low, "scatter"):
		kind = "dispersion"
	case strings.Contains(low, "torta") || strings.Contains(low, "pastel") || strings.Contains(low, "circular"):
		kind = "torta"
	case strings.Contains(low, "barras"):
		kind = "barras"
	case strings.Contains(low, "lineas") || strings.Contains(low, "linea"):
		kind = "lineas"
	case strings.Contains(low, "grafico") || strings.Contains(low, "grafica") || strings.Contains(low, "graficos") || strings.Contains(low, "graficar"):
		kind = "barras" // default legible; el usuario puede pedir otro tipo
	default:
		return Reply{}, false
	}
	// No secuestrar conversación general que solo menciona un gráfico:
	// exige verbo de hacer, pregunta de capacidad, datos o archivo.
	asks := strings.Contains(low, "sabe") || strings.Contains(low, "puedes") ||
		strings.Contains(low, "puede") || strings.Contains(low, "que graficos")
	makes := strings.Contains(low, "grafica") || strings.Contains(low, "haz") ||
		strings.Contains(low, "dibuja") || strings.Contains(low, "crea") ||
		strings.Contains(low, "genera") || strings.HasPrefix(low, "histograma") ||
		chartPairRe.MatchString(msg) || chartPointRe.MatchString(msg) || chartCSVRe.MatchString(msg)
	if !asks && !makes {
		return Reply{}, false
	}
	if asks && !chartPairRe.MatchString(msg) && !chartPointRe.MatchString(msg) && !chartCSVRe.MatchString(msg) {
		return det(chartHelp, "chart")
	}

	// Datos: CSV local, parejas etiqueta=valor, puntos (x,y) o números sueltos.
	var labels []string
	var values []float64
	var points []graficos.Punto
	if m := chartCSVRe.FindStringSubmatch(msg); m != nil && kind != "dispersion" && kind != "histograma" {
		l, v, err := chartFromCSV(m[1])
		if err != nil {
			return det("📊 No pude graficar desde "+m[1]+": "+shortErr(err), "chart")
		}
		labels, values = l, v
	} else if kind == "dispersion" {
		for _, m := range chartPointRe.FindAllStringSubmatch(msg, -1) {
			x, ok1 := chartNum(m[1])
			y, ok2 := chartNum(m[2])
			if ok1 && ok2 {
				points = append(points, graficos.Punto{X: x, Y: y})
			}
		}
	} else if pairs := chartPairRe.FindAllStringSubmatch(msg, -1); len(pairs) > 0 && kind != "histograma" {
		for _, p := range pairs {
			label := cleanChartLabel(p[1])
			if label == "" || strings.EqualFold(label, "bins") {
				continue
			}
			if v, ok := chartNum(p[2]); ok {
				labels = append(labels, label)
				values = append(values, v)
			}
		}
	} else {
		values = chartNumbers(msg)
		labels = make([]string, len(values))
		for i := range labels {
			labels[i] = strconv.Itoa(i + 1)
		}
	}
	if len(values) == 0 && len(points) == 0 {
		return det(chartHelp, "chart")
	}

	title := "Gráfico de " + kind
	opts := graficos.Opciones{Titulo: title, Ancho: 800, Alto: 500}
	var svgBytes []byte
	var err error
	var extra strings.Builder
	serieXY := func(nombre string, pts []graficos.Punto) []graficos.SerieXY {
		return []graficos.SerieXY{{Nombre: nombre, Puntos: pts}}
	}
	switch kind {
	case "barras":
		svgBytes, err = graficos.BarrasSVG(labels, []graficos.Serie{{Nombre: "valor", Valores: values}}, opts)
	case "lineas":
		pts := make([]graficos.Punto, len(values))
		for i, v := range values {
			pts[i] = graficos.Punto{X: float64(i + 1), Y: v}
		}
		svgBytes, err = graficos.LineasSVG(serieXY("valor", pts), opts)
	case "torta":
		svgBytes, err = graficos.TortaSVG(labels, values, opts)
	case "histograma":
		bins := 0
		if m := chartBinsRe.FindStringSubmatch(msg); m != nil {
			bins, _ = strconv.Atoi(m[1])
		}
		svgBytes, err = graficos.HistogramaSVG(values, bins, opts)
		if err == nil {
			if bordes, conteos, berr := graficos.BinsHistograma(values, bins); berr == nil {
				for i, c := range conteos {
					fmt.Fprintf(&extra, "- %s–%s: %d\n", chartFmt(bordes[i]), chartFmt(bordes[i+1]), c)
				}
			}
		}
	case "dispersion":
		svgBytes, err = graficos.DispersionSVG(serieXY("puntos", points), true, opts)
		if err == nil {
			if slope, intercept, r2, rerr := graficos.RegresionLineal(points); rerr == nil {
				r := math.Sqrt(math.Max(r2, 0))
				if slope < 0 {
					r = -r
				}
				fmt.Fprintf(&extra, "Tendencia (mínimos cuadrados, 0 tokens): y = %s·x + %s · correlación r = %s. Correlación no es causalidad: dos cosas pueden subir juntas sin que una cause la otra.\n",
					chartFmt(slope), chartFmt(intercept), chartFmt(r))
			}
			for _, p := range points {
				values = append(values, p.Y)
			}
		}
	}
	svg := string(svgBytes)
	path, serr := a.saveChartSVG(kind, svg)

	var b strings.Builder
	fmt.Fprintf(&b, "📊 Gráfico de %s hecho localmente a 0 tokens.\n", kind)
	if serr == nil {
		fmt.Fprintf(&b, "Archivo SVG: %s\n", path)
	} else {
		fmt.Fprintf(&b, "No pude guardar el SVG (%s); el resumen va aquí.\n", shortErr(serr))
	}
	if kind == "barras" || kind == "torta" {
		b.WriteString(chartASCII(labels, values))
	}
	b.WriteString(extra.String())
	b.WriteString(chartStats(values))
	return det(b.String(), "chart")
}

func (a *Agent) saveChartSVG(kind, svg string) (string, error) {
	dir := a.Cerebro
	if dir == "" {
		dir = "."
	}
	dir = filepath.Join(dir, "graficos")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	name := "grafico-" + kind + "-" + time.Now().Format("20060102-150405") + ".svg"
	path := filepath.Join(dir, name)
	// Nunca pisar un gráfico anterior del mismo segundo.
	for i := 2; ; i++ {
		f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
		if err == nil {
			_, werr := f.WriteString(svg)
			cerr := f.Close()
			if werr != nil {
				return "", werr
			}
			return path, cerr
		}
		if !os.IsExist(err) {
			return "", err
		}
		path = filepath.Join(dir, fmt.Sprintf("grafico-%s-%s-%d.svg", kind, time.Now().Format("20060102-150405"), i))
	}
}

// chartNum parses Colombian numbers: 1.234,5 / 120,5 / 120.5 / 120.
func chartNum(s string) (float64, bool) {
	s = strings.Trim(strings.TrimSpace(s), ".,;")
	if s == "" {
		return 0, false
	}
	if strings.Contains(s, ".") && strings.Contains(s, ",") {
		s = strings.ReplaceAll(s, ".", "")
		s = strings.Replace(s, ",", ".", 1)
	} else if strings.Contains(s, ",") {
		s = strings.Replace(s, ",", ".", 1)
	}
	v, err := strconv.ParseFloat(s, 64)
	return v, err == nil && !math.IsNaN(v) && !math.IsInf(v, 0)
}

func cleanChartLabel(s string) string {
	s = strings.TrimSpace(s)
	// Quita el preámbulo: "grafica de barras: Café" -> "Café".
	if i := strings.LastIndex(s, ":"); i >= 0 {
		s = strings.TrimSpace(s[i+1:])
	}
	for _, pre := range []string{"grafica de barras", "grafico de barras", "grafica de lineas", "grafica de líneas",
		"grafica de torta", "grafico de torta", "grafica", "grafico", "gráfica", "gráfico", "haz", "dibuja", "crea", "genera", "de", "y"} {
		if strings.HasPrefix(normLow(s), pre+" ") {
			s = strings.TrimSpace(s[len(pre):])
		}
	}
	return strings.Trim(s, " \t\"'¿?¡!")
}

// chartNumbers extracts a plain number list after the trigger words.
// Semicolons/spaces separate decimals with comma; commas separate integers.
func chartNumbers(msg string) []float64 {
	rest := msg
	if i := strings.Index(rest, ":"); i >= 0 {
		rest = rest[i+1:]
	}
	rest = chartBinsRe.ReplaceAllString(rest, " ")
	var fields []string
	if strings.Contains(rest, ";") {
		fields = strings.FieldsFunc(rest, func(r rune) bool { return r == ';' || r == '\n' })
	} else {
		fields = strings.FieldsFunc(rest, func(r rune) bool { return r == ',' || r == ' ' || r == '\n' || r == '\t' })
	}
	var out []float64
	for _, f := range fields {
		if v, ok := chartNum(f); ok {
			out = append(out, v)
		}
	}
	return out
}

func chartFromCSV(path string) ([]string, []float64, error) {
	info, err := os.Stat(path)
	if err != nil {
		return nil, nil, err
	}
	if info.Size() > 5<<20 {
		return nil, nil, fmt.Errorf("archivo de %d bytes, máximo 5 MB para graficar", info.Size())
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, nil, err
	}
	var labels []string
	var values []float64
	for _, line := range strings.Split(string(raw), "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		sep := ","
		if strings.Contains(line, ";") {
			sep = ";"
		}
		parts := strings.Split(line, sep)
		if len(parts) < 2 {
			continue
		}
		v, ok := chartNum(parts[1])
		if !ok {
			continue // encabezado o fila no numérica: se salta, no se inventa
		}
		labels = append(labels, strings.Trim(parts[0], " \t\"'"))
		values = append(values, v)
		if len(values) > graficos.MaxBarras {
			return nil, nil, fmt.Errorf("más de %d filas", graficos.MaxBarras)
		}
	}
	if len(values) == 0 {
		return nil, nil, fmt.Errorf("ninguna fila etiqueta,valor numérico en el CSV")
	}
	return labels, values, nil
}

func chartASCII(labels []string, values []float64) string {
	max := 0.0
	for _, v := range values {
		max = math.Max(max, math.Abs(v))
	}
	if max == 0 {
		return ""
	}
	var b strings.Builder
	for i, v := range values {
		if i >= 30 {
			fmt.Fprintf(&b, "… y %d más en el SVG.\n", len(values)-30)
			break
		}
		n := int(math.Round(math.Abs(v) / max * 30))
		fmt.Fprintf(&b, "%s %s %s\n", labels[i], strings.Repeat("█", n), chartFmt(v))
	}
	return b.String()
}

func chartStats(values []float64) string {
	if len(values) == 0 {
		return ""
	}
	sorted := append([]float64(nil), values...)
	sort.Float64s(sorted)
	sum := 0.0
	for _, v := range values {
		sum += v
	}
	mean := sum / float64(len(values))
	median := sorted[len(sorted)/2]
	if len(sorted)%2 == 0 {
		median = (sorted[len(sorted)/2-1] + median) / 2
	}
	var sq float64
	for _, v := range values {
		sq += (v - mean) * (v - mean)
	}
	sd := math.Sqrt(sq / float64(len(values)))
	return fmt.Sprintf("Resumen (0 tokens): n=%d · suma %s · promedio %s · mediana %s · mínimo %s · máximo %s · desviación estándar %s.\n",
		len(values), chartFmt(sum), chartFmt(mean), chartFmt(median),
		chartFmt(sorted[0]), chartFmt(sorted[len(sorted)-1]), chartFmt(sd))
}

func chartFmt(v float64) string {
	s := strconv.FormatFloat(math.Round(v*10000)/10000, 'f', -1, 64)
	return strings.Replace(s, ".", ",", 1)
}
