package tools

import (
	"encoding/csv"
	"errors"
	"fmt"
	"sort"
	"strings"
)

type SimpleTable struct {
	Headers []string
	Rows    [][]string
}

func ParseCSVTable(raw string) (SimpleTable, error) {
	clean := strings.TrimSpace(raw)
	if clean == "" {
		return SimpleTable{}, errors.New("tabla vacía")
	}
	comma := ','
	firstLine := strings.SplitN(clean, "\n", 2)[0]
	if strings.Count(firstLine, ";") > strings.Count(firstLine, ",") {
		comma = ';'
	} else if strings.Count(firstLine, "\t") > strings.Count(firstLine, ",") {
		comma = '\t'
	}

	r := csv.NewReader(strings.NewReader(clean))
	r.Comma = comma
	r.TrimLeadingSpace = true
	recs, err := r.ReadAll()
	if err != nil {
		return SimpleTable{}, err
	}
	if len(recs) < 2 {
		return SimpleTable{}, errors.New("se requieren encabezados y al menos una fila de datos")
	}
	return SimpleTable{Headers: recs[0], Rows: recs[1:]}, nil
}

func (t SimpleTable) ColIndex(name string) int {
	target := strings.ToLower(strings.TrimSpace(name))
	for i, h := range t.Headers {
		if strings.ToLower(strings.TrimSpace(h)) == target {
			return i
		}
	}
	return -1
}

func (t SimpleTable) NumericColumn(colName string) ([]float64, error) {
	idx := t.ColIndex(colName)
	if idx == -1 {
		return nil, fmt.Errorf("columna %q no encontrada (disponibles: %v)", colName, t.Headers)
	}
	var vals []float64
	for _, r := range t.Rows {
		if idx < len(r) {
			if f, err := ParseFlexibleNumber(r[idx]); err == nil {
				vals = append(vals, f)
			}
		}
	}
	if len(vals) == 0 {
		return nil, fmt.Errorf("la columna %q no contiene valores numéricos", colName)
	}
	return vals, nil
}

func (t SimpleTable) DeduplicateBy(colName string) (SimpleTable, int, error) {
	idx := t.ColIndex(colName)
	if idx == -1 {
		return SimpleTable{}, 0, fmt.Errorf("columna %q no encontrada", colName)
	}
	seen := make(map[string]bool)
	var kept [][]string
	removed := 0
	for _, r := range t.Rows {
		key := ""
		if idx < len(r) {
			key = strings.TrimSpace(r[idx])
		}
		if seen[key] {
			removed++
			continue
		}
		seen[key] = true
		kept = append(kept, r)
	}
	return SimpleTable{Headers: t.Headers, Rows: kept}, removed, nil
}

func (t SimpleTable) GroupSum(groupCol, valCol string) (map[string]float64, error) {
	gi := t.ColIndex(groupCol)
	vi := t.ColIndex(valCol)
	if gi == -1 || vi == -1 {
		return nil, fmt.Errorf("columna no encontrada (disponibles: %v)", t.Headers)
	}
	acc := make(map[string]float64)
	for _, row := range t.Rows {
		if gi >= len(row) || vi >= len(row) {
			continue
		}
		key := strings.TrimSpace(row[gi])
		val, err := ParseFlexibleNumber(row[vi])
		if err != nil {
			continue
		}
		acc[key] += val
	}
	return acc, nil
}

func (t SimpleTable) Profile() string {
	var b strings.Builder
	fmt.Fprintf(&b, "Resultado — Perfil de tabla (%d filas × %d columnas):\n", len(t.Rows), len(t.Headers))
	for cIdx, h := range t.Headers {
		nulls := 0
		unique := make(map[string]bool)
		var nums []float64
		for _, r := range t.Rows {
			if cIdx >= len(r) || strings.TrimSpace(r[cIdx]) == "" {
				nulls++
				continue
			}
			v := strings.TrimSpace(r[cIdx])
			unique[v] = true
			if f, err := ParseFlexibleNumber(v); err == nil {
				nums = append(nums, f)
			}
		}
		if len(nums) > 0 && len(nums) == len(t.Rows)-nulls {
			st, _ := ComputeSeriesStats(nums)
			fmt.Fprintf(&b, "• %s [Numérica]: únicos=%d, vacíos=%d, suma=%s, media=%s, mín=%s, máx=%s\n",
				h, len(unique), nulls, FormatFloatClean(st.Sum, 2), FormatFloatClean(st.Mean, 2),
				FormatFloatClean(st.Min, 2), FormatFloatClean(st.Max, 2))
		} else {
			fmt.Fprintf(&b, "• %s [Texto]: únicos=%d, vacíos=%d\n", h, len(unique), nulls)
		}
	}
	return strings.TrimRight(b.String(), "\n")
}

func RunTableQuery(input string) (string, bool) {
	low := strings.ToLower(strings.TrimSpace(input))
	if !strings.Contains(low, "perfilar tabla") && !strings.Contains(low, "perfila tabla") &&
		!strings.Contains(low, "agrupa tabla") && !strings.Contains(low, "estadistica columna") &&
		!strings.Contains(low, "estadística columna") {
		return "", false
	}
	idx := strings.Index(input, ":")
	if idx == -1 {
		return "Pega los datos CSV después de ':' (ejemplo: perfilar tabla:\nciudad,venta\nBogota,100\nCali,200).", true
	}
	tbl, err := ParseCSVTable(input[idx+1:])
	if err != nil {
		return "Error leyendo tabla: " + err.Error(), true
	}
	if strings.Contains(low, "perfil") {
		return tbl.Profile(), true
	}

	// Encadenamiento multi-paso: estadística completa sobre una columna de la tabla
	if strings.Contains(low, "columna ") {
		header := low[:idx]
		pCol := strings.Index(header, "columna ")
		colName := strings.TrimSpace(header[pCol+8:])
		vals, err := tbl.NumericColumn(colName)
		if err != nil {
			return "Error: " + err.Error(), true
		}
		st, err := ComputeSeriesStats(vals)
		if err != nil {
			return "Error: " + err.Error(), true
		}
		return FormatSeriesStatsReport("Estadística columna '"+colName+"'", st), true
	}

	header := low[:idx]
	pPor := strings.Index(header, "por ")
	pSuma := strings.Index(header, "suma ")
	if pPor == -1 || pSuma == -1 || pSuma <= pPor {
		return "Especifica 'agrupa tabla por <columna> suma <columna>:\\n<csv>'.", true
	}
	gCol := strings.TrimSpace(header[pPor+4 : pSuma])
	vCol := strings.TrimSpace(header[pSuma+5:])
	res, err := tbl.GroupSum(gCol, vCol)
	if err != nil {
		return "Error: " + err.Error(), true
	}
	var keys []string
	for k := range res {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	var b strings.Builder
	fmt.Fprintf(&b, "Resultado — Agrupación por '%s' (suma de '%s'):\n", gCol, vCol)
	for _, k := range keys {
		fmt.Fprintf(&b, "• %s: %s\n", k, FormatFloatClean(res[k], 4))
	}
	return strings.TrimRight(b.String(), "\n"), true
}
