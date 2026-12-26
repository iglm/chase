package tools

import (
	"fmt"
	"math"
	"strconv"
	"strings"

	"github.com/iglm/chase/internal/biz"
	"github.com/iglm/chase/internal/estadistica"
	"github.com/iglm/chase/internal/graficos"
	"github.com/iglm/chase/internal/trading"
)

// WiredSuiteCatalog exposes 6 deterministic 0-token tools backed directly
// by Chase's reusable pure-Go packages (graficos, estadistica, trading, biz).
func WiredSuiteCatalog() []Tool {
	return []Tool{
		{
			Name:        "velas-svg",
			Aliases:     []string{"candlestick-svg", "ohlc-svg"},
			Description: "Renderiza un gráfico de velas OHLC (+ volumen opcional) en SVG usando internal/graficos, con paleta daltónico-segura y tooltip <title> por vela, a 0 tokens.",
			Examples:    []string{"velas-svg: titulo=BTC Paper | D1:100,108,98,106,1200; D2:106,110,101,103,950"},
		},
		{
			Name:        "heatmap-svg",
			Aliases:     []string{"mapa-calor-svg", "matriz-calor"},
			Description: "Renderiza un mapa de calor SVG secuencial o divergente (correlaciones -1..1, cohortes BI) usando internal/graficos, con leyenda y tooltips <title>, a 0 tokens.",
			Examples:    []string{"heatmap-svg: titulo=Correlación | filas=A,B | cols=A,B | 1,0.8; 0.8,1"},
		},
		{
			Name:        "prueba-ab",
			Aliases:     []string{"ab-test", "tamano-muestra-ab"},
			Description: "Prueba z bilateral de dos proporciones (conversión A/B) con p-valor e IC 95 %, o cálculo de tamaño de muestra por variante (base, mde, alfa, potencia), a 0 tokens.",
			Examples:    []string{"prueba-ab: a=100/1000, b=135/1000"},
		},
		{
			Name:        "kelly-paper",
			Aliases:     []string{"sortino-paper", "riesgo-paper"},
			Description: "Métricas quant paper-only (0 tokens, sin órdenes reales): fracción de Kelly conservadora, Sortino o Calmar.",
			Examples:    []string{"kelly-paper: acierto=0.55, ganancia=2, perdida=1, max=0.25"},
		},
		{
			Name:        "cohortes-csv",
			Aliases:     []string{"retencion-cohortes"},
			Description: "Calcula una matriz mensual de retención por cohortes desde CSV cliente,fecha pegado usando internal/biz, a 0 tokens.",
			Examples:    []string{"cohortes-csv: cliente,fecha\nA,2026-01-05\nA,2026-02-10\nB,2026-01-12"},
		},
		{
			Name:        "outliers-iqr",
			Aliases:     []string{"atipicos-iqr", "winsorizar"},
			Description: "Detecta valores atípicos con IQR o MAD (y opcionalmente winsoriza) usando internal/biz, a 0 tokens.",
			Examples:    []string{"outliers-iqr: 10, 11, 10, 12, 95, 11"},
		},
	}
}

var wiredSuitePrefixes = []struct {
	name     string
	prefixes []string
}{
	{"velas-svg", []string{"velas-svg:", "candlestick-svg:", "ohlc-svg:"}},
	{"heatmap-svg", []string{"heatmap-svg:", "mapa-calor-svg:", "matriz-calor:"}},
	{"prueba-ab", []string{"prueba-ab:", "ab-test:", "tamano-muestra-ab:"}},
	{"kelly-paper", []string{"kelly-paper:", "sortino-paper:", "riesgo-paper:"}},
	{"cohortes-csv", []string{"cohortes-csv:", "retencion-cohortes:"}},
	{"outliers-iqr", []string{"outliers-iqr:", "atipicos-iqr:", "winsorizar:"}},
}

func tryWiredSuite(payload, folded string) (string, bool) {
	for _, entry := range wiredSuitePrefixes {
		for _, p := range entry.prefixes {
			if strings.HasPrefix(folded, p) {
				body := strings.TrimSpace(payloadAfterPrefix(payload, p))
				if body == "" {
					return fmt.Sprintf("Error en `%s`: faltan datos.", entry.name), true
				}
				switch entry.name {
				case "velas-svg":
					return runVelasSVG(body), true
				case "heatmap-svg":
					return runHeatmapSVG(body), true
				case "prueba-ab":
					return runPruebaAB(body), true
				case "kelly-paper":
					return runKellyPaper(body), true
				case "cohortes-csv":
					return runCohortesCSV(body), true
				case "outliers-iqr":
					return runOutliersIQR(body), true
				}
			}
		}
	}
	return "", false
}

func runVelasSVG(body string) string {
	opts := graficos.Opciones{Titulo: "Velas OHLC (paper)"}
	dataPart := body
	if idx := strings.LastIndex(body, "|"); idx >= 0 {
		header := body[:idx]
		dataPart = body[idx+1:]
		for _, sec := range strings.Split(header, "|") {
			s := strings.TrimSpace(sec)
			low := strings.ToLower(s)
			if strings.HasPrefix(low, "titulo=") || strings.HasPrefix(low, "título=") {
				if eq := strings.Index(s, "="); eq >= 0 {
					opts.Titulo = strings.TrimSpace(s[eq+1:])
				}
			}
		}
	}

	var velas []graficos.Vela
	for i, raw := range strings.Split(dataPart, ";") {
		it := strings.TrimSpace(raw)
		if it == "" {
			continue
		}
		label := fmt.Sprintf("V%d", i+1)
		numsStr := it
		if col := strings.Index(it, ":"); col >= 0 {
			label = strings.TrimSpace(it[:col])
			numsStr = it[col+1:]
		}
		nums := parseSeriesFloats(numsStr)
		if len(nums) < 4 {
			return "Error en `velas-svg`: cada vela requiere O,H,L,C (y volumen opcional). Ej.: «D1:100,108,98,106,1200; D2:106,110,101,103,950»."
		}
		v := graficos.Vela{
			Etiqueta: label,
			Apertura: nums[0],
			Maximo:   nums[1],
			Minimo:   nums[2],
			Cierre:   nums[3],
		}
		if len(nums) >= 5 {
			v.Volumen = nums[4]
		}
		velas = append(velas, v)
	}
	svg, err := graficos.VelasSVG(velas, opts)
	if err != nil {
		return fmt.Sprintf("Error en `velas-svg`: %v", err)
	}
	return svg
}

func runHeatmapSVG(body string) string {
	opts := graficos.Opciones{Titulo: "Mapa de calor"}
	var filas, cols []string
	dataPart := body
	if idx := strings.LastIndex(body, "|"); idx >= 0 {
		header := body[:idx]
		dataPart = body[idx+1:]
		for _, sec := range strings.Split(header, "|") {
			s := strings.TrimSpace(sec)
			low := strings.ToLower(s)
			switch {
			case strings.HasPrefix(low, "titulo=") || strings.HasPrefix(low, "título="):
				if eq := strings.Index(s, "="); eq >= 0 {
					opts.Titulo = strings.TrimSpace(s[eq+1:])
				}
			case strings.HasPrefix(low, "filas="):
				filas = splitTrimmedNonEmpty(s[6:], ",")
			case strings.HasPrefix(low, "cols=") || strings.HasPrefix(low, "columnas="):
				if eq := strings.Index(s, "="); eq >= 0 {
					cols = splitTrimmedNonEmpty(s[eq+1:], ",")
				}
			}
		}
	}

	var matriz [][]float64
	for _, rawRow := range strings.Split(dataPart, ";") {
		r := strings.TrimSpace(rawRow)
		if r == "" {
			continue
		}
		vals := parseSeriesFloats(r)
		if len(vals) == 0 {
			continue
		}
		matriz = append(matriz, vals)
	}
	if len(matriz) == 0 {
		return "Error en `heatmap-svg`: faltan filas numéricas separadas por ';'."
	}
	if len(filas) == 0 {
		for i := range matriz {
			filas = append(filas, fmt.Sprintf("F%d", i+1))
		}
	}
	if len(cols) == 0 {
		for j := range matriz[0] {
			cols = append(cols, fmt.Sprintf("C%d", j+1))
		}
	}
	svg, err := graficos.HeatmapSVG(filas, cols, matriz, opts)
	if err != nil {
		return fmt.Sprintf("Error en `heatmap-svg`: %v", err)
	}
	return svg
}

func splitTrimmedNonEmpty(s, sep string) []string {
	var out []string
	for _, p := range strings.Split(s, sep) {
		if t := strings.TrimSpace(p); t != "" {
			out = append(out, t)
		}
	}
	return out
}

func runPruebaAB(body string) string {
	kv := mKV(body)
	// Mode 1: sample size calculator (base, mde, alfa/alpha, potencia/power)
	if base, okBase := mKVNum(kv, "base"); okBase {
		mde, okMDE := mKVNum(kv, "mde")
		if !okMDE {
			return "Error en `prueba-ab`: falta `mde=` para calcular tamaño de muestra."
		}
		alpha := 0.05
		if v, ok := mKVNum(kv, "alfa"); ok {
			alpha = v
		} else if v, ok := mKVNum(kv, "alpha"); ok {
			alpha = v
		}
		power := 0.80
		if v, ok := mKVNum(kv, "potencia"); ok {
			power = v
		} else if v, ok := mKVNum(kv, "power"); ok {
			power = v
		}
		n, err := estadistica.TamanoMuestraAB(base, mde, alpha, power)
		if err != nil {
			return fmt.Sprintf("Error en `prueba-ab`: %v", err)
		}
		return fmt.Sprintf("Tamaño de muestra A/B (0 tokens): %d por variante (%d total) para base=%.3f, MDE=%.3f, alfa=%.3f, potencia=%.2f.", n, n*2, base, mde, alpha, power)
	}

	// Mode 2: 2-proportion z-test (a=100/1000, b=135/1000)
	convA, nA, okA := parseRatioPair(kv["a"])
	convB, nB, okB := parseRatioPair(kv["b"])
	if !okA || !okB {
		return "Error en `prueba-ab`: usa `a=conv/n, b=conv/n` (ej.: `prueba-ab: a=100/1000, b=135/1000`) o `base=0.10, mde=0.02`."
	}
	res, err := estadistica.PruebaZDosProporciones(convA, nA, convB, nB)
	if err != nil {
		return fmt.Sprintf("Error en `prueba-ab`: %v", err)
	}
	sig := "no significativa (p ≥ 0.05)"
	if res.ValorP < 0.05 {
		sig = "significativa (p < 0.05)"
	}
	return fmt.Sprintf(
		"Prueba z A/B (0 tokens): A=%.2f%% (%d/%d) vs B=%.2f%% (%d/%d) | dif=%.2f pp | z=%.3f | p=%.4g (%s) | IC95%%=[%.2f, %.2f] pp.",
		res.ProporcionA*100, convA, nA,
		res.ProporcionB*100, convB, nB,
		res.Diferencia*100, res.EstadisticoZ, res.ValorP, sig,
		res.IntervaloConf95[0]*100, res.IntervaloConf95[1]*100,
	)
}

func parseRatioPair(raw string) (int, int, bool) {
	parts := strings.Split(strings.TrimSpace(raw), "/")
	if len(parts) != 2 {
		return 0, 0, false
	}
	num, err1 := strconv.Atoi(strings.TrimSpace(parts[0]))
	den, err2 := strconv.Atoi(strings.TrimSpace(parts[1]))
	if err1 != nil || err2 != nil {
		return 0, 0, false
	}
	return num, den, true
}

func runKellyPaper(body string) string {
	kv := mKV(body)
	var lines []string

	if wr, okW := mKVNum(kv, "acierto"); okW {
		avgWin, okWin := mKVNum(kv, "ganancia")
		avgLoss, okLoss := mKVNum(kv, "perdida")
		maxFrac := 0.25
		if v, ok := mKVNum(kv, "max"); ok {
			maxFrac = v
		}
		if okWin && okLoss {
			k, ok := trading.KellyPaper(wr, avgWin, avgLoss, maxFrac)
			if !ok {
				return "Error en `kelly-paper`: parámetros inválidos para Kelly."
			}
			lines = append(lines, fmt.Sprintf("• Kelly PAPER acotado (máx %.0f%%): %.2f%% (medio Kelly: %.2f%%)", maxFrac*100, k*100, k*50))
		}
	}
	if rawRet, ok := kv["retornos"]; ok {
		rets := parseSeriesFloats(strings.ReplaceAll(rawRet, ";", ","))
		if len(rets) >= 2 {
			rf := 0.0
			if v, ok := mKVNum(kv, "rf"); ok {
				rf = v
			}
			lines = append(lines, fmt.Sprintf("• Sortino PAPER (rf=%.4f, n=%d): %.3f", rf, len(rets), trading.SortinoRatio(rets, rf)))
		}
	}
	if annRet, okR := mKVNum(kv, "retorno_anual"); okR {
		if dd, okD := mKVNum(kv, "drawdown"); okD {
			c, ok := trading.CalmarRatio(annRet, dd)
			if !ok {
				return "Error en `kelly-paper`: drawdown debe ser > 0 para Calmar."
			}
			lines = append(lines, fmt.Sprintf("• Calmar PAPER: %.3f", c))
		}
	}
	if len(lines) == 0 {
		return "Error en `kelly-paper`: usa `acierto=0.55, ganancia=2, perdida=1, max=0.25` (o `retorno_anual=0.20, drawdown=0.10`)."
	}
	return "Métricas quant PAPER (0 tokens, solo análisis):\n" + strings.Join(lines, "\n")
}

func runCohortesCSV(body string) string {
	res, skipped, err := biz.CohortRetentionCSV(strings.NewReader(body))
	if err != nil {
		return fmt.Sprintf("Error en `cohortes-csv`: %v", err)
	}
	tbl := res.ToTable()
	var b strings.Builder
	fmt.Fprintf(&b, "Cohortes mensuales (0 tokens · %d filas · omitidas=%d):\n", len(tbl.Rows), skipped)
	b.WriteString(strings.Join(tbl.Headers, " | ") + "\n")
	maxRows := len(tbl.Rows)
	if maxRows > 24 {
		maxRows = 24
	}
	for i := 0; i < maxRows; i++ {
		b.WriteString(strings.Join(tbl.Rows[i], " | ") + "\n")
	}
	return strings.TrimSpace(b.String())
}

func runOutliersIQR(body string) string {
	vals := parseSeriesFloats(body)
	if len(vals) < 4 {
		return "Error en `outliers-iqr`: pasa al menos 4 números separados por comas."
	}
	iqrRes, err := biz.OutliersIQR(vals, 1.5)
	if err != nil {
		return fmt.Sprintf("Error en `outliers-iqr`: %v", err)
	}
	madRes, madErr := biz.OutliersMAD(vals, 3.5)
	var b strings.Builder
	fmt.Fprintf(&b, "Atípicos (n=%d, 0 tokens):\n• IQR (k=1.5): cotas [%.2f, %.2f] | %d atípico(s)", len(vals), iqrRes.Lower, iqrRes.Upper, len(iqrRes.Values))
	if len(iqrRes.Values) > 0 {
		outStr := make([]string, len(iqrRes.Values))
		for i, v := range iqrRes.Values {
			if math.IsNaN(v) || math.IsInf(v, 0) {
				outStr[i] = "?"
			} else {
				outStr[i] = strconv.FormatFloat(v, 'f', -1, 64)
			}
		}
		fmt.Fprintf(&b, " (%s)", strings.Join(outStr, ", "))
	}
	if madErr == nil {
		fmt.Fprintf(&b, "\n• MAD (z=3.5): %d atípico(s)", len(madRes.Values))
	}
	return b.String()
}
