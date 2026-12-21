package mcp

import (
	"encoding/json"
	"testing"
)

func TestAllowlistYEsquema(t *testing.T) {
	catalogo, err := ParsearCatalogo([]byte(`{"tools":[
		{"name":"buscar","description":"busca","inputSchema":{"type":"object",
		 "properties":{"q":{"type":"string","minLength":2},"n":{"type":"integer","minimum":1,"maximum":50}},
		 "required":["q"],"additionalProperties":false}},
		{"name":"borrar_todo","description":"peligro","inputSchema":{"type":"object"}}]}`))
	if err != nil || len(catalogo) != 2 {
		t.Fatal(catalogo, err)
	}
	llamadas := 0
	transporte := func(h string, args json.RawMessage) (json.RawMessage, error) {
		llamadas++
		return json.RawMessage(`{"ok":true}`), nil
	}
	c := NuevoCliente(transporte, catalogo, []string{"buscar"})
	if _, err := c.Llamar("borrar_todo", map[string]any{}); err == nil {
		t.Fatal("fuera de allowlist debe bloquearse")
	}
	if _, err := c.Llamar("buscar", map[string]any{"n": 5}); err == nil {
		t.Fatal("falta requerido q")
	}
	if _, err := c.Llamar("buscar", map[string]any{"q": "roya", "n": 999}); err == nil {
		t.Fatal("n sobre máximo")
	}
	if _, err := c.Llamar("buscar", map[string]any{"q": "roya", "extra": 1}); err == nil {
		t.Fatal("campo extra no permitido")
	}
	if llamadas != 0 {
		t.Fatal("el transporte no debe tocarse si la validación falla")
	}
	out, err := c.Llamar("buscar", map[string]any{"q": "roya", "n": 5})
	if err != nil || string(out) != `{"ok":true}` || llamadas != 1 {
		t.Fatal(string(out), err, llamadas)
	}
	if err := ValidarEsquema(map[string]any{"type": "string", "enum": []any{"a", "b"}}, "c"); err == nil {
		t.Fatal("enum")
	}
}
