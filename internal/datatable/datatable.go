// Package datatable is Chase's deterministic, zero-token table engine:
// it reads CSV/TSV/JSON, infers Colombian numbers and dates, and
// offers filter, group-by, pivot, join (with orphan reporting),
// descriptive statistics, correlation/regression with honest warnings,
// cleaning/dedupe and safe export to CSV, Markdown and JSON. Only the
// Go standard library; no model is involved in any computation.
//
// Colombian inference rules (documented because they are choices):
//
//   - Decimal comma, thousands dot: "1.234.567,89" = 1234567.89,
//     "1,234" = 1.234, "$ 1.234.000" = 1234000, "(1.234)" = -1234.
//   - A lone dot followed by exactly three digits is a thousands
//     separator: "1.234" = 1234. But "0.123" = 0.123 and "1234.56"
//     is a decimal point, and the English "1,234,567.89" also parses.
//   - Dates are day/month/year: "02/01/2026" is 2 January 2026.
//     ISO dates, datetimes and Spanish month names ("2 de enero de
//     2026", "02-ene-2026") parse too. Naive times are kept as UTC
//     wall clock so nothing shifts with the machine timezone.
//   - Booleans: true/false, verdadero/falso, sí/no.
//   - Codes keep their leading zeros: "00123" stays text, never 123.
//     Percentages stay text ("12,5%") instead of being silently
//     rescaled, and "NaN"/"Inf" never become numbers.
//
// Everything is bounded by Limits and exceeding a limit is a hard
// error (ErrTooLarge), never silent truncation: a table that quietly
// drops rows produces quietly wrong sums. Operations never mutate
// their receiver; they return new tables. A Table is not safe for
// concurrent mutation, but concurrent reads/operations are fine.
package datatable

import (
	"errors"
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"
	"unicode"

	"github.com/iglm/chase/internal/decimalx"
)

// Sentinel errors; wrap-check with errors.Is. Messages are in Spanish
// because the agent can relay them to the owner almost verbatim.
var (
	ErrTooLarge   = errors.New("datatable: supera el límite permitido")
	ErrInvalid    = errors.New("datatable: dato inválido")
	ErrNotFound   = errors.New("datatable: columna no encontrada")
	ErrNoData     = errors.New("datatable: no hay datos numéricos suficientes")
	ErrNoVariance = errors.New("datatable: una variable es constante, no se puede calcular")
	ErrOverflow   = errors.New("datatable: el resultado desborda el rango numérico")
)

// Limits bounds parsing and every operation that can grow a table.
// Zero fields take the defaults, so a partial Limits{MaxRows: 100}
// is fine. Exceeding a limit is ErrTooLarge, never truncation.
type Limits struct {
	MaxBytes     int64 // input bytes read by a parser
	MaxRows      int   // data rows in a table / operation output
	MaxColumns   int   // columns in a table
	MaxCellBytes int   // bytes in a single cell
	MaxGroups    int   // distinct groups in group-by / pivot rows
	MaxPivotCols int   // distinct pivot columns
}

// DefaultLimits returns the limits used when none are given.
func DefaultLimits() Limits {
	// Sized for 500000-row field files (M-328); the table lives in
	// memory here, so these remain memory bounds, just honest ones.
	return Limits{
		MaxBytes:     256 << 20, // 256 MiB
		MaxRows:      1000000,
		MaxColumns:   4096,
		MaxCellBytes: 1 << 20,
		MaxGroups:    100000,
		MaxPivotCols: 4096,
	}
}

func (l Limits) withDefaults() Limits {
	d := DefaultLimits()
	// Sanity caps: absurd configured limits are clamped so a bad
	// config cannot turn into an out-of-memory crash. The caps are
	// far above anything this lightweight agent should load.
	if l.MaxBytes > 512<<20 {
		l.MaxBytes = 512 << 20
	}
	if l.MaxRows > 10_000_000 {
		l.MaxRows = 10_000_000
	}
	if l.MaxColumns > 100_000 {
		l.MaxColumns = 100_000
	}
	if l.MaxCellBytes > 64<<20 {
		l.MaxCellBytes = 64 << 20
	}
	if l.MaxGroups > 1_000_000 {
		l.MaxGroups = 1_000_000
	}
	if l.MaxPivotCols > 100_000 {
		l.MaxPivotCols = 100_000
	}
	if l.MaxBytes <= 0 {
		l.MaxBytes = d.MaxBytes
	}
	if l.MaxRows <= 0 {
		l.MaxRows = d.MaxRows
	}
	if l.MaxColumns <= 0 {
		l.MaxColumns = d.MaxColumns
	}
	if l.MaxCellBytes <= 0 {
		l.MaxCellBytes = d.MaxCellBytes
	}
	if l.MaxGroups <= 0 {
		l.MaxGroups = d.MaxGroups
	}
	if l.MaxPivotCols <= 0 {
		l.MaxPivotCols = d.MaxPivotCols
	}
	return l
}

// Kind is the inferred type of a cell or a whole column.
type Kind int

const (
	KindNull Kind = iota
	KindBool
	KindNumber
	KindDate
	KindString
)

// String returns the Spanish name of the kind, for user-facing text.
func (k Kind) String() string {
	switch k {
	case KindNull:
		return "nulo"
	case KindBool:
		return "booleano"
	case KindNumber:
		return "número"
	case KindDate:
		return "fecha"
	default:
		return "texto"
	}
}

// Value is one typed cell. Only the field matching Kind is meaningful;
// Text holds the trimmed original for KindString.
type Value struct {
	Kind Kind
	Num  float64
	Bool bool
	Time time.Time
	Text string
	// Exact is the normalized plain decimal ("0.1") a numeric cell
	// was parsed from, when known. Money sums accumulate it in
	// decimalx so 0,1+0,1+0,1 totals 0,3, never float noise.
	Exact string
}

// Null returns an empty/missing value.
func Null() Value { return Value{Kind: KindNull} }

// Number returns a numeric value. Non-finite input becomes Null so a
// table can never carry NaN/Inf into sums or exports.
func Number(f float64) Value {
	if math.IsNaN(f) || math.IsInf(f, 0) {
		return Null()
	}
	if f == 0 {
		f = 0 // normalize -0
	}
	return Value{Kind: KindNumber, Num: f}
}

// TextValue returns a text value with no inference applied.
func TextValue(s string) Value { return Value{Kind: KindString, Text: s} }

// BoolValue returns a boolean value.
func BoolValue(b bool) Value { return Value{Kind: KindBool, Bool: b} }

// DateValue returns a date/time value.
func DateValue(t time.Time) Value { return Value{Kind: KindDate, Time: t} }

// IsNull reports whether the value is missing.
func (v Value) IsNull() bool { return v.Kind == KindNull }

// Display renders the value canonically: numbers with a decimal dot,
// dates as ISO (date only when midnight), booleans true/false,
// null as "". This is the machine-readable form used by exports.
func (v Value) Display() string {
	switch v.Kind {
	case KindNull:
		return ""
	case KindNumber:
		return formatNumber(v.Num)
	case KindBool:
		return strconv.FormatBool(v.Bool)
	case KindDate:
		if v.Time.Hour() == 0 && v.Time.Minute() == 0 && v.Time.Second() == 0 && v.Time.Nanosecond() == 0 {
			return v.Time.Format("2006-01-02")
		}
		return v.Time.Format(time.RFC3339)
	default:
		return v.Text
	}
}

// DisplayES renders the value for the owner, Colombian-style:
// numbers grouped with '.' and decimal ',' — from the exact
// decimal text when present, so a total never prints float noise.
// Display() stays the machine form for exports.
func (v Value) DisplayES() string {
	if v.Kind == KindNumber && v.Exact != "" {
		if d, err := decimalx.ParsePlain(v.Exact); err == nil {
			return d.FormatES()
		}
	}
	if v.Kind == KindNumber {
		if d, err := decimalx.ParsePlain(formatNumber(v.Num)); err == nil {
			return d.FormatES()
		}
	}
	return v.Display()
}

func formatNumber(f float64) string {
	if f == 0 {
		return "0"
	}
	if math.Abs(f) < 1e15 && f == math.Trunc(f) {
		return strconv.FormatInt(int64(f), 10)
	}
	if math.Abs(f) >= 1e-4 && math.Abs(f) < 1e15 {
		return strconv.FormatFloat(f, 'f', -1, 64)
	}
	return strconv.FormatFloat(f, 'g', -1, 64)
}

// Column is a named, typed table column.
type Column struct {
	Name string
	Kind Kind
}

// Table is a typed rectangular table. Rows always have exactly
// len(Columns) values; constructors and parsers enforce it and every
// operation re-checks it, so a hand-built inconsistent Table fails
// with ErrInvalid instead of panicking.
type Table struct {
	Columns  []Column
	Rows     [][]Value
	Warnings []string // non-fatal notes from parsing (renamed headers, padded rows...)
	limits   Limits
}

// Limits returns the effective limits governing this table's operations.
func (t *Table) Limits() Limits { return t.limits.withDefaults() }

// NumRows returns the number of data rows.
func (t *Table) NumRows() int { return len(t.Rows) }

// NumCols returns the number of columns.
func (t *Table) NumCols() int { return len(t.Columns) }

// Headers returns the column names in order.
func (t *Table) Headers() []string {
	out := make([]string, len(t.Columns))
	for i, c := range t.Columns {
		out[i] = c.Name
	}
	return out
}

func (t *Table) check() error {
	if t == nil {
		return fmt.Errorf("%w: tabla nula", ErrInvalid)
	}
	if len(t.Columns) == 0 {
		return fmt.Errorf("%w: tabla sin columnas", ErrInvalid)
	}
	seen := map[string]bool{}
	for _, c := range t.Columns {
		if strings.TrimSpace(c.Name) == "" {
			return fmt.Errorf("%w: columna sin nombre", ErrInvalid)
		}
		key := normalizeText(c.Name)
		if seen[key] {
			return fmt.Errorf("%w: columna duplicada %q", ErrInvalid, c.Name)
		}
		seen[key] = true
	}
	for i, row := range t.Rows {
		if len(row) != len(t.Columns) {
			return fmt.Errorf("%w: la fila %d tiene %d celdas y hay %d columnas", ErrInvalid, i+1, len(row), len(t.Columns))
		}
		for _, v := range row {
			if v.Kind == KindNumber && (math.IsNaN(v.Num) || math.IsInf(v.Num, 0)) {
				return fmt.Errorf("%w: número no finito en la tabla", ErrInvalid)
			}
		}
	}
	return nil
}

// ColumnIndex finds a column by name, ignoring case, accents and
// extra spaces ("Precio ", "precio" and "PRÉCIO" are the same).
func (t *Table) ColumnIndex(name string) (int, error) {
	if err := t.check(); err != nil {
		return -1, err
	}
	want := normalizeText(name)
	for i, c := range t.Columns {
		if normalizeText(c.Name) == want {
			return i, nil
		}
	}
	return -1, fmt.Errorf("%w: %q (hay: %s)", ErrNotFound, name, strings.Join(t.Headers(), ", "))
}

// Clone returns a deep copy.
func (t *Table) Clone() *Table {
	if t == nil {
		return nil
	}
	out := &Table{
		Columns:  append([]Column(nil), t.Columns...),
		Warnings: append([]string(nil), t.Warnings...),
		limits:   t.limits,
		Rows:     make([][]Value, len(t.Rows)),
	}
	for i, row := range t.Rows {
		out.Rows[i] = append([]Value(nil), row...)
	}
	return out
}

// newTable assembles a table from already-typed rows, recomputing
// column kinds. Callers guarantee rectangular rows within limits.
func newTable(headers []string, rows [][]Value, lim Limits, warnings []string) *Table {
	t := &Table{Rows: rows, Warnings: warnings, limits: lim.withDefaults()}
	t.Columns = make([]Column, len(headers))
	for i, h := range headers {
		t.Columns[i] = Column{Name: h, Kind: KindNull}
	}
	t.recomputeKinds()
	return t
}

func (t *Table) recomputeKinds() {
	for ci := range t.Columns {
		kind := KindNull
		for _, row := range t.Rows {
			if ci >= len(row) {
				continue
			}
			k := row[ci].Kind
			if k == KindNull {
				continue
			}
			if kind == KindNull {
				kind = k
			} else if kind != k {
				kind = KindString
				break
			}
		}
		t.Columns[ci].Kind = kind
	}
}

// uniqueHeaders makes raw header names usable: empty becomes col_N,
// duplicates (compared case/accent-insensitively) get _2, _3...
// It returns the names and whether anything had to be renamed.
func uniqueHeaders(raw []string) ([]string, bool) {
	out := make([]string, len(raw))
	used := map[string]bool{}
	renamed := false
	for i, h := range raw {
		name := strings.TrimSpace(h)
		if name == "" {
			name = fmt.Sprintf("col_%d", i+1)
			renamed = true
		}
		base := name
		for n := 2; used[normalizeText(name)]; n++ {
			name = fmt.Sprintf("%s_%d", base, n)
			renamed = true
		}
		used[normalizeText(name)] = true
		out[i] = name
	}
	return out, renamed
}

// NewTable builds a table from raw strings, inferring each cell.
// Rows shorter than the header are padded with nulls; longer rows
// are an error (data would be lost).
func NewTable(headers []string, rows [][]string, lim Limits) (*Table, error) {
	lim = lim.withDefaults()
	if len(headers) == 0 {
		return nil, fmt.Errorf("%w: sin columnas", ErrInvalid)
	}
	if len(headers) > lim.MaxColumns {
		return nil, fmt.Errorf("%w: %d columnas (máximo %d)", ErrTooLarge, len(headers), lim.MaxColumns)
	}
	if len(rows) > lim.MaxRows {
		return nil, fmt.Errorf("%w: %d filas (máximo %d)", ErrTooLarge, len(rows), lim.MaxRows)
	}
	names, renamed := uniqueHeaders(headers)
	var warnings []string
	if renamed {
		warnings = append(warnings, "encabezados vacíos o duplicados renombrados")
	}
	typed := make([][]Value, len(rows))
	padded := false
	for i, r := range rows {
		if len(r) > len(headers) {
			return nil, fmt.Errorf("%w: la fila %d tiene %d celdas y hay %d columnas", ErrInvalid, i+1, len(r), len(headers))
		}
		if len(r) < len(headers) {
			padded = true
		}
		row := make([]Value, len(headers))
		for j := range row {
			if j < len(r) {
				if len(r[j]) > lim.MaxCellBytes {
					return nil, fmt.Errorf("%w: celda de %d bytes (máximo %d)", ErrTooLarge, len(r[j]), lim.MaxCellBytes)
				}
				row[j] = Infer(r[j])
			} else {
				row[j] = Null()
			}
		}
		typed[i] = row
	}
	if padded {
		warnings = append(warnings, "filas con menos columnas completadas con nulos")
	}
	return newTable(names, typed, lim, warnings), nil
}

// NewTableValues builds a table from already-typed values (copied).
func NewTableValues(headers []string, rows [][]Value, lim Limits) (*Table, error) {
	lim = lim.withDefaults()
	if len(headers) == 0 {
		return nil, fmt.Errorf("%w: sin columnas", ErrInvalid)
	}
	if len(headers) > lim.MaxColumns {
		return nil, fmt.Errorf("%w: %d columnas (máximo %d)", ErrTooLarge, len(headers), lim.MaxColumns)
	}
	if len(rows) > lim.MaxRows {
		return nil, fmt.Errorf("%w: %d filas (máximo %d)", ErrTooLarge, len(rows), lim.MaxRows)
	}
	names, renamed := uniqueHeaders(headers)
	var warnings []string
	if renamed {
		warnings = append(warnings, "encabezados vacíos o duplicados renombrados")
	}
	typed := make([][]Value, len(rows))
	for i, r := range rows {
		if len(r) != len(headers) {
			return nil, fmt.Errorf("%w: la fila %d tiene %d celdas y hay %d columnas", ErrInvalid, i+1, len(r), len(headers))
		}
		row := make([]Value, len(r))
		for j, v := range r {
			if v.Kind == KindNumber && (math.IsNaN(v.Num) || math.IsInf(v.Num, 0)) {
				return nil, fmt.Errorf("%w: número no finito en la fila %d", ErrInvalid, i+1)
			}
			if len(v.Text) > lim.MaxCellBytes {
				return nil, fmt.Errorf("%w: celda de %d bytes (máximo %d)", ErrTooLarge, len(v.Text), lim.MaxCellBytes)
			}
			row[j] = v
		}
		typed[i] = row
	}
	return newTable(names, typed, lim, warnings), nil
}

// normalizeText lowercases, trims, collapses whitespace and strips
// accents (but keeps ñ, a distinct letter) for matching purposes.
func normalizeText(s string) string {
	var b strings.Builder
	b.Grow(len(s))
	lastSpace := true // also trims leading space
	for _, r := range s {
		r = unicode.ToLower(r)
		if unicode.IsSpace(r) {
			if !lastSpace {
				b.WriteByte(' ')
				lastSpace = true
			}
			continue
		}
		lastSpace = false
		b.WriteRune(stripAccent(r))
	}
	return strings.TrimRight(b.String(), " ")
}

func stripAccent(r rune) rune {
	switch r {
	case 'à', 'á', 'â', 'ä', 'ã', 'å':
		return 'a'
	case 'è', 'é', 'ê', 'ë':
		return 'e'
	case 'ì', 'í', 'î', 'ï':
		return 'i'
	case 'ò', 'ó', 'ô', 'ö', 'õ':
		return 'o'
	case 'ù', 'ú', 'û', 'ü':
		return 'u'
	case 'ý', 'ÿ':
		return 'y'
	case 'ç':
		return 'c'
	default:
		return r
	}
}

// canonicalKey is the identity used by group-by, pivot, join and
// dedupe: 1, "1,0" and 1.0 are the same key; "José" and "jose " too.
func canonicalKey(v Value) string {
	switch v.Kind {
	case KindNull:
		return "\x00null"
	case KindNumber:
		return "n:" + formatNumber(v.Num)
	case KindBool:
		return "b:" + strconv.FormatBool(v.Bool)
	case KindDate:
		return "d:" + v.Time.UTC().Format(time.RFC3339Nano)
	default:
		return "s:" + normalizeText(v.Text)
	}
}

// compareValues orders two non-null values deterministically: typed
// comparison when kinds match, otherwise by normalized display.
func compareValues(a, b Value) int {
	if a.Kind == b.Kind {
		switch a.Kind {
		case KindNumber:
			switch {
			case a.Num < b.Num:
				return -1
			case a.Num > b.Num:
				return 1
			}
			return 0
		case KindDate:
			switch {
			case a.Time.Before(b.Time):
				return -1
			case a.Time.After(b.Time):
				return 1
			}
			return 0
		case KindBool:
			if a.Bool == b.Bool {
				return 0
			}
			if !a.Bool {
				return -1
			}
			return 1
		}
	}
	da, db := normalizeText(a.Display()), normalizeText(b.Display())
	if da != db {
		if da < db {
			return -1
		}
		return 1
	}
	if a.Kind != b.Kind {
		if a.Kind < b.Kind {
			return -1
		}
		return 1
	}
	return strings.Compare(a.Display(), b.Display())
}

// compareNullable orders with nulls always last, either direction is
// applied by the caller to the non-null part only.
func compareNullable(a, b Value) int {
	if a.IsNull() && b.IsNull() {
		return 0
	}
	if a.IsNull() {
		return 1
	}
	if b.IsNull() {
		return -1
	}
	return compareValues(a, b)
}
