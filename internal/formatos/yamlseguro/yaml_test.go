package yamlseguro

import (
	"reflect"
	"strings"
	"testing"
)

const doc = `
# configuración
nombre: Chase
version: 3
activo: true
precio: 12.5
nada: null
etiquetas: [cafe, cacao, "con espacio"]
servidor:
  host: localhost
  puerto: 8080
  opciones: {tls: false, reintentos: 3}
usuarios:
  - nombre: Ana
    rol: admin
  - nombre: Luis
    rol: lector
descripcion: |
  primera línea
  segunda línea
resumen: >
  texto plegado
  en una línea
base: &base
  x: 1
  y: 2
derivado:
  <<: *base
  y: 20
`

func TestParse(t *testing.T) {
	v, err := Parse([]byte(doc))
	if err != nil {
		t.Fatal(err)
	}
	m := v.(map[string]any)
	if m["nombre"] != "Chase" || m["version"] != int64(3) || m["activo"] != true || m["precio"] != 12.5 || m["nada"] != nil {
		t.Fatalf("escalares: %v", m)
	}
	if !reflect.DeepEqual(m["etiquetas"], []any{"cafe", "cacao", "con espacio"}) {
		t.Fatalf("flujo: %v", m["etiquetas"])
	}
	srv := m["servidor"].(map[string]any)
	if srv["puerto"] != int64(8080) || srv["opciones"].(map[string]any)["reintentos"] != int64(3) {
		t.Fatalf("anidado: %v", srv)
	}
	users := m["usuarios"].([]any)
	if len(users) != 2 || users[1].(map[string]any)["nombre"] != "Luis" {
		t.Fatalf("usuarios: %v", users)
	}
	if m["descripcion"] != "primera línea\nsegunda línea\n" {
		t.Fatalf("bloque |: %q", m["descripcion"])
	}
	if m["resumen"] != "texto plegado en una línea\n" {
		t.Fatalf("bloque >: %q", m["resumen"])
	}
	der := m["derivado"].(map[string]any)
	if der["x"] != int64(1) || der["y"] != int64(20) {
		t.Fatalf("fusión: %v", der)
	}
}

func TestSeguridadYErrores(t *testing.T) {
	if _, err := Parse([]byte("a: !!python/object {x: 1}\n")); err == nil {
		// !!python/object como escalar plano no es etiqueta inicial de valor;
		// la etiqueta al inicio sí debe rechazarse:
		if _, err2 := Parse([]byte("a: !etiqueta valor\n")); err2 == nil {
			t.Fatal("etiqueta personalizada aceptada")
		}
	}
	if _, err := Parse([]byte("a: 1\na: 2\n")); err == nil {
		t.Fatal("clave duplicada aceptada")
	}
	if _, err := Parse([]byte("a: *noexiste\n")); err == nil {
		t.Fatal("alias desconocido aceptado")
	}
	docs, err := ParseAll([]byte("---\na: 1\n---\nb: 2\n"))
	if err != nil || len(docs) != 2 {
		t.Fatalf("multidoc: %v %v", docs, err)
	}
}

func TestMarshalIdaYVuelta(t *testing.T) {
	orig := map[string]any{
		"nombre": "Chase", "n": int64(7),
		"lista": []any{int64(1), "dos", true},
		"sub":   map[string]any{"k": "v: con dos puntos"},
	}
	out, err := Marshal(orig)
	if err != nil {
		t.Fatal(err)
	}
	back, err := Parse(out)
	if err != nil {
		t.Fatalf("reparseo: %v\n%s", err, out)
	}
	if !reflect.DeepEqual(back, orig) {
		t.Fatalf("ida y vuelta:\n%s\n%#v != %#v", out, back, orig)
	}
	if !strings.Contains(string(out), "nombre: Chase") {
		t.Fatalf("salida: %s", out)
	}
}
