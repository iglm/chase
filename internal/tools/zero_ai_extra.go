package tools

import (
	"context"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"math"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

const (
	maxBatchItems     = 16
	maxBatchTimeout   = 5 * time.Second
	maxRegexInputSize = 32 * 1024
	maxProfileRows    = 5000
)

// ZeroAIExtraCatalog declares 3 new local 0-token tools added to
// strengthen LLM independence and bounded parallel execution.
func ZeroAIExtraCatalog() []Tool {
	return []Tool{
		{
			Name:        "lote-paralelo",
			Aliases:     []string{"batch-paralelo", "ejecutar-lote"},
			Description: "Ejecuta varias herramientas locales independientes (separadas por '||') en paralelo con pool acotado (máx. 4 workers), cancelación por tiempo y recuperación ante pánico, a 0 tokens.",
			Examples:    []string{"lote-paralelo: 2+2 || sha256 de hola || 15% de 200"},
		},
		{
			Name:        "perfil-datos",
			Aliases:     []string{"perfil-csv", "perfil-json"},
			Description: "Perfila datos CSV o un arreglo JSON pegado (filas, columnas, tipos inferidos, valores nulos/vacíos y mín/máx/media numérica), a 0 tokens.",
			Examples:    []string{"perfil-datos: finca,kg\nA,120\nB,150\nA,"},
		},
		{
			Name:        "probar-regex",
			Aliases:     []string{"test-regex", "regex-test"},
			Description: "Compila y prueba una expresión regular Go RE2 (tiempo lineal, inmune a ReDoS) contra un texto. Uso: «probar-regex: patrón || texto».",
			Examples:    []string{`probar-regex: \d{4}-\d{2}-\d{2} || entrega 2026-12-26 y cierre 2027-01-10`},
		},
	}
}

var zeroAIExtraPrefixes = []struct {
	name     string
	prefixes []string
}{
	{"lote-paralelo", []string{"lote-paralelo:", "batch-paralelo:", "ejecutar-lote:"}},
	{"perfil-datos", []string{"perfil-datos:", "perfil-csv:", "perfil-json:"}},
	{"probar-regex", []string{"probar-regex:", "test-regex:", "regex-test:"}},
}

func tryZeroAIExtra(payload, folded, allowedRoot string) (string, bool) {
	for _, entry := range zeroAIExtraPrefixes {
		for _, p := range entry.prefixes {
			if strings.HasPrefix(folded, p) {
				body := strings.TrimSpace(payloadAfterPrefix(payload, p))
				if body == "" {
					return fmt.Sprintf("Error en `%s`: faltan datos.", entry.name), true
				}
				switch entry.name {
				case "lote-paralelo":
					return runLoteParalelo(body, allowedRoot), true
				case "perfil-datos":
					return runPerfilDatos(body), true
				case "probar-regex":
					return runProbarRegex(body), true
				}
			}
		}
	}
	return "", false
}

func payloadAfterPrefix(payload, foldedPrefix string) string {
	n := utf8.RuneCountInString(foldedPrefix)
	runes := []rune(payload)
	if n >= len(runes) {
		return ""
	}
	return string(runes[n:])
}

func runLoteParalelo(body, allowedRoot string) string {
	parts := strings.Split(body, "||")
	jobs := make([]BatchJob, 0, len(parts))
	for _, raw := range parts {
		cmd := strings.TrimSpace(raw)
		if cmd == "" {
			continue
		}
		// Prevent recursive nesting of lote-paralelo inside itself.
		fl := fold(cmd)
		if strings.HasPrefix(fl, "lote-paralelo:") || strings.HasPrefix(fl, "batch-paralelo:") || strings.HasPrefix(fl, "ejecutar-lote:") {
			return "Error en `lote-paralelo`: no se permite anidar `lote-paralelo` dentro de sí mismo."
		}
		jobs = append(jobs, BatchJob{
			Name:        fmt.Sprintf("item-%d", len(jobs)+1),
			Input:       cmd,
			AllowedRoot: allowedRoot,
		})
		if len(jobs) > maxBatchItems {
			return fmt.Sprintf("Error en `lote-paralelo`: máximo %d tareas por lote.", maxBatchItems)
		}
	}
	if len(jobs) == 0 {
		return "Error en `lote-paralelo`: no hay tareas válidas separadas por `||`."
	}

	ctx, cancel := context.WithTimeout(context.Background(), maxBatchTimeout)
	defer cancel()

	workers := DefaultBatchWorkers()
	if workers > len(jobs) {
		workers = len(jobs)
	}
	results := RunBatch(ctx, jobs, workers)

	var b strings.Builder
	okCount := 0
	for _, r := range results {
		if r.Err != nil {
			fmt.Fprintf(&b, "%d. [ERROR] %s → %v\n", r.Index+1, jobs[r.Index].Input, r.Err)
			continue
		}
		if !r.OK {
			fmt.Fprintf(&b, "%d. [SIN_HERRAMIENTA] %s\n", r.Index+1, jobs[r.Index].Input)
			continue
		}
		okCount++
		out := strings.TrimSpace(r.Output)
		if len([]rune(out)) > 240 {
			out = string([]rune(out)[:240]) + "…"
		}
		fmt.Fprintf(&b, "%d. [OK] %s → %s\n", r.Index+1, jobs[r.Index].Input, out)
	}
	header := fmt.Sprintf("Lote paralelo (%d/%d OK · %d workers · 0 tokens):\n", okCount, len(results), workers)
	return strings.TrimSpace(header + b.String())
}

type colStats struct {
	name    string
	total   int
	missing int
	numCnt  int
	boolCnt int
	strCnt  int
	min     float64
	max     float64
	sum     float64
}

func (c *colStats) add(val string, isNull bool) {
	c.total++
	trimmed := strings.TrimSpace(val)
	if isNull || trimmed == "" || strings.EqualFold(trimmed, "null") || strings.EqualFold(trimmed, "na") || strings.EqualFold(trimmed, "n/a") {
		c.missing++
		return
	}
	if f, err := strconv.ParseFloat(strings.ReplaceAll(trimmed, ",", "."), 64); err == nil && !math.IsNaN(f) && !math.IsInf(f, 0) {
		if c.numCnt == 0 {
			c.min, c.max = f, f
		} else {
			if f < c.min {
				c.min = f
			}
			if f > c.max {
				c.max = f
			}
		}
		c.sum += f
		c.numCnt++
		return
	}
	low := strings.ToLower(trimmed)
	if low == "true" || low == "false" {
		c.boolCnt++
		return
	}
	c.strCnt++
}

func (c *colStats) inferType() string {
	nonEmpty := c.total - c.missing
	if nonEmpty == 0 {
		return "vacía"
	}
	if c.numCnt == nonEmpty {
		return "número"
	}
	if c.boolCnt == nonEmpty {
		return "booleano"
	}
	if c.strCnt == nonEmpty {
		return "texto"
	}
	return "mixto"
}

func runPerfilDatos(body string) string {
	trimmed := strings.TrimSpace(body)
	if strings.HasPrefix(trimmed, "[") {
		return profileJSONArray(trimmed)
	}
	return profileCSV(trimmed)
}

func profileJSONArray(raw string) string {
	var rows []map[string]any
	if err := json.Unmarshal([]byte(raw), &rows); err != nil {
		return fmt.Sprintf("Error en `perfil-datos`: JSON inválido (%v).", err)
	}
	if len(rows) == 0 {
		return "Perfil JSON: arreglo vacío (0 filas)."
	}
	if len(rows) > maxProfileRows {
		rows = rows[:maxProfileRows]
	}
	colMap := map[string]*colStats{}
	var cols []string
	for _, row := range rows {
		for k := range row {
			if _, ok := colMap[k]; !ok {
				colMap[k] = &colStats{name: k}
				cols = append(cols, k)
			}
		}
	}
	sort.Strings(cols)
	for _, row := range rows {
		for _, k := range cols {
			v, exists := row[k]
			if !exists || v == nil {
				colMap[k].add("", true)
				continue
			}
			colMap[k].add(fmt.Sprint(v), false)
		}
	}
	return formatProfile("JSON", len(rows), cols, colMap)
}

func profileCSV(raw string) string {
	r := csv.NewReader(strings.NewReader(raw))
	r.FieldsPerRecord = -1
	r.LazyQuotes = true
	records, err := r.ReadAll()
	if err != nil {
		return fmt.Sprintf("Error en `perfil-datos`: CSV inválido (%v).", err)
	}
	if len(records) < 2 {
		return "Error en `perfil-datos`: se necesita cabecera y al menos 1 fila de datos."
	}
	header := records[0]
	data := records[1:]
	if len(data) > maxProfileRows {
		data = data[:maxProfileRows]
	}
	colMap := make(map[string]*colStats, len(header))
	cols := make([]string, len(header))
	for i, h := range header {
		name := strings.TrimSpace(h)
		if name == "" {
			name = fmt.Sprintf("col_%d", i+1)
		}
		cols[i] = name
		colMap[name] = &colStats{name: name}
	}
	for _, row := range data {
		for i, name := range cols {
			if i >= len(row) {
				colMap[name].add("", true)
				continue
			}
			colMap[name].add(row[i], false)
		}
	}
	return formatProfile("CSV", len(data), cols, colMap)
}

func formatProfile(kind string, rowCount int, cols []string, colMap map[string]*colStats) string {
	var b strings.Builder
	fmt.Fprintf(&b, "Perfil %s (%d filas, %d columnas, 0 tokens):\n", kind, rowCount, len(cols))
	for _, name := range cols {
		c := colMap[name]
		line := fmt.Sprintf("• %s: tipo=%s, vacíos=%d/%d", c.name, c.inferType(), c.missing, c.total)
		if c.numCnt > 0 {
			mean := c.sum / float64(c.numCnt)
			line += fmt.Sprintf(", mín=%.2f, máx=%.2f, media=%.2f", c.min, c.max, mean)
		}
		b.WriteString(line + "\n")
	}
	return strings.TrimSpace(b.String())
}

func runProbarRegex(body string) string {
	sep := strings.Index(body, "||")
	if sep < 0 {
		return "Error en `probar-regex`: usa «probar-regex: patrón || texto»."
	}
	pattern := strings.TrimSpace(body[:sep])
	text := strings.TrimSpace(body[sep+2:])
	if pattern == "" {
		return "Error en `probar-regex`: el patrón está vacío."
	}
	if len(text) > maxRegexInputSize {
		return fmt.Sprintf("Error en `probar-regex`: texto demasiado largo (máx. %d bytes).", maxRegexInputSize)
	}
	re, err := regexp.Compile(pattern)
	if err != nil {
		return fmt.Sprintf("Error en `probar-regex`: expresión inválida (%v).", err)
	}
	matches := re.FindAllStringSubmatchIndex(text, 20)
	if len(matches) == 0 {
		return fmt.Sprintf("Regex `%s` (RE2 seguro, 0 tokens): 0 coincidencias.", pattern)
	}
	var b strings.Builder
	fmt.Fprintf(&b, "Regex `%s` (RE2 seguro, 0 tokens): %d coincidencia(s):\n", pattern, len(matches))
	for i, idx := range matches {
		full := text[idx[0]:idx[1]]
		fmt.Fprintf(&b, "%d. [%d:%d] %q", i+1, idx[0], idx[1], full)
		if len(idx) > 2 {
			groups := make([]string, 0, (len(idx)-2)/2)
			for g := 2; g+1 < len(idx); g += 2 {
				if idx[g] < 0 {
					groups = append(groups, "∅")
				} else {
					groups = append(groups, fmt.Sprintf("%q", text[idx[g]:idx[g+1]]))
				}
			}
			fmt.Fprintf(&b, " grupos=[%s]", strings.Join(groups, ", "))
		}
		b.WriteByte('\n')
	}
	return strings.TrimSpace(b.String())
}
