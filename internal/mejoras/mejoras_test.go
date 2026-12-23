package mejoras

import (
	"os"
	"path/filepath"
	"testing"
)

func TestMejoras(t *testing.T) {
	t.Setenv("CHASE_MEJORAS_DIR", t.TempDir())
	r, err := MemoriaAgregar("la finca queda en Sevilla")
	if err != nil || r.ID != 1 {
		t.Fatalf("memoria agregar: %+v %v", r, err)
	}
	if lista, _ := MemoriaListar(); len(lista) != 1 {
		t.Fatal("memoria listar")
	}
	if err := MemoriaBorrar(1); err != nil {
		t.Fatal(err)
	}
	archivo := filepath.Join(t.TempDir(), "nota.txt")
	_ = os.WriteFile(archivo, []byte("original"), 0o644)
	if _, err := Respaldar(archivo); err != nil {
		t.Fatal(err)
	}
	_ = os.WriteFile(archivo, []byte("cambiado"), 0o644)
	if _, err := Deshacer(); err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(archivo); string(b) != "original" {
		t.Fatal("deshacer no restauró")
	}
	if _, err := PlantillaAplicar("finca"); err != nil {
		t.Fatal(err)
	}
	if err := AvisoAgregar("2027-01-07", "cita"); err != nil {
		t.Fatal(err)
	}
	if CostoPesos(1000000, 1000000, 1, 4, 4000) != 20000 {
		t.Fatal("costo")
	}
	if err := ModoFijar("nino"); err != nil || ModoActual() != "nino" {
		t.Fatal("modo")
	}
	zipRuta := filepath.Join(t.TempDir(), "datos.zip")
	if _, err := Exportar(zipRuta); err != nil {
		t.Fatal(err)
	}
	t.Setenv("CHASE_MEJORAS_DIR", t.TempDir())
	if err := Importar(zipRuta); err != nil {
		t.Fatal(err)
	}
	if ModoActual() != "nino" {
		t.Fatal("importar no restauró config")
	}
	if out, err := Run([]string{"mejoras", "offline"}); err != nil || out == "" {
		t.Fatal("offline")
	}
}
