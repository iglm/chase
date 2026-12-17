package desktop

import (
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/iglm/chase/internal/agent"
)

// Primer éxito: la UI existente abre en modo local sin clave como
// opción recomendada por defecto, con tres botones que producen un
// resultado real (dosis, cuentas, preguntar), el selector de
// proveedores colapsado en «Avanzado» y salida con saltar/atrás.
func TestPrimerExitoSinClave(t *testing.T) {
	a, err := agent.New(t.TempDir(), t.TempDir()+"/ledger.jsonl")
	if err != nil {
		t.Fatal(err)
	}
	if a.Client != nil {
		a.Client.APIKey = "" // sin clave: el modo local debe bastar
	}
	s := New(a)
	rec := httptest.NewRecorder()
	s.Handler().ServeHTTP(rec, testReq("GET", "/?token="+s.Token, nil))
	if rec.Code != 200 {
		t.Fatal(rec.Code)
	}
	body := rec.Body.String()
	for _, want := range []string{
		`id="primerExito"`, `id="primerPaso1"`, `id="primerPaso2"`,
		"Empieza ya, sin clave", "recomendado · por defecto", "modo local",
		`id="primerDosis"`, "Calcular una dosis",
		`id="primerCuentas"`, "Hacer cuentas",
		`id="primerPreguntar"`, "Preguntar algo",
		`id="primerAvanzado"`, `id="primerAtras"`, "← Atrás",
		`id="primerSaltar"`, `id="primerSaltar2"`, "Saltar por ahora",
		`id="btnPrimerExito"`, "chase-primer-exito",
		// Proveedores en avanzado colapsado, nunca abiertos por defecto.
		`<details id="avanzadoProveedor">`,
		"Avanzado: proveedor y modelo (opcional)",
		`id="selProveedor"`, `id="selModelo"`,
		// Las dosis y cuentas de los botones, tal como se envían.
		"1250 plantas a 80 gramos por planta, ¿cuántas arrobas son?",
		"cuánto es 14 * 180000",
	} {
		if !strings.Contains(body, want) {
			t.Fatalf("primer éxito sin %q", want)
		}
	}
	if strings.Contains(body, `<details id="avanzadoProveedor" open`) {
		t.Fatal("avanzado de proveedores abierto por defecto")
	}
	// El paso avanzado nace oculto y el local visible: el defecto es
	// el modo local recomendado, no el proveedor.
	if !strings.Contains(body, `<div id="primerPaso2" hidden>`) {
		t.Fatal("paso avanzado visible por defecto")
	}
	if strings.Contains(body, `<div id="primerPaso1" hidden>`) {
		t.Fatal("paso local oculto por defecto")
	}

	// Los dos botones de cálculo responden de verdad sin clave y a
	// 0 tokens: primer éxito real, no una maqueta.
	for msg, want := range map[string]string{
		"1250 plantas a 80 gramos por planta, ¿cuántas arrobas son?": "8 arrobas",
		"cuánto es 14 * 180000": "2.520.000",
	} {
		rep, err := a.Answer(msg, false)
		if err != nil {
			t.Fatalf("%q: %v", msg, err)
		}
		if !strings.Contains(rep.Text, want) {
			t.Fatalf("%q: falta %q en %q", msg, want, rep.Text)
		}
		if rep.Input != 0 || rep.Output != 0 {
			t.Fatalf("%q gastó tokens sin clave: %d+%d (%s)", msg, rep.Input, rep.Output, rep.Route)
		}
	}
}
