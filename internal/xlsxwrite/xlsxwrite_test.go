package xlsxwrite

import (
	"archive/zip"
	"bytes"
	"io"
	"strings"
	"testing"

	"github.com/iglm/chase/internal/office"
)

func TestLibroRealConFormulasYHojas(t *testing.T) {
	wb := Workbook{Title: "Fertilizantes", Sheets: []Sheet{
		{Name: "Precios", Header: true, Rows: [][]Cell{
			{T("Producto"), T("Precio mínimo COP"), T("Precio máximo COP"), T("Promedio COP")},
			{T("Urea 46-0-0"), N(2100000), N(2700000), F("AVERAGE(B2:C2)")},
			{T("DAP 18-46-0"), N(2800000), N(3500000), F("=AVERAGE(B3:C3)")},
			{T("KCl 0-0-60"), N(2000000), N(2600000), F("AVERAGE(B4:C4)")},
			{T("Promedio general"), F("AVERAGE(B2:B4)"), F("AVERAGE(C2:C4)"), F("AVERAGE(D2:D4)")},
		}},
		{Name: "Notas", Rows: [][]Cell{{T("Rangos referenciales; verificar antes de comprar.")}}},
	}}
	data, err := wb.Bytes()
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.HasPrefix(data, []byte("PK")) {
		t.Fatal("no es un zip/xlsx")
	}
	doc, err := office.ExtractBytes("fertilizantes.xlsx", data)
	if err != nil {
		t.Fatal(err)
	}
	if len(doc.Sheets) != 2 {
		t.Fatalf("hojas=%d %+v", len(doc.Sheets), doc.Sheets)
	}
	joined := ""
	for _, sh := range doc.Sheets {
		for _, row := range sh.Rows {
			joined += strings.Join(row, "|") + "\n"
		}
	}
	// Las fórmulas AVERAGE llevan valor cacheado <v>: el lector
	// muestra 2400000 (promedio de Urea), no la fórmula cruda.
	for _, want := range []string{"Urea 46-0-0", "2100000", "2400000", "Rangos referenciales"} {
		if !strings.Contains(joined, want) {
			t.Fatalf("falta %q en:\n%s", want, joined)
		}
	}
}

func TestSinHojasFalla(t *testing.T) {
	if _, err := (Workbook{}).Bytes(); err == nil {
		t.Fatal("libro sin hojas debe fallar")
	}
}

func readZipEntry(t *testing.T, data []byte, name string) string {
	t.Helper()
	zr, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range zr.File {
		if f.Name == name {
			rc, err := f.Open()
			if err != nil {
				t.Fatal(err)
			}
			defer rc.Close()
			raw, err := io.ReadAll(rc)
			if err != nil {
				t.Fatal(err)
			}
			return string(raw)
		}
	}
	t.Fatalf("no se encontró %q en el xlsx", name)
	return ""
}

func TestEstiloMonedaYMergeCells(t *testing.T) {
	precio := 1250000.0
	cantidad := 3.0
	wb := Workbook{Sheets: []Sheet{
		{
			Name:       "Resumen",
			Header:     true,
			MergeCells: []string{"A1:C1", " ", "A4:B4"},
			Rows: [][]Cell{
				{T("Resumen de costos")},
				{T("Producto"), T("Cantidad"), T("Precio COP")},
				{T("Urea"), N(cantidad), Cell{Number: &precio, Currency: true}},
				{T("Total"), T(""), Cell{Formula: "B3*C3", Currency: true}},
			},
		},
		{
			Name: "Simple",
			Rows: [][]Cell{{N(42)}},
		},
	}}
	data, err := wb.Bytes()
	if err != nil {
		t.Fatal(err)
	}

	sheet1 := readZipEntry(t, data, "xl/worksheets/sheet1.xml")
	for _, want := range []string{
		`<c r="B3" s="2"><v>3</v></c>`,
		`<c r="C3" s="3"><v>1250000</v></c>`,
		`<c r="C4" s="3"><f>B3*C3</f></c>`,
		`<mergeCells count="2"><mergeCell ref="A1:C1"/><mergeCell ref="A4:B4"/></mergeCells>`,
	} {
		if !strings.Contains(sheet1, want) {
			t.Fatalf("falta %s en sheet1.xml:\n%s", want, sheet1)
		}
	}

	sheet2 := readZipEntry(t, data, "xl/worksheets/sheet2.xml")
	if strings.Contains(sheet2, "<mergeCells") {
		t.Fatalf("sheet2.xml no debería tener <mergeCells>:\n%s", sheet2)
	}
	if !strings.Contains(sheet2, `<c r="A1" s="2"><v>42</v></c>`) {
		t.Fatalf("sheet2.xml debe conservar s=\"2\" para número normal:\n%s", sheet2)
	}
}
