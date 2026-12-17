// Package convert converts everyday documents with only the Go
// standard library (plus Chase's own internal/office reader):
//
//   - Tabular data between CSV, TSV, JSON, Markdown tables and HTML
//     tables (and to plain TXT). CSV delimiters are sniffed (',',
//     ';', tab, '|') because Colombian Excel exports use ';'.
//   - DOCX and ODT to Markdown or TXT, reusing internal/office's
//     exported ExtractBytes instead of duplicating its ZIP+XML
//     parsers.
//   - EPUB to Markdown or TXT with a small spine-order reader
//     (container.xml -> OPF -> XHTML chapters) built here, since
//     office does not read EPUB.
//
// Every conversion returns a loss report (acta de pérdidas): SHA-256
// of source and output, sizes, row/column counts and an itemised
// list of everything that was dropped, flattened, renamed or
// neutralised, so a caller can show exactly what did not survive
// instead of pretending the conversion was perfect.
//
// Safety is part of the contract, not an afterthought:
//
//   - Zip bombs: entry count, declared uncompressed size per entry
//     and in total, compression ratio, encrypted entries, duplicate
//     names and path-traversal names are rejected before any entry
//     is decompressed; actual decompressed bytes are re-checked
//     against the same budget while reading.
//   - XXE / entity expansion: XML and XHTML parts declaring
//     <!ENTITY ...> or a DOCTYPE internal subset are rejected.
//     A bare external DTD identifier (common in EPUB XHTML) is
//     tolerated only because nothing here ever fetches it; Go's
//     encoding/xml does not resolve external entities either.
//   - Spreadsheet formula injection: cells written to CSV/TSV that
//     a spreadsheet would execute (=, +, -, @, also after leading
//     whitespace/control characters) are neutralised with a leading
//     apostrophe and counted in the acta. Plain negative numbers
//     are left alone.
//   - HTML/Markdown output escapes cell content, so a cell holding
//     "<script>..." stays inert text.
//
// Honest limits: no formula evaluation, no macros, no OCR, no
// images/fonts/layout, no password-protected files, no DRM EPUBs.
// Exceeding a size/row/column limit is an error, never a silent
// truncation (the one exception is office-side truncation, which is
// reported in the acta and returned as ErrTruncated together with
// the partial output so the caller decides).
package convert

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// Format identifies a source or target document format.
type Format string

const (
	FormatCSV  Format = "csv"
	FormatTSV  Format = "tsv"
	FormatJSON Format = "json"
	FormatMD   Format = "md"
	FormatHTML Format = "html"
	FormatTXT  Format = "txt"
	FormatDOCX Format = "docx"
	FormatODT  Format = "odt"
	FormatEPUB Format = "epub"
)

// Errors returned by this package. Wrap-check with errors.Is.
var (
	ErrUnsupported = errors.New("convert: conversión no soportada")
	ErrCorrupt     = errors.New("convert: el archivo parece corrupto o no es lo que dice su extensión")
	ErrTooLarge    = errors.New("convert: se superó un límite de tamaño o cantidad")
	ErrUnsafe      = errors.New("convert: contenido rechazado por seguridad")
	ErrTruncated   = errors.New("convert: la extracción quedó truncada por límites")
)

// ParseFormat normalises a format name or extension ("CSV", ".csv",
// "markdown", "htm", "text") to a Format.
func ParseFormat(s string) (Format, error) {
	switch strings.ToLower(strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(s), "."))) {
	case "csv":
		return FormatCSV, nil
	case "tsv":
		return FormatTSV, nil
	case "json":
		return FormatJSON, nil
	case "md", "markdown":
		return FormatMD, nil
	case "html", "htm":
		return FormatHTML, nil
	case "txt", "text":
		return FormatTXT, nil
	case "docx":
		return FormatDOCX, nil
	case "odt":
		return FormatODT, nil
	case "epub":
		return FormatEPUB, nil
	default:
		return "", fmt.Errorf("%w: formato %q desconocido", ErrUnsupported, s)
	}
}

// FormatFromName infers the format from a file name's extension.
func FormatFromName(name string) (Format, error) {
	ext := filepath.Ext(name)
	if ext == "" {
		return "", fmt.Errorf("%w: %q no tiene extensión; indique Options.SourceFormat", ErrUnsupported, name)
	}
	return ParseFormat(ext)
}

// Extension returns the canonical file extension (without dot).
func (f Format) Extension() string { return string(f) }

// IsTabular reports whether the format is treated as a table.
func (f Format) IsTabular() bool {
	switch f {
	case FormatCSV, FormatTSV, FormatJSON, FormatMD, FormatHTML:
		return true
	}
	return false
}

// SupportedTargets lists the targets Convert accepts for a source.
func SupportedTargets(source Format) []Format {
	switch {
	case source.IsTabular():
		return []Format{FormatCSV, FormatTSV, FormatJSON, FormatMD, FormatHTML, FormatTXT}
	case source == FormatDOCX || source == FormatODT || source == FormatEPUB:
		return []Format{FormatMD, FormatTXT}
	default:
		return nil
	}
}

// Supported reports whether Convert accepts the source->target pair.
func Supported(source, target Format) bool {
	for _, t := range SupportedTargets(source) {
		if t == target {
			return true
		}
	}
	return false
}

// Limits bounds every stage. Zero fields take the defaults, so a
// partial Limits{MaxRows: 100} is fine. Exceeding a limit is an
// error, not a truncation.
type Limits struct {
	MaxInputBytes        int64   // whole source file
	MaxOutputBytes       int64   // rendered output
	MaxRows              int     // data rows in a table / rows per sheet
	MaxColumns           int     // columns in a table
	MaxCells             int     // total cells in a table
	MaxCellBytes         int     // bytes in one cell
	MaxSheets            int     // tables/sheets kept from DOCX/ODT
	MaxZipEntries        int     // entries in a ZIP-based file
	MaxUncompressedBytes int64   // total declared+actual decompressed bytes
	MaxEntryBytes        int64   // one ZIP entry, decompressed
	MaxCompressionRatio  float64 // uncompressed/compressed per entry (large entries only)
	MaxJSONDepth         int     // nesting depth accepted in JSON input
}

// DefaultLimits returns the limits used when Options.Limits is zero.
func DefaultLimits() Limits {
	// Owner-first (M-328): conversion holds the table in memory, so
	// these are memory bounds, not artificial caps — but they are
	// sized for real field files (500000 rows, 777-entry workbooks),
	// not for toy documents. Zip-bomb safety stays: total
	// decompressed bytes + per-entry ratio.
	return Limits{
		MaxInputBytes:        256 << 20, // 256 MiB
		MaxOutputBytes:       256 << 20, // 256 MiB
		MaxRows:              1000000,
		MaxColumns:           16384,
		MaxCells:             10000000,
		MaxCellBytes:         4 << 20,
		MaxSheets:            1024,
		MaxZipEntries:        8192,
		MaxUncompressedBytes: 2 << 30, // 2 GiB
		MaxEntryBytes:        1 << 30, // 1 GiB
		MaxCompressionRatio:  500,     // zeros-bomb is ~1027:1; repetitive real sheets reach ~400:1
		MaxJSONDepth:         64,      // stack safety, not an owner cap
	}
}

func (l Limits) withDefaults() Limits {
	d := DefaultLimits()
	if l.MaxInputBytes <= 0 {
		l.MaxInputBytes = d.MaxInputBytes
	}
	if l.MaxOutputBytes <= 0 {
		l.MaxOutputBytes = d.MaxOutputBytes
	}
	if l.MaxRows <= 0 {
		l.MaxRows = d.MaxRows
	}
	if l.MaxColumns <= 0 {
		l.MaxColumns = d.MaxColumns
	}
	if l.MaxCells <= 0 {
		l.MaxCells = d.MaxCells
	}
	if l.MaxCellBytes <= 0 {
		l.MaxCellBytes = d.MaxCellBytes
	}
	if l.MaxSheets <= 0 {
		l.MaxSheets = d.MaxSheets
	}
	if l.MaxZipEntries <= 0 {
		l.MaxZipEntries = d.MaxZipEntries
	}
	if l.MaxUncompressedBytes <= 0 {
		l.MaxUncompressedBytes = d.MaxUncompressedBytes
	}
	if l.MaxEntryBytes <= 0 {
		l.MaxEntryBytes = d.MaxEntryBytes
	}
	if l.MaxCompressionRatio <= 0 {
		l.MaxCompressionRatio = d.MaxCompressionRatio
	}
	if l.MaxJSONDepth <= 0 {
		l.MaxJSONDepth = d.MaxJSONDepth
	}
	return l
}

// Options tunes one conversion. The zero value is the safe default:
// header row assumed for CSV/TSV/MD/HTML tables, JSON values kept
// as strings, formulas neutralised in CSV/TSV output.
type Options struct {
	// SourceFormat overrides extension-based detection.
	SourceFormat Format
	// NoHeader treats the first row as data: JSON/Markdown output
	// gets generated column names (col1, col2, ...) and the first
	// row is kept as a data row. For JSON-object input the keys
	// still name the JSON fields / Markdown header, because
	// dropping them would destroy data; only CSV/TSV output then
	// omits the header row (recorded in the acta).
	NoHeader bool
	// Delimiter forces the CSV input delimiter (0 = sniff).
	Delimiter rune
	// InferJSONTypes converts canonical numbers, booleans and
	// "null" to native JSON types on JSON output. Anything whose
	// text would not round-trip exactly ("00123", "1.50", "+5")
	// stays a string. Off by default: fidelity first.
	InferJSONTypes bool
	// CSVBOM prepends a UTF-8 BOM to CSV output so desktop Excel
	// detects accents correctly. Off by default.
	CSVBOM bool
	// Title names the HTML <title> (default: source base name).
	Title string
	// Limits bounds the conversion; zero fields take defaults.
	Limits Limits
}

// Loss kinds recorded in the acta. They are stable strings so
// callers can filter or translate them.
const (
	LossLayout           = "diseno_y_estilos"
	LossImages           = "imagenes_omitidas"
	LossMacros           = "macros_no_ejecutadas"
	LossEmbedded         = "objetos_incrustados_omitidos"
	LossHeadersFooters   = "encabezados_pies_notas"
	LossStructure        = "estructura_aplanada"
	LossTablesAssumedHdr = "encabezado_tabla_supuesto"
	LossFormula          = "formulas_neutralizadas"
	LossRaggedRows       = "filas_rellenas"
	LossRenamedColumns   = "columnas_renombradas"
	LossGeneratedColumns = "columnas_generadas"
	LossHeaderOmitted    = "encabezado_omitido"
	LossNestedValue      = "valores_anidados_como_texto"
	LossNullValue        = "nulos_como_vacio"
	LossDuplicateKey     = "claves_duplicadas"
	LossIgnoredTables    = "tablas_ignoradas"
	LossMergedCells      = "celdas_combinadas"
	LossLinks            = "enlaces_como_texto"
	LossScriptStyle      = "script_estilo_descartados"
	LossAlignment        = "alineacion_tabla"
	LossNewlines         = "saltos_de_linea_reemplazados"
	LossTabs             = "tabulaciones_reemplazadas"
	LossEncoding         = "recodificacion"
	LossTypes            = "tipos_inferidos"
	LossTruncated        = "truncamiento"
	LossMetadata         = "metadatos_omitidos"
	LossExternalDTD      = "dtd_externo_no_descargado"
	LossUnsafeLink       = "enlaces_peligrosos_descartados"
	LossNormalization    = "normalizacion"
)

// Loss is one itemised entry of the acta: what happened, in plain
// Spanish, and how many times.
type Loss struct {
	Kind   string `json:"kind"`
	Detail string `json:"detail"`
	Count  int    `json:"count"`
}

// Report is the acta de pérdidas: provenance hashes plus every
// loss/transformation detected during the conversion.
type Report struct {
	SourceName   string   `json:"source_name"`
	SourceFormat Format   `json:"source_format"`
	TargetFormat Format   `json:"target_format"`
	SourceBytes  int64    `json:"source_bytes"`
	OutputBytes  int64    `json:"output_bytes"`
	SourceSHA256 string   `json:"source_sha256"`
	OutputSHA256 string   `json:"output_sha256,omitempty"`
	Rows         int      `json:"rows,omitempty"`    // data rows (header excluded) or document rows
	Columns      int      `json:"columns,omitempty"` // widest table
	Sheets       int      `json:"sheets,omitempty"`  // tables/sheets seen (DOCX/ODT)
	Chapters     int      `json:"chapters,omitempty"`
	Losses       []Loss   `json:"losses,omitempty"`
	Warnings     []string `json:"warnings,omitempty"`
}

// Result is one finished conversion.
type Result struct {
	Data   []byte
	Format Format
	Report Report
}

// Acta renders the report as a plain-Spanish loss certificate,
// ready to show a person or store next to the converted file.
func (r Report) Acta() string {
	var b strings.Builder
	b.WriteString("Acta de conversión y pérdidas\n")
	fmt.Fprintf(&b, "Origen: %s (%s, %d bytes)\n", r.SourceName, strings.ToUpper(string(r.SourceFormat)), r.SourceBytes)
	fmt.Fprintf(&b, "SHA-256 origen: %s\n", r.SourceSHA256)
	fmt.Fprintf(&b, "Destino: %s (%d bytes)\n", strings.ToUpper(string(r.TargetFormat)), r.OutputBytes)
	if r.OutputSHA256 != "" {
		fmt.Fprintf(&b, "SHA-256 destino: %s\n", r.OutputSHA256)
	}
	if r.Rows > 0 || r.Columns > 0 || r.Sheets > 0 || r.Chapters > 0 {
		fmt.Fprintf(&b, "Contenido: %d filas de datos × %d columnas (máx.)", r.Rows, r.Columns)
		if r.Sheets > 0 {
			fmt.Fprintf(&b, ", %d tablas/hojas", r.Sheets)
		}
		if r.Chapters > 0 {
			fmt.Fprintf(&b, ", %d capítulos", r.Chapters)
		}
		b.WriteByte('\n')
	}
	if len(r.Losses) == 0 {
		b.WriteString("Pérdidas: ninguna detectada; el contenido tabular/textual se conservó completo.\n")
	} else {
		b.WriteString("Pérdidas y transformaciones:\n")
		for _, l := range r.Losses {
			fmt.Fprintf(&b, "- [%s] %s", l.Kind, l.Detail)
			if l.Count > 1 {
				fmt.Fprintf(&b, " (×%d)", l.Count)
			}
			b.WriteByte('\n')
		}
	}
	for _, w := range r.Warnings {
		b.WriteString("Aviso: " + w + "\n")
	}
	return b.String()
}

// JSON renders the report as indented JSON for storage/automation.
func (r Report) JSON() ([]byte, error) {
	return json.MarshalIndent(r, "", "  ")
}

// converter carries per-conversion state (limits + acta).
type converter struct {
	opts   Options
	lim    Limits
	report Report
}

func (c *converter) loss(kind, detail string) { c.lossN(kind, detail, 1) }

func (c *converter) lossN(kind, detail string, n int) {
	if n <= 0 {
		return
	}
	for i := range c.report.Losses {
		if c.report.Losses[i].Kind == kind && c.report.Losses[i].Detail == detail {
			c.report.Losses[i].Count += n
			return
		}
	}
	c.report.Losses = append(c.report.Losses, Loss{Kind: kind, Detail: detail, Count: n})
}

func (c *converter) warn(format string, args ...any) {
	msg := fmt.Sprintf(format, args...)
	for _, w := range c.report.Warnings {
		if w == msg {
			return
		}
	}
	c.report.Warnings = append(c.report.Warnings, msg)
}

// Convert converts data (named name, used for format detection and
// the acta) to target. On error the returned Result still carries
// the partial Report (source hash, losses found so far); Data is
// only set when output was produced — including the ErrTruncated
// case, where the partial output is returned for the caller to
// judge.
func Convert(name string, data []byte, target Format, opts Options) (Result, error) {
	lim := opts.Limits.withDefaults()
	c := &converter{opts: opts, lim: lim}
	sum := sha256.Sum256(data)
	c.report.SourceName = name
	c.report.SourceBytes = int64(len(data))
	c.report.SourceSHA256 = hex.EncodeToString(sum[:])
	c.report.TargetFormat = target

	source := opts.SourceFormat
	if source == "" {
		var err error
		source, err = FormatFromName(name)
		if err != nil {
			return Result{Report: c.report}, err
		}
	}
	c.report.SourceFormat = source

	if len(data) == 0 {
		return Result{Report: c.report}, fmt.Errorf("%w: %s está vacío", ErrCorrupt, name)
	}
	if int64(len(data)) > lim.MaxInputBytes {
		return Result{Report: c.report}, fmt.Errorf("%w: %s pesa %d bytes y el límite es %d", ErrTooLarge, name, len(data), lim.MaxInputBytes)
	}
	if !Supported(source, target) {
		return Result{Report: c.report}, fmt.Errorf("%w: %s -> %s (destinos válidos para %s: %s)",
			ErrUnsupported, source, target, source, joinFormats(SupportedTargets(source)))
	}
	if source == target {
		c.loss(LossNormalization, "conversión al mismo formato: el archivo se reescribe normalizado (espaciado, comillas y orden pueden cambiar)")
	}

	var (
		out []byte
		err error
	)
	if source.IsTabular() {
		out, err = c.convertTabular(name, data, source, target)
	} else {
		out, err = c.convertDocument(name, data, source, target)
	}
	if len(out) > 0 {
		if int64(len(out)) > lim.MaxOutputBytes {
			c.report.OutputBytes = int64(len(out))
			return Result{Report: c.report}, fmt.Errorf("%w: la salida pesaría %d bytes y el límite es %d", ErrTooLarge, len(out), lim.MaxOutputBytes)
		}
		osum := sha256.Sum256(out)
		c.report.OutputBytes = int64(len(out))
		c.report.OutputSHA256 = hex.EncodeToString(osum[:])
	}
	// Deterministic acta order: by kind, then detail.
	sort.SliceStable(c.report.Losses, func(i, j int) bool {
		if c.report.Losses[i].Kind != c.report.Losses[j].Kind {
			return c.report.Losses[i].Kind < c.report.Losses[j].Kind
		}
		return c.report.Losses[i].Detail < c.report.Losses[j].Detail
	})
	res := Result{Data: out, Format: target, Report: c.report}
	if err != nil {
		return res, err
	}
	return res, nil
}

// ConvertFile reads path (bounded by Limits.MaxInputBytes) and
// converts it. It never writes anything; persisting Result.Data —
// and ideally Result.Report.Acta() next to it — is the caller's job.
func ConvertFile(path string, target Format, opts Options) (Result, error) {
	lim := opts.Limits.withDefaults()
	f, err := os.Open(path)
	if err != nil {
		return Result{}, err
	}
	defer f.Close()
	if fi, err := f.Stat(); err == nil && fi.Size() > lim.MaxInputBytes {
		return Result{}, fmt.Errorf("%w: %s pesa %d bytes y el límite es %d", ErrTooLarge, filepath.Base(path), fi.Size(), lim.MaxInputBytes)
	}
	data, err := io.ReadAll(io.LimitReader(f, lim.MaxInputBytes+1))
	if err != nil {
		return Result{}, err
	}
	return Convert(filepath.Base(path), data, target, opts)
}

// SuggestedName returns the output file name for converting name to
// target ("datos.csv" -> "datos.json"), keeping the base name.
func SuggestedName(name string, target Format) string {
	base := filepath.Base(name)
	if ext := filepath.Ext(base); ext != "" {
		base = strings.TrimSuffix(base, ext)
	}
	if base == "" {
		base = "convertido"
	}
	return base + "." + target.Extension()
}

func joinFormats(fs []Format) string {
	parts := make([]string, len(fs))
	for i, f := range fs {
		parts[i] = string(f)
	}
	if len(parts) == 0 {
		return "ninguno"
	}
	return strings.Join(parts, ", ")
}
