package xlsxwrite

import (
	"bytes"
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
	for _, want := range []string{"Urea 46-0-0", "2100000", "AVERAGE(B2:C2)", "Rangos referenciales"} {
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
