package office

import (
	"archive/zip"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func writeTempDOCX(t *testing.T, entries map[string]string) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "sample.docx")
	f, err := os.Create(p)
	if err != nil {
		t.Fatalf("create temp docx: %v", err)
	}
	zw := zip.NewWriter(f)
	for name, body := range entries {
		w, err := zw.Create(name)
		if err != nil {
			t.Fatalf("create zip entry %s: %v", name, err)
		}
		if _, err := w.Write([]byte(body)); err != nil {
			t.Fatalf("write zip entry %s: %v", name, err)
		}
	}
	if err := zw.Close(); err != nil {
		t.Fatalf("close zip: %v", err)
	}
	if err := f.Close(); err != nil {
		t.Fatalf("close file: %v", err)
	}
	return p
}

func TestReadDOCXHeadersFooters(t *testing.T) {
	path := writeTempDOCX(t, map[string]string{
		"word/document.xml": `<?xml version="1.0" encoding="UTF-8"?><w:document><w:body><w:p><w:r><w:t>Cuerpo</w:t></w:r></w:p></w:body></w:document>`,
		"word/header2.xml":  `<?xml version="1.0" encoding="UTF-8"?><w:hdr><w:p><w:r><w:t>Encabezado</w:t><w:tab/><w:t>2</w:t></w:r></w:p></w:hdr>`,
		"word/header1.xml": `<?xml version="1.0" encoding="UTF-8"?><w:hdr>` +
			`<w:p><w:r><w:t>Informe</w:t></w:r><w:r><w:t> Anual</w:t></w:r></w:p>` +
			`<w:p><w:r><w:t>Confidencial</w:t></w:r></w:p>` +
			`</w:hdr>`,
		"word/header3.xml":       `<?xml version="1.0" encoding="UTF-8"?><w:hdr><w:p><w:r><w:t>   </w:t></w:r></w:p></w:hdr>`,
		"word/header/ignore.xml": `<?xml version="1.0" encoding="UTF-8"?><w:hdr><w:p><w:r><w:t>Ignorar</w:t></w:r></w:p></w:hdr>`,
		"word/footer1.xml":       `<?xml version="1.0" encoding="UTF-8"?><w:ftr><w:p><w:r><w:t>Página 1</w:t><w:br/><w:t>2026</w:t></w:r></w:p></w:ftr>`,
		"/word/footer2.xml":      `<?xml version="1.0" encoding="UTF-8"?><w:ftr><w:p><w:r><w:t>Pie 2</w:t></w:r></w:p></w:ftr>`,
	})

	headers, footers, err := ReadDOCXHeadersFooters(path)
	if err != nil {
		t.Fatalf("ReadDOCXHeadersFooters error: %v", err)
	}

	wantHeaders := []string{"Informe Anual\nConfidencial", "Encabezado 2"}
	if !reflect.DeepEqual(headers, wantHeaders) {
		t.Errorf("headers = %#v, want %#v", headers, wantHeaders)
	}

	wantFooters := []string{"Página 1 2026", "Pie 2"}
	if !reflect.DeepEqual(footers, wantFooters) {
		t.Errorf("footers = %#v, want %#v", footers, wantFooters)
	}
}

func TestReadDOCXHeadersFooters_Empty(t *testing.T) {
	path := writeTempDOCX(t, map[string]string{
		"word/document.xml": `<?xml version="1.0" encoding="UTF-8"?><w:document><w:body><w:p><w:r><w:t>Solo cuerpo</w:t></w:r></w:p></w:body></w:document>`,
	})

	headers, footers, err := ReadDOCXHeadersFooters(path)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(headers) != 0 || len(footers) != 0 {
		t.Errorf("expected empty slices, got headers=%v footers=%v", headers, footers)
	}
}

func TestReadDOCXHeadersFooters_InvalidZip(t *testing.T) {
	p := filepath.Join(t.TempDir(), "not_a_zip.docx")
	if err := os.WriteFile(p, []byte("no soy un zip"), 0o600); err != nil {
		t.Fatalf("write file: %v", err)
	}
	if _, _, err := ReadDOCXHeadersFooters(p); !errors.Is(err, ErrCorrupt) {
		t.Errorf("err = %v, want ErrCorrupt", err)
	}
}

func TestReadDOCXHeadersFooters_TooLargePart(t *testing.T) {
	oversized := `<w:hdr><w:p><w:r><w:t>` + strings.Repeat("a", docxHFMaxPartBytes+10) + `</w:t></w:r></w:p></w:hdr>`
	path := writeTempDOCX(t, map[string]string{
		"word/header1.xml": oversized,
	})
	if _, _, err := ReadDOCXHeadersFooters(path); !errors.Is(err, ErrTooLarge) {
		t.Errorf("err = %v, want ErrTooLarge", err)
	}
}

func TestReadDOCXHeadersFooters_MalformedXML(t *testing.T) {
	path := writeTempDOCX(t, map[string]string{
		"word/header1.xml": `<w:hdr><w:p><w:t>sin cerrar`,
	})
	if _, _, err := ReadDOCXHeadersFooters(path); !errors.Is(err, ErrCorrupt) {
		t.Errorf("err = %v, want ErrCorrupt", err)
	}
}
