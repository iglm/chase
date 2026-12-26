package modulos

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/iglm/chase/internal/datosgis/parquetarrow"
	"github.com/iglm/chase/internal/documentos/office"
)

func TestLote03(t *testing.T) {
	dir := t.TempDir()

	// Fixture .parquet
	tabla := &parquetarrow.Tabla{
		NumFilas:  2,
		CreadoPor: "chase-test",
		Version:   1,
		Columnas: []parquetarrow.Columna{
			{Nombre: "lote", Tipo: parquetarrow.ByteArray, Valores: []any{"A", "B"}},
			{Nombre: "kilos", Tipo: parquetarrow.Double, Valores: []any{12.5, 7.5}},
		},
	}
	pqBytes, err := parquetarrow.EscribirParquet(tabla)
	if err != nil {
		t.Fatalf("EscribirParquet: %v", err)
	}
	pqPath := filepath.Join(dir, "datos.parquet")
	if err := os.WriteFile(pqPath, pqBytes, 0o600); err != nil {
		t.Fatal(err)
	}

	// Fixture minimal valid .wasm (magic + version 1)
	wasmPath := filepath.Join(dir, "mod.wasm")
	wasmBytes := []byte{0x00, 0x61, 0x73, 0x6d, 0x01, 0x00, 0x00, 0x00}
	if err := os.WriteFile(wasmPath, wasmBytes, 0o600); err != nil {
		t.Fatal(err)
	}

	// Fixture Colombian CSV
	csvPath := filepath.Join(dir, "cosecha.csv")
	csvData := "lote;kilos\nA;1.240,5\nB;10,5\nC;n/a\n"
	if err := os.WriteFile(csvPath, []byte(csvData), 0o600); err != nil {
		t.Fatal(err)
	}

	// Fixture Tesseract TSV
	tsvPath := filepath.Join(dir, "ocr.tsv")
	tsvData := strings.Join([]string{
		"level\tpage_num\tblock_num\tpar_num\tline_num\tword_num\tleft\ttop\twidth\theight\tconf\ttext",
		"1\t1\t0\t0\t0\t0\t0\t0\t800\t600\t-1\t",
		"5\t1\t1\t1\t1\t1\t10\t20\t40\t12\t95.0\tHola",
		"5\t1\t1\t1\t1\t2\t55\t20\t45\t12\t90.0\tChase",
	}, "\n")
	if err := os.WriteFile(tsvPath, []byte(tsvData), 0o600); err != nil {
		t.Fatal(err)
	}

	// Fixture .xlsx
	var xlsxBuf bytes.Buffer
	libro := office.LibroExcel{
		Hojas: []office.HojaExcel{
			{
				Nombre: "Resumen",
				Filas: [][]any{
					{"Lote", "Kilos"},
					{"A", 125.5},
				},
			},
		},
	}
	if err := office.EscribirExcel(&xlsxBuf, libro); err != nil {
		t.Fatalf("EscribirExcel: %v", err)
	}
	xlsxPath := filepath.Join(dir, "resumen.xlsx")
	if err := os.WriteFile(xlsxPath, xlsxBuf.Bytes(), 0o600); err != nil {
		t.Fatal(err)
	}

	cases := []struct {
		cmd  string
		rest []string
		want string
	}{
		{"editorial-chequear", []string{"10", "hola", "mundo"}, "palabras"},
		{"espacio-demo", []string{"finca", "ana", "nota", "riego activo"}, "riego activo"},
		{"georaster-ndvi", []string{"0.8,0.6", "0.2,0.2"}, "0.6000"},
		{"parquet-info", []string{pqPath}, "Filas: 2"},
		{"pdftable-numero", []string{"1.234,56"}, "1234.5600"},
		{"wasm-analizar", []string{wasmPath}, "Exportaciones: 0"},
		{"docdata-csv", []string{"1", csvPath}, "1251"},
		{"ocr-tsv", []string{tsvPath}, "Hola Chase"},
		{"office-leer-xlsx", []string{xlsxPath}, "Resumen (2 filas)"},
	}

	for _, tc := range cases {
		out, ok, err := runLote03(tc.cmd, tc.rest)
		if !ok {
			t.Fatalf("runLote03(%q, %v): expected ok=true, got false", tc.cmd, tc.rest)
		}
		if err != nil {
			t.Fatalf("runLote03(%q, %v) error: %v", tc.cmd, tc.rest, err)
		}
		if !strings.Contains(out, tc.want) {
			t.Fatalf("runLote03(%q, %v) = %q, want substring %q", tc.cmd, tc.rest, out, tc.want)
		}
	}

	// Unknown command should return ok=false, err=nil
	if out, ok, err := runLote03("no-existe-lote03", nil); ok || err != nil || out != "" {
		t.Fatalf("expected (\"\", false, nil) for unknown cmd, got (%q, %v, %v)", out, ok, err)
	}

	// Help text should list all commands
	for _, tc := range cases {
		if !strings.Contains(helpLote03, tc.cmd) {
			t.Fatalf("helpLote03 missing command %q", tc.cmd)
		}
	}
}
