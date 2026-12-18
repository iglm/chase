package office

import (
	"archive/zip"
	"bytes"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"
)

// M-328 regression: the live failure. "SEGUIMIENTO INDICADORES 2026-
// DICIEMBRE 14.xlsx" carries 777 ZIP entries and the old 512-entry
// cap bounced it back at the owner. Real field workbooks carry
// hundreds of entries (drawings, pivots, printer settings); only
// the relevant parts are decompressed.
func TestXLSX777EntriesReads(t *testing.T) {
	files := map[string]string{
		"xl/workbook.xml":            `<workbook xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main" xmlns:r="http://schemas.openxmlformats.org/officeDocument/2006/relationships"><sheets><sheet name="Seguimiento" sheetId="1" r:id="rId1"/></sheets></workbook>`,
		"xl/_rels/workbook.xml.rels": `<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships"><Relationship Id="rId1" Target="worksheets/sheet1.xml"/></Relationships>`,
		"xl/worksheets/sheet1.xml": `<worksheet xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main"><sheetData>` +
			`<row r="1"><c r="A1" t="inlineStr"><is><t>indicador</t></is></c><c r="B1" t="inlineStr"><is><t>valor</t></is></c></row>` +
			`<row r="2"><c r="A2" t="inlineStr"><is><t>área renovada</t></is></c><c r="B2"><v>79.15</v></c></row>` +
			`</sheetData></worksheet>`,
	}
	// Pad to exactly 777 entries with the kind of parts Excel adds.
	for i := len(files); i < 777; i++ {
		files[fmt.Sprintf("xl/drawings/drawing%d.xml", i)] = "<x/>"
	}
	doc := mustExtract(t, "SEGUIMIENTO INDICADORES 2026- DICIEMBRE 14.xlsx", zipFixture(t, files))
	if doc.Info.ZipEntries != 777 {
		t.Fatalf("entradas ZIP = %d, esperaba 777", doc.Info.ZipEntries)
	}
	if len(doc.Sheets) != 1 || doc.Info.Rows != 2 {
		t.Fatalf("hoja inesperada: %+v", doc.Info)
	}
	found := false
	for _, st := range doc.Info.Sheets[0].Numeric {
		if st.Header == "valor" && st.Sum == 79.15 {
			found = true
		}
	}
	if !found {
		t.Fatalf("total valor ausente: %+v", doc.Info.Sheets[0].Numeric)
	}
	if DefaultLimits().MaxZipEntries < 4096 {
		t.Fatalf("límite de entradas volvió a ser artificial: %d", DefaultLimits().MaxZipEntries)
	}
}

// Zip bombs stay rejected: ratio guard and total decompressed
// budget, even though entry/row caps went away.
func TestZipBombStillRejected(t *testing.T) {
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	w, _ := zw.Create("xl/workbook.xml")
	w.Write([]byte(`<workbook><sheets><sheet name="S" sheetId="1"/></sheets></workbook>`))
	w, _ = zw.Create("xl/worksheets/sheet1.xml")
	// 64 MiB of zeros: ~1000:1, classic bomb shape.
	w.Write(bytes.Repeat([]byte{0}, 64<<20))
	zw.Close()
	if _, err := ExtractBytes("bomba.xlsx", buf.Bytes()); !errors.Is(err, ErrTooLarge) {
		t.Fatalf("zip bomb por ratio debió rechazarse, err=%v", err)
	}
	// Total decompressed budget with a small explicit limit.
	r := NewReader(Limits{MaxUncompressedBytes: 1024, MaxCompressionRatio: 100000})
	data := zipFixture(t, map[string]string{
		"xl/workbook.xml":          `<workbook><sheets><sheet name="S" sheetId="1"/></sheets></workbook>`,
		"xl/worksheets/sheet1.xml": `<worksheet><sheetData>` + strings.Repeat(`<row><c><v>123456789</v></c></row>`, 500) + `</sheetData></worksheet>`,
	})
	if _, err := r.ExtractBytes("grande.xlsx", data); !errors.Is(err, ErrTooLarge) {
		t.Fatalf("presupuesto descomprimido debió rechazarse, err=%v", err)
	}
}

// 500000-row CSV in streaming: exact aggregates over every row,
// bounded sample kept, search hits beyond the sample.
func TestCSV500kRowsStreaming(t *testing.T) {
	var b strings.Builder
	b.WriteString("finca;kilos\n")
	for i := 1; i <= 500000; i++ {
		name := "lote"
		if i == 499999 {
			name = "agujaespecial"
		}
		fmt.Fprintf(&b, "%s;%d\n", name, 2)
	}
	start := time.Now()
	doc, err := NewReader(Limits{SearchQuery: "agujaespecial"}).ExtractBytes("cosecha.csv", []byte(b.String()))
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("500k CSV en %s", time.Since(start))
	if doc.Info.Rows != 500001 {
		t.Fatalf("filas leídas = %d, esperaba 500001", doc.Info.Rows)
	}
	if doc.Info.RowsKept > DefaultLimits().MaxRows {
		t.Fatalf("muestra en RAM sin cota: %d", doc.Info.RowsKept)
	}
	found := false
	for _, st := range doc.Info.Sheets[0].Numeric {
		if st.Header == "kilos" && st.Count == 500000 && st.Sum == 1000000 && st.Average == 2 {
			found = true
		}
	}
	if !found {
		t.Fatalf("agregado 500k mal: %+v", doc.Info.Sheets[0].Numeric)
	}
	if len(doc.Hits) != 1 || doc.Hits[0].Row != 500000 {
		t.Fatalf("búsqueda streaming fuera de la muestra falló: %+v", doc.Hits)
	}
	if doc.Info.DataRows != 500000 {
		t.Fatalf("filas de datos = %d, esperaba 500000 sin contar encabezado", doc.Info.DataRows)
	}
	if !strings.Contains(doc.Ficha(), "500.000 filas de datos (sin contar encabezado; 500.001 filas leídas") {
		t.Fatalf("ficha no declara datos vs leído:\n%s", doc.Ficha())
	}
}

// 500000-row XLSX in streaming (sheet XML ~30 MB decompressed).
func TestXLSX500kRowsStreaming(t *testing.T) {
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	w, _ := zw.Create("xl/workbook.xml")
	w.Write([]byte(`<workbook xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main" xmlns:r="http://schemas.openxmlformats.org/officeDocument/2006/relationships"><sheets><sheet name="Datos" sheetId="1" r:id="rId1"/></sheets></workbook>`))
	w, _ = zw.Create("xl/_rels/workbook.xml.rels")
	w.Write([]byte(`<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships"><Relationship Id="rId1" Target="worksheets/sheet1.xml"/></Relationships>`))
	w, _ = zw.Create("xl/worksheets/sheet1.xml")
	w.Write([]byte(`<worksheet xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main"><sheetData>`))
	w.Write([]byte(`<row r="1"><c r="A1" t="inlineStr"><is><t>kilos</t></is></c></row>`))
	// Varied values like a field file (also keeps the compression
	// ratio in the realistic band, not the zeros-bomb band).
	var wantSum float64
	for i := 0; i < 500000; i++ {
		v := i%97 + 3
		wantSum += float64(v)
		fmt.Fprintf(w, `<row r="%d"><c><v>%d</v></c></row>`, i+2, v)
	}
	w.Write([]byte(`</sheetData></worksheet>`))
	zw.Close()
	start := time.Now()
	doc, err := ExtractBytes("quinientas-mil.xlsx", buf.Bytes())
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("500k XLSX (%d bytes zip) en %s", buf.Len(), time.Since(start))
	if doc.Info.Rows != 500001 {
		t.Fatalf("filas leídas = %d, esperaba 500001", doc.Info.Rows)
	}
	found := false
	for _, st := range doc.Info.Sheets[0].Numeric {
		if st.Header == "kilos" && st.Count == 500000 && st.Sum == wantSum {
			found = true
		}
	}
	if !found {
		t.Fatalf("agregado xlsx 500k mal: %+v", doc.Info.Sheets[0].Numeric)
	}
}

// Owner-configurable limits by environment.
func TestOfficeLimitsFromEnv(t *testing.T) {
	t.Setenv("CHASE_OFFICE_ZIP_ENTRIES", "20000")
	t.Setenv("CHASE_OFFICE_MAX_FILE_MB", "1024")
	t.Setenv("CHASE_OFFICE_TIMEOUT_SECONDS", "60")
	l := DefaultLimits()
	if l.MaxZipEntries != 20000 || l.MaxFileBytes != 1024<<20 || l.MaxDuration != time.Minute {
		t.Fatalf("límites por entorno no aplicados: %+v", l)
	}
}

// Time bound returns a partial result with a note, never an error
// that hands the task back.
func TestTimeoutReturnsPartial(t *testing.T) {
	var b strings.Builder
	b.WriteString("n\n")
	for i := 0; i < 200000; i++ {
		b.WriteString("123456789\n")
	}
	doc, err := NewReader(Limits{MaxDuration: time.Nanosecond}).ExtractBytes("lento.csv", []byte(b.String()))
	if err != nil {
		t.Fatalf("timeout no debe ser error: %v", err)
	}
	if doc.Info.Rows >= 200001 || !strings.Contains(doc.Ficha(), "tiempo de lectura") {
		t.Fatalf("parcial por tiempo mal declarado: filas=%d\n%s", doc.Info.Rows, doc.Ficha())
	}
}
