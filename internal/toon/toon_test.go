package toon

import (
	"strings"
	"testing"
)

func idaYVuelta(t *testing.T, jsonIn string) string {
	t.Helper()
	tn, err := CodificarJSON([]byte(jsonIn))
	if err != nil {
		t.Fatalf("CodificarJSON(%s): %v", jsonIn, err)
	}
	js, err := DecodificarAJSON(tn)
	if err != nil {
		t.Fatalf("DecodificarAJSON(%q): %v", tn, err)
	}
	if string(js) != jsonIn {
		t.Fatalf("ida y vuelta sin pérdida falló:\n JSON: %s\n TOON:\n%s\n JSON': %s", jsonIn, tn, js)
	}
	return tn
}

func TestClimaEjemploREADME(t *testing.T) {
	// Ejemplo de clima/senderismo del README de TOON.
	jsonIn := `{"context":{"task":"Our favorite hikes together","location":"Boulder","season":"spring_2025"},"friends":["ana","luis","sam"],"hikes":[{"id":1,"name":"Blue Lake Trail","distanceKm":7.5,"elevationGain":320,"companion":"ana","wasSunny":true},{"id":2,"name":"Ridge Overlook","distanceKm":9.2,"elevationGain":540,"companion":"luis","wasSunny":false},{"id":3,"name":"Wildflower Loop","distanceKm":5.1,"elevationGain":180,"companion":"sam","wasSunny":true}]}`
	tn := idaYVuelta(t, jsonIn)
	for _, esperado := range []string{
		"friends[3]: ana,luis,sam",
		"hikes[3]{id,name,distanceKm,elevationGain,companion,wasSunny}:",
		"  1,Blue Lake Trail,7.5,320,ana,true",
	} {
		if !strings.Contains(tn, esperado) {
			t.Errorf("falta %q en:\n%s", esperado, tn)
		}
	}
	v, _ := DesdeJSON([]byte(jsonIn))
	m, err := Medir(v)
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("clima: JSON %d bytes, TOON %d bytes, ahorro %.1f%%", m.BytesJSON, m.BytesTOON, m.AhorroPct)
	if m.BytesTOON >= m.BytesJSON {
		t.Errorf("TOON debería medir menos en el ejemplo tabular: %+v", m)
	}
}

func TestEntornosConClave(t *testing.T) {
	jsonIn := `{"environments":{"dev":{"url":"https://dev.example.com","timeout":30,"retries":2},"prod":{"url":"https://example.com","timeout":10,"retries":5}}}`
	tn := idaYVuelta(t, jsonIn)
	if !strings.Contains(tn, "environments[2:]{url,timeout,retries}:") {
		t.Errorf("falta la forma tabular con clave en:\n%s", tn)
	}
	if !strings.Contains(tn, `  dev: "https://dev.example.com",30,2`) {
		t.Errorf("falta la fila con clave dev en:\n%s", tn)
	}
}

func TestFormas(t *testing.T) {
	casos := []string{
		`{"id":123,"name":"Ada","active":true}`,
		`{"user":{"id":1,"name":"Ada"}}`,
		`{"tags":["admin","ops","dev"],"scores":[95,87,92,88]}`,
		`{"items":[{"sku":"A001","qty":2},{"sku":"B002","qty":1}]}`,
		`{"items":[1,{"a":1},"x"]}`,
		`{"pairs":[[1,2],[3,4]]}`,
		`["x","y","z"]`,
		`{}`,
		`{"items":[]}`,
		`{"a":{},"b":1}`,
		`{"users":{"alice":{"age":30,"city":"Berlin"},"bob":{"age":25,"city":"Oslo"}}}`,
		`{"orders":[{"id":1,"customer":{"name":"Ada","country":"CO"},"total":50},{"id":2,"customer":{"name":"Luis","country":"MX"},"total":75}]}`,
		`{"items":[{"users":[{"id":1,"name":"Ada"},{"id":2,"name":"Bob"}],"status":"active"}]}`,
		`42`,
		`"hola mundo"`,
		`true`,
		`null`,
		`[]`,
		`{"vacio":"","nulo":null,"lista":[null,true,false]}`,
		`{"grande":123456789012345678901234567890,"decimal":1.50,"exp":1e-7}`,
		`{"anidado":{"profundo":{"mas":{"x":[1,{"y":2}]}}}}`,
		`{"mixto":[{"a":1},{"a":1,"b":2}]}`,
		`{"conArreglo":[{"id":1,"tags":["a","b"]},{"id":2,"tags":["c"]}]}`,
	}
	for _, c := range casos {
		idaYVuelta(t, c)
	}
}

func TestGruposAnidadosEncabezado(t *testing.T) {
	tn := idaYVuelta(t, `{"orders":[{"id":1,"customer":{"name":"Ada","country":"CO"},"total":50},{"id":2,"customer":{"name":"Luis","country":"MX"},"total":75}]}`)
	if !strings.Contains(tn, "orders[2]{id,customer{name,country},total}:") {
		t.Errorf("falta el grupo anidado en el encabezado:\n%s", tn)
	}
	if !strings.Contains(tn, "  1,Ada,CO,50") {
		t.Errorf("fila plana incorrecta:\n%s", tn)
	}
}

func TestCitadoSoloCuandoHaceFalta(t *testing.T) {
	casos := []string{
		`{"version":"123","enabled":"true","nada":"null","neg":"-3.14","exp":"1e-6","cero":"05","mas":"+1"}`,
		`{"note":"hello, world","hora":"10:30","comillas":"dijo \"hola\"","barra":"a\\b"}`,
		`{"salto":"línea uno\nlínea dos","tab":"a\tb","retorno":"a\rb"}`,
		`{"espacios":" padded ","vacia":"","guion":"-","guionTexto":"- hola","numeral":"# comentario"}`,
		`{"corchetes":"[1,2]","llaves":"{a:1}","unicode":"Hello 世界 👋","frase":"This has inner spaces"}`,
		`{"clave rara":1,"con.punto":2,"123numerica":3,"":4}`,
		`{"filas":[{"nombre":"Pérez, Juan","nota":"a: b"},{"nombre":"Ana","nota":"sin nota"}]}`,
	}
	for _, c := range casos {
		idaYVuelta(t, c)
	}
	tn, _ := CodificarJSON([]byte(`{"message":"Hello 世界 👋","note":"This has inner spaces","version":"123"}`))
	if strings.Contains(tn, `"Hello`) || strings.Contains(tn, `"This`) {
		t.Errorf("citó de más:\n%s", tn)
	}
	if !strings.Contains(tn, `version: "123"`) {
		t.Errorf("no citó la cadena que parece número:\n%s", tn)
	}
}

func TestDecodificarFormasDeLaEspecificacion(t *testing.T) {
	casos := map[string]string{
		"users[2:]{age,city}:\n  alice: 30,Berlin\n  bob: 25,Oslo": `{"users":{"alice":{"age":30,"city":"Berlin"},"bob":{"age":25,"city":"Oslo"}}}`,
		"items[2|]{id|name}:\n  1|Ada\n  2|Bob":                    `{"items":[{"id":1,"name":"Ada"},{"id":2,"name":"Bob"}]}`,
		"# comentario\nhost: example.com":                          `{"host":"example.com"}`,
		"[3]: x,y,z":                                               `["x","y","z"]`,
		"items: []":                                                `{"items":[]}`,
		"":                                                         `{}`,
		"items[1]:\n  - users[2]{id,name}:\n      1,Ada\n      2,Bob\n    status: active": `{"items":[{"users":[{"id":1,"name":"Ada"},{"id":2,"name":"Bob"}],"status":"active"}]}`,
	}
	for tn, esperado := range casos {
		js, err := DecodificarAJSON(tn)
		if err != nil {
			t.Errorf("Decodificar(%q): %v", tn, err)
			continue
		}
		if string(js) != esperado {
			t.Errorf("Decodificar(%q) = %s, esperaba %s", tn, js, esperado)
		}
	}
}

func TestDecodificarEstricto(t *testing.T) {
	for _, tn := range []string{
		"items[3]{id,qty}:\n  1,5\n  2,3", // faltan filas
		"items[1]{id,qty}:\n  1",          // fila corta
		"items[1]{id}:\n  1,2",            // fila ancha
		"tags[3]: a,b",                    // inline corto
		"nombre: \"sin cerrar",            // cita abierta
		"nombre: \"escape \\x malo\"",     // escape inválido
		"items[2]:\n  - 1",                // falta ítem
	} {
		if _, err := Decodificar(tn); err == nil {
			t.Errorf("Decodificar(%q) debería fallar en modo estricto", tn)
		}
	}
}

func TestParaPromptSoloSiMideMenos(t *testing.T) {
	tabular, _ := DesdeJSON([]byte(`{"precios":[{"producto":"cafe","precio":18000},{"producto":"cacao","precio":12000},{"producto":"aguacate","precio":4500}]}`))
	salida, usoTOON, err := ParaPrompt(tabular)
	if err != nil || !usoTOON {
		t.Fatalf("tabular debería ir en TOON: uso=%v err=%v salida=%s", usoTOON, err, salida)
	}
	simple, _ := DesdeJSON([]byte(`[1]`))
	salida, usoTOON, err = ParaPrompt(simple)
	if err != nil || usoTOON || salida != `[1]` {
		t.Fatalf("lo simple debería quedar JSON: uso=%v salida=%s err=%v", usoTOON, salida, err)
	}
}

func TestMedicionesCasosChase(t *testing.T) {
	// Casos reales de Chase medidos en bytes: tabla de precios,
	// gestión (contabilidad) y diagnóstico de equipo. Las cifras
	// se registran en el log de la prueba y en la documentación;
	// no se afirma ningún porcentaje ajeno.
	casos := map[string]string{
		"precios":     `{"precios":[{"producto":"cafe pergamino","unidad":"arroba","precio_cop":185000,"fuente":"FNC","fecha":"2026-12-22"},{"producto":"cacao","unidad":"kilo","precio_cop":24500,"fuente":"mercado local","fecha":"2026-12-22"},{"producto":"aguacate hass","unidad":"kilo","precio_cop":6800,"fuente":"mercado local","fecha":"2026-12-22"},{"producto":"platano","unidad":"racimo","precio_cop":32000,"fuente":"plaza Sevilla","fecha":"2026-12-22"},{"producto":"panela","unidad":"carga","precio_cop":210000,"fuente":"plaza Sevilla","fecha":"2026-12-22"}]}`,
		"gestion":     `{"movimientos":[{"fecha":"2026-12-01","concepto":"venta cafe","tipo":"ingreso","valor_cop":1850000},{"fecha":"2026-12-03","concepto":"fertilizante","tipo":"gasto","valor_cop":420000},{"fecha":"2026-12-05","concepto":"jornal recoleccion","tipo":"gasto","valor_cop":360000},{"fecha":"2026-12-10","concepto":"venta cacao","tipo":"ingreso","valor_cop":735000},{"fecha":"2026-12-15","concepto":"transporte","tipo":"gasto","valor_cop":150000},{"fecha":"2026-12-20","concepto":"venta platano","tipo":"ingreso","valor_cop":256000}]}`,
		"diagnostico": `{"servicios":[{"nombre":"chase","estado":"active","memoria_mb":84,"reinicios":0},{"nombre":"chase-telegram","estado":"active","memoria_mb":61,"reinicios":1},{"nombre":"chase-web","estado":"active","memoria_mb":47,"reinicios":0},{"nombre":"chase-worker","estado":"active","memoria_mb":39,"reinicios":2}]}`,
	}
	for nombre, js := range casos {
		idaYVuelta(t, js)
		v, _ := DesdeJSON([]byte(js))
		m, err := Medir(v)
		if err != nil {
			t.Fatal(err)
		}
		t.Logf("%s: JSON %d bytes (~%d tokens est.), TOON %d bytes (~%d tokens est.), ahorro %d bytes (%.1f%%)",
			nombre, m.BytesJSON, m.TokensJSON, m.BytesTOON, m.TokensTOON, m.AhorroBytes, m.AhorroPct)
		if m.BytesTOON >= m.BytesJSON {
			t.Errorf("%s: TOON no midió menos (%d >= %d)", nombre, m.BytesTOON, m.BytesJSON)
		}
	}
}

func TestDesdeGo(t *testing.T) {
	v, err := DesdeGo([]map[string]any{
		{"nombre": "cafe", "precio": 185000},
		{"nombre": "cacao", "precio": 24500},
	})
	if err != nil {
		t.Fatal(err)
	}
	tn, err := Codificar(v)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(tn, "[2]{nombre,precio}:") {
		t.Errorf("tabla raíz inesperada:\n%s", tn)
	}
}
