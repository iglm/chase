package pdfread

import (
	"fmt"
	"math"
	"strings"
	"testing"
)

func cerca(a, b, tol float64) bool { return math.Abs(a-b) <= tol }

func TestWordCoordinates(t *testing.T) {
	content := []byte("BT /F1 12 Tf 1 0 0 1 72 720 Tm (Hola mundo) Tj ET")
	data := makeDoc(t, "Coordenadas", false, [][]byte{content})
	doc := mustOpen(t, data)
	words, err := doc.PageWords(1)
	if err != nil {
		t.Fatal(err)
	}
	if len(words) != 2 || words[0].Text != "Hola" || words[1].Text != "mundo" {
		t.Fatalf("palabras: %+v", words)
	}
	hola := words[0]
	if !cerca(hola.X0, 72, 0.01) || !cerca(hola.Y0, 720-2.4, 0.01) || !cerca(hola.Y1, 720+9.6, 0.01) {
		t.Fatalf("caja de Hola: %+v", hola)
	}
	if hola.FontSize != 12 || hola.Page != 1 || hola.Column != 0 {
		t.Fatalf("metadatos de Hola: %+v", hola)
	}
	// Hola ≈ 2057/1000*12 = 24,68 pt; espacio 278/1000*12 = 3,34.
	if !cerca(words[1].X0, 72+24.684+3.336, 0.6) {
		t.Fatalf("x0 de mundo: %v", words[1].X0)
	}
	if _, err := doc.PageWords(2); err == nil {
		t.Fatal("página fuera de rango debió fallar")
	}
	if got := doc.Words(); len(got) != 2 {
		t.Fatalf("Words(): %+v", got)
	}
}

// Anchos reales de /Widths mandan sobre la estimación.
func TestWordCoordinatesRealWidths(t *testing.T) {
	// /FirstChar 32, anchos para espacio..B: A y B valen 1000.
	widths := make([]string, 35)
	for i := range widths {
		widths[i] = "500"
	}
	widths['A'-32] = "1000"
	widths['B'-32] = "1000"
	widths[0] = "250"
	objs := []pdfObj{
		{1, []byte("<< /Type /Catalog /Pages 2 0 R >>")},
		{2, []byte("<< /Type /Pages /Kids [5 0 R] /Count 1 >>")},
		{3, []byte(fmt.Sprintf("<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica /FirstChar 32 /LastChar 66 /Widths [%s] >>", strings.Join(widths, " ")))},
		{4, []byte("<< /Title (Anchos) >>")},
		{5, []byte("<< /Type /Page /Parent 2 0 R /MediaBox [0 0 612 792] /Contents 6 0 R /Resources << /Font << /F1 3 0 R >> >> >>")},
		{6, streamBody("", []byte("BT /F1 12 Tf 1 0 0 1 72 720 Tm (AA BB) Tj ET"), false)},
	}
	doc := mustOpen(t, buildPDF(objs, 1, 4, ""))
	words, _ := doc.PageWords(1)
	if len(words) != 2 {
		t.Fatalf("palabras: %+v", words)
	}
	if !cerca(words[0].X1-words[0].X0, 24, 0.01) {
		t.Fatalf("ancho AA con /Widths: %v", words[0].X1-words[0].X0)
	}
	// 72 + 24 + espacio 250/1000*12=3 → BB empieza en 99.
	if !cerca(words[1].X0, 99, 0.01) {
		t.Fatalf("x0 de BB: %v", words[1].X0)
	}
}

func TestWordCoordinatesCTMAndTJ(t *testing.T) {
	content := []byte("q 2 0 0 2 0 0 cm BT /F1 12 Tf 1 0 0 1 36 360 Tm [(Ho) 20 (la) -400 (mundo)] TJ ET Q")
	data := makeDoc(t, "CTM", false, [][]byte{content})
	doc := mustOpen(t, data)
	words, _ := doc.PageWords(1)
	if len(words) != 2 || words[0].Text != "Hola" || words[1].Text != "mundo" {
		t.Fatalf("palabras TJ/CTM: %+v", words)
	}
	if !cerca(words[0].X0, 72, 0.01) || !cerca(words[0].FontSize, 24, 0.01) {
		t.Fatalf("CTM no aplicada: %+v", words[0])
	}
	if words[1].X0 <= words[0].X1 {
		t.Fatalf("hueco TJ no avanzó x: %+v", words)
	}
}

// Doble columna dibujada entrelazada línea a línea, con título a
// todo ancho: la lectura debe ser título, columna izquierda
// completa y luego la derecha.
func TestDoubleColumnReadingOrder(t *testing.T) {
	line := func(x, y int, s string) string {
		return fmt.Sprintf("BT /F1 11 Tf 1 0 0 1 %d %d Tm (%s) Tj ET\n", x, y, s)
	}
	var b strings.Builder
	b.WriteString(line(72, 750, "Titulo general del articulo completo de la finca cafetera"))
	izq := []string{"izquierda uno dos tres", "izquierda cuatro cinco", "izquierda seis siete"}
	der := []string{"derecha uno dos tres", "derecha cuatro cinco", "derecha seis siete"}
	for i := 0; i < 3; i++ {
		y := 700 - 20*i
		b.WriteString(line(72, y, izq[i]))
		b.WriteString(line(330, y, der[i]))
	}
	data := makeDoc(t, "Columnas", false, [][]byte{[]byte(b.String())})
	doc := mustOpen(t, data)
	text, err := doc.PageText(1)
	if err != nil {
		t.Fatal(err)
	}
	want := "Titulo general del articulo completo de la finca cafetera\n" +
		strings.Join(izq, "\n") + "\n" + strings.Join(der, "\n")
	if text != want {
		t.Fatalf("orden doble columna:\n%q\nquería:\n%q", text, want)
	}
	words, _ := doc.PageWords(1)
	// Primera palabra del título: columna -1; luego izquierda (0)
	// completa antes que derecha (1).
	if words[0].Column != -1 {
		t.Fatalf("título debió ser columna -1: %+v", words[0])
	}
	seenRight := false
	for _, w := range words[1:] {
		if w.Column == 1 {
			seenRight = true
		}
		if seenRight && w.Column == 0 {
			t.Fatalf("palabra izquierda después de la derecha: %+v", words)
		}
	}
	if !seenRight {
		t.Fatal("no se detectó columna derecha")
	}
}

// Una sola columna de líneas anchas no se parte, y el orden es de
// arriba abajo aunque el flujo dibuje al revés.
func TestSingleColumnNotSplit(t *testing.T) {
	content := []byte(
		"BT /F1 11 Tf 1 0 0 1 72 680 Tm (Segunda linea ancha que cruza todo el centro de la pagina) Tj ET\n" +
			"BT /F1 11 Tf 1 0 0 1 72 700 Tm (Primera linea ancha que cruza todo el centro de la pagina) Tj ET\n" +
			"BT /F1 11 Tf 1 0 0 1 72 660 Tm (Tercera linea ancha que cruza todo el centro de la pagina) Tj ET\n")
	data := makeDoc(t, "Una columna", false, [][]byte{content})
	doc := mustOpen(t, data)
	text, _ := doc.PageText(1)
	lines := strings.Split(text, "\n")
	if len(lines) != 3 || !strings.HasPrefix(lines[0], "Primera") || !strings.HasPrefix(lines[2], "Tercera") {
		t.Fatalf("orden una columna: %q", text)
	}
	words, _ := doc.PageWords(1)
	for _, w := range words {
		if w.Column != 0 {
			t.Fatalf("columna única marcada %d: %+v", w.Column, w)
		}
	}
}

// Celdas en la misma línea separadas por Td horizontal quedan como
// palabras distintas en la misma línea (base para tablas).
func TestSameLineCells(t *testing.T) {
	content := []byte("BT /F1 11 Tf 72 720 Td (Urea) Tj 180 0 Td (25) Tj 80 0 Td (kg/ha) Tj ET")
	data := makeDoc(t, "Tabla", false, [][]byte{content})
	doc := mustOpen(t, data)
	text, _ := doc.PageText(1)
	if text != "Urea 25 kg/ha" {
		t.Fatalf("celdas: %q", text)
	}
	words, _ := doc.PageWords(1)
	if len(words) != 3 || !(words[0].X1 < words[1].X0 && words[1].X1 < words[2].X0) {
		t.Fatalf("palabras de tabla: %+v", words)
	}
}
