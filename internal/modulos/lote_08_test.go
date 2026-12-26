package modulos

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLote08(t *testing.T) {
	dir := t.TempDir()

	manPath := filepath.Join(dir, "manuscrito.md")
	manTexto := "Fuente A: doi:10.1000/xyz\nFuente B: doi:10.1000/xyz\n"
	if err := os.WriteFile(manPath, []byte(manTexto), 0o600); err != nil {
		t.Fatal(err)
	}

	xrefPath := filepath.Join(dir, "libro.md")
	xrefTexto := "Como muestra la Figura 4.2, el proceso funciona.\n"
	if err := os.WriteFile(xrefPath, []byte(xrefTexto), 0o600); err != nil {
		t.Fatal(err)
	}

	cases := []struct {
		cmd  string
		rest []string
		want string
	}{
		{"labores-evaluar", []string{"aspersion", "2026-12-26", "0", "0.1", "5", "24"}, "puntaje"},
		{"linderos-distancia", []string{"4.26", "-75.93", "4.27", "-75.93"}, "m | rumbo"},
		{"lluvia-deficit", []string{"40", "100", "23"}, "-60.0%"},
		{"manuscrito-auditar", []string{manPath}, "doi-duplicado"},
		{"muestreo-proporcion", []string{"0.5", "0.05", "0.95", "4000"}, "muestras"},
		{"poscosecha-secado", []string{"100", "50", "11"}, "kg"},
		{"xref-auditar", []string{xrefPath}, "citada-no-definida"},
		{"ocr-estado", nil, "OCR"},
		{"optimizacion-anomalias", []string{"10", "10.1", "9.9", "10.2", "9.8", "50"}, "1 anomalías"},
	}

	for _, tc := range cases {
		out, ok, err := runLote08(tc.cmd, tc.rest)
		if !ok {
			t.Fatalf("runLote08(%q, %v): ok=false, want true", tc.cmd, tc.rest)
		}
		if err != nil {
			t.Fatalf("runLote08(%q, %v) error: %v", tc.cmd, tc.rest, err)
		}
		if !strings.Contains(out, tc.want) {
			t.Fatalf("runLote08(%q, %v) = %q, want substring %q", tc.cmd, tc.rest, out, tc.want)
		}
	}

	if out, ok, err := runLote08("comando-inexistente-lote08", nil); ok || err != nil || out != "" {
		t.Fatalf("unknown cmd = (%q, %v, %v), want (\"\", false, nil)", out, ok, err)
	}
	if !strings.Contains(helpLote08, "chase modulos labores-evaluar") {
		t.Fatalf("helpLote08 missing command listing: %q", helpLote08)
	}
}
