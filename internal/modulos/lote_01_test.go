package modulos

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/iglm/chase/internal/campovivo/gemelo"
)

func TestLote01(t *testing.T) {
	dir := t.TempDir()

	// Fixture for android-audit.
	auditDir := filepath.Join(dir, "android")
	if err := os.MkdirAll(auditDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(auditDir, "a.bin"), []byte("dup"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(auditDir, "b.bin"), []byte("dup"), 0o600); err != nil {
		t.Fatal(err)
	}

	// Fixture for glmm-fit (Poisson, 2 groups).
	glmmPath := filepath.Join(dir, "glmm.json")
	glmmJSON := `{"Y":[1,2,3,4,2,3],"X":[[1],[1],[1],[1],[1],[1]],"Grupo":[0,0,0,1,1,1]}`
	if err := os.WriteFile(glmmPath, []byte(glmmJSON), 0o600); err != nil {
		t.Fatal(err)
	}

	// Fixture for onnx-check (invalid/dummy payload exercises Verificar cleanly).
	onnxPath := filepath.Join(dir, "dummy.onnx")
	onnxBytes := []byte("not-a-real-onnx")
	onnxSum := sha256.Sum256(onnxBytes)
	onnxSHA := hex.EncodeToString(onnxSum[:])
	if err := os.WriteFile(onnxPath, onnxBytes, 0o600); err != nil {
		t.Fatal(err)
	}

	// Fixture for finca-gemelo.
	f := &gemelo.Finca{Nombre: "La Esperanza"}
	if err := f.AgregarLote(gemelo.Lote{ID: "L1", Nombre: "Norte", Finca: "La Esperanza", Cultivo: "cafe", AreaHa: 2.0}); err != nil {
		t.Fatal(err)
	}
	if err := f.AgregarEvento(gemelo.Evento{
		ID:         "E1",
		LoteID:     "L1",
		Tipo:       gemelo.Cosecha,
		Fecha:      time.Date(2026, 5, 1, 8, 0, 0, 0, time.UTC),
		Detalle:    "pase principal",
		CantidadKg: 500,
	}); err != nil {
		t.Fatal(err)
	}
	fincaBytes, err := json.Marshal(f)
	if err != nil {
		t.Fatal(err)
	}
	fincaPath := filepath.Join(dir, "finca.json")
	if err := os.WriteFile(fincaPath, fincaBytes, 0o600); err != nil {
		t.Fatal(err)
	}

	cases := []struct {
		cmd  string
		rest []string
		want string
	}{
		{"android-audit", []string{auditDir}, "1 grupos duplicados"},
		{"cultivo-sim", []string{"120", "16", "28", "5", "2"}, "Rendimiento:"},
		{"glmm-fit", []string{"poisson", glmmPath}, "Sigma:"},
		{"onnx-check", []string{onnxPath, onnxSHA}, onnxSHA},
		{"finca-gemelo", []string{fincaPath, "L1"}, "500.0 kg"},
		{"correo-triaje", []string{"factura:finanzas", "pagos@acme.co", "Factura mayo"}, "finanzas"},
		{"mqtt-len", []string{"128"}, "8001"},
		{"tablero-html", []string{"Produccion", "L1=10", "L2=20"}, "<!DOCTYPE html>"},
		{"traza-nueva", []string{"L1", "La Esperanza", "cosecha mayo", "125.5"}, "CHASE1|L1|La Esperanza|cosecha|"},
		{"vision-hsv", []string{"0", "255", "0"}, "clase=sano"},
	}

	for _, tc := range cases {
		out, ok, err := runLote01(tc.cmd, tc.rest)
		if !ok {
			t.Fatalf("runLote01(%q, %v) returned ok=false", tc.cmd, tc.rest)
		}
		if err != nil {
			t.Fatalf("runLote01(%q, %v) unexpected error: %v", tc.cmd, tc.rest, err)
		}
		if !strings.Contains(out, tc.want) {
			t.Fatalf("runLote01(%q, %v) = %q, want substring %q", tc.cmd, tc.rest, out, tc.want)
		}
	}

	if out, ok, err := runLote01("no-existe-lote01", nil); ok || err != nil || out != "" {
		t.Fatalf("unknown cmd got (%q, %v, %v), want (\"\", false, nil)", out, ok, err)
	}

	if !strings.Contains(helpLote01, "android-audit") || !strings.Contains(helpLote01, "vision-hsv") {
		t.Fatalf("helpLote01 missing expected commands: %q", helpLote01)
	}
}
