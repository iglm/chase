package office

import (
	"fmt"
	"strings"
	"testing"
)

// Prueba máxima de datos (1): las filas que se citan son filas de
// datos sin contar encabezado (ni la fila TOTAL cacheada), y la
// ficha lo dice junto al conteo crudo leído.
func TestFilasDatosSinEncabezado(t *testing.T) {
	doc := mustExtract(t, "ventas.csv", []byte(ventasSucias))
	// Encabezado + 4 datos + fila TOTAL cacheada = 6 leídas, 4 datos.
	if doc.Info.Rows != 6 || doc.Info.DataRows != 4 {
		t.Fatalf("leídas=%d datos=%d, quiero 6/4", doc.Info.Rows, doc.Info.DataRows)
	}
	if len(doc.Info.Sheets) != 1 || doc.Info.Sheets[0].DataRows != 4 || !doc.Info.Sheets[0].HasHeader {
		t.Fatalf("hoja sin filas de datos/encabezado: %+v", doc.Info.Sheets)
	}
	for _, want := range []string{"4 filas de datos (sin contar encabezado", "6 filas leídas"} {
		if !strings.Contains(doc.Ficha(), want) || !strings.Contains(doc.FichaCompact(), want) {
			t.Fatalf("ficha sin %q:\n%s\n---\n%s", want, doc.Ficha(), doc.FichaCompact())
		}
	}
}

// Prueba máxima de datos (2): dinero decimal exacto. 0,1×0,1 es
// 0,01 (no float sucio), la suma repetida de 0,1 es exacta y el
// total grande sale agrupado es-CO.
func TestDineroDecimalExacto(t *testing.T) {
	csv := "Lote,Kilos,Precio\n" +
		"Norte,\"0,1\",\"0,1\"\n" +
		"Norte,\"0,1\",\"0,1\"\n" +
		"Sur,\"0,1\",\"0,1\"\n"
	doc := mustExtract(t, "decimales.csv", []byte(csv))
	if len(doc.Info.Products) != 1 {
		t.Fatalf("sin producto kilos×precio: %+v", doc.Info.Products)
	}
	p := doc.Info.Products[0]
	if p.RecomputedExact != "0,03" { // 3 × (0,1×0,1) exacto
		t.Fatalf("producto exacto = %q, quiero 0,03", p.RecomputedExact)
	}
	for _, st := range doc.Info.Sheets[0].Numeric {
		if st.Header == "Kilos" && st.SumExact != "0,3" {
			t.Fatalf("suma kilos exacta = %q, quiero 0,3 (no 0,30000000000000004)", st.SumExact)
		}
	}
	ans, ok := doc.AnswerQuestion("¿Cuánto suma kilos por precio?")
	if !ok || !strings.Contains(ans, "suma 0,03") {
		t.Fatalf("respuesta sin total exacto: ok=%v\n%s", ok, ans)
	}
	// Líder exacto por lote: Norte 0,02 > Sur 0,01.
	found := false
	for _, l := range doc.Info.Leaders {
		if l.GroupHeader == "Lote" && strings.Contains(l.ValueHeader, "recalculado") {
			found = true
			if l.Leader != "Norte" || l.LeaderSumExact != "0,02" {
				t.Fatalf("líder exacto inesperado: %+v", l)
			}
		}
	}
	if !found {
		t.Fatalf("sin líder Lote recalculado: %+v", doc.Info.Leaders)
	}
	// Total grande agrupado es-CO desde el exacto.
	doc2 := mustExtract(t, "ventas.csv", []byte(ventasSucias))
	if doc2.Info.Products[0].RecomputedExact != "20.150.000" {
		t.Fatalf("total es-CO exacto = %q", doc2.Info.Products[0].RecomputedExact)
	}
}

// Prueba máxima de datos (1): el líder por agrupación se responde
// verificado, un solo grupo también lidera, y si la agrupación
// pedida no tiene líder verificable se declara, no se inventa.
func TestLiderPorAgrupacionVerificable(t *testing.T) {
	doc := mustExtract(t, "ventas.csv", []byte("ciudad,kilos\nSevilla,10\nCali,4\nSevilla,5\n"))
	ans, ok := doc.AnswerQuestion("¿Cuál es el líder en kilos por ciudad?")
	if !ok || !strings.Contains(ans, "Sevilla con 15") || !strings.Contains(ans, "3 filas de datos sin contar encabezado") {
		t.Fatalf("líder no respondido verificado: ok=%v\n%s", ok, ans)
	}
	// Un solo grupo: líder verificable él mismo.
	uno := mustExtract(t, "uno.csv", []byte("ciudad,kilos\nSevilla,10\nSevilla,5\n"))
	ans, ok = uno.AnswerQuestion("¿Cuál es el líder por ciudad?")
	if !ok || !strings.Contains(ans, "Sevilla con 15") || !strings.Contains(ans, "1 grupos") {
		t.Fatalf("líder de un solo grupo no respondido: ok=%v\n%s", ok, ans)
	}
	// Sin agrupación categórica: se declara no verificable.
	solo := mustExtract(t, "solo.csv", []byte("kilos,precio\n10,100\n5,200\n"))
	ans, ok = solo.AnswerQuestion("¿Cuál es el líder por kilos?")
	if !ok || !strings.Contains(ans, "no verificable") {
		t.Fatalf("líder imposible debió declararse: ok=%v\n%s", ok, ans)
	}
}

// Demasiados grupos: el líder no se afirma y la ficha declara por
// qué (antes desaparecía en silencio).
func TestLiderDesbordeDeclarado(t *testing.T) {
	var b strings.Builder
	b.WriteString("ciudad,kilos\n")
	for i := 0; i <= maxGroupKeys; i++ {
		fmt.Fprintf(&b, "ciudad-%d,1\n", i)
	}
	doc := mustExtract(t, "muchas.csv", []byte(b.String()))
	for _, l := range doc.Info.Leaders {
		if l.GroupHeader == "ciudad" {
			t.Fatalf("líder afirmado con desborde de grupos: %+v", l)
		}
	}
	if !strings.Contains(doc.Ficha(), "líder por ciudad no verificable") {
		t.Fatalf("desborde de líder no declarado:\n%s", doc.Ficha())
	}
	if doc.Info.DataRows != maxGroupKeys+1 {
		t.Fatalf("filas de datos = %d", doc.Info.DataRows)
	}
}
