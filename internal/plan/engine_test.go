package plan

import (
	"os"
	"strings"
	"testing"
	"time"
)

func TestValidateDAGCicloYFaltante(t *testing.T) {
	ciclo := []Step{{Num: 1, DependeDe: []int{2}}, {Num: 2, DependeDe: []int{1}}}
	if err := ValidateDAG(ciclo); err == nil {
		t.Fatal("ciclo A->B->A debe rechazarse")
	}
	if err := ValidateDAG([]Step{{Num: 1, DependeDe: []int{9}}}); err == nil {
		t.Fatal("dependencia inexistente debe rechazarse")
	}
	if err := ValidateDAG([]Step{{Num: 1}, {Num: 2, DependeDe: []int{1}}}); err != nil {
		t.Fatal(err)
	}
}

func TestPlantillaDatosYVerificacion(t *testing.T) {
	p := Build("analiza la tabla csv de costos", time.Now())
	if len(p.Pasos) != 4 || !strings.Contains(p.Pasos[0].Accion, "Perfilar") {
		t.Fatalf("plantilla de datos no aplicada: %+v", p.Pasos)
	}
	if fails := VerifyStepOutput(Step{Verify: []VerifyRule{{Type: "has_numbers", Required: true}}}, "sin cifras"); len(fails) == 0 {
		t.Fatal("has_numbers debe fallar sin cifras")
	}
	if fails := VerifyStepOutput(Step{Verify: []VerifyRule{{Type: "citations_valid", Params: []string{"2"}, Required: true}}}, "dato [3]"); len(fails) == 0 {
		t.Fatal("cita sin fuente debe fallar")
	}
}

func TestResolveInputYSanitize(t *testing.T) {
	p := Plan{ContextVars: map[string]string{"archivo": "costos.csv"},
		Pasos: []Step{{Num: 1, Output: "42 filas"}}}
	got := p.ResolveInput("usa {{paso-1.output}} de {{var.archivo}} y {{var.falta}}")
	if !strings.Contains(got, "42 filas") || !strings.Contains(got, "costos.csv") || !strings.Contains(got, "[falta var.falta]") {
		t.Fatalf("placeholder mal resuelto: %s", got)
	}
	if strings.Contains(Sanitize("token=abc123secreto"), "abc123secreto") {
		t.Fatal("secreto no enmascarado")
	}
}

func TestPausaOmiteReanudaYDoctor(t *testing.T) {
	s := store(t)
	if _, err := s.Create("calcula la suma de la tabla"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.SetPlanState(PlanPausado); err != nil {
		t.Fatal(err)
	}
	if _, _, err := s.ExecuteLocalBatch(func(Step) (string, bool) { return "x", true }); err == nil {
		t.Fatal("plan pausado no debe ejecutar")
	}
	if _, err := s.SetPlanState(PlanActivo); err != nil {
		t.Fatal(err)
	}
	p, err := s.SkipStep(1, "no aplica")
	if err != nil || p.Pasos[0].Estado != PasoOmitido {
		t.Fatalf("omitir falló: %+v %v", p.Pasos[0], err)
	}
	if _, err := s.Block(2, "falta tasa"); err != nil {
		t.Fatal(err)
	}
	p, err = s.SupplyMissingInput("tasa", "1.5%")
	if err != nil || p.ContextVars["tasa"] != "1.5%" || p.Estado != PlanActivo {
		t.Fatalf("reanudación quirúrgica falló: %+v %v", p, err)
	}
	if d := s.Doctor(); !strings.Contains(d, "Integridad OK") {
		t.Fatalf("doctor: %s", d)
	}
	if fi, _ := os.Stat(s.Path); fi.Mode().Perm() != 0o600 {
		t.Fatalf("permisos %o", fi.Mode().Perm())
	}
	if strings.Contains(p.DoneGateMetrics(), "tokens usados") == false {
		t.Fatal("métricas de cierre ausentes")
	}
}

func TestPresupuestoModelo(t *testing.T) {
	p := Plan{PresupuestoTokens: 400, TokensSpent: 0}
	if p.BudgetAllowsModel(500) {
		t.Fatal("modelo fuera de presupuesto debe parar")
	}
	p.PresupuestoTokens = 2000
	if !p.BudgetAllowsModel(500) {
		t.Fatal("modelo dentro de presupuesto debe permitirse")
	}
}
