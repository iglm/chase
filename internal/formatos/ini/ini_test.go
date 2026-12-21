package ini

import "testing"

const doc = `
[DEFAULT]
base = /srv/chase
reintentos = 3

[servidor]
Host = localhost
puerto = 8080
ruta = %(base)s/datos
activo = yes
nota = primera
	segunda línea

[cliente]
url = http://%(host)s/
`

func TestParse(t *testing.T) {
	f, err := Parse([]byte(doc))
	if err != nil {
		t.Fatal(err)
	}
	if len(f.Sections) != 2 {
		t.Fatalf("secciones: %v", f.Sections)
	}
	if v, _ := f.Get("servidor", "HOST"); v != "localhost" {
		t.Fatalf("host: %q", v)
	}
	if v, _ := f.Get("servidor", "ruta"); v != "/srv/chase/datos" {
		t.Fatalf("interpolación: %q", v)
	}
	if v, _ := f.Get("servidor", "reintentos"); v != "3" {
		t.Fatalf("herencia DEFAULT: %q", v)
	}
	if b, err := f.GetBool("servidor", "activo"); err != nil || !b {
		t.Fatalf("bool: %v %v", b, err)
	}
	if v, _ := f.Get("servidor", "nota"); v != "primera\nsegunda línea" {
		t.Fatalf("continuación: %q", v)
	}
	// %(host)s en cliente: host no está en cliente ni en DEFAULT -> error,
	// igual que configparser.
	if _, err := f.Get("cliente", "url"); err == nil {
		t.Fatal("interpolación sin clave aceptada")
	}
	out := f.Marshal()
	back, err := Parse(out)
	if err != nil {
		t.Fatalf("reparseo: %v\n%s", err, out)
	}
	if v, _ := back.Get("servidor", "ruta"); v != "/srv/chase/datos" {
		t.Fatalf("ida y vuelta: %q", v)
	}
}

func TestErrores(t *testing.T) {
	if _, err := Parse([]byte("[a]\nx=1\nx=2\n")); err == nil {
		t.Fatal("duplicado aceptado")
	}
	if _, err := Parse([]byte("x=1\n")); err == nil {
		t.Fatal("clave fuera de sección aceptada")
	}
	f, _ := Parse([]byte("[a]\nx = %(y)s\ny = %(x)s\n"))
	if _, err := f.Get("a", "x"); err == nil {
		t.Fatal("interpolación circular aceptada")
	}
}
