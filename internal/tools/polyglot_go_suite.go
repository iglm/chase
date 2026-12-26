package tools

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/iglm/chase/internal/biz"
	"github.com/iglm/chase/internal/trading"
)

// PolyglotGoSuiteCatalog exposes 7 deterministic 0-token tools ported
// to pure Go stdlib from the Python/Rust/JS/R ecosystems (zero CGO).
func PolyglotGoSuiteCatalog() []Tool {
	return []Tool{
		{
			Name:        "fuzzy-match",
			Aliases:     []string{"rapidfuzz-go", "buscar-aprox"},
			Description: "Coincidencia difusa y fonética en Go puro (estilo rapidfuzz/jellyfish): Jaro-Winkler + Levenshtein + Soundex, top-K, a 0 tokens.",
			Examples:    []string{"fuzzy-match: k=2 | cafe || café, casa, cafeto, perro"},
		},
		{
			Name:        "simhash-dup",
			Aliases:     []string{"casi-duplicado", "datasketch-go"},
			Description: "Huella SimHash64 (Charikar + FNV-1a) y distancia de Hamming para detectar textos casi duplicados (estilo datasketch), a 0 tokens.",
			Examples:    []string{"simhash-dup: El café de Sevilla crece bien || El café de Sevilla crece muy bien"},
		},
		{
			Name:        "extraer-claves",
			Aliases:     []string{"flashtext-go", "multimatch"},
			Description: "Extracción multipatrón segura por límites de palabra en Go puro (estilo flashtext/pyahocorasick), a 0 tokens.",
			Examples:    []string{"extraer-claves: café, roya, suelo || La roya afecta el café y el suelo húmedo."},
		},
		{
			Name:        "json-patch",
			Aliases:     []string{"json-diff-rfc", "json-pointer"},
			Description: "Consultas JSON Pointer (RFC 6901) o diff estructural RFC 6902 entre dos JSON (add/remove/replace), a 0 tokens.",
			Examples:    []string{`json-patch: {"a":1,"b":2} || {"a":1,"b":3,"c":true}`},
		},
		{
			Name:        "html-a-md",
			Aliases:     []string{"html2md", "limpiar-html"},
			Description: "Convierte HTML pegado a Markdown limpio (estilo html2text/readability-lite): quita script/style/nav/footer/svg y parámetros utm_*, a 0 tokens.",
			Examples:    []string{`html-a-md: <h1>Hola</h1><script>alert(1)</script><p>Ver <a href="https://example.com/?utm_source=x&id=1">sitio</a></p>`},
		},
		{
			Name:        "cola-mmc",
			Aliases:     []string{"erlang-c", "simpy-cola"},
			Description: "Análisis determinista de colas M/M/c / Erlang-C (estilo simpy básico) para operaciones y capacidad: utilización, probabilidad de espera, Lq, Ls, Wq y Ws, a 0 tokens.",
			Examples:    []string{"cola-mmc: llegada=3, servicio=2, servidores=2"},
		},
		{
			Name:        "walkforward-paper",
			Aliases:     []string{"wf-paper", "validar-cruce"},
			Description: "Evaluador rolling walk-forward PAPER (0 tokens, sin órdenes reales) de cruce SMA in-sample vs out-of-sample con alerta de sobreajuste.",
			Examples:    []string{"walkforward-paper: rapida=2, lenta=4, train=8, test=4 | 100, 102, 101, 103, 105, 107, 106, 108, 110, 109, 111, 113, 112, 114, 116, 118"},
		},
	}
}

var polyglotGoPrefixes = []struct {
	name     string
	prefixes []string
}{
	{"fuzzy-match", []string{"fuzzy-match:", "rapidfuzz-go:", "buscar-aprox:"}},
	{"simhash-dup", []string{"simhash-dup:", "casi-duplicado:", "datasketch-go:"}},
	{"extraer-claves", []string{"extraer-claves:", "flashtext-go:", "multimatch:"}},
	{"json-patch", []string{"json-patch:", "json-diff-rfc:", "json-pointer:"}},
	{"html-a-md", []string{"html-a-md:", "html2md:", "limpiar-html:"}},
	{"cola-mmc", []string{"cola-mmc:", "erlang-c:", "simpy-cola:"}},
	{"walkforward-paper", []string{"walkforward-paper:", "wf-paper:", "validar-cruce:"}},
}

func tryPolyglotGoSuite(payload, folded string) (string, bool) {
	for _, entry := range polyglotGoPrefixes {
		for _, p := range entry.prefixes {
			if strings.HasPrefix(folded, p) {
				body := strings.TrimSpace(payloadAfterPrefix(payload, p))
				if body == "" {
					return fmt.Sprintf("Error en `%s`: faltan datos.", entry.name), true
				}
				switch entry.name {
				case "fuzzy-match":
					return runFuzzyMatch(body), true
				case "simhash-dup":
					return runSimHashDup(body), true
				case "extraer-claves":
					return runExtraerClaves(body), true
				case "json-patch":
					return runJSONPatchTool(body), true
				case "html-a-md":
					return CleanHTMLToMarkdown(body), true
				case "cola-mmc":
					return runColaMMc(body), true
				case "walkforward-paper":
					return runWalkForwardPaper(body), true
				}
			}
		}
	}
	return "", false
}

func runFuzzyMatch(body string) string {
	k := 3
	rest := body
	if sep := strings.Index(body, "|"); sep >= 0 && !strings.HasPrefix(body[sep:], "||") {
		header := body[:sep]
		if strings.Contains(header, "=") {
			kv := mKV(header)
			if v, ok := mKVNum(kv, "k"); ok && v >= 1 && v <= 20 {
				k = int(v)
			}
			rest = body[sep+1:]
		}
	}
	qIdx := strings.Index(rest, "||")
	if qIdx < 0 {
		return "Error en `fuzzy-match`: usa «fuzzy-match: k=2 | consulta || cand1, cand2, cand3»."
	}
	query := strings.TrimSpace(rest[:qIdx])
	cands := splitTrimmedNonEmpty(rest[qIdx+2:], ",")
	if query == "" || len(cands) == 0 {
		return "Error en `fuzzy-match`: faltan consulta o candidatos."
	}
	matches := FuzzyTopK(query, cands, k)
	var b strings.Builder
	fmt.Fprintf(&b, "Fuzzy top-%d para %q (Soundex=%s, 0 tokens):\n", len(matches), query, Soundex(query))
	for i, m := range matches {
		fmt.Fprintf(&b, "%d. %q (score=%.3f, dist=%d, soundex=%s)\n", i+1, m.Text, m.Score, m.Distance, Soundex(m.Text))
	}
	return strings.TrimSpace(b.String())
}

func runSimHashDup(body string) string {
	parts := strings.SplitN(body, "||", 2)
	if len(parts) != 2 {
		h := SimHash64(body)
		return fmt.Sprintf("SimHash64 (0 tokens): %016x", h)
	}
	a := strings.TrimSpace(parts[0])
	b := strings.TrimSpace(parts[1])
	ha := SimHash64(a)
	hb := SimHash64(b)
	dist := HammingDistance64(ha, hb)
	dup := NearDuplicate(a, b, 10)
	return fmt.Sprintf("SimHash64 (0 tokens): A=%016x · B=%016x · Hamming=%d/64 · casi_duplicado(<=10)=%v", ha, hb, dist, dup)
}

func runExtraerClaves(body string) string {
	parts := strings.SplitN(body, "||", 2)
	if len(parts) != 2 {
		return "Error en `extraer-claves`: usa «extraer-claves: clave1, clave2 || texto»."
	}
	kws := splitTrimmedNonEmpty(parts[0], ",")
	text := strings.TrimSpace(parts[1])
	if len(kws) == 0 || text == "" {
		return "Error en `extraer-claves`: faltan palabras clave o texto."
	}
	hits := NewKeywordMatcher(kws, true).FindAll(text)
	if len(hits) == 0 {
		return "MultiMatch (0 tokens): 0 coincidencias."
	}
	var b strings.Builder
	fmt.Fprintf(&b, "MultiMatch (0 tokens · %d coincidencia(s)):\n", len(hits))
	for i, h := range hits {
		fmt.Fprintf(&b, "%d. %q en [%d:%d] (runas %d:%d)\n", i+1, h.Match, h.Start, h.End, h.StartRune, h.EndRune)
	}
	return strings.TrimSpace(b.String())
}

func runJSONPatchTool(body string) string {
	parts := strings.SplitN(body, "||", 2)
	if len(parts) != 2 {
		return "Error en `json-patch`: usa «json-patch: /ruta || {json}» o «json-patch: {jsonA} || {jsonB}»."
	}
	left := strings.TrimSpace(parts[0])
	right := strings.TrimSpace(parts[1])

	// Mode 1: JSON Pointer query (RFC 6901)
	if strings.HasPrefix(left, "/") {
		var doc any
		if err := json.Unmarshal([]byte(right), &doc); err != nil {
			return fmt.Sprintf("Error en `json-patch`: JSON inválido (%v).", err)
		}
		val, err := JSONPointerGet(doc, left)
		if err != nil {
			return fmt.Sprintf("Error en `json-patch`: %v", err)
		}
		out, _ := json.Marshal(val)
		return fmt.Sprintf("JSON Pointer %q (0 tokens): %s", left, string(out))
	}

	// Mode 2: Structural JSON diff (RFC 6902 ops)
	var a, b any
	if err := json.Unmarshal([]byte(left), &a); err != nil {
		return fmt.Sprintf("Error en `json-patch`: JSON A inválido (%v).", err)
	}
	if err := json.Unmarshal([]byte(right), &b); err != nil {
		return fmt.Sprintf("Error en `json-patch`: JSON B inválido (%v).", err)
	}
	ops := JSONDiff(a, b)
	if len(ops) == 0 {
		return "JSON Diff RFC 6902 (0 tokens): sin diferencias."
	}
	out, _ := json.Marshal(ops)
	return fmt.Sprintf("JSON Diff RFC 6902 (0 tokens · %d operación(es)): %s", len(ops), string(out))
}

func runColaMMc(body string) string {
	kv := mKV(body)
	arr, okA := mKVNum(kv, "llegada")
	srv, okS := mKVNum(kv, "servicio")
	c := 1
	if v, ok := mKVNum(kv, "servidores"); ok && v >= 1 {
		c = int(v)
	}
	if !okA || !okS {
		return "Error en `cola-mmc`: usa «cola-mmc: llegada=3, servicio=2, servidores=2»."
	}
	res, err := biz.AnalyzeMMc(arr, srv, c)
	if err != nil {
		return fmt.Sprintf("Error en `cola-mmc`: %v", err)
	}
	return fmt.Sprintf(
		"Cola M/M/%d Erlang-C (0 tokens):\n• Utilización (ρ): %.1f%% | Prob. espera: %.1f%%\n• Lq (en cola): %.3f | Ls (en sistema): %.3f\n• Wq (espera cola): %.3f | Ws (tiempo total): %.3f",
		c, res.Rho*100, res.WaitProb*100, res.Lq, res.Ls, res.Wq, res.Ws,
	)
}

func runWalkForwardPaper(body string) string {
	fast, slow, train, test := 2, 4, 8, 4
	seriesRaw := body
	if idx := strings.Index(body, "|"); idx >= 0 {
		kv := mKV(body[:idx])
		if v, ok := mKVNum(kv, "rapida"); ok && v >= 1 {
			fast = int(v)
		}
		if v, ok := mKVNum(kv, "lenta"); ok && v > float64(fast) {
			slow = int(v)
		}
		if v, ok := mKVNum(kv, "train"); ok && v > float64(slow) {
			train = int(v)
		}
		if v, ok := mKVNum(kv, "test"); ok && v >= 1 {
			test = int(v)
		}
		seriesRaw = body[idx+1:]
	}
	closes := parseSeriesFloats(seriesRaw)
	res, err := trading.WalkForwardSMACrossover(closes, fast, slow, train, test)
	if err != nil {
		return fmt.Sprintf("Error en `walkforward-paper`: %v", err)
	}
	warn := "no"
	if res.OverfitWarning {
		warn = "SÍ — " + res.OverfitReason
	}
	return fmt.Sprintf(
		"Walk-Forward PAPER SMA(%d/%d) (%d ventanas, 0 tokens):\n• Retorno prom. IS: %.2f%% | OOS: %.2f%%\n• Peor drawdown OOS: %.2f%% | Alerta sobreajuste: %s\nNota: simulación paper causal; cero órdenes reales.",
		fast, slow, len(res.Windows), res.AvgInSampleReturn*100, res.AvgOutSampleReturn*100, res.WorstOutSampleDD*100, warn,
	)
}
