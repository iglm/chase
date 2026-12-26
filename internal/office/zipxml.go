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

// MergedRange is one mergeCells entry of an XLSX sheet. Ref is the
// normalized range as written in the file ("A1:C1", without "$");
// the coordinates are 1-based and ordered (From <= To) even when
// the file wrote the range backwards.
type MergedRange struct {
	Sheet      string
	Ref        string
	FromColumn int
	FromRow    int
	ToColumn   int
	ToRow      int
}

// CellStyle is the basic style of one cellXfs entry: number format,
// font (name, size, bold, italic, color), fill and alignment.
// Colors keep the file's ARGB spelling ("FF1F5C3D"); a theme color
// is reported as "theme:N" because resolving it needs the theme
// part, which this basic reader does not interpret.
type CellStyle struct {
	Index       int // position in cellXfs, the value of a cell's s attribute
	NumFmtID    int
	NumFmt      string // custom formatCode, or the built-in code for NumFmtID
	IsDate      bool   // NumFmt is a date/time format
	FontName    string
	FontSize    float64
	Bold        bool
	Italic      bool
	FontColor   string
	FillPattern string // patternType: none, solid, gray125, ...
	FillColor   string // foreground color of the fill
	Horizontal  string // alignment horizontal: center, right, ...
	Vertical    string // alignment vertical: center, top, ...
	WrapText    bool
}

// StyledCell is one cell carrying a non-default style (s attribute
// pointing past cellXfs[0]). Row and Column are 1-based.
type StyledCell struct {
	Ref        string
	Row        int
	Column     int
	StyleIndex int
	Style      CellStyle
}

// SheetLayout is the layout of one XLSX sheet: its merged ranges
// and its styled cells. Truncated is set when a safety cap cut the
// lists (a hostile sheet cannot grow them without bound).
type SheetLayout struct {
	Name        string
	MergeCells  []MergedRange
	StyledCells []StyledCell
	Truncated   bool
}

// XLSXLayout is the layout of a whole workbook: the style catalog
// (cellXfs, in order) plus one SheetLayout per sheet.
type XLSXLayout struct {
	Styles    []CellStyle
	Sheets    []SheetLayout
	Truncated bool
}

const (
	maxLayoutMerges = 100000
	maxLayoutStyled = 100000
)

// XLSXLayoutBytes reads the mergeCells and basic cell styles of an
// XLSX workbook without extracting its values. It is the layout
// companion of ExtractBytes: Extract keeps returning plain rows
// (and notes the merged ranges in Info.Notes), while this exposes
// the ranges and styles as data. Same ZIP budgets as extraction.
func XLSXLayoutBytes(data []byte) (XLSXLayout, error) {
	return NewReader(Limits{}).XLSXLayoutBytes(data)
}

// XLSXLayoutBytes implements XLSXLayoutBytes with this Reader's limits.
func (r *Reader) XLSXLayoutBytes(data []byte) (XLSXLayout, error) {
	lim := r.limits()
	if int64(len(data)) > lim.MaxFileBytes {
		return XLSXLayout{}, fmt.Errorf("%w: el XLSX pesa %d bytes y el límite es %d", ErrTooLarge, len(data), lim.MaxFileBytes)
	}
	b := &builder{lim: lim}
	src := source{name: "libro.xlsx", size: int64(len(data)), ra: bytes.NewReader(data)}
	z, err := b.openZip(src)
	if err != nil {
		return XLSXLayout{}, err
	}
	workbook, ok, err := z.read("xl/workbook.xml")
	if err != nil {
		return XLSXLayout{}, err
	}
	if !ok {
		return XLSXLayout{}, fmt.Errorf("%w: falta xl/workbook.xml, no parece un XLSX", ErrCorrupt)
	}
	rels := map[string]string{}
	if relsXML, ok, err := z.read("xl/_rels/workbook.xml.rels"); err != nil {
		return XLSXLayout{}, err
	} else if ok {
		rels = parseRels(relsXML)
	}
	var styles []CellStyle
	if stylesXML, ok, err := z.read("xl/styles.xml"); err != nil {
		return XLSXLayout{}, err
	} else if ok {
		styles = parseCellStyles(stylesXML)
	}
	refs := parseWorkbookSheets(workbook, rels)
	if len(refs) == 0 {
		return XLSXLayout{}, fmt.Errorf("%w: el XLSX no declara hojas", ErrCorrupt)
	}
	layout := XLSXLayout{Styles: styles}
	for _, ref := range refs {
		if len(layout.Sheets) >= lim.MaxSheets {
			layout.Truncated = true
			break
		}
		sl := SheetLayout{Name: ref.name}
		sheetXML, ok, err := z.open(ref.target)
		if err != nil {
			return XLSXLayout{}, err
		}
		if ok {
			err = parseSheetLayout(&sl, sheetXML, styles)
			sheetXML.Close()
			if err != nil {
				if z.err != nil {
					return XLSXLayout{}, z.err
				}
				return XLSXLayout{}, err
			}
		}
		if sl.Truncated {
			layout.Truncated = true
		}
		layout.Sheets = append(layout.Sheets, sl)
	}
	return layout, nil
}

// parseSheetLayout streams one worksheet collecting mergeCell
// ranges and cells with a non-default style. Invalid merge refs
// and style indexes outside the catalog are skipped, never fatal:
// layout is descriptive, the values were already read by Extract.
func parseSheetLayout(sl *SheetLayout, r io.Reader, styles []CellStyle) error {
	dec := xmlDecoderReader(r)
	row, nextCol := 1, 0
	seenRow := false
	for {
		tok, err := dec.Token()
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return fmt.Errorf("%w: XML de hoja XLSX ilegible: %v", ErrCorrupt, err)
		}
		t, ok := tok.(xml.StartElement)
		if !ok {
			continue
		}
		switch t.Name.Local {
		case "row":
			if n, err := strconv.Atoi(attr(t, "r")); err == nil && n > 0 {
				row = n
			} else if seenRow {
				row++
			}
			seenRow = true
			nextCol = 0
		case "c":
			col := columnIndex(attr(t, "r"))
			cellRow := row
			if col < 0 {
				col = nextCol
			} else if n := cellRefRow(attr(t, "r")); n > 0 {
				cellRow = n
			}
			nextCol = col + 1
			s, err := strconv.Atoi(attr(t, "s"))
			if err != nil || s <= 0 || s >= len(styles) {
				continue
			}
			if len(sl.StyledCells) >= maxLayoutStyled {
				sl.Truncated = true
				continue
			}
			sl.StyledCells = append(sl.StyledCells, StyledCell{
				Ref:        columnName(col) + strconv.Itoa(cellRow),
				Row:        cellRow,
				Column:     col + 1,
				StyleIndex: s,
				Style:      styles[s],
			})
		case "mergeCell":
			mr, ok := parseMergedRange(sl.Name, attr(t, "ref"))
			if !ok {
				continue
			}
			if len(sl.MergeCells) >= maxLayoutMerges {
				sl.Truncated = true
				continue
			}
			sl.MergeCells = append(sl.MergeCells, mr)
		}
	}
}

// parseMergedRange parses "A1:C1" (also "$A$1:$C$2" and a lone
// "A1") into ordered 1-based coordinates. ok=false for anything
// that is not a plain cell range.
func parseMergedRange(sheet, ref string) (MergedRange, bool) {
	ref = strings.TrimSpace(ref)
	if ref == "" {
		return MergedRange{}, false
	}
	parts := strings.Split(ref, ":")
	if len(parts) > 2 {
		return MergedRange{}, false
	}
	c1, r1, ok := parseCellRef(parts[0])
	if !ok {
		return MergedRange{}, false
	}
	c2, r2 := c1, r1
	if len(parts) == 2 {
		var ok2 bool
		c2, r2, ok2 = parseCellRef(parts[1])
		if !ok2 {
			return MergedRange{}, false
		}
	}
	if c2 < c1 {
		c1, c2 = c2, c1
	}
	if r2 < r1 {
		r1, r2 = r2, r1
	}
	return MergedRange{
		Sheet:      sheet,
		Ref:        columnName(c1-1) + strconv.Itoa(r1) + ":" + columnName(c2-1) + strconv.Itoa(r2),
		FromColumn: c1, FromRow: r1, ToColumn: c2, ToRow: r2,
	}, true
}

// parseCellRef parses "$BC$12" into 1-based column and row.
func parseCellRef(ref string) (col, row int, ok bool) {
	ref = strings.TrimSpace(strings.ReplaceAll(ref, "$", ""))
	i := 0
	for i < len(ref) && ((ref[i] >= 'A' && ref[i] <= 'Z') || (ref[i] >= 'a' && ref[i] <= 'z')) {
		i++
	}
	if i == 0 || i == len(ref) {
		return 0, 0, false
	}
	col = columnIndex(ref[:i]) + 1
	row, err := strconv.Atoi(ref[i:])
	if err != nil || row <= 0 || col <= 0 {
		return 0, 0, false
	}
	return col, row, true
}

// cellRefRow returns the row of a cell reference ("BC12" -> 12), or
// 0 when the reference carries none.
func cellRefRow(ref string) int {
	_, row, ok := parseCellRef(ref)
	if !ok {
		return 0
	}
	return row
}

// columnName converts a 0-based column to letters (0 -> A, 26 -> AA).
func columnName(col int) string {
	if col < 0 {
		return ""
	}
	name := ""
	for n := col + 1; n > 0; {
		n--
		name = string(rune('A'+n%26)) + name
		n /= 26
	}
	return name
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
	var styles []CellStyle
	if stylesXML, ok, err := z.read("xl/styles.xml"); err != nil {
		return err
	} else if ok {
		styles = parseCellStyles(stylesXML)
	}

	sheets := parseWorkbookSheets(workbook, rels)
	if len(sheets) == 0 {
		return fmt.Errorf("%w: el XLSX no declara hojas", ErrCorrupt)
	}
	sawFormula := false
	var merges []MergedRange
	styledCells := 0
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
		res, err := b.parseXLSXSheet(idx, ref.name, sheetXML, shared, styles)
		sheetXML.Close()
		if err != nil {
			if z.err != nil {
				return z.err
			}
			return err
		}
		sawFormula = sawFormula || res.formula
		merges = append(merges, res.merges...)
		styledCells += res.styled
		if res.mergesTruncated {
			b.info.Truncated = true
		}
	}
	if sawFormula {
		b.note("fórmulas: se muestra el resultado guardado en el archivo, no se recalculan")
	}
	if len(merges) > 0 || styledCells > 0 {
		// Layout stays visible in the existing ficha without
		// changing Document/Sheet: the ranges are named (capped)
		// and the full data is available via XLSXLayoutBytes.
		var parts []string
		if len(merges) > 0 {
			shown := merges
			if len(shown) > 20 {
				shown = shown[:20]
			}
			refs := make([]string, len(shown))
			for i, m := range shown {
				refs[i] = m.Sheet + " " + m.Ref
			}
			part := "celdas combinadas (mergeCells): " + strings.Join(refs, ", ")
			if len(merges) > len(shown) {
				part += fmt.Sprintf(" y %d más", len(merges)-len(shown))
			}
			parts = append(parts, part)
		}
		if styledCells > 0 {
			parts = append(parts, fmt.Sprintf("estilos básicos (formato de número, fuente/negrita, relleno, alineación) leídos en %d celdas; detalle con XLSXLayoutBytes", styledCells))
		}
		b.note("%s", strings.Join(parts, "; "))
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

// builtinNumFormats names the common built-in number formats so a
// style reports a readable code even without a custom numFmt.
var builtinNumFormats = map[int]string{
	0: "General", 1: "0", 2: "0.00", 3: "#,##0", 4: "#,##0.00",
	9: "0%", 10: "0.00%", 11: "0.00E+00", 12: "# ?/?", 13: "# ??/??",
	14: "mm-dd-yy", 15: "d-mmm-yy", 16: "d-mmm", 17: "mmm-yy",
	18: "h:mm AM/PM", 19: "h:mm:ss AM/PM", 20: "h:mm", 21: "h:mm:ss",
	22: "m/d/yy h:mm", 37: "#,##0 ;(#,##0)", 38: "#,##0 ;[Red](#,##0)",
	39: "#,##0.00;(#,##0.00)", 40: "#,##0.00;[Red](#,##0.00)",
	44: `_("$"* #,##0.00_);_("$"* \(#,##0.00\);_("$"* "-"??_);_(@_)`,
	45: "mm:ss", 46: "[h]:mm:ss", 47: "mmss.0", 48: "##0.0E+0", 49: "@",
}

type fontDef struct {
	name, color  string
	size         float64
	bold, italic bool
}

type fillDef struct {
	pattern, color string
}

// parseCellStyles reads xl/styles.xml into the cellXfs catalog:
// per index, the number format (custom or built-in, with date
// detection), font, fill and alignment. Sections may be absent
// (a minimal styles.xml with only cellXfs still yields the number
// formats); unknown pieces stay zero-valued.
func parseCellStyles(data []byte) []CellStyle {
	dec := xmlDecoder(data)
	custom := map[int]string{}
	var fonts []fontDef
	var fills []fillDef
	var xfs []CellStyle
	section := "" // numFmts, fonts, fills or cellXfs
	var font *fontDef
	var fill *fillDef
	inPatternFill := false
	xfIndex := -1 // current cellXfs entry, for its alignment child
	for {
		tok, err := dec.Token()
		if err != nil {
			break
		}
		switch t := tok.(type) {
		case xml.StartElement:
			switch t.Name.Local {
			case "numFmts", "fonts", "fills", "cellXfs":
				section = t.Name.Local
			case "numFmt":
				id, _ := strconv.Atoi(attr(t, "numFmtId"))
				custom[id] = attr(t, "formatCode")
			case "font":
				if section == "fonts" {
					font = &fontDef{}
				}
			case "b":
				if font != nil {
					font.bold = xmlBoolAttr(t, "val", true)
				}
			case "i":
				if font != nil {
					font.italic = xmlBoolAttr(t, "val", true)
				}
			case "sz":
				if font != nil {
					font.size, _ = strconv.ParseFloat(attr(t, "val"), 64)
				}
			case "name":
				if font != nil {
					font.name = attr(t, "val")
				}
			case "color":
				if font != nil && font.color == "" {
					font.color = colorAttr(t)
				}
			case "fill":
				if section == "fills" {
					fill = &fillDef{}
				}
			case "patternFill":
				if fill != nil {
					fill.pattern = attr(t, "patternType")
					inPatternFill = true
				}
			case "fgColor":
				if fill != nil && inPatternFill && fill.color == "" {
					fill.color = colorAttr(t)
				}
			case "bgColor":
				if fill != nil && inPatternFill && fill.color == "" {
					fill.color = colorAttr(t)
				}
			case "xf":
				xfIndex = -1
				if section == "cellXfs" {
					numFmtID, _ := strconv.Atoi(attr(t, "numFmtId"))
					fontID, _ := strconv.Atoi(attr(t, "fontId"))
					fillID, _ := strconv.Atoi(attr(t, "fillId"))
					st := CellStyle{Index: len(xfs), NumFmtID: numFmtID}
					if code, ok := custom[numFmtID]; ok {
						st.NumFmt = code
						st.IsDate = isDateFormatCode(code)
					} else {
						st.NumFmt = builtinNumFormats[numFmtID]
						st.IsDate = builtinDateFormats[numFmtID]
					}
					if fontID >= 0 && fontID < len(fonts) {
						f := fonts[fontID]
						st.FontName, st.FontSize = f.name, f.size
						st.Bold, st.Italic, st.FontColor = f.bold, f.italic, f.color
					}
					if fillID >= 0 && fillID < len(fills) {
						st.FillPattern, st.FillColor = fills[fillID].pattern, fills[fillID].color
					}
					xfs = append(xfs, st)
					xfIndex = len(xfs) - 1
				}
			case "alignment":
				if xfIndex >= 0 {
					xfs[xfIndex].Horizontal = attr(t, "horizontal")
					xfs[xfIndex].Vertical = attr(t, "vertical")
					xfs[xfIndex].WrapText = xmlBoolAttr(t, "wrapText", false)
				}
			}
		case xml.EndElement:
			switch t.Name.Local {
			case "numFmts", "fonts", "fills", "cellXfs":
				if section == t.Name.Local {
					section = ""
				}
			case "font":
				if font != nil {
					fonts = append(fonts, *font)
					font = nil
				}
			case "patternFill":
				inPatternFill = false
			case "fill":
				if fill != nil {
					fills = append(fills, *fill)
					fill = nil
				}
			case "xf":
				xfIndex = -1
			}
		}
	}
	return xfs
}

// xmlBoolAttr reads an OOXML boolean attribute: absent means the
// element's presence value (def), "0"/"false"/"off" mean false.
func xmlBoolAttr(t xml.StartElement, name string, def bool) bool {
	v := strings.ToLower(strings.TrimSpace(attr(t, name)))
	switch v {
	case "":
		return def
	case "1", "true", "on":
		return true
	default:
		return false
	}
}

// colorAttr renders a color element: its ARGB rgb when present,
// "theme:N" for theme colors, "" otherwise.
func colorAttr(t xml.StartElement) string {
	if rgb := attr(t, "rgb"); rgb != "" {
		return rgb
	}
	if theme := attr(t, "theme"); theme != "" {
		return "theme:" + theme
	}
	return ""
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

// sheetParseResult is what one worksheet contributed beyond its
// rows: formulas seen, merged ranges and styled-cell count.
type sheetParseResult struct {
	formula         bool
	merges          []MergedRange
	mergesTruncated bool
	styled          int
}

// parseXLSXSheet streams one worksheet: values into the builder,
// plus the mergeCells ranges and styled-cell count for the ficha.
func (b *builder) parseXLSXSheet(idx int, sheetName string, r io.Reader, shared []string, styles []CellStyle) (sheetParseResult, error) {
	dec := xmlDecoderReader(r)
	var res sheetParseResult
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
			res.formula = sawFormula
			return res, fmt.Errorf("%w: XML de hoja XLSX ilegible: %v", ErrCorrupt, err)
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
				if s, err := strconv.Atoi(attr(t, "s")); err == nil && s >= 0 && s < len(styles) {
					cellDate = styles[s].IsDate
					if s > 0 {
						res.styled++
					}
				}
				valBuf.Reset()
				formBuf.Reset()
				inlBuf.Reset()
				capture = ""
			case "mergeCell":
				if mr, ok := parseMergedRange(sheetName, attr(t, "ref")); ok {
					if len(res.merges) >= maxLayoutMerges {
						res.mergesTruncated = true
					} else {
						res.merges = append(res.merges, mr)
					}
				}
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
	res.formula = sawFormula
	return res, nil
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
