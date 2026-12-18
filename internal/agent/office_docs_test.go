package agent

import (
	"archive/zip"
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/iglm/chase/internal/budget"
	"github.com/iglm/chase/internal/session"
)

func officeTestAgent(t *testing.T) *Agent {
	t.Helper()
	return &Agent{Sessions: session.New(""), Limits: budget.Default(),
		Ledger: budget.NewLedger(filepath.Join(t.TempDir(), "l.jsonl"))}
}

func writeZipFile(t *testing.T, path string, files map[string]string) {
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
	if err := os.WriteFile(path, buf.Bytes(), 0o600); err != nil {
		t.Fatal(err)
	}
}

const ventasOfficeCSV = "Lote,Kilos,Precio,Total\n" +
	"Norte,2.100,9.500,999\n" +
	"Norte,100,1000,100000\n" +
	"Sur,50,2000,100000\n" +
	"Sur,12 kg,2000,24000\n" +
	"TOTAL,2250,,123456\n"

func TestHeavyCSVFiltroLoteProductoCacheadoYSucias(t *testing.T) {
	p := filepath.Join(t.TempDir(), "ventas.csv")
	if err := os.WriteFile(p, []byte(ventasOfficeCSV), 0o600); err != nil {
		t.Fatal(err)
	}
	ev, err := csvEvidence(p, "¿Cuánto suma kilos por precio del lote Norte?")
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"Norte", "20.050.000", "4 filas de datos (sin contar encabezado)", "cacheado", "excluido", "discrepancia", "B5", "12 kg"} {
		if !strings.Contains(ev, want) {
			t.Errorf("evidencia sin %q:\n%s", want, ev)
		}
	}
	// La fila TOTAL cacheada no duplica los kilos: 2250, no 4500.
	if strings.Contains(ev, "suma Kilos=4.500") || strings.Contains(ev, "Kilos: suma 4.500") {
		t.Errorf("total cacheado contado dos veces:\n%s", ev)
	}
}

func TestHeavyXLSXRespondePreguntaNoSoloFicha(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "ventas.xlsx")
	writeZipFile(t, p, map[string]string{
		"xl/workbook.xml":            `<?xml version="1.0"?><workbook xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main" xmlns:r="http://schemas.openxmlformats.org/officeDocument/2006/relationships"><sheets><sheet name="Ventas" sheetId="1" r:id="rId1"/></sheets></workbook>`,
		"xl/_rels/workbook.xml.rels": `<?xml version="1.0"?><Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships"><Relationship Id="rId1" Target="worksheets/sheet1.xml"/></Relationships>`,
		"xl/sharedStrings.xml":       `<?xml version="1.0"?><sst xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main"><si><t>Lote</t></si><si><t>Kilos</t></si><si><t>Precio</t></si><si><t>Total</t></si><si><t>Norte</t></si><si><t>Sur</t></si></sst>`,
		"xl/worksheets/sheet1.xml": `<?xml version="1.0"?><worksheet xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main"><sheetData>` +
			`<row r="1"><c r="A1" t="s"><v>0</v></c><c r="B1" t="s"><v>1</v></c><c r="C1" t="s"><v>2</v></c><c r="D1" t="s"><v>3</v></c></row>` +
			`<row r="2"><c r="A2" t="s"><v>4</v></c><c r="B2"><v>2100</v></c><c r="C2"><v>9500</v></c><c r="D2"><f>B2*C2</f><v>999</v></c></row>` +
			`<row r="3"><c r="A3" t="s"><v>5</v></c><c r="B3"><v>50</v></c><c r="C3"><v>2000</v></c><c r="D3"><f>B3*C3</f><v>100000</v></c></row>` +
			`</sheetData></worksheet>`,
	})
	a := officeTestAgent(t)
	rep, ok := a.heavyDataAnswer("Del archivo "+p+" ¿cuánto suma kilos por precio del lote Norte?", false)
	if !ok {
		t.Fatal("xlsx con pregunta no entró a la ruta office/heavy")
	}
	for _, want := range []string{"Norte", "19.950.000", "cacheado", "discrepancia"} {
		if !strings.Contains(rep.Text, want) {
			t.Errorf("respuesta xlsx sin %q:\n%s", want, rep.Text)
		}
	}
}

// La ruta spreadsheetGeo (frente345, anterior en el enrutador)
// también responde con lo recalculado: producto por Lote en las
// notas, cacheado excluido con discrepancia y sucia nombrada.
func TestSpreadsheetGeoSuperficieRecalculada(t *testing.T) {
	p := filepath.Join(t.TempDir(), "ventas.csv")
	if err := os.WriteFile(p, []byte(ventasOfficeCSV), 0o600); err != nil {
		t.Fatal(err)
	}
	rep, ok := spreadsheetGeoAnswer("¿Cuánto suma kilos por precio del lote Norte en " + p + "?")
	if !ok {
		t.Fatal("spreadsheetGeo no respondió")
	}
	for _, want := range []string{"Norte", "20.050.000", "recalculado", "discrepancia", "B5", "12 kg"} {
		if !strings.Contains(rep.Text, want) {
			t.Errorf("superficie spreadsheetGeo sin %q:\n%s", want, rep.Text)
		}
	}
}

func TestDailyDOCXTecleadoConEspaciosYAcentos(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "informe café final.docx")
	writeZipFile(t, p, map[string]string{
		"word/document.xml": `<?xml version="1.0"?><w:document xmlns:w="http://schemas.openxmlformats.org/wordprocessingml/2006/main"><w:body>` +
			`<w:p><w:r><w:t>La cosecha del lote Norte fue de 42 cargas.</w:t></w:r></w:p>` +
			`<w:p><w:r><w:t>La clave del beneficio es ZAFIRO-5741.</w:t></w:r></w:p>` +
			`</w:body></w:document>`,
	})
	a := officeTestAgent(t)
	rep, ok := a.dailyAnswer("lee "+p+" y dime cuál es la clave del beneficio", nil)
	if !ok {
		t.Fatal("docx tecleado no leído")
	}
	if !strings.Contains(rep.Text, "ZAFIRO-5741") {
		t.Fatalf("docx leído pero pregunta no respondida:\n%s", rep.Text)
	}
	sess := a.Sessions.Get("cli")
	if sess == nil || sess.LastArtifacts.DocumentText == "" {
		t.Fatal("docx tecleado no quedó en el hilo para seguimientos")
	}
}

func TestBuscaEnEsePDFNoWebYResumenOrdenPagina(t *testing.T) {
	a := officeTestAgent(t)
	text := "[página 1] Apertura del informe: el lote Norte abre la cosecha.\n" +
		"[página 2] Desarrollo: la clave del beneficio es ZAFIRO-5741 y sube el rendimiento.\n" +
		"[página 3] Cierre del informe: se recomienda renovar el lote Sur.\n"
	a.Sessions.SetDocument("s1", "informe.pdf", text)
	sess := a.Sessions.Get("s1")

	rep, ok := a.documentAnswer("busca la clave del beneficio en ese pdf, no en la web", false, sess)
	if !ok {
		t.Fatal("«busca en ese pdf» se fue a web en vez de buscar en el pdf")
	}
	if !strings.Contains(rep.Text, "ZAFIRO-5741") {
		t.Fatalf("búsqueda en el pdf sin el dato:\n%s", rep.Text)
	}
	if _, ok := a.documentAnswer("busca en la web el precio del café hoy", false, sess); ok {
		t.Fatal("búsqueda web explícita secuestrada por el documento")
	}

	rep, ok = a.documentAnswer("resume ese pdf en orden de página", false, sess)
	if !ok {
		t.Fatal("resumen del pdf no resolvió")
	}
	i1 := strings.Index(rep.Text, "Apertura")
	i2 := strings.Index(rep.Text, "Desarrollo")
	i3 := strings.Index(rep.Text, "Cierre")
	if i1 < 0 || i2 < 0 || i3 < 0 || !(i1 < i2 && i2 < i3) {
		t.Fatalf("resumen fuera de orden de página o incompleto:\n%s", rep.Text)
	}
}

func TestHerramientaNombradaNoSecuestradaPorOffice(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "ventas.csv")
	if err := os.WriteFile(p, []byte(ventasOfficeCSV), 0o600); err != nil {
		t.Fatal(err)
	}
	a := officeTestAgent(t)
	a.Sessions.SetDocument("s1", "informe.pdf", "La calculadora del lote suma 42.")
	sess := a.Sessions.Get("s1")
	if _, ok := a.heavyDataAnswer("usa la calculadora para sumar 2100 por 9500, el archivo es "+p, false); ok {
		t.Fatal("herramienta nombrada (calculadora) secuestrada por heavy/office")
	}
	if _, ok := a.documentAnswer("usa la calculadora para sumar 2 más 2 según este documento", false, sess); ok {
		t.Fatal("herramienta nombrada secuestrada por el documento")
	}
	if _, ok := a.dailyAnswer("usa el conversor para pasar 2 cargas a kilos, archivo "+p, sess); ok {
		t.Fatal("herramienta nombrada secuestrada por daily/office")
	}
}
