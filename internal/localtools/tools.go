// Package localtools is a set of deterministic, zero-token local
// utilities for Chase: table reading/diffing/linting/conversion,
// schema drift, ledger summaries, file deduplication, documentation
// audit, privacy scanning, offline quick capture, polling-based file
// watching, an append-only audit log and dry-run planning.
//
// Everything here is pure Go standard library, works offline, calls
// no model and no network, and is designed so the agent can offer
// these operations without spending tokens. All examples and tests
// use synthetic data only.
package localtools

import (
	"bytes"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"
)

// ---------------------------------------------------------------------
// ReadTable
// ---------------------------------------------------------------------

// ReadTable reads a CSV, TSV or JSON-array table from path and returns
// it as rows of strings, header first when the source has one.
//
//   - .csv: comma separated (a tab-separated body is sniffed from the
//     first line when the extension is missing or unknown).
//   - .tsv / .tab: tab separated.
//   - .json: a JSON array. An array of arrays is returned as-is with
//     scalars stringified (null becomes ""). An array of objects gets
//     a header row built from the keys in first-seen order, and each
//     object becomes a row in that column order (missing keys = "").
//
// A UTF-8 BOM is stripped. Ragged CSV rows are accepted as-is.
func ReadTable(path string) ([][]string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	data = bytes.TrimPrefix(data, []byte{0xEF, 0xBB, 0xBF})
	ext := strings.ToLower(filepath.Ext(path))
	switch ext {
	case ".json":
		return parseJSONTable(data)
	case ".tsv", ".tab":
		return parseDelimited(data, '\t')
	case ".csv":
		return parseDelimited(data, ',')
	default:
		// Sniff: JSON array, else tab vs comma by the first line.
		trimmed := bytes.TrimSpace(data)
		if len(trimmed) > 0 && trimmed[0] == '[' {
			return parseJSONTable(data)
		}
		first := trimmed
		if i := bytes.IndexByte(first, '\n'); i >= 0 {
			first = first[:i]
		}
		if bytes.Count(first, []byte{'\t'}) > bytes.Count(first, []byte{','}) {
			return parseDelimited(data, '\t')
		}
		return parseDelimited(data, ',')
	}
}

func parseDelimited(data []byte, comma rune) ([][]string, error) {
	r := csv.NewReader(bytes.NewReader(data))
	r.Comma = comma
	r.FieldsPerRecord = -1 // ragged rows are data, not an error here
	r.LazyQuotes = true
	r.TrimLeadingSpace = false
	rows, err := r.ReadAll()
	if err != nil {
		return nil, fmt.Errorf("localtools: parse delimited table: %w", err)
	}
	if rows == nil {
		rows = [][]string{}
	}
	return rows, nil
}

// parseJSONTable decodes a JSON array preserving object key order,
// which encoding/json maps would lose.
func parseJSONTable(data []byte) ([][]string, error) {
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.UseNumber()
	tok, err := dec.Token()
	if err != nil {
		return nil, fmt.Errorf("localtools: parse JSON table: %w", err)
	}
	if d, ok := tok.(json.Delim); !ok || d != '[' {
		return nil, fmt.Errorf("localtools: JSON table must be an array")
	}
	var (
		header   []string
		seenKey  = map[string]bool{}
		objRows  []map[string]string
		arrRows  [][]string
		sawObj   bool
		sawArray bool
	)
	for dec.More() {
		var raw json.RawMessage
		if err := dec.Decode(&raw); err != nil {
			return nil, fmt.Errorf("localtools: parse JSON table: %w", err)
		}
		trimmed := bytes.TrimSpace(raw)
		switch {
		case len(trimmed) > 0 && trimmed[0] == '{':
			sawObj = true
			keys, vals, err := decodeOrderedObject(trimmed)
			if err != nil {
				return nil, err
			}
			for _, k := range keys {
				if !seenKey[k] {
					seenKey[k] = true
					header = append(header, k)
				}
			}
			objRows = append(objRows, vals)
		case len(trimmed) > 0 && trimmed[0] == '[':
			sawArray = true
			var cells []json.RawMessage
			if err := json.Unmarshal(trimmed, &cells); err != nil {
				return nil, fmt.Errorf("localtools: parse JSON table row: %w", err)
			}
			row := make([]string, len(cells))
			for i, c := range cells {
				row[i] = jsonScalarString(c)
			}
			arrRows = append(arrRows, row)
		default:
			return nil, fmt.Errorf("localtools: JSON table rows must be arrays or objects")
		}
	}
	if sawObj && sawArray {
		return nil, fmt.Errorf("localtools: JSON table mixes object and array rows")
	}
	if sawObj {
		rows := make([][]string, 0, len(objRows)+1)
		rows = append(rows, header)
		for _, obj := range objRows {
			row := make([]string, len(header))
			for i, k := range header {
				row[i] = obj[k]
			}
			rows = append(rows, row)
		}
		return rows, nil
	}
	if arrRows == nil {
		arrRows = [][]string{}
	}
	return arrRows, nil
}

func decodeOrderedObject(data []byte) ([]string, map[string]string, error) {
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.UseNumber()
	if _, err := dec.Token(); err != nil { // '{'
		return nil, nil, fmt.Errorf("localtools: parse JSON object row: %w", err)
	}
	var keys []string
	vals := map[string]string{}
	for dec.More() {
		ktok, err := dec.Token()
		if err != nil {
			return nil, nil, fmt.Errorf("localtools: parse JSON object row: %w", err)
		}
		key, _ := ktok.(string)
		var raw json.RawMessage
		if err := dec.Decode(&raw); err != nil {
			return nil, nil, fmt.Errorf("localtools: parse JSON object row: %w", err)
		}
		if _, dup := vals[key]; !dup {
			keys = append(keys, key)
		}
		vals[key] = jsonScalarString(raw)
	}
	return keys, vals, nil
}

func jsonScalarString(raw json.RawMessage) string {
	s := strings.TrimSpace(string(raw))
	if s == "null" {
		return ""
	}
	var str string
	if err := json.Unmarshal(raw, &str); err == nil {
		return str
	}
	// Numbers and booleans keep their literal spelling; nested
	// arrays/objects keep compact JSON so nothing is silently lost.
	var buf bytes.Buffer
	if err := json.Compact(&buf, raw); err == nil {
		return buf.String()
	}
	return s
}

// ---------------------------------------------------------------------
// SheetDiff
// ---------------------------------------------------------------------

// DiffRow is one added, removed or changed row. Old is set for
// removed/changed rows, New for added/changed rows.
type DiffRow struct {
	Key string
	Old []string
	New []string
}

// SheetDiffResult groups rows by what happened to their key.
// Each group is sorted by key for deterministic output.
type SheetDiffResult struct {
	Added   []DiffRow
	Removed []DiffRow
	Changed []DiffRow
}

// SheetDiff compares two tables by the key in column keyCol. The
// first row of each table is treated as a header and skipped. Keys
// are compared after trimming spaces; a duplicated key in either
// table is an error, because the diff would be ambiguous.
func SheetDiff(oldRows, newRows [][]string, keyCol int) (SheetDiffResult, error) {
	if keyCol < 0 {
		return SheetDiffResult{}, fmt.Errorf("localtools: keyCol must be >= 0")
	}
	oldByKey, err := indexByKey(oldRows, keyCol, "old")
	if err != nil {
		return SheetDiffResult{}, err
	}
	newByKey, err := indexByKey(newRows, keyCol, "new")
	if err != nil {
		return SheetDiffResult{}, err
	}
	var res SheetDiffResult
	for key, newRow := range newByKey {
		oldRow, ok := oldByKey[key]
		switch {
		case !ok:
			res.Added = append(res.Added, DiffRow{Key: key, New: newRow})
		case !rowsEqual(oldRow, newRow):
			res.Changed = append(res.Changed, DiffRow{Key: key, Old: oldRow, New: newRow})
		}
	}
	for key, oldRow := range oldByKey {
		if _, ok := newByKey[key]; !ok {
			res.Removed = append(res.Removed, DiffRow{Key: key, Old: oldRow})
		}
	}
	sortDiff := func(rows []DiffRow) {
		sort.Slice(rows, func(i, j int) bool { return rows[i].Key < rows[j].Key })
	}
	sortDiff(res.Added)
	sortDiff(res.Removed)
	sortDiff(res.Changed)
	return res, nil
}

func indexByKey(rows [][]string, keyCol int, side string) (map[string][]string, error) {
	out := map[string][]string{}
	for i, row := range rows {
		if i == 0 {
			continue // header
		}
		if isBlankRow(row) {
			continue
		}
		if keyCol >= len(row) {
			return nil, fmt.Errorf("localtools: %s table row %d has no key column %d", side, i, keyCol)
		}
		key := strings.TrimSpace(row[keyCol])
		if _, dup := out[key]; dup {
			return nil, fmt.Errorf("localtools: %s table has duplicated key %q", side, key)
		}
		out[key] = row
	}
	return out, nil
}

func rowsEqual(a, b []string) bool {
	n := len(a)
	if len(b) > n {
		n = len(b)
	}
	for i := 0; i < n; i++ {
		var av, bv string
		if i < len(a) {
			av = a[i]
		}
		if i < len(b) {
			bv = b[i]
		}
		if av != bv {
			return false
		}
	}
	return true
}

func isBlankRow(row []string) bool {
	for _, c := range row {
		if strings.TrimSpace(c) != "" {
			return false
		}
	}
	return true
}

// ---------------------------------------------------------------------
// DataLint
// ---------------------------------------------------------------------

// LintIssue is one data-quality finding. Row is the 0-based index
// into the rows passed to DataLint (row 0 is the header).
type LintIssue struct {
	Kind   string // "duplicate_key", "mixed_date_format", "mixed_decimal"
	Row    int
	Detail string
}

// DataLint checks a table (header in row 0) for three classic
// spreadsheet hazards:
//
//   - duplicate_key: the first column repeats a value.
//   - mixed_date_format: some dates can only be dd/mm/yyyy (first
//     number > 12) and others can only be mm/dd/yyyy (second
//     number > 12), so the column mixes both conventions.
//   - mixed_decimal: some numbers use a decimal comma ("12,5" or
//     "1.234,56") and others a decimal point ("12.5" or
//     "1,234.56").
//
// Ambiguous values alone (e.g. "02/03/2026", "1.234") never trigger
// an issue; only proof of both conventions in one table does.
func DataLint(rows [][]string) []LintIssue {
	var issues []LintIssue
	seenKey := map[string]int{}
	var ddmmRows, mmddRows []int
	var commaRows, pointRows []int
	for i, row := range rows {
		if i == 0 || isBlankRow(row) {
			continue
		}
		if len(row) > 0 {
			key := strings.TrimSpace(row[0])
			if key != "" {
				if first, dup := seenKey[key]; dup {
					issues = append(issues, LintIssue{
						Kind:   "duplicate_key",
						Row:    i,
						Detail: fmt.Sprintf("key %q already seen at row %d", key, first),
					})
				} else {
					seenKey[key] = i
				}
			}
		}
		for _, cell := range row {
			switch dateConvention(cell) {
			case "dd/mm":
				ddmmRows = appendUnique(ddmmRows, i)
			case "mm/dd":
				mmddRows = appendUnique(mmddRows, i)
			}
			switch decimalConvention(cell) {
			case "comma":
				commaRows = appendUnique(commaRows, i)
			case "point":
				pointRows = appendUnique(pointRows, i)
			}
		}
	}
	if len(ddmmRows) > 0 && len(mmddRows) > 0 {
		issues = append(issues, LintIssue{
			Kind: "mixed_date_format",
			Row:  mmddRows[0],
			Detail: fmt.Sprintf("dd/mm/yyyy dates at rows %v but mm/dd/yyyy dates at rows %v",
				ddmmRows, mmddRows),
		})
	}
	if len(commaRows) > 0 && len(pointRows) > 0 {
		issues = append(issues, LintIssue{
			Kind: "mixed_decimal",
			Row:  pointRows[0],
			Detail: fmt.Sprintf("decimal-comma numbers at rows %v but decimal-point numbers at rows %v",
				commaRows, pointRows),
		})
	}
	sort.SliceStable(issues, func(i, j int) bool {
		if issues[i].Row != issues[j].Row {
			return issues[i].Row < issues[j].Row
		}
		return issues[i].Kind < issues[j].Kind
	})
	return issues
}

func appendUnique(s []int, v int) []int {
	if len(s) == 0 || s[len(s)-1] != v {
		return append(s, v)
	}
	return s
}

// dateConvention returns "dd/mm" or "mm/dd" only when the value
// proves that convention (one side > 12), else "".
func dateConvention(cell string) string {
	s := strings.TrimSpace(cell)
	parts := strings.FieldsFunc(s, func(r rune) bool { return r == '/' || r == '-' })
	if len(parts) != 3 {
		return ""
	}
	// ISO yyyy-mm-dd proves nothing about dd/mm vs mm/dd mixing.
	if len(parts[0]) == 4 {
		return ""
	}
	a, errA := strconv.Atoi(parts[0])
	b, errB := strconv.Atoi(parts[1])
	y, errY := strconv.Atoi(parts[2])
	if errA != nil || errB != nil || errY != nil || y < 100 {
		return ""
	}
	switch {
	case a > 12 && b >= 1 && b <= 12:
		return "dd/mm"
	case b > 12 && a >= 1 && a <= 12:
		return "mm/dd"
	default:
		return ""
	}
}

// decimalConvention returns "comma" or "point" for unambiguous
// decimal numbers, else "". A lone "1.234" is ambiguous (thousands
// dot in es-CO, decimal point in en-US) and proves nothing.
func decimalConvention(cell string) string {
	s := strings.TrimSpace(cell)
	s = strings.TrimPrefix(s, "$")
	s = strings.TrimSpace(s)
	if s == "" {
		return ""
	}
	for _, r := range s {
		if !(r >= '0' && r <= '9' || r == '.' || r == ',' || r == '-' || r == '+') {
			return ""
		}
	}
	lastComma := strings.LastIndex(s, ",")
	lastPoint := strings.LastIndex(s, ".")
	switch {
	case lastComma > lastPoint && lastPoint >= 0:
		return "comma" // 1.234,56
	case lastPoint > lastComma && lastComma >= 0:
		return "point" // 1,234.56
	case lastComma >= 0:
		// 12,5 — decimal comma unless it groups thousands (1,234,567).
		if strings.Count(s, ",") == 1 && len(s)-lastComma-1 != 3 {
			return "comma"
		}
		if strings.Count(s, ",") == 1 && strings.HasPrefix(s, "0,") {
			return "comma"
		}
	case lastPoint >= 0:
		if strings.Count(s, ".") == 1 && len(s)-lastPoint-1 != 3 {
			return "point"
		}
		if strings.Count(s, ".") == 1 && strings.HasPrefix(s, "0.") {
			return "point"
		}
	}
	return ""
}

// ---------------------------------------------------------------------
// ConvertTable
// ---------------------------------------------------------------------

// ConvertTable renders rows (header first) as "csv", "tsv", "md"
// (GitHub-flavoured Markdown table) or "json" (array of arrays).
// Cell text is preserved exactly, except Markdown escaping of "|"
// and newlines. An unknown format is an error.
func ConvertTable(rows [][]string, format string) ([]byte, error) {
	switch strings.ToLower(strings.TrimSpace(format)) {
	case "csv":
		return writeDelimited(rows, ',')
	case "tsv":
		return writeDelimited(rows, '\t')
	case "json":
		if rows == nil {
			rows = [][]string{}
		}
		out, err := json.Marshal(rows)
		if err != nil {
			return nil, err
		}
		return append(out, '\n'), nil
	case "md", "markdown":
		return []byte(writeMarkdown(rows)), nil
	default:
		return nil, fmt.Errorf("localtools: unknown table format %q (want csv, tsv, md or json)", format)
	}
}

func writeDelimited(rows [][]string, comma rune) ([]byte, error) {
	var buf bytes.Buffer
	w := csv.NewWriter(&buf)
	w.Comma = comma
	if err := w.WriteAll(rows); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func writeMarkdown(rows [][]string) string {
	if len(rows) == 0 {
		return ""
	}
	width := 0
	for _, row := range rows {
		if len(row) > width {
			width = len(row)
		}
	}
	var b strings.Builder
	writeRow := func(row []string) {
		b.WriteString("|")
		for i := 0; i < width; i++ {
			cell := ""
			if i < len(row) {
				cell = row[i]
			}
			cell = strings.ReplaceAll(cell, "|", `\|`)
			cell = strings.ReplaceAll(cell, "\r\n", "<br>")
			cell = strings.ReplaceAll(cell, "\n", "<br>")
			b.WriteString(" " + cell + " |")
		}
		b.WriteString("\n")
	}
	writeRow(rows[0])
	b.WriteString("|")
	for i := 0; i < width; i++ {
		b.WriteString(" --- |")
	}
	b.WriteString("\n")
	for _, row := range rows[1:] {
		writeRow(row)
	}
	return b.String()
}

// ---------------------------------------------------------------------
// SchemaDrift
// ---------------------------------------------------------------------

// MovedColumn is a column present in both headers whose position
// relative to the other shared columns changed.
type MovedColumn struct {
	Name string
	From int // index in the old header
	To   int // index in the new header
}

// SchemaDriftResult describes how a header changed. Added and
// Removed keep the spelling from their own header; comparison is
// case-insensitive and ignores surrounding spaces. A column that
// merely shifted because another column was inserted is not
// reported as moved.
type SchemaDriftResult struct {
	Added   []string
	Removed []string
	Moved   []MovedColumn
}

// SchemaDrift compares two header rows.
func SchemaDrift(oldHeader, newHeader []string) SchemaDriftResult {
	norm := func(s string) string { return strings.ToLower(strings.TrimSpace(s)) }
	oldIndex := map[string]int{}
	for i, h := range oldHeader {
		if _, ok := oldIndex[norm(h)]; !ok {
			oldIndex[norm(h)] = i
		}
	}
	newIndex := map[string]int{}
	for i, h := range newHeader {
		if _, ok := newIndex[norm(h)]; !ok {
			newIndex[norm(h)] = i
		}
	}
	var res SchemaDriftResult
	for _, h := range newHeader {
		if _, ok := oldIndex[norm(h)]; !ok {
			res.Added = append(res.Added, h)
		}
	}
	for _, h := range oldHeader {
		if _, ok := newIndex[norm(h)]; !ok {
			res.Removed = append(res.Removed, h)
		}
	}
	// Rank among shared columns only, so insertions don't fake moves.
	rank := func(header []string, other map[string]int) map[string]int {
		out := map[string]int{}
		r := 0
		for _, h := range header {
			if _, shared := other[norm(h)]; shared {
				if _, dup := out[norm(h)]; !dup {
					out[norm(h)] = r
					r++
				}
			}
		}
		return out
	}
	oldRank := rank(oldHeader, newIndex)
	newRank := rank(newHeader, oldIndex)
	for _, h := range oldHeader {
		k := norm(h)
		if _, shared := newIndex[k]; shared && oldRank[k] != newRank[k] {
			res.Moved = append(res.Moved, MovedColumn{Name: h, From: oldIndex[k], To: newIndex[k]})
		}
	}
	return res
}

// ---------------------------------------------------------------------
// LedgerSummary
// ---------------------------------------------------------------------

// MonthSummary aggregates one calendar month of a ledger. Expenses
// is reported as a positive amount; Balance = Income - Expenses.
type MonthSummary struct {
	Month    string // "2006-01"
	Income   float64
	Expenses float64
	Balance  float64
	Count    int
}

var (
	ledgerDateHeaders    = []string{"fecha", "date", "día", "dia"}
	ledgerConceptHeaders = []string{"concepto", "concept", "descripción", "descripcion", "description", "detalle", "detail"}
	ledgerAmountHeaders  = []string{"monto", "amount", "valor", "value", "importe", "total"}
)

// LedgerSummary aggregates a ledger table (header in row 0) by
// month. Date, concept and amount columns are detected from the
// header in Spanish or English (fecha/date, concepto/description,
// monto/amount, ...). Positive amounts are income, negative amounts
// are expenses. Amounts accept es-CO ("1.234.567,89", "$ 50.000")
// and en-US ("1,234.56") spellings; dates accept ISO yyyy-mm-dd and
// dd/mm/yyyy or dd-mm-yyyy. A row with an unparseable date or amount
// is an error naming the row, never silently skipped. Results are
// sorted by month.
func LedgerSummary(rows [][]string) ([]MonthSummary, error) {
	if len(rows) == 0 {
		return nil, fmt.Errorf("localtools: ledger has no header row")
	}
	header := rows[0]
	dateCol := findHeader(header, ledgerDateHeaders)
	amountCol := findHeader(header, ledgerAmountHeaders)
	_ = findHeader(header, ledgerConceptHeaders) // detected for validation-free use; concept is not aggregated
	if dateCol < 0 {
		return nil, fmt.Errorf("localtools: ledger header %v has no fecha/date column", header)
	}
	if amountCol < 0 {
		return nil, fmt.Errorf("localtools: ledger header %v has no monto/amount column", header)
	}
	byMonth := map[string]*MonthSummary{}
	for i, row := range rows[1:] {
		if isBlankRow(row) {
			continue
		}
		if dateCol >= len(row) || amountCol >= len(row) {
			return nil, fmt.Errorf("localtools: ledger row %d is missing date or amount", i+1)
		}
		when, err := parseLedgerDate(row[dateCol])
		if err != nil {
			return nil, fmt.Errorf("localtools: ledger row %d: %w", i+1, err)
		}
		amount, err := parseAmount(row[amountCol])
		if err != nil {
			return nil, fmt.Errorf("localtools: ledger row %d: %w", i+1, err)
		}
		month := when.Format("2006-01")
		sum, ok := byMonth[month]
		if !ok {
			sum = &MonthSummary{Month: month}
			byMonth[month] = sum
		}
		if amount >= 0 {
			sum.Income += amount
		} else {
			sum.Expenses += -amount
		}
		sum.Count++
	}
	months := make([]string, 0, len(byMonth))
	for m := range byMonth {
		months = append(months, m)
	}
	sort.Strings(months)
	out := make([]MonthSummary, 0, len(months))
	for _, m := range months {
		sum := *byMonth[m]
		sum.Balance = sum.Income - sum.Expenses
		out = append(out, sum)
	}
	return out, nil
}

func findHeader(header []string, names []string) int {
	for i, h := range header {
		hn := strings.ToLower(strings.TrimSpace(h))
		for _, name := range names {
			if hn == name {
				return i
			}
		}
	}
	return -1
}

func parseLedgerDate(s string) (time.Time, error) {
	s = strings.TrimSpace(s)
	for _, layout := range []string{"2006-01-02", "02/01/2006", "02-01-2006", "2006/01/02"} {
		if t, err := time.Parse(layout, s); err == nil {
			return t, nil
		}
	}
	return time.Time{}, fmt.Errorf("unparseable date %q (want yyyy-mm-dd or dd/mm/yyyy)", s)
}

// parseAmount parses es-CO and en-US money spellings.
func parseAmount(s string) (float64, error) {
	orig := s
	s = strings.TrimSpace(s)
	s = strings.TrimPrefix(s, "$")
	s = strings.TrimSpace(s)
	negative := false
	if strings.HasPrefix(s, "(") && strings.HasSuffix(s, ")") {
		negative = true
		s = strings.TrimSpace(s[1 : len(s)-1])
	}
	if strings.HasPrefix(s, "-") {
		negative = true
		s = strings.TrimSpace(s[1:])
	}
	s = strings.TrimPrefix(s, "+")
	if s == "" {
		return 0, fmt.Errorf("empty amount %q", orig)
	}
	lastComma := strings.LastIndex(s, ",")
	lastPoint := strings.LastIndex(s, ".")
	switch {
	case lastComma > lastPoint && lastPoint >= 0:
		// 1.234.567,89 -> dots are thousands, comma is decimal.
		s = strings.ReplaceAll(s, ".", "")
		s = strings.Replace(s, ",", ".", 1)
	case lastPoint > lastComma && lastComma >= 0:
		// 1,234,567.89 -> commas are thousands.
		s = strings.ReplaceAll(s, ",", "")
	case lastComma >= 0:
		if strings.Count(s, ",") == 1 && len(s)-lastComma-1 != 3 {
			s = strings.Replace(s, ",", ".", 1) // 12,5
		} else {
			s = strings.ReplaceAll(s, ",", "") // 1,234 thousands
		}
	case lastPoint >= 0:
		// A lone dot with exactly three trailing digits and more
		// than one leading digit group is es-CO thousands: 50.000.
		// "0.500" stays a decimal.
		if strings.Count(s, ".") > 1 {
			s = strings.ReplaceAll(s, ".", "")
		} else if len(s)-lastPoint-1 == 3 && !strings.HasPrefix(s, "0.") {
			s = strings.ReplaceAll(s, ".", "")
		}
	}
	v, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return 0, fmt.Errorf("unparseable amount %q", orig)
	}
	if negative {
		v = -v
	}
	return v, nil
}
