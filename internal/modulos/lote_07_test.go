package modulos

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/iglm/chase/internal/nucleo/respaldo"
)

func TestLote07(t *testing.T) {
	dir := t.TempDir()
	srcDir := filepath.Join(dir, "src")
	if err := os.MkdirAll(srcDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(srcDir, "nota.txt"), []byte("hola respaldo"), 0o600); err != nil {
		t.Fatal(err)
	}
	archivePath := filepath.Join(dir, "backup.tar.gz")
	if _, err := respaldo.Crear(srcDir, archivePath); err != nil {
		t.Fatal(err)
	}

	cases := []struct {
		cmd  string
		rest []string
		want string
	}{
		{"respaldo-probar", []string{archivePath}, "OK: 1 archivos verificados"},
		{"almacen-cobertura", []string{"100", "20"}, "5.00 días de cobertura"},
		{"almacigo-plan", []string{"1000", "10", "2", "0.6", "0.2", "0.2", "0.8", "4000"}, "bolsas=1100"},
		{"cosecha-factor", []string{"500", "100"}, "factor 5.000"},
		{"costos-equilibrio", []string{"6000000", "4000000", "20", "1000000"}, "equilibrio=7.50 cargas/ha"},
		{"diario-parsear", []string{"2026-12-20 | SEV-CAF-03-A | fertilizacion | 4 bulto | urea"}, "SEV-CAF-03-A | fertilizacion | 4 bulto | urea"},
		{"ficha-orcid", []string{"0000-0002-1825-0097"}, "válido"},
		{"fitosanitario-evaluar", []string{"18", "100", "0.10"}, "decision=actuar"},
		{"insumos-bultos", []string{"120", "2.5", "50"}, "6 bultos (sobrante 0.00 kg)"},
	}

	for _, tc := range cases {
		out, ok, err := runLote07(tc.cmd, tc.rest)
		if !ok {
			t.Fatalf("runLote07(%q) returned ok=false", tc.cmd)
		}
		if err != nil {
			t.Fatalf("runLote07(%q, %v) error: %v", tc.cmd, tc.rest, err)
		}
		if !strings.Contains(out, tc.want) {
			t.Fatalf("runLote07(%q, %v) = %q, want substring %q", tc.cmd, tc.rest, out, tc.want)
		}
	}

	if _, ok, err := runLote07("comando-inexistente-lote07", nil); ok || err != nil {
		t.Fatalf("expected (\"\", false, nil) for unknown cmd, got ok=%v err=%v", ok, err)
	}
	if _, ok, err := runLote07("respaldo-probar", nil); !ok || err == nil {
		t.Fatalf("expected validation error for missing arg on respaldo-probar")
	}
}
