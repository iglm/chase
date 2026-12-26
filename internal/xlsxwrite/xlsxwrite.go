// Package xlsxwrite escribe libros .xlsx reales (Office Open XML)
// solo con la librería estándar: varias hojas, celdas de texto y
// número, fórmulas vivas (SUM/AVERAGE/MIN/MAX/COUNT con valor
// cacheado <v> calculado en Go puro, ver formula.go), encabezado
// con estilo, anchos y primera fila congelada. Nació porque Chase leía Excel pero no lo creaba:
// ante «genera un Excel» devolvía CSV en texto (Lucas, 2026-12-19).
package xlsxwrite

import (
	"archive/zip"
	"bytes"
	"encoding/xml"
	"fmt"
	"sort"
	"strconv"
	"strings"
)

// Cell es una celda: texto, número o fórmula viva (sin «=» inicial
// también se acepta; se normaliza). Si Formula != "" manda la fórmula.
// Currency aplica el estilo de moneda (s="3") a números y fórmulas.
type Cell struct {
	Text     string
	Number   *float64
	Formula  string
	Currency bool
}

// T crea una celda de texto. N una numérica. F una fórmula viva.
func T(s string) Cell  { return Cell{Text: s} }
func N(v float64) Cell { return Cell{Number: &v} }
func F(formula string) Cell {
	return Cell{Formula: strings.TrimPrefix(strings.TrimSpace(formula), "=")}
}
func (c Cell) isEmpty() bool { return c.Text == "" && c.Number == nil && c.Formula == "" }

// Sheet es una hoja: nombre y filas de celdas. Header marca la
// primera fila como encabezado (negrita, fondo, congelada, filtro).
type Sheet struct {
	Name       string
	Rows       [][]Cell
	Header     bool
	Widths     []float64 // ancho por columna; 0 = automático acotado
	MergeCells []string  // rangos combinados, ej. "A1:C1"
}

// Workbook es el libro completo.
type Workbook struct {
	Sheets []Sheet
	Title  string
	Author string
}

func colName(n int) string { // 1 -> A, 27 -> AA
	s := ""
	for n > 0 {
		n--
		s = string(rune('A'+n%26)) + s
		n /= 26
	}
	return s
}

// ColName expone el nombre de columna para construir fórmulas.
func ColName(n int) string { return colName(n) }

func esc(s string) string {
	var b bytes.Buffer
	_ = xml.EscapeText(&b, []byte(s))
	return b.String()
}

func cleanSheetName(name string, used map[string]bool) string {
	name = strings.Map(func(r rune) rune {
		if strings.ContainsRune(`[]:*?/\`, r) || r < 0x20 {
			return '-'
		}
		return r
	}, strings.TrimSpace(name))
	if name == "" {
		name = "Hoja"
	}
	if r := []rune(name); len(r) > 31 {
		name = string(r[:31])
	}
	base := name
	for i := 2; used[strings.ToLower(name)]; i++ {
		suffix := fmt.Sprintf(" (%d)", i)
		r := []rune(base)
		if len(r)+len(suffix) > 31 {
			r = r[:31-len(suffix)]
		}
		name = string(r) + suffix
	}
	used[strings.ToLower(name)] = true
	return name
}

// Bytes serializa el libro a .xlsx. Falla si no hay hojas o si una
// fórmula viene vacía; nunca escribe un archivo a medias.
func (wb Workbook) Bytes() ([]byte, error) {
	if len(wb.Sheets) == 0 {
		return nil, fmt.Errorf("xlsxwrite: libro sin hojas")
	}
	used := map[string]bool{}
	sheets := make([]Sheet, len(wb.Sheets))
	originalNames := make([]string, len(wb.Sheets))
	for i, sh := range wb.Sheets {
		originalNames[i] = sh.Name
		sh.Name = cleanSheetName(sh.Name, used)
		for _, row := range sh.Rows {
			for _, c := range row {
				if c.Formula != "" && strings.TrimSpace(c.Formula) == "" {
					return nil, fmt.Errorf("xlsxwrite: fórmula vacía en hoja %q", sh.Name)
				}
			}
		}
		sheets[i] = sh
	}
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	write := func(name, content string) error {
		w, err := zw.Create(name)
		if err != nil {
			return err
		}
		_, err = w.Write([]byte(content))
		return err
	}
	var ct strings.Builder
	ct.WriteString(`<?xml version="1.0" encoding="UTF-8" standalone="yes"?>` + "\n")
	ct.WriteString(`<Types xmlns="http://schemas.openxmlformats.org/package/2006/content-types">`)
	ct.WriteString(`<Default Extension="rels" ContentType="application/vnd.openxmlformats-package.relationships+xml"/>`)
	ct.WriteString(`<Default Extension="xml" ContentType="application/xml"/>`)
	ct.WriteString(`<Override PartName="/xl/workbook.xml" ContentType="application/vnd.openxmlformats-officedocument.spreadsheetml.sheet.main+xml"/>`)
	ct.WriteString(`<Override PartName="/xl/styles.xml" ContentType="application/vnd.openxmlformats-officedocument.spreadsheetml.styles+xml"/>`)
	ct.WriteString(`<Override PartName="/docProps/core.xml" ContentType="application/vnd.openxmlformats-package.core-properties+xml"/>`)
	for i := range sheets {
		fmt.Fprintf(&ct, `<Override PartName="/xl/worksheets/sheet%d.xml" ContentType="application/vnd.openxmlformats-officedocument.spreadsheetml.worksheet+xml"/>`, i+1)
	}
	ct.WriteString(`</Types>`)
	if err := write("[Content_Types].xml", ct.String()); err != nil {
		return nil, err
	}
	if err := write("_rels/.rels", `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>`+"\n"+
		`<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships">`+
		`<Relationship Id="rId1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/officeDocument" Target="xl/workbook.xml"/>`+
		`<Relationship Id="rId2" Type="http://schemas.openxmlformats.org/package/2006/relationships/metadata/core-properties" Target="docProps/core.xml"/>`+
		`</Relationships>`); err != nil {
		return nil, err
	}
	author := wb.Author
	if author == "" {
		author = "Chase"
	}
	title := wb.Title
	if title == "" {
		title = "Libro de Chase"
	}
	if err := write("docProps/core.xml", `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>`+"\n"+
		`<cp:coreProperties xmlns:cp="http://schemas.openxmlformats.org/package/2006/metadata/core-properties" xmlns:dc="http://purl.org/dc/elements/1.1/">`+
		`<dc:title>`+esc(title)+`</dc:title><dc:creator>`+esc(author)+`</dc:creator></cp:coreProperties>`); err != nil {
		return nil, err
	}
	var wbx, rels strings.Builder
	wbx.WriteString(`<?xml version="1.0" encoding="UTF-8" standalone="yes"?>` + "\n")
	wbx.WriteString(`<workbook xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main" xmlns:r="http://schemas.openxmlformats.org/officeDocument/2006/relationships"><sheets>`)
	rels.WriteString(`<?xml version="1.0" encoding="UTF-8" standalone="yes"?>` + "\n")
	rels.WriteString(`<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships">`)
	for i, sh := range sheets {
		fmt.Fprintf(&wbx, `<sheet name="%s" sheetId="%d" r:id="rId%d"/>`, esc(sh.Name), i+1, i+1)
		fmt.Fprintf(&rels, `<Relationship Id="rId%d" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/worksheet" Target="worksheets/sheet%d.xml"/>`, i+1, i+1)
	}
	fmt.Fprintf(&rels, `<Relationship Id="rId%d" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/styles" Target="styles.xml"/>`, len(sheets)+1)
	rels.WriteString(`</Relationships>`)
	wbx.WriteString(`</sheets><calcPr fullCalcOnLoad="1"/></workbook>`)
	if err := write("xl/workbook.xml", wbx.String()); err != nil {
		return nil, err
	}
	if err := write("xl/_rels/workbook.xml.rels", rels.String()); err != nil {
		return nil, err
	}
	// Estilos: 0 normal, 1 encabezado (negrita blanca sobre verde
	// oscuro), 2 número con miles, 3 moneda COP sin decimales.
	if err := write("xl/styles.xml", `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>`+"\n"+
		`<styleSheet xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main">`+
		`<numFmts count="2"><numFmt numFmtId="164" formatCode="#,##0.00"/><numFmt numFmtId="165" formatCode="&quot;$&quot;#,##0"/></numFmts>`+
		`<fonts count="2"><font><sz val="11"/><name val="Calibri"/></font><font><b/><sz val="11"/><color rgb="FFFFFFFF"/><name val="Calibri"/></font></fonts>`+
		`<fills count="3"><fill><patternFill patternType="none"/></fill><fill><patternFill patternType="gray125"/></fill><fill><patternFill patternType="solid"><fgColor rgb="FF1F5C3D"/><bgColor rgb="FF1F5C3D"/></patternFill></fill></fills>`+
		`<borders count="1"><border><left/><right/><top/><bottom/><diagonal/></border></borders>`+
		`<cellStyleXfs count="1"><xf numFmtId="0" fontId="0" fillId="0" borderId="0"/></cellStyleXfs>`+
		`<cellXfs count="4">`+
		`<xf numFmtId="0" fontId="0" fillId="0" borderId="0" xfId="0"/>`+
		`<xf numFmtId="0" fontId="1" fillId="2" borderId="0" xfId="0" applyFont="1" applyFill="1"><alignment horizontal="center" vertical="center" wrapText="1"/></xf>`+
		`<xf numFmtId="164" fontId="0" fillId="0" borderId="0" xfId="0" applyNumberFormat="1"/>`+
		`<xf numFmtId="165" fontId="0" fillId="0" borderId="0" xfId="0" applyNumberFormat="1"/>`+
		`</cellXfs></styleSheet>`); err != nil {
		return nil, err
	}
	ev := newEvaluator(sheets, originalNames)
	for i, sh := range sheets {
		if err := write(fmt.Sprintf("xl/worksheets/sheet%d.xml", i+1), sheetXML(sh, i, ev)); err != nil {
			return nil, err
		}
	}
	if err := zw.Close(); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// sheetXML serializa una hoja; ev aporta el valor cacheado <v> de
// las fórmulas que el mini-evaluador sabe resolver.
func sheetXML(sh Sheet, sheetIdx int, ev *evaluator) string {
	maxCol := 0
	for _, row := range sh.Rows {
		if len(row) > maxCol {
			maxCol = len(row)
		}
	}
	var b strings.Builder
	b.WriteString(`<?xml version="1.0" encoding="UTF-8" standalone="yes"?>` + "\n")
	b.WriteString(`<worksheet xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main">`)
	if sh.Header && len(sh.Rows) > 0 {
		b.WriteString(`<sheetViews><sheetView workbookViewId="0"><pane ySplit="1" topLeftCell="A2" activePane="bottomLeft" state="frozen"/><selection pane="bottomLeft" activeCell="A2" sqref="A2"/></sheetView></sheetViews>`)
	}
	if maxCol > 0 {
		b.WriteString(`<cols>`)
		for c := 1; c <= maxCol; c++ {
			w := 0.0
			if c-1 < len(sh.Widths) {
				w = sh.Widths[c-1]
			}
			if w <= 0 {
				w = autoWidth(sh, c)
			}
			fmt.Fprintf(&b, `<col min="%d" max="%d" width="%s" customWidth="1"/>`, c, c, strconv.FormatFloat(w, 'f', 1, 64))
		}
		b.WriteString(`</cols>`)
	}
	b.WriteString(`<sheetData>`)
	for r, row := range sh.Rows {
		fmt.Fprintf(&b, `<row r="%d">`, r+1)
		for c, cell := range row {
			if cell.isEmpty() {
				continue
			}
			ref := colName(c+1) + strconv.Itoa(r+1)
			style := ""
			if sh.Header && r == 0 {
				style = ` s="1"`
			}
			switch {
			case cell.Formula != "":
				if style == "" && cell.Currency {
					style = ` s="3"`
				}
				formula := strings.TrimPrefix(strings.TrimSpace(cell.Formula), "=")
				out := ev.formulaOutcome(sheetIdx, r, c)
				switch {
				case out.ok && out.errCode != "":
					fmt.Fprintf(&b, `<c r="%s"%s t="e"><f>%s</f><v>%s</v></c>`, ref, style, esc(formula), esc(out.errCode))
				case out.ok:
					fmt.Fprintf(&b, `<c r="%s"%s><f>%s</f><v>%s</v></c>`, ref, style, esc(formula), cachedValueXML(out.value))
				default:
					// No evaluable en Go (otra función, ciclo):
					// sin <v>, Excel recalcula al abrir.
					fmt.Fprintf(&b, `<c r="%s"%s><f>%s</f></c>`, ref, style, esc(formula))
				}
			case cell.Number != nil:
				if style == "" {
					if cell.Currency {
						style = ` s="3"`
					} else {
						style = ` s="2"`
					}
				}
				fmt.Fprintf(&b, `<c r="%s"%s><v>%s</v></c>`, ref, style, strconv.FormatFloat(*cell.Number, 'f', -1, 64))
			default:
				fmt.Fprintf(&b, `<c r="%s"%s t="inlineStr"><is><t xml:space="preserve">%s</t></is></c>`, ref, style, esc(cell.Text))
			}
		}
		b.WriteString(`</row>`)
	}
	b.WriteString(`</sheetData>`)
	if sh.Header && len(sh.Rows) > 1 && maxCol > 0 {
		fmt.Fprintf(&b, `<autoFilter ref="A1:%s%d"/>`, colName(maxCol), len(sh.Rows))
	}
	var merges []string
	for _, m := range sh.MergeCells {
		if m = strings.TrimSpace(m); m != "" {
			merges = append(merges, m)
		}
	}
	if len(merges) > 0 {
		fmt.Fprintf(&b, `<mergeCells count="%d">`, len(merges))
		for _, m := range merges {
			fmt.Fprintf(&b, `<mergeCell ref="%s"/>`, esc(m))
		}
		b.WriteString(`</mergeCells>`)
	}
	b.WriteString(`</worksheet>`)
	return b.String()
}

func autoWidth(sh Sheet, col int) float64 {
	max := 10.0
	for _, row := range sh.Rows {
		if col-1 >= len(row) {
			continue
		}
		c := row[col-1]
		n := float64(len([]rune(c.Text))) + 2
		if c.Number != nil {
			n = 16
		}
		if n > max {
			max = n
		}
	}
	if max > 42 {
		max = 42
	}
	return max
}

// SortedKeys ayuda a construir hojas deterministas desde mapas.
func SortedKeys[V any](m map[string]V) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}
