package convert

import (
	"bytes"
	"encoding/csv"
	"encoding/json"
	"errors"
	"fmt"
	"html"
	"io"
	"regexp"
	"strconv"
	"strings"
	"unicode/utf16"
	"unicode/utf8"
)

// table is the in-memory tabular model: an optional header plus
// data rows of plain strings. Types, alignment and styling do not
// exist here — anything a source had beyond cell text is recorded
// in the acta by the parsers/renderers that drop it.
type table struct {
	name   string
	header []string // nil when the source had no header row
	rows   [][]string
}

func (t *table) width() int {
	w := len(t.header)
	for _, r := range t.rows {
		if len(r) > w {
			w = len(r)
		}
	}
	return w
}

// allRows returns header (when present) followed by data rows.
func (t *table) allRows() [][]string {
	if t.header == nil {
		return t.rows
	}
	out := make([][]string, 0, len(t.rows)+1)
	out = append(out, t.header)
	return append(out, t.rows...)
}

func (c *converter) convertTabular(name string, data []byte, source, target Format) ([]byte, error) {
	var (
		t   *table
		err error
	)
	switch source {
	case FormatCSV, FormatTSV:
		t, err = c.parseDelimited(name, data, source)
	case FormatJSON:
		t, err = c.parseJSONTable(name, data)
	case FormatMD:
		t, err = c.parseMarkdownTable(name, data)
	case FormatHTML:
		t, err = c.parseHTMLTable(name, data)
	}
	if err != nil {
		return nil, err
	}
	if err := c.validateTable(t); err != nil {
		return nil, err
	}
	c.report.Rows = len(t.rows)
	c.report.Columns = t.width()
	c.report.Sheets = 1

	switch target {
	case FormatCSV:
		return c.renderDelimited(t, ',')
	case FormatTSV:
		return c.renderDelimited(t, '\t')
	case FormatJSON:
		return c.renderJSON(t)
	case FormatMD:
		return c.renderMarkdownTable(t), nil
	case FormatHTML:
		return c.renderHTMLTable(t), nil
	case FormatTXT:
		return c.renderPlainTable(t), nil
	}
	return nil, fmt.Errorf("%w: %s -> %s", ErrUnsupported, source, target)
}

func (c *converter) validateTable(t *table) error {
	if len(t.rows) > c.lim.MaxRows {
		return fmt.Errorf("%w: %d filas de datos y el límite es %d", ErrTooLarge, len(t.rows), c.lim.MaxRows)
	}
	if t.width() > c.lim.MaxColumns {
		return fmt.Errorf("%w: %d columnas y el límite es %d", ErrTooLarge, t.width(), c.lim.MaxColumns)
	}
	cells := 0
	for _, row := range t.allRows() {
		cells += len(row)
		if cells > c.lim.MaxCells {
			return fmt.Errorf("%w: más de %d celdas en total", ErrTooLarge, c.lim.MaxCells)
		}
		for _, cell := range row {
			if len(cell) > c.lim.MaxCellBytes {
				return fmt.Errorf("%w: una celda pesa %d bytes y el límite es %d", ErrTooLarge, len(cell), c.lim.MaxCellBytes)
			}
		}
	}
	return nil
}

// padded returns row extended with empty cells to width, counting
// the padding as a loss once per short row.
func (c *converter) padded(row []string, width int) []string {
	if len(row) >= width {
		return row
	}
	c.loss(LossRaggedRows, "filas más cortas que el ancho de la tabla se rellenaron con celdas vacías")
	out := make([]string, width)
	copy(out, row)
	return out
}

// decodeText turns source bytes into a string: UTF-8 (BOM stripped),
// UTF-16LE/BE (Excel "Unicode text") transcoded, and Latin-1 as the
// fallback for old Spanish Windows files. Transcoding is recorded.
func (c *converter) decodeText(data []byte) string {
	if len(data) >= 2 && ((data[0] == 0xFF && data[1] == 0xFE) || (data[0] == 0xFE && data[1] == 0xFF)) {
		c.loss(LossEncoding, "texto UTF-16 recodificado a UTF-8")
		return decodeUTF16(data)
	}
	data = bytes.TrimPrefix(data, []byte{0xEF, 0xBB, 0xBF})
	if utf8.Valid(data) {
		return string(data)
	}
	c.loss(LossEncoding, "texto no UTF-8 interpretado como Latin-1 y recodificado a UTF-8")
	runes := make([]rune, len(data))
	for i, b := range data {
		runes[i] = rune(b)
	}
	return string(runes)
}

func decodeUTF16(data []byte) string {
	le := data[0] == 0xFF
	data = data[2:]
	u16 := make([]uint16, 0, len(data)/2)
	for i := 0; i+1 < len(data); i += 2 {
		if le {
			u16 = append(u16, uint16(data[i])|uint16(data[i+1])<<8)
		} else {
			u16 = append(u16, uint16(data[i])<<8|uint16(data[i+1]))
		}
	}
	return string(utf16.Decode(u16))
}

// --- CSV / TSV input ---

func (c *converter) parseDelimited(name string, data []byte, source Format) (*table, error) {
	text := c.decodeText(data)
	delim := '\t'
	if source == FormatCSV {
		delim = c.opts.Delimiter
		if delim == 0 {
			delim = sniffDelimiter(text)
		}
		if delim == '"' || delim == '\r' || delim == '\n' {
			return nil, fmt.Errorf("%w: delimitador CSV inválido %q", ErrUnsupported, delim)
		}
	}
	r := csv.NewReader(strings.NewReader(text))
	r.Comma = delim
	r.FieldsPerRecord = -1
	r.LazyQuotes = true
	r.TrimLeadingSpace = false
	r.ReuseRecord = false

	var rows [][]string
	for {
		record, err := r.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("%w: %s: %v", ErrCorrupt, name, err)
		}
		if len(record) == 1 && strings.TrimSpace(record[0]) == "" {
			continue // blank line, not a one-column empty row
		}
		rows = append(rows, record)
		if len(rows) > c.lim.MaxRows+1 {
			return nil, fmt.Errorf("%w: más de %d filas", ErrTooLarge, c.lim.MaxRows)
		}
	}
	return c.splitHeader(name, rows), nil
}

// splitHeader applies the header convention to raw rows.
func (c *converter) splitHeader(name string, rows [][]string) *table {
	t := &table{name: strings.TrimSuffix(name, "."+string(mustFormat(name)))}
	if t.name == "" {
		t.name = "Datos"
	}
	if len(rows) == 0 {
		return t
	}
	if c.opts.NoHeader {
		t.rows = rows
	} else {
		t.header = rows[0]
		t.rows = rows[1:]
	}
	return t
}

func mustFormat(name string) Format {
	f, _ := FormatFromName(name)
	return f
}

// sniffDelimiter picks the candidate appearing most on the first
// non-empty line, ignoring candidates inside quotes.
func sniffDelimiter(text string) rune {
	for _, line := range strings.Split(text, "\n") {
		if strings.TrimSpace(line) == "" {
			continue
		}
		counts := map[rune]int{}
		inQuotes := false
		for _, r := range line {
			switch {
			case r == '"':
				inQuotes = !inQuotes
			case !inQuotes && (r == ';' || r == ',' || r == '\t' || r == '|'):
				counts[r]++
			}
		}
		best, bestCount := ',', -1
		for _, cand := range []rune{';', ',', '\t', '|'} {
			if counts[cand] > bestCount {
				best, bestCount = cand, counts[cand]
			}
		}
		return best
	}
	return ','
}

// --- CSV / TSV output ---

func (c *converter) renderDelimited(t *table, delim rune) ([]byte, error) {
	var buf bytes.Buffer
	if delim == ',' && c.opts.CSVBOM {
		buf.Write([]byte{0xEF, 0xBB, 0xBF})
	}
	rows := t.rows
	if t.header != nil {
		if c.opts.NoHeader && c.report.SourceFormat == FormatJSON {
			c.loss(LossHeaderOmitted, "encabezado (claves JSON) omitido por la opción NoHeader")
		} else {
			rows = t.allRows()
		}
	}
	width := t.width()
	if delim == '\t' {
		// TSV has no quoting convention worth trusting: tabs and
		// newlines inside cells become spaces, on the record.
		for _, row := range rows {
			cells := make([]string, 0, width)
			for _, cell := range c.padded(row, width) {
				if strings.ContainsAny(cell, "\t\r\n") {
					c.loss(LossTabs, "tabulaciones/saltos dentro de celdas reemplazados por espacios en la salida TSV")
					cell = strings.NewReplacer("\t", " ", "\r\n", " ", "\n", " ", "\r", " ").Replace(cell)
				}
				cells = append(cells, c.defuse(cell))
			}
			buf.WriteString(strings.Join(cells, "\t"))
			buf.WriteByte('\n')
		}
		return buf.Bytes(), nil
	}
	w := csv.NewWriter(&buf)
	w.Comma = delim
	w.UseCRLF = true
	for _, row := range rows {
		cells := make([]string, 0, width)
		for _, cell := range c.padded(row, width) {
			cells = append(cells, c.defuse(cell))
		}
		if err := w.Write(cells); err != nil {
			return nil, err
		}
	}
	w.Flush()
	return buf.Bytes(), w.Error()
}

// defuse neutralises one formula-injection cell, on the record.
func (c *converter) defuse(cell string) string {
	out, changed := NeutralizeFormulaCell(cell)
	if changed {
		c.loss(LossFormula, "celdas que una hoja de cálculo ejecutaría como fórmula se neutralizaron con apóstrofo inicial")
	}
	return out
}

// renderPlainTable writes tab-separated text without formula
// defusing: TXT is for reading, not for opening as a spreadsheet,
// and the acta says so when formula-like cells pass through.
func (c *converter) renderPlainTable(t *table) []byte {
	var b strings.Builder
	width := t.width()
	for _, row := range t.allRows() {
		cells := make([]string, 0, width)
		for _, cell := range c.padded(row, width) {
			if _, dangerous := NeutralizeFormulaCell(cell); dangerous {
				c.warn("la salida TXT conserva celdas que parecen fórmulas; no la abra como hoja de cálculo sin revisar")
			}
			if strings.ContainsAny(cell, "\t\r\n") {
				c.loss(LossTabs, "tabulaciones/saltos dentro de celdas reemplazados por espacios en la salida TXT")
			}
			cell = strings.NewReplacer("\t", " ", "\r\n", " ", "\n", " ", "\r", " ").Replace(cell)
			cells = append(cells, cell)
		}
		b.WriteString(strings.Join(cells, "\t"))
		b.WriteByte('\n')
	}
	return []byte(b.String())
}

// --- JSON input ---

// orderedObject preserves key order, which encoding/json maps lose.
type orderedObject struct {
	keys   []string
	values map[string]any
}

func (c *converter) parseJSONTable(name string, data []byte) (*table, error) {
	dec := json.NewDecoder(bytes.NewReader(bytes.TrimPrefix(data, []byte{0xEF, 0xBB, 0xBF})))
	dec.UseNumber()
	root, err := c.readJSONValue(dec, 0)
	if err != nil {
		if errors.Is(err, ErrTooLarge) {
			return nil, err
		}
		return nil, fmt.Errorf("%w: JSON ilegible: %v", ErrCorrupt, err)
	}
	if dec.More() {
		return nil, fmt.Errorf("%w: JSON con datos extra tras el valor principal", ErrCorrupt)
	}
	t := &table{name: "Datos"}
	switch root := root.(type) {
	case []any:
		if len(root) == 0 {
			return t, nil
		}
		if _, isObj := root[0].(*orderedObject); isObj {
			// Array of objects: union of keys, first-seen order.
			seen := map[string]bool{}
			for _, item := range root {
				obj, ok := item.(*orderedObject)
				if !ok {
					return nil, fmt.Errorf("%w: arreglo JSON mezcla objetos con otros valores; no es una tabla", ErrCorrupt)
				}
				for _, k := range obj.keys {
					if !seen[k] {
						seen[k] = true
						t.header = append(t.header, k)
					}
				}
			}
			for _, item := range root {
				obj := item.(*orderedObject)
				row := make([]string, len(t.header))
				for i, k := range t.header {
					if v, present := obj.values[k]; present {
						row[i] = c.jsonCell(v)
					}
				}
				t.rows = append(t.rows, row)
			}
			return t, nil
		}
		for _, item := range root {
			if arr, ok := item.([]any); ok {
				row := make([]string, len(arr))
				for i, v := range arr {
					row[i] = c.jsonCell(v)
				}
				t.rows = append(t.rows, row)
			} else {
				t.rows = append(t.rows, []string{c.jsonCell(item)})
			}
		}
		// Array of arrays/scalars carries no header; honour the
		// NoHeader convention by lifting the first row only when
		// the caller did not say there is none... it has none, so
		// generated names will be used downstream. Keep all rows.
		return t, nil
	case *orderedObject:
		t.header = append(t.header, root.keys...)
		row := make([]string, len(root.keys))
		for i, k := range root.keys {
			row[i] = c.jsonCell(root.values[k])
		}
		t.rows = [][]string{row}
		return t, nil
	default:
		t.rows = [][]string{{c.jsonCell(root)}}
		return t, nil
	}
}

func (c *converter) readJSONValue(dec *json.Decoder, depth int) (any, error) {
	if depth > c.lim.MaxJSONDepth {
		return nil, fmt.Errorf("%w: JSON anidado más de %d niveles", ErrTooLarge, c.lim.MaxJSONDepth)
	}
	tok, err := dec.Token()
	if err != nil {
		return nil, err
	}
	delim, isDelim := tok.(json.Delim)
	if !isDelim {
		return tok, nil // string, json.Number, bool, nil
	}
	switch delim {
	case '{':
		obj := &orderedObject{values: map[string]any{}}
		for dec.More() {
			ktok, err := dec.Token()
			if err != nil {
				return nil, err
			}
			key, _ := ktok.(string)
			val, err := c.readJSONValue(dec, depth+1)
			if err != nil {
				return nil, err
			}
			if _, dup := obj.values[key]; dup {
				c.loss(LossDuplicateKey, "claves JSON duplicadas: se conservó el último valor")
			} else {
				obj.keys = append(obj.keys, key)
			}
			obj.values[key] = val
		}
		if _, err := dec.Token(); err != nil { // '}'
			return nil, err
		}
		return obj, nil
	case '[':
		var arr []any
		for dec.More() {
			val, err := c.readJSONValue(dec, depth+1)
			if err != nil {
				return nil, err
			}
			arr = append(arr, val)
		}
		if _, err := dec.Token(); err != nil { // ']'
			return nil, err
		}
		if arr == nil {
			arr = []any{}
		}
		return arr, nil
	default:
		return nil, fmt.Errorf("delimitador JSON inesperado %q", delim)
	}
}

// jsonCell flattens one JSON value to cell text, on the record.
func (c *converter) jsonCell(v any) string {
	switch t := v.(type) {
	case nil:
		c.loss(LossNullValue, "valores null se escribieron como celda vacía")
		return ""
	case string:
		return t
	case json.Number:
		c.loss(LossTypes, "números/booleanos JSON se escribieron como texto en las celdas")
		return t.String()
	case bool:
		c.loss(LossTypes, "números/booleanos JSON se escribieron como texto en las celdas")
		return strconv.FormatBool(t)
	default:
		c.loss(LossNestedValue, "objetos/arreglos anidados se escribieron como texto JSON compacto en la celda")
		var buf bytes.Buffer
		enc := json.NewEncoder(&buf)
		enc.SetEscapeHTML(false)
		_ = enc.Encode(plainJSON(v))
		return strings.TrimRight(buf.String(), "\n")
	}
}

// plainJSON converts orderedObject back to plain maps/slices for
// compact re-encoding of nested values.
func plainJSON(v any) any {
	switch t := v.(type) {
	case *orderedObject:
		m := make(map[string]any, len(t.keys))
		for _, k := range t.keys {
			m[k] = plainJSON(t.values[k])
		}
		return m
	case []any:
		out := make([]any, len(t))
		for i, item := range t {
			out[i] = plainJSON(item)
		}
		return out
	default:
		return v
	}
}

// --- JSON output ---

func (c *converter) renderJSON(t *table) ([]byte, error) {
	keys := c.columnKeys(t)
	width := t.width()
	var buf bytes.Buffer
	buf.WriteString("[\n")
	for i, row := range t.rows {
		row = c.padded(row, width)
		buf.WriteString("  {")
		for j, key := range keys {
			if j > 0 {
				buf.WriteString(", ")
			}
			kb, _ := json.Marshal(key)
			buf.Write(kb)
			buf.WriteString(": ")
			buf.Write(c.jsonValue(row[j]))
		}
		buf.WriteString("}")
		if i < len(t.rows)-1 {
			buf.WriteString(",")
		}
		buf.WriteByte('\n')
	}
	buf.WriteString("]\n")
	return buf.Bytes(), nil
}

// columnKeys returns unique non-empty JSON keys for the table,
// renaming duplicates/empties on the record.
func (c *converter) columnKeys(t *table) []string {
	width := t.width()
	keys := make([]string, width)
	seen := map[string]bool{}
	for i := 0; i < width; i++ {
		key := ""
		if t.header != nil && i < len(t.header) {
			key = strings.TrimSpace(t.header[i])
		}
		if key == "" {
			key = fmt.Sprintf("col%d", i+1)
			if t.header != nil {
				c.loss(LossRenamedColumns, "columnas sin nombre recibieron nombre generado (colN)")
			} else {
				c.loss(LossGeneratedColumns, "la tabla no traía encabezado: se generaron nombres de columna (colN)")
			}
		}
		if seen[key] {
			base := key
			for n := 2; seen[key]; n++ {
				key = fmt.Sprintf("%s_%d", base, n)
			}
			c.loss(LossRenamedColumns, "columnas con nombre duplicado se renombraron con sufijo _2, _3, ...")
		}
		seen[key] = true
		keys[i] = key
	}
	return keys
}

// jsonValue renders one cell as a JSON value. Without inference
// every value is a string; with inference only canonical literals
// that round-trip exactly become native types.
func (c *converter) jsonValue(cell string) []byte {
	if c.opts.InferJSONTypes {
		if v, ok := inferJSONValue(cell); ok {
			c.loss(LossTypes, "celdas con forma canónica de número/booleano/null se escribieron como tipos JSON nativos")
			return v
		}
	}
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	_ = enc.Encode(cell)
	return bytes.TrimRight(buf.Bytes(), "\n")
}

var canonicalNumberRe = regexp.MustCompile(`^-?(0|[1-9]\d*)(\.\d+)?([eE][+-]?\d+)?$`)

func inferJSONValue(cell string) ([]byte, bool) {
	switch cell {
	case "true", "false", "null":
		return []byte(cell), true
	}
	if !canonicalNumberRe.MatchString(cell) {
		return nil, false
	}
	// Round-trip check: "1.50" and "1e3" would change text.
	f, err := strconv.ParseFloat(cell, 64)
	if err != nil || strconv.FormatFloat(f, 'f', -1, 64) != cell &&
		strconv.FormatFloat(f, 'g', -1, 64) != cell {
		// Integers beyond float precision stay strings too.
		if _, err := strconv.ParseInt(cell, 10, 64); err != nil {
			return nil, false
		}
	}
	return []byte(cell), true
}

// --- Markdown table input ---

var mdSeparatorCellRe = regexp.MustCompile(`^:?-{1,}:?$`)

func (c *converter) parseMarkdownTable(name string, data []byte) (*table, error) {
	text := c.decodeText(data)
	lines := strings.Split(text, "\n")
	tables := 0
	var first *table
	for i := 0; i+1 < len(lines); i++ {
		if !strings.Contains(lines[i], "|") || !isMDSeparator(lines[i+1]) {
			continue
		}
		tables++
		header := splitMDRow(lines[i])
		// Alignment colons in the separator do not survive.
		if strings.Contains(lines[i+1], ":") {
			c.loss(LossAlignment, "la alineación de columnas Markdown (:---, ---:) no se conserva")
		}
		var rows [][]string
		j := i + 2
		for ; j < len(lines); j++ {
			line := strings.TrimSpace(lines[j])
			if line == "" || !strings.Contains(line, "|") {
				break
			}
			rows = append(rows, splitMDRow(lines[j]))
			if len(rows) > c.lim.MaxRows {
				return nil, fmt.Errorf("%w: más de %d filas", ErrTooLarge, c.lim.MaxRows)
			}
		}
		if first == nil {
			first = &table{name: "Datos", header: header, rows: rows}
			if c.opts.NoHeader {
				first.rows = append([][]string{header}, rows...)
				first.header = nil
			}
		}
		i = j - 1
	}
	if first == nil {
		return nil, fmt.Errorf("%w: %s no contiene una tabla Markdown (encabezado + fila ---)", ErrCorrupt, name)
	}
	if tables > 1 {
		c.lossN(LossIgnoredTables, "el Markdown traía varias tablas y solo se convirtió la primera", tables-1)
	}
	return first, nil
}

func isMDSeparator(line string) bool {
	line = strings.TrimSpace(line)
	if !strings.Contains(line, "-") {
		return false
	}
	cells := splitMDRow(line)
	if len(cells) == 0 {
		return false
	}
	for _, cell := range cells {
		if !mdSeparatorCellRe.MatchString(strings.TrimSpace(cell)) {
			return false
		}
	}
	return true
}

// splitMDRow splits a pipe row honouring \| escapes, then unescapes
// \|, \\ and turns <br> back into newlines.
func splitMDRow(line string) []string {
	line = strings.TrimSpace(line)
	line = strings.TrimPrefix(line, "|")
	// Trailing pipe only when not escaped.
	if strings.HasSuffix(line, "|") && !strings.HasSuffix(line, `\|`) {
		line = strings.TrimSuffix(line, "|")
	}
	var cells []string
	var cur strings.Builder
	for i := 0; i < len(line); i++ {
		// CommonMark: backslash before ASCII punctuation escapes it.
		if line[i] == '\\' && i+1 < len(line) && isASCIIPunct(line[i+1]) {
			cur.WriteByte(line[i+1])
			i++
			continue
		}
		if line[i] == '|' {
			cells = append(cells, cleanMDCell(cur.String()))
			cur.Reset()
			continue
		}
		cur.WriteByte(line[i])
	}
	cells = append(cells, cleanMDCell(cur.String()))
	return cells
}

var brRe = regexp.MustCompile(`(?i)<br\s*/?>`)

func isASCIIPunct(b byte) bool {
	return (b >= '!' && b <= '/') || (b >= ':' && b <= '@') ||
		(b >= '[' && b <= '`') || (b >= '{' && b <= '~')
}

func cleanMDCell(s string) string {
	s = brRe.ReplaceAllString(strings.TrimSpace(s), "\n")
	return strings.TrimSpace(s)
}

// --- Markdown table output ---

func (c *converter) renderMarkdownTable(t *table) []byte {
	width := t.width()
	if width == 0 {
		return []byte("\n")
	}
	header := t.header
	rows := t.rows
	if header == nil || c.opts.NoHeader && c.report.SourceFormat != FormatJSON {
		// Markdown tables require a header row; generate one and
		// keep every real row as data.
		header = make([]string, width)
		for i := range header {
			header[i] = fmt.Sprintf("col%d", i+1)
		}
		c.loss(LossGeneratedColumns, "Markdown exige encabezado: se generó col1, col2, ... y todas las filas quedaron como datos")
		rows = t.allRows()
	}
	var b strings.Builder
	writeRow := func(row []string) {
		b.WriteString("| ")
		cells := make([]string, 0, width)
		for _, cell := range c.padded(row, width) {
			cells = append(cells, c.escapeMDCell(cell))
		}
		b.WriteString(strings.Join(cells, " | "))
		b.WriteString(" |\n")
	}
	writeRow(header)
	b.WriteString("|")
	for i := 0; i < width; i++ {
		b.WriteString(" --- |")
	}
	b.WriteByte('\n')
	for _, row := range rows {
		writeRow(row)
	}
	return []byte(b.String())
}

func (c *converter) escapeMDCell(cell string) string {
	if strings.ContainsAny(cell, "\r\n") {
		c.loss(LossNewlines, "saltos de línea dentro de celdas se escribieron como <br> en Markdown")
		cell = strings.NewReplacer("\r\n", "<br>", "\n", "<br>", "\r", "<br>").Replace(cell)
	}
	cell = strings.ReplaceAll(cell, `\`, `\\`)
	cell = strings.ReplaceAll(cell, "|", `\|`)
	cell = strings.ReplaceAll(cell, "<", `\<`)
	// Note: <br> inserted above must stay a tag, not \<br>.
	cell = strings.ReplaceAll(cell, `\<br>`, "<br>")
	return cell
}

// --- HTML table input ---

func (c *converter) parseHTMLTable(name string, data []byte) (*table, error) {
	if err := c.checkXXE(name, data); err != nil {
		return nil, err
	}
	src := c.decodeText(data)
	c.loss(LossLayout, "estilos, atributos y resto de la página HTML fuera de la tabla no se conservan")
	tables, err := c.extractHTMLTables(src)
	if err != nil {
		return nil, err
	}
	if len(tables) == 0 {
		return nil, fmt.Errorf("%w: %s no contiene ninguna tabla HTML", ErrCorrupt, name)
	}
	if len(tables) > 1 {
		c.lossN(LossIgnoredTables, "el HTML traía varias tablas y solo se convirtió la primera", len(tables)-1)
	}
	return tables[0], nil
}

// htmlTag is one tokenised tag.
type htmlTag struct {
	name    string
	closing bool
	attrs   map[string]string
}

// tokenizeHTML walks src calling text/tag callbacks. It is a small
// quote-aware scanner, not a full HTML5 parser: enough for tables
// and EPUB chapters, with script/style content skipped by callers.
func tokenizeHTML(src string, onText func(string), onTag func(htmlTag)) {
	for len(src) > 0 {
		lt := strings.IndexByte(src, '<')
		if lt < 0 {
			onText(src)
			return
		}
		if lt > 0 {
			onText(src[:lt])
			src = src[lt:]
			continue
		}
		if strings.HasPrefix(src, "<!--") {
			end := strings.Index(src, "-->")
			if end < 0 {
				return
			}
			src = src[end+3:]
			continue
		}
		// Find '>' respecting quoted attribute values.
		gt := -1
		var quote byte
		for i := 1; i < len(src); i++ {
			switch {
			case quote != 0:
				if src[i] == quote {
					quote = 0
				}
			case src[i] == '"' || src[i] == '\'':
				quote = src[i]
			case src[i] == '>':
				gt = i
			}
			if gt >= 0 {
				break
			}
		}
		if gt < 0 {
			onText(src) // dangling '<' is text
			return
		}
		raw := src[1:gt]
		src = src[gt+1:]
		if strings.HasPrefix(raw, "!") || strings.HasPrefix(raw, "?") {
			continue // doctype, declarations, processing instructions
		}
		onTag(parseHTMLTag(raw))
	}
}

var attrRe = regexp.MustCompile(`([a-zA-Z_:][-a-zA-Z0-9_:.]*)\s*=\s*(?:"([^"]*)"|'([^']*)'|([^\s"'=<>` + "`" + `]+))`)

func parseHTMLTag(raw string) htmlTag {
	raw = strings.TrimSpace(raw)
	closing := strings.HasPrefix(raw, "/")
	raw = strings.TrimSpace(strings.TrimPrefix(raw, "/"))
	name := raw
	if i := strings.IndexAny(raw, " \t\r\n/"); i >= 0 {
		name = raw[:i]
	}
	tag := htmlTag{name: strings.ToLower(name), closing: closing}
	if rest := strings.TrimSpace(raw[len(name):]); rest != "" && !closing {
		tag.attrs = map[string]string{}
		for _, m := range attrRe.FindAllStringSubmatch(rest, -1) {
			val := m[2]
			if val == "" {
				val = m[3]
			}
			if val == "" {
				val = m[4]
			}
			tag.attrs[strings.ToLower(m[1])] = html.UnescapeString(val)
		}
	}
	return tag
}

// extractHTMLTables returns every top-level table. Nested tables
// are flattened into their host cell's text, on the record.
func (c *converter) extractHTMLTables(src string) ([]*table, error) {
	var (
		tables    []*table
		depth     int // table nesting
		skipTag   string
		cur       *table
		row       []string
		rowActive bool
		rowIsHead bool
		cell      *strings.Builder
		cellSpan  int
		cellRSpan int
		rowSpans  map[int]int // column -> rows still covered
		nextSpans map[int]int // rowspans starting on the next row
		colPos    int
	)
	flushCell := func() {
		if cell == nil {
			return
		}
		text := collapseSpace(cell.String())
		cell = nil
		// Skip columns still covered by a rowspan from above.
		for rowSpans[colPos] > 0 {
			row = append(row, "")
			colPos++
		}
		startCol := colPos
		row = append(row, text)
		colPos++
		for i := 1; i < cellSpan; i++ {
			row = append(row, "")
			colPos++
		}
		if cellRSpan > 1 {
			if nextSpans == nil {
				nextSpans = map[int]int{}
			}
			for col := startCol; col < colPos; col++ {
				nextSpans[col] = cellRSpan - 1
			}
		}
		cellSpan = 1
		cellRSpan = 1
	}
	flushRow := func() {
		// <tr> and </tr> both call flushRow; only a row that
		// actually started may age rowspans or emit anything.
		if !rowActive && cell == nil && len(row) == 0 {
			return
		}
		rowActive = false
		flushCell()
		if cur != nil && len(row) > 0 {
			if rowIsHead && cur.header == nil && len(cur.rows) == 0 && !c.opts.NoHeader {
				cur.header = row
			} else {
				cur.rows = append(cur.rows, row)
			}
		}
		row = nil
		rowIsHead = false
		colPos = 0
		for col, left := range rowSpans {
			if left <= 1 {
				delete(rowSpans, col)
			} else {
				rowSpans[col] = left - 1
			}
		}
		for col, left := range nextSpans {
			rowSpans[col] = left
		}
		nextSpans = nil
	}

	var parseErr error
	tokenizeHTML(src,
		func(text string) {
			if skipTag != "" || cell == nil {
				return
			}
			cell.WriteString(html.UnescapeString(text))
		},
		func(tag htmlTag) {
			if skipTag != "" {
				if tag.closing && tag.name == skipTag {
					skipTag = ""
				}
				return
			}
			switch tag.name {
			case "script", "style":
				if !tag.closing {
					skipTag = tag.name
					c.loss(LossScriptStyle, "contenido <script>/<style> descartado, nunca ejecutado")
				}
			case "table":
				if !tag.closing {
					depth++
					if depth == 1 {
						cur = &table{name: fmt.Sprintf("Tabla %d", len(tables)+1)}
						rowSpans = map[int]int{}
						nextSpans = nil
					} else {
						c.loss(LossStructure, "tabla anidada dentro de una celda aplanada como texto")
						if cell != nil {
							cell.WriteByte(' ')
						}
					}
				} else {
					if depth == 1 && cur != nil {
						flushRow()
						tables = append(tables, cur)
						cur = nil
					}
					if depth > 0 {
						depth--
					}
				}
			case "tr":
				if depth == 1 {
					flushRow()
					if !tag.closing {
						rowActive = true
					}
				}
			case "td", "th":
				if depth == 1 {
					if tag.closing {
						flushCell()
					} else {
						flushCell()
						cell = &strings.Builder{}
						cellSpan = 1
						if tag.name == "th" {
							rowIsHead = true
						}
						if n, err := strconv.Atoi(tag.attrs["colspan"]); err == nil && n > 1 {
							cellSpan = min(n, c.lim.MaxColumns)
							c.loss(LossMergedCells, "celdas combinadas (colspan/rowspan) expandidas con celdas vacías")
						}
						cellRSpan = 1
						if n, err := strconv.Atoi(tag.attrs["rowspan"]); err == nil && n > 1 {
							cellRSpan = min(n, c.lim.MaxRows)
							c.loss(LossMergedCells, "celdas combinadas (colspan/rowspan) expandidas con celdas vacías")
						}
					}
				}
			case "br":
				if cell != nil && !tag.closing {
					cell.WriteByte('\n')
				}
			case "a":
				if cell != nil && !tag.closing && tag.attrs["href"] != "" {
					c.loss(LossLinks, "enlaces dentro de celdas se conservaron solo como texto visible")
				}
			case "img":
				if cell != nil && !tag.closing {
					c.loss(LossImages, "imágenes omitidas; se conservó el texto alternativo cuando existía")
					if alt := strings.TrimSpace(tag.attrs["alt"]); alt != "" {
						cell.WriteString(alt)
					}
				}
			}
			if cur != nil && len(cur.rows) > c.lim.MaxRows && parseErr == nil {
				parseErr = fmt.Errorf("%w: más de %d filas", ErrTooLarge, c.lim.MaxRows)
			}
		})
	if cur != nil { // unclosed table still yields its rows
		flushRow()
		tables = append(tables, cur)
	}
	// A first data row with no <th> stays data; header detection is
	// deliberately conservative (only real <th> rows become header).
	return tables, parseErr
}

func collapseSpace(s string) string {
	parts := strings.Split(s, "\n")
	for i, p := range parts {
		parts[i] = strings.Join(strings.Fields(p), " ")
	}
	return strings.Trim(strings.Join(parts, "\n"), "\n ")
}

// --- HTML output ---

func (c *converter) renderHTMLTable(t *table) []byte {
	title := c.opts.Title
	if title == "" {
		title = strings.TrimSuffix(c.report.SourceName, filepathExt(c.report.SourceName))
	}
	if title == "" {
		title = "Tabla"
	}
	width := t.width()
	var b strings.Builder
	b.WriteString("<!DOCTYPE html>\n<html lang=\"es\">\n<head>\n<meta charset=\"utf-8\">\n<title>")
	b.WriteString(html.EscapeString(title))
	b.WriteString("</title>\n</head>\n<body>\n<table>\n")
	rows := t.rows
	if t.header != nil && !c.opts.NoHeader {
		b.WriteString("<thead>\n<tr>")
		for _, cell := range c.padded(t.header, width) {
			b.WriteString("<th>")
			b.WriteString(htmlCell(cell))
			b.WriteString("</th>")
		}
		b.WriteString("</tr>\n</thead>\n")
	} else if t.header != nil {
		rows = t.allRows()
	}
	b.WriteString("<tbody>\n")
	for _, row := range rows {
		b.WriteString("<tr>")
		for _, cell := range c.padded(row, width) {
			b.WriteString("<td>")
			b.WriteString(htmlCell(cell))
			b.WriteString("</td>")
		}
		b.WriteString("</tr>\n")
	}
	b.WriteString("</tbody>\n</table>\n</body>\n</html>\n")
	return []byte(b.String())
}

func htmlCell(cell string) string {
	return strings.ReplaceAll(html.EscapeString(cell), "\n", "<br>")
}

func filepathExt(name string) string {
	if i := strings.LastIndexByte(name, '.'); i >= 0 {
		return name[i:]
	}
	return ""
}
