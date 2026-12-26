package tools

import (
	"bytes"
	"fmt"
	"strings"
	"text/template"

	"github.com/iglm/chase/internal/semsearch"
)

// BlueprintSuiteCatalog exposes 2 deterministic 0-token tools distilled
// from the Master Blueprint: a Pine Script v5 strategy/alert generator
// and a structured hybrid RAG pipeline reusing internal/semsearch.
func BlueprintSuiteCatalog() []Tool {
	return []Tool{
		{
			Name:        "pine-script",
			Aliases:     []string{"pinescript", "tradingview-pine"},
			Description: "Genera una estrategia Pine Script v5 determinista (sin mezclar v4/v5) con EMA rápida/lenta, RSI, SL/TP opcionales y alertas JSON para TradingView, a 0 tokens.",
			Examples:    []string{"pine-script: nombre=EMA RSI Paper | rapida=9, lenta=21, rsi=14, sl_pct=2, tp_pct=4"},
		},
		{
			Name:        "rag-estructurado",
			Aliases:     []string{"rag-hibrido", "deep-rag-local"},
			Description: "Pipeline RAG local estructurado (0 tokens): divide Markdown por encabezados/párrafos/oraciones, deduplica por SHA-256 y reordena con RRF+MMR híbrido (semsearch) preservando sección y offsets.",
			Examples:    []string{"rag-estructurado: k=2 | riego café || # Riego\nEl riego del café requiere medir la lámina bruta.\n# Suelo\nEl pH ácido afecta la absorción."},
		},
	}
}

var blueprintPrefixes = []struct {
	name     string
	prefixes []string
}{
	{"pine-script", []string{"pine-script:", "pinescript:", "tradingview-pine:"}},
	{"rag-estructurado", []string{"rag-estructurado:", "rag-hibrido:", "deep-rag-local:"}},
}

func tryBlueprintSuite(payload, folded string) (string, bool) {
	for _, entry := range blueprintPrefixes {
		for _, p := range entry.prefixes {
			if strings.HasPrefix(folded, p) {
				body := strings.TrimSpace(payloadAfterPrefix(payload, p))
				if body == "" {
					return fmt.Sprintf("Error en `%s`: faltan datos.", entry.name), true
				}
				switch entry.name {
				case "pine-script":
					return runPineScript(body), true
				case "rag-estructurado":
					return runRAGEstructurado(body), true
				}
			}
		}
	}
	return "", false
}

type pineParams struct {
	Name   string
	Fast   int
	Slow   int
	RSI    int
	QtyPct float64
	SLPct  float64
	TPPct  float64
}

var pineScriptTmpl = template.Must(template.New("pine5").Parse(`//@version=5
strategy("{{.Name}}", overlay=true, default_qty_type=strategy.percent_of_equity, default_qty_value={{printf "%.2f" .QtyPct}})

fastLen = input.int({{.Fast}}, "EMA Rápida", minval=2)
slowLen = input.int({{.Slow}}, "EMA Lenta", minval=3)
rsiLen  = input.int({{.RSI}}, "RSI", minval=2)
{{if gt .SLPct 0.0}}slPct   = input.float({{printf "%.2f" .SLPct}}, "Stop Loss %", minval=0.1) / 100.0
{{end}}{{if gt .TPPct 0.0}}tpPct   = input.float({{printf "%.2f" .TPPct}}, "Take Profit %", minval=0.1) / 100.0
{{end}}
emaFast = ta.ema(close, fastLen)
emaSlow = ta.ema(close, slowLen)
rsiVal  = ta.rsi(close, rsiLen)

longCond  = ta.crossover(emaFast, emaSlow) and rsiVal > 50 and rsiVal < 70
shortCond = ta.crossunder(emaFast, emaSlow) and rsiVal < 50 and rsiVal > 30

if (longCond)
    strategy.entry("LONG", strategy.long)
    {{if or (gt .SLPct 0.0) (gt .TPPct 0.0)}}strategy.exit("LONG_EXIT", "LONG"{{if gt .SLPct 0.0}}, stop=close * (1 - slPct){{end}}{{if gt .TPPct 0.0}}, limit=close * (1 + tpPct){{end}})
    {{end}}alert('{"action":"BUY","symbol":"' + syminfo.ticker + '","price":' + str.tostring(close) + ',"rsi":' + str.tostring(rsiVal) + '}', alert.freq_once_per_bar_close)

if (shortCond)
    strategy.entry("SHORT", strategy.short)
    {{if or (gt .SLPct 0.0) (gt .TPPct 0.0)}}strategy.exit("SHORT_EXIT", "SHORT"{{if gt .SLPct 0.0}}, stop=close * (1 + slPct){{end}}{{if gt .TPPct 0.0}}, limit=close * (1 - tpPct){{end}})
    {{end}}alert('{"action":"SELL","symbol":"' + syminfo.ticker + '","price":' + str.tostring(close) + ',"rsi":' + str.tostring(rsiVal) + '}', alert.freq_once_per_bar_close)

plot(emaFast, color=color.teal, title="EMA Rápida")
plot(emaSlow, color=color.orange, title="EMA Lenta")
`))

func runPineScript(body string) string {
	params := pineParams{
		Name:   "Chase Zero-Token EMA+RSI",
		Fast:   9,
		Slow:   21,
		RSI:    14,
		QtyPct: 10,
	}
	kv := mKV(body)
	if n, ok := kv["nombre"]; ok {
		clean := strings.ReplaceAll(strings.ReplaceAll(strings.TrimSpace(n), `"`, `'`), "\n", " ")
		if clean != "" {
			params.Name = clean
		}
	}
	if v, ok := mKVNum(kv, "rapida"); ok && v >= 2 && v <= 200 {
		params.Fast = int(v)
	}
	if v, ok := mKVNum(kv, "lenta"); ok && v >= 3 && v <= 400 {
		params.Slow = int(v)
	}
	if params.Slow <= params.Fast {
		return fmt.Sprintf("Error en `pine-script`: `lenta` (%d) debe ser mayor que `rapida` (%d).", params.Slow, params.Fast)
	}
	if v, ok := mKVNum(kv, "rsi"); ok && v >= 2 && v <= 100 {
		params.RSI = int(v)
	}
	if v, ok := mKVNum(kv, "qty_pct"); ok && v > 0 && v <= 100 {
		params.QtyPct = v
	}
	if v, ok := mKVNum(kv, "sl_pct"); ok && v > 0 && v <= 50 {
		params.SLPct = v
	}
	if v, ok := mKVNum(kv, "tp_pct"); ok && v > 0 && v <= 200 {
		params.TPPct = v
	}

	var buf bytes.Buffer
	if err := pineScriptTmpl.Execute(&buf, params); err != nil {
		return fmt.Sprintf("Error en `pine-script`: %v", err)
	}
	return strings.TrimSpace(buf.String())
}

func runRAGEstructurado(body string) string {
	k := 3
	maxRunes := 360
	overlap := 60
	rest := body
	if sep := strings.Index(body, "|"); sep >= 0 {
		header := body[:sep]
		if !strings.Contains(header, "||") && strings.Contains(header, "=") {
			kv := mKV(header)
			if v, ok := mKVNum(kv, "k"); ok && v >= 1 && v <= 20 {
				k = int(v)
			}
			if v, ok := mKVNum(kv, "chunk"); ok && v >= 80 && v <= 4000 {
				maxRunes = int(v)
				overlap = maxRunes / 5
			}
			rest = body[sep+1:]
		}
	}
	qIdx := strings.Index(rest, "||")
	if qIdx < 0 {
		return "Error en `rag-estructurado`: usa «rag-estructurado: k=2 | pregunta || documento»."
	}
	query := strings.TrimSpace(rest[:qIdx])
	doc := strings.TrimSpace(rest[qIdx+2:])
	if query == "" || doc == "" {
		return "Error en `rag-estructurado`: faltan pregunta o documento."
	}

	chunks := semsearch.ChunkStructured("inline", "documento", doc, maxRunes, overlap)
	dedup := semsearch.DeduplicateChunks(chunks)
	if len(dedup) == 0 {
		return "Error en `rag-estructurado`: no se obtuvieron fragmentos válidos."
	}
	texts := make([]string, len(dedup))
	for i, c := range dedup {
		texts[i] = c.Text
	}
	ranked := semsearch.RerankHybridMMR(query, texts, k, 0.72)
	if len(ranked) == 0 {
		return fmt.Sprintf("RAG estructurado (0 tokens · %d fragmentos): sin resultados para %q.", len(dedup), query)
	}

	var b strings.Builder
	fmt.Fprintf(&b, "RAG estructurado RRF+MMR (0 tokens · %d/%d fragmentos únicos, %d originales):\n", len(ranked), len(dedup), len(chunks))
	for i, r := range ranked {
		c := dedup[r.Index]
		sec := c.Section
		if sec == "" {
			sec = "general"
		}
		hashShort := c.ContentHash
		if len(hashShort) > 8 {
			hashShort = hashShort[:8]
		}
		fmt.Fprintf(&b, "[%d] (score=%.3f · vec=%.2f · bm25=%.2f · sección=%q · [%d:%d] · sha=%s) %s\n",
			i+1, r.Score, r.VectorSim, r.BM25Score, sec, c.StartOffset, c.EndOffset, hashShort, c.Text)
	}
	return strings.TrimSpace(b.String())
}
