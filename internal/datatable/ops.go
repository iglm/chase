package datatable

import (
	"fmt"
	"math"
	"sort"
	"strings"

	"github.com/iglm/chase/internal/decimalx"
)

// Select returns a table with only the named columns, in that order.
func (t *Table) Select(columns ...string) (*Table, error) {
	if len(columns) == 0 {
		return nil, fmt.Errorf("%w: seleccione al menos una columna", ErrInvalid)
	}
	idx := make([]int, len(columns))
	headers := make([]string, len(columns))
	for i, name := range columns {
		j, err := t.ColumnIndex(name)
		if err != nil {
			return nil, err
		}
		idx[i] = j
		headers[i] = t.Columns[j].Name
	}
	rows := make([][]Value, len(t.Rows))
	for i, row := range t.Rows {
		out := make([]Value, len(idx))
		for j, k := range idx {
			out[j] = row[k]
		}
		rows[i] = out
	}
	return newTable(headers, rows, t.Limits(), nil), nil
}

// Limit returns at most n rows (n <= 0 returns an empty table with
// the same columns; n beyond the row count returns everything).
func (t *Table) Limit(n int) (*Table, error) {
	if err := t.check(); err != nil {
		return nil, err
	}
	if n < 0 {
		n = 0
	}
	if n > len(t.Rows) {
		n = len(t.Rows)
	}
	rows := make([][]Value, n)
	for i := 0; i < n; i++ {
		rows[i] = append([]Value(nil), t.Rows[i]...)
	}
	return newTable(t.Headers(), rows, t.Limits(), nil), nil
}

// SortBy returns the table sorted by one column, stable, with nulls
// last in both directions (a missing price is not the cheapest).
func (t *Table) SortBy(column string, descending bool) (*Table, error) {
	idx, err := t.ColumnIndex(column)
	if err != nil {
		return nil, err
	}
	rows := make([][]Value, len(t.Rows))
	for i, row := range t.Rows {
		rows[i] = append([]Value(nil), row...)
	}
	sort.SliceStable(rows, func(i, j int) bool {
		a, b := rows[i][idx], rows[j][idx]
		if a.IsNull() || b.IsNull() {
			return compareNullable(a, b) < 0
		}
		c := compareValues(a, b)
		if descending {
			return c > 0
		}
		return c < 0
	})
	return newTable(t.Headers(), rows, t.Limits(), nil), nil
}

// Op is a filter comparison operator.
type Op string

const (
	OpEq         Op = "="
	OpNe         Op = "!="
	OpGt         Op = ">"
	OpGe         Op = ">="
	OpLt         Op = "<"
	OpLe         Op = "<="
	OpContains   Op = "contiene"
	OpStartsWith Op = "empieza"
	OpIsNull     Op = "es_nulo"
	OpNotNull    Op = "no_nulo"
	OpIn         Op = "en"
)

// Condition is one filter test. Value is raw text run through the
// same inference as cells, so "1.234,5" compares numerically against
// a numeric column and "02/01/2026" chronologically against dates.
// For OpIn, Values holds the candidate list. Text comparisons
// ignore case and accents.
type Condition struct {
	Column string
	Op     Op
	Value  string
	Values []string
}

type compiledCondition struct {
	idx    int
	op     Op
	value  Value
	values []Value
}

func (t *Table) compile(conds []Condition) ([]compiledCondition, error) {
	out := make([]compiledCondition, len(conds))
	for i, c := range conds {
		idx, err := t.ColumnIndex(c.Column)
		if err != nil {
			return nil, err
		}
		cc := compiledCondition{idx: idx, op: c.Op, value: Infer(c.Value)}
		switch c.Op {
		case OpEq, OpNe, OpGt, OpGe, OpLt, OpLe, OpContains, OpStartsWith, OpIsNull, OpNotNull:
		case OpIn:
			if len(c.Values) == 0 {
				return nil, fmt.Errorf("%w: la condición 'en' necesita valores", ErrInvalid)
			}
			for _, v := range c.Values {
				cc.values = append(cc.values, Infer(v))
			}
		default:
			return nil, fmt.Errorf("%w: operador %q no soportado", ErrInvalid, string(c.Op))
		}
		out[i] = cc
	}
	return out, nil
}

// match evaluates one condition. SQL-like null semantics: every
// comparison against a null cell is false, including "!=", except
// es_nulo/no_nulo. Equality uses the canonical key, so numbers,
// dates and accent/case variants of text match across spellings.
func (cc compiledCondition) match(cell Value) bool {
	switch cc.op {
	case OpIsNull:
		return cell.IsNull()
	case OpNotNull:
		return !cell.IsNull()
	}
	if cell.IsNull() {
		return false
	}
	switch cc.op {
	case OpEq:
		return canonicalKey(cell) == canonicalKey(cc.value)
	case OpNe:
		return canonicalKey(cell) != canonicalKey(cc.value)
	case OpGt:
		return compareValues(cell, cc.value) > 0
	case OpGe:
		return compareValues(cell, cc.value) >= 0
	case OpLt:
		return compareValues(cell, cc.value) < 0
	case OpLe:
		return compareValues(cell, cc.value) <= 0
	case OpContains:
		return strings.Contains(normalizeText(cell.Display()), normalizeText(cc.value.Display()))
	case OpStartsWith:
		return strings.HasPrefix(normalizeText(cell.Display()), normalizeText(cc.value.Display()))
	case OpIn:
		key := canonicalKey(cell)
		for _, v := range cc.values {
			if canonicalKey(v) == key {
				return true
			}
		}
		return false
	}
	return false
}

// Filter returns rows matching ALL conditions (AND). No conditions
// returns a copy of the whole table.
func (t *Table) Filter(conds ...Condition) (*Table, error) {
	return t.filter(conds, true)
}

// FilterAny returns rows matching ANY condition (OR).
func (t *Table) FilterAny(conds ...Condition) (*Table, error) {
	return t.filter(conds, false)
}

func (t *Table) filter(conds []Condition, all bool) (*Table, error) {
	compiled, err := t.compile(conds)
	if err != nil {
		return nil, err
	}
	var rows [][]Value
	for _, row := range t.Rows {
		keep := all
		for _, cc := range compiled {
			m := cc.match(row[cc.idx])
			if all && !m {
				keep = false
				break
			}
			if !all && m {
				keep = true
				break
			}
		}
		if keep {
			rows = append(rows, append([]Value(nil), row...))
		}
	}
	if rows == nil {
		rows = [][]Value{}
	}
	return newTable(t.Headers(), rows, t.Limits(), nil), nil
}

// AggFunc is a group-by / pivot aggregation.
type AggFunc string

const (
	AggSum   AggFunc = "suma"
	AggMean  AggFunc = "promedio"
	AggCount AggFunc = "conteo"
	AggMin   AggFunc = "min"
	AggMax   AggFunc = "max"
)

// AggSpec aggregates one column. For AggCount, an empty Column
// counts rows in the group and a named column counts its non-null
// cells. As names the output column; empty gets "suma_<columna>"
// style names. Sum/mean/min/max ignore null and non-numeric cells
// and yield null (not 0) when a group has no numeric value at all,
// so "no data" never masquerades as zero.
type AggSpec struct {
	Column string
	Func   AggFunc
	As     string
}

type accumulator struct {
	spec AggSpec
	idx  int // -1 = count rows
	sum  float64
	// exactSum accumulates cell.Exact in decimalx; exactN counts
	// cells that carried it. The sum result is exact only when
	// exactN == n (every contributing cell parsed exactly).
	exactSum decimalx.Decimal
	exactN   int
	mean     float64 // incremental, so promedio survives sum overflow
	n        int     // numeric values seen (or non-null for count)
	rows     int
	min      float64
	max      float64
	hasMM    bool
}

func (a *accumulator) add(row []Value) error {
	a.rows++
	if a.idx < 0 {
		return nil
	}
	cell := row[a.idx]
	if a.spec.Func == AggCount {
		if !cell.IsNull() {
			a.n++
		}
		return nil
	}
	if cell.Kind != KindNumber {
		return nil
	}
	a.n++
	a.sum += cell.Num
	if cell.Exact != "" {
		if d, err := decimalx.ParsePlain(cell.Exact); err == nil {
			a.exactSum = a.exactSum.Add(d)
			a.exactN++
		}
	}
	a.mean += (cell.Num - a.mean) / float64(a.n)
	if a.spec.Func == AggSum && (math.IsInf(a.sum, 0) || math.IsNaN(a.sum)) {
		return fmt.Errorf("%w: sumando la columna %q", ErrOverflow, a.spec.Column)
	}
	if !a.hasMM || cell.Num < a.min {
		a.min = cell.Num
	}
	if !a.hasMM || cell.Num > a.max {
		a.max = cell.Num
	}
	a.hasMM = true
	return nil
}

func (a *accumulator) result() Value {
	switch a.spec.Func {
	case AggCount:
		if a.idx < 0 {
			return Number(float64(a.rows))
		}
		return Number(float64(a.n))
	case AggSum:
		if a.n == 0 {
			return Null()
		}
		v := Number(a.sum)
		if a.exactN == a.n {
			v.Exact = a.exactSum.String()
		}
		return v
	case AggMean:
		if a.n == 0 {
			return Null()
		}
		return Number(a.mean)
	case AggMin:
		if !a.hasMM {
			return Null()
		}
		return Number(a.min)
	case AggMax:
		if !a.hasMM {
			return Null()
		}
		return Number(a.max)
	}
	return Null()
}

func (t *Table) compileAggs(aggs []AggSpec) ([]accumulator, []string, error) {
	if len(aggs) == 0 {
		return nil, nil, fmt.Errorf("%w: se necesita al menos una agregación", ErrInvalid)
	}
	accs := make([]accumulator, len(aggs))
	names := make([]string, len(aggs))
	for i, spec := range aggs {
		switch spec.Func {
		case AggSum, AggMean, AggCount, AggMin, AggMax:
		default:
			return nil, nil, fmt.Errorf("%w: agregación %q no soportada (suma, promedio, conteo, min, max)", ErrInvalid, string(spec.Func))
		}
		idx := -1
		if spec.Column != "" {
			j, err := t.ColumnIndex(spec.Column)
			if err != nil {
				return nil, nil, err
			}
			idx = j
		} else if spec.Func != AggCount {
			return nil, nil, fmt.Errorf("%w: la agregación %q necesita una columna", ErrInvalid, string(spec.Func))
		}
		accs[i] = accumulator{spec: spec, idx: idx}
		name := strings.TrimSpace(spec.As)
		if name == "" {
			if spec.Column == "" {
				name = string(spec.Func)
			} else {
				name = string(spec.Func) + "_" + t.Columns[idx].Name
			}
		}
		names[i] = name
	}
	return accs, names, nil
}

// GroupBy aggregates rows by one or more key columns. Null keys form
// their own group. Output is sorted by the keys (typed order, nulls
// last) and bounded by Limits.MaxGroups.
func (t *Table) GroupBy(keys []string, aggs ...AggSpec) (*Table, error) {
	if len(keys) == 0 {
		return nil, fmt.Errorf("%w: group-by necesita al menos una columna llave", ErrInvalid)
	}
	keyIdx := make([]int, len(keys))
	keyNames := make([]string, len(keys))
	for i, k := range keys {
		j, err := t.ColumnIndex(k)
		if err != nil {
			return nil, err
		}
		keyIdx[i] = j
		keyNames[i] = t.Columns[j].Name
	}
	proto, aggNames, err := t.compileAggs(aggs)
	if err != nil {
		return nil, err
	}
	lim := t.Limits()
	type group struct {
		keyVals []Value
		accs    []accumulator
	}
	groups := map[string]*group{}
	var order []*group
	for _, row := range t.Rows {
		parts := make([]string, len(keyIdx))
		keyVals := make([]Value, len(keyIdx))
		for i, j := range keyIdx {
			keyVals[i] = row[j]
			parts[i] = canonicalKey(row[j])
		}
		id := strings.Join(parts, "\x1f")
		g, ok := groups[id]
		if !ok {
			if len(groups) >= lim.MaxGroups {
				return nil, fmt.Errorf("%w: más de %d grupos", ErrTooLarge, lim.MaxGroups)
			}
			g = &group{keyVals: keyVals, accs: append([]accumulator(nil), proto...)}
			groups[id] = g
			order = append(order, g)
		}
		for i := range g.accs {
			if err := g.accs[i].add(row); err != nil {
				return nil, err
			}
		}
	}
	sort.SliceStable(order, func(i, j int) bool {
		for k := range keyIdx {
			if c := compareNullable(order[i].keyVals[k], order[j].keyVals[k]); c != 0 {
				return c < 0
			}
		}
		return false
	})
	headers, _ := uniqueHeaders(append(append([]string(nil), keyNames...), aggNames...))
	rows := make([][]Value, len(order))
	for i, g := range order {
		row := append([]Value(nil), g.keyVals...)
		for j := range g.accs {
			row = append(row, g.accs[j].result())
		}
		rows[i] = row
	}
	return newTable(headers, rows, lim, nil), nil
}

// Pivot cross-tabulates: one output row per distinct rowKey value,
// one column per distinct colKey value, cells aggregated from
// valueCol (empty valueCol only makes sense with AggCount). Missing
// combinations are null, not zero. Row/column values sort in typed
// order with nulls last; a null column key is headed "(vacío)".
func (t *Table) Pivot(rowKey, colKey, valueCol string, agg AggFunc) (*Table, error) {
	rowIdx, err := t.ColumnIndex(rowKey)
	if err != nil {
		return nil, err
	}
	colIdx, err := t.ColumnIndex(colKey)
	if err != nil {
		return nil, err
	}
	proto, _, err := t.compileAggs([]AggSpec{{Column: valueCol, Func: agg}})
	if err != nil {
		return nil, err
	}
	lim := t.Limits()
	rowVals := map[string]Value{}
	colVals := map[string]Value{}
	cells := map[string]*accumulator{} // rowID \x1f colID
	for _, row := range t.Rows {
		rk, ck := canonicalKey(row[rowIdx]), canonicalKey(row[colIdx])
		if _, ok := rowVals[rk]; !ok {
			if len(rowVals) >= lim.MaxGroups {
				return nil, fmt.Errorf("%w: más de %d filas en el pivot", ErrTooLarge, lim.MaxGroups)
			}
			rowVals[rk] = row[rowIdx]
		}
		if _, ok := colVals[ck]; !ok {
			if len(colVals) >= lim.MaxPivotCols {
				return nil, fmt.Errorf("%w: más de %d columnas en el pivot", ErrTooLarge, lim.MaxPivotCols)
			}
			colVals[ck] = row[colIdx]
		}
		id := rk + "\x1f" + ck
		acc, ok := cells[id]
		if !ok {
			fresh := proto[0]
			acc = &fresh
			cells[id] = acc
		}
		if err := acc.add(row); err != nil {
			return nil, err
		}
	}
	sortedKeys := func(m map[string]Value) []string {
		keys := make([]string, 0, len(m))
		for k := range m {
			keys = append(keys, k)
		}
		sort.Slice(keys, func(i, j int) bool {
			return compareNullable(m[keys[i]], m[keys[j]]) < 0
		})
		return keys
	}
	rKeys, cKeys := sortedKeys(rowVals), sortedKeys(colVals)
	headers := []string{t.Columns[rowIdx].Name}
	for _, ck := range cKeys {
		name := colVals[ck].Display()
		if strings.TrimSpace(name) == "" {
			name = "(vacío)"
		}
		headers = append(headers, name)
	}
	headers, _ = uniqueHeaders(headers)
	rows := make([][]Value, len(rKeys))
	for i, rk := range rKeys {
		row := make([]Value, 0, len(cKeys)+1)
		row = append(row, rowVals[rk])
		for _, ck := range cKeys {
			if acc, ok := cells[rk+"\x1f"+ck]; ok {
				row = append(row, acc.result())
			} else {
				row = append(row, Null())
			}
		}
		rows[i] = row
	}
	return newTable(headers, rows, lim, nil), nil
}

// JoinType selects which unmatched rows survive a join.
type JoinType string

const (
	JoinInner JoinType = "inner"
	JoinLeft  JoinType = "left"
	JoinRight JoinType = "right"
	JoinFull  JoinType = "full"
)

// JoinReport accounts for every input row, especially the orphans:
// rows whose key found no partner. Orphan key lists hold distinct
// display values, sorted, capped at 1000 entries (OrphansTruncated
// says whether the cap cut anything; the row counts stay exact).
type JoinReport struct {
	LeftRows, RightRows, OutputRows int
	MatchedLeftRows                 int // left rows with >= 1 partner
	MatchedRightRows                int
	LeftOrphanRows                  int
	RightOrphanRows                 int
	LeftOrphanKeys                  []string
	RightOrphanKeys                 []string
	OrphansTruncated                bool
}

const maxOrphanKeysListed = 1000

// Join combines two tables on key equality (canonical keys: numbers
// and dates match across spellings, text ignores case/accents, null
// keys never match). Many-to-many matches multiply rows but the
// output is bounded by MaxRows and fails instead of exploding.
// When both key columns share a name the right copy is dropped;
// other right columns colliding with left names get a "_der" suffix.
func (t *Table) Join(other *Table, leftKey, rightKey string, how JoinType) (*Table, *JoinReport, error) {
	if other == nil {
		return nil, nil, fmt.Errorf("%w: tabla derecha nula", ErrInvalid)
	}
	switch how {
	case JoinInner, JoinLeft, JoinRight, JoinFull:
	default:
		return nil, nil, fmt.Errorf("%w: tipo de join %q no soportado (inner, left, right, full)", ErrInvalid, string(how))
	}
	li, err := t.ColumnIndex(leftKey)
	if err != nil {
		return nil, nil, err
	}
	ri, err := other.ColumnIndex(rightKey)
	if err != nil {
		return nil, nil, err
	}
	lim := t.Limits()
	if other.Limits().MaxRows < lim.MaxRows {
		lim.MaxRows = other.Limits().MaxRows
	}
	sameKeyName := normalizeText(t.Columns[li].Name) == normalizeText(other.Columns[ri].Name)

	// Output layout: all left columns, then right columns (minus a
	// same-named key), renaming collisions with _der, _der2...
	headers := t.Headers()
	used := map[string]bool{}
	for _, h := range headers {
		used[normalizeText(h)] = true
	}
	var rightCols []int
	for j, c := range other.Columns {
		if j == ri && sameKeyName {
			continue
		}
		name := c.Name
		if used[normalizeText(name)] {
			name = c.Name + "_der"
			for n := 2; used[normalizeText(name)]; n++ {
				name = fmt.Sprintf("%s_der%d", c.Name, n)
			}
		}
		used[normalizeText(name)] = true
		headers = append(headers, name)
		rightCols = append(rightCols, j)
	}
	if len(headers) > lim.MaxColumns {
		return nil, nil, fmt.Errorf("%w: el join daría %d columnas (máximo %d)", ErrTooLarge, len(headers), lim.MaxColumns)
	}

	rightByKey := map[string][]int{}
	for j, row := range other.Rows {
		if row[ri].IsNull() {
			continue
		}
		key := canonicalKey(row[ri])
		rightByKey[key] = append(rightByKey[key], j)
	}
	report := &JoinReport{LeftRows: len(t.Rows), RightRows: len(other.Rows)}
	rightMatched := make([]bool, len(other.Rows))
	leftOrphanKeys := map[string]string{}
	rightOrphanKeys := map[string]string{}
	var rows [][]Value
	appendRow := func(left []Value, right []Value) error {
		if len(rows) >= lim.MaxRows {
			return fmt.Errorf("%w: el join daría más de %d filas (¿llaves duplicadas en ambos lados?)", ErrTooLarge, lim.MaxRows)
		}
		row := make([]Value, 0, len(headers))
		if left != nil {
			row = append(row, left...)
		} else {
			for range t.Columns {
				row = append(row, Null())
			}
			// Fill a same-named key from the right side so full/right
			// joins do not lose the orphan's identity.
			if sameKeyName && right != nil {
				row[li] = right[ri]
			}
		}
		for _, j := range rightCols {
			if right != nil {
				row = append(row, right[j])
			} else {
				row = append(row, Null())
			}
		}
		rows = append(rows, row)
		return nil
	}
	for _, left := range t.Rows {
		var partners []int
		if !left[li].IsNull() {
			partners = rightByKey[canonicalKey(left[li])]
		}
		if len(partners) == 0 {
			report.LeftOrphanRows++
			leftOrphanKeys[canonicalKey(left[li])] = left[li].Display()
			if how == JoinLeft || how == JoinFull {
				if err := appendRow(left, nil); err != nil {
					return nil, nil, err
				}
			}
			continue
		}
		report.MatchedLeftRows++
		for _, j := range partners {
			rightMatched[j] = true
			if err := appendRow(left, other.Rows[j]); err != nil {
				return nil, nil, err
			}
		}
	}
	for j, right := range other.Rows {
		if rightMatched[j] {
			report.MatchedRightRows++
			continue
		}
		report.RightOrphanRows++
		rightOrphanKeys[canonicalKey(right[ri])] = right[ri].Display()
		if how == JoinRight || how == JoinFull {
			if err := appendRow(nil, right); err != nil {
				return nil, nil, err
			}
		}
	}
	report.OutputRows = len(rows)
	report.LeftOrphanKeys, report.OrphansTruncated = sortedOrphanKeys(leftOrphanKeys)
	var truncRight bool
	report.RightOrphanKeys, truncRight = sortedOrphanKeys(rightOrphanKeys)
	report.OrphansTruncated = report.OrphansTruncated || truncRight
	if rows == nil {
		rows = [][]Value{}
	}
	return newTable(headers, rows, lim, nil), report, nil
}

func sortedOrphanKeys(m map[string]string) ([]string, bool) {
	keys := make([]string, 0, len(m))
	for _, display := range m {
		keys = append(keys, display)
	}
	sort.Strings(keys)
	if len(keys) > maxOrphanKeysListed {
		return keys[:maxOrphanKeysListed], true
	}
	if keys == nil {
		keys = []string{}
	}
	return keys, false
}

// CleanOptions controls Clean. The zero value trims text cells,
// re-infers them (so " 1.234,5 " becomes a number) and drops fully
// empty rows.
type CleanOptions struct {
	KeepEmptyRows    bool
	DropEmptyColumns bool // drop columns that are entirely null
}

// CleanReport counts what Clean changed.
type CleanReport struct {
	EmptyRowsDropped    int
	EmptyColumnsDropped []string
	CellsRetyped        int // text cells that became number/date/bool/null
}

// Clean trims and re-infers text cells and drops empty rows (and
// optionally all-null columns). It never drops a row or column that
// holds any value.
func (t *Table) Clean(opts CleanOptions) (*Table, *CleanReport, error) {
	if err := t.check(); err != nil {
		return nil, nil, err
	}
	report := &CleanReport{}
	var rows [][]Value
	for _, row := range t.Rows {
		out := make([]Value, len(row))
		empty := true
		for j, cell := range row {
			if cell.Kind == KindString {
				retyped := Infer(cell.Text)
				if retyped.Kind != KindString {
					report.CellsRetyped++
				}
				out[j] = retyped
			} else {
				out[j] = cell
			}
			if !out[j].IsNull() {
				empty = false
			}
		}
		if empty && !opts.KeepEmptyRows {
			report.EmptyRowsDropped++
			continue
		}
		rows = append(rows, out)
	}
	headers := t.Headers()
	if opts.DropEmptyColumns && len(rows) > 0 {
		var keep []int
		for j, h := range headers {
			allNull := true
			for _, row := range rows {
				if !row[j].IsNull() {
					allNull = false
					break
				}
			}
			if allNull {
				report.EmptyColumnsDropped = append(report.EmptyColumnsDropped, h)
			} else {
				keep = append(keep, j)
			}
		}
		if len(keep) == 0 {
			return nil, nil, fmt.Errorf("%w: todas las columnas están vacías", ErrNoData)
		}
		if len(keep) < len(headers) {
			newHeaders := make([]string, len(keep))
			for i, j := range keep {
				newHeaders[i] = headers[j]
			}
			headers = newHeaders
			for i, row := range rows {
				out := make([]Value, len(keep))
				for k, j := range keep {
					out[k] = row[j]
				}
				rows[i] = out
			}
		}
	}
	if rows == nil {
		rows = [][]Value{}
	}
	return newTable(headers, rows, t.Limits(), nil), report, nil
}

// Dedupe removes duplicate rows keeping the first occurrence. With
// no key columns the whole row is the identity; with keys, only
// those columns. Identity is canonical: 1 and "1,0" collide, and so
// do "José" and "jose " — pass exact key columns if that is too
// aggressive for the data at hand. Returns the table and how many
// rows were removed.
func (t *Table) Dedupe(keys ...string) (*Table, int, error) {
	if err := t.check(); err != nil {
		return nil, 0, err
	}
	var idx []int
	if len(keys) == 0 {
		for j := range t.Columns {
			idx = append(idx, j)
		}
	} else {
		for _, k := range keys {
			j, err := t.ColumnIndex(k)
			if err != nil {
				return nil, 0, err
			}
			idx = append(idx, j)
		}
	}
	seen := map[string]bool{}
	var rows [][]Value
	removed := 0
	for _, row := range t.Rows {
		parts := make([]string, len(idx))
		for i, j := range idx {
			parts[i] = canonicalKey(row[j])
		}
		id := strings.Join(parts, "\x1f")
		if seen[id] {
			removed++
			continue
		}
		seen[id] = true
		rows = append(rows, append([]Value(nil), row...))
	}
	if rows == nil {
		rows = [][]Value{}
	}
	return newTable(t.Headers(), rows, t.Limits(), nil), removed, nil
}

// ValueCount is one distinct value and how often it appears.
type ValueCount struct {
	Value Value
	Count int
}

// ValueCounts lists distinct values of a column, most frequent
// first (ties in typed order). limit <= 0 means all; nulls count as
// a value so missing data is visible, not hidden.
func (t *Table) ValueCounts(column string, limit int) ([]ValueCount, error) {
	idx, err := t.ColumnIndex(column)
	if err != nil {
		return nil, err
	}
	byKey := map[string]*ValueCount{}
	for _, row := range t.Rows {
		key := canonicalKey(row[idx])
		vc, ok := byKey[key]
		if !ok {
			vc = &ValueCount{Value: row[idx]}
			byKey[key] = vc
		}
		vc.Count++
	}
	out := make([]ValueCount, 0, len(byKey))
	for _, vc := range byKey {
		out = append(out, *vc)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Count != out[j].Count {
			return out[i].Count > out[j].Count
		}
		return compareNullable(out[i].Value, out[j].Value) < 0
	})
	if limit > 0 && len(out) > limit {
		out = out[:limit]
	}
	return out, nil
}
