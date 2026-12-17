package office

import (
	"archive/zip"
	"bytes"
	"errors"
	"strings"
	"testing"
)

func mustExtract(t *testing.T, name string, data []byte) Document {
	t.Helper()
	doc, err := ExtractBytes(name, data)
	if err != nil {
		t.Fatalf("ExtractBytes(%s): %v", name, err)
	}
	return doc
}

func zipFixture(t *testing.T, files map[string]string) []byte {
	t.Helper()
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	for name, content := range files {
		w, err := zw.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := w.Write([]byte(content)); err != nil {
			t.Fatal(err)
		}
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func TestCSVSemicolonTotalsAndSearch(t *testing.T) {
	// Colombian Excel style: ';' delimiter, decimal comma, $ amounts.
	data := []byte("producto;cantidad;valor\n" +
		"Café pergamino;10;$ 1.000,50\n" +
		"Plátano;5;$ 2.000,50\n" +
		"Cacao;15;$ 3.000,00\n")
	doc := mustExtract(t, "ventas.csv", data)
	if len(doc.Sheets) != 1 || doc.Info.Rows != 4 || doc.Info.Columns != 3 {
		t.Fatalf("ficha inesperada: %+v", doc.Info)
	}
	var cantidad, valor *ColumnStats
	for i := range doc.Info.Sheets[0].Numeric {
		st := &doc.Info.Sheets[0].Numeric[i]
		switch st.Header {
		case "cantidad":
			cantidad = st
		case "valor":
			valor = st
		}
	}
	if cantidad == nil || cantidad.Sum != 30 || cantidad.Average != 10 {
		t.Fatalf("cantidad mal agregada: %+v", cantidad)
	}
	if valor == nil || valor.Sum != 6001 || valor.Count != 3 {
		t.Fatalf("valor mal agregado: %+v", valor)
	}
	ficha := doc.Ficha()
	for _, want := range []string{"ventas.csv", "cantidad: 3 valores numéricos, total 30, promedio 10", "valor:"} {
		if !strings.Contains(ficha, want) {
			t.Errorf("ficha sin %q:\n%s", want, ficha)
		}
	}
	// Accent-insensitive search finds Café by "cafe", with coordinates.
	hits := doc.Search("cafe", 10)
	if len(hits) != 1 || hits[0].Row != 2 || hits[0].Column != 1 {
		t.Fatalf("búsqueda inesperada: %+v", hits)
	}
}

func TestTSVTXTMarkdown(t *testing.T) {
	doc := mustExtract(t, "datos.tsv", []byte("a\tb\n1\t2\n3\t4\n"))
	if doc.Info.Format != "tsv" || doc.Info.Rows != 3 {
		t.Fatalf("tsv inesperado: %+v", doc.Info)
	}
	doc = mustExtract(t, "nota.md", []byte("# Título\n\nHola café\nsegunda línea\n"))
	if doc.Info.Words == 0 || !strings.Contains(doc.Text, "Hola café") {
		t.Fatalf("md inesperado: %+v texto=%q", doc.Info, doc.Text)
	}
	hits := doc.Search("segunda", 5)
	if len(hits) != 1 || hits[0].Line != 4 {
		t.Fatalf("búsqueda en texto inesperada: %+v", hits)
	}
	// Latin-1 bytes fall back instead of replacement glyphs.
	doc = mustExtract(t, "viejo.txt", []byte("caf\xe9 con leche\n"))
	if !strings.Contains(doc.Text, "café") {
		t.Fatalf("latin-1 mal decodificado: %q", doc.Text)
	}
}

func TestJSONTableAndFlatten(t *testing.T) {
	doc := mustExtract(t, "lotes.json", []byte(`[
		{"finca":"La Vega","kilos":100},
		{"finca":"El Alto","kilos":250,"nota":"húmedo"}
	]`))
	if len(doc.Sheets) != 1 || doc.Info.Rows != 3 {
		t.Fatalf("json tabla inesperada: %+v", doc.Info)
	}
	found := false
	for _, st := range doc.Info.Sheets[0].Numeric {
		if st.Header == "kilos" && st.Sum == 350 && st.Average == 175 {
			found = true
		}
	}
	if !found {
		t.Fatalf("totales JSON ausentes: %+v", doc.Info.Sheets[0].Numeric)
	}
	if !strings.Contains(doc.Text, "finca: La Vega") {
		t.Fatalf("texto JSON inesperado:\n%s", doc.Text)
	}
	if _, err := ExtractBytes("roto.json", []byte("{no")); !errors.Is(err, ErrCorrupt) {
		t.Fatalf("esperaba ErrCorrupt, llegó %v", err)
	}
}

func TestHTMLStripsScriptAndExtractsTable(t *testing.T) {
	data := []byte(`<html><head><title>Precios &amp; café</title>
	<script>var secreto = 1;</script><style>.x{}</style></head>
	<body><h1>Precios</h1><p>Texto &lt;visible&gt;</p>
	<table><tr><th>producto</th><th>precio</th></tr>
	<tr><td>café</td><td>1000</td></tr>
	<tr><td>plátano</td><td>2000</td></tr></table></body></html>`)
	doc := mustExtract(t, "pagina.html", data)
	if strings.Contains(doc.Text, "secreto") {
		t.Fatalf("el script se filtró:\n%s", doc.Text)
	}
	if !strings.Contains(doc.Text, "Texto <visible>") {
		t.Fatalf("entidades mal decodificadas:\n%s", doc.Text)
	}
	if len(doc.Sheets) != 1 || doc.Sheets[0].Name != "Tabla 1" || doc.Info.Rows != 3 {
		t.Fatalf("tabla HTML inesperada: %+v", doc.Info)
	}
	for _, st := range doc.Info.Sheets[0].Numeric {
		if st.Header == "precio" && st.Sum != 3000 {
			t.Fatalf("total HTML mal: %+v", st)
		}
	}
}

func TestDOCXParagraphsAndTable(t *testing.T) {
	data := zipFixture(t, map[string]string{
		"word/document.xml": `<?xml version="1.0"?>
		<w:document xmlns:w="http://schemas.openxmlformats.org/wordprocessingml/2006/main">
		<w:body>
		<w:p><w:r><w:t>Informe de cosecha</w:t></w:r></w:p>
		<w:tbl>
		  <w:tr><w:tc><w:p><w:r><w:t>producto</w:t></w:r></w:p></w:tc>
		        <w:tc><w:p><w:r><w:t>kilos</w:t></w:r></w:p></w:tc></w:tr>
		  <w:tr><w:tc><w:p><w:r><w:t>café</w:t></w:r></w:p></w:tc>
		        <w:tc><w:p><w:r><w:t>120</w:t></w:r></w:p></w:tc></w:tr>
		</w:tbl>
		<w:p><w:r><w:t>Fin del informe</w:t></w:r></w:p>
		</w:body></w:document>`,
	})
	doc := mustExtract(t, "informe.docx", data)
	for _, want := range []string{"Informe de cosecha", "Fin del informe"} {
		if !strings.Contains(doc.Text, want) {
			t.Errorf("docx sin %q:\n%s", want, doc.Text)
		}
	}
	if len(doc.Sheets) != 1 || doc.Info.Rows != 2 {
		t.Fatalf("tabla docx inesperada: %+v", doc.Info)
	}
}

func TestODTParagraphsAndTable(t *testing.T) {
	data := zipFixture(t, map[string]string{
		"content.xml": `<?xml version="1.0"?>
		<office:document-content xmlns:office="urn:oasis:names:tc:opendocument:xmlns:office:1.0"
		  xmlns:text="urn:oasis:names:tc:opendocument:xmlns:text:1.0"
		  xmlns:table="urn:oasis:names:tc:opendocument:xmlns:table:1.0">
		<office:body><office:text>
		<text:h>Acta</text:h>
		<text:p>Se acordó vender el <text:span>café</text:span>.</text:p>
		<table:table table:name="Acuerdos">
		  <table:table-row>
		    <table:table-cell><text:p>concepto</text:p></table:table-cell>
		    <table:table-cell><text:p>valor</text:p></table:table-cell>
		  </table:table-row>
		  <table:table-row>
		    <table:table-cell><text:p>transporte</text:p></table:table-cell>
		    <table:table-cell><text:p>500</text:p></table:table-cell>
		  </table:table-row>
		</table:table>
		</office:text></office:body></office:document-content>`,
	})
	doc := mustExtract(t, "acta.odt", data)
	if !strings.Contains(doc.Text, "Se acordó vender el café.") {
		t.Fatalf("odt texto inesperado:\n%s", doc.Text)
	}
	if len(doc.Sheets) != 1 || doc.Sheets[0].Name != "Acuerdos" {
		t.Fatalf("tabla odt inesperada: %+v", doc.Info.Sheets)
	}
}

func TestXLSXSheetsSharedStringsFormulaAndDate(t *testing.T) {
	data := zipFixture(t, map[string]string{
		"xl/workbook.xml": `<?xml version="1.0"?>
		<workbook xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main"
		  xmlns:r="http://schemas.openxmlformats.org/officeDocument/2006/relationships">
		<sheets><sheet name="Ventas" sheetId="1" r:id="rId1"/>
		<sheet name="Resumen" sheetId="2" r:id="rId2"/></sheets></workbook>`,
		"xl/_rels/workbook.xml.rels": `<?xml version="1.0"?>
		<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships">
		<Relationship Id="rId1" Target="worksheets/sheet1.xml"/>
		<Relationship Id="rId2" Target="worksheets/sheet2.xml"/></Relationships>`,
		"xl/sharedStrings.xml": `<?xml version="1.0"?>
		<sst xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main">
		<si><t>producto</t></si><si><t>kilos</t></si><si><t>fecha</t></si>
		<si><t>café</t></si></sst>`,
		"xl/styles.xml": `<?xml version="1.0"?>
		<styleSheet xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main">
		<cellXfs count="2"><xf numFmtId="0"/><xf numFmtId="14" applyNumberFormat="1"/></cellXfs>
		</styleSheet>`,
		"xl/worksheets/sheet1.xml": `<?xml version="1.0"?>
		<worksheet xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main">
		<sheetData>
		<row r="1"><c r="A1" t="s"><v>0</v></c><c r="B1" t="s"><v>1</v></c><c r="C1" t="s"><v>2</v></c></row>
		<row r="2"><c r="A2" t="s"><v>3</v></c><c r="B2"><v>120</v></c><c r="C2" s="1"><v>46006</v></c></row>
		<row r="3"><c r="A3" t="inlineStr"><is><t>plátano</t></is></c>
		<c r="B3"><f>SUM(B2:B2)</f><v>80</v></c><c r="C3" s="1"><v>46007</v></c></row>
		</sheetData></worksheet>`,
		"xl/worksheets/sheet2.xml": `<?xml version="1.0"?>
		<worksheet xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main">
		<sheetData><row r="1"><c r="A1" t="inlineStr"><is><t>total</t></is></c>
		<c r="B1"><v>200</v></c></row></sheetData></worksheet>`,
	})
	doc := mustExtract(t, "libro.xlsx", data)
	if len(doc.Sheets) != 2 || doc.Sheets[0].Name != "Ventas" || doc.Sheets[1].Name != "Resumen" {
		t.Fatalf("hojas xlsx inesperadas: %+v", doc.Info.Sheets)
	}
	ventas := doc.Sheets[0]
	if ventas.Rows[1][0] != "café" || ventas.Rows[2][0] != "plátano" || ventas.Rows[2][1] != "80" {
		t.Fatalf("celdas xlsx inesperadas: %v", ventas.Rows)
	}
	// Excel serial 46006 with a date style renders as a date, and so
	// does not pollute the numeric totals.
	if ventas.Rows[1][2] != "2025-12-15" {
		t.Fatalf("fecha xlsx inesperada: %q", ventas.Rows[1][2])
	}
	for _, st := range doc.Info.Sheets[0].Numeric {
		if st.Header == "kilos" && (st.Sum != 200 || st.Average != 100) {
			t.Fatalf("totales xlsx mal: %+v", st)
		}
		if st.Header == "fecha" {
			t.Fatalf("la columna fecha no debió sumar: %+v", st)
		}
	}
	if !strings.Contains(doc.Ficha(), "no se recalculan") {
		t.Fatalf("la ficha debió avisar de fórmulas:\n%s", doc.Ficha())
	}
	hits := doc.Search("platano", 5)
	if len(hits) != 1 || hits[0].Sheet != "Ventas" || hits[0].Row != 3 {
		t.Fatalf("búsqueda xlsx inesperada: %+v", hits)
	}
}

func TestODSRepeatedRowsAndValues(t *testing.T) {
	data := zipFixture(t, map[string]string{
		"content.xml": `<?xml version="1.0"?>
		<office:document-content xmlns:office="urn:oasis:names:tc:opendocument:xmlns:office:1.0"
		  xmlns:text="urn:oasis:names:tc:opendocument:xmlns:text:1.0"
		  xmlns:table="urn:oasis:names:tc:opendocument:xmlns:table:1.0">
		<office:body><office:spreadsheet>
		<table:table table:name="Cosecha">
		  <table:table-row>
		    <table:table-cell office:value-type="string"><text:p>producto</text:p></table:table-cell>
		    <table:table-cell office:value-type="string"><text:p>kilos</text:p></table:table-cell>
		    <table:table-cell table:number-columns-repeated="16382"/>
		  </table:table-row>
		  <table:table-row>
		    <table:table-cell office:value-type="string"><text:p>café</text:p></table:table-cell>
		    <table:table-cell office:value-type="float" office:value="120.5"><text:p>120,5</text:p></table:table-cell>
		  </table:table-row>
		  <table:table-row table:number-rows-repeated="1048574">
		    <table:table-cell table:number-columns-repeated="16384"/>
		  </table:table-row>
		</table:table>
		</office:spreadsheet></office:body></office:document-content>`,
	})
	doc := mustExtract(t, "cosecha.ods", data)
	if len(doc.Sheets) != 1 || doc.Sheets[0].Name != "Cosecha" {
		t.Fatalf("hoja ods inesperada: %+v", doc.Info.Sheets)
	}
	// The million padded empty rows/columns must not inflate the ficha.
	if doc.Info.Rows != 2 || doc.Info.Columns != 2 {
		t.Fatalf("relleno ODS infló la ficha: filas=%d columnas=%d", doc.Info.Rows, doc.Info.Columns)
	}
	for _, st := range doc.Info.Sheets[0].Numeric {
		if st.Header == "kilos" && st.Sum != 120.5 {
			t.Fatalf("total ods mal: %+v", st)
		}
	}
}

func TestLimitsAreHard(t *testing.T) {
	// File size is a hard error.
	r := NewReader(Limits{MaxFileBytes: 10})
	if _, err := r.ExtractBytes("grande.csv", []byte("a,b\n1,2\n3,4\n5,6\n")); !errors.Is(err, ErrTooLarge) {
		t.Fatalf("esperaba ErrTooLarge, llegó %v", err)
	}
	// Rows truncate but the true count is reported.
	r = NewReader(Limits{MaxRows: 2, MaxTextBytes: 20})
	doc, err := r.ExtractBytes("muchas.csv", []byte("n\n1\n2\n3\n4\n5\n"))
	if err != nil {
		t.Fatal(err)
	}
	if !doc.Info.Truncated || doc.Info.Rows != 6 || len(doc.Sheets[0].Rows) != 2 {
		t.Fatalf("truncamiento inesperado: %+v filas guardadas=%d", doc.Info, len(doc.Sheets[0].Rows))
	}
	if len(doc.Text) > 20 {
		t.Fatalf("texto supera el límite: %d bytes", len(doc.Text))
	}
	// Unsupported and corrupt inputs are named errors, not panics.
	if _, err := ExtractBytes("foto.png", []byte("...")); !errors.Is(err, ErrUnsupported) {
		t.Fatalf("esperaba ErrUnsupported, llegó %v", err)
	}
	if _, err := ExtractBytes("falso.xlsx", []byte("no soy zip")); !errors.Is(err, ErrCorrupt) {
		t.Fatalf("esperaba ErrCorrupt, llegó %v", err)
	}
}

func TestParseNumberFormats(t *testing.T) {
	cases := map[string]float64{
		"1234":           1234,
		"1234.56":        1234.56,
		"1234,56":        1234.56,
		"$ 1.234.567,89": 1234567.89,
		"1,234,567.89":   1234567.89,
		"(1.234,50)":     -1234.50,
		"12 %":           12,
		"-42":            -42,
		// Miles es-CO con un solo punto: nunca dividido por mil.
		"9.500":     9500,
		"2.000":     2000,
		"$9.500":    9500,
		"$ 9.500":   9500,
		"1.234.567": 1234567,
		"1.234,56":  1234.56,
		"9500":      9500,
		"2,5":       2.5,
		"0.500":     0.5,
		"-9.500":    -9500,
		"(9.500)":   -9500,
	}
	for in, want := range cases {
		got, ok := ParseNumber(in)
		if !ok || got != want {
			t.Errorf("ParseNumber(%q) = %v,%v; esperaba %v", in, got, ok, want)
		}
	}
	for _, in := range []string{"", "café", "12a", "1.2.3.4.5x"} {
		if _, ok := ParseNumber(in); ok {
			t.Errorf("ParseNumber(%q) debió fallar", in)
		}
	}
}

func TestInspectMatchesExtractInfo(t *testing.T) {
	data := []byte("a;b\n1;2\n")
	info, err := InspectBytes("x.csv", data)
	if err != nil {
		t.Fatal(err)
	}
	if info.Format != "csv" || info.Rows != 2 || !strings.Contains(info.Ficha(), "x.csv") {
		t.Fatalf("inspect inesperado: %+v", info)
	}
}

func TestParseNumberCuentaColombiana(t *testing.T) {
	kilos, ok := ParseNumber("2.100")
	if !ok || kilos != 2100 {
		t.Fatalf("ParseNumber(%q) = %v,%v; esperaba 2100", "2.100", kilos, ok)
	}
	precio, ok := ParseNumber("9.500")
	if !ok || precio != 9500 {
		t.Fatalf("ParseNumber(%q) = %v,%v; esperaba 9500", "9.500", precio, ok)
	}
	if total := kilos * precio; total != 19950000 {
		t.Errorf("2.100 kg x 9.500 = %v; esperaba 19950000", total)
	}
}
