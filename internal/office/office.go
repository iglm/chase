// Package office reads everyday office and text files with zero
// model tokens and zero dependencies — only the Go standard library:
//
//   - CSV/TSV (delimiter sniffed: ',', ';' or tab), TXT, Markdown,
//     JSON (arrays of objects become tables) and HTML (script/style
//     stripped, tables extracted).
//   - DOCX and ODT as ZIP + XML (archive/zip + encoding/xml):
//     paragraphs in reading order, tables as sheets.
//   - XLSX and ODS as ZIP + XML: every sheet with its rows/columns,
//     shared strings, inline strings, cached formula results and
//     Excel date-formatted cells rendered as dates.
//
// Two stages mirror pdfread: Inspect returns a cheap Info whose
// Ficha() is a deterministic Spanish summary (sheets, columns, rows,
// numeric totals/averages per column) so the agent can decide what
// is worth reading; Extract returns the full bounded Document, and
// Document.Search finds a word without sending the file to a model.
//
// Honest limits: no OCR, no macros, no formula evaluation (cached
// results only, and the Ficha notes it), no embedded objects, no
// password-protected files. Everything is bounded by Limits: file
// size is a hard error, rows/columns/text truncate with
// Info.Truncated set instead of growing without bound.
package office

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

// Errors returned by this package. Wrap-check with errors.Is.
var (
	ErrTooLarge    = errors.New("office: el archivo supera el límite de tamaño")
	ErrUnsupported = errors.New("office: formato no soportado")
	ErrCorrupt     = errors.New("office: el archivo parece corrupto o no es lo que dice su extensión")
)

// Limits bounds every stage. Zero fields take the defaults, so a
// partial Limits{MaxRows: 100} is fine.
type Limits struct {
	MaxFileBytes         int64 // whole file size; exceeding it is ErrTooLarge
	MaxRows              int   // rows kept per sheet (extra rows are counted, not kept)
	MaxColumns           int   // columns kept per row
	MaxSheets            int   // sheets/tables kept
	MaxTextBytes         int   // extracted text kept in memory
	MaxZipEntries        int   // entries allowed in a ZIP-based file
	MaxUncompressedBytes int64 // total decompressed bytes read from a ZIP
}

// DefaultLimits returns the limits used by the package-level helpers.
func DefaultLimits() Limits {
	return Limits{
		MaxFileBytes:         10 << 20, // 10 MiB
		MaxRows:              10000,
		MaxColumns:           256,
		MaxSheets:            32,
		MaxTextBytes:         2 << 20, // 2 MiB
		MaxZipEntries:        512,
		MaxUncompressedBytes: 50 << 20, // 50 MiB
	}
}

func (l Limits) withDefaults() Limits {
	d := DefaultLimits()
	if l.MaxFileBytes <= 0 {
		l.MaxFileBytes = d.MaxFileBytes
	}
	if l.MaxRows <= 0 {
		l.MaxRows = d.MaxRows
	}
	if l.MaxColumns <= 0 {
		l.MaxColumns = d.MaxColumns
	}
	if l.MaxSheets <= 0 {
		l.MaxSheets = d.MaxSheets
	}
	if l.MaxTextBytes <= 0 {
		l.MaxTextBytes = d.MaxTextBytes
	}
	if l.MaxZipEntries <= 0 {
		l.MaxZipEntries = d.MaxZipEntries
	}
	if l.MaxUncompressedBytes <= 0 {
		l.MaxUncompressedBytes = d.MaxUncompressedBytes
	}
	return l
}

// ColumnStats aggregates the numeric cells of one column. Column is
// 1-based; Header is the first-row label when there is one.
type ColumnStats struct {
	Sheet   string
	Column  int
	Header  string
	Count   int
	Sum     float64
	Average float64
	Min     float64
	Max     float64
}

// SheetInfo describes one sheet/table without its cell data.
type SheetInfo struct {
	Name    string
	Rows    int // rows seen, including any not kept due to limits
	Columns int // widest row seen
	Header  []string
	Numeric []ColumnStats
}

// Info is the cheap ficha data: what the file is, how big, what
// sheets/columns it has and what its numeric columns add up to.
type Info struct {
	Name       string
	Format     string // csv, tsv, txt, md, json, html, docx, odt, xlsx, ods
	SizeBytes  int64
	Sheets     []SheetInfo
	Rows       int // total rows across sheets
	Columns    int // widest sheet
	Lines      int // lines of extracted text kept
	Words      int // words of extracted text kept
	Characters int // runes of extracted text kept
	Truncated  bool
	Notes      []string
}

// Sheet is one extracted table. Rows are kept up to Limits.MaxRows;
// Info reports the true row count.
type Sheet struct {
	Name string
	Rows [][]string
}

// Document is the full bounded extraction.
type Document struct {
	Info   Info
	Text   string // paragraphs / flattened content, capped by MaxTextBytes
	Sheets []Sheet
}

// Hit is one Search match. Row/Column are 1-based cell coordinates
// for sheet hits; Line is the 1-based text line for text hits.
type Hit struct {
	Sheet  string
	Row    int
	Column int
	Line   int
	Text   string // the matching cell, or the matching line trimmed
}

// Reader extracts with fixed Limits. The zero value uses defaults.
type Reader struct {
	Limits Limits
}

// NewReader returns a Reader with the given limits (zero fields take
// defaults).
func NewReader(l Limits) *Reader { return &Reader{Limits: l.withDefaults()} }

func (r *Reader) limits() Limits {
	if r == nil {
		return DefaultLimits()
	}
	return r.Limits.withDefaults()
}

// Inspect returns only the Info (ficha data) for a file on disk. It
// still parses the file, but bounded, and discards the cell data.
func Inspect(path string) (Info, error) { return NewReader(Limits{}).Inspect(path) }

// InspectBytes is Inspect for in-memory data; name supplies the
// extension that selects the parser.
func InspectBytes(name string, data []byte) (Info, error) {
	return NewReader(Limits{}).InspectBytes(name, data)
}

// Extract returns the full bounded Document for a file on disk.
func Extract(path string) (Document, error) { return NewReader(Limits{}).Extract(path) }

// ExtractBytes is Extract for in-memory data.
func ExtractBytes(name string, data []byte) (Document, error) {
	return NewReader(Limits{}).ExtractBytes(name, data)
}

// Inspect implements Inspect with this Reader's limits.
func (r *Reader) Inspect(path string) (Info, error) {
	doc, err := r.Extract(path)
	return doc.Info, err
}

// InspectBytes implements InspectBytes with this Reader's limits.
func (r *Reader) InspectBytes(name string, data []byte) (Info, error) {
	doc, err := r.ExtractBytes(name, data)
	return doc.Info, err
}

// Extract implements Extract with this Reader's limits.
func (r *Reader) Extract(path string) (Document, error) {
	lim := r.limits()
	fi, err := os.Stat(path)
	if err != nil {
		return Document{}, err
	}
	if fi.Size() > lim.MaxFileBytes {
		return Document{}, fmt.Errorf("%w: %s pesa %d bytes y el límite es %d", ErrTooLarge, filepath.Base(path), fi.Size(), lim.MaxFileBytes)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return Document{}, err
	}
	return r.ExtractBytes(filepath.Base(path), data)
}

// ExtractBytes implements ExtractBytes with this Reader's limits.
func (r *Reader) ExtractBytes(name string, data []byte) (Document, error) {
	lim := r.limits()
	if int64(len(data)) > lim.MaxFileBytes {
		return Document{}, fmt.Errorf("%w: %s pesa %d bytes y el límite es %d", ErrTooLarge, name, len(data), lim.MaxFileBytes)
	}
	format := formatOf(name)
	if format == "" {
		return Document{}, fmt.Errorf("%w: %q (soportados: csv, tsv, txt, md, json, html, docx, odt, xlsx, ods)", ErrUnsupported, name)
	}
	b := &builder{lim: lim}
	b.info.Name = name
	b.info.Format = format
	b.info.SizeBytes = int64(len(data))

	var err error
	switch format {
	case "csv", "tsv":
		err = b.parseDelimited(data, format)
	case "txt", "md":
		b.parsePlainText(data)
	case "json":
		err = b.parseJSON(data)
	case "html":
		b.parseHTML(data)
	case "docx":
		err = b.parseDOCX(data)
	case "odt":
		err = b.parseODT(data)
	case "xlsx":
		err = b.parseXLSX(data)
	case "ods":
		err = b.parseODS(data)
	}
	if err != nil {
		return Document{}, err
	}
	return b.finish(), nil
}

func formatOf(name string) string {
	switch strings.ToLower(strings.TrimPrefix(filepath.Ext(name), ".")) {
	case "csv":
		return "csv"
	case "tsv":
		return "tsv"
	case "txt", "text", "log":
		return "txt"
	case "md", "markdown":
		return "md"
	case "json":
		return "json"
	case "html", "htm":
		return "html"
	case "docx":
		return "docx"
	case "odt":
		return "odt"
	case "xlsx":
		return "xlsx"
	case "ods":
		return "ods"
	default:
		return ""
	}
}

// builder accumulates a Document under the limits.
type builder struct {
	lim    Limits
	info   Info
	text   strings.Builder
	sheets []Sheet
	// seenRows/seenCols track true sizes per sheet index even when
	// rows beyond the cap are not kept.
	seenRows []int
	seenCols []int
}

func (b *builder) note(format string, args ...any) {
	b.info.Notes = append(b.info.Notes, fmt.Sprintf(format, args...))
}

// addText appends a line of text, capping total text at MaxTextBytes.
func (b *builder) addText(line string) {
	line = strings.TrimRight(line, " \t\r")
	if b.text.Len() >= b.lim.MaxTextBytes {
		if strings.TrimSpace(line) != "" {
			b.info.Truncated = true
		}
		return
	}
	if b.text.Len()+len(line)+1 > b.lim.MaxTextBytes {
		room := b.lim.MaxTextBytes - b.text.Len()
		if room > 0 {
			b.text.WriteString(truncateUTF8(line, room))
		}
		b.info.Truncated = true
		return
	}
	b.text.WriteString(line)
	b.text.WriteByte('\n')
}

func truncateUTF8(s string, max int) string {
	if len(s) <= max {
		return s
	}
	s = s[:max]
	for len(s) > 0 && !utf8.ValidString(s) {
		s = s[:len(s)-1]
	}
	return s
}

// addSheet registers a sheet and returns its index, or -1 when the
// sheet cap is already reached.
func (b *builder) addSheet(name string) int {
	if len(b.sheets) >= b.lim.MaxSheets {
		b.info.Truncated = true
		return -1
	}
	if name == "" {
		name = fmt.Sprintf("Hoja %d", len(b.sheets)+1)
	}
	b.sheets = append(b.sheets, Sheet{Name: name})
	b.seenRows = append(b.seenRows, 0)
	b.seenCols = append(b.seenCols, 0)
	return len(b.sheets) - 1
}

// addRow records one row: always counted, kept only within caps.
// Fully empty trailing cells are trimmed for storage; the true width
// still counts toward Columns.
func (b *builder) addRow(sheetIdx int, row []string) {
	if sheetIdx < 0 {
		b.info.Truncated = true
		return
	}
	b.seenRows[sheetIdx]++
	if len(row) > b.seenCols[sheetIdx] {
		b.seenCols[sheetIdx] = len(row)
	}
	if len(row) > b.lim.MaxColumns {
		row = row[:b.lim.MaxColumns]
		b.info.Truncated = true
	}
	if len(b.sheets[sheetIdx].Rows) >= b.lim.MaxRows {
		b.info.Truncated = true
		return
	}
	kept := make([]string, len(row))
	copy(kept, row)
	b.sheets[sheetIdx].Rows = append(b.sheets[sheetIdx].Rows, kept)
}

func (b *builder) finish() Document {
	text := strings.TrimRight(b.text.String(), "\n")
	b.info.Lines = 0
	if text != "" {
		b.info.Lines = strings.Count(text, "\n") + 1
	}
	b.info.Words = len(strings.Fields(text))
	b.info.Characters = utf8.RuneCountInString(text)

	for i, sheet := range b.sheets {
		si := SheetInfo{Name: sheet.Name, Rows: b.seenRows[i], Columns: b.seenCols[i]}
		if len(sheet.Rows) > 0 {
			si.Header = append([]string(nil), sheet.Rows[0]...)
		}
		si.Numeric = numericStats(sheet)
		b.info.Sheets = append(b.info.Sheets, si)
		b.info.Rows += si.Rows
		if si.Columns > b.info.Columns {
			b.info.Columns = si.Columns
		}
	}
	if b.info.Truncated {
		b.note("extracción truncada por límites (filas/columnas/texto); los conteos de filas y columnas sí son los reales")
	}
	return Document{Info: b.info, Text: text, Sheets: b.sheets}
}

// numericStats aggregates each column's numeric cells. When the
// first row looks like a header (any non-empty non-numeric cell) it
// is excluded from the sums and used as the column label.
func numericStats(sheet Sheet) []ColumnStats {
	if len(sheet.Rows) == 0 {
		return nil
	}
	header := sheet.Rows[0]
	start := 0
	for _, cell := range header {
		if strings.TrimSpace(cell) != "" {
			if _, ok := ParseNumber(cell); !ok {
				start = 1
				break
			}
		}
	}
	width := 0
	for _, row := range sheet.Rows {
		if len(row) > width {
			width = len(row)
		}
	}
	var out []ColumnStats
	for col := 0; col < width; col++ {
		var st ColumnStats
		st.Sheet = sheet.Name
		st.Column = col + 1
		if start == 1 && col < len(header) {
			st.Header = strings.TrimSpace(header[col])
		}
		for _, row := range sheet.Rows[start:] {
			if col >= len(row) {
				continue
			}
			v, ok := ParseNumber(row[col])
			if !ok {
				continue
			}
			if st.Count == 0 || v < st.Min {
				st.Min = v
			}
			if st.Count == 0 || v > st.Max {
				st.Max = v
			}
			st.Count++
			st.Sum += v
		}
		if st.Count > 0 {
			st.Average = st.Sum / float64(st.Count)
			out = append(out, st)
		}
	}
	return out
}

// ParseNumber parses a cell as a number, accepting Colombian and
// machine formats: "$ 1.234.567,89", "1,234.56", "1234,56", "12 %",
// "(1.234)" for negatives. A single comma is a decimal comma and a
// single dot a decimal point, so "1,234" reads 1.234 and "1.234"
// reads 1.234 too — the genuinely ambiguous thousands-only forms are
// not guessed.
func ParseNumber(s string) (float64, bool) {
	s = strings.TrimSpace(s)
	if s == "" {
		return 0, false
	}
	neg := false
	if strings.HasPrefix(s, "(") && strings.HasSuffix(s, ")") {
		neg = true
		s = strings.TrimSpace(s[1 : len(s)-1])
	}
	s = strings.TrimSuffix(s, "%")
	s = strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(s), "$"))
	s = strings.ReplaceAll(s, " ", "")
	s = strings.ReplaceAll(s, "\u00a0", "")
	if s == "" {
		return 0, false
	}
	lastDot := strings.LastIndex(s, ".")
	lastComma := strings.LastIndex(s, ",")
	switch {
	case lastDot >= 0 && lastComma >= 0:
		if lastComma > lastDot { // 1.234.567,89
			s = strings.ReplaceAll(s, ".", "")
			s = strings.Replace(s, ",", ".", 1)
		} else { // 1,234,567.89
			s = strings.ReplaceAll(s, ",", "")
		}
	case lastComma >= 0:
		if strings.Count(s, ",") > 1 { // 1,234,567
			s = strings.ReplaceAll(s, ",", "")
		} else {
			s = strings.Replace(s, ",", ".", 1)
		}
	case strings.Count(s, ".") > 1: // 1.234.567
		s = strings.ReplaceAll(s, ".", "")
	}
	v, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return 0, false
	}
	if neg {
		v = -v
	}
	return v, true
}

// Search finds query (case- and accent-insensitive) in sheet cells
// when the document has sheets, otherwise in text lines. limit <= 0
// means 20; the hard cap is 100. Zero model tokens.
func (d Document) Search(query string, limit int) []Hit {
	query = fold(strings.TrimSpace(query))
	if query == "" {
		return nil
	}
	if limit <= 0 {
		limit = 20
	}
	if limit > 100 {
		limit = 100
	}
	var hits []Hit
	if len(d.Sheets) > 0 {
		for _, sheet := range d.Sheets {
			for r, row := range sheet.Rows {
				for c, cell := range row {
					if strings.Contains(fold(cell), query) {
						hits = append(hits, Hit{Sheet: sheet.Name, Row: r + 1, Column: c + 1, Text: strings.TrimSpace(cell)})
						if len(hits) >= limit {
							return hits
						}
					}
				}
			}
		}
		return hits
	}
	for i, line := range strings.Split(d.Text, "\n") {
		if strings.Contains(fold(line), query) {
			hits = append(hits, Hit{Line: i + 1, Text: strings.TrimSpace(line)})
			if len(hits) >= limit {
				return hits
			}
		}
	}
	return hits
}

// fold lowercases and strips Spanish accents for searching.
func fold(s string) string {
	var b strings.Builder
	b.Grow(len(s))
	for _, r := range strings.ToLower(s) {
		switch r {
		case 'á', 'à', 'ä', 'â':
			r = 'a'
		case 'é', 'è', 'ë', 'ê':
			r = 'e'
		case 'í', 'ì', 'ï', 'î':
			r = 'i'
		case 'ó', 'ò', 'ö', 'ô':
			r = 'o'
		case 'ú', 'ù', 'ü', 'û':
			r = 'u'
		case 'ñ':
			r = 'n'
		}
		b.WriteRune(r)
	}
	return b.String()
}

// Ficha renders Info as a deterministic Spanish summary with sheets,
// columns, rows and numeric totals/averages. Zero model tokens.
func (i Info) Ficha() string {
	var b strings.Builder
	fmt.Fprintf(&b, "Archivo: %s (%s, %s)", i.Name, strings.ToUpper(i.Format), humanBytes(i.SizeBytes))
	if len(i.Sheets) > 0 {
		fmt.Fprintf(&b, "\nHojas/tablas: %d · filas totales: %s · columnas (máx.): %d",
			len(i.Sheets), formatES(float64(i.Rows), 0), i.Columns)
		for _, s := range i.Sheets {
			fmt.Fprintf(&b, "\n- %s: %s filas × %d columnas", s.Name, formatES(float64(s.Rows), 0), s.Columns)
			if len(s.Header) > 0 && anyNonEmpty(s.Header) {
				fmt.Fprintf(&b, "\n  Columnas: %s", strings.Join(trimmed(s.Header), " | "))
			}
			for _, st := range s.Numeric {
				label := st.Header
				if label == "" {
					label = fmt.Sprintf("columna %d", st.Column)
				}
				fmt.Fprintf(&b, "\n  %s: %d valores numéricos, total %s, promedio %s, mín. %s, máx. %s",
					label, st.Count, formatES(st.Sum, -1), formatES(st.Average, -1),
					formatES(st.Min, -1), formatES(st.Max, -1))
			}
		}
	}
	if i.Words > 0 || len(i.Sheets) == 0 {
		fmt.Fprintf(&b, "\nTexto extraído: %s palabras, %s líneas, %s caracteres",
			formatES(float64(i.Words), 0), formatES(float64(i.Lines), 0), formatES(float64(i.Characters), 0))
	}
	if i.Truncated {
		b.WriteString("\nOjo: la extracción quedó truncada por límites; no está todo el contenido.")
	}
	for _, n := range i.Notes {
		b.WriteString("\nNota: " + n)
	}
	return b.String()
}

// Ficha renders the document's Info; see Info.Ficha.
func (d Document) Ficha() string { return d.Info.Ficha() }

func anyNonEmpty(cells []string) bool {
	for _, c := range cells {
		if strings.TrimSpace(c) != "" {
			return true
		}
	}
	return false
}

func trimmed(cells []string) []string {
	out := make([]string, len(cells))
	for i, c := range cells {
		out[i] = strings.TrimSpace(c)
	}
	return out
}

func humanBytes(n int64) string {
	switch {
	case n < 1024:
		return fmt.Sprintf("%d B", n)
	case n < 1024*1024:
		return formatES(float64(n)/1024, 1) + " KiB"
	default:
		return formatES(float64(n)/(1024*1024), 1) + " MiB"
	}
}

// formatES renders a number the Colombian way: thousands with '.',
// decimals with ','. decimals < 0 trims trailing zeros (max 2).
func formatES(v float64, decimals int) string {
	if decimals < 0 {
		s := strconv.FormatFloat(v, 'f', 2, 64)
		s = strings.TrimRight(strings.TrimRight(s, "0"), ".")
		if s == "-0" {
			s = "0"
		}
		return groupThousands(s)
	}
	return groupThousands(strconv.FormatFloat(v, 'f', decimals, 64))
}

func groupThousands(s string) string {
	sign := ""
	if strings.HasPrefix(s, "-") {
		sign, s = "-", s[1:]
	}
	intPart, frac := s, ""
	if i := strings.IndexByte(s, '.'); i >= 0 {
		intPart, frac = s[:i], ","+s[i+1:]
	}
	var out []byte
	for i, d := range []byte(intPart) {
		if i > 0 && (len(intPart)-i)%3 == 0 {
			out = append(out, '.')
		}
		out = append(out, d)
	}
	return sign + string(out) + frac
}

// decodeText turns bytes into a string: strips a UTF-8 BOM and falls
// back to Latin-1 mapping when the bytes are not valid UTF-8 (old
// Spanish Windows files), instead of producing replacement glyphs.
func decodeText(data []byte) string {
	data = trimBOM(data)
	if utf8.Valid(data) {
		return string(data)
	}
	runes := make([]rune, len(data))
	for i, byt := range data {
		runes[i] = rune(byt)
	}
	return string(runes)
}

func trimBOM(data []byte) []byte {
	return []byte(strings.TrimPrefix(string(data), "\ufeff"))
}

func isSpaceRune(r rune) bool { return unicode.IsSpace(r) }
