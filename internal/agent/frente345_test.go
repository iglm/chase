package agent

import (
	"archive/zip"
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Frente 3: planificador compuesto de café con las cifras ancla
// 12500 / 300 / 652,17 / 14 / 2520000.
func TestCoffeePlannerComposite(t *testing.T) {
	msg := "Planifica la fertilización del café: tengo 2,5 hectáreas con 5000 plantas por hectárea, " +
		"quiero aplicar 24 g de nitrógeno por planta usando urea al 46%, en sacos de 50 kg, " +
		"cada saco cuesta 180000 pesos. ¿Cuántas plantas, cuánto nitrógeno, cuánta urea, cuántos sacos y cuánto cuesta?"
	rep, ok := coffeePlannerAnswer(msg)
	if !ok {
		t.Fatal("el planificador no reclamó el mensaje")
	}
	for _, want := range []string{"12500 plantas", "300 kg de N", "652,17 kg de urea", "14 sacos", "2520000 pesos", "0 tokens"} {
		if !strings.Contains(rep.Text, want) {
			t.Errorf("falta %q en:\n%s", want, rep.Text)
		}
	}
	// Verificación bloqueante: un plan adulterado no verifica.
	p := coffeePlan{areaHa: 2.5, density: 5000, plants: 12500, doseGPerPlant: 24,
		nitrogenKg: 300, ureaPct: 46, ureaKg: 300.0 / 0.46, sackKg: 50,
		exactSacks: 300.0 / 0.46 / 50, sacks: 14, pricePerSack: 180000, cost: 2520000}
	if !verifyCoffeePlan(p) {
		t.Fatal("el plan correcto debió verificar")
	}
	p.cost = 999999
	if verifyCoffeePlan(p) {
		t.Fatal("costo adulterado debió bloquearse")
	}
	p.cost = 2520000
	p.ureaKg = 500
	if verifyCoffeePlan(p) {
		t.Fatal("urea adulterada debió bloquearse")
	}
}

// Frente 3: dosis en arrobas, 1250 × 80 g.
func TestDoseArrobas(t *testing.T) {
	for _, msg := range []string{
		"Si aplico 80 g por planta a 1250 plantas, ¿cuánto es en kg y en arrobas?",
		"1250 plantas a 80 gramos por planta, ¿cuántas arrobas son?",
	} {
		rep, ok := doseArrobasAnswer(msg)
		if !ok {
			t.Fatalf("no reclamó %q", msg)
		}
		for _, want := range []string{"100 kg", "8 arrobas"} {
			if !strings.Contains(rep.Text, want) {
				t.Errorf("%q: falta %q en %s", msg, want, rep.Text)
			}
		}
	}
}

// Frente 3: 17×24+5 en lenguaje natural.
func TestNaturalArith1724(t *testing.T) {
	for _, msg := range []string{
		"Tengo 17 cajas de 24 botellas y 5 sueltas, ¿cuántas botellas hay en total?",
		"diecisiete por veinticuatro más cinco, ¿cuánto es?",
		"17 por 24 más 5",
	} {
		rep, ok := naturalArithAnswer(msg)
		if !ok {
			t.Fatalf("no reclamó %q", msg)
		}
		if !strings.Contains(rep.Text, "413") {
			t.Errorf("%q: sin 413 en %s", msg, rep.Text)
		}
	}
}

// Frente 4+5 por ruta: Excel totales/líder y GPX/KML a 0 tokens.
func TestSpreadsheetGeoAnswerByPath(t *testing.T) {
	dir := t.TempDir()
	// XLSX mínimo: producto/kilos, café lidera 150 vs cacao 80.
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	files := map[string]string{
		"xl/workbook.xml":            `<?xml version="1.0"?><workbook xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main" xmlns:r="http://schemas.openxmlformats.org/officeDocument/2006/relationships"><sheets><sheet name="Ventas" sheetId="1" r:id="rId1"/></sheets></workbook>`,
		"xl/_rels/workbook.xml.rels": `<?xml version="1.0"?><Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships"><Relationship Id="rId1" Target="worksheets/sheet1.xml"/></Relationships>`,
		"xl/sharedStrings.xml":       `<?xml version="1.0"?><sst xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main"><si><t>producto</t></si><si><t>kilos</t></si><si><t>café</t></si><si><t>cacao</t></si></sst>`,
		"xl/worksheets/sheet1.xml": `<?xml version="1.0"?><worksheet xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main"><sheetData>` +
			`<row r="1"><c r="A1" t="s"><v>0</v></c><c r="B1" t="s"><v>1</v></c></row>` +
			`<row r="2"><c r="A2" t="s"><v>2</v></c><c r="B2"><v>120</v></c></row>` +
			`<row r="3"><c r="A3" t="s"><v>3</v></c><c r="B3"><v>80</v></c></row>` +
			`<row r="4"><c r="A4" t="s"><v>2</v></c><c r="B4"><v>30</v></c></row>` +
			`</sheetData></worksheet>`,
	}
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
	xlsx := filepath.Join(dir, "ventas.xlsx")
	if err := os.WriteFile(xlsx, buf.Bytes(), 0o600); err != nil {
		t.Fatal(err)
	}
	rep, ok := spreadsheetGeoAnswer("Del Excel " + xlsx + " dime los totales y el líder por producto")
	if !ok {
		t.Fatal("Excel no reclamado")
	}
	for _, want := range []string{"total 230", "Líder en kilos por producto: café con 150", "0 tokens", "streaming"} {
		if !strings.Contains(rep.Text, want) {
			t.Errorf("falta %q en:\n%s", want, rep.Text)
		}
	}

	gpx := filepath.Join(dir, "ruta.gpx")
	if err := os.WriteFile(gpx, []byte(`<gpx><trk><trkseg>`+
		`<trkpt lat="0" lon="0"><ele>100</ele></trkpt>`+
		`<trkpt lat="0" lon="0.01"><ele>150</ele></trkpt>`+
		`</trkseg></trk></gpx>`), 0o600); err != nil {
		t.Fatal(err)
	}
	rep, ok = spreadsheetGeoAnswer("¿Qué distancia y desnivel tiene " + gpx + "?")
	if !ok || !strings.Contains(rep.Text, "haversine") || !strings.Contains(rep.Text, "+50") {
		t.Fatalf("GPX: ok=%v texto=%s", ok, rep.Text)
	}

	kml := filepath.Join(dir, "lote.kml")
	if err := os.WriteFile(kml, []byte(`<kml><Document><Placemark><Polygon><outerBoundaryIs><LinearRing>`+
		`<coordinates>0,0 0.01,0 0.01,0.01 0,0.01 0,0</coordinates>`+
		`</LinearRing></outerBoundaryIs></Polygon></Placemark></Document></kml>`), 0o600); err != nil {
		t.Fatal(err)
	}
	rep, ok = spreadsheetGeoAnswer("¿Cuántas hectáreas tiene el lote de " + kml + "?")
	if !ok || !strings.Contains(rep.Text, "123,6") || !strings.Contains(rep.Text, "ha") {
		t.Fatalf("KML: ok=%v texto=%s", ok, rep.Text)
	}
}

// Verificación bloqueante de cifras: la cifra inventada no sale,
// ni siquiera citada en el aviso; la derivada correcta sí pasa.
func TestVerifyBlockingFigures(t *testing.T) {
	res := Verify("Son 987 kilos por hectárea.", VerifyEvidence{Text: "dato sin cifras"})
	if res.OK || !res.Blocked {
		t.Fatalf("debió bloquear: %+v", res)
	}
	if strings.Contains(res.Marked, "987") {
		t.Fatalf("la cifra bloqueada se filtró: %q", res.Marked)
	}
	if !strings.Contains(res.Marked, "bloqueante") {
		t.Fatalf("aviso sin bloqueante: %q", res.Marked)
	}
	// Derivada de la evidencia: 14 × 180000 = 2520000 pasa.
	res = Verify("El costo es 2520000 pesos.", VerifyEvidence{Text: "14 sacos a 180000 pesos por saco"})
	if !res.OK || res.Blocked {
		t.Fatalf("cifra derivada bloqueada: %+v", res)
	}
}
