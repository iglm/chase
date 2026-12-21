package rag

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/iglm/chase/internal/nucleo/almacen"
)

func gestor(t *testing.T) *Gestor {
	t.Helper()
	a, err := almacen.Abrir(filepath.Join(t.TempDir(), "d"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { a.Cerrar() })
	g := NuevoGestor(a)
	g.CrearColeccion(Coleccion{ID: "ana-libros", Dueno: "ana", Nombre: "Libros de Ana"})
	g.CrearColeccion(Coleccion{ID: "luis-notas", Dueno: "luis", Nombre: "Notas de Luis"})
	return g
}

func TestMultiusuarioAisladoPermisosYCita(t *testing.T) {
	g := gestor(t)
	// Colección de libros (una más, como la de Lucas) con DOI y páginas
	_, err := g.IngerirTexto("ana-libros", "ana", "libro-cafe.pdf", "10.5281/zenodo.123", "Café",
		"La roya del café se maneja con sombra.\fEl calcio del suelo importa.")
	if err != nil {
		t.Fatal(err)
	}
	g.IngerirTexto("luis-notas", "luis", "nota.txt", "", "Nota", "La roya es mi secreto de finca.")
	// Web y carpeta
	g.Fetcher = func(url string) (string, string, error) { return "Web", "Broca del café en fruto.", nil }
	if _, err := g.IngerirWeb("ana-libros", "ana", "https://ejemplo.org/broca"); err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "a.md"), []byte("Fertilización del cafetal con potasio."), 0o644)
	os.WriteFile(filepath.Join(dir, "b.bin"), []byte{0, 1}, 0o644)
	arch, _, err := g.IngeerirCarpetaHelper(dir)
	if err != nil || arch != 1 {
		t.Fatalf("carpeta: %d %v", arch, err)
	}
	if err := g.Reconstruir(); err != nil {
		t.Fatal(err)
	}
	// Luis no puede leer la colección de Ana
	if _, err := g.Consultar("ana-libros", "luis", "roya", 5); err == nil {
		t.Fatal("aislamiento roto: luis leyó colección de ana")
	}
	// Ana consulta: cita con DOI/página/fragmento, sin el secreto de Luis
	r, err := g.Consultar("ana-libros", "ana", "roya cafe sombra", 5)
	if err != nil || r.Abstenida || len(r.Citas) == 0 {
		t.Fatalf("consulta: %+v %v", r, err)
	}
	if !strings.Contains(r.Citas[0].String(), "DOI 10.5281/zenodo.123") {
		t.Fatalf("cita sin DOI: %s", r.Citas[0])
	}
	for _, c := range r.Citas {
		if strings.Contains(c.Extracto, "secreto") {
			t.Fatal("mezcla entre usuarios")
		}
	}
	// Compartir como lector: lee pero no ingiere
	g.Compartir("ana-libros", "ana", "luis", RolLector)
	if _, err := g.Consultar("ana-libros", "luis", "roya", 5); err != nil {
		t.Fatal("lector compartido", err)
	}
	if _, err := g.IngerirTexto("ana-libros", "luis", "x", "", "", "roya"); err == nil {
		t.Fatal("lector no debe ingerir")
	}
	// Abstención sin evidencia
	r, err = g.Consultar("ana-libros", "ana", "astrofisica cuantica agujeros negros", 5)
	if err != nil || !r.Abstenida {
		t.Fatalf("debía abstenerse: %+v %v", r, err)
	}
}

// helper para no repetir parámetros en el test
func (g *Gestor) IngeerirCarpetaHelper(dir string) (int, int, error) {
	return g.IngerirCarpeta("ana-libros", "ana", dir, 10)
}
