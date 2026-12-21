package tomlmini

import (
	"reflect"
	"testing"
	"time"
)

const doc = `
# configuración Chase
titulo = "Chase"
version = 3
precio = 12.5
activo = true
hex = 0xFF
grande = 1_000_000
fecha = 2026-12-20
momento = 2026-12-20T10:30:00Z
etiquetas = ["cafe", "cacao"]
punto = {x = 1, y = 2}
literal = 'C:\ruta\archivo'
multi = """
primera
segunda"""

[servidor]
host = "localhost"
puerto = 8080

[servidor.tls]
activo = false

[[usuarios]]
nombre = "Ana"
rol = "admin"

[[usuarios]]
nombre = "Luis"
rol = "lector"
`

func TestParse(t *testing.T) {
	m, err := Parse([]byte(doc))
	if err != nil {
		t.Fatal(err)
	}
	if m["titulo"] != "Chase" || m["version"] != int64(3) || m["precio"] != 12.5 || m["hex"] != int64(255) || m["grande"] != int64(1000000) {
		t.Fatalf("escalares: %v", m)
	}
	if f, ok := m["fecha"].(time.Time); !ok || f.Year() != 2026 || f.Month() != 12 || f.Day() != 20 {
		t.Fatalf("fecha: %v", m["fecha"])
	}
	if m["literal"] != `C:\ruta\archivo` || m["multi"] != "primera\nsegunda" {
		t.Fatalf("cadenas: %q %q", m["literal"], m["multi"])
	}
	srv := m["servidor"].(map[string]any)
	if srv["puerto"] != int64(8080) || srv["tls"].(map[string]any)["activo"] != false {
		t.Fatalf("servidor: %v", srv)
	}
	users := m["usuarios"].([]any)
	if len(users) != 2 || users[0].(map[string]any)["nombre"] != "Ana" {
		t.Fatalf("usuarios: %v", users)
	}
	if !reflect.DeepEqual(m["etiquetas"], []any{"cafe", "cacao"}) {
		t.Fatalf("etiquetas: %v", m["etiquetas"])
	}
}

func TestErroresEIdaYVuelta(t *testing.T) {
	if _, err := Parse([]byte("a = 1\na = 2\n")); err == nil {
		t.Fatal("duplicado aceptado")
	}
	if _, err := Parse([]byte("[t]\na=1\n[t]\nb=2\n")); err == nil {
		t.Fatal("tabla duplicada aceptada")
	}
	m, err := Parse([]byte(doc))
	if err != nil {
		t.Fatal(err)
	}
	out, err := Marshal(m)
	if err != nil {
		t.Fatal(err)
	}
	back, err := Parse(out)
	if err != nil {
		t.Fatalf("reparseo: %v\n%s", err, out)
	}
	if back["titulo"] != "Chase" || back["servidor"].(map[string]any)["puerto"] != int64(8080) {
		t.Fatalf("ida y vuelta: %v", back)
	}
	if len(back["usuarios"].([]any)) != 2 {
		t.Fatalf("usuarios ida y vuelta: %v", back["usuarios"])
	}
}
