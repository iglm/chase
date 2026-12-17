package ingest

import (
	"archive/zip"
	"bytes"
	"compress/zlib"
	"fmt"
	"os"
	"strings"
	"testing"
)

func makeOffice(t *testing.T, entries map[string]string) []byte {
	t.Helper()
	var buf bytes.Buffer
	w := zip.NewWriter(&buf)
	for name, content := range entries {
		fw, _ := w.Create(name)
		fw.Write([]byte(content))
	}
	w.Close()
	return buf.Bytes()
}

func TestQuarantineMagicAndMismatch(t *testing.T) {
	dir := t.TempDir()
	rec, err := Quarantine(dir, "factura.pdf", []byte("esto no es un pdf"), Limits{})
	if err != nil {
		t.Fatal(err)
	}
	if rec.Kind != KindText || !rec.ExtMismatch {
		t.Fatalf("extensión falsa no detectada: %+v", rec)
	}
	if rec.Trust != "no-confiable" || rec.SHA256 == "" {
		t.Fatalf("registro incompleto: %+v", rec)
	}
	if _, err := os.Stat(rec.StoredPath); err != nil {
		t.Fatal("no quedó en cuarentena:", err)
	}
	if _, err := Quarantine(dir, "grande.bin", make([]byte, 2048), Limits{MaxBytes: 1024}); err == nil {
		t.Fatal("adjunto sobre el límite debe rechazarse")
	}
}

func TestExtractTextCSV(t *testing.T) {
	data := []byte("lote;kilos\nLote-9;600000\n")
	rec, _ := Quarantine(t.TempDir(), "cosecha.csv", data, Limits{})
	text, err := ExtractText(rec, data)
	if err != nil || !strings.Contains(text, "Lote-9;600000") {
		t.Fatalf("csv: %q %v", text, err)
	}
}

func TestExtractDocx(t *testing.T) {
	data := makeOffice(t, map[string]string{
		"word/document.xml": `<?xml version="1.0"?><w:document xmlns:w="urn:x"><w:body>` +
			`<w:p><w:r><w:t>Plan de fertilización</w:t></w:r></w:p>` +
			`<w:p><w:r><w:t>Lote 3: 16 sacos</w:t></w:r></w:p></w:body></w:document>`,
	})
	rec, _ := Quarantine(t.TempDir(), "plan.docx", data, Limits{})
	text, err := ExtractText(rec, data)
	if err != nil || !strings.Contains(text, "Plan de fertilización") || !strings.Contains(text, "16 sacos") {
		t.Fatalf("docx: %q %v", text, err)
	}
}

func TestExtractXlsx(t *testing.T) {
	data := makeOffice(t, map[string]string{
		"xl/sharedStrings.xml": `<sst><si><t>lote</t></si><si><t>Lote-9</t></si></sst>`,
		"xl/worksheets/sheet1.xml": `<worksheet><sheetData>` +
			`<row><c t="s"><v>0</v></c><c><v>600000</v></c></row>` +
			`<row><c t="s"><v>1</v></c><c><v>4200</v></c></row>` +
			`</sheetData></worksheet>`,
	})
	rec, _ := Quarantine(t.TempDir(), "cosecha.xlsx", data, Limits{})
	text, err := ExtractText(rec, data)
	if err != nil || !strings.Contains(text, "Lote-9\t4200") {
		t.Fatalf("xlsx: %q %v", text, err)
	}
}

func TestExtractPDFBasicAndLimits(t *testing.T) {
	var content bytes.Buffer
	zw := zlib.NewWriter(&content)
	fmt.Fprint(zw, "BT (Herramientas de Chase) Tj (235 con nombre) Tj ET")
	zw.Close()
	pdf := []byte("%PDF-1.4\n1 0 obj<</Length 10/Filter/FlateDecode>>stream\n" +
		content.String() + "\nendstream endobj\n%%EOF")
	rec, _ := Quarantine(t.TempDir(), "informe.pdf", pdf, Limits{})
	if rec.Kind != KindPDF || rec.ExtMismatch {
		t.Fatalf("pdf no detectado: %+v", rec)
	}
	text, err := ExtractText(rec, pdf)
	if err != nil || !strings.Contains(text, "Herramientas de Chase") {
		t.Fatalf("pdf: %q %v", text, err)
	}
	encrypted := []byte("%PDF-1.4 /Encrypt stream\nx\nendstream")
	rec2, _ := Quarantine(t.TempDir(), "cifrado.pdf", encrypted, Limits{})
	if _, err := ExtractText(rec2, encrypted); err == nil {
		t.Fatal("PDF cifrado debe declarar límite, no inventar texto")
	}
}
