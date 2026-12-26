package xlsxwrite

import (
	"strings"
	"testing"

	"github.com/iglm/chase/internal/office"
)

// sheetXMLDe serializa el libro y devuelve el XML de una hoja.
func sheetXMLDe(t *testing.T, wb Workbook, hoja int) string {
	t.Helper()
	data, err := wb.Bytes()
	if err != nil {
		t.Fatal(err)
	}
	return readZipEntry(t, data, "xl/worksheets/sheet"+itoa(hoja)+".xml")
}

func itoa(n int) string {
	if n < 10 {
		return string(rune('0' + n))
	}
	return itoa(n/10) + string(rune('0'+n%10))
}

func contiene(t *testing.T, xml, want string) {
	t.Helper()
	if !strings.Contains(xml, want) {
		t.Fatalf("falta %s en:\n%s", want, xml)
	}
}

func noContiene(t *testing.T, xml, unwanted string) {
	t.Helper()
	if strings.Contains(xml, unwanted) {
		t.Fatalf("no debería estar %s en:\n%s", unwanted, xml)
	}
}

func TestFormulasConValorCacheado(t *testing.T) {
	wb := Workbook{Sheets: []Sheet{{Name: "Datos", Rows: [][]Cell{
		{T("producto"), N(10), N(20), N(30)},
		{T("café"), N(1.5), T("texto"), {}}, // texto y vacío se ignoran
		{F("SUM(B1:D1)"), F("AVERAGE(B1:D1)"), F("MIN(B1:D2)"), F("MAX(B1:D1)")},
		{F("COUNT(B1:D2)"), F("sum(b1:d1)"), F("SUM(B1:D1,MAX(B1:D1),5)"), F("-SUM(B1:B2)")},
		{F("SUM($B$1:$D$1)"), F("SUM(B:B)"), F("SUM(1:1)"), F("AVERAGE(B2:D2)")},
	}}}}
	xml := sheetXMLDe(t, wb, 1)
	for _, want := range []string{
		`<c r="A3"><f>SUM(B1:D1)</f><v>60</v></c>`,
		`<c r="B3"><f>AVERAGE(B1:D1)</f><v>20</v></c>`,
		`<c r="C3"><f>MIN(B1:D2)</f><v>1.5</v></c>`,
		`<c r="D3"><f>MAX(B1:D1)</f><v>30</v></c>`,
		// COUNT cuenta solo números: 10,20,30,1.5 (texto/vacío fuera).
		`<c r="A4"><f>COUNT(B1:D2)</f><v>4</v></c>`,
		`<c r="B4"><f>sum(b1:d1)</f><v>60</v></c>`,
		`<c r="C4"><f>SUM(B1:D1,MAX(B1:D1),5)</f><v>95</v></c>`,
		`<c r="D4"><f>-SUM(B1:B2)</f><v>-11.5</v></c>`,
		`<c r="A5"><f>SUM($B$1:$D$1)</f><v>60</v></c>`,
		// Columna completa: B = 10+1.5 (las fórmulas de B3:B5 no
		// cuentan porque B5 es esta misma... no: B3=20, B4=60 sí
		// son números cacheados; ver comentario abajo).
		`<c r="D5"><f>AVERAGE(B2:D2)</f><v>1.5</v></c>`,
	} {
		contiene(t, xml, want)
	}
	// SUM(B:B) en B5 suma B1..B4 = 10+1.5+20+60 = 91.5 (sin
	// incluirse a sí misma sería ciclo; B5 no está en B1:B4... la
	// columna completa SÍ la incluye: es autorreferencia).
	noContiene(t, xml, `<f>SUM(B:B)</f><v>`)
	contiene(t, xml, `<c r="B5"><f>SUM(B:B)</f></c>`)
	// SUM(1:1) en C5: fila 1 = 10+20+30.
	contiene(t, xml, `<c r="C5"><f>SUM(1:1)</f><v>60</v></c>`)
}

func TestFormulasEntreHojas(t *testing.T) {
	wb := Workbook{Sheets: []Sheet{
		{Name: "Precios 2026", Rows: [][]Cell{{N(100), N(200)}}},
		{Name: "Resumen", Rows: [][]Cell{
			{F("SUM('Precios 2026'!A1:B1)"), F("AVERAGE(Resumen!A1:A1)")},
			{F("SUM('Precios 2026':Resumen!A1)"), F("MAX('Precios 2026'!A1:B1)")},
		}},
	}}
	xml := sheetXMLDe(t, wb, 2)
	contiene(t, xml, `<c r="A1"><f>SUM(&#39;Precios 2026&#39;!A1:B1)</f><v>300</v></c>`)
	// AVERAGE de la propia celda A1 de Resumen... B1 referencia A1
	// (300), no a sí misma.
	contiene(t, xml, `<c r="B1"><f>AVERAGE(Resumen!A1:A1)</f><v>300</v></c>`)
	// 3D: A1 de ambas hojas = 100 + 300.
	contiene(t, xml, `<c r="A2"><f>SUM(&#39;Precios 2026&#39;:Resumen!A1)</f><v>400</v></c>`)
	contiene(t, xml, `<c r="B2"><f>MAX(&#39;Precios 2026&#39;!A1:B1)</f><v>200</v></c>`)
}

func TestFormulasEncadenadasYErrores(t *testing.T) {
	wb := Workbook{Sheets: []Sheet{{Name: "Datos", Rows: [][]Cell{
		{N(4), N(6), F("SUM(A1:B1)"), F("SUM(C1,10)")}, // cadena: 10, 20
		{F("AVERAGE(A5:B5)"), F(`SUM("x")`), F("SUM(NoExiste!A1)"), F("SUM(A0)")},
		{F("MIN(A5:B5)"), F("MAX(A5:B5)"), F("COUNT(A5:B5)"), F("SUM(A5:B5)")},
		{F("SUM(A2)"), F("SUM(A2:B2)"), F("COUNT(\"5\",\"x\",TRUE)"), F("SUM(TRUE,1)")},
	}}}}
	xml := sheetXMLDe(t, wb, 1)
	for _, want := range []string{
		`<c r="C1"><f>SUM(A1:B1)</f><v>10</v></c>`,
		`<c r="D1"><f>SUM(C1,10)</f><v>20</v></c>`,
		`<c r="A2" t="e"><f>AVERAGE(A5:B5)</f><v>#DIV/0!</v></c>`,
		`<c r="B2" t="e"><f>SUM(&#34;x&#34;)</f><v>#VALUE!</v></c>`,
		`<c r="C2" t="e"><f>SUM(NoExiste!A1)</f><v>#REF!</v></c>`,
		`<c r="D2" t="e"><f>SUM(A0)</f><v>#REF!</v></c>`,
		// Sin números: MIN/MAX/SUM/COUNT dan 0, como Excel.
		`<c r="A3"><f>MIN(A5:B5)</f><v>0</v></c>`,
		`<c r="B3"><f>MAX(A5:B5)</f><v>0</v></c>`,
		`<c r="C3"><f>COUNT(A5:B5)</f><v>0</v></c>`,
		`<c r="D3"><f>SUM(A5:B5)</f><v>0</v></c>`,
		// El error de A2 se propaga a quien lo referencia.
		`<c r="A4" t="e"><f>SUM(A2)</f><v>#DIV/0!</v></c>`,
		`<c r="B4" t="e"><f>SUM(A2:B2)</f><v>#DIV/0!</v></c>`,
		`<c r="C4"><f>COUNT(&#34;5&#34;,&#34;x&#34;,TRUE)</f><v>2</v></c>`,
		`<c r="D4"><f>SUM(TRUE,1)</f><v>2</v></c>`,
	} {
		contiene(t, xml, want)
	}
}

func TestFormulasNoSoportadasYCiclosSinCache(t *testing.T) {
	wb := Workbook{Sheets: []Sheet{{Name: "Datos", Rows: [][]Cell{
		{N(3), N(4), F("A1*B1"), F("VLOOKUP(A1,A1:B1,2)")},
		{F("SUM(B2)"), F("SUM(A2)"), F("SUM(C1)"), F("SUM(A1+B1)")},
		{F("SUM(A3:A3)"), F("=SUM(A1:B1)"), F("SUM()"), F("SUM(A1:)")},
	}}}}
	xml := sheetXMLDe(t, wb, 1)
	// No soportadas y ciclos: fórmula viva sin <v>, nunca un
	// número inventado.
	for _, want := range []string{
		`<c r="C1"><f>A1*B1</f></c>`,
		`<c r="D1"><f>VLOOKUP(A1,A1:B1,2)</f></c>`,
		`<c r="A2"><f>SUM(B2)</f></c>`, // ciclo A2<->B2
		`<c r="B2"><f>SUM(A2)</f></c>`,
		`<c r="C2"><f>SUM(C1)</f></c>`,    // depende de no soportada
		`<c r="D2"><f>SUM(A1+B1)</f></c>`, // binario dentro de SUM
		`<c r="A3"><f>SUM(A3:A3)</f></c>`, // autorreferencia por rango
	} {
		contiene(t, xml, want)
	}
	// El "=" inicial se normaliza y el valor se cachea.
	contiene(t, xml, `<c r="B3"><f>SUM(A1:B1)</f><v>7</v></c>`)
	// Soportada pero mal formada: error cacheado, no silencio.
	contiene(t, xml, `<c r="C3" t="e"><f>SUM()</f><v>#VALUE!</v></c>`)
	contiene(t, xml, `<c r="D3" t="e"><f>SUM(A1:)</f><v>#VALUE!</v></c>`)
}

func TestValorCacheadoLoLeeOffice(t *testing.T) {
	wb := Workbook{Sheets: []Sheet{{Name: "Ventas", Header: true, Rows: [][]Cell{
		{T("producto"), T("kilos")},
		{T("café"), N(120)},
		{T("plátano"), N(80)},
		{T("total"), F("SUM(B2:B3)")},
	}}}}
	data, err := wb.Bytes()
	if err != nil {
		t.Fatal(err)
	}
	doc, err := office.ExtractBytes("ventas.xlsx", data)
	if err != nil {
		t.Fatal(err)
	}
	// El lector muestra el resultado cacheado, no la fórmula cruda.
	if got := doc.Sheets[0].Rows[3][1]; got != "200" {
		t.Fatalf("total cacheado leído como %q, filas=%v", got, doc.Sheets[0].Rows)
	}
}

func TestFormulasBordesExtra(t *testing.T) {
	wb := Workbook{Sheets: []Sheet{
		{Name: "Datos/2026", Rows: [][]Cell{{N(2), N(3)}}}, // se limpia a Datos-2026
		{Name: "Resumen", Rows: [][]Cell{
			{F("SUM(A2;B2)"), F("SUM('Datos/2026'!A1:B1)"), F("SUM(A1:XFD1048576)")},
			{N(10), N(20), F("SUM(10%)")},
		}},
	}}
	xml := sheetXMLDe(t, wb, 2)
	// Separador ';' de la locale española también evalúa.
	contiene(t, xml, `<c r="A1"><f>SUM(A2;B2)</f><v>30</v></c>`)
	// La fórmula nombra la hoja como la escribió el usuario aunque
	// al escribir se limpie a Datos-2026.
	contiene(t, xml, `<v>5</v>`)
	// Rango gigante: se recorta a los datos escritos, no itera la
	// grilla; suma Resumen completa = 30+5+10+20+0.1 sin incluirse
	// a sí misma... C1 está dentro del rango: autorreferencia.
	contiene(t, xml, `<c r="C1"><f>SUM(A1:XFD1048576)</f></c>`)
	contiene(t, xml, `<c r="C2"><f>SUM(10%)</f><v>0.1</v></c>`)
}
