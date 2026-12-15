package datatable

import (
	"bufio"
	"bytes"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"strconv"
	"strings"
)

// ParseOptions controls the parsers. The zero value is usable:
// header row present, delimiter sniffed, default limits.
type ParseOptions struct {
	Limits    Limits
	Delimiter rune // CSV only; 0 = sniff among ';' ',' '\t' '|'
	NoHeader  bool // first row is data; columns become col_1, col_2...
}

func readLimited(r io.Reader, lim Limits) ([]byte, error) {
	if r == nil {
		return nil, fmt.Errorf("%w: lector nulo", ErrInvalid)
	}
	data, err := io.ReadAll(io.LimitReader(r, lim.MaxBytes+1))
	if err != nil {
		return nil, fmt.Errorf("%w: leyendo la entrada: %v", ErrInvalid, err)
	}
	if int64(len(data)) > lim.MaxBytes {
		return nil, fmt.Errorf("%w: la entrada supera %d bytes", ErrTooLarge, lim.MaxBytes)
	}
	return bytes.TrimPrefix(data, []byte("\xef\xbb\xbf")), nil // UTF-8 BOM
}

// Parse reads a table in the named format: "csv", "tsv", "json" or
// "auto" (sniffed from the first non-space byte / line).
func Parse(r io.Reader, format string, opts ParseOptions) (*Table, error) {
	switch strings.ToLower(strings.TrimSpace(format)) {
	case "csv":
		return ParseCSV(r, opts)
	case "tsv", "tab":
		return ParseTSV(r, opts)
	case "json", "ndjson", "jsonl":
		return ParseJSON(r, opts)
	case "auto", "":
		lim := opts.Limits.withDefaults()
		data, err := readLimited(r, lim)
		if err != nil {
			return nil, err
		}
		trimmed := bytes.TrimSpace(data)
		if len(trimmed) == 0 {
			return nil, fmt.Errorf("%w: entrada vacía", ErrInvalid)
		}
		if trimmed[0] == '[' || trimmed[0] == '{' {
			return parseJSONBytes(data, opts)
		}
		return parseDelimitedBytes(data, opts, 0)
	default:
		return nil, fmt.Errorf("%w: formato %q no soportado (csv, tsv, json, auto)", ErrInvalid, format)
	}
}

// ParseCSV reads comma/semicolon/tab/pipe-delimited text. The
// delimiter is sniffed from the header line unless forced, because
// Colombian Excel exports ';' with decimal commas. Quoting follows
// RFC 4180 via encoding/csv; malformed quotes are an error, rows
// longer than the header are an error, shorter rows pad with nulls.
func ParseCSV(r io.Reader, opts ParseOptions) (*Table, error) {
	lim := opts.Limits.withDefaults()
	data, err := readLimited(r, lim)
	if err != nil {
		return nil, err
	}
	return parseDelimitedBytes(data, opts, opts.Delimiter)
}

// ParseTSV reads tab-delimited text.
func ParseTSV(r io.Reader, opts ParseOptions) (*Table, error) {
	lim := opts.Limits.withDefaults()
	data, err := readLimited(r, lim)
	if err != nil {
		return nil, err
	}
	return parseDelimitedBytes(data, opts, '\t')
}

// sniffDelimiter counts candidate delimiters outside quotes on the
// first non-empty line and picks the most frequent; ';' wins ties
// (Colombian Excel), then ',', tab, '|'. Default ','.
func sniffDelimiter(data []byte) rune {
	line := ""
	sc := bufio.NewScanner(bytes.NewReader(data))
	sc.Buffer(make([]byte, 0, 64<<10), 1<<20)
	for sc.Scan() {
		if strings.TrimSpace(sc.Text()) != "" {
			line = sc.Text()
			break
		}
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
	best, bestCount := ',', 0
	for _, cand := range []rune{';', ',', '\t', '|'} {
		if counts[cand] > bestCount {
			best, bestCount = cand, counts[cand]
		}
	}
	return best
}

func parseDelimitedBytes(data []byte, opts ParseOptions, delim rune) (*Table, error) {
	lim := opts.Limits.withDefaults()
	if len(bytes.TrimSpace(data)) == 0 {
		return nil, fmt.Errorf("%w: entrada vacía", ErrInvalid)
	}
	if delim == 0 {
		delim = sniffDelimiter(data)
	}
	if delim == '"' || delim == '\r' || delim == '\n' {
		return nil, fmt.Errorf("%w: delimitador inválido %q", ErrInvalid, delim)
	}
	reader := csv.NewReader(bytes.NewReader(data))
	reader.Comma = delim
	reader.FieldsPerRecord = -1 // checked manually, with better errors
	reader.LazyQuotes = false
	reader.TrimLeadingSpace = false

	var records [][]string
	for {
		rec, err := reader.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("%w: CSV mal formado: %v", ErrInvalid, err)
		}
		// Skip fully blank lines anywhere (csv already skips empty
		// ones; a line of delimiters with only spaces is data-shaped
		// noise only when it is a single field).
		if len(rec) == 1 && strings.TrimSpace(rec[0]) == "" && len(records) > 0 {
			continue
		}
		if len(rec) > lim.MaxColumns {
			return nil, fmt.Errorf("%w: %d columnas (máximo %d)", ErrTooLarge, len(rec), lim.MaxColumns)
		}
		for _, cell := range rec {
			if len(cell) > lim.MaxCellBytes {
				return nil, fmt.Errorf("%w: celda de %d bytes (máximo %d)", ErrTooLarge, len(cell), lim.MaxCellBytes)
			}
		}
		records = append(records, rec)
		if len(records) > lim.MaxRows+1 { // +1 for the header
			return nil, fmt.Errorf("%w: más de %d filas", ErrTooLarge, lim.MaxRows)
		}
	}
	if len(records) == 0 {
		return nil, fmt.Errorf("%w: entrada vacía", ErrInvalid)
	}
	var headers []string
	var dataRows [][]string
	if opts.NoHeader {
		width := 0
		for _, rec := range records {
			if len(rec) > width {
				width = len(rec)
			}
		}
		headers = make([]string, width)
		for i := range headers {
			headers[i] = fmt.Sprintf("col_%d", i+1)
		}
		dataRows = records
	} else {
		headers = records[0]
		dataRows = records[1:]
		// A single-column file whose only header cell is blank is
		// almost certainly headerless data; still honor the option
		// and let uniqueHeaders name it col_1.
	}
	if len(dataRows) > lim.MaxRows {
		return nil, fmt.Errorf("%w: %d filas (máximo %d)", ErrTooLarge, len(dataRows), lim.MaxRows)
	}
	return NewTable(headers, dataRows, lim)
}

// jsonObject preserves key order (first-seen) while parsing.
type jsonObject struct {
	keys []string
	vals map[string]any
}

const maxJSONDepth = 32

// parseJSONValue decodes one JSON value with ordered objects,
// json.Number leaves and a hard nesting-depth limit.
func parseJSONValue(dec *json.Decoder, depth int) (any, error) {
	if depth > maxJSONDepth {
		return nil, fmt.Errorf("%w: JSON anidado más de %d niveles", ErrTooLarge, maxJSONDepth)
	}
	tok, err := dec.Token()
	if err != nil {
		return nil, err
	}
	switch tok {
	case json.Delim('{'):
		obj := &jsonObject{vals: map[string]any{}}
		for dec.More() {
			keyTok, err := dec.Token()
			if err != nil {
				return nil, err
			}
			key, ok := keyTok.(string)
			if !ok {
				return nil, fmt.Errorf("%w: clave JSON no textual", ErrInvalid)
			}
			val, err := parseJSONValue(dec, depth+1)
			if err != nil {
				return nil, err
			}
			if _, exists := obj.vals[key]; !exists {
				obj.keys = append(obj.keys, key)
			}
			obj.vals[key] = val // duplicate key: last wins, first position
		}
		if _, err := dec.Token(); err != nil { // closing }
			return nil, err
		}
		return obj, nil
	case json.Delim('['):
		var arr []any
		for dec.More() {
			val, err := parseJSONValue(dec, depth+1)
			if err != nil {
				return nil, err
			}
			arr = append(arr, val)
		}
		if _, err := dec.Token(); err != nil { // closing ]
			return nil, err
		}
		if arr == nil {
			arr = []any{}
		}
		return arr, nil
	default:
		// string, json.Number (UseNumber), bool or nil.
		return tok, nil
	}
}

// marshalJSONValue renders a nested cell back to compact JSON,
// preserving object key order.
func marshalJSONValue(v any, buf *bytes.Buffer) {
	switch x := v.(type) {
	case nil:
		buf.WriteString("null")
	case bool:
		buf.WriteString(strconv.FormatBool(x))
	case json.Number:
		buf.WriteString(x.String())
	case string:
		b, _ := json.Marshal(x)
		buf.Write(b)
	case []any:
		buf.WriteByte('[')
		for i, e := range x {
			if i > 0 {
				buf.WriteByte(',')
			}
			marshalJSONValue(e, buf)
		}
		buf.WriteByte(']')
	case *jsonObject:
		buf.WriteByte('{')
		for i, k := range x.keys {
			if i > 0 {
				buf.WriteByte(',')
			}
			b, _ := json.Marshal(k)
			buf.Write(b)
			buf.WriteByte(':')
			marshalJSONValue(x.vals[k], buf)
		}
		buf.WriteByte('}')
	default:
		b, _ := json.Marshal(x)
		buf.Write(b)
	}
}

// jsonCell converts a decoded JSON leaf into a typed Value. Strings
// go through the same Colombian inference as CSV cells; nested
// objects/arrays become compact-JSON text cells.
func jsonCell(v any, lim Limits) (Value, error) {
	switch x := v.(type) {
	case nil:
		return Null(), nil
	case bool:
		return BoolValue(x), nil
	case json.Number:
		f, err := x.Float64()
		if err != nil || math.IsInf(f, 0) || math.IsNaN(f) {
			return Null(), fmt.Errorf("%w: número JSON fuera de rango %q", ErrInvalid, x.String())
		}
		return Number(f), nil
	case string:
		if len(x) > lim.MaxCellBytes {
			return Null(), fmt.Errorf("%w: celda de %d bytes (máximo %d)", ErrTooLarge, len(x), lim.MaxCellBytes)
		}
		return Infer(x), nil
	default:
		var buf bytes.Buffer
		marshalJSONValue(v, &buf)
		if buf.Len() > lim.MaxCellBytes {
			return Null(), fmt.Errorf("%w: celda anidada de %d bytes (máximo %d)", ErrTooLarge, buf.Len(), lim.MaxCellBytes)
		}
		return TextValue(buf.String()), nil
	}
}

// ParseJSON reads JSON tables: an array of objects (columns are the
// union of keys in first-seen order), an array of arrays (first row
// is the header when it is all strings), an array of scalars (one
// "valor" column), a single object (one row), or NDJSON (one object
// per line). Trailing garbage after the value is an error.
func ParseJSON(r io.Reader, opts ParseOptions) (*Table, error) {
	lim := opts.Limits.withDefaults()
	data, err := readLimited(r, lim)
	if err != nil {
		return nil, err
	}
	return parseJSONBytes(data, opts)
}

func parseJSONBytes(data []byte, opts ParseOptions) (*Table, error) {
	trimmed := bytes.TrimSpace(data)
	if len(trimmed) == 0 {
		return nil, fmt.Errorf("%w: entrada vacía", ErrInvalid)
	}
	dec := json.NewDecoder(bytes.NewReader(trimmed))
	dec.UseNumber()
	root, err := parseJSONValue(dec, 0)
	if err != nil {
		// Maybe NDJSON: several top-level objects, one per line.
		if table, ndErr := parseNDJSON(trimmed, opts); ndErr == nil {
			return table, nil
		}
		return nil, fmt.Errorf("%w: JSON mal formado: %w", ErrInvalid, err)
	}
	// Anything after the first value: NDJSON or garbage.
	if dec.More() {
		if table, ndErr := parseNDJSON(trimmed, opts); ndErr == nil {
			return table, nil
		}
		return nil, fmt.Errorf("%w: contenido extra después del JSON", ErrInvalid)
	}
	if _, err := dec.Token(); err != io.EOF {
		if table, ndErr := parseNDJSON(trimmed, opts); ndErr == nil {
			return table, nil
		}
		return nil, fmt.Errorf("%w: contenido extra después del JSON", ErrInvalid)
	}
	return jsonRootToTable(root, opts)
}

func parseNDJSON(data []byte, opts ParseOptions) (*Table, error) {
	lim := opts.Limits.withDefaults()
	var objects []*jsonObject
	sc := bufio.NewScanner(bytes.NewReader(data))
	maxToken := int(lim.MaxBytes) + 1
	if maxToken < 4096 {
		maxToken = 4096
	}
	if maxToken > 64<<20 {
		maxToken = 64 << 20
	}
	bufSize := 64 << 10
	if bufSize > maxToken {
		bufSize = maxToken
	}
	sc.Buffer(make([]byte, 0, bufSize), maxToken)
	for sc.Scan() {
		line := bytes.TrimSpace(sc.Bytes())
		if len(line) == 0 {
			continue
		}
		dec := json.NewDecoder(bytes.NewReader(line))
		dec.UseNumber()
		v, err := parseJSONValue(dec, 0)
		if err != nil {
			return nil, err
		}
		if _, err := dec.Token(); err != io.EOF {
			return nil, fmt.Errorf("%w: contenido extra en línea NDJSON", ErrInvalid)
		}
		obj, ok := v.(*jsonObject)
		if !ok {
			return nil, fmt.Errorf("%w: NDJSON espera un objeto por línea", ErrInvalid)
		}
		objects = append(objects, obj)
		if len(objects) > lim.MaxRows {
			return nil, fmt.Errorf("%w: más de %d filas", ErrTooLarge, lim.MaxRows)
		}
	}
	if err := sc.Err(); err != nil {
		return nil, err
	}
	if len(objects) < 2 {
		return nil, fmt.Errorf("%w: no es NDJSON", ErrInvalid)
	}
	return objectsToTable(objects, opts)
}

func objectsToTable(objects []*jsonObject, opts ParseOptions) (*Table, error) {
	lim := opts.Limits.withDefaults()
	if len(objects) > lim.MaxRows {
		return nil, fmt.Errorf("%w: %d filas (máximo %d)", ErrTooLarge, len(objects), lim.MaxRows)
	}
	var headers []string
	seen := map[string]bool{}
	for _, obj := range objects {
		for _, k := range obj.keys {
			if !seen[k] {
				seen[k] = true
				headers = append(headers, k)
			}
		}
	}
	if len(headers) == 0 {
		return nil, fmt.Errorf("%w: objetos JSON sin claves", ErrInvalid)
	}
	if len(headers) > lim.MaxColumns {
		return nil, fmt.Errorf("%w: %d columnas (máximo %d)", ErrTooLarge, len(headers), lim.MaxColumns)
	}
	rows := make([][]Value, len(objects))
	for i, obj := range objects {
		row := make([]Value, len(headers))
		for j, h := range headers {
			raw, ok := obj.vals[h]
			if !ok {
				row[j] = Null()
				continue
			}
			cell, err := jsonCell(raw, lim)
			if err != nil {
				return nil, err
			}
			row[j] = cell
		}
		rows[i] = row
	}
	names, renamed := uniqueHeaders(headers)
	var warnings []string
	if renamed {
		warnings = append(warnings, "encabezados vacíos o duplicados renombrados")
	}
	return newTable(names, rows, lim, warnings), nil
}

func jsonRootToTable(root any, opts ParseOptions) (*Table, error) {
	lim := opts.Limits.withDefaults()
	switch x := root.(type) {
	case *jsonObject:
		return objectsToTable([]*jsonObject{x}, opts)
	case []any:
		if len(x) == 0 {
			return nil, fmt.Errorf("%w: arreglo JSON vacío, sin columnas que inferir", ErrInvalid)
		}
		// Array of objects?
		objects := make([]*jsonObject, 0, len(x))
		allObjects := true
		for _, e := range x {
			if obj, ok := e.(*jsonObject); ok {
				objects = append(objects, obj)
			} else {
				allObjects = false
				break
			}
		}
		if allObjects {
			return objectsToTable(objects, opts)
		}
		// Array of arrays?
		allArrays := true
		for _, e := range x {
			if _, ok := e.([]any); !ok {
				allArrays = false
				break
			}
		}
		if allArrays {
			return arraysToTable(x, opts)
		}
		// Array of scalars (mixed with nested becomes text cells).
		if len(x) > lim.MaxRows {
			return nil, fmt.Errorf("%w: %d filas (máximo %d)", ErrTooLarge, len(x), lim.MaxRows)
		}
		rows := make([][]Value, len(x))
		for i, e := range x {
			cell, err := jsonCell(e, lim)
			if err != nil {
				return nil, err
			}
			rows[i] = []Value{cell}
		}
		return newTable([]string{"valor"}, rows, lim, nil), nil
	default:
		return nil, fmt.Errorf("%w: el JSON debe ser un arreglo u objeto, no un valor suelto", ErrInvalid)
	}
}

func arraysToTable(arr []any, opts ParseOptions) (*Table, error) {
	lim := opts.Limits.withDefaults()
	rowsRaw := make([][]any, len(arr))
	width := 0
	for i, e := range arr {
		rowsRaw[i] = e.([]any)
		if len(rowsRaw[i]) > width {
			width = len(rowsRaw[i])
		}
	}
	if width == 0 {
		return nil, fmt.Errorf("%w: filas JSON vacías", ErrInvalid)
	}
	if width > lim.MaxColumns {
		return nil, fmt.Errorf("%w: %d columnas (máximo %d)", ErrTooLarge, width, lim.MaxColumns)
	}
	var headers []string
	dataStart := 0
	firstAllStrings := len(rowsRaw[0]) == width
	if firstAllStrings {
		for _, c := range rowsRaw[0] {
			if _, ok := c.(string); !ok {
				firstAllStrings = false
				break
			}
		}
	}
	if !opts.NoHeader && firstAllStrings && len(rowsRaw) > 1 {
		headers = make([]string, width)
		for i, c := range rowsRaw[0] {
			headers[i] = c.(string)
		}
		dataStart = 1
	} else {
		headers = make([]string, width)
		for i := range headers {
			headers[i] = fmt.Sprintf("col_%d", i+1)
		}
	}
	data := rowsRaw[dataStart:]
	if len(data) > lim.MaxRows {
		return nil, fmt.Errorf("%w: %d filas (máximo %d)", ErrTooLarge, len(data), lim.MaxRows)
	}
	rows := make([][]Value, len(data))
	padded := false
	for i, raw := range data {
		if len(raw) < width {
			padded = true
		}
		row := make([]Value, width)
		for j := range row {
			if j < len(raw) {
				cell, err := jsonCell(raw[j], lim)
				if err != nil {
					return nil, err
				}
				row[j] = cell
			} else {
				row[j] = Null()
			}
		}
		rows[i] = row
	}
	names, renamed := uniqueHeaders(headers)
	var warnings []string
	if renamed {
		warnings = append(warnings, "encabezados vacíos o duplicados renombrados")
	}
	if padded {
		warnings = append(warnings, "filas con menos columnas completadas con nulos")
	}
	return newTable(names, rows, lim, warnings), nil
}
