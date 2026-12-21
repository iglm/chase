package office

import (
	"bytes"
	"os"
	"strings"
	"testing"
	"time"
)

func TestLeerExcelOraculo(t *testing.T) {
	datos, err := os.ReadFile("../testdata/oraculo.xlsx")
	if err != nil {
		t.Fatal(err)
	}
	libro, err := LeerExcel(datos)
	if err != nil {
		t.Fatal(err)
	}
	if len(libro.Hojas) != 2 || libro.Hojas[0].Nombre != "Costos" || libro.Hojas[1].Nombre != "Notas" {
		t.Fatalf("hojas %+v", libro.Hojas)
	}
	costos := libro.Hojas[0].Filas
	if len(costos) != 3 {
		t.Fatalf("filas Costos = %d, esperaba 3", len(costos))
	}
	if costos[0][0] != "Insumo" || costos[1][0] != "Urea" {
		t.Errorf("textos: %v / %v", costos[0][0], costos[1][0])
	}
	if costos[1][1] != 25.0 || costos[2][2] != 2100.0 {
		t.Errorf("números: %v / %v", costos[1][1], costos[2][2])
	}
	fecha, ok := costos[1][3].(time.Time)
	if !ok || fecha.Year() != 2026 || fecha.Month() != 12 || fecha.Day() != 20 || fecha.Hour() != 10 {
		t.Errorf("fecha: %v (%T)", costos[1][3], costos[1][3])
	}
	if costos[1][4] != true || costos[2][4] != false {
		t.Errorf("booleanos: %v / %v", costos[1][4], costos[2][4])
	}
	if libro.Hojas[1].Filas[0][1] != "Río Pijao" {
		t.Errorf("Notas B1: %v", libro.Hojas[1].Filas[0][1])
	}
	formulas, err := FormulasExcel(datos)
	if err != nil {
		t.Fatal(err)
	}
	if formulas["Costos"]["B4"] != "SUM(B2:B3)" {
		t.Errorf("fórmula B4: %q", formulas["Costos"]["B4"])
	}
}

func TestExcelIdaYVuelta(t *testing.T) {
	var buf bytes.Buffer
	err := EscribirExcel(&buf, LibroExcel{Hojas: []HojaExcel{
		{Nombre: "Costos", EncabezadoNegrita: true, CongelarPrimeraFila: true,
			AnchosColumna: []float64{18, 12, 12, 18, 10},
			Filas: [][]any{
				{"Insumo", "Cantidad", "Precio", "Fecha", "Activo"},
				{"Urea", 25, 1800.5, time.Date(2026, 12, 20, 10, 30, 0, 0, time.UTC), true},
				{"KCl", 12.5, 2100, time.Date(2026, 12, 21, 8, 0, 0, 0, time.UTC), false},
				{"Total", Formula("SUM(B2:B3)"), nil, nil, nil},
			}},
		{Nombre: "Notas", Filas: [][]any{{"Lote", "Río Pijao"}, {"Altitud", 1450}}},
	}})
	if err != nil {
		t.Fatal(err)
	}
	libro, err := LeerExcel(buf.Bytes())
	if err != nil {
		t.Fatal(err)
	}
	if len(libro.Hojas) != 2 {
		t.Fatalf("hojas %d", len(libro.Hojas))
	}
	fila := libro.Hojas[0].Filas[1]
	if fila[0] != "Urea" || fila[1] != 25.0 || fila[4] != true {
		t.Errorf("fila leída: %v", fila)
	}
	if _, ok := fila[3].(time.Time); !ok {
		t.Errorf("fecha no tipada: %T", fila[3])
	}
	formulas, _ := FormulasExcel(buf.Bytes())
	if formulas["Costos"]["B4"] != "SUM(B2:B3)" {
		t.Errorf("fórmula ida y vuelta: %q", formulas["Costos"]["B4"])
	}
	if err := EscribirExcel(&bytes.Buffer{}, LibroExcel{Hojas: []HojaExcel{{Nombre: "mal/nombre"}}}); err == nil {
		t.Error("nombre de hoja inválido debió fallar")
	}
}

func TestLeerWordOraculo(t *testing.T) {
	datos, err := os.ReadFile("../testdata/oraculo.docx")
	if err != nil {
		t.Fatal(err)
	}
	doc, err := LeerWord(datos)
	if err != nil {
		t.Fatal(err)
	}
	if len(doc.Elementos) == 0 || doc.Elementos[0].Tipo != "titulo1" ||
		doc.Elementos[0].Texto != "Informe del lote Río Pijao" {
		t.Fatalf("primer elemento %+v", doc.Elementos)
	}
	plano := doc.TextoPlano()
	for _, fragmento := range []string{
		"La fertilización con urea se aplicó el lunes.",
		"Revisar humedad del suelo", "Insumo\tDosis", "Urea\t25 kg/ha",
	} {
		if !strings.Contains(plano, fragmento) {
			t.Errorf("falta %q en:\n%s", fragmento, plano)
		}
	}
	// El run en negrita se conserva.
	negrita := false
	for _, e := range doc.Elementos {
		for _, r := range e.Runs {
			if r.Negrita && r.Texto == "con urea" {
				negrita = true
			}
		}
	}
	if !negrita {
		t.Error("run en negrita no detectado")
	}
}

func TestWordIdaYVuelta(t *testing.T) {
	var buf bytes.Buffer
	err := EscribirWord(&buf, DocumentoWord{
		Titulo: "Informe del lote Río Pijao",
		Elementos: []ElementoWord{
			TituloWord(1, "Informe del lote Río Pijao"),
			{Tipo: "parrafo", Runs: []RunWord{
				{Texto: "La fertilización "},
				{Texto: "con urea", Negrita: true},
				{Texto: " se aplicó el lunes."},
			}},
			VinetaWord("Revisar humedad del suelo"),
			TablaWord([][]string{{"Insumo", "Dosis"}, {"Urea", "25 kg/ha"}}),
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	doc, err := LeerWord(buf.Bytes())
	if err != nil {
		t.Fatal(err)
	}
	if len(doc.Elementos) != 4 {
		t.Fatalf("elementos %d: %+v", len(doc.Elementos), doc.Elementos)
	}
	if doc.Elementos[0].Tipo != "titulo1" || doc.Elementos[2].Tipo != "vineta" ||
		doc.Elementos[3].Tipo != "tabla" || doc.Elementos[3].Filas[1][1] != "25 kg/ha" {
		t.Errorf("elementos: %+v", doc.Elementos)
	}
}

func TestLeerPresentacionOraculo(t *testing.T) {
	datos, err := os.ReadFile("../testdata/oraculo.pptx")
	if err != nil {
		t.Fatal(err)
	}
	pres, err := LeerPresentacion(datos)
	if err != nil {
		t.Fatal(err)
	}
	if len(pres.Diapositivas) != 2 {
		t.Fatalf("diapositivas %d", len(pres.Diapositivas))
	}
	// El orden es el de presentation.xml, no el numérico de archivo.
	if pres.Diapositivas[0].Titulo != "Charla de poda" {
		t.Errorf("primera: %q", pres.Diapositivas[0].Titulo)
	}
	if len(pres.Diapositivas[0].Vinetas) != 3 {
		t.Errorf("viñetas primera: %v", pres.Diapositivas[0].Vinetas)
	}
	if pres.Diapositivas[1].Titulo != "Segunda en orden" {
		t.Errorf("segunda: %q", pres.Diapositivas[1].Titulo)
	}
}

func TestPresentacionIdaYVuelta(t *testing.T) {
	var buf bytes.Buffer
	err := EscribirPresentacion(&buf, Presentacion{
		Titulo: "Charla de poda",
		Diapositivas: []Diapositiva{
			{Titulo: "Charla de poda", Vinetas: []string{
				"Poda de formación", "Poda sanitaria", "Herramientas limpias"}},
			{Titulo: "Cierre", Vinetas: []string{"Preguntas del grupo"}},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	pres, err := LeerPresentacion(buf.Bytes())
	if err != nil {
		t.Fatal(err)
	}
	if len(pres.Diapositivas) != 2 || pres.Diapositivas[0].Titulo != "Charla de poda" ||
		len(pres.Diapositivas[0].Vinetas) != 3 || pres.Diapositivas[1].Titulo != "Cierre" {
		t.Errorf("presentación leída: %+v", pres)
	}
}
