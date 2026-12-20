package tools

// Entrada ciencia-datos del catálogo (0.28): despacho explícito
// «ciencia-datos: …» a la estadística inferencial, series, geo y
// caja de la oleada 1, en texto y a 0 tokens. Solo reclama el
// prefijo explícito con datos completos: la charla sobre
// estadística sigue siendo conversación para el modelo, y las
// herramientas del modelo (analizar_tabla, prueba_estadistica,
// serie_tiempo, geo_finca, graficar_datos) hacen lo mismo con
// adjuntos cuando el modelo las invoca.

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/iglm/chase/internal/estadistica"
	"github.com/iglm/chase/internal/geo"
	"github.com/iglm/chase/internal/graficos"
	"github.com/iglm/chase/internal/series"
)

func tryCienciaDatos(payload, folded string) (string, bool) {
	rest, ok := payloadAfter(payload, folded, "ciencia-datos")
	if !ok {
		rest, ok = payloadAfter(payload, folded, "ciencia de datos")
		if !ok {
			return "", false
		}
	}
	low := fold(rest)
	grupos := cienciaGrupos(rest)
	switch {
	case strings.Contains(low, "chi"):
		if len(grupos) < 2 {
			return "ciencia-datos: chi-cuadrado necesita la tabla por filas: «ciencia-datos: chi-cuadrado: 10 20; 30 40»", true
		}
		tabla := make([][]float64, len(grupos))
		for i, g := range grupos {
			tabla[i] = g.valores
		}
		res, err := estadistica.ChiCuadradoIndependencia(tabla)
		if err != nil {
			return "ciencia-datos: " + err.Error(), true
		}
		return fmt.Sprintf("Chi-cuadrado de independencia (0 tokens): χ²=%g, gl=%d, p=%g, n=%g.", res.Estadistico, res.GradosLibertad, res.ValorP, res.N), true
	case strings.Contains(low, "anova"):
		if len(grupos) < 2 {
			return "ciencia-datos: anova necesita grupos: «ciencia-datos: anova: A: 10 12 11; B: 14 15 13; C: 9 10 11»", true
		}
		gs := make([][]float64, len(grupos))
		for i, g := range grupos {
			gs[i] = g.valores
		}
		res, err := estadistica.ANOVAUnFactor(gs...)
		if err != nil {
			return "ciencia-datos: " + err.Error(), true
		}
		return fmt.Sprintf("ANOVA de un factor (0 tokens): F(%d,%d)=%g, p=%g, η²=%g.", res.GLEntre, res.GLDentro, res.F, res.ValorP, res.EtaCuadrado), true
	case strings.Contains(low, "regresion"):
		if len(grupos) < 2 {
			return "ciencia-datos: regresión necesita y y predictores: «ciencia-datos: regresión múltiple: y: 3 5 7 9; x1: 1 2 3 4»", true
		}
		y := grupos[0].valores
		var nombres []string
		for _, g := range grupos[1:] {
			nombres = append(nombres, g.nombre)
			if len(g.valores) != len(y) {
				return "ciencia-datos: predictores y respuesta deben alinearse en longitud", true
			}
		}
		X := make([][]float64, len(y))
		for i := range y {
			X[i] = make([]float64, len(grupos)-1)
			for j, g := range grupos[1:] {
				X[i][j] = g.valores[i]
			}
		}
		res, err := estadistica.RegresionLinealMultipleConOpciones(X, y, estadistica.OpcionesRegresion{Nombres: nombres})
		if err != nil {
			return "ciencia-datos: " + err.Error(), true
		}
		var b strings.Builder
		fmt.Fprintf(&b, "Regresión lineal (0 tokens): n=%d, R²=%g, R² ajustado=%g, sigma=%g.", res.N, res.R2, res.R2Ajustado, res.Sigma)
		for i, n := range res.Nombres {
			fmt.Fprintf(&b, "\n- %s: coef. %g (p=%g)", n, res.Coeficientes[i], res.ValoresP[i])
		}
		return b.String(), true
	case strings.Contains(low, "serie") || strings.Contains(low, "pronost"):
		return cienciaSerie(rest, low)
	case strings.Contains(low, "caja") || strings.Contains(low, "boxplot"):
		if len(grupos) == 0 {
			return "ciencia-datos: caja necesita grupos: «ciencia-datos: caja: A: 10 12 11; B: 14 15 13»", true
		}
		var partes []string
		for _, g := range grupos {
			r, err := graficos.ResumenCaja(g.valores)
			if err != nil {
				return "ciencia-datos: " + err.Error(), true
			}
			partes = append(partes, fmt.Sprintf("%s mediana %g, Q1 %g, Q3 %g, atípicos %d", g.nombre, r.Mediana, r.Q1, r.Q3, len(r.Atipicos)))
		}
		return "Diagrama de caja, resumen de Tukey (0 tokens): " + strings.Join(partes, "; ") + ". El gráfico adjunto sale con graficar_datos.", true
	case strings.Contains(low, "lote") || strings.Contains(low, "area"):
		return cienciaLote(rest)
	case strings.Contains(low, "intervalo") || strings.Contains(low, "describe"):
		if len(grupos) == 0 {
			return "ciencia-datos: describe necesita valores: «ciencia-datos: describe: 10 12 11 13»", true
		}
		x := grupos[0].valores
		r, err := estadistica.Describir(x)
		if err != nil {
			return "ciencia-datos: " + err.Error(), true
		}
		lo, hi, err := estadistica.IntervaloConfianzaMedia(x, 0.95)
		if err != nil {
			return "ciencia-datos: " + err.Error(), true
		}
		return fmt.Sprintf("Descripción (0 tokens): n=%d, media %g, mediana %g, desv. %g, IC 95%% de la media [%g, %g].", r.N, r.Media, r.Mediana, r.DesviacionMuestra, lo, hi), true
	default: // prueba t
		if len(grupos) >= 2 {
			res, err := estadistica.PruebaTDosMuestras(grupos[0].valores, grupos[1].valores, false)
			if err != nil {
				return "ciencia-datos: " + err.Error(), true
			}
			return fmt.Sprintf("Prueba t de Welch (0 tokens): diferencia %g, t(%g)=%g, p bilateral=%g, IC 95%% [%g, %g].",
				res.Diferencia, res.GradosLibertad, res.Estadistico, res.ValorP, res.IntervaloConf95[0], res.IntervaloConf95[1]), true
		}
		if len(grupos) == 1 {
			res, err := estadistica.PruebaTUnaMuestra(grupos[0].valores, 0)
			if err != nil {
				return "ciencia-datos: " + err.Error(), true
			}
			return fmt.Sprintf("Prueba t de una muestra contra 0 (0 tokens): t(%g)=%g, p bilateral=%g.", res.GradosLibertad, res.Estadistico, res.ValorP), true
		}
		return "ciencia-datos: dime la prueba con datos: «ciencia-datos: prueba t: A: 10 12 11; B: 14 15 13»", true
	}
}

type cienciaGrupo struct {
	nombre  string
	valores []float64
}

var cienciaEtiquetaRe = regexp.MustCompile(`^([\p{L}][\p{L}\d _-]{0,24}?)\s*[:=]\s*(.+)$`)

func cienciaGrupos(rest string) []cienciaGrupo {
	if i := strings.Index(rest, ":"); i >= 0 {
		head := fold(rest[:i])
		if strings.Contains(head, "prueba") || strings.Contains(head, "anova") ||
			strings.Contains(head, "chi") || strings.Contains(head, "intervalo") ||
			strings.Contains(head, "regresion") || strings.Contains(head, "serie") ||
			strings.Contains(head, "caja") || strings.Contains(head, "describe") ||
			strings.Contains(head, "lote") {
			rest = rest[i+1:]
		}
	}
	var grupos []cienciaGrupo
	for _, p := range strings.FieldsFunc(rest, func(r rune) bool { return r == ';' || r == '|' || r == '\n' }) {
		p = strings.TrimSpace(p)
		if p == "" {
			continue
		}
		nombre, cuerpo := "", p
		if m := cienciaEtiquetaRe.FindStringSubmatch(p); m != nil && len(numbersIn(fold(m[2]))) > 0 {
			// Etiqueta solo si el resto son números y espacios.
			if regexp.MustCompile(`^[\d\s.,;+-]+$`).MatchString(m[2]) {
				nombre, cuerpo = strings.TrimSpace(m[1]), m[2]
			}
		}
		nums := cienciaNumeros(cuerpo)
		if len(nums) == 0 {
			continue
		}
		if nombre == "" {
			nombre = fmt.Sprintf("grupo %d", len(grupos)+1)
		}
		grupos = append(grupos, cienciaGrupo{nombre, nums})
	}
	return grupos
}

func cienciaNumeros(s string) []float64 {
	var out []float64
	for _, f := range strings.FieldsFunc(s, func(r rune) bool {
		return r == ' ' || r == '\t' || r == '\n' || r == ';'
	}) {
		// Comas entre enteros separan; coma decimal se respeta.
		partes := []string{f}
		if strings.Count(f, ",") >= 2 {
			partes = strings.Split(f, ",")
		}
		for _, p := range partes {
			if v, ok := parseNumber(strings.Trim(p, "[]()")); ok {
				out = append(out, v)
			}
		}
	}
	return out
}

var cienciaSerieRe = regexp.MustCompile(`(\d{4}-\d{2}-\d{2})\s*[=,;\t ]\s*(-?[\d][\d.,]*)`)

func cienciaSerie(rest, low string) (string, bool) {
	var pts []series.Point
	for _, m := range cienciaSerieRe.FindAllStringSubmatch(rest, -1) {
		t, err := time.Parse("2006-01-02", m[1])
		if err != nil {
			continue
		}
		if v, ok := parseNumber(m[2]); ok {
			pts = append(pts, series.Point{Time: t, Value: v})
		}
	}
	if len(pts) < 3 {
		return "ciencia-datos: serie necesita pares fecha=valor: «ciencia-datos: serie: 2026-01-01=10 2026-02-01=12 2026-03-01=11 pronostica 2 mensual»", true
	}
	s, err := series.New(pts)
	if err != nil {
		return "ciencia-datos: " + err.Error(), true
	}
	freq := series.Monthly
	if strings.Contains(low, "semanal") {
		freq = series.Weekly
	} else if strings.Contains(low, "diario") {
		freq = series.Daily
	}
	pasos := 3
	if m := regexp.MustCompile(`pronost\w*\s+(\d+)`).FindStringSubmatch(low); m != nil {
		pasos, _ = strconv.Atoi(m[1])
	}
	if pasos < 1 || pasos > 60 {
		return "ciencia-datos: pronóstico entre 1 y 60 pasos", true
	}
	fc, err := s.ForecastLinear(pasos, freq, 1.96)
	if err != nil {
		return "ciencia-datos: " + err.Error(), true
	}
	var b strings.Builder
	fmt.Fprintf(&b, "Serie de tiempo (0 tokens): %d puntos. Pronóstico lineal con intervalo 95%%:", s.Len())
	for _, f := range fc {
		fmt.Fprintf(&b, "\n- %s: %g [%g, %g]", f.Time.Format("2006-01-02"), f.Value, f.Lower, f.Upper)
	}
	return b.String(), true
}

var cienciaCoordRe = regexp.MustCompile(`(-?\d{1,2}[.,]\d+)\s*[,;]\s*(-?\d{1,3}[.,]\d+)`)

func cienciaLote(rest string) (string, bool) {
	var pts []geo.Point
	for _, m := range cienciaCoordRe.FindAllStringSubmatch(rest, -1) {
		lat, ok1 := parseNumber(m[1])
		lon, ok2 := parseNumber(m[2])
		if ok1 && ok2 {
			pts = append(pts, geo.Point{Lat: lat, Lon: lon})
		}
	}
	if len(pts) < 3 {
		return "ciencia-datos: lote necesita ≥3 coordenadas lat,lon", true
	}
	sum, err := geo.Summarize(geo.Polygon{Name: "lote", Ring: pts})
	if err != nil {
		return "ciencia-datos: " + err.Error(), true
	}
	return fmt.Sprintf("Lote (0 tokens): área %g ha, perímetro %g m, centroide %g,%g.", sum.AreaSphericalHa, sum.PerimeterM, sum.Centroid.Lat, sum.Centroid.Lon), true
}
