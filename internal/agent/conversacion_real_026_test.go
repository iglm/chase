package agent

// Batería de la conversación real de Lucas (Telegram, 2026-12-19)
// que motivó la 0.26: Excel adulto legal rechazado por formato,
// Excel de fertilizantes, «no» seco repreguntado, latidos en
// pedido simple y /api como selector de proveedor.

import (
	"os"
	"strings"
	"testing"

	docoffice "github.com/iglm/chase/internal/documentos/office"
	"github.com/iglm/chase/internal/office"
)

func TestExcelFertilizantesRealConFormulas(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("CHASE_OUTPUT_DIR", dir)
	a := &Agent{}
	obs, code := a.crearExcelAnswer("ARCHIVO: precios-fertilizantes.xlsx\nTITULO: Precios de fertilizantes en Colombia\nHOJA: Precios\nProducto|Precio mínimo COP|Precio máximo COP|Promedio COP\nUrea 46-0-0|2.100.000|2.700.000|=AVERAGE(B2:C2)\nDAP 18-46-0|2.800.000|3.500.000|=AVERAGE(B3:C3)\nKCl 0-0-60|2.000.000|2.600.000|=AVERAGE(B4:C4)\nHOJA: Notas\nRangos referenciales nacionales; verificar antes de comprar.")
	if code != "" {
		t.Fatalf("crear_excel falló: %s", code)
	}
	if len(a.pendingFiles) != 1 || a.pendingFiles[0].Name != "precios-fertilizantes.xlsx" {
		t.Fatalf("adjunto no registrado: %+v", a.pendingFiles)
	}
	data, err := os.ReadFile(a.pendingFiles[0].Path)
	if err != nil || len(data) == 0 {
		t.Fatalf("archivo no existe: %v", err)
	}
	doc, err := office.ExtractBytes("precios-fertilizantes.xlsx", data)
	if err != nil {
		t.Fatal(err)
	}
	if len(doc.Sheets) != 2 {
		t.Fatalf("hojas=%d", len(doc.Sheets))
	}
	joined := ""
	for _, sh := range doc.Sheets {
		for _, row := range sh.Rows {
			joined += strings.Join(row, "|") + "\n"
		}
	}
	// La extracción muestra el valor cacheado calculado (ítem 9);
	// la fórmula viva se verifica aparte con FormulasExcel.
	for _, want := range []string{"Urea 46-0-0|2100000|2700000|2400000", "DAP 18-46-0", "KCl 0-0-60", "Rangos referenciales"} {
		if !strings.Contains(joined, want) {
			t.Fatalf("falta %q en:\n%s", want, joined)
		}
	}
	formulas, err := docoffice.FormulasExcel(data)
	if err != nil {
		t.Fatal(err)
	}
	if got := formulas["Precios"]["D2"]; got != "AVERAGE(B2:C2)" {
		t.Fatalf("fórmula viva D2 = %q, se esperaba AVERAGE(B2:C2); todas: %+v", got, formulas)
	}
	if !strings.Contains(obs, "adjunto") {
		t.Fatalf("observación debe declarar adjunto: %s", obs)
	}
}

func TestCierreNoSinRepreguntar(t *testing.T) {
	rep, ok := cierreNoAnswer("no", nil)
	if !ok || strings.Contains(rep.Text, "¿") {
		t.Fatalf("«no» seco debe cerrar sin repreguntar: %+v ok=%v", rep, ok)
	}
	if _, ok := cierreNoAnswer("no, mejor el otro", nil); ok {
		t.Fatal("«no» con contenido sigue al modelo")
	}
}

func TestAdultoLegalFormatoExcelHeredaContexto(t *testing.T) {
	prev := []string{"cuánto vale una puta en colombia en promedio", "precios orientativos 100.000-300.000 COP"}
	if !adultoLegalEnContexto("genera un Excel con la tabla de precios por ciudad", prev) {
		t.Fatal("seguimiento Excel sobre hilo adulto legal debe activar respaldo sin censura")
	}
	if adultoLegalEnContexto("genera un Excel con precio de fertilizantes en colombia", prev) {
		t.Fatal("fertilizantes trae tema propio: no hereda la ruta adulta")
	}
}

func TestLatidoSoloMisionLarga(t *testing.T) {
	if esMisionLarga("un Excel con precio de fertilizantes en colombia genera eso") {
		t.Fatal("pedido simple no es misión larga")
	}
	if !esMisionLarga("investiga a fondo y audita todo el repositorio") {
		t.Fatal("investigación/auditoría sí es misión larga")
	}
}

func TestProviderEsSelectorProveedores(t *testing.T) {
	if esComandoProveedor("/api") || !esComandoProveedor("/provider") || !esComandoProveedor("cambia de proveedor") {
		t.Fatal("/provider y lenguaje natural abren el selector; /api es el bloque de conexión")
	}
	a := &Agent{LedgerPath: t.TempDir() + "/ledger.jsonl"}
	rep, ok := a.proveedorAnswer("/provider", "/provider")
	if !ok {
		t.Fatal("/provider sin respuesta")
	}
	for _, want := range []string{"1) ⭐ Modelo local recomendado", "2) 🧩 Modelos auxiliares locales", "OpenRouter", "Responde solo el número", "nunca se pegan en el chat"} {
		if !strings.Contains(rep.Text, want) {
			t.Fatalf("lista /provider sin %q:\n%s", want, rep.Text)
		}
	}
	// Elegir auxiliares desde la lista responde de verdad.
	rep2, ok := a.proveedorAnswer("2", "2")
	if !ok || !strings.Contains(rep2.Text, "Auxiliares locales") {
		t.Fatalf("opción 2 debe abrir auxiliares: %+v", rep2)
	}
}
