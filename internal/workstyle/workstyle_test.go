package workstyle

import (
	"strings"
	"testing"
)

func TestRolesSeisEnOrden(t *testing.T) {
	r := Roles()
	if len(r) != 6 || r[0].Name != "Investigación" || r[3].Name != "Oposición" || r[5].Name != "Control de calidad" {
		t.Fatalf("roles inesperados: %+v", r)
	}
}

func TestGateAutorizacionPrevia(t *testing.T) {
	for _, op := range []string{"pago", "publicación", "eliminación", "firma"} {
		if err := CheckGate(op, false); err == nil {
			t.Fatalf("%s sin autorización debió rechazarse", op)
		}
		if err := CheckGate(op, true); err != nil {
			t.Fatalf("%s autorizado debió pasar: %v", op, err)
		}
	}
	if err := CheckGate("lectura", false); err != nil {
		t.Fatalf("lectura no es operación importante: %v", err)
	}
}

func TestScoreExigeDescuentosExplicados(t *testing.T) {
	s := Score{Precision: 82, Utilidad: 88, Originalidad: 76, Exhaustividad: 85}
	if err := s.Validate(); err == nil {
		t.Fatal("descuentos sin explicar debieron fallar")
	}
	s.Descuentos = map[string]string{
		"precisión": "precios sin validar", "utilidad": "falta meta mensual",
		"originalidad": "formato conocido", "exhaustividad": "contrato sin revisar",
	}
	if err := s.Validate(); err != nil {
		t.Fatalf("score válido rechazado: %v", err)
	}
	if s.Average() != 82.75 {
		t.Fatalf("promedio = %v", s.Average())
	}
	if !strings.Contains(s.Render(), "descuento: precios sin validar") {
		t.Fatal("render sin descuento explicado")
	}
	bad := Score{Precision: 101, Utilidad: 100, Originalidad: 100, Exhaustividad: 100}
	if err := bad.Validate(); err == nil {
		t.Fatal("101 debió fallar")
	}
}

func TestReviewDosRondasMinimo(t *testing.T) {
	r := Review{Borrador: "v1", Score: Score{100, 100, 100, 100, nil}}
	if ok, missing := r.ReadyToDeliver(); ok || len(missing) == 0 {
		t.Fatalf("sin rondas no debe entregar: %v %v", ok, missing)
	}
	r.Rondas = []ImprovementRound{{Cambios: []string{"quité piloto"}}, {Cambios: []string{"agregué competencia"}}}
	if ok, missing := r.ReadyToDeliver(); !ok {
		t.Fatalf("con 2 rondas debe entregar: %v", missing)
	}
}

func TestEvidenceSeparada(t *testing.T) {
	out := Evidence{Hechos: []string{"h"}, Supuestos: []string{"s"}}.Render()
	for _, want := range []string{"Hechos verificados", "Supuestos razonables", "Desconocidos", "(ninguno registrado)"} {
		if !strings.Contains(out, want) {
			t.Fatalf("falta %q en:\n%s", want, out)
		}
	}
}

func TestClassifyWorkflow(t *testing.T) {
	got := ClassifyWorkflow([]string{
		"decidir precio con criterio", "recordatorio de seguimiento",
		"responder publicidad", "convertir libro a video", "tarea rara",
	})
	if len(got[Manual]) != 2 || len(got[Automatizar]) != 2 || len(got[Eliminar]) != 1 {
		t.Fatalf("clasificación inesperada: %+v", got)
	}
}

func TestPlanesYResumen(t *testing.T) {
	plan := ComplexTaskPlan("vender el paquete de jornales")
	for _, want := range []string{"Oposición", "2 rondas", "autorización previa", "sin inventar"} {
		if !strings.Contains(plan, want) {
			t.Fatalf("plan sin %q", want)
		}
	}
	v := ValidationPlan7Days("paquete de costos", IncomeProfile{Experiencia: "agronomía"})
	if !strings.Contains(v, "Día 7") || !strings.Contains(v, "2 pagos o 5 compromisos") {
		t.Fatalf("validación incompleta:\n%s", v)
	}
	if len(OppositionQuestions("idea")) < 5 {
		t.Fatal("oposición demasiado corta")
	}
	if !strings.Contains(Summary(), "0 tokens") || !strings.Contains(SystemHint(), "6 roles") {
		t.Fatal("resumen/hint incompletos")
	}
}
