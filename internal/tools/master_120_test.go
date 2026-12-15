package tools

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestAll120ToolsExecuteDeterministically(t *testing.T) {
	cat := MasterCatalog120()
	if len(cat) != 120 {
		t.Fatalf("esperaba 120, hay %d", len(cat))
	}
	seen := map[string]bool{}
	tmp := t.TempDir()
	_ = os.WriteFile(filepath.Join(tmp, "README.md"), []byte("hola"), 0600)
	for i, spec := range cat {
		if spec.ID != i+1 || !spec.ZeroCost || spec.Run == nil {
			t.Fatalf("spec inválida %d %+v", i, spec)
		}
		if seen[spec.Name] {
			t.Fatalf("duplicada %s", spec.Name)
		}
		seen[spec.Name] = true
		payload := strings.TrimSpace(strings.TrimPrefix(spec.Example, spec.Name+":"))
		out, err := spec.Run(payload, tmp)
		if err != nil {
			t.Fatalf("[%03d] %s ejemplo falló: %v", spec.ID, spec.Name, err)
		}
		if strings.TrimSpace(out) == "" {
			t.Fatalf("[%03d] %s salida vacía", spec.ID, spec.Name)
		}
		viaTry, ok := TryMasterCatalog120(spec.Name+": "+payload, tmp)
		if !ok || !strings.Contains(viaTry, "Resultado") {
			t.Fatalf("[%03d] TryMaster120 no despachó %s", spec.ID, spec.Name)
		}
	}
}

func TestMaster120ListAndNoHijack(t *testing.T) {
	out, ok := TryMasterCatalog120("catalogo 120", "")
	if !ok || !strings.Contains(out, "[120] `auditor-politica-seguridad`") {
		t.Fatalf("listado incompleto: %v %s", ok, out)
	}
	if _, ok := TryMaster120("hola, ¿cómo estás?", ""); ok {
		t.Fatal("secuestró conversación normal")
	}
	if _, ok := TryMaster120("herramientas", ""); ok {
		t.Fatal("secuestró herramientas")
	}
	out, ok = TryMasterCatalog120("verificador-permisos-ruta: ../etc/passwd", t.TempDir())
	if !ok || !strings.Contains(out, "Error en `verificador-permisos-ruta`") {
		t.Fatalf("traversal no bloqueado: %s", out)
	}
}
