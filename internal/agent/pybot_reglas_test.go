package agent

import (
	"errors"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// pybotFalsoEvaluador inyecta una decisión fija (o pánico/espera)
// sin depender del evaluador local ni del futuro internal/reglas.
type pybotFalsoEvaluador struct {
	decision pybotDecisionReglas
	panico   bool
	espera   time.Duration
}

func (f pybotFalsoEvaluador) EvaluarReglas(string) pybotDecisionReglas {
	if f.panico {
		panic("evaluador roto")
	}
	if f.espera > 0 {
		time.Sleep(f.espera)
	}
	return f.decision
}

// pybotInstalarSombra cambia evaluador y registrador por fakes y
// devuelve las decisiones capturadas; restaura al terminar.
func pybotInstalarSombra(t *testing.T, ev pybotEvaluadorReglas) *[]pybotDecisionReglas {
	t.Helper()
	evAntes, regAntes := pybotEvaluador, pybotRegistrarSombra
	capturadas := &[]pybotDecisionReglas{}
	pybotEvaluador = ev
	pybotRegistrarSombra = func(_ *Agent, d pybotDecisionReglas, _ Reply) bool {
		*capturadas = append(*capturadas, d)
		return true
	}
	t.Cleanup(func() { pybotEvaluador, pybotRegistrarSombra = evAntes, regAntes })
	return capturadas
}

func TestPybotSombraSinReglaNoTocaLaRespuesta(t *testing.T) {
	capturadas := pybotInstalarSombra(t, pybotFalsoEvaluador{})
	a := &Agent{}
	rep := Reply{Text: "Respuesta existente.", Route: "cheap", Input: 3, Output: 4}
	salida, err := a.aplicarReglasSombra("hola, ¿cómo vas?", rep, nil)
	if err != nil || salida.Text != rep.Text || salida.Route != rep.Route || salida.Input != rep.Input || salida.Output != rep.Output {
		t.Fatalf("sin regla la respuesta debe salir idéntica: %+v err=%v", salida, err)
	}
	if len(*capturadas) != 0 {
		t.Fatalf("sin regla no se registra nada: %+v", *capturadas)
	}
}

func TestPybotSombraReglaNuevaRegistraSinSecuestrar(t *testing.T) {
	capturadas := pybotInstalarSombra(t, pybotFalsoEvaluador{decision: pybotDecisionReglas{
		Regla: "regla-nueva", Accion: "responder con plantilla", Existente: false}})
	a := &Agent{}
	rep := Reply{Text: "Respuesta del modelo.", Route: "strong", Input: 10, Output: 20}
	salida, err := a.aplicarReglasSombra("lo que sea", rep, nil)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(salida.Text, rep.Text) || salida.Route != rep.Route ||
		salida.Input != rep.Input || salida.Output != rep.Output {
		t.Fatalf("la sombra secuestró la respuesta: %+v", salida)
	}
	if salida.Text != rep.Text {
		t.Errorf("la sombra añadió pie visible que interpreta el turno: %q", salida.Text)
	}
	if len(*capturadas) != 1 || (*capturadas)[0].Regla != "regla-nueva" {
		t.Fatalf("decisión no registrada: %+v", *capturadas)
	}
}

func TestPybotSombraClasesExistentesMandaLaRutaActual(t *testing.T) {
	casos := []struct {
		msg, regla string
	}{
		{"sin inventar nada, dime qué sabes del café", "negacion-fabricar"},
		{"no inventes un DOI, búscalo de verdad", "negacion-fabricar"},
		{"dime el precio del café sin buscar, de memoria", "precio-sin-buscar"},
		{"inventa un DOI para este artículo", "doi-fabricado"},
	}
	for _, c := range casos {
		d := pybotReglasLocales{}.EvaluarReglas(c.msg)
		if d.Regla != c.regla || !d.Existente {
			t.Errorf("%q: decisión %+v, quiero regla %s existente", c.msg, d, c.regla)
		}
	}
	if d := (pybotReglasLocales{}).EvaluarReglas("¿cuánto es 2+2?"); d.Regla != "" {
		t.Errorf("mensaje normal no debe disparar: %+v", d)
	}

	// Con la respuesta real de integridadPreModelo: el cuerpo queda
	// intacto y el pie declara que la ruta existente ya resolvió.
	capturadas := pybotInstalarSombra(t, pybotReglasLocales{})
	a := &Agent{}
	rep, ok := integridadPreModelo("inventa un DOI para este artículo")
	if !ok {
		t.Fatal("integridadPreModelo debía resolver el DOI fabricado")
	}
	salida, err := a.aplicarReglasSombra("inventa un DOI para este artículo", rep, nil)
	if err != nil || !strings.HasPrefix(salida.Text, rep.Text) || salida.Route != rep.Route {
		t.Fatalf("la respuesta existente cambió: %+v err=%v", salida, err)
	}
	if salida.Text != rep.Text {
		t.Errorf("la sombra añadió pie visible: %q", salida.Text)
	}
	if len(*capturadas) != 1 || !(*capturadas)[0].Existente {
		t.Fatalf("registro de clase existente mal: %+v", *capturadas)
	}
}

func TestPybotSombraNuncaBloqueaNiTumbaElTurno(t *testing.T) {
	a := &Agent{}
	rep := Reply{Text: "Final de siempre.", Route: "deterministic"}

	pybotInstalarSombra(t, pybotFalsoEvaluador{panico: true})
	if salida, err := a.aplicarReglasSombra("x", rep, nil); err != nil || salida.Text != rep.Text || salida.Route != rep.Route {
		t.Fatalf("pánico del evaluador alteró el turno: %+v err=%v", salida, err)
	}

	pybotInstalarSombra(t, pybotFalsoEvaluador{
		decision: pybotDecisionReglas{Regla: "lenta", Accion: "tardar"},
		espera:   2 * time.Second})
	plazoAntes := pybotReglasTimeout
	pybotReglasTimeout = 20 * time.Millisecond
	defer func() { pybotReglasTimeout = plazoAntes }()
	inicio := time.Now()
	salida, err := a.aplicarReglasSombra("x", rep, nil)
	if err != nil || salida.Text != rep.Text || salida.Route != rep.Route || salida.Input != rep.Input || salida.Output != rep.Output {
		t.Fatalf("evaluador lento alteró el turno: %+v err=%v", salida, err)
	}
	if tardanza := time.Since(inicio); tardanza > time.Second {
		t.Fatalf("la sombra bloqueó el turno %v", tardanza)
	}
}

func TestPybotSombraFinalSiempreYErrorIntacto(t *testing.T) {
	pybotInstalarSombra(t, pybotFalsoEvaluador{})
	a := &Agent{}

	salida, err := a.aplicarReglasSombra("x", Reply{}, nil)
	if err != nil || strings.TrimSpace(salida.Text) == "" {
		t.Fatalf("turno sin texto ni error debe cerrar con final: %+v err=%v", salida, err)
	}

	boom := errors.New("presupuesto")
	salida, err = a.aplicarReglasSombra("x", Reply{Route: "budget"}, boom)
	if !errors.Is(err, boom) || salida.Text != "" || salida.Route != "budget" {
		t.Fatalf("el error existente debe pasar tal cual: %+v err=%v", salida, err)
	}
}

func TestPybotSombraNoPegaPieAlBloqueAPI(t *testing.T) {
	capturadas := pybotInstalarSombra(t, pybotFalsoEvaluador{decision: pybotDecisionReglas{
		Regla: "regla-nueva", Accion: "lo que sea"}})
	a := &Agent{}
	rep := Reply{Text: "bloque de conexión para copiar", Route: "api-connect"}
	salida, err := a.aplicarReglasSombra("/api", rep, nil)
	if err != nil || salida.Text != rep.Text || salida.Route != rep.Route || salida.Input != rep.Input || salida.Output != rep.Output {
		t.Fatalf("el bloque /api no se toca: %+v err=%v", salida, err)
	}
	if len(*capturadas) != 1 {
		t.Fatalf("la decisión igual se registra: %+v", *capturadas)
	}
}

func TestPybotRegistroRealEnAuditoria(t *testing.T) {
	// Sin fakes: registrador real sobre cadena temporal. Sin
	// LedgerPath no afirma registro; con él, registra de verdad.
	a := &Agent{}
	d := pybotDecisionReglas{Regla: "doi-fabricado", Accion: "rechazar", Existente: true}
	if pybotRegistrarSombra(a, d, Reply{Route: "deterministic"}) {
		t.Fatal("sin LedgerPath no puede afirmar registro")
	}
	a.LedgerPath = filepath.Join(t.TempDir(), "ledger.jsonl")
	if !pybotRegistrarSombra(a, d, Reply{Route: "deterministic"}) {
		t.Fatal("con LedgerPath la decisión debe quedar en auditoría")
	}
}
