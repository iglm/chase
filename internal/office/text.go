package office

import (
	"bufio"
	"bytes"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"html"
	"io"
	"sort"
	"strconv"
	"strings"
	"unicode/utf8"
)

// parseDelimited handles CSV/TSV in streaming: one record at a
// time, aggregates/search over every row, bounded sample kept.
// 500000 rows never land whole in RAM. For CSV the delimiter is
// sniffed from the first non-empty line (Colombian Excel exports
// use ';' because ',' is the decimal separator there).
func (b *builder) parseDelimited(r io.Reader, format string) error {
	br := bufio.NewReaderSize(r, 64<<10)
	// Latin-1 fallback (old Spanish Windows files): peek a chunk;
	// if it is not valid UTF-8, transcode byte-wise on the fly.
	var src io.Reader = br
	if peek, _ := br.Peek(4096); len(peek) > 0 && !utf8.Valid(peek) {
		src = &latin1Reader{r: br}
		br = bufio.NewReaderSize(src, 64<<10)
	}
	delim := '\t'
	var input io.Reader = br
	if format == "csv" {
		// Sniff from the first non-empty line, then replay it.
		var head []byte
		for {
			line, err := br.ReadBytes('\n')
			head = append(head, line...)
			if strings.TrimSpace(string(line)) != "" || err != nil {
				delim = sniffDelimiter(string(line))
				break
			}
			if len(head) > 1<<20 {
				break
			}
		}
		input = io.MultiReader(bytes.NewReader(head), br)
	}
	cr := csv.NewReader(input)
	cr.Comma = delim
	cr.FieldsPerRecord = -1
	cr.LazyQuotes = true
	cr.TrimLeadingSpace = true
	cr.ReuseRecord = false

	idx := b.addSheet(sheetNameFor(b.info.Name))
	for {
		if b.timedOut {
			break
		}
		record, err := cr.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return fmt.Errorf("%w: %s: %v", ErrCorrupt, b.info.Name, err)
		}
		if len(record) == 1 && strings.TrimSpace(record[0]) == "" {
			continue // blank line
		}
		b.addRow(idx, record)
		if !b.textFull() {
			b.addText(strings.Join(record, "\t"))
		}
	}
	return nil
}

// latin1Reader transcodes Latin-1 bytes to UTF-8 on the fly.
type latin1Reader struct {
	r   io.Reader
	buf []byte
}

func (l *latin1Reader) Read(p []byte) (int, error) {
	if len(l.buf) == 0 {
		raw := make([]byte, 8192)
		n, err := l.r.Read(raw)
		if n == 0 {
			return 0, err
		}
		var out bytes.Buffer
		for _, byt := range raw[:n] {
			out.WriteRune(rune(byt))
		}
		l.buf = out.Bytes()
		if err != nil && err != io.EOF {
			return 0, err
		}
	}
	n := copy(p, l.buf)
	l.buf = l.buf[n:]
	return n, nil
}

func sniffDelimiter(text string) rune {
	for _, line := range strings.Split(text, "\n") {
		if strings.TrimSpace(line) == "" {
			continue
		}
		best, bestCount := ',', -1
		for _, cand := range []rune{';', ',', '\t', '|'} {
			if n := strings.Count(line, string(cand)); n > bestCount {
				best, bestCount = cand, n
			}
		}
		return best
	}
	return ','
}

func sheetNameFor(name string) string {
	base := name
	if i := strings.LastIndexByte(base, '.'); i > 0 {
		base = base[:i]
	}
	if base == "" {
		return "Datos"
	}
	return base
}

func (b *builder) parsePlainText(r io.Reader) {
	br := bufio.NewReaderSize(r, 64<<10)
	var src io.Reader = br
	if peek, _ := br.Peek(4096); len(peek) > 0 && !utf8.Valid(peek) {
		src = &latin1Reader{r: br}
	}
	sc := bufio.NewScanner(src)
	sc.Buffer(make([]byte, 64<<10), 16<<20)
	for sc.Scan() {
		if b.timedOut || b.textFull() {
			b.info.Truncated = true
			break
		}
		b.addText(strings.TrimRight(sc.Text(), "\r"))
	}
}

// parseJSON flattens JSON to "ruta: valor" text lines. A top-level
// array of objects additionally becomes a sheet (union of keys, in
// first-seen order) so numeric totals/averages work on it.
func (b *builder) parseJSON(data []byte) error {
	dec := json.NewDecoder(bytes.NewReader(trimBOM(data)))
	dec.UseNumber()
	var root any
	if err := dec.Decode(&root); err != nil {
		return fmt.Errorf("%w: JSON ilegible: %v", ErrCorrupt, err)
	}
	if rows, header, ok := jsonTable(root); ok {
		idx := b.addSheet(sheetNameFor(b.info.Name))
		b.addRow(idx, header)
		for _, row := range rows {
			b.addRow(idx, row)
		}
	}
	b.flattenJSON("", root, 0)
	return nil
}

func jsonTable(root any) ([][]string, []string, bool) {
	arr, ok := root.([]any)
	if !ok || len(arr) == 0 {
		return nil, nil, false
	}
	var header []string
	seen := map[string]bool{}
	for _, item := range arr {
		obj, ok := item.(map[string]any)
		if !ok {
			return nil, nil, false
		}
		// encoding/json maps lose key order; sort new keys per object
		// so the header is deterministic.
		var keys []string
		for k := range obj {
			if !seen[k] {
				keys = append(keys, k)
			}
		}
		sort.Strings(keys)
		for _, k := range keys {
			seen[k] = true
			header = append(header, k)
		}
	}
	var rows [][]string
	for _, item := range arr {
		obj := item.(map[string]any)
		row := make([]string, len(header))
		for i, k := range header {
			if v, present := obj[k]; present {
				row[i] = jsonScalar(v)
			}
		}
		rows = append(rows, row)
	}
	return rows, header, true
}

func (b *builder) flattenJSON(path string, v any, depth int) {
	if depth > 32 {
		b.info.Truncated = true
		return
	}
	switch t := v.(type) {
	case map[string]any:
		keys := make([]string, 0, len(t))
		for k := range t {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, k := range keys {
			p := k
			if path != "" {
				p = path + "." + k
			}
			b.flattenJSON(p, t[k], depth+1)
		}
	case []any:
		for i, item := range t {
			b.flattenJSON(fmt.Sprintf("%s[%d]", path, i), item, depth+1)
		}
	default:
		label := path
		if label == "" {
			label = "valor"
		}
		b.addText(label + ": " + jsonScalar(v))
	}
}

func jsonScalar(v any) string {
	switch t := v.(type) {
	case nil:
		return ""
	case string:
		return t
	case json.Number:
		return t.String()
	case bool:
		return strconv.FormatBool(t)
	case float64:
		return strconv.FormatFloat(t, 'f', -1, 64)
	default:
		data, err := json.Marshal(t)
		if err != nil {
			return fmt.Sprintf("%v", t)
		}
		return string(data)
	}
}

// parseHTML strips markup with a small tokenizer (no x/net):
// script/style content is dropped, block tags become line breaks,
// entities are decoded and <table> content becomes sheets.
func (b *builder) parseHTML(data []byte) {
	src := decodeText(data)
	var (
		line     strings.Builder
		skipTag  string // script/style while inside one
		inTitle  bool
		title    strings.Builder
		tableIdx = -1
		row      []string
		cell     *strings.Builder
		tables   int
	)
	flushLine := func() {
		s := strings.Join(strings.Fields(line.String()), " ")
		line.Reset()
		if s != "" {
			b.addText(s)
		}
	}
	flushCell := func() {
		if cell != nil {
			row = append(row, strings.Join(strings.Fields(cell.String()), " "))
			cell = nil
		}
	}
	flushRow := func() {
		flushCell()
		if tableIdx >= 0 && len(row) > 0 {
			b.addRow(tableIdx, row)
			b.addText(strings.Join(row, "\t"))
		}
		row = nil
	}

	for len(src) > 0 {
		lt := strings.IndexByte(src, '<')
		if lt < 0 {
			emitHTMLText(src, skipTag, inTitle, &title, cell, &line)
			break
		}
		if lt > 0 {
			emitHTMLText(src[:lt], skipTag, inTitle, &title, cell, &line)
			src = src[lt:]
			continue
		}
		gt := strings.IndexByte(src, '>')
		if gt < 0 {
			break // dangling '<'
		}
		tag := src[1:gt]
		src = src[gt+1:]
		closing := strings.HasPrefix(tag, "/")
		name := htmlTagName(tag)

		if skipTag != "" {
			if closing && name == skipTag {
				skipTag = ""
			}
			continue
		}
		switch name {
		case "script", "style":
			if !closing {
				skipTag = name
			}
		case "title":
			inTitle = !closing
			if closing && strings.TrimSpace(title.String()) != "" {
				b.note("título HTML: %s", strings.Join(strings.Fields(title.String()), " "))
			}
		case "table":
			if !closing {
				flushLine()
				tables++
				tableIdx = b.addSheet(fmt.Sprintf("Tabla %d", tables))
			} else {
				flushRow()
				tableIdx = -1
			}
		case "tr":
			if tableIdx >= 0 {
				flushRow()
			}
		case "td", "th":
			if tableIdx >= 0 {
				if closing {
					flushCell()
				} else {
					flushCell()
					cell = &strings.Builder{}
				}
			}
		case "br":
			if cell != nil {
				cell.WriteByte(' ')
			} else {
				flushLine()
			}
		case "p", "div", "li", "h1", "h2", "h3", "h4", "h5", "h6",
			"section", "article", "header", "footer", "blockquote", "pre":
			if cell == nil {
				flushLine()
			}
		}
	}
	flushRow()
	flushLine()
}

func emitHTMLText(s, skipTag string, inTitle bool, title, cell, line *strings.Builder) {
	if skipTag != "" || s == "" {
		return
	}
	s = html.UnescapeString(s)
	switch {
	case inTitle:
		title.WriteString(s)
	case cell != nil:
		cell.WriteString(s)
	default:
		line.WriteString(s)
		line.WriteByte(' ')
	}
}

func htmlTagName(tag string) string {
	tag = strings.TrimSpace(strings.TrimPrefix(tag, "/"))
	end := len(tag)
	for i, r := range tag {
		if isSpaceRune(r) || r == '/' {
			end = i
			break
		}
	}
	return strings.ToLower(tag[:end])
}
