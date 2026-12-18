package agent

import (
	"fmt"
	"github.com/iglm/chase/internal/bookread"
	"github.com/iglm/chase/internal/convert"
	"github.com/iglm/chase/internal/datatable"
	"github.com/iglm/chase/internal/decimalx"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
)

var dataPathRe = regexp.MustCompile(`(?i)((?:/|~/|\./)[\w./~-]+\.(?:csv|tsv|json|epub|pdf|docx|odt|md|txt|html|xlsx|ods|gpx|kml)|(?:[\w~-]+/)+[\w~-]+\.(?:csv|tsv|json|epub|pdf|docx|odt|md|txt|html|xlsx|ods|gpx|kml)|[\w~-]+\.(?:csv|tsv|json|epub|docx|odt|md|txt|html|xlsx|ods|gpx|kml))\b`)

func (a *Agent) dataAnswer(msg string) (Reply, bool) {
	// Primera carpeta / carpeta recordada / búsqueda híbrida:
	// onboarding.go, sin comandos. Antes que el archivo suelto.
	if rep, ok := a.folderAnswer(msg); ok {
		return rep, true
	}
	m := dataPathRe.FindStringSubmatch(msg)
	if m == nil {
		return Reply{}, false
	}
	path := m[1]
	if strings.HasPrefix(path, "~/") {
		h, _ := os.UserHomeDir()
		path = filepath.Join(h, path[2:])
	}
	if _, err := os.Stat(path); err != nil {
		return Reply{}, false
	}
	low := normLow(msg)
	ext := strings.ToLower(filepath.Ext(path))
	if strings.Contains(low, "convierte") || strings.Contains(low, "convertir") || strings.Contains(low, "pasa este") || strings.Contains(low, "pasalo a") {
		for _, f := range []string{"csv", "tsv", "json", "md", "html", "txt"} {
			if regexp.MustCompile(`\b`+f+`\b`).MatchString(low) && "."+f != ext {
				target, _ := convert.ParseFormat(f)
				res, err := convert.ConvertFile(path, target, convert.Options{})
				if err != nil {
					return det("🔁 No pude convertir: "+err.Error(), "convert")
				}
				out := filepath.Join(filepath.Dir(path), convert.SuggestedName(filepath.Base(path), target))
				if err := os.WriteFile(out, res.Data, 0600); err != nil {
					return det("🔁 Convertí pero no pude guardar: "+err.Error(), "convert")
				}
				return det("🔁 Convertido a "+out+"\n"+res.Report.Acta(), "convert")
			}
		}
		return det("🔁 Dime a qué formato: csv, tsv, json, md, html o txt.", "convert")
	}
	if ext == ".epub" || ext == ".pdf" || strings.Contains(low, "libro") {
		book, err := bookread.Open(path)
		if err != nil {
			return det("📚 "+err.Error(), "book")
		}
		text := book.Ficha()
		if q := searchQueryIn(msg); q != "" {
			hits := book.Search(q, 5)
			if len(hits) == 0 {
				text += "\n🔎 Sin coincidencias para «" + q + "»."
			}
			for _, h := range hits {
				text += "\n• " + h.Citation
			}
		}
		return det(text, "book")
	}
	if ext == ".csv" || ext == ".tsv" || ext == ".json" {
		// Intent gate BEFORE loading the table (M-328): plain
		// reading/auditing a 500000-row file goes through the
		// streaming office parser, never into an in-memory table.
		// datatable loads only when the owner actually asks for
		// an aggregate/grouping over it.
		if !(strings.Contains(low, "suma") || strings.Contains(low, "promedio") || strings.Contains(low, "cuenta") || strings.Contains(low, "conteo") || strings.Contains(low, "analiza") || strings.Contains(low, "agrupa")) {
			return Reply{}, false
		}
		f, err := os.Open(path)
		if err != nil {
			return det("📊 "+err.Error(), "data")
		}
		defer f.Close()
		format := strings.TrimPrefix(ext, ".")
		table, err := datatable.Parse(f, format, datatable.ParseOptions{})
		if err != nil {
			return det("📊 "+err.Error(), "data")
		}
		if mm := regexp.MustCompile(`(?i)(suma|promedio|cuenta|conteo)\s+(?:de\s+)?([\p{L}_ ]+?)\s+por\s+([\p{L}_ ]+?)(?:\s+en\s+|\s*$)`).FindStringSubmatch(msg); mm != nil {
			fn := datatable.AggSum
			if strings.Contains(normLow(mm[1]), "promedio") {
				fn = datatable.AggMean
			}
			if strings.Contains(normLow(mm[1]), "cuent") || strings.Contains(normLow(mm[1]), "conteo") {
				fn = datatable.AggCount
			}
			out, err := table.GroupBy([]string{strings.TrimSpace(mm[3])}, datatable.AggSpec{Column: strings.TrimSpace(mm[2]), Func: fn})
			if err != nil {
				return det("📊 "+err.Error()+" Columnas: "+strings.Join(table.Headers(), ", "), "data")
			}
			var b strings.Builder
			fmt.Fprintf(&b, "📊 Plan: %s → agrupar por %s → %s de %s (%d filas de datos sin contar encabezado, 0 tokens)\n", filepath.Base(path), mm[3], mm[1], mm[2], table.NumRows())
			for _, r := range out.Rows {
				vals := []string{}
				for _, v := range r {
					// Totales exactos es-CO (0,3 / 20.050.000),
					// nunca float sucio.
					vals = append(vals, v.DisplayES())
				}
				b.WriteString("• " + strings.Join(vals, " | ") + "\n")
			}
			return det(strings.TrimSpace(b.String()), "data")
		}
		// Total without grouping: "suma kilos en datos.csv" must
		// answer the total, not suggest another phrasing (M-329).
		if mm := regexp.MustCompile(`(?i)(suma|promedio|cuenta|conteo)\s+(?:de\s+)?([\p{L}_ ]+?)(?:\s+en\s+|\s*$)`).FindStringSubmatch(msg); mm != nil {
			col := strings.TrimSpace(mm[2])
			st, err := table.Describe(col)
			if err != nil {
				return det("📊 "+err.Error()+" Columnas: "+strings.Join(table.Headers(), ", "), "data")
			}
			verb := normLow(mm[1])
			val, label := st.Sum, "suma"
			if verb == "promedio" {
				val, label = st.Mean, "promedio"
			}
			if strings.HasPrefix(verb, "cuent") || verb == "conteo" {
				return det(fmt.Sprintf("📊 %s: %d valores numéricos en %s (%d filas de datos sin contar encabezado, 0 tokens).", filepath.Base(path), st.Count, col, table.NumRows()), "data")
			}
			shown := strconv.FormatFloat(val, 'f', -1, 64)
			if label == "suma" && st.SumExact != "" {
				shown = st.SumExact // total exacto es-CO
			} else if d, err := decimalx.ParsePlain(shown); err == nil {
				shown = d.FormatES()
			}
			return det(fmt.Sprintf("📊 %s: %s de %s = %s (%d valores, %d filas de datos sin contar encabezado, 0 tokens).", filepath.Base(path), label, col, shown, st.Count, table.NumRows()), "data")
		}
		if !(strings.Contains(low, "suma") || strings.Contains(low, "promedio") || strings.Contains(low, "analiza") || strings.Contains(low, "agrupa")) {
			return Reply{}, false
		}
		return det(fmt.Sprintf("📊 %s: %d filas de datos sin contar encabezado, columnas %s. Prueba «suma <columna> por <columna> en %s».", filepath.Base(path), table.NumRows(), strings.Join(table.Headers(), ", "), filepath.Base(path)), "data")
	}
	return Reply{}, false
}
