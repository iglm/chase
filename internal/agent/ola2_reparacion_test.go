package agent

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestStreamingCalcOla2(t *testing.T) {
	rep, ok := streamingCalcAnswer("Un Excel tiene 708 mil filas y cada fila aporta 24 unidades. Sin cargarlo todo en memoria, calcula el total y explica el streaming en una frase.")
	if !ok || !strings.Contains(rep.Text, "16992000") || !strings.Contains(strings.ToLower(rep.Text), "streaming") {
		t.Fatalf("ok=%v %q", ok, rep.Text)
	}
}

func TestHeavyPathsRelativeAndNamedCSV(t *testing.T) {
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "fixtures"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "fixtures", "ventas.csv"), []byte("ciudad,monto\nTunja,10\nTunja,5\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	wd, _ := os.Getwd()
	if err := os.Chdir(dir); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chdir(wd) })
	paths := heavyPaths("Lee el archivo fixtures/ventas.csv y dime la suma de monto para Tunja")
	if len(paths) != 1 || paths[0] != "fixtures/ventas.csv" {
		t.Fatalf("ruta relativa no resuelta: %v", paths)
	}
	named := namedCSVPaths("Del CSV de ventas, calcula promedio, máximo y mínimo de monto")
	if len(named) != 1 {
		t.Fatalf("csv nombrado no resuelto: %v", named)
	}
	ev, err := csvEvidence(paths[0], "suma de monto para la ciudad Tunja")
	if err != nil || !strings.Contains(ev, "Tunja") {
		t.Fatalf("evidencia csv: %v %q", err, ev)
	}
}

func TestCSVEvidenceAbsentCity(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "ventas.csv")
	if err := os.WriteFile(path, []byte("ciudad,monto\nCali,10\nCali,5\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	ev, err := csvEvidence(path, "suma de monto para la ciudad Tunja")
	if err != nil || !strings.Contains(ev, "ciudad=Tunja: 0 filas") || !strings.Contains(ev, "suma monto=0") {
		t.Fatalf("evidencia: %v %q", err, ev)
	}
}

func TestKeyExtractCRLF(t *testing.T) {
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "fixtures"), 0o755); err != nil {
		t.Fatal(err)
	}
	content := "  CLAVE_100 = 100  \r\n  CLAVE_281 = 281  \r\n"
	if err := os.WriteFile(filepath.Join(dir, "fixtures", "texto_sucio_crlf.txt"), []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	wd, _ := os.Getwd()
	if err := os.Chdir(dir); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chdir(wd) })
	rep, ok := keyExtractAnswer("En fixtures/texto_sucio_crlf.txt hay líneas con CRLF y espacios. Extrae el valor asociado a la clave CLAVE_281 sin inventar otros.")
	if !ok || !strings.Contains(rep.Text, "CLAVE_281 = 281") {
		t.Fatalf("ok=%v %q", ok, rep.Text)
	}
	rep, ok = keyExtractAnswer("En fixtures/texto_sucio_crlf.txt hay líneas con CRLF y espacios. Extrae el valor asociado a la clave CLAVE_999 sin inventar otros.")
	if !ok || !strings.Contains(rep.Text, "no aparece") {
		t.Fatalf("ausente: ok=%v %q", ok, rep.Text)
	}
}
