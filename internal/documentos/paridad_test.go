package documentos_test

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/iglm/chase/internal/documentos/office"
	"github.com/iglm/chase/internal/documentos/pdf"
)

// TestParidadEscribeSalidas deja en $PARIDAD_DIR los archivos que
// paridad/oraculo.py verificar contrasta con Python (openpyxl,
// python-docx y stdlib). Sin la variable, no hace nada.
func TestParidadEscribeSalidas(t *testing.T) {
	dir := os.Getenv("PARIDAD_DIR")
	if dir == "" {
		t.Skip("sin PARIDAD_DIR")
	}
	oraculo, err := os.ReadFile("testdata/oraculo.pdf")
	if err != nil {
		t.Fatal(err)
	}
	salida, err := pdf.NuevoDocumento("Informe de fertilización", "Lucas Mateo Tabares Franco").
		Encabezado(1, "Resumen").
		Parrafo("Fertilización del café en Sevilla con cal calcítica.").
		Tabla([]string{"Insumo", "Dosis"}, [][]string{{"Urea", "25 kg/ha"}, {"KCl", "12,5 kg/ha"}}, nil).
		SaltoPagina().
		Parrafo("Segunda página del informe.").
		Render()
	if err != nil {
		t.Fatal(err)
	}
	unido, err := pdf.Unir(oraculo, salida)
	if err != nil {
		t.Fatal(err)
	}
	partes, err := pdf.Dividir(oraculo)
	if err != nil {
		t.Fatal(err)
	}
	var xlsx, docx, pptx bytes.Buffer
	if err := office.EscribirExcel(&xlsx, office.LibroExcel{Hojas: []office.HojaExcel{
		{Nombre: "Costos", EncabezadoNegrita: true, CongelarPrimeraFila: true,
			Filas: [][]any{
				{"Insumo", "Cantidad", "Precio", "Fecha", "Activo"},
				{"Urea", 25, 1800.5, time.Date(2026, 12, 20, 10, 30, 0, 0, time.UTC), true},
				{"KCl", 12.5, 2100, time.Date(2026, 12, 21, 8, 0, 0, 0, time.UTC), false},
				{"Total", office.Formula("SUM(B2:B3)"), nil, nil, nil},
			}},
		{Nombre: "Notas", Filas: [][]any{{"Lote", "Río Pijao"}}},
	}}); err != nil {
		t.Fatal(err)
	}
	if err := office.EscribirWord(&docx, office.DocumentoWord{
		Titulo: "Informe del lote Río Pijao",
		Elementos: []office.ElementoWord{
			office.TituloWord(1, "Informe del lote Río Pijao"),
			office.ParrafoWord("La fertilización con urea se aplicó el lunes."),
			office.VinetaWord("Revisar humedad del suelo"),
			office.TablaWord([][]string{{"Insumo", "Dosis"}, {"Urea", "25 kg/ha"}}),
		},
	}); err != nil {
		t.Fatal(err)
	}
	if err := office.EscribirPresentacion(&pptx, office.Presentacion{
		Titulo: "Charla de poda",
		Diapositivas: []office.Diapositiva{
			{Titulo: "Charla de poda", Vinetas: []string{
				"Poda de formación", "Poda sanitaria", "Herramientas limpias"}},
			{Titulo: "Cierre", Vinetas: []string{"Preguntas del grupo"}},
		},
	}); err != nil {
		t.Fatal(err)
	}
	archivos := map[string][]byte{
		"salida.pdf": salida, "unido.pdf": unido, "dividido-1.pdf": partes[0],
		"salida.xlsx": xlsx.Bytes(), "salida.docx": docx.Bytes(), "salida.pptx": pptx.Bytes(),
	}
	for nombre, datos := range archivos {
		if err := os.WriteFile(filepath.Join(dir, nombre), datos, 0o644); err != nil {
			t.Fatal(err)
		}
	}
}
