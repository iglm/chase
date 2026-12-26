package pdf

import (
	"bytes"
	"compress/zlib"
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/iglm/chase/internal/pdfread"
)

// Los límites históricos del paquete son los del motor único.
func TestLimitesCompartidosConMotor(t *testing.T) {
	d := pdfread.DefaultLimits()
	if int64(MaxPDFBytes) != d.MaxFileBytes || MaxPDFPages != d.MaxPages ||
		MaxPDFTextBytes != d.MaxTextBytes || MaxPDFStreamBytes != d.MaxStreamBytes {
		t.Fatalf("constantes desalineadas: %+v", d)
	}
	if LimitesPorDefecto() != d {
		t.Fatal("LimitesPorDefecto no es el del motor")
	}
}

func flujoComprimido(dict string, datos []byte) string {
	var buf bytes.Buffer
	w := zlib.NewWriter(&buf)
	w.Write(datos)
	w.Close()
	return fmt.Sprintf("<< %s /Length %d /Filter /FlateDecode >>\nstream\n%s\nendstream", dict, buf.Len(), buf.Bytes())
}

// Página en ObjStm + contenido con predictor PNG, leído y unido
// desde documentos/pdf: todo pasa por el motor único.
func TestDelegacionObjStmPredictorYUnir(t *testing.T) {
	contenido := []byte("BT /F1 12 Tf 72 720 Td (Delegado al motor unico) Tj ET")
	for len(contenido)%16 != 0 {
		contenido = append(contenido, ' ')
	}
	// Predictor PNG filtro 0 en cada fila de 16.
	var conPredictor []byte
	for i := 0; i < len(contenido); i += 16 {
		conPredictor = append(conPredictor, 0)
		conPredictor = append(conPredictor, contenido[i:i+16]...)
	}
	paginaDict := "<< /Type /Page /Parent 2 0 R /MediaBox [0 0 612 792] /Contents 4 0 R /Resources << /Font << /F1 5 0 R >> >> >>"
	cabecera := fmt.Sprintf("3 0 ")
	objStm := flujoComprimido(fmt.Sprintf("/Type /ObjStm /N 1 /First %d", len(cabecera)),
		[]byte(cabecera+paginaDict))
	contenidoObj := flujoComprimido("/DecodeParms << /Predictor 15 /Columns 16 >>", conPredictor)
	datos := []byte("%PDF-1.7\n" +
		"1 0 obj\n<< /Type /Catalog /Pages 2 0 R >>\nendobj\n" +
		"2 0 obj\n<< /Type /Pages /Kids [3 0 R] /Count 1 >>\nendobj\n" +
		"4 0 obj\n" + contenidoObj + "\nendobj\n" +
		"5 0 obj\n<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica /Encoding /WinAnsiEncoding >>\nendobj\n" +
		"6 0 obj\n" + objStm + "\nendobj\n")
	texto, err := ExtraerTextoCompleto(datos)
	if err != nil || !strings.Contains(texto, "motor unico") {
		t.Fatalf("extracción delegada: %q, %v", texto, err)
	}
	palabras, err := ExtraerPalabras(datos, 1)
	if err != nil || len(palabras) == 0 || palabras[0].Text != "Delegado" || palabras[0].X0 != 72 {
		t.Fatalf("palabras delegadas: %+v, %v", palabras, err)
	}
	extra, err := NuevoDocumento("Extra", "").Parrafo("Segunda parte").Render()
	if err != nil {
		t.Fatal(err)
	}
	unido, err := Unir(datos, extra)
	if err != nil {
		t.Fatal(err)
	}
	if n, err := ContarPaginas(unido); err != nil || n != 2 {
		t.Fatalf("unido con ObjStm: %d páginas, %v", n, err)
	}
	textoUnido, err := ExtraerTextoCompleto(unido)
	if err != nil || !strings.Contains(textoUnido, "motor unico") || !strings.Contains(textoUnido, "Segunda parte") {
		t.Fatalf("texto del unido: %q, %v", textoUnido, err)
	}
}

func TestErroresDelegados(t *testing.T) {
	if _, err := ExtraerTexto([]byte("no pdf")); !errors.Is(err, ErrNoPDF) {
		t.Fatalf("no PDF: %v", err)
	}
	cifrado := []byte("%PDF-1.7\n1 0 obj\n<< /Type /Catalog /Pages 2 0 R >>\nendobj\n" +
		"2 0 obj\n<< /Type /Pages /Kids [] /Count 0 >>\nendobj\n" +
		"trailer\n<< /Root 1 0 R /Encrypt 9 0 R >>\n%%EOF\n")
	if _, err := ExtraerTexto(cifrado); !errors.Is(err, ErrCifrado) {
		t.Fatalf("cifrado: %v", err)
	}
}
