package documents

import (
	"bytes"
	"strings"
	"testing"
)

func TestExportPDF_BasicMarkdown(t *testing.T) {
	md := strings.Join([]string{
		"# Título principal",
		"",
		"Este es un párrafo de prueba",
		"que continúa en la siguiente línea.",
		"",
		"## Sección",
		"- Primer elemento",
		"- Segundo elemento con acentos: áéíóú ñ",
		"",
		"### Subsección",
		"Último párrafo del documento.",
	}, "\n")

	out, err := ExportPDF("Informe de prueba", md)
	if err != nil {
		t.Fatalf("ExportPDF returned error: %v", err)
	}
	if len(out) == 0 {
		t.Fatal("ExportPDF returned empty output")
	}
	if !bytes.HasPrefix(out, []byte("%PDF-")) {
		t.Fatalf("ExportPDF output missing %%PDF- header, got prefix %q", string(out[:min(len(out), 16)]))
	}
	if !bytes.Contains(out, []byte("%%EOF")) {
		t.Fatal("ExportPDF output missing EOF trailer")
	}
	if !bytes.Contains(out, []byte("/MediaBox [0 0 595.28 841.89]")) {
		t.Fatal("ExportPDF output missing A4 MediaBox")
	}
}

func TestExportPDF_EmptyAndCRLF(t *testing.T) {
	out, err := ExportPDF("", "")
	if err != nil {
		t.Fatalf("ExportPDF empty returned error: %v", err)
	}
	if len(out) == 0 || !bytes.HasPrefix(out, []byte("%PDF-")) {
		t.Fatalf("ExportPDF empty produced invalid PDF: len=%d", len(out))
	}

	outCRLF, err := ExportPDF("CRLF", "# Encabezado\r\n\r\n- Punto\r\n\r\nPárrafo final.\r\n")
	if err != nil {
		t.Fatalf("ExportPDF CRLF returned error: %v", err)
	}
	if len(outCRLF) == 0 || !bytes.HasPrefix(outCRLF, []byte("%PDF-")) {
		t.Fatalf("ExportPDF CRLF produced invalid PDF: len=%d", len(outCRLF))
	}
}
