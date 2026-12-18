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
//     Excel date-formatted cells rendered as dates. Numeric totals
//     and group leaders (sum by category) aggregate in streaming
//     over EVERY row, not only the kept sample.
//   - GPX (haversine distance, elevation gain/loss) and KML
//     (spherical polygon area in hectares, perimeter, line length),
//     also streamed point by point.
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
	"bytes"
	"errors"
	"fmt"
	"io"
	"math"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/iglm/chase/internal/decimalx"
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
	MaxRows              int   // rows KEPT in memory per sheet (sample); every row is still counted, aggregated and searched in streaming
	MaxColumns           int   // columns kept/aggregated per row
	MaxSheets            int   // sheets/tables kept
	MaxTextBytes         int   // extracted text kept in memory
	MaxZipEntries        int   // entries allowed in a ZIP-based file
	MaxUncompressedBytes int64 // total decompressed bytes read from a ZIP (only relevant entries are decompressed)
	// MaxCompressionRatio is the zip-bomb guard for large entries
	// (>10 MiB decompressed): uncompressed/compressed above this is
	// rejected. Varied sheet XML compresses ~10-30:1, repetitive
	// real sheets up to ~400:1, a zeros bomb ~1027:1. The main
	// guard is the total decompressed budget + streaming + time.
	MaxCompressionRatio float64
	// MaxDuration bounds one extraction. On expiry the partial
	// result is returned with a note saying what was read, never
	// an error that hands the task back.
	MaxDuration time.Duration
	// SearchQuery, when set, collects matching rows in streaming
	// (space-separated terms, any term matches, accent-insensitive)
	// into Document.Hits, up to MaxSearchHits (default 200). This
	// searches ALL rows, not only the kept sample.
	SearchQuery   string
	MaxSearchHits int
	// OnProgress, when set, is called every 50000 rows read.
	OnProgress func(rows int)
}

// DefaultLimits returns the limits used by the package-level helpers.
// Owner-first (M-328): no artificial row/entry caps that bounce real
// field files back at the owner. A 777-entry workbook and a
// 500000-row sheet are normal work: parsing streams, aggregates and
// search cover every row, and only a bounded sample is kept in RAM.
// What remains is real safety: total decompressed bytes, per-entry
// compression ratio (zip bomb), a time bound with partial results,
// and the kept-sample size (memory). The owner can raise/lower the
// main bounds by environment: CHASE_OFFICE_MAX_FILE_MB,
// CHASE_OFFICE_ZIP_ENTRIES, CHASE_OFFICE_UNCOMPRESSED_MB,
// CHASE_OFFICE_TIMEOUT_SECONDS, CHASE_OFFICE_ROWS_KEPT.
func DefaultLimits() Limits {
	l := Limits{
		MaxFileBytes:         512 << 20, // 512 MiB on disk (streamed, not loaded)
		MaxRows:              10000,     // sample kept per sheet; all rows counted/aggregated
		MaxColumns:           16384,     // Excel's own column maximum
		MaxSheets:            1024,
		MaxTextBytes:         8 << 20, // 8 MiB of text kept
		MaxZipEntries:        8192,
		MaxUncompressedBytes: 2 << 30, // 2 GiB decompressed, streamed
		MaxCompressionRatio:  500,     // zeros-bomb is ~1027:1; repetitive real sheets reach ~400:1
		MaxDuration:          5 * time.Minute,
		MaxSearchHits:        200,
	}
	if v := envInt64("CHASE_OFFICE_MAX_FILE_MB"); v > 0 {
		l.MaxFileBytes = v << 20
	}
	if v := envInt64("CHASE_OFFICE_ZIP_ENTRIES"); v > 0 {
		l.MaxZipEntries = int(v)
	}
	if v := envInt64("CHASE_OFFICE_UNCOMPRESSED_MB"); v > 0 {
		l.MaxUncompressedBytes = v << 20
	}
	if v := envInt64("CHASE_OFFICE_TIMEOUT_SECONDS"); v > 0 {
		l.MaxDuration = time.Duration(v) * time.Second
	}
	if v := envInt64("CHASE_OFFICE_ROWS_KEPT"); v > 0 {
		l.MaxRows = int(v)
	}
	return l
}

func envInt64(name string) int64 {
	v, err := strconv.ParseInt(strings.TrimSpace(os.Getenv(name)), 10, 64)
	if err != nil || v <= 0 {
		return 0
	}
	return v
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
	if l.MaxCompressionRatio <= 0 {
		l.MaxCompressionRatio = d.MaxCompressionRatio
	}
	if l.MaxDuration <= 0 {
		l.MaxDuration = d.MaxDuration
	}
	if l.MaxSearchHits <= 0 {
		l.MaxSearchHits = d.MaxSearchHits
	}
	return l
}

// ColumnStats aggregates the numeric cells of one column. Column is
// 1-based; Header is the first-row label when there is one.
type ColumnStats struct {
	Sheet  string
	Column int
	Header string
	Count  int
	Sum    float64
	// SumExact is the exact decimal total in es-CO format
	// ("20.050.000", "0,01"), accumulated from the original cell
	// text with decimalx — never float64. Empty when a cell was
	// numeric only as float (Inf/NaN spellings); display falls
	// back to Sum then. MinExact/MaxExact likewise.
	SumExact string
	Average  float64
	Min      float64
	MinExact string
	Max      float64
	MaxExact string
}

// SheetInfo describes one sheet/table without its cell data.
type SheetInfo struct {
	Name string
	Rows int // rows seen, including header/footer and any not kept due to limits
	// DataRows counts only data rows: header, cached TOTAL footer
	// and empty rows excluded. This is the "filas de datos" figure
	// answers must quote; Rows is the raw read count.
	DataRows  int
	HasHeader bool
	Columns   int // widest row seen
	Header    []string
	Numeric   []ColumnStats
}

// Info is the cheap ficha data: what the file is, how big, what
// sheets/columns it has and what its numeric columns add up to.
type Info struct {
	Name       string
	Format     string // csv, tsv, txt, md, json, html, docx, odt, xlsx, ods
	SizeBytes  int64
	Sheets     []SheetInfo
	Rows       int // total rows read across sheets (all of them, streaming)
	DataRows   int // data rows across sheets, header/footer/empty excluded
	RowsKept   int // rows kept in memory as sample
	ZipEntries int // entries in the ZIP container (xlsx/docx/ods/odt), 0 otherwise
	Columns    int // widest sheet
	Lines      int // lines of extracted text kept
	Words      int // words of extracted text kept
	Characters int // runes of extracted text kept
	Truncated  bool
	Notes      []string
	// Leaders are the streaming group-by winners: for each text
	// column and numeric column, the category with the highest
	// sum over all rows read (never just the kept sample).
	Leaders []GroupLeader
	// DirtyCells are the named non-numeric cells inside numeric
	// columns, excluded from every total (DirtyCount is the true
	// total when the named list is capped).
	DirtyCells []DirtyCell
	DirtyCount int
	// CachedTotals are the excluded footer TOTAL values with
	// their discrepancy against the recomputed sums.
	CachedTotals []CachedTotal
	// Products are the recomputed cantidad×precio aggregations;
	// the cached total column is never the authority.
	Products []ProductTotal
	// GroupSums are the bounded group-by sums behind filter
	// questions (Lote=Norte), over every row read.
	GroupSums []GroupSum
	// Geo carries GPX/KML measurements when Format is gpx or kml.
	Geo *GeoInfo
}

// GroupLeader is one verified group-by winner.
type GroupLeader struct {
	Sheet       string
	GroupColumn int // 1-based
	GroupHeader string
	ValueColumn int // 1-based
	ValueHeader string
	Leader      string
	LeaderSum   float64
	// LeaderSumExact is the winning sum as exact es-CO decimal.
	LeaderSumExact string
	LeaderCount    int
	Groups         int
	Tied           int // other groups with the same winning sum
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
	// Hits are the streaming search matches over ALL rows when
	// Limits.SearchQuery was set (not only the kept sample).
	Hits []Hit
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

// source is one input: random access for ZIP containers, a fresh
// stream for delimited/text, and readAll only for the formats that
// genuinely need the whole input (JSON/HTML, still size-bounded).
type source struct {
	name    string
	size    int64
	ra      io.ReaderAt
	open    func() (io.ReadCloser, error)
	readAll func() ([]byte, error)
}

// Extract implements Extract with this Reader's limits. The file is
// streamed from disk: a 500000-row workbook never lands whole in RAM.
func (r *Reader) Extract(path string) (Document, error) {
	lim := r.limits()
	fi, err := os.Stat(path)
	if err != nil {
		return Document{}, err
	}
	if fi.Size() > lim.MaxFileBytes {
		return Document{}, fmt.Errorf("%w: %s pesa %d bytes y el límite es %d (súbelo con CHASE_OFFICE_MAX_FILE_MB)", ErrTooLarge, filepath.Base(path), fi.Size(), lim.MaxFileBytes)
	}
	f, err := os.Open(path)
	if err != nil {
		return Document{}, err
	}
	defer f.Close()
	src := source{
		name: filepath.Base(path), size: fi.Size(), ra: f,
		open: func() (io.ReadCloser, error) { return os.Open(path) },
		readAll: func() ([]byte, error) {
			rc, err := os.Open(path)
			if err != nil {
				return nil, err
			}
			defer rc.Close()
			return io.ReadAll(io.LimitReader(rc, lim.MaxFileBytes+1))
		},
	}
	return r.extractSource(src)
}

// ExtractBytes implements ExtractBytes with this Reader's limits.
func (r *Reader) ExtractBytes(name string, data []byte) (Document, error) {
	lim := r.limits()
	if int64(len(data)) > lim.MaxFileBytes {
		return Document{}, fmt.Errorf("%w: %s pesa %d bytes y el límite es %d (súbelo con CHASE_OFFICE_MAX_FILE_MB)", ErrTooLarge, name, len(data), lim.MaxFileBytes)
	}
	src := source{
		name: name, size: int64(len(data)), ra: bytes.NewReader(data),
		open:    func() (io.ReadCloser, error) { return io.NopCloser(bytes.NewReader(data)), nil },
		readAll: func() ([]byte, error) { return data, nil },
	}
	return r.extractSource(src)
}

func (r *Reader) extractSource(src source) (Document, error) {
	lim := r.limits()
	format := formatOf(src.name)
	if format == "" {
		return Document{}, fmt.Errorf("%w: %q (soportados: csv, tsv, txt, md, json, html, docx, odt, xlsx, ods, gpx, kml)", ErrUnsupported, src.name)
	}
	b := &builder{lim: lim, deadline: time.Now().Add(lim.MaxDuration)}
	b.info.Name = src.name
	b.info.Format = format
	b.info.SizeBytes = src.size
	for _, term := range strings.Fields(fold(lim.SearchQuery)) {
		if len(term) >= 3 {
			b.queryTerms = append(b.queryTerms, term)
		}
	}

	var err error
	switch format {
	case "csv", "tsv":
		var rc io.ReadCloser
		if rc, err = src.open(); err == nil {
			err = b.parseDelimited(rc, format)
			rc.Close()
		}
	case "txt", "md":
		var rc io.ReadCloser
		if rc, err = src.open(); err == nil {
			b.parsePlainText(rc)
			rc.Close()
		}
	case "json":
		var data []byte
		if data, err = src.readAll(); err == nil {
			err = b.parseJSON(data)
		}
	case "html":
		var data []byte
		if data, err = src.readAll(); err == nil {
			b.parseHTML(data)
		}
	case "docx":
		err = b.parseDOCX(src)
	case "odt":
		err = b.parseODT(src)
	case "xlsx":
		err = b.parseXLSX(src)
	case "ods":
		err = b.parseODS(src)
	case "gpx", "kml":
		var rc io.ReadCloser
		if rc, err = src.open(); err == nil {
			err = b.parseGeo(rc, format)
			rc.Close()
		}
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
	case "gpx":
		return "gpx"
	case "kml":
		return "kml"
	default:
		return ""
	}
}

// sheetAgg aggregates one sheet in streaming: header detection on
// the first row, then numeric totals over EVERY row, kept or not.
type sheetAgg struct {
	header   []string
	checked  bool // first row seen
	isHeader bool
	stats    map[int]*ColumnStats
	// Pregunta analysis (pregunta.go): data rows excluding header
	// and cached footer totals, dirty-cell candidates, and the
	// cantidad×precio product with its cached-total shadow.
	dataRows     int
	dirty        map[int][]DirtyCell
	dirtyCount   map[int]int
	cachedFooter []cachedFooterRow
	qtyCol       int
	priceCol     int
	totalCol     int
	virtualCol   int // derived cantidad×precio column, -1 = none
	prodRows     int
	prodSum      float64
	cachedRows   int
	cachedSum    float64
	// Exact decimal shadows of every total above (decimalx, from
	// cell text): money totals never accumulate in float64.
	exactStats      map[int]decimalx.Decimal
	exactCounts     map[int]int
	prodExact       decimalx.Decimal
	prodExactRows   int
	cachedExact     decimalx.Decimal
	cachedExactRows int
}

type cachedFooterRow struct {
	row         int
	label       string
	values      map[int]float64
	valuesExact map[int]decimalx.Decimal
}

// builder accumulates a Document under the limits.
type builder struct {
	lim    Limits
	info   Info
	text   strings.Builder
	sheets []Sheet
	// seenRows/seenCols track true sizes per sheet index even when
	// rows beyond the kept sample are not stored.
	seenRows []int
	seenCols []int
	aggs     []*sheetAgg
	// groups[sheet][col][key] aggregates numeric sums per category
	// in streaming; groupOverflow marks columns whose distinct keys
	// exceeded the cap, so no leader is claimed for them (blocking
	// verification: an unverifiable leader is never reported).
	groups        []map[int]map[string]*groupAgg
	groupOverflow []map[int]bool
	groupEntries  int

	queryTerms []string
	hits       []Hit
	totalRows  int
	deadline   time.Time
	timedOut   bool
}

// textFull reports whether the kept-text budget is spent, so parsers
// skip joining rows nobody will store.
func (b *builder) textFull() bool { return b.text.Len() >= b.lim.MaxTextBytes }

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
	b.aggs = append(b.aggs, &sheetAgg{stats: map[int]*ColumnStats{},
		exactStats: map[int]decimalx.Decimal{}, exactCounts: map[int]int{},
		qtyCol: -1, priceCol: -1, totalCol: -1, virtualCol: -1})
	b.groups = append(b.groups, map[int]map[string]*groupAgg{})
	b.groupOverflow = append(b.groupOverflow, map[int]bool{})
	return len(b.sheets) - 1
}

// addRow records one row in streaming: always counted, aggregated
// and searched; kept in memory only within the sample cap. There is
// no row-count limit on reading — 500000 rows aggregate exactly like
// 50, in bounded memory.
func (b *builder) addRow(sheetIdx int, row []string) {
	if sheetIdx < 0 {
		b.info.Truncated = true
		return
	}
	b.seenRows[sheetIdx]++
	b.totalRows++
	if b.totalRows%50000 == 0 && b.lim.OnProgress != nil {
		b.lim.OnProgress(b.totalRows)
	}
	if b.totalRows%4096 == 0 && !b.timedOut && time.Now().After(b.deadline) {
		b.timedOut = true
		b.info.Truncated = true
	}
	if len(row) > b.seenCols[sheetIdx] {
		b.seenCols[sheetIdx] = len(row)
	}
	agg := b.aggs[sheetIdx]
	if !agg.checked {
		agg.checked = true
		for _, cell := range row {
			if strings.TrimSpace(cell) != "" {
				if _, ok := ParseNumber(cell); !ok {
					agg.isHeader = true
				}
				break
			}
		}
		if agg.isHeader {
			agg.header = append([]string(nil), row...)
			agg.detectProductCols()
		}
	}
	isHeaderRow := agg.isHeader && b.seenRows[sheetIdx] == 1
	// Cached footer TOTAL row: recorded for its discrepancy and
	// excluded from every aggregate, never summed a second time.
	if !isHeaderRow {
		if label, isFooter := agg.cachedTotalRow(row); isFooter {
			values := map[int]float64{}
			valuesExact := map[int]decimalx.Decimal{}
			for col, cell := range row {
				if v, ok := ParseNumber(cell); ok {
					values[col] = v
					if d, ok := ParseDecimal(cell); ok {
						valuesExact[col] = d
					}
				}
			}
			agg.cachedFooter = append(agg.cachedFooter, cachedFooterRow{
				row: b.seenRows[sheetIdx], label: label, values: values, valuesExact: valuesExact})
		} else if anyNonEmpty(row) {
			agg.dataRows++
			cols := len(row)
			if cols > b.lim.MaxColumns {
				cols = b.lim.MaxColumns
			}
			width := cols
			if agg.virtualCol >= width {
				width = agg.virtualCol + 1
			}
			vals := make([]float64, width)
			isNum := make([]bool, width)
			valsExact := make([]decimalx.Decimal, width)
			isExact := make([]bool, width)
			for col := 0; col < cols; col++ {
				v, ok := ParseNumber(row[col])
				if !ok {
					if strings.TrimSpace(row[col]) != "" {
						agg.recordDirty(b.sheets[sheetIdx].Name, b.seenRows[sheetIdx], col, row[col])
					}
					continue
				}
				vals[col], isNum[col] = v, true
				if d, ok := ParseDecimal(row[col]); ok {
					valsExact[col], isExact[col] = d, true
					agg.exactStats[col] = agg.exactStats[col].Add(d)
					agg.exactCounts[col]++
				}
				st := agg.stats[col]
				if st == nil {
					st = &ColumnStats{Sheet: b.sheets[sheetIdx].Name, Column: col + 1, Min: v, Max: v}
					if agg.isHeader && col < len(agg.header) {
						st.Header = strings.TrimSpace(agg.header[col])
						if col == agg.totalCol && agg.virtualCol >= 0 {
							st.Header += " (cacheado, excluido)"
						}
					}
					agg.stats[col] = st
				}
				if v < st.Min {
					st.Min = v
					if isExact[col] {
						st.MinExact = valsExact[col].FormatES()
					}
				}
				if v > st.Max {
					st.Max = v
					if isExact[col] {
						st.MaxExact = valsExact[col].FormatES()
					}
				}
				if st.Count == 0 && isExact[col] {
					st.MinExact = valsExact[col].FormatES()
					st.MaxExact = valsExact[col].FormatES()
				}
				st.Count++
				st.Sum += v
			}
			// cantidad×precio recalculado: la autoridad es el
			// producto fila a fila, no el total cacheado.
			if agg.virtualCol >= 0 && agg.qtyCol < cols && agg.priceCol < cols &&
				isNum[agg.qtyCol] && isNum[agg.priceCol] {
				prod := vals[agg.qtyCol] * vals[agg.priceCol]
				vals[agg.virtualCol], isNum[agg.virtualCol] = prod, true
				if isExact[agg.qtyCol] && isExact[agg.priceCol] {
					// 0,1×0,1 exacto: el producto nace del texto
					// de las celdas, no del float.
					pd := valsExact[agg.qtyCol].Mul(valsExact[agg.priceCol])
					valsExact[agg.virtualCol], isExact[agg.virtualCol] = pd, true
					agg.prodExact = agg.prodExact.Add(pd)
					agg.exactStats[agg.virtualCol] = agg.exactStats[agg.virtualCol].Add(pd)
					agg.exactCounts[agg.virtualCol]++
					agg.prodExactRows++
				}
				agg.prodRows++
				agg.prodSum += prod
				st := agg.stats[agg.virtualCol]
				if st == nil {
					st = &ColumnStats{Sheet: b.sheets[sheetIdx].Name, Column: agg.virtualCol + 1,
						Min: prod, Max: prod,
						Header: strings.TrimSpace(agg.header[agg.qtyCol]) + " × " +
							strings.TrimSpace(agg.header[agg.priceCol]) + " (recalculado)"}
					agg.stats[agg.virtualCol] = st
				}
				if prod < st.Min {
					st.Min = prod
					if isExact[agg.virtualCol] {
						st.MinExact = valsExact[agg.virtualCol].FormatES()
					}
				}
				if prod > st.Max {
					st.Max = prod
					if isExact[agg.virtualCol] {
						st.MaxExact = valsExact[agg.virtualCol].FormatES()
					}
				}
				if st.Count == 0 && isExact[agg.virtualCol] {
					st.MinExact = valsExact[agg.virtualCol].FormatES()
					st.MaxExact = valsExact[agg.virtualCol].FormatES()
				}
				st.Count++
				st.Sum += prod
			}
			if agg.totalCol >= 0 && agg.totalCol < cols && isNum[agg.totalCol] {
				agg.cachedRows++
				agg.cachedSum += vals[agg.totalCol]
				if isExact[agg.totalCol] {
					agg.cachedExact = agg.cachedExact.Add(valsExact[agg.totalCol])
					agg.cachedExactRows++
				}
			}
			b.addGroups(sheetIdx, row, vals, isNum, valsExact, isExact)
		}
	}
	if len(b.queryTerms) > 0 && len(b.hits) < b.lim.MaxSearchHits {
		for col, cell := range row {
			folded := fold(cell)
			matched := false
			for _, term := range b.queryTerms {
				if strings.Contains(folded, term) {
					matched = true
					break
				}
			}
			if matched {
				text := strings.Join(row, " | ")
				if len(text) > 400 {
					text = truncateUTF8(text, 400) + "…"
				}
				b.hits = append(b.hits, Hit{Sheet: b.sheets[sheetIdx].Name, Row: b.seenRows[sheetIdx], Column: col + 1, Text: text})
				break
			}
		}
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
	b.info.Words = 0
	{
		inWord := false
		for _, r := range text {
			if unicode.IsSpace(r) {
				inWord = false
			} else if !inWord {
				inWord = true
				b.info.Words++
			}
		}
	}
	b.info.Characters = utf8.RuneCountInString(text)

	for i, sheet := range b.sheets {
		agg := b.aggs[i]
		si := SheetInfo{Name: sheet.Name, Rows: b.seenRows[i], DataRows: agg.dataRows,
			HasHeader: agg.isHeader, Columns: b.seenCols[i]}
		if agg.isHeader {
			si.Header = append([]string(nil), agg.header...)
		} else if len(sheet.Rows) > 0 {
			si.Header = append([]string(nil), sheet.Rows[0]...)
		}
		cols := make([]int, 0, len(agg.stats))
		for col := range agg.stats {
			cols = append(cols, col)
		}
		sort.Ints(cols)
		for _, col := range cols {
			st := *agg.stats[col]
			if st.Count > 0 {
				st.Average = st.Sum / float64(st.Count)
				if d, ok := agg.exactStats[col]; ok && agg.exactCounts[col] == st.Count {
					st.SumExact = d.FormatES()
				}
				si.Numeric = append(si.Numeric, st)
			}
		}
		b.info.Sheets = append(b.info.Sheets, si)
		b.info.Rows += si.Rows
		b.info.DataRows += si.DataRows
		b.info.RowsKept += len(sheet.Rows)
		if si.Columns > b.info.Columns {
			b.info.Columns = si.Columns
		}
	}
	if b.info.Rows > b.info.RowsKept {
		b.note("leí %s filas completas en streaming para conteos, totales y búsqueda; en memoria guardé una muestra de %s filas (el resto no se cargó en RAM)",
			formatES(float64(b.info.Rows), 0), formatES(float64(b.info.RowsKept), 0))
	}
	b.finishAnalysis()
	b.info.Leaders = b.computeLeaders()
	if b.timedOut {
		b.note("se acabó el tiempo de lectura (%s) y paré ahí: lo de arriba es lo que alcancé a leer; súbelo con CHASE_OFFICE_TIMEOUT_SECONDS si quieres que siga más", b.lim.MaxDuration)
	}
	return Document{Info: b.info, Text: text, Sheets: b.sheets, Hits: b.hits}
}

// ParseNumber parses a cell as a number, accepting Colombian and
// machine formats: "$ 1.234.567,89", "1,234.56", "1234,56", "12 %",
// "(1.234)" for negatives. Colombian convention wins for a lone dot
// grouping thousands: "9.500" reads 9500 and "$9.500" reads 9500,
// never 9.5. A single comma is a decimal comma ("1,234" reads
// 1.234), and a dot that does not group by three stays a decimal
// point ("0.500" reads 0.5, "1234.56" reads 1234.56).
func ParseNumber(s string) (float64, bool) {
	plain, ok := normalizeNumber(s)
	if !ok {
		return 0, false
	}
	v, err := strconv.ParseFloat(plain, 64)
	if err != nil {
		return 0, false
	}
	return v, true
}

// ParseDecimal is ParseNumber's exact twin: same Colombian
// reading of the cell, but the value is a decimalx.Decimal built
// from the cell text, so totals and cantidad×precio products
// accumulate exactly (0,1×0,1 = 0,01, never float noise).
// ok=false for float-only spellings (Inf/NaN) ParseNumber accepts.
func ParseDecimal(s string) (decimalx.Decimal, bool) {
	plain, ok := normalizeNumber(s)
	if !ok {
		return decimalx.Decimal{}, false
	}
	d, err := decimalx.ParsePlain(plain)
	if err != nil {
		return decimalx.Decimal{}, false
	}
	return d, true
}

// normalizeNumber rewrites a cell to a plain machine decimal
// ("-1234.56"), applying the Colombian rules documented on
// ParseNumber. ok=false when the cell is not numeric at all.
func normalizeNumber(s string) (string, bool) {
	s = strings.TrimSpace(s)
	if s == "" {
		return "", false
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
		return "", false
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
	case esMilesConPunto(s): // 9.500 y 1.234.567: miles es-CO
		s = strings.ReplaceAll(s, ".", "")
	case strings.Count(s, ".") > 1: // 1.234.567
		s = strings.ReplaceAll(s, ".", "")
	}
	if neg {
		if strings.HasPrefix(s, "-") {
			s = s[1:]
		} else {
			s = "-" + s
		}
	}
	return s, true
}

// exactOr renders an exact es-CO total when one was accumulated,
// else the float total the Colombian way. Display code must use
// this for totals so money never prints float noise or rounds
// silently to two decimals.
func exactOr(exact string, v float64) string {
	if exact != "" {
		return exact
	}
	return formatES(v, -1)
}

// esMilesConPunto reports whether s groups thousands with dots the
// Colombian way: a first group of 1-3 digits not starting with zero,
// then one or more groups of exactly three digits ("9.500",
// "12.345", "1.234.567"). "0.500" and "1234.567" do not qualify and
// keep reading as decimals.
func esMilesConPunto(s string) bool {
	s = strings.TrimPrefix(strings.TrimPrefix(s, "-"), "+")
	parts := strings.Split(s, ".")
	if len(parts) < 2 || len(parts[0]) == 0 || len(parts[0]) > 3 || parts[0][0] == '0' {
		return false
	}
	for _, p := range parts {
		if p == "" {
			return false
		}
		for i := 0; i < len(p); i++ {
			if p[i] < '0' || p[i] > '9' {
				return false
			}
		}
	}
	for _, p := range parts[1:] {
		if len(p) != 3 {
			return false
		}
	}
	return true
}

// Search finds query (case- and accent-insensitive) in the kept
// sample when the document has sheets, otherwise in text lines.
// For searching every row of a huge file, set Limits.SearchQuery at
// extraction time (streaming, Document.Hits). limit <= 0 means 20;
// the hard cap is 1000. Zero model tokens.
func (d Document) Search(query string, limit int) []Hit {
	query = fold(strings.TrimSpace(query))
	if query == "" {
		return nil
	}
	if limit <= 0 {
		limit = 20
	}
	if limit > 1000 {
		limit = 1000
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
		fmt.Fprintf(&b, "\nHojas/tablas: %d · %s filas de datos (sin contar encabezado; %s filas leídas en total) · columnas (máx.): %d",
			len(i.Sheets), formatES(float64(i.DataRows), 0), formatES(float64(i.Rows), 0), i.Columns)
		for _, s := range i.Sheets {
			fmt.Fprintf(&b, "\n- %s: %s filas de datos × %d columnas (%s filas leídas%s)", s.Name,
				formatES(float64(s.DataRows), 0), s.Columns, formatES(float64(s.Rows), 0),
				headerNote(s))
			if len(s.Header) > 0 && anyNonEmpty(s.Header) {
				fmt.Fprintf(&b, "\n  Columnas: %s", strings.Join(trimmed(s.Header), " | "))
			}
			for _, st := range s.Numeric {
				label := st.Header
				if label == "" {
					label = fmt.Sprintf("columna %d", st.Column)
				}
				fmt.Fprintf(&b, "\n  %s: %d valores numéricos, total %s, promedio %s, mín. %s, máx. %s",
					label, st.Count, exactOr(st.SumExact, st.Sum), formatES(st.Average, -1),
					exactOr(st.MinExact, st.Min), exactOr(st.MaxExact, st.Max))
			}
		}
	}
	for _, l := range i.Leaders {
		fmt.Fprintf(&b, "\nLíder en %s por %s: %s con %s (%d filas, %d grupos)",
			leaderLabel(l.ValueHeader, l.ValueColumn), leaderLabel(l.GroupHeader, l.GroupColumn),
			l.Leader, exactOr(l.LeaderSumExact, l.LeaderSum), l.LeaderCount, l.Groups)
		if l.Tied > 0 {
			fmt.Fprintf(&b, " — empate con %d grupo(s) más", l.Tied)
		}
	}
	if i.Geo != nil {
		b.WriteString("\n" + i.Geo.FichaLines())
	}
	if i.Words > 0 || len(i.Sheets) == 0 {
		fmt.Fprintf(&b, "\nTexto extraído: %s palabras, %s líneas, %s caracteres",
			formatES(float64(i.Words), 0), formatES(float64(i.Lines), 0), formatES(float64(i.Characters), 0))
	}
	if i.Truncated && i.Rows <= i.RowsKept {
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

// FichaCompact is the human summary shown in chat when a document
// arrives: at most ~15 lines, sheets/rows/named columns and what it
// contains. Per-column statistics are never dumped unless asked.
func (i Info) FichaCompact() string {
	var b strings.Builder
	fmt.Fprintf(&b, "Archivo: %s (%s, %s)", i.Name, strings.ToUpper(i.Format), humanBytes(i.SizeBytes))
	if len(i.Sheets) > 0 {
		fmt.Fprintf(&b, "\nHojas: %d · %s filas de datos (sin contar encabezado; %s filas leídas en total) · columnas (máx.): %d",
			len(i.Sheets), formatES(float64(i.DataRows), 0), formatES(float64(i.Rows), 0), i.Columns)
		for idx, s := range i.Sheets {
			if idx >= 6 {
				fmt.Fprintf(&b, "\n- … y %d hojas más", len(i.Sheets)-6)
				break
			}
			fmt.Fprintf(&b, "\n- %s: %s filas de datos × %d columnas (%s filas leídas%s)", s.Name,
				formatES(float64(s.DataRows), 0), s.Columns, formatES(float64(s.Rows), 0), headerNote(s))
			if len(s.Header) > 0 && anyNonEmpty(s.Header) {
				cols := trimmed(s.Header)
				shown := cols
				if len(shown) > 8 {
					shown = append(append([]string{}, shown[:8]...), fmt.Sprintf("… +%d columnas", len(cols)-8))
				}
				fmt.Fprintf(&b, "\n  Columnas: %s", strings.Join(shown, " | "))
			}
		}
	}
	if i.Geo != nil {
		b.WriteString("\n" + i.Geo.FichaLines())
	}
	for idx, l := range i.Leaders {
		if idx >= 6 {
			fmt.Fprintf(&b, "\n- … y %d líderes más por grupo", len(i.Leaders)-6)
			break
		}
		fmt.Fprintf(&b, "\n- Líder en %s por %s: %s con %s (%d filas, %d grupos)",
			leaderLabel(l.ValueHeader, l.ValueColumn), leaderLabel(l.GroupHeader, l.GroupColumn),
			l.Leader, exactOr(l.LeaderSumExact, l.LeaderSum), l.LeaderCount, l.Groups)
	}
	for _, p := range i.Products {
		if p.HasCached && math.Abs(p.Discrepancy) > discrepancyTol(p.Recomputed) {
			fmt.Fprintf(&b, "\n- Ojo: total cacheado (%s) excluido; %s × %s recalculado suma %s; discrepancia %s.",
				exactOr(p.CachedExact, p.Cached), p.QtyHeader, p.PriceHeader,
				exactOr(p.RecomputedExact, p.Recomputed), exactOr(p.DiscrepancyExact, p.Discrepancy))
		}
	}
	if i.DirtyCount > 0 && len(i.DirtyCells) > 0 {
		dc := i.DirtyCells[0]
		fmt.Fprintf(&b, "\n- Celdas sucias excluidas de los totales: %d (p. ej. %s (%s)=«%s»).",
			i.DirtyCount, dc.Ref, leaderLabel(dc.Header, dc.Column), dc.Value)
	}
	if i.Words > 0 {
		fmt.Fprintf(&b, "\nContenido: %s palabras de texto extraído.", formatES(float64(i.Words), 0))
	}
	return b.String()
}

func (d Document) FichaCompact() string { return d.Info.FichaCompact() }

// headerNote clarifies the raw read count against data rows.
func headerNote(s SheetInfo) string {
	if s.HasHeader {
		return ", con encabezado"
	}
	return ", sin encabezado detectado"
}

func leaderLabel(header string, col int) string {
	if strings.TrimSpace(header) != "" {
		return header
	}
	return fmt.Sprintf("columna %d", col)
}

// groupAgg accumulates one category's numeric sums in streaming.
type groupAgg struct {
	count       int
	sums        map[int]float64
	sumsExact   map[int]decimalx.Decimal
	countsExact map[int]int
	counts      map[int]int // numeric values seen per value column
}

const (
	maxGroupColumns  = 16   // text columns considered for group-by
	maxGroupKeys     = 1000 // distinct categories per column
	maxGroupEntries  = 20000
	maxGroupKeyRunes = 120
)

// addGroups folds one data row into the per-category sums. Only
// bounded state is kept: past the caps the column is marked
// overflow and computeLeaders claims nothing for it.
func (b *builder) addGroups(sheetIdx int, row []string, vals []float64, isNum []bool, valsExact []decimalx.Decimal, isExact []bool) {
	cols := len(row)
	if cols > maxGroupColumns {
		cols = maxGroupColumns
	}
	agg := b.aggs[sheetIdx]
	for col := 0; col < cols; col++ {
		if b.groupOverflow[sheetIdx][col] {
			continue
		}
		// Numeric cells are values, not categories — except in a
		// category column (Lote 3, código 104), where the number
		// IS the filter key.
		if col < len(isNum) && isNum[col] &&
			!(agg.isHeader && col < len(agg.header) && isCategoryHeader(agg.header[col])) {
			continue
		}
		key := strings.TrimSpace(row[col])
		if key == "" || utf8.RuneCountInString(key) > maxGroupKeyRunes {
			continue
		}
		byKey := b.groups[sheetIdx][col]
		if byKey == nil {
			byKey = map[string]*groupAgg{}
			b.groups[sheetIdx][col] = byKey
		}
		ga := byKey[key]
		if ga == nil {
			if len(byKey) >= maxGroupKeys || b.groupEntries >= maxGroupEntries {
				// Too many categories: leader would be a guess.
				b.groupOverflow[sheetIdx][col] = true
				delete(b.groups[sheetIdx], col)
				continue
			}
			ga = &groupAgg{sums: map[int]float64{}, sumsExact: map[int]decimalx.Decimal{},
				countsExact: map[int]int{}, counts: map[int]int{}}
			byKey[key] = ga
			b.groupEntries++
		}
		ga.count++
		for j := 0; j < len(vals); j++ {
			if isNum[j] && j != col {
				ga.sums[j] += vals[j]
				if j < len(isExact) && isExact[j] {
					ga.sumsExact[j] = ga.sumsExact[j].Add(valsExact[j])
					ga.countsExact[j]++
				}
				ga.counts[j]++
			}
		}
	}
}

// computeLeaders picks, per sheet, the winning category for every
// (text column, numeric column) pair. Verification is blocking:
// the winner is recomputed in a second independent pass over the
// aggregates and cross-checked against the column total; any
// mismatch drops that leader instead of reporting a wrong figure.
func (b *builder) computeLeaders() []GroupLeader {
	var out []GroupLeader
	for i, sheet := range b.sheets {
		agg := b.aggs[i]
		dataRows := agg.dataRows
		if dataRows < 2 {
			continue
		}
		// Numeric value columns: majority-numeric, so IDs/dates
		// rendered as text and stray numbers do not pose as totals.
		// The cached total column never leads: the recomputed
		// cantidad×precio column does.
		var valueCols []int
		for col, st := range agg.stats {
			if col == agg.totalCol && agg.virtualCol >= 0 {
				continue
			}
			if st.Count*2 >= dataRows {
				valueCols = append(valueCols, col)
			}
		}
		sort.Ints(valueCols)
		var groupCols []int
		for col := range b.groups[i] {
			groupCols = append(groupCols, col)
		}
		sort.Ints(groupCols)
		for gc := range b.groupOverflow[i] {
			if b.groupOverflow[i][gc] {
				hdr := ""
				if agg.isHeader && gc < len(agg.header) {
					hdr = strings.TrimSpace(agg.header[gc])
				}
				b.note("líder por %s no verificable: más de %d grupos distintos en esa columna; no afirmo un ganador sin verificarlo sobre todas las filas",
					leaderLabel(hdr, gc+1), maxGroupKeys)
			}
		}
		for _, gc := range groupCols {
			byKey := b.groups[i][gc]
			// Un solo grupo también tiene líder verificable (él
			// mismo); sin grupos no hay nada que afirmar.
			if len(byKey) < 1 || b.groupOverflow[i][gc] {
				continue
			}
			for _, vc := range valueCols {
				if vc == gc {
					continue
				}
				// Pass 1: winner by sum, ties broken by key for
				// determinism.
				keys := make([]string, 0, len(byKey))
				for k := range byKey {
					keys = append(keys, k)
				}
				sort.Strings(keys)
				// Exact winner when every group's sum accumulated
				// exactly: two groups a float-noise apart still
				// rank by their real decimal totals, and a tie is
				// a real tie.
				allExact := true
				for _, k := range keys {
					if byKey[k].countsExact[vc] != byKey[k].counts[vc] || byKey[k].counts[vc] == 0 {
						allExact = false
						break
					}
				}
				bestKey, bestSum, tied := "", 0.0, 0
				var bestExact decimalx.Decimal
				first := true
				for _, k := range keys {
					sum := byKey[k].sums[vc]
					cmp := 0
					if allExact && !first {
						cmp = byKey[k].sumsExact[vc].Cmp(bestExact)
					} else if !first {
						if sum > bestSum {
							cmp = 1
						} else if sum < bestSum {
							cmp = -1
						}
					}
					if first || cmp > 0 {
						bestKey, bestSum, tied, first = k, sum, 0, false
						bestExact = byKey[k].sumsExact[vc]
					} else if cmp == 0 {
						tied++
					}
				}
				// Pass 2 (blocking verification): recompute the
				// maximum and the grouped total from scratch.
				maxSum, groupedTotal, allNonNeg := 0.0, 0.0, true
				first = true
				for _, ga := range byKey {
					sum := ga.sums[vc]
					groupedTotal += sum
					if sum < 0 {
						allNonNeg = false
					}
					if first || sum > maxSum {
						maxSum, first = sum, false
					}
				}
				if maxSum != bestSum || byKey[bestKey].sums[vc] != bestSum {
					continue // unverified leader: blocked, not reported
				}
				if allNonNeg {
					if st := agg.stats[vc]; st != nil && groupedTotal > st.Sum+1e-6*max(1, st.Sum) {
						continue // grouped sums exceed the column total
					}
				}
				leaderCount := byKey[bestKey].counts[vc]
				if leaderCount == 0 {
					leaderCount = byKey[bestKey].count
				}
				l := GroupLeader{
					Sheet: sheet.Name, GroupColumn: gc + 1, ValueColumn: vc + 1,
					Leader: bestKey, LeaderSum: bestSum,
					LeaderCount: leaderCount, Groups: len(byKey), Tied: tied,
				}
				if allExact {
					l.LeaderSumExact = bestExact.FormatES()
				}
				if agg.isHeader {
					if gc < len(agg.header) {
						l.GroupHeader = strings.TrimSpace(agg.header[gc])
					}
					if vc == agg.virtualCol {
						l.ValueHeader = strings.TrimSpace(agg.header[agg.qtyCol]) + " × " +
							strings.TrimSpace(agg.header[agg.priceCol]) + " (recalculado)"
					} else if vc < len(agg.header) {
						l.ValueHeader = strings.TrimSpace(agg.header[vc])
					}
				}
				out = append(out, l)
			}
		}
	}
	return out
}
