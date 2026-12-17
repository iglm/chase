package office

import (
	"strings"
	"testing"
)

// Hoja de campo típica: filtro por Lote, kilos×precio recalculado,
// total cacheado (columna y fila TOTAL) excluido con discrepancia
// declarada y celda sucia nombrada por coordenada.
const ventasSucias = "Lote,Kilos,Precio,Total\n" +
	"Norte,2.100,9.500,999\n" +
	"Norte,100,1000,100000\n" +
	"Sur,50,2000,100000\n" +
	"Sur,12 kg,2000,24000\n" +
	"TOTAL,2250,,123456\n"

func TestPreguntaFiltroLoteKilosPorPrecio(t *testing.T) {
	doc := mustExtract(t, "ventas.csv", []byte(ventasSucias))
	ans, ok := doc.AnswerQuestion("¿Cuánto suma kilos por precio del lote Norte?")
	if !ok {
		t.Fatalf("sin respuesta a la pregunta; ficha:\n%s", doc.Ficha())
	}
	// Norte: 2.100×9.500 + 100×1.000 = 20.050.000 (parser es-CO).
	for _, want := range []string{"Norte", "20.050.000", "2 filas"} {
		if !strings.Contains(ans, want) {
			t.Errorf("respuesta sin %q:\n%s", want, ans)
		}
	}
	// El total cacheado no manda: se excluye y se declara la
	// discrepancia contra lo recalculado.
	for _, want := range []string{"cacheado", "excluido", "discrepancia"} {
		if !strings.Contains(strings.ToLower(ans), want) {
			t.Errorf("respuesta sin %q:\n%s", want, ans)
		}
	}
	// Celda sucia nombrada por coordenada y valor, no tragada.
	for _, want := range []string{"B5", "12 kg"} {
		if !strings.Contains(ans, want) {
			t.Errorf("celda sucia no nombrada %q:\n%s", want, ans)
		}
	}
}

func TestTotalCacheadoExcluidoDeTotales(t *testing.T) {
	doc := mustExtract(t, "ventas.csv", []byte(ventasSucias))
	var kilos *ColumnStats
	for i := range doc.Info.Sheets[0].Numeric {
		st := &doc.Info.Sheets[0].Numeric[i]
		if st.Header == "Kilos" {
			kilos = st
		}
	}
	// 2.100+100+50 = 2.250; la fila TOTAL cacheada (2.250) no se
	// suma otra vez y la celda sucia B5 no cuenta.
	if kilos == nil || kilos.Sum != 2250 || kilos.Count != 3 {
		t.Fatalf("kilos mal agregado (doble conteo del cacheado?): %+v", kilos)
	}
	if len(doc.Info.DirtyCells) != 1 || doc.Info.DirtyCells[0].Ref != "B5" {
		t.Fatalf("celdas sucias inesperadas: %+v", doc.Info.DirtyCells)
	}
	if len(doc.Info.Products) != 1 || doc.Info.Products[0].Recomputed != 20150000 {
		t.Fatalf("producto kilos×precio inesperado: %+v", doc.Info.Products)
	}
	if doc.Info.Products[0].Discrepancy == 0 {
		t.Fatalf("discrepancia cacheado vs recalculado no declarada: %+v", doc.Info.Products[0])
	}
	// La ficha también lo declara, sin que pregunten.
	ficha := doc.Ficha()
	for _, want := range []string{"B5", "discrepancia", "excluido"} {
		if !strings.Contains(strings.ToLower(ficha), strings.ToLower(want)) {
			t.Errorf("ficha sin %q:\n%s", want, ficha)
		}
	}
	// Líder por Lote sobre lo recalculado, no sobre el cacheado.
	found := false
	for _, l := range doc.Info.Leaders {
		if l.GroupHeader == "Lote" && strings.Contains(l.ValueHeader, "recalculado") && l.Leader == "Norte" && l.LeaderSum == 20050000 {
			found = true
		}
	}
	if !found {
		t.Fatalf("sin líder Lote/kilos×precio recalculado: %+v", doc.Info.Leaders)
	}
}

func TestPreguntaSinDatosNoInventa(t *testing.T) {
	doc := mustExtract(t, "nota.txt", []byte("hola café\n"))
	if _, ok := doc.AnswerQuestion("¿cuánto suma el lote Norte?"); ok {
		t.Fatal("respondió sin tabla ni datos")
	}
}
