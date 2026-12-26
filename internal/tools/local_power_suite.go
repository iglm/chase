package tools

import (
	"fmt"
	"html"
	"math"
	"sort"
	"strconv"
	"strings"
	"unicode/utf8"
)

// LocalPowerSuiteCatalog declares 5 deterministic 0-token tools covering
// paper-trading technical analysis, paper backtesting, SVG chart
// generation, business analytics (unit economics / funnels), and
// local BM25 RAG chunking + cited retrieval.
func LocalPowerSuiteCatalog() []Tool {
	return []Tool{
		{
			Name:        "indicadores-paper",
			Aliases:     []string{"tecnico-paper", "indicadores-trading"},
			Description: "Análisis técnico local paper (0 tokens, sin órdenes ni dinero real): SMA, EMA, RSI(14), MACD, Bollinger, volatilidad, drawdown máximo y Sharpe simple sobre precios pegados.",
			Examples:    []string{"indicadores-paper: 100, 102, 101, 103, 105, 104, 106, 108, 107, 109, 111, 110, 112, 114, 115"},
		},
		{
			Name:        "backtest-paper",
			Aliases:     []string{"simular-cruce", "backtest-sma"},
			Description: "Backtest determinista paper de cruce SMA rápida/lenta (0 tokens, solo educativo): operaciones, tasa de acierto, retorno acumulado vs buy-and-hold, drawdown máximo y profit factor.",
			Examples:    []string{"backtest-paper: rapida=3, lenta=6 | 100, 99, 98, 100, 103, 106, 108, 105, 102, 104, 107, 110"},
		},
		{
			Name:        "grafico-svg",
			Aliases:     []string{"chart-svg", "generar-grafico"},
			Description: "Genera un gráfico SVG autocontenido (barras o línea) desde datos pegados, a 0 tokens y sin librerías externas. Uso: «grafico-svg: tipo=barras | título=Ventas | Ene=10, Feb=25, Mar=18».",
			Examples:    []string{"grafico-svg: tipo=barras | titulo=Ventas | Ene=10, Feb=25, Mar=18"},
		},
		{
			Name:        "analitica-negocio",
			Aliases:     []string{"unit-economics", "bi-local"},
			Description: "Analítica de negocio / SaaS local (0 tokens): LTV, relación LTV/CAC, payback en meses, margen bruto, burn neto, runway y tasas de conversión de embudo.",
			Examples:    []string{"analitica-negocio: arpu=50, margen=0.8, churn=0.05, cac=300, caja=60000, burn=10000"},
		},
		{
			Name:        "rag-local-bm25",
			Aliases:     []string{"rag-bm25", "buscar-rag-local"},
			Description: "RAG local determinista sin embeddings ni LLM (0 tokens): divide documentos en fragmentos con solape, puntúa con BM25 y devuelve los top-K pasajes citados [1]..[k].",
			Examples:    []string{"rag-local-bm25: k=2 | fertilización café || La fertilización del café requiere análisis de suelo. | El clima frío afecta la cosecha. | El café arábica responde bien al compost."},
		},
	}
}

var localPowerPrefixes = []struct {
	name     string
	prefixes []string
}{
	{"indicadores-paper", []string{"indicadores-paper:", "tecnico-paper:", "indicadores-trading:"}},
	{"backtest-paper", []string{"backtest-paper:", "simular-cruce:", "backtest-sma:"}},
	{"grafico-svg", []string{"grafico-svg:", "chart-svg:", "generar-grafico:"}},
	{"analitica-negocio", []string{"analitica-negocio:", "unit-economics:", "bi-local:"}},
	{"rag-local-bm25", []string{"rag-local-bm25:", "rag-bm25:", "buscar-rag-local:"}},
}

func tryLocalPowerSuite(payload, folded string) (string, bool) {
	for _, entry := range localPowerPrefixes {
		for _, p := range entry.prefixes {
			if strings.HasPrefix(folded, p) {
				body := strings.TrimSpace(payloadAfterPrefix(payload, p))
				if body == "" {
					return fmt.Sprintf("Error en `%s`: faltan datos.", entry.name), true
				}
				switch entry.name {
				case "indicadores-paper":
					return runIndicadoresPaper(body), true
				case "backtest-paper":
					return runBacktestPaper(body), true
				case "grafico-svg":
					return runGraficoSVG(body), true
				case "analitica-negocio":
					return runAnaliticaNegocio(body), true
				case "rag-local-bm25":
					return runRAGLocalBM25(body), true
				}
			}
		}
	}
	return "", false
}

// ---- helpers numéricos ----

func parseSeriesFloats(s string) []float64 {
	clean := strings.ReplaceAll(s, "\n", ",")
	clean = strings.ReplaceAll(clean, ";", ",")
	parts := strings.Split(clean, ",")
	out := make([]float64, 0, len(parts))
	for _, p := range parts {
		tok := strings.TrimSpace(p)
		if tok == "" {
			continue
		}
		if f, err := strconv.ParseFloat(tok, 64); err == nil && !math.IsNaN(f) && !math.IsInf(f, 0) {
			out = append(out, f)
		}
	}
	return out
}

func calcSMA(vals []float64, period int) float64 {
	if period <= 0 || len(vals) < period {
		return math.NaN()
	}
	sum := 0.0
	for i := len(vals) - period; i < len(vals); i++ {
		sum += vals[i]
	}
	return sum / float64(period)
}

func calcEMASeries(vals []float64, period int) []float64 {
	if period <= 0 || len(vals) == 0 {
		return nil
	}
	k := 2.0 / float64(period+1)
	out := make([]float64, len(vals))
	out[0] = vals[0]
	for i := 1; i < len(vals); i++ {
		out[i] = vals[i]*k + out[i-1]*(1-k)
	}
	return out
}

func calcRSI(vals []float64, period int) float64 {
	if period <= 0 || len(vals) <= period {
		return math.NaN()
	}
	gains, losses := 0.0, 0.0
	start := len(vals) - period
	for i := start; i < len(vals); i++ {
		diff := vals[i] - vals[i-1]
		if diff > 0 {
			gains += diff
		} else {
			losses -= diff
		}
	}
	avgGain := gains / float64(period)
	avgLoss := losses / float64(period)
	if avgLoss == 0 {
		if avgGain == 0 {
			return 50
		}
		return 100
	}
	rs := avgGain / avgLoss
	return 100 - (100 / (1 + rs))
}

func calcMaxDrawdown(vals []float64) float64 {
	if len(vals) == 0 {
		return 0
	}
	peak := vals[0]
	maxDD := 0.0
	for _, v := range vals {
		if v > peak {
			peak = v
		}
		if peak > 0 {
			dd := (peak - v) / peak
			if dd > maxDD {
				maxDD = dd
			}
		}
	}
	return maxDD
}

// ---- 1. indicadores-paper ----

func runIndicadoresPaper(body string) string {
	vals := parseSeriesFloats(body)
	if len(vals) < 5 {
		return "Error en `indicadores-paper`: pasa al menos 5 precios numéricos separados por comas."
	}
	last := vals[len(vals)-1]
	first := vals[0]
	retPct := 0.0
	if first != 0 {
		retPct = ((last - first) / first) * 100
	}

	var b strings.Builder
	fmt.Fprintf(&b, "Indicadores técnicos PAPER (n=%d, solo análisis, 0 tokens):\n", len(vals))
	fmt.Fprintf(&b, "• Último: %.4f | Cambio periodo: %.2f%%\n", last, retPct)

	for _, p := range []int{5, 10, 20} {
		if len(vals) >= p {
			ema := calcEMASeries(vals, p)
			fmt.Fprintf(&b, "• SMA(%d): %.4f | EMA(%d): %.4f\n", p, calcSMA(vals, p), p, ema[len(ema)-1])
		}
	}
	rsiPeriod := 14
	if len(vals) <= rsiPeriod {
		rsiPeriod = len(vals) - 1
	}
	rsi := calcRSI(vals, rsiPeriod)
	rsiLabel := "neutral"
	switch {
	case rsi >= 70:
		rsiLabel = "sobrecompra"
	case rsi <= 30:
		rsiLabel = "sobreventa"
	}
	fmt.Fprintf(&b, "• RSI(%d): %.2f (%s)\n", rsiPeriod, rsi, rsiLabel)

	ema12 := calcEMASeries(vals, 12)
	ema26 := calcEMASeries(vals, 26)
	macd := make([]float64, len(vals))
	for i := range vals {
		macd[i] = ema12[i] - ema26[i]
	}
	sig := calcEMASeries(macd, 9)
	macdLast := macd[len(macd)-1]
	sigLast := sig[len(sig)-1]
	fmt.Fprintf(&b, "• MACD(12,26,9): %.4f | Señal: %.4f | Hist: %.4f\n", macdLast, sigLast, macdLast-sigLast)

	if len(vals) >= 10 {
		win := 20
		if len(vals) < win {
			win = len(vals)
		}
		sma := calcSMA(vals, win)
		sumSq := 0.0
		for i := len(vals) - win; i < len(vals); i++ {
			d := vals[i] - sma
			sumSq += d * d
		}
		sd := math.Sqrt(sumSq / float64(win))
		fmt.Fprintf(&b, "• Bollinger(%d,2): sup=%.4f | media=%.4f | inf=%.4f\n", win, sma+2*sd, sma, sma-2*sd)
	}

	rets := make([]float64, 0, len(vals)-1)
	for i := 1; i < len(vals); i++ {
		if vals[i-1] != 0 {
			rets = append(rets, (vals[i]-vals[i-1])/vals[i-1])
		}
	}
	if len(rets) >= 2 {
		mean := 0.0
		for _, r := range rets {
			mean += r
		}
		mean /= float64(len(rets))
		v := 0.0
		for _, r := range rets {
			d := r - mean
			v += d * d
		}
		std := math.Sqrt(v / float64(len(rets)-1))
		sharpe := 0.0
		if std > 0 {
			sharpe = (mean / std) * math.Sqrt(252)
		}
		fmt.Fprintf(&b, "• Volatilidad (por barra): %.2f%% | Drawdown máx.: %.2f%% | Sharpe anualizado aprox.: %.2f\n", std*100, calcMaxDrawdown(vals)*100, sharpe)
	}
	b.WriteString("Nota: cálculo determinista educativo/paper; no es asesoría financiera ni ejecuta órdenes.")
	return strings.TrimSpace(b.String())
}

// ---- 2. backtest-paper ----

func runBacktestPaper(body string) string {
	fast, slow := 3, 6
	seriesRaw := body
	if idx := strings.Index(body, "|"); idx >= 0 {
		kv := mKV(body[:idx])
		if v, ok := mKVNum(kv, "rapida"); ok && v >= 2 {
			fast = int(v)
		}
		if v, ok := mKVNum(kv, "lenta"); ok && v > float64(fast) {
			slow = int(v)
		}
		seriesRaw = body[idx+1:]
	}
	if slow <= fast {
		slow = fast + 1
	}
	vals := parseSeriesFloats(seriesRaw)
	if len(vals) < slow+2 {
		return fmt.Sprintf("Error en `backtest-paper`: se necesitan al menos %d precios para cruce SMA(%d/%d).", slow+2, fast, slow)
	}

	equity := 1.0
	curve := []float64{1.0}
	inPos := false
	entry := 0.0
	trades, wins := 0, 0
	grossProfit, grossLoss := 0.0, 0.0

	for i := slow; i < len(vals); i++ {
		fSMA := calcSMA(vals[:i+1], fast)
		sSMA := calcSMA(vals[:i+1], slow)
		if !inPos && fSMA > sSMA {
			inPos = true
			entry = vals[i]
		} else if inPos && fSMA < sSMA {
			ret := (vals[i] - entry) / entry
			equity *= (1 + ret)
			trades++
			if ret > 0 {
				wins++
				grossProfit += ret
			} else {
				grossLoss -= ret
			}
			inPos = false
		}
		if inPos && entry > 0 {
			curve = append(curve, equity*(vals[i]/entry))
		} else {
			curve = append(curve, equity)
		}
	}
	// Close open position at last bar for honest paper valuation.
	if inPos && entry > 0 {
		ret := (vals[len(vals)-1] - entry) / entry
		equity *= (1 + ret)
		trades++
		if ret > 0 {
			wins++
			grossProfit += ret
		} else {
			grossLoss -= ret
		}
		curve = append(curve, equity)
	}

	bnh := 0.0
	if vals[0] > 0 {
		bnh = ((vals[len(vals)-1] - vals[0]) / vals[0]) * 100
	}
	winRate := 0.0
	if trades > 0 {
		winRate = float64(wins) / float64(trades) * 100
	}
	pfStr := "∞"
	if grossLoss > 0 {
		pfStr = fmt.Sprintf("%.2f", grossProfit/grossLoss)
	} else if grossProfit == 0 {
		pfStr = "0.00"
	}

	return fmt.Sprintf(
		"Backtest PAPER SMA(%d/%d) (n=%d, 0 tokens):\n• Retorno estrategia: %.2f%% vs Buy&Hold: %.2f%%\n• Operaciones cerradas: %d | Tasa de acierto: %.1f%%\n• Drawdown máx. estrategia: %.2f%% | Profit factor: %s\nNota: simulación paper determinista sin comisiones ni slippage; cero dinero real.",
		fast, slow, len(vals), (equity-1)*100, bnh, trades, winRate, calcMaxDrawdown(curve)*100, pfStr,
	)
}

// ---- 3. grafico-svg ----

func runGraficoSVG(body string) string {
	chartType := "barras"
	title := "Gráfico local"
	dataPart := body

	sections := strings.Split(body, "|")
	if len(sections) > 1 {
		dataPart = sections[len(sections)-1]
		for _, sec := range sections[:len(sections)-1] {
			s := strings.TrimSpace(sec)
			low := strings.ToLower(s)
			if strings.HasPrefix(low, "tipo=") {
				t := strings.TrimSpace(low[5:])
				if t == "linea" || t == "line" {
					chartType = "linea"
				} else {
					chartType = "barras"
				}
			} else if strings.HasPrefix(low, "titulo=") || strings.HasPrefix(low, "título=") {
				if idx := strings.Index(s, "="); idx >= 0 {
					title = strings.TrimSpace(s[idx+1:])
				}
			}
		}
	}

	var labels []string
	var vals []float64
	for _, item := range strings.Split(dataPart, ",") {
		it := strings.TrimSpace(item)
		if it == "" {
			continue
		}
		if eq := strings.Index(it, "="); eq >= 0 {
			lbl := strings.TrimSpace(it[:eq])
			v, err := strconv.ParseFloat(strings.TrimSpace(it[eq+1:]), 64)
			if err == nil && !math.IsNaN(v) && !math.IsInf(v, 0) {
				labels = append(labels, lbl)
				vals = append(vals, v)
			}
		} else if v, err := strconv.ParseFloat(it, 64); err == nil && !math.IsNaN(v) && !math.IsInf(v, 0) {
			labels = append(labels, fmt.Sprintf("%d", len(vals)+1))
			vals = append(vals, v)
		}
	}
	if len(vals) == 0 {
		return "Error en `grafico-svg`: no encontré datos válidos. Ejemplo: «grafico-svg: tipo=barras | titulo=Ventas | Ene=10, Feb=25»."
	}
	if len(vals) > 64 {
		labels = labels[:64]
		vals = vals[:64]
	}

	const w, h = 560, 260
	const padL, padR, padT, padB = 48, 20, 36, 40
	plotW := w - padL - padR
	plotH := h - padT - padB

	minV, maxV := vals[0], vals[0]
	for _, v := range vals {
		if v < minV {
			minV = v
		}
		if v > maxV {
			maxV = v
		}
	}
	if chartType == "barras" && minV > 0 {
		minV = 0
	}
	span := maxV - minV
	if span == 0 {
		span = 1
	}

	var b strings.Builder
	fmt.Fprintf(&b, `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 %d %d" width="%d" height="%d" font-family="sans-serif">`, w, h, w, h)
	fmt.Fprintf(&b, `<rect width="%d" height="%d" fill="#ffffff" rx="8"/>`, w, h)
	fmt.Fprintf(&b, `<text x="%d" y="22" font-size="14" font-weight="600" fill="#111827">%s</text>`, padL, html.EscapeString(title))
	fmt.Fprintf(&b, `<line x1="%d" y1="%d" x2="%d" y2="%d" stroke="#d1d5db" stroke-width="1"/>`, padL, padT+plotH, w-padR, padT+plotH)
	fmt.Fprintf(&b, `<line x1="%d" y1="%d" x2="%d" y2="%d" stroke="#d1d5db" stroke-width="1"/>`, padL, padT, padL, padT+plotH)
	fmt.Fprintf(&b, `<text x="%d" y="%d" font-size="10" text-anchor="end" fill="#6b7280">%.1f</text>`, padL-6, padT+4, maxV)
	fmt.Fprintf(&b, `<text x="%d" y="%d" font-size="10" text-anchor="end" fill="#6b7280">%.1f</text>`, padL-6, padT+plotH+4, minV)

	if chartType == "linea" {
		pts := make([]string, len(vals))
		for i, v := range vals {
			x := float64(padL)
			if len(vals) > 1 {
				x += float64(i) * float64(plotW) / float64(len(vals)-1)
			} else {
				x += float64(plotW) / 2
			}
			y := float64(padT+plotH) - ((v-minV)/span)*float64(plotH)
			pts[i] = fmt.Sprintf("%.1f,%.1f", x, y)
			if len(vals) <= 16 {
				fmt.Fprintf(&b, `<text x="%.1f" y="%d" font-size="10" text-anchor="middle" fill="#4b5563">%s</text>`, x, padT+plotH+16, html.EscapeString(labels[i]))
			}
		}
		fmt.Fprintf(&b, `<polyline fill="none" stroke="#2563eb" stroke-width="2.2" points="%s"/>`, strings.Join(pts, " "))
		for _, pt := range pts {
			xy := strings.Split(pt, ",")
			fmt.Fprintf(&b, `<circle cx="%s" cy="%s" r="3" fill="#1d4ed8"/>`, xy[0], xy[1])
		}
	} else {
		slot := float64(plotW) / float64(len(vals))
		barW := slot * 0.68
		for i, v := range vals {
			x := float64(padL) + float64(i)*slot + (slot-barW)/2
			barH := ((v - minV) / span) * float64(plotH)
			y := float64(padT+plotH) - barH
			fmt.Fprintf(&b, `<rect x="%.1f" y="%.1f" width="%.1f" height="%.1f" fill="#2563eb" rx="2"/>`, x, y, barW, barH)
			if len(vals) <= 16 {
				fmt.Fprintf(&b, `<text x="%.1f" y="%d" font-size="10" text-anchor="middle" fill="#4b5563">%s</text>`, x+barW/2, padT+plotH+16, html.EscapeString(labels[i]))
			}
		}
	}
	b.WriteString(`</svg>`)
	return b.String()
}

// ---- 4. analitica-negocio ----

func runAnaliticaNegocio(body string) string {
	kv := mKV(body)
	var lines []string

	arpu, hasARPU := mKVNum(kv, "arpu")
	margen, hasMargen := mKVNum(kv, "margen")
	churn, hasChurn := mKVNum(kv, "churn")
	cac, hasCAC := mKVNum(kv, "cac")
	caja, hasCaja := mKVNum(kv, "caja")
	burn, hasBurn := mKVNum(kv, "burn")

	if hasMargen && margen > 1 && margen <= 100 {
		margen /= 100
	}
	if hasChurn && churn > 1 && churn <= 100 {
		churn /= 100
	}

	if hasARPU && hasMargen && hasChurn && churn > 0 {
		ltv := (arpu * margen) / churn
		lines = append(lines, fmt.Sprintf("• LTV estimado: %.2f", ltv))
		if hasCAC && cac > 0 {
			ratio := ltv / cac
			status := "riesgoso (<3x)"
			if ratio >= 3 {
				status = "saludable (≥3x)"
			}
			payback := cac / math.Max(1e-9, arpu*margen)
			lines = append(lines, fmt.Sprintf("• LTV/CAC: %.2fx (%s)", ratio, status))
			lines = append(lines, fmt.Sprintf("• Payback CAC: %.1f meses", payback))
		}
	}
	if hasCaja && hasBurn && burn > 0 {
		runway := caja / burn
		lines = append(lines, fmt.Sprintf("• Runway estimado: %.1f meses", runway))
	}
	if rawFunnel, ok := kv["embudo"]; ok {
		stages := parseSeriesFloats(strings.ReplaceAll(rawFunnel, "/", ","))
		if len(stages) >= 2 && stages[0] > 0 {
			conv := make([]string, 0, len(stages)-1)
			for i := 1; i < len(stages); i++ {
				if stages[i-1] > 0 {
					conv = append(conv, fmt.Sprintf("%.1f%%", (stages[i]/stages[i-1])*100))
				}
			}
			totalConv := (stages[len(stages)-1] / stages[0]) * 100
			lines = append(lines, fmt.Sprintf("• Embudo por etapa: %s | Conversión total: %.2f%%", strings.Join(conv, " → "), totalConv))
		}
	}
	if len(lines) == 0 {
		return "Error en `analitica-negocio`: usa pares clave=valor (ej.: arpu=50, margen=0.8, churn=0.05, cac=300, caja=60000, burn=10000, embudo=1000/200/50)."
	}
	return "Analítica de negocio (0 tokens):\n" + strings.Join(lines, "\n")
}

// ---- 5. rag-local-bm25 ----

func runRAGLocalBM25(body string) string {
	k := 3
	chunkSize := 280
	rest := body
	if sep := strings.Index(body, "|"); sep >= 0 {
		header := body[:sep]
		if !strings.Contains(header, "||") && strings.Contains(header, "=") {
			kv := mKV(header)
			if v, ok := mKVNum(kv, "k"); ok && v >= 1 {
				k = int(v)
			}
			if v, ok := mKVNum(kv, "chunk"); ok && v >= 60 {
				chunkSize = int(v)
			}
			rest = body[sep+1:]
		}
	}
	qIdx := strings.Index(rest, "||")
	if qIdx < 0 {
		return "Error en `rag-local-bm25`: usa «rag-local-bm25: k=2 | pregunta || doc1 | doc2 | doc3»."
	}
	query := strings.TrimSpace(rest[:qIdx])
	docsRaw := strings.TrimSpace(rest[qIdx+2:])
	if query == "" || docsRaw == "" {
		return "Error en `rag-local-bm25`: faltan pregunta o documentos."
	}

	rawDocs := strings.Split(docsRaw, "|")
	var chunks []string
	for _, d := range rawDocs {
		doc := strings.TrimSpace(d)
		if doc == "" {
			continue
		}
		chunks = append(chunks, splitChunkOverlap(doc, chunkSize, chunkSize/5)...)
	}
	if len(chunks) == 0 {
		return "Error en `rag-local-bm25`: no hay fragmentos válidos."
	}

	qTerms := ragTokenize(query)
	N := float64(len(chunks))
	docTokens := make([][]string, len(chunks))
	df := map[string]int{}
	avgdl := 0.0
	for i, c := range chunks {
		toks := ragTokenize(c)
		docTokens[i] = toks
		avgdl += float64(len(toks))
		seen := map[string]bool{}
		for _, t := range toks {
			if !seen[t] {
				df[t]++
				seen[t] = true
			}
		}
	}
	avgdl /= N
	if avgdl == 0 {
		avgdl = 1
	}

	const k1, bParam = 1.5, 0.75
	type scored struct {
		idx   int
		score float64
		text  string
	}
	results := make([]scored, 0, len(chunks))
	for i, toks := range docTokens {
		tf := map[string]int{}
		for _, t := range toks {
			tf[t]++
		}
		score := 0.0
		dl := float64(len(toks))
		for _, qt := range qTerms {
			f := float64(tf[qt])
			if f == 0 {
				continue
			}
			n := float64(df[qt])
			idf := math.Log(1 + (N-n+0.5)/(n+0.5))
			score += idf * (f * (k1 + 1)) / (f + k1*(1-bParam+bParam*dl/avgdl))
		}
		if score > 0 {
			results = append(results, scored{idx: i, score: score, text: chunks[i]})
		}
	}
	sort.Slice(results, func(i, j int) bool {
		if results[i].score != results[j].score {
			return results[i].score > results[j].score
		}
		return results[i].idx < results[j].idx
	})
	if len(results) == 0 {
		return fmt.Sprintf("RAG local BM25 (0 tokens, %d fragmentos): sin coincidencias relevantes para %q.", len(chunks), query)
	}
	if len(results) > k {
		results = results[:k]
	}

	var b strings.Builder
	fmt.Fprintf(&b, "RAG local BM25 (0 tokens · %d/%d fragmentos para %q):\n", len(results), len(chunks), query)
	for i, r := range results {
		fmt.Fprintf(&b, "[%d] (score=%.3f) %s\n", i+1, r.score, r.text)
	}
	return strings.TrimSpace(b.String())
}

func splitChunkOverlap(text string, size, overlap int) []string {
	runes := []rune(text)
	if len(runes) <= size {
		return []string{text}
	}
	step := size - overlap
	if step < 1 {
		step = 1
	}
	var out []string
	for i := 0; i < len(runes); i += step {
		end := i + size
		if end > len(runes) {
			end = len(runes)
		}
		out = append(out, strings.TrimSpace(string(runes[i:end])))
		if end == len(runes) {
			break
		}
	}
	return out
}

func ragTokenize(s string) []string {
	words := mWords(s)
	out := make([]string, 0, len(words))
	for _, w := range words {
		if !mStop[w] && utf8.RuneCountInString(w) > 1 {
			out = append(out, w)
		}
	}
	return out
}
