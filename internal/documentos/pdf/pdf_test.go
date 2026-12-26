package pdf

import (
	"bytes"
	"compress/zlib"
	"errors"
	"image"
	"image/color"
	"image/jpeg"
	"os"
	"strconv"
	"strings"
	"testing"

	"github.com/iglm/chase/internal/pdfread"
)

func fixture(t *testing.T) []byte {
	t.Helper()
	b, err := os.ReadFile("../testdata/oraculo.pdf")
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func TestExtraerTextoOraculo(t *testing.T) {
	paginas, err := ExtraerTexto(fixture(t))
	if err != nil {
		t.Fatal(err)
	}
	if len(paginas) != 2 {
		t.Fatalf("páginas = %d, esperaba 2", len(paginas))
	}
	esperado1 := "Café de Sevilla, Valle\nRendimiento del lote Río Pijao\nSegunda línea ¡con signos!\nTercera línea"
	if paginas[0] != esperado1 {
		t.Errorf("página 1:\n%q\nesperaba:\n%q", paginas[0], esperado1)
	}
	if paginas[1] != "Anexo: dosis 25 kg/ha de urea" {
		t.Errorf("página 2: %q", paginas[1])
	}
}

func TestUnirDividirExtraer(t *testing.T) {
	original := fixture(t)
	generado, err := NuevoDocumento("Anexo generado", "Chase").
		Parrafo("Página añadida al unir.").Render()
	if err != nil {
		t.Fatal(err)
	}
	unido, err := Unir(original, generado)
	if err != nil {
		t.Fatal(err)
	}
	if n, err := ContarPaginas(unido); err != nil || n != 3 {
		t.Fatalf("unido: %d páginas, err %v", n, err)
	}
	texto, err := ExtraerTexto(unido)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(texto[0], "Café de Sevilla") ||
		!strings.Contains(texto[1], "Anexo: dosis") ||
		!strings.Contains(texto[2], "Página añadida") {
		t.Errorf("texto del unido inesperado: %q", texto)
	}
	partes, err := Dividir(original)
	if err != nil {
		t.Fatal(err)
	}
	if len(partes) != 2 {
		t.Fatalf("dividido en %d, esperaba 2", len(partes))
	}
	for i, parte := range partes {
		if n, _ := ContarPaginas(parte); n != 1 {
			t.Errorf("parte %d con %d páginas", i, n)
		}
	}
	segunda, err := ExtraerPaginas(original, []int{2, 2})
	if err != nil {
		t.Fatal(err)
	}
	if n, _ := ContarPaginas(segunda); n != 2 {
		t.Errorf("extraer [2,2] dio %d páginas", n)
	}
	if _, err := ExtraerPaginas(original, []int{3}); err == nil {
		t.Error("página fuera de rango debió fallar")
	}
}

func TestGenerarInforme(t *testing.T) {
	var filas [][]string
	for i := 0; i < 40; i++ {
		filas = append(filas, []string{"Urea", "25 kg/ha", "Aplicar con humedad suficiente en el lote y registrar la fecha exacta de la labor."})
	}
	doc := NuevoDocumento("Informe de fertilización", "Lucas Mateo Tabares Franco").
		Encabezado(1, "Resumen del lote Río Pijao").
		Parrafo("La fertilización del café en Sevilla, Valle del Cauca, se ajustó según el análisis de suelo: exceso de magnesio, por lo que se recomienda cal calcítica y no dolomítica.").
		Vineta("Primera aplicación con el inicio de lluvias.").
		Vineta("Registrar dosis y fecha por lote.").
		Encabezado(2, "Dosis por insumo").
		Tabla([]string{"Insumo", "Dosis", "Observación"}, filas, []float64{1, 1, 3})
	datos, err := doc.Render()
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.HasPrefix(datos, []byte("%PDF-")) {
		t.Fatal("no empieza como PDF")
	}
	paginas, err := ExtraerTexto(datos)
	if err != nil {
		t.Fatal(err)
	}
	if len(paginas) < 2 {
		t.Fatalf("la tabla larga debió paginar: %d páginas", len(paginas))
	}
	completo := strings.Join(paginas, "\n")
	for _, fragmento := range []string{
		"Informe de fertilización", "Resumen del lote Río Pijao",
		"cal calcítica", "Insumo", "Urea", "25 kg/ha", "Página 1 de",
	} {
		if !strings.Contains(completo, fragmento) {
			t.Errorf("falta %q en el texto extraído del PDF generado", fragmento)
		}
	}
	// El encabezado de tabla se repite en la segunda página.
	if !strings.Contains(paginas[1], "Insumo") {
		t.Error("encabezado de tabla no repetido en página 2")
	}
}

func TestGenerarConImagenJPEG(t *testing.T) {
	img := image.NewRGBA(image.Rect(0, 0, 40, 20))
	for x := 0; x < 40; x++ {
		for y := 0; y < 20; y++ {
			img.Set(x, y, color.RGBA{40, 120, 40, 255})
		}
	}
	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, img, nil); err != nil {
		t.Fatal(err)
	}
	datos, err := NuevoDocumento("Foto del lote", "").
		Parrafo("Antes de la poda.").
		ImagenJPEG(buf.Bytes(), 300, "Lote Río Pijao, diciembre de 2026").
		Render()
	if err != nil {
		t.Fatal(err)
	}
	texto, err := ExtraerTextoCompleto(datos)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(texto, "Lote Río Pijao") {
		t.Errorf("pie de imagen no extraído: %q", texto)
	}
	if _, err := NuevoDocumento("x", "").ImagenJPEG([]byte("no jpeg"), 100, "").Render(); err == nil {
		t.Error("JPEG inválido debió fallar")
	}
}

// Regresión: LibreOffice escribe /Length como referencia indirecta;
// tomarlo como entero truncaba el flujo de contenido.
func TestLengthIndirecto(t *testing.T) {
	contenido := "/P <</MCID 0>> BDC\nBT /F1 12 Tf 72 720 Td (Texto con Length indirecto) Tj ET\nEMC\n"
	pdf := "%PDF-1.7\n" +
		"1 0 obj\n<< /Type /Catalog /Pages 2 0 R >>\nendobj\n" +
		"2 0 obj\n<< /Type /Pages /Kids [3 0 R] /Count 1 >>\nendobj\n" +
		"3 0 obj\n<< /Type /Page /Parent 2 0 R /MediaBox [0 0 612 792] " +
		"/Resources << /Font << /F1 5 0 R >> >> /Contents 4 0 R >>\nendobj\n" +
		"4 0 obj\n<< /Length 6 0 R >>\nstream\n" + contenido + "endstream\nendobj\n" +
		"5 0 obj\n<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica /Encoding /WinAnsiEncoding >>\nendobj\n" +
		"6 0 obj\n" + strings.Repeat("9", 2) + "\nendobj\n"
	texto, err := ExtraerTextoCompleto([]byte(pdf))
	if err != nil {
		t.Fatal(err)
	}
	if texto != "Texto con Length indirecto" {
		t.Errorf("texto %q", texto)
	}
}

func TestErrores(t *testing.T) {
	if _, err := ExtraerTexto([]byte("esto no es un pdf")); err == nil {
		t.Error("entrada no PDF debió fallar")
	}
	if _, err := Unir(); err == nil {
		t.Error("unir sin entradas debió fallar")
	}
}

// La bomba de descompresión se corta en el motor único con
// ErrStreamTooLarge, también vista desde este paquete.
func TestInflarLimiteZipBomb(t *testing.T) {
	var buf bytes.Buffer
	zw, err := zlib.NewWriterLevel(&buf, zlib.BestSpeed)
	if err != nil {
		t.Fatal(err)
	}
	bloque := make([]byte, 1<<20) // 1 MiB de ceros
	for restante := MaxPDFStreamBytes + 1; restante > 0; {
		n := min(len(bloque), restante)
		if _, err := zw.Write(bloque[:n]); err != nil {
			t.Fatal(err)
		}
		restante -= n
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	contenido := buf.Bytes()
	pdf := "%PDF-1.7\n" +
		"1 0 obj\n<< /Type /Catalog /Pages 2 0 R >>\nendobj\n" +
		"2 0 obj\n<< /Type /Pages /Kids [3 0 R] /Count 1 >>\nendobj\n" +
		"3 0 obj\n<< /Type /Page /Parent 2 0 R /MediaBox [0 0 612 792] /Contents 4 0 R >>\nendobj\n" +
		"4 0 obj\n<< /Length " + strconv.Itoa(len(contenido)) + " /Filter /FlateDecode >>\nstream\n" +
		string(contenido) + "\nendstream\nendobj\n"
	d, err := analizar([]byte(pdf))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := decodificarFlujo(d.objetos[4]); !errors.Is(err, pdfread.ErrStreamTooLarge) {
		t.Fatalf("bomba debió dar ErrStreamTooLarge, dio %v", err)
	}
	paginas, err := ExtraerTexto([]byte(pdf))
	if err != nil || len(paginas) != 1 || paginas[0] != "" {
		t.Fatalf("la bomba no debió producir texto: %q, %v", paginas, err)
	}
}
