package office

import (
	"errors"
	"strings"
	"testing"
)

// Synthetic workbook with mergeCells (normal, $-spelled, reversed
// and invalid) and a full styles.xml: custom numFmt, bold/italic
// font with color, solid fill, alignment and a date style.
func xlsxLayoutFixture(t *testing.T) []byte {
	t.Helper()
	return zipFixture(t, map[string]string{
		"xl/workbook.xml": `<?xml version="1.0"?>
		<workbook xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main"
		  xmlns:r="http://schemas.openxmlformats.org/officeDocument/2006/relationships">
		<sheets><sheet name="Ventas" sheetId="1" r:id="rId1"/>
		<sheet name="Resumen" sheetId="2" r:id="rId2"/></sheets></workbook>`,
		"xl/_rels/workbook.xml.rels": `<?xml version="1.0"?>
		<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships">
		<Relationship Id="rId1" Target="worksheets/sheet1.xml"/>
		<Relationship Id="rId2" Target="worksheets/sheet2.xml"/></Relationships>`,
		"xl/styles.xml": `<?xml version="1.0"?>
		<styleSheet xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main">
		<numFmts count="1"><numFmt numFmtId="164" formatCode="&quot;$&quot;#,##0"/></numFmts>
		<fonts count="3">
		  <font><sz val="11"/><name val="Calibri"/></font>
		  <font><b/><i val="0"/><sz val="14"/><color rgb="FFFFFFFF"/><name val="Calibri"/></font>
		  <font><i/><sz val="10"/><color theme="1"/><name val="Arial"/></font>
		</fonts>
		<fills count="3">
		  <fill><patternFill patternType="none"/></fill>
		  <fill><patternFill patternType="gray125"/></fill>
		  <fill><patternFill patternType="solid"><fgColor rgb="FF1F5C3D"/><bgColor rgb="FF1F5C3D"/></patternFill></fill>
		</fills>
		<borders count="1"><border><left/><right/><top/><bottom/><diagonal/></border></borders>
		<cellStyleXfs count="1"><xf numFmtId="0" fontId="0" fillId="0" borderId="0"/></cellStyleXfs>
		<cellXfs count="4">
		  <xf numFmtId="0" fontId="0" fillId="0" borderId="0" xfId="0"/>
		  <xf numFmtId="0" fontId="1" fillId="2" borderId="0" xfId="0" applyFont="1" applyFill="1"><alignment horizontal="center" vertical="center" wrapText="1"/></xf>
		  <xf numFmtId="164" fontId="2" fillId="0" borderId="0" xfId="0" applyNumberFormat="1"><alignment horizontal="right"/></xf>
		  <xf numFmtId="14" fontId="0" fillId="0" borderId="0" xfId="0" applyNumberFormat="1"/>
		</cellXfs></styleSheet>`,
		"xl/worksheets/sheet1.xml": `<?xml version="1.0"?>
		<worksheet xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main">
		<sheetData>
		<row r="1"><c r="A1" s="1" t="inlineStr"><is><t>Ventas del mes</t></is></c><c r="B1" s="0"><v>0</v></c></row>
		<row r="2"><c r="A2" t="inlineStr"><is><t>café</t></is></c><c r="B2" s="2"><v>1250000</v></c><c r="C2" s="3"><v>46006</v></c><c r="D2" s="99"><v>7</v></c></row>
		</sheetData>
		<mergeCells count="4"><mergeCell ref="A1:C1"/><mergeCell ref="$A$3:$B$4"/><mergeCell ref="C6:A5"/><mergeCell ref="no-es-rango"/></mergeCells>
		</worksheet>`,
		"xl/worksheets/sheet2.xml": `<?xml version="1.0"?>
		<worksheet xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main">
		<sheetData><row r="1"><c r="A1"><v>200</v></c></row></sheetData>
		<mergeCells count="1"><mergeCell ref="A2:B2"/></mergeCells>
		</worksheet>`,
	})
}

func TestXLSXLayoutMergeCellsYEstilos(t *testing.T) {
	data := xlsxLayoutFixture(t)
	layout, err := XLSXLayoutBytes(data)
	if err != nil {
		t.Fatal(err)
	}
	if len(layout.Sheets) != 2 || len(layout.Styles) != 4 {
		t.Fatalf("layout inesperado: %+v", layout)
	}
	ventas := layout.Sheets[0]
	// Invalid ref skipped, $ stripped, reversed range normalized.
	wantMerges := []MergedRange{
		{Sheet: "Ventas", Ref: "A1:C1", FromColumn: 1, FromRow: 1, ToColumn: 3, ToRow: 1},
		{Sheet: "Ventas", Ref: "A3:B4", FromColumn: 1, FromRow: 3, ToColumn: 2, ToRow: 4},
		{Sheet: "Ventas", Ref: "A5:C6", FromColumn: 1, FromRow: 5, ToColumn: 3, ToRow: 6},
	}
	if len(ventas.MergeCells) != len(wantMerges) {
		t.Fatalf("mergeCells=%+v", ventas.MergeCells)
	}
	for i, want := range wantMerges {
		if ventas.MergeCells[i] != want {
			t.Fatalf("merge[%d]=%+v, esperaba %+v", i, ventas.MergeCells[i], want)
		}
	}
	if len(layout.Sheets[1].MergeCells) != 1 || layout.Sheets[1].MergeCells[0].Ref != "A2:B2" {
		t.Fatalf("merge de Resumen: %+v", layout.Sheets[1].MergeCells)
	}

	// Styled cells: s=0 (default) and s=99 (outside catalog) excluded.
	if len(ventas.StyledCells) != 3 {
		t.Fatalf("styled=%+v", ventas.StyledCells)
	}
	head := ventas.StyledCells[0]
	if head.Ref != "A1" || head.Row != 1 || head.Column != 1 || head.StyleIndex != 1 {
		t.Fatalf("celda encabezado: %+v", head)
	}
	st := head.Style
	if !st.Bold || st.Italic || st.FontName != "Calibri" || st.FontSize != 14 ||
		st.FontColor != "FFFFFFFF" || st.FillPattern != "solid" || st.FillColor != "FF1F5C3D" ||
		st.Horizontal != "center" || st.Vertical != "center" || !st.WrapText ||
		st.NumFmt != "General" || st.IsDate {
		t.Fatalf("estilo encabezado incompleto: %+v", st)
	}
	money := ventas.StyledCells[1]
	if money.Ref != "B2" || money.Style.NumFmtID != 164 || money.Style.NumFmt != `"$"#,##0` ||
		!money.Style.Italic || money.Style.Bold || money.Style.FontName != "Arial" ||
		money.Style.FontColor != "theme:1" || money.Style.Horizontal != "right" || money.Style.WrapText {
		t.Fatalf("estilo moneda incompleto: %+v", money)
	}
	date := ventas.StyledCells[2]
	if date.Ref != "C2" || !date.Style.IsDate || date.Style.NumFmt != "mm-dd-yy" {
		t.Fatalf("estilo fecha: %+v", date)
	}
	// Catalog mirrors cellXfs order.
	if layout.Styles[1] != st || layout.Styles[2].NumFmtID != 164 {
		t.Fatalf("catálogo de estilos: %+v", layout.Styles)
	}
}

func TestXLSXExtractExponeMergeCellsEnNotas(t *testing.T) {
	doc := mustExtract(t, "ventas.xlsx", xlsxLayoutFixture(t))
	joined := strings.Join(doc.Info.Notes, "\n")
	for _, want := range []string{
		"celdas combinadas (mergeCells): Ventas A1:C1",
		"Ventas A5:C6",
		"Resumen A2:B2",
		"estilos básicos",
		"en 3 celdas",
	} {
		if !strings.Contains(joined, want) {
			t.Fatalf("nota sin %q:\n%s", want, joined)
		}
	}
	// Values and date rendering keep working through the new styles.
	if doc.Sheets[0].Rows[1][2] != "2025-12-15" {
		t.Fatalf("fecha con estilo nuevo: %v", doc.Sheets[0].Rows)
	}
}

func TestXLSXLayoutSinEstilosNiMergesYErrores(t *testing.T) {
	data := zipFixture(t, map[string]string{
		"xl/workbook.xml":          `<workbook xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main" xmlns:r="http://schemas.openxmlformats.org/officeDocument/2006/relationships"><sheets><sheet name="Hoja" sheetId="1" r:id="rId1"/></sheets></workbook>`,
		"xl/worksheets/sheet1.xml": `<worksheet xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main"><sheetData><row r="1"><c r="A1" s="2"><v>5</v></c></row></sheetData></worksheet>`,
	})
	layout, err := XLSXLayoutBytes(data)
	if err != nil {
		t.Fatal(err)
	}
	if len(layout.Sheets) != 1 || len(layout.Sheets[0].MergeCells) != 0 ||
		len(layout.Sheets[0].StyledCells) != 0 || len(layout.Styles) != 0 {
		t.Fatalf("layout vacío inesperado: %+v", layout)
	}
	if _, err := XLSXLayoutBytes([]byte("no soy zip")); !errors.Is(err, ErrCorrupt) {
		t.Fatalf("esperaba ErrCorrupt, llegó %v", err)
	}
	sinWorkbook := zipFixture(t, map[string]string{"xl/worksheets/sheet1.xml": "<worksheet/>"})
	if _, err := XLSXLayoutBytes(sinWorkbook); !errors.Is(err, ErrCorrupt) {
		t.Fatalf("sin workbook esperaba ErrCorrupt, llegó %v", err)
	}
	// Reader limits apply to layout too.
	r := NewReader(Limits{MaxFileBytes: 10})
	if _, err := r.XLSXLayoutBytes(data); !errors.Is(err, ErrTooLarge) {
		t.Fatalf("esperaba ErrTooLarge, llegó %v", err)
	}
}

func TestParseMergedRangeBordes(t *testing.T) {
	for _, bad := range []string{"", " ", "A", "1", "A0:B2", "A1:B", "A1:B2:C3", "A-1", ":B2"} {
		if _, ok := parseMergedRange("H", bad); ok {
			t.Fatalf("ref inválida aceptada: %q", bad)
		}
	}
	mr, ok := parseMergedRange("H", "aa10")
	if !ok || mr.Ref != "AA10:AA10" || mr.FromColumn != 27 || mr.FromRow != 10 {
		t.Fatalf("ref simple: %+v ok=%v", mr, ok)
	}
}
