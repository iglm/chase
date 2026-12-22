package compresion

import (
	"fmt"
	"strings"
	"testing"
)

func salidaTests() string {
	var b strings.Builder
	for i := 0; i < 120; i++ {
		fmt.Fprintf(&b, "=== RUN   TestCaso%d\n--- PASS: TestCaso%d (0.00s)\n", i, i)
	}
	b.WriteString("=== RUN   TestPrecios\n--- FAIL: TestPrecios (0.01s)\n    precios_test.go:42: esperado 185000, llegó 0\nFAIL\nFAIL\tgithub.com/iglm/chase/internal/precios\t0.123s\n")
	return b.String()
}

func TestComprimirTestsConservaFalloYCodigo(t *testing.T) {
	orig := salidaTests()
	r := Comprimir(orig, "", 1, false)
	if r.Familia != "tests" {
		t.Fatalf("familia = %s", r.Familia)
	}
	if !strings.Contains(r.Texto, "--- FAIL: TestPrecios") || !strings.Contains(r.Texto, "precios_test.go:42") {
		t.Errorf("perdió el fallo o su contexto:\n%s", r.Texto)
	}
	if r.CodigoSalida != 1 || !strings.Contains(r.Texto, "codigo_salida=1") {
		t.Errorf("código de salida no viajó intacto: %+v", r)
	}
	if len(r.Texto) >= len(orig) || !r.Perdida {
		t.Errorf("no comprimió: %d -> %d", len(orig), len(r.Texto))
	}
	t.Logf("tests: %d -> %d bytes (%.1f%% medido)", r.BytesAntes, r.BytesDespues, r.AhorroPct)
}

func TestComprimirGitYLogsYBuild(t *testing.T) {
	var git strings.Builder
	git.WriteString("diff --git a/internal/agent/agent.go b/internal/agent/agent.go\n--- a/internal/agent/agent.go\n+++ b/internal/agent/agent.go\n@@ -10,6 +10,7 @@\n")
	for i := 0; i < 80; i++ {
		fmt.Fprintf(&git, "+linea nueva numero %d con contenido de relleno\n", i)
	}
	git.WriteString(" 1 file changed, 80 insertions(+)\n")
	r := Comprimir(git.String(), "", 0, false)
	if r.Familia != "git" || !strings.Contains(r.Texto, "diff --git") || len(r.Texto) >= git.Len() {
		t.Errorf("git: familia=%s %d->%d\n%s", r.Familia, r.BytesAntes, r.BytesDespues, r.Texto)
	}
	t.Logf("git: %d -> %d bytes (%.1f%% medido)", r.BytesAntes, r.BytesDespues, r.AhorroPct)

	var logs strings.Builder
	for i := 0; i < 100; i++ {
		fmt.Fprintf(&logs, "2026-12-22 10:%02d:%02d INFO peticion atendida en %d ms\n", i%60, i%60, i)
	}
	logs.WriteString("2026-12-22 10:59:00 ERROR no se pudo conectar con el proveedor\n")
	r = Comprimir(logs.String(), "", 0, false)
	if r.Familia != "logs" || !strings.Contains(r.Texto, "ERROR no se pudo conectar") || len(r.Texto) >= logs.Len() {
		t.Errorf("logs: familia=%s %d->%d\n%s", r.Familia, r.BytesAntes, r.BytesDespues, r.Texto)
	}
	t.Logf("logs: %d -> %d bytes (%.1f%% medido)", r.BytesAntes, r.BytesDespues, r.AhorroPct)

	var build strings.Builder
	for i := 0; i < 60; i++ {
		fmt.Fprintf(&build, "compilando paquete %d de 60...\n", i)
	}
	build.WriteString("./main.go:12:3: undefined: precios\nbuild failed\n")
	r = Comprimir(build.String(), "", 2, false)
	if !strings.Contains(r.Texto, "undefined: precios") || r.CodigoSalida != 2 || len(r.Texto) >= build.Len() {
		t.Errorf("build: %+v\n%s", r, r.Texto)
	}
	t.Logf("build: %d -> %d bytes (%.1f%% medido)", r.BytesAntes, r.BytesDespues, r.AhorroPct)
}

func TestComprimirJSONPorTOONSinPerdida(t *testing.T) {
	js := "{\n  \"precios\": [\n    {\"producto\": \"cafe\", \"precio\": 185000},\n    {\"producto\": \"cacao\", \"precio\": 24500},\n    {\"producto\": \"aguacate\", \"precio\": 6800}\n  ]\n}"
	r := Comprimir(js, "", 0, false)
	if r.Familia != "json" || !strings.Contains(r.Texto, "precios[3]{producto,precio}:") {
		t.Errorf("json no pasó por TOON: %+v\n%s", r, r.Texto)
	}
	t.Logf("json: %d -> %d bytes (%.1f%% medido)", r.BytesAntes, r.BytesDespues, r.AhorroPct)
}

func TestNuncaMasGrandeYBypass(t *testing.T) {
	corto := "hola\n"
	if r := Comprimir(corto, "", 0, false); r.Texto != corto || r.Perdida {
		t.Errorf("lo corto no se toca: %+v", r)
	}
	orig := salidaTests()
	if r := Comprimir(orig, "", 1, true); r.Texto != orig {
		t.Errorf("bypass debe devolver el original intacto")
	}
	// Salida sin ruido compresible: queda el original.
	var b strings.Builder
	for i := 0; i < 40; i++ {
		fmt.Fprintf(&b, "linea unica e importante numero %d con texto distinto %d\n", i, i*i)
	}
	r := Comprimir(b.String(), "generico", 0, false)
	if len(r.Texto) > b.Len() {
		t.Errorf("nunca más grande que el original: %d > %d", len(r.Texto), b.Len())
	}
}

func TestOriginalRecuperableYGain(t *testing.T) {
	dir := t.TempDir()
	orig := salidaTests()
	r := ComprimirYGuardar(dir, orig, "", 1)
	if r.Puntero == "" {
		t.Fatal("sin puntero al original")
	}
	recuperado, err := LeerOriginal(dir, r.Puntero)
	if err != nil || recuperado != orig {
		t.Fatalf("original no recuperable íntegro: err=%v igual=%v", err, recuperado == orig)
	}
	if !strings.Contains(r.Texto, "recuperar "+r.Puntero) {
		t.Errorf("el comprimido no declara cómo recuperar:\n%s", r.Texto)
	}
	gain := ResumenGain(dir)
	if !strings.Contains(gain, "solo mediciones propias") || !strings.Contains(gain, "tests") {
		t.Errorf("tablero gain inesperado: %s", gain)
	}
	t.Log(gain)
	if _, err := LeerOriginal(dir, "../fuera"); err == nil {
		t.Error("puntero con traversal debería rechazarse")
	}
}

func TestContextoAislado(t *testing.T) {
	dir := t.TempDir()
	var b strings.Builder
	for i := 0; i < 200; i++ {
		fmt.Fprintf(&b, "linea de relleno %d sin importancia para la consulta\n", i)
	}
	b.WriteString("ERROR el precio del cafe no se pudo leer\n")
	resumen, puntero, err := ResumenAislado(dir, b.String(), "precio cafe")
	if err != nil {
		t.Fatal(err)
	}
	if len(resumen) >= b.Len() {
		t.Errorf("el resumen no es menor: %d >= %d", len(resumen), b.Len())
	}
	if !strings.Contains(resumen, "ERROR el precio del cafe") || !strings.Contains(resumen, puntero) {
		t.Errorf("resumen sin evidencia o sin puntero:\n%s", resumen)
	}
	orig, err := LeerOriginal(dir, puntero)
	if err != nil || orig != b.String() {
		t.Errorf("original del contexto aislado no recuperable: %v", err)
	}
	t.Logf("contexto aislado: %d -> %d bytes (%.1f%% medido)", b.Len(), len(resumen),
		float64(b.Len()-len(resumen))*100/float64(b.Len()))
}

func TestConcisionSoloInterna(t *testing.T) {
	if !strings.Contains(InstruccionConcisionInterna, "nunca telegráfica") ||
		!strings.Contains(InstruccionConcisionInterna, "oraciones completas") {
		t.Errorf("la concisión interna debe proteger la respuesta al usuario: %s", InstruccionConcisionInterna)
	}
}
