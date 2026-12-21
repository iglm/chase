package jsonschema

import "testing"

func TestValidoEInvalido(t *testing.T) {
	schema := []byte(`{
		"type":"object","required":["nombre","edad"],
		"properties":{
			"nombre":{"type":"string","minLength":2},
			"edad":{"type":"integer","minimum":0,"maximum":120},
			"correo":{"type":"string","format":"email"},
			"rol":{"enum":["admin","lector"]},
			"etiquetas":{"type":"array","items":{"type":"string"},"uniqueItems":true}
		},
		"additionalProperties":false}`)
	ok := []byte(`{"nombre":"Ana","edad":30,"correo":"ana@ejemplo.co","rol":"admin","etiquetas":["a","b"]}`)
	errs, err := ValidateJSON(schema, ok)
	if err != nil || len(errs) != 0 {
		t.Fatalf("válido rechazado: %v %v", errs, err)
	}
	bad := []byte(`{"nombre":"A","edad":200,"correo":"no-es-correo","rol":"jefe","extra":1,"etiquetas":["a","a"]}`)
	errs, _ = ValidateJSON(schema, bad)
	if len(errs) != 6 {
		t.Fatalf("esperaba 6 errores, hubo %d: %v", len(errs), errs)
	}
}

func TestCombinadoresYRef(t *testing.T) {
	schema := []byte(`{"$defs":{"pos":{"type":"number","exclusiveMinimum":0}},
		"type":"object","properties":{"precio":{"$ref":"#/$defs/pos"},
		"codigo":{"anyOf":[{"type":"string","pattern":"^[A-Z]{3}$"},{"type":"integer"}]},
		"nivel":{"oneOf":[{"type":"integer","minimum":1,"maximum":5},{"type":"string"}]},
		"prohibido":{"not":{"const":"x"}}}}`)
	errs, _ := ValidateJSON(schema, []byte(`{"precio":10.5,"codigo":"ABC","nivel":3,"prohibido":"y"}`))
	if len(errs) != 0 {
		t.Fatalf("válido rechazado: %v", errs)
	}
	errs, _ = ValidateJSON(schema, []byte(`{"precio":-1,"codigo":"ab","nivel":9,"prohibido":"x"}`))
	// precio, codigo, nivel (0 de oneOf), prohibido = 4
	if len(errs) != 4 {
		t.Fatalf("esperaba 4, hubo %d: %v", len(errs), errs)
	}
}

func TestFormatosYNumeros(t *testing.T) {
	casos := []struct {
		schema, inst string
		valido       bool
	}{
		{`{"format":"date"}`, `"2026-12-20"`, true},
		{`{"format":"date"}`, `"20/12/2026"`, false},
		{`{"format":"ipv4"}`, `"192.168.1.1"`, true},
		{`{"format":"uuid"}`, `"123e4567-e89b-12d3-a456-426614174000"`, true},
		{`{"multipleOf":0.5}`, `2.5`, true},
		{`{"multipleOf":3}`, `7`, false},
		{`{"type":["string","null"]}`, `null`, true},
		{`{"prefixItems":[{"type":"string"},{"type":"integer"}],"items":false}`, `["a",1]`, true},
		{`{"prefixItems":[{"type":"string"}],"items":false}`, `["a",2]`, false},
		{`{"contains":{"const":5},"minContains":2}`, `[5,1,5]`, true},
		{`{"patternProperties":{"^x-":{"type":"integer"}},"additionalProperties":false}`, `{"x-uno":1}`, true},
		{`{"patternProperties":{"^x-":{"type":"integer"}},"additionalProperties":false}`, `{"y":1}`, false},
	}
	for _, c := range casos {
		errs, err := ValidateJSON([]byte(c.schema), []byte(c.inst))
		if err != nil {
			t.Fatal(err)
		}
		if (len(errs) == 0) != c.valido {
			t.Errorf("%s vs %s: válido=%v esperado %v (%v)", c.schema, c.inst, len(errs) == 0, c.valido, errs)
		}
	}
}
