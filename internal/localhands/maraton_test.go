package localhands

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Maratón M-205: KnownFolder no debe colapsar rutas con archivo.
func TestMaratonKnownFolderPath(t *testing.T) {
	home := t.TempDir()
	for _, d := range []string{"Descargas", "Downloads", "Documentos"} {
		if err := os.MkdirAll(filepath.Join(home, d), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(home, "Descargas", "notas.txt"), []byte("hola finca"), 0o644); err != nil {
		t.Fatal(err)
	}
	h := &Hands{Home: home, Roots: []string{home}}
	out, err := h.Read("Descargas/notas.txt")
	if err != nil || !strings.Contains(out, "hola finca") {
		t.Fatalf("Read Descargas/notas.txt: %v %s", err, out)
	}
	if p, ok := h.KnownFolder("descargas"); !ok || !strings.HasSuffix(p, "Descargas") {
		t.Fatalf("descargas debe preferir Descargas: %s %v", p, ok)
	}
	if _, ok := h.KnownFolder("documentación"); ok {
		t.Fatal("documentación no es Documentos")
	}
	for _, bad := range []string{"trabajo/.envrc", "trabajo/claves.p12"} {
		if !sensitive(bad) {
			t.Errorf("%s debe ser sensible", bad)
		}
	}
	if _, err := h.Run("cat ../fuera.txt", ""); err == nil {
		t.Fatal("cat fuera de raíz debe rechazarse")
	}
	if _, err := h.Run("./script.sh", ""); err == nil {
		t.Fatal("programa por ruta debe rechazarse")
	}
}
