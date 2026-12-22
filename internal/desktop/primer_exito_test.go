package desktop

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/iglm/chase/internal/agent"
)

// Primer éxito, contrato nuevo (poda aprobada por Lucas
// 2026-12-22): la bienvenida «Empieza ya, sin clave» solo se
// inyecta en instalación nueva sin proveedor configurado y sin
// «ya visto» en el servidor. Con proveedor (el caso de Lucas:
// Gemini ya importado) ni siquiera llega en la página, y el
// «ya visto» se persiste en el cerebro, nunca en localStorage
// (que se perdía al cambiar el puerto y la hacía reaparecer).
func TestPrimerExitoSinClave(t *testing.T) {
	cerebro := t.TempDir()
	a, err := agent.New(cerebro, t.TempDir()+"/ledger.jsonl")
	if err != nil {
		t.Fatal(err)
	}
	if a.Client != nil {
		a.Client.APIKey = "" // sin clave: instalación nueva
		a.Client.Provider = "gemini"
	}
	s := New(a)
	pagina := func() string {
		rec := httptest.NewRecorder()
		s.Handler().ServeHTTP(rec, testReq("GET", "/?token="+s.Token, nil))
		if rec.Code != 200 {
			t.Fatal(rec.Code)
		}
		return rec.Body.String()
	}
	body := pagina()
	for _, want := range []string{
		`id="primerExito"`, `id="primerPaso1"`, `id="primerPaso2"`,
		"Empieza ya, sin clave", "recomendado · por defecto", "modo local",
		`id="primerDosis"`, "Calcular una dosis",
		`id="primerCuentas"`, "Hacer cuentas",
		`id="primerPreguntar"`, "Preguntar algo",
		`id="primerAvanzado"`, `id="primerAtras"`, "← Atrás",
		`id="primerSaltar"`, `id="primerSaltar2"`, "Saltar por ahora",
		"/api/primer-exito/visto",
		// Proveedores en avanzado colapsado, nunca abiertos por defecto.
		`<details id="avanzadoProveedor">`,
		"Avanzado: proveedor y modelo (opcional)",
		`id="selProveedor"`, `id="selModelo"`,
		// Las dosis y cuentas de los botones, tal como se envían.
		"calc: 1250*80/12500",
		"calc: 14*180000",
	} {
		if !strings.Contains(body, want) {
			t.Fatalf("primer éxito sin %q", want)
		}
	}
	// Sin botón lateral para reabrirla y sin localStorage: el
	// «ya visto» vive en el servidor.
	for _, banned := range []string{
		`id="btnPrimerExito"`, "chase-primer-exito",
		"PRIMER_EXITO_INICIO", "PRIMER_EXITO_FIN",
	} {
		if strings.Contains(body, banned) {
			t.Fatalf("primer éxito con resto podado %q", banned)
		}
	}
	if strings.Contains(body, `<details id="avanzadoProveedor" open`) {
		t.Fatal("avanzado de proveedores abierto por defecto")
	}
	if !strings.Contains(body, `<div id="primerPaso2" hidden>`) {
		t.Fatal("paso avanzado visible por defecto")
	}
	if strings.Contains(body, `<div id="primerPaso1" hidden>`) {
		t.Fatal("paso local oculto por defecto")
	}

	// Los dos botones de cálculo responden de verdad sin clave y a
	// 0 tokens: primer éxito real, no una maqueta.
	for msg, want := range map[string]string{
		"calc: 1250*80/12500": "8",
		"calc: 14*180000":     "2520000",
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

	// «Ya visto» en el servidor: se persiste en el cerebro y la
	// bienvenida no vuelve, aunque el navegador pierda su origen.
	req := testReq("POST", "/api/primer-exito/visto",
		strings.NewReader(`{"estado":"omitido"}`))
	req.Header.Set("X-Chase-Token", s.Token)
	rec := httptest.NewRecorder()
	s.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("marcar visto: %d %s", rec.Code, rec.Body.String())
	}
	if _, err := os.Stat(filepath.Join(cerebro, ".chase", "primer-exito.json")); err != nil {
		t.Fatalf("ya visto no persistido en el cerebro: %v", err)
	}
	if body := pagina(); strings.Contains(body, "Empieza ya, sin clave") ||
		strings.Contains(body, `id="primerExito"`) {
		t.Fatal("bienvenida reapareció tras el ya visto en servidor")
	}
	// Sin token no se marca nada.
	req = testReq("POST", "/api/primer-exito/visto",
		strings.NewReader(`{"estado":"hecho"}`))
	rec = httptest.NewRecorder()
	s.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("visto sin token: %d, quiero 403", rec.Code)
	}
}

// Regresión del caso exacto de Lucas (2026-12-22, captura): con
// proveedor ya configurado la bienvenida no se inyecta, y el
// estado lo declara para cualquier cliente.
func TestPrimerExitoNoApareceConProveedorConfigurado(t *testing.T) {
	a, err := agent.New(t.TempDir(), t.TempDir()+"/ledger.jsonl")
	if err != nil {
		t.Fatal(err)
	}
	if a.Client == nil {
		t.Fatal("sin cliente de modelo")
	}
	a.Client.Provider = "gemini"
	a.Client.APIKey = "clave-de-prueba"
	s := New(a)
	rec := httptest.NewRecorder()
	s.Handler().ServeHTTP(rec, testReq("GET", "/?token="+s.Token, nil))
	if rec.Code != 200 {
		t.Fatal(rec.Code)
	}
	body := rec.Body.String()
	for _, banned := range []string{
		"Empieza ya, sin clave", `id="primerExito"`, `id="primerDosis"`,
		`id="btnPrimerExito"`,
	} {
		if strings.Contains(body, banned) {
			t.Fatalf("bienvenida inyectada con proveedor configurado: %q", banned)
		}
	}
	// /api/status declara proveedor configurado y ya visto.
	req := testReq("GET", "/api/status", nil)
	req.Header.Set("X-Chase-Token", s.Token)
	rec = httptest.NewRecorder()
	s.Handler().ServeHTTP(rec, req)
	if rec.Code != 200 {
		t.Fatal(rec.Code)
	}
	var st struct {
		ProveedorConfigurado bool `json:"proveedor_configurado"`
		PrimerExitoVisto     bool `json:"primer_exito_visto"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &st); err != nil {
		t.Fatal(err)
	}
	if !st.ProveedorConfigurado {
		t.Fatal("status no declara proveedor_configurado con clave puesta")
	}
}
