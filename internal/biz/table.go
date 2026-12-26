package biz

// Motor tabular en memoria, determinista y sin dependencias externas
// (solo stdlib Go). Soporta parseo CSV, GroupBy multi-columna con
// sum/avg/min/max/count, InnerJoin/LeftJoin por columna clave y
// retención por cohortes mensuales.

import (
	"fmt"
	"io"
	"math"
	"sort"
	"strconv"
	"strings"
)

// Table representa una tabla en memoria con encabezados y filas de texto.
type Table struct {
	Headers []string
	Rows    [][]string
}

// ParseTableCSV lee un CSV con fila de encabezado y devuelve una Table
// normalizada (filas cortas rellenadas con cadena vacía).
func ParseTableCSV(r io.Reader) (Table, error) {
	rows, err := readCSVRows(r)
	if err != nil {
		return Table{}, err
	}
	if len(rows) == 0 || len(rows[0]) == 0 {
		return Table{}, fmt.Errorf("tabla: CSV sin encabezado")
	}
	headers := make([]string, len(rows[0]))
	for i, h := range rows[0] {
		headers[i] = strings.TrimSpace(h)
		if headers[i] == "" {
			return Table{}, fmt.Errorf("tabla: encabezado vacío en columna %d", i)
		}
	}
	outRows := make([][]string, 0, len(rows)-1)
	for _, row := range rows[1:] {
		norm := make([]string, len(headers))
		for i := 0; i < len(headers) && i < len(row); i++ {
			norm[i] = strings.TrimSpace(row[i])
		}
		outRows = append(outRows, norm)
	}
	return Table{Headers: headers, Rows: outRows}, nil
}

// ColumnIndex devuelve el índice de la columna por nombre exacto o
// normalizado (sin acentos ni distinción de mayúsculas), o -1 si no existe.
func (t Table) ColumnIndex(name string) int {
	want := strings.TrimSpace(name)
	for i, h := range t.Headers {
		if h == want {
			return i
		}
	}
	wantFold := foldHeader(want)
	for i, h := range t.Headers {
		if foldHeader(h) == wantFold {
			return i
		}
	}
	return -1
}

func cellAt(row []string, idx int) string {
	if idx < 0 || idx >= len(row) {
		return ""
	}
	return strings.TrimSpace(row[idx])
}

func formatFloat(v float64) string {
	if v == 0 {
		return "0"
	}
	return strconv.FormatFloat(v, 'f', -1, 64)
}

// ---------------------------------------------------------------------------
// GroupBy
// ---------------------------------------------------------------------------

// AggFunc identifica la función de agregación para GroupBy.
type AggFunc string

const (
	AggSum   AggFunc = "sum"
	AggAvg   AggFunc = "avg"
	AggMin   AggFunc = "min"
	AggMax   AggFunc = "max"
	AggCount AggFunc = "count"
)

// Agg describe una agregación sobre una columna en GroupBy.
// Para AggCount, Column vacío o "*" cuenta todas las filas del grupo;
// si se especifica columna, cuenta solo celdas no vacías.
type Agg struct {
	Column string
	Func   AggFunc
	Alias  string
}

type aggState struct {
	count int
	sum   float64
	min   float64
	max   float64
	has   bool
}

func encodeKey(vals []string) string {
	var b strings.Builder
	for _, v := range vals {
		b.WriteString(strconv.Itoa(len(v)))
		b.WriteByte(':')
		b.WriteString(v)
		b.WriteByte(';')
	}
	return b.String()
}

// GroupBy agrupa las filas por una o más columnas y aplica las
// agregaciones indicadas (sum, avg, min, max, count). El orden de
// los grupos es determinista (primera aparición).
func (t Table) GroupBy(groupCols []string, aggs []Agg) (Table, error) {
	if len(groupCols) == 0 && len(aggs) == 0 {
		return Table{}, fmt.Errorf("groupby: especifica al menos una columna de agrupación o agregación")
	}
	groupIdx := make([]int, len(groupCols))
	headers := make([]string, 0, len(groupCols)+len(aggs))
	for i, col := range groupCols {
		idx := t.ColumnIndex(col)
		if idx < 0 {
			return Table{}, fmt.Errorf("groupby: columna de agrupación no encontrada: %q", col)
		}
		groupIdx[i] = idx
		headers = append(headers, t.Headers[idx])
	}

	type resolvedAgg struct {
		colIdx int
		fn     AggFunc
		all    bool
	}
	resAggs := make([]resolvedAgg, len(aggs))
	for i, a := range aggs {
		fn := AggFunc(strings.ToLower(strings.TrimSpace(string(a.Func))))
		switch fn {
		case AggSum, AggAvg, AggMin, AggMax, AggCount:
		default:
			return Table{}, fmt.Errorf("groupby: función de agregación no soportada: %q", a.Func)
		}
		col := strings.TrimSpace(a.Column)
		ra := resolvedAgg{colIdx: -1, fn: fn}
		if fn == AggCount && (col == "" || col == "*") {
			ra.all = true
		} else {
			idx := t.ColumnIndex(col)
			if idx < 0 {
				return Table{}, fmt.Errorf("groupby: columna de agregación no encontrada: %q", a.Column)
			}
			ra.colIdx = idx
		}
		alias := strings.TrimSpace(a.Alias)
		if alias == "" {
			if ra.all {
				alias = "count"
			} else {
				alias = string(fn) + "_" + t.Headers[ra.colIdx]
			}
		}
		headers = append(headers, alias)
		resAggs[i] = ra
	}

	type groupEntry struct {
		keyVals []string
		states  []aggState
	}
	groups := make(map[string]*groupEntry)
	var order []string

	// Si no hay columnas de agrupación y la tabla está vacía, devolvemos
	// una tabla vacía (no inventamos grupos).
	for rowNum, row := range t.Rows {
		keyVals := make([]string, len(groupIdx))
		for i, idx := range groupIdx {
			keyVals[i] = cellAt(row, idx)
		}
		key := encodeKey(keyVals)
		g, ok := groups[key]
		if !ok {
			g = &groupEntry{
				keyVals: keyVals,
				states:  make([]aggState, len(resAggs)),
			}
			groups[key] = g
			order = append(order, key)
		}
		for i, ra := range resAggs {
			st := &g.states[i]
			if ra.fn == AggCount {
				if ra.all || cellAt(row, ra.colIdx) != "" {
					st.count++
					st.has = true
				}
				continue
			}
			raw := cellAt(row, ra.colIdx)
			if raw == "" {
				continue
			}
			v, err := parseNumber(raw)
			if err != nil || math.IsNaN(v) || math.IsInf(v, 0) {
				return Table{}, fmt.Errorf("groupby: valor numérico inválido %q en fila %d columna %q", raw, rowNum+1, t.Headers[ra.colIdx])
			}
			if !st.has {
				st.min = v
				st.max = v
				st.has = true
			} else {
				if v < st.min {
					st.min = v
				}
				if v > st.max {
					st.max = v
				}
			}
			st.sum += v
			st.count++
		}
	}

	outRows := make([][]string, 0, len(order))
	for _, key := range order {
		g := groups[key]
		out := make([]string, 0, len(headers))
		out = append(out, g.keyVals...)
		for i, ra := range resAggs {
			st := g.states[i]
			if ra.fn == AggCount {
				out = append(out, strconv.Itoa(st.count))
				continue
			}
			if !st.has {
				out = append(out, "")
				continue
			}
			switch ra.fn {
			case AggSum:
				out = append(out, formatFloat(st.sum))
			case AggAvg:
				out = append(out, formatFloat(st.sum/float64(st.count)))
			case AggMin:
				out = append(out, formatFloat(st.min))
			case AggMax:
				out = append(out, formatFloat(st.max))
			}
		}
		outRows = append(outRows, out)
	}
	return Table{Headers: headers, Rows: outRows}, nil
}

// ---------------------------------------------------------------------------
// Joins
// ---------------------------------------------------------------------------

// InnerJoin une dos tablas por clave devolviendo solo las filas con
// coincidencia en ambos lados. Soporta relaciones 1:1, 1:N y M:N.
func (t Table) InnerJoin(right Table, leftKey, rightKey string) (Table, error) {
	return t.join(right, leftKey, rightKey, false)
}

// LeftJoin une dos tablas por clave conservando todas las filas de la
// tabla izquierda y rellenando con vacío cuando no hay coincidencia.
func (t Table) LeftJoin(right Table, leftKey, rightKey string) (Table, error) {
	return t.join(right, leftKey, rightKey, true)
}

func (t Table) join(right Table, leftKey, rightKey string, keepUnmatched bool) (Table, error) {
	op := "inner_join"
	if keepUnmatched {
		op = "left_join"
	}
	lIdx := t.ColumnIndex(leftKey)
	if lIdx < 0 {
		return Table{}, fmt.Errorf("%s: columna clave izquierda no encontrada: %q", op, leftKey)
	}
	rIdx := right.ColumnIndex(rightKey)
	if rIdx < 0 {
		return Table{}, fmt.Errorf("%s: columna clave derecha no encontrada: %q", op, rightKey)
	}

	seen := make(map[string]bool, len(t.Headers))
	headers := make([]string, 0, len(t.Headers)+len(right.Headers))
	for _, h := range t.Headers {
		headers = append(headers, h)
		seen[foldHeader(h)] = true
	}
	rightKeep := make([]int, 0, len(right.Headers))
	for i, h := range right.Headers {
		if i == rIdx {
			continue
		}
		name := h
		if seen[foldHeader(name)] {
			name = name + "_right"
			for seen[foldHeader(name)] {
				name = name + "_right"
			}
		}
		seen[foldHeader(name)] = true
		headers = append(headers, name)
		rightKeep = append(rightKeep, i)
	}

	index := make(map[string][][]string, len(right.Rows))
	for _, rRow := range right.Rows {
		k := cellAt(rRow, rIdx)
		index[k] = append(index[k], rRow)
	}

	outRows := make([][]string, 0, len(t.Rows))
	for _, lRow := range t.Rows {
		k := cellAt(lRow, lIdx)
		matches := index[k]
		if len(matches) == 0 {
			if keepUnmatched {
				combined := make([]string, len(headers))
				for i := 0; i < len(t.Headers); i++ {
					combined[i] = cellAt(lRow, i)
				}
				outRows = append(outRows, combined)
			}
			continue
		}
		for _, rRow := range matches {
			combined := make([]string, len(headers))
			for i := 0; i < len(t.Headers); i++ {
				combined[i] = cellAt(lRow, i)
			}
			offset := len(t.Headers)
			for j, col := range rightKeep {
				combined[offset+j] = cellAt(rRow, col)
			}
			outRows = append(outRows, combined)
		}
	}
	return Table{Headers: headers, Rows: outRows}, nil
}

// ---------------------------------------------------------------------------
// Retención por cohortes mensuales
// ---------------------------------------------------------------------------

// CohortRow es una fila de la matriz de retención mensual.
// Size es el número de clientes únicos de la cohorte (mes 0).
// Counts y Retention tienen longitud (últimoMes - mesCohorte + 1).
type CohortRow struct {
	Cohort    string    // "YYYY-MM"
	Size      int       // clientes únicos en el mes 0
	Counts    []int     // clientes activos en mes +0, +1, ...
	Retention []float64 // porcentaje [0, 100] en mes +0, +1, ...
}

// CohortResult agrupa la matriz de cohortes ordenada cronológicamente.
type CohortResult struct {
	MaxPeriod int
	Rows      []CohortRow
}

// ToTable convierte la matriz de retención en una Table con porcentajes
// formateados (cohort, size, m0, m1, ...).
func (cr CohortResult) ToTable() Table {
	headers := make([]string, 0, cr.MaxPeriod+3)
	headers = append(headers, "cohort", "size")
	for m := 0; m <= cr.MaxPeriod; m++ {
		headers = append(headers, "m"+strconv.Itoa(m))
	}
	rows := make([][]string, 0, len(cr.Rows))
	for _, r := range cr.Rows {
		row := make([]string, len(headers))
		row[0] = r.Cohort
		row[1] = strconv.Itoa(r.Size)
		for m, pct := range r.Retention {
			row[2+m] = strconv.FormatFloat(pct, 'f', 1, 64)
		}
		rows = append(rows, row)
	}
	return Table{Headers: headers, Rows: rows}
}

func monthKey(year, month int) int {
	return year*12 + (month - 1)
}

func formatMonthKey(mk int) string {
	y := mk / 12
	m := mk%12 + 1
	return fmt.Sprintf("%04d-%02d", y, m)
}

// CohortRetention calcula la matriz de retención mensual a partir de
// una Table especificando las columnas de cliente y fecha. Las filas
// con cliente vacío o fecha inválida se cuentan y reportan en skipped.
func CohortRetention(t Table, customerCol, dateCol string) (CohortResult, int, error) {
	cIdx := t.ColumnIndex(customerCol)
	if cIdx < 0 {
		return CohortResult{}, 0, fmt.Errorf("cohortes: columna de cliente no encontrada: %q", customerCol)
	}
	dIdx := t.ColumnIndex(dateCol)
	if dIdx < 0 {
		return CohortResult{}, 0, fmt.Errorf("cohortes: columna de fecha no encontrada: %q", dateCol)
	}

	firstMonth := map[string]int{}
	active := map[string]map[int]bool{}
	minMonth := math.MaxInt
	maxMonth := math.MinInt
	skipped := 0
	valid := 0

	for _, row := range t.Rows {
		cust := cellAt(row, cIdx)
		dateStr := cellAt(row, dIdx)
		if cust == "" || dateStr == "" {
			skipped++
			continue
		}
		dt, err := parseDate(dateStr)
		if err != nil {
			skipped++
			continue
		}
		mk := monthKey(dt.Year(), int(dt.Month()))
		valid++
		if mk < minMonth {
			minMonth = mk
		}
		if mk > maxMonth {
			maxMonth = mk
		}
		if prev, ok := firstMonth[cust]; !ok || mk < prev {
			firstMonth[cust] = mk
		}
		months := active[cust]
		if months == nil {
			months = map[int]bool{}
			active[cust] = months
		}
		months[mk] = true
	}

	if valid == 0 {
		return CohortResult{}, skipped, fmt.Errorf("cohortes: no se encontró ninguna fila cliente,fecha válida")
	}

	cohortCounts := map[int][]int{}
	cohortSize := map[int]int{}
	maxPeriod := 0

	for cust, cohortMK := range firstMonth {
		span := maxMonth - cohortMK
		if span > maxPeriod {
			maxPeriod = span
		}
		counts, ok := cohortCounts[cohortMK]
		if !ok {
			counts = make([]int, span+1)
			cohortCounts[cohortMK] = counts
		}
		cohortSize[cohortMK]++
		for mk := range active[cust] {
			offset := mk - cohortMK
			if offset >= 0 && offset < len(counts) {
				counts[offset]++
			}
		}
	}

	keys := make([]int, 0, len(cohortSize))
	for mk := range cohortSize {
		keys = append(keys, mk)
	}
	sort.Ints(keys)

	rows := make([]CohortRow, 0, len(keys))
	for _, mk := range keys {
		size := cohortSize[mk]
		counts := cohortCounts[mk]
		ret := make([]float64, len(counts))
		for i, c := range counts {
			ret[i] = float64(c) / float64(size) * 100
		}
		rows = append(rows, CohortRow{
			Cohort:    formatMonthKey(mk),
			Size:      size,
			Counts:    counts,
			Retention: ret,
		})
	}
	return CohortResult{MaxPeriod: maxPeriod, Rows: rows}, skipped, nil
}

// CohortRetentionCSV lee un CSV con columnas cliente,fecha (con o sin
// encabezado; nombres flexibles: cliente/customer/nombre/usuario/user y
// fecha/date/dia) y devuelve la matriz de retención mensual.
func CohortRetentionCSV(r io.Reader) (CohortResult, int, error) {
	rawRows, err := readCSVRows(r)
	if err != nil {
		return CohortResult{}, 0, err
	}
	if len(rawRows) == 0 {
		return CohortResult{}, 0, fmt.Errorf("csv: sin filas")
	}
	colCust, colDate := 0, 1
	start := 0
	isHeader := false
	for i, h := range rawRows[0] {
		switch foldHeader(h) {
		case "cliente", "customer", "nombre", "usuario", "user":
			colCust, isHeader = i, true
		case "fecha", "date", "dia":
			colDate, isHeader = i, true
		}
	}
	if isHeader {
		start = 1
	}
	headers := []string{"customer", "date"}
	rows := make([][]string, 0, len(rawRows)-start)
	for _, rr := range rawRows[start:] {
		rows = append(rows, []string{cellAt(rr, colCust), cellAt(rr, colDate)})
	}
	return CohortRetention(Table{Headers: headers, Rows: rows}, "customer", "date")
}
