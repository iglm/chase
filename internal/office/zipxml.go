package office

import (
	"archive/zip"
	"bytes"
	"encoding/xml"
	"fmt"
	"io"
	"path"
	"strconv"
	"strings"
	"time"
)

// zipSource is a streaming view of a ZIP-based office file. Only
// the entries a parser actually needs are decompressed (workbook,
// shared strings, the sheets themselves); images, embeddings and
// the other hundreds of entries a real field workbook carries are
// never touched. Safety is real, not artificial: entry count is
// generous (8192 default), and what stops a zip bomb is the total
// decompressed budget plus the per-entry compression ratio.
type zipSource struct {
	files     map[string]*zip.File
	lim       Limits
	readBytes int64 // decompressed bytes read so far
	err       error // sticky budget/ratio error surfaced to parsers
}

func (b *builder) openZip(src source) (*zipSource, error) {
	zr, err := zip.NewReader(src.ra, src.size)
	if err != nil {
		return nil, fmt.Errorf("%w: no es un ZIP válido (%v)", ErrCorrupt, err)
	}
	b.info.ZipEntries = len(zr.File)
	if len(zr.File) > b.lim.MaxZipEntries {
		return nil, fmt.Errorf("%w: el ZIP trae %d entradas y el límite es %d (súbelo con CHASE_OFFICE_ZIP_ENTRIES)", ErrTooLarge, len(zr.File), b.lim.MaxZipEntries)
	}
	z := &zipSource{files: map[string]*zip.File{}, lim: b.lim}
	for _, f := range zr.File {
		z.files[strings.TrimPrefix(f.Name, "/")] = f
	}
	return z, nil
}

// countingReader charges decompressed bytes against the total
// budget as they stream past; crossing it is a sticky ErrTooLarge.
type countingReader struct {
	z  *zipSource
	rc io.ReadCloser
}

func (c *countingReader) Read(p []byte) (int, error) {
	if c.z.err != nil {
		return 0, c.z.err
	}
	n, err := c.rc.Read(p)
	c.z.readBytes += int64(n)
	if c.z.readBytes > c.z.lim.MaxUncompressedBytes {
		c.z.err = fmt.Errorf("%w: el contenido descomprimido supera el límite de %d bytes (posible zip bomb; súbelo con CHASE_OFFICE_UNCOMPRESSED_MB si es un archivo tuyo legítimo)", ErrTooLarge, c.z.lim.MaxUncompressedBytes)
		return n, c.z.err
	}
	return n, err
}

func (c *countingReader) Close() error { return c.rc.Close() }

// open streams one entry within the budgets. Missing entries are
// not an error: ok=false.
func (z *zipSource) open(name string) (rc io.ReadCloser, ok bool, err error) {
	f, present := z.files[name]
	if !present {
		return nil, false, nil
	}
	if f.Flags&0x1 != 0 {
		return nil, false, fmt.Errorf("%w: %s está cifrado con contraseña", ErrCorrupt, name)
	}
	// Zip-bomb ratio guard for large entries: real sheet XML
	// compresses ~10-30:1; a bomb of zeros is 1000:1.
	if f.CompressedSize64 > 0 && f.UncompressedSize64 > 10<<20 {
		ratio := float64(f.UncompressedSize64) / float64(f.CompressedSize64)
		if ratio > z.lim.MaxCompressionRatio {
			return nil, false, fmt.Errorf("%w: la entrada %q comprime %.0f:1, sobre el límite %.0f:1 (posible zip bomb)", ErrTooLarge, name, ratio, z.lim.MaxCompressionRatio)
		}
	}
	if f.UncompressedSize64 > uint64(z.lim.MaxUncompressedBytes) {
		return nil, false, fmt.Errorf("%w: la entrada %q descomprime a %d bytes y el límite total es %d (posible zip bomb; súbelo con CHASE_OFFICE_UNCOMPRESSED_MB si es legítimo)", ErrTooLarge, name, f.UncompressedSize64, z.lim.MaxUncompressedBytes)
	}
	raw, err := f.Open()
	if err != nil {
		return nil, false, fmt.Errorf("%w: no pude abrir %s (%v)", ErrCorrupt, name, err)
	}
	return &countingReader{z: z, rc: raw}, true, nil
}

// read returns one (small) entry's decompressed bytes within the
// total budget. Big parts stream through open instead.
func (z *zipSource) read(name string) (data []byte, ok bool, err error) {
	rc, ok, err := z.open(name)
	if !ok || err != nil {
		return nil, ok, err
	}
	defer rc.Close()
	data, err = io.ReadAll(rc)
	if err != nil {
		if z.err != nil {
			return nil, false, z.err
		}
		return nil, false, fmt.Errorf("%w: no pude leer %s (%v)", ErrCorrupt, name, err)
	}
	return data, true, nil
}

func (z *zipSource) hasPrefix(prefix string) bool {
	for name := range z.files {
		if strings.HasPrefix(name, prefix) {
			return true
		}
	}
	return false
}

func xmlDecoder(data []byte) *xml.Decoder {
	return xmlDecoderReader(bytes.NewReader(data))
}

func xmlDecoderReader(r io.Reader) *xml.Decoder {
	dec := xml.NewDecoder(r)
	dec.Strict = false
	dec.CharsetReader = charsetReader
	return dec
}

func charsetReader(charset string, input io.Reader) (io.Reader, error) {
	switch strings.ToLower(charset) {
	case "utf-8", "utf8", "":
		return input, nil
	case "iso-8859-1", "latin1", "windows-1252", "cp1252":
		data, err := io.ReadAll(input)
		if err != nil {
			return nil, err
		}
		runes := make([]rune, len(data))
		for i, byt := range data {
			runes[i] = rune(byt)
		}
		return strings.NewReader(string(runes)), nil
	default:
		return nil, fmt.Errorf("office: charset no soportado: %s", charset)
	}
}

func attr(t xml.StartElement, local string) string {
	for _, a := range t.Attr {
		if a.Name.Local == local {
			return a.Value
		}
	}
	return ""
}

// tableCtx tracks one table under construction (DOCX/ODT).
type tableCtx struct {
	idx  int
	row  []string
	cell *strings.Builder
}

func (b *builder) closeCell(ctx *tableCtx) {
	if ctx.cell != nil {
		ctx.row = append(ctx.row, strings.Join(strings.Fields(ctx.cell.String()), " "))
		ctx.cell = nil
	}
}

func (b *builder) closeRow(ctx *tableCtx) {
	b.closeCell(ctx)
	if len(ctx.row) > 0 {
		b.addRow(ctx.idx, ctx.row)
		if anyNonEmpty(ctx.row) && !b.textFull() {
			b.addText(strings.Join(ctx.row, "\t"))
		}
	}
	ctx.row = nil
}

// parseDOCX extracts word/document.xml paragraphs and tables.
func (b *builder) parseDOCX(src source) error {
	z, err := b.openZip(src)
	if err != nil {
		return err
	}
	docXML, ok, err := z.open("word/document.xml")
	if err != nil {
		return err
	}
	if !ok {
		return fmt.Errorf("%w: falta word/document.xml, no parece un DOCX", ErrCorrupt)
	}
	defer docXML.Close()
	if z.hasPrefix("word/header") || z.hasPrefix("word/footer") {
		b.note("encabezados y pies de página no incluidos en la extracción")
	}

	dec := xmlDecoderReader(docXML)
	var (
		tables  []*tableCtx
		para    *strings.Builder
		inText  bool // inside w:t
		tableNo int
	)
	flushPara := func() {
		if para == nil {
			return
		}
		text := strings.Join(strings.Fields(para.String()), " ")
		para = nil
		if len(tables) > 0 && tables[len(tables)-1].cell != nil {
			cell := tables[len(tables)-1].cell
			if cell.Len() > 0 && text != "" {
				cell.WriteByte(' ')
			}
			cell.WriteString(text)
		} else if text != "" {
			b.addText(text)
		}
	}
	for {
		if b.timedOut {
			break
		}
		tok, err := dec.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			return fmt.Errorf("%w: XML del DOCX ilegible: %v", ErrCorrupt, err)
		}
		switch t := tok.(type) {
		case xml.StartElement:
			switch t.Name.Local {
			case "tbl":
				tableNo++
				tables = append(tables, &tableCtx{idx: b.addSheet(fmt.Sprintf("Tabla %d", tableNo))})
			case "tr":
				if len(tables) > 0 {
					b.closeRow(tables[len(tables)-1])
				}
			case "tc":
				if len(tables) > 0 {
					ctx := tables[len(tables)-1]
					b.closeCell(ctx)
					ctx.cell = &strings.Builder{}
				}
			case "p":
				flushPara()
				para = &strings.Builder{}
			case "t":
				inText = true
			case "tab", "br", "cr":
				if para != nil {
					para.WriteByte(' ')
				}
			}
		case xml.CharData:
			if inText && para != nil {
				para.Write([]byte(t))
			}
		case xml.EndElement:
			switch t.Name.Local {
			case "t":
				inText = false
			case "p":
				flushPara()
			case "tc":
				if len(tables) > 0 {
					flushPara()
					b.closeCell(tables[len(tables)-1])
				}
			case "tr":
				if len(tables) > 0 {
					b.closeRow(tables[len(tables)-1])
				}
			case "tbl":
				if len(tables) > 0 {
					b.closeRow(tables[len(tables)-1])
					tables = tables[:len(tables)-1]
				}
			}
		}
	}
	flushPara()
	return nil
}

// parseODT extracts content.xml paragraphs and tables from an
// OpenDocument text file.
func (b *builder) parseODT(src source) error {
	z, err := b.openZip(src)
	if err != nil {
		return err
	}
	content, ok, err := z.open("content.xml")
	if err != nil {
		return err
	}
	if !ok {
		return fmt.Errorf("%w: falta content.xml, no parece un ODT", ErrCorrupt)
	}
	defer content.Close()

	dec := xmlDecoderReader(content)
	var (
		tables   []*tableCtx
		para     *strings.Builder
		paraDeep int
		skipDeep int // inside annotation / tracked changes
		tableNo  int
	)
	flushPara := func() {
		if para == nil {
			return
		}
		text := strings.Join(strings.Fields(para.String()), " ")
		para = nil
		paraDeep = 0
		if len(tables) > 0 && tables[len(tables)-1].cell != nil {
			cell := tables[len(tables)-1].cell
			if cell.Len() > 0 && text != "" {
				cell.WriteByte(' ')
			}
			cell.WriteString(text)
		} else if text != "" {
			b.addText(text)
		}
	}
	for {
		if b.timedOut {
			break
		}
		tok, err := dec.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			return fmt.Errorf("%w: XML del ODT ilegible: %v", ErrCorrupt, err)
		}
		switch t := tok.(type) {
		case xml.StartElement:
			switch t.Name.Local {
			case "annotation", "tracked-changes":
				skipDeep++
			case "table":
				if skipDeep == 0 {
					tableNo++
					name := attr(t, "name")
					if name == "" {
						name = fmt.Sprintf("Tabla %d", tableNo)
					}
					tables = append(tables, &tableCtx{idx: b.addSheet(name)})
				}
			case "table-row":
				if skipDeep == 0 && len(tables) > 0 {
					b.closeRow(tables[len(tables)-1])
				}
			case "table-cell", "covered-table-cell":
				if skipDeep == 0 && len(tables) > 0 {
					ctx := tables[len(tables)-1]
					b.closeCell(ctx)
					ctx.cell = &strings.Builder{}
				}
			case "p", "h":
				if skipDeep == 0 {
					if para == nil {
						para = &strings.Builder{}
					}
					paraDeep++
				}
			case "s", "tab", "line-break":
				if para != nil && skipDeep == 0 {
					para.WriteByte(' ')
				}
			}
		case xml.CharData:
			if para != nil && skipDeep == 0 {
				para.Write([]byte(t))
			}
		case xml.EndElement:
			switch t.Name.Local {
			case "annotation", "tracked-changes":
				if skipDeep > 0 {
					skipDeep--
				}
			case "p", "h":
				if paraDeep > 0 {
					paraDeep--
					if paraDeep == 0 {
						flushPara()
					}
				}
			case "table-cell", "covered-table-cell":
				if len(tables) > 0 {
					flushPara()
					b.closeCell(tables[len(tables)-1])
				}
			case "table-row":
				if len(tables) > 0 {
					b.closeRow(tables[len(tables)-1])
				}
			case "table":
				if len(tables) > 0 {
					b.closeRow(tables[len(tables)-1])
					tables = tables[:len(tables)-1]
				}
			}
		}
	}
	flushPara()
	return nil
}

// --- XLSX ---

type xlsxSheetRef struct {
	name   string
	target string // zip path of the sheet XML
}

func (b *builder) parseXLSX(src source) error {
	z, err := b.openZip(src)
	if err != nil {
		return err
	}
	workbook, ok, err := z.read("xl/workbook.xml")
	if err != nil {
		return err
	}
	if !ok {
		return fmt.Errorf("%w: falta xl/workbook.xml, no parece un XLSX", ErrCorrupt)
	}
	rels := map[string]string{}
	if relsXML, ok, err := z.read("xl/_rels/workbook.xml.rels"); err != nil {
		return err
	} else if ok {
		rels = parseRels(relsXML)
	}
	var shared []string
	if ssXML, ok, err := z.open("xl/sharedStrings.xml"); err != nil {
		return err
	} else if ok {
		shared = parseSharedStrings(ssXML)
		ssXML.Close()
		if z.err != nil {
			return z.err
		}
	}
	var dateStyles []bool
	if stylesXML, ok, err := z.read("xl/styles.xml"); err != nil {
		return err
	} else if ok {
		dateStyles = parseDateStyles(stylesXML)
	}

	sheets := parseWorkbookSheets(workbook, rels)
	if len(sheets) == 0 {
		return fmt.Errorf("%w: el XLSX no declara hojas", ErrCorrupt)
	}
	sawFormula := false
	for _, ref := range sheets {
		if b.timedOut {
			b.note("hoja %q y siguientes no leídas: se acabó el tiempo de lectura", ref.name)
			break
		}
		sheetXML, ok, err := z.open(ref.target)
		if err != nil {
			return err
		}
		idx := b.addSheet(ref.name)
		if !ok {
			b.note("hoja %q sin XML en el archivo, se omitió su contenido", ref.name)
			continue
		}
		formula, err := b.parseXLSXSheet(idx, sheetXML, shared, dateStyles)
		sheetXML.Close()
		if err != nil {
			if z.err != nil {
				return z.err
			}
			return err
		}
		sawFormula = sawFormula || formula
	}
	if sawFormula {
		b.note("fórmulas: se muestra el resultado guardado en el archivo, no se recalculan")
	}
	return nil
}

func parseWorkbookSheets(workbook []byte, rels map[string]string) []xlsxSheetRef {
	dec := xmlDecoder(workbook)
	var sheets []xlsxSheetRef
	for {
		tok, err := dec.Token()
		if err != nil {
			break
		}
		if t, ok := tok.(xml.StartElement); ok && t.Name.Local == "sheet" {
			name := attr(t, "name")
			target := rels[attr(t, "id")]
			if target == "" {
				// Fallback: worksheets/sheetN.xml by position.
				target = fmt.Sprintf("xl/worksheets/sheet%d.xml", len(sheets)+1)
			}
			sheets = append(sheets, xlsxSheetRef{name: name, target: target})
		}
	}
	return sheets
}

func parseRels(data []byte) map[string]string {
	dec := xmlDecoder(data)
	rels := map[string]string{}
	for {
		tok, err := dec.Token()
		if err != nil {
			break
		}
		if t, ok := tok.(xml.StartElement); ok && t.Name.Local == "Relationship" {
			id, target := attr(t, "Id"), attr(t, "Target")
			if id == "" || target == "" {
				continue
			}
			if strings.HasPrefix(target, "/") {
				target = strings.TrimPrefix(target, "/")
			} else if !strings.HasPrefix(target, "xl/") {
				target = path.Clean("xl/" + target)
			}
			rels[id] = target
		}
	}
	return rels
}

func parseSharedStrings(r io.Reader) []string {
	dec := xmlDecoderReader(r)
	var (
		out     []string
		cur     *strings.Builder
		inText  bool
		skipRPh int
	)
	for {
		tok, err := dec.Token()
		if err != nil {
			break
		}
		switch t := tok.(type) {
		case xml.StartElement:
			switch t.Name.Local {
			case "si":
				cur = &strings.Builder{}
			case "rPh":
				skipRPh++
			case "t":
				inText = skipRPh == 0
			}
		case xml.CharData:
			if inText && cur != nil {
				cur.Write([]byte(t))
			}
		case xml.EndElement:
			switch t.Name.Local {
			case "t":
				inText = false
			case "rPh":
				if skipRPh > 0 {
					skipRPh--
				}
			case "si":
				if cur != nil {
					out = append(out, cur.String())
					cur = nil
				}
			}
		}
	}
	return out
}

var builtinDateFormats = map[int]bool{
	14: true, 15: true, 16: true, 17: true, 18: true, 19: true,
	20: true, 21: true, 22: true, 27: true, 28: true, 29: true,
	30: true, 31: true, 32: true, 33: true, 34: true, 35: true,
	36: true, 45: true, 46: true, 47: true, 50: true, 57: true,
}

// parseDateStyles returns, per cellXfs index, whether the style's
// number format is a date/time format.
func parseDateStyles(data []byte) []bool {
	dec := xmlDecoder(data)
	custom := map[int]string{}
	var styles []bool
	inCellXfs := false
	for {
		tok, err := dec.Token()
		if err != nil {
			break
		}
		switch t := tok.(type) {
		case xml.StartElement:
			switch t.Name.Local {
			case "numFmt":
				id, _ := strconv.Atoi(attr(t, "numFmtId"))
				custom[id] = attr(t, "formatCode")
			case "cellXfs":
				inCellXfs = true
			case "xf":
				if inCellXfs {
					id, _ := strconv.Atoi(attr(t, "numFmtId"))
					isDate := builtinDateFormats[id]
					if code, ok := custom[id]; ok {
						isDate = isDateFormatCode(code)
					}
					styles = append(styles, isDate)
				}
			}
		case xml.EndElement:
			if t.Name.Local == "cellXfs" {
				inCellXfs = false
			}
		}
	}
	return styles
}

func isDateFormatCode(code string) bool {
	code = strings.ToLower(code)
	// Drop quoted literals and [bracketed] sections like [$-409].
	var clean strings.Builder
	inQuote, inBracket := false, false
	for _, r := range code {
		switch {
		case r == '"':
			inQuote = !inQuote
		case inQuote:
		case r == '[':
			inBracket = true
		case r == ']':
			inBracket = false
		case inBracket:
		default:
			clean.WriteRune(r)
		}
	}
	s := clean.String()
	if strings.ContainsAny(s, "yd") {
		return true
	}
	// Time-only formats: h:mm, mm:ss and friends.
	return strings.Contains(s, "h") && strings.Contains(s, ":")
}

// parseXLSXSheet streams one worksheet. It reports whether any cell
// carried a formula.
func (b *builder) parseXLSXSheet(idx int, r io.Reader, shared []string, dateStyles []bool) (bool, error) {
	dec := xmlDecoderReader(r)
	var (
		sawFormula bool
		cells      map[int]string
		maxCol     int
		nextRow    = 1 // 1-based row number expected next
		// current cell state
		inCell   bool
		cellCol  int
		cellType string
		cellDate bool
		capture  string // v, f or is
		valBuf   strings.Builder
		formBuf  strings.Builder
		inlBuf   strings.Builder
	)
	flushRow := func() {
		if cells == nil {
			return
		}
		row := make([]string, maxCol+1)
		for col, v := range cells {
			row[col] = v
		}
		// Trim trailing empty cells for storage/width honesty.
		for len(row) > 0 && row[len(row)-1] == "" {
			row = row[:len(row)-1]
		}
		b.addRow(idx, row)
		if anyNonEmpty(row) && !b.textFull() {
			b.addText(strings.Join(row, "\t"))
		}
		cells = nil
		maxCol = 0
	}
	for {
		if b.timedOut {
			break
		}
		tok, err := dec.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			return sawFormula, fmt.Errorf("%w: XML de hoja XLSX ilegible: %v", ErrCorrupt, err)
		}
		switch t := tok.(type) {
		case xml.StartElement:
			switch t.Name.Local {
			case "row":
				flushRow()
				cells = map[int]string{}
				maxCol = 0
				if n, err := strconv.Atoi(attr(t, "r")); err == nil && n > nextRow {
					// Preserve row coordinates across blank gaps,
					// bounded so a hostile r="99999999" cannot loop.
					gap := n - nextRow
					if gap > b.lim.MaxRows {
						b.info.Truncated = true
						gap = b.lim.MaxRows
					}
					for i := 0; i < gap; i++ {
						b.addRow(idx, nil)
					}
					nextRow = n
				}
				nextRow++
			case "c":
				inCell = true
				cellCol = columnIndex(attr(t, "r"))
				if cellCol < 0 {
					cellCol = maxCol
					if len(cells) > 0 {
						cellCol = maxCol + 1
					}
				}
				cellType = attr(t, "t")
				cellDate = false
				if s, err := strconv.Atoi(attr(t, "s")); err == nil && s >= 0 && s < len(dateStyles) {
					cellDate = dateStyles[s]
				}
				valBuf.Reset()
				formBuf.Reset()
				inlBuf.Reset()
				capture = ""
			case "v", "f", "is":
				if inCell {
					capture = t.Name.Local
				}
			case "t":
				if inCell && capture == "is" {
					capture = "ist"
				}
			}
		case xml.CharData:
			if !inCell {
				continue
			}
			switch capture {
			case "v":
				valBuf.Write([]byte(t))
			case "f":
				formBuf.Write([]byte(t))
			case "ist":
				inlBuf.Write([]byte(t))
			}
		case xml.EndElement:
			switch t.Name.Local {
			case "v", "f":
				capture = ""
			case "t":
				if capture == "ist" {
					capture = "is"
				}
			case "is":
				capture = ""
			case "c":
				if inCell && cells != nil {
					if formBuf.Len() > 0 {
						sawFormula = true
					}
					display := xlsxCellDisplay(cellType, cellDate, valBuf.String(), formBuf.String(), inlBuf.String(), shared)
					cells[cellCol] = display
					if cellCol > maxCol {
						maxCol = cellCol
					}
				}
				inCell = false
				capture = ""
			case "row":
				flushRow()
			}
		}
	}
	flushRow()
	return sawFormula, nil
}

func xlsxCellDisplay(cellType string, isDate bool, v, formula, inline string, shared []string) string {
	v = strings.TrimSpace(v)
	switch cellType {
	case "s":
		if n, err := strconv.Atoi(v); err == nil && n >= 0 && n < len(shared) {
			return shared[n]
		}
		return ""
	case "inlineStr":
		return inline
	case "b":
		if v == "1" {
			return "TRUE"
		}
		return "FALSE"
	case "str", "e":
		return v
	default:
		if v == "" && formula != "" {
			return "=" + formula // no cached result in the file
		}
		if isDate {
			if serial, err := strconv.ParseFloat(v, 64); err == nil {
				return excelSerialToDate(serial)
			}
		}
		return v
	}
}

// columnIndex converts a cell reference ("BC12") to a 0-based column,
// capped so hostile references cannot force huge allocations.
func columnIndex(ref string) int {
	col := 0
	seen := false
	for _, r := range ref {
		if r >= 'A' && r <= 'Z' {
			col = col*26 + int(r-'A'+1)
			seen = true
		} else if r >= 'a' && r <= 'z' {
			col = col*26 + int(r-'a'+1)
			seen = true
		} else {
			break
		}
		if col > 100000 {
			return 100000
		}
	}
	if !seen {
		return -1
	}
	return col - 1
}

// excelSerialToDate renders an Excel date serial. The 1899-12-30
// base absorbs Excel's fictitious 1900-02-29 for all later dates.
func excelSerialToDate(serial float64) string {
	base := time.Date(1899, 12, 30, 0, 0, 0, 0, time.UTC)
	t := base.Add(time.Duration(serial * float64(24*time.Hour)))
	if serial < 1 {
		return t.Format("15:04")
	}
	if serial != float64(int64(serial)) {
		return t.Format("2006-01-02 15:04")
	}
	return t.Format("2006-01-02")
}

// --- ODS ---

func (b *builder) parseODS(src source) error {
	z, err := b.openZip(src)
	if err != nil {
		return err
	}
	content, ok, err := z.open("content.xml")
	if err != nil {
		return err
	}
	if !ok {
		return fmt.Errorf("%w: falta content.xml, no parece un ODS", ErrCorrupt)
	}
	defer content.Close()

	dec := xmlDecoderReader(content)
	var (
		sheetIdx    = -1
		sheetDepth  int // nested tables inside cells are flattened into the outer sheet
		row         []string
		rowRepeat   = 1
		rowActive   bool
		pendingGap  int // empty rows seen, flushed only if data follows
		cellText    *strings.Builder
		cellRepeat  = 1
		cellValue   string // machine value (office:value / date-value)
		cellValType string
		paraDeep    int
	)
	flushCell := func() {
		if cellText == nil {
			return
		}
		display := strings.Join(strings.Fields(cellText.String()), " ")
		switch cellValType {
		case "float", "currency":
			if cellValue != "" {
				display = cellValue
			}
		case "date":
			if cellValue != "" {
				display = cellValue
			}
		case "boolean":
			if cellValue != "" {
				display = strings.ToUpper(cellValue)
			}
		}
		// percentage keeps the human text ("12 %") over the fraction.
		repeat := cellRepeat
		if repeat > b.lim.MaxColumns+1 {
			repeat = b.lim.MaxColumns + 1
			b.info.Truncated = true
		}
		for i := 0; i < repeat; i++ {
			row = append(row, display)
		}
		cellText = nil
		cellValue, cellValType = "", ""
		cellRepeat = 1
	}
	flushRow := func() {
		if !rowActive {
			return
		}
		rowActive = false
		flushCell()
		if sheetIdx < 0 {
			row = nil
			return
		}
		trimmed := row
		for len(trimmed) > 0 && trimmed[len(trimmed)-1] == "" {
			trimmed = trimmed[:len(trimmed)-1]
		}
		if len(trimmed) == 0 {
			// LibreOffice pads sheets with up to a million repeated
			// empty rows; count them only if real data follows.
			pendingGap += rowRepeat
			row = nil
			rowRepeat = 1
			return
		}
		if pendingGap > 0 {
			gap := pendingGap
			if gap > b.lim.MaxRows {
				b.info.Truncated = true
				gap = b.lim.MaxRows
			}
			for i := 0; i < gap; i++ {
				b.addRow(sheetIdx, nil)
			}
			pendingGap = 0
		}
		repeat := rowRepeat
		if repeat > b.lim.MaxRows+1 {
			repeat = b.lim.MaxRows + 1
			b.info.Truncated = true
		}
		for i := 0; i < repeat; i++ {
			b.addRow(sheetIdx, trimmed)
		}
		if !b.textFull() {
			b.addText(strings.Join(trimmed, "\t"))
		}
		row = nil
		rowRepeat = 1
	}

	for {
		if b.timedOut {
			break
		}
		tok, err := dec.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			return fmt.Errorf("%w: XML del ODS ilegible: %v", ErrCorrupt, err)
		}
		switch t := tok.(type) {
		case xml.StartElement:
			switch t.Name.Local {
			case "table":
				if sheetDepth == 0 {
					flushRow()
					sheetIdx = b.addSheet(attr(t, "name"))
					pendingGap = 0
				}
				sheetDepth++
			case "table-row":
				if sheetDepth == 1 {
					flushRow()
					rowActive = true
					rowRepeat = repeatAttr(t, "number-rows-repeated")
				}
			case "table-cell", "covered-table-cell":
				if sheetDepth >= 1 {
					flushCell()
					cellText = &strings.Builder{}
					cellRepeat = repeatAttr(t, "number-columns-repeated")
					cellValType = attr(t, "value-type")
					cellValue = attr(t, "value")
					if cellValue == "" {
						cellValue = attr(t, "date-value")
					}
					if cellValue == "" {
						cellValue = attr(t, "boolean-value")
					}
				}
			case "p", "h":
				if cellText != nil {
					if paraDeep == 0 && cellText.Len() > 0 {
						cellText.WriteByte(' ')
					}
					paraDeep++
				}
			case "s", "tab", "line-break":
				if cellText != nil {
					cellText.WriteByte(' ')
				}
			}
		case xml.CharData:
			if cellText != nil && paraDeep > 0 {
				cellText.Write([]byte(t))
			}
		case xml.EndElement:
			switch t.Name.Local {
			case "p", "h":
				if paraDeep > 0 {
					paraDeep--
				}
			case "table-cell", "covered-table-cell":
				flushCell()
			case "table-row":
				if sheetDepth == 1 {
					flushRow()
				}
			case "table":
				sheetDepth--
				if sheetDepth == 0 {
					flushRow()
					sheetIdx = -1
					pendingGap = 0
				}
			}
		}
	}
	return nil
}

func repeatAttr(t xml.StartElement, name string) int {
	n, err := strconv.Atoi(attr(t, name))
	if err != nil || n < 1 {
		return 1
	}
	return n
}
