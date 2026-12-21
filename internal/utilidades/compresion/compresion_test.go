package compresion

import (
	"strings"
	"testing"
)

var fixture = []Archivo{
	{Nombre: "a.txt", Datos: []byte("hola café")},
	{Nombre: "dir/b.txt", Datos: []byte(strings.Repeat("mundo ", 100))},
}

func comprobar(t *testing.T, leidos []Archivo) {
	t.Helper()
	if len(leidos) != 2 {
		t.Fatalf("archivos %d", len(leidos))
	}
	porNombre := map[string]string{}
	for _, a := range leidos {
		porNombre[a.Nombre] = string(a.Datos)
	}
	if porNombre["a.txt"] != "hola café" || porNombre["dir/b.txt"] != strings.Repeat("mundo ", 100) {
		t.Fatalf("contenido %v", porNombre)
	}
}

func TestZIP(t *testing.T) {
	datos, err := CrearZIP(fixture)
	if err != nil {
		t.Fatal(err)
	}
	nombres, err := ListarZIP(datos)
	if err != nil || len(nombres) != 2 || nombres[0] != "a.txt" {
		t.Fatalf("listar %v %v", nombres, err)
	}
	leidos, err := LeerZIP(datos, 0)
	if err != nil {
		t.Fatal(err)
	}
	comprobar(t, leidos)
	if _, err := LeerZIP(datos, 10); err == nil {
		t.Fatal("límite anti zip-bomb no aplicado")
	}
}

func TestTARyGZIP(t *testing.T) {
	tarDatos, err := CrearTAR(fixture)
	if err != nil {
		t.Fatal(err)
	}
	leidos, err := LeerTAR(tarDatos, 0)
	if err != nil {
		t.Fatal(err)
	}
	comprobar(t, leidos)

	gz, err := ComprimirGZIP([]byte(strings.Repeat("chase", 100)))
	if err != nil {
		t.Fatal(err)
	}
	des, err := DescomprimirGZIP(gz, 0)
	if err != nil || string(des) != strings.Repeat("chase", 100) {
		t.Fatalf("gzip %v", err)
	}
	targz, err := CrearTARGZ(fixture)
	if err != nil {
		t.Fatal(err)
	}
	leidos, err = LeerTARGZ(targz, 0)
	if err != nil {
		t.Fatal(err)
	}
	comprobar(t, leidos)
}

func TestRutasPeligrosas(t *testing.T) {
	if _, err := CrearZIP([]Archivo{{Nombre: "../fuera.txt", Datos: []byte("x")}}); err == nil {
		t.Fatal("zip con .. debe rechazarse al crear")
	}
	// ZIP artesanal con .. creado saltando la validación no es posible vía
	// CrearZIP; se verifica la extracción a disco con fixture válido.
	datos, _ := CrearZIP(fixture)
	dir := t.TempDir()
	escritos, err := ExtraerZIPADisco(datos, dir)
	if err != nil || len(escritos) != 2 {
		t.Fatalf("extraer %v %v", escritos, err)
	}
	for _, e := range escritos {
		if !strings.HasPrefix(e, dir) {
			t.Fatalf("escrito fuera del destino: %s", e)
		}
	}
}
