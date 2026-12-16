package missionqueue

import (
	"path/filepath"
	"strings"
	"testing"
)

func planIDs(t *testing.T, q *Queue) []string {
	t.Helper()
	plan, err := q.Plan()
	if err != nil {
		t.Fatal(err)
	}
	var ids []string
	for _, s := range plan.Steps {
		ids = append(ids, s.Mission.ID)
	}
	return ids
}

func eqIDs(t *testing.T, got, want []string) {
	t.Helper()
	if strings.Join(got, ",") != strings.Join(want, ",") {
		t.Fatalf("orden = %v, quiero %v", got, want)
	}
}

// La grande que desbloquea varias va antes que la facil suelta;
// las pequenas que esperan nunca van antes que ella.
func TestPlanGrandeDesbloqueaPrimero(t *testing.T) {
	q := &Queue{Path: filepath.Join(t.TempDir(), "cola.json")}
	grande, _ := q.EnqueuePlanned("terminar Chase", L, nil, false)
	suelta, _ := q.EnqueuePlanned("facil suelta", S, nil, false)
	a, _ := q.EnqueuePlanned("videos", S, []string{grande.ID}, false)
	b, _ := q.EnqueuePlanned("podcasts", S, []string{grande.ID}, false)
	c, _ := q.EnqueuePlanned("articulos", S, []string{grande.ID}, false)
	eqIDs(t, planIDs(t, q), []string{grande.ID, suelta.ID, a.ID, b.ID, c.ID})
}

// Si la grande solo desbloquea una, lo facil va primero.
func TestPlanFacilPrimeroSiDesbloqueaUna(t *testing.T) {
	q := &Queue{Path: filepath.Join(t.TempDir(), "cola.json")}
	grande, _ := q.EnqueuePlanned("grande", L, nil, false)
	suelta, _ := q.EnqueuePlanned("facil suelta", S, nil, false)
	hija, _ := q.EnqueuePlanned("hija", S, []string{grande.ID}, false)
	eqIDs(t, planIDs(t, q), []string{suelta.ID, grande.ID, hija.ID})
}

// Urgente primero, y entre no urgentes S -> M -> L FIFO.
func TestPlanUrgenteYFacil(t *testing.T) {
	q := &Queue{Path: filepath.Join(t.TempDir(), "cola.json")}
	med, _ := q.EnqueuePlanned("mediana", M, nil, false)
	urg, _ := q.EnqueuePlanned("urgente grande", L, nil, true)
	facil, _ := q.EnqueuePlanned("facil", S, nil, false)
	eqIDs(t, planIDs(t, q), []string{urg.ID, facil.ID, med.ID})
}

// Lo bloqueado no frena lo demas y queda declarado en Waiting.
func TestPlanBloqueadaNoFrena(t *testing.T) {
	q := &Queue{Path: filepath.Join(t.TempDir(), "cola.json")}
	base, _ := q.EnqueuePlanned("base", M, nil, false)
	hija, _ := q.EnqueuePlanned("hija", S, []string{base.ID}, false)
	libre, _ := q.EnqueuePlanned("libre", S, nil, false)
	if _, err := q.Transition(base.ID, Bloqueada, "test", "falta decision"); err != nil {
		t.Fatal(err)
	}
	plan, err := q.Plan()
	if err != nil {
		t.Fatal(err)
	}
	eqIDs(t, planIDs(t, q), []string{libre.ID})
	if len(plan.Waiting) != 1 || plan.Waiting[0].Mission.ID != hija.ID ||
		!strings.Contains(plan.Waiting[0].Reason, "bloqueada") {
		t.Fatalf("waiting = %+v", plan.Waiting)
	}
	if !strings.Contains(plan.Explain(), "no puede avanzar") {
		t.Fatalf("explain sin motivo:\n%s", plan.Explain())
	}
}

// Ciclos y dependencias faltantes se rechazan al registrar/ajustar.
func TestPlanRechazaCicloYFaltante(t *testing.T) {
	q := &Queue{Path: filepath.Join(t.TempDir(), "cola.json")}
	a, _ := q.EnqueuePlanned("a", S, nil, false)
	b, _ := q.EnqueuePlanned("b", S, []string{a.ID}, false)
	if _, err := q.SetPlan(a.ID, []string{b.ID}, false); err == nil ||
		!strings.Contains(err.Error(), "circular") {
		t.Fatalf("ciclo no rechazado: %v", err)
	}
	if _, err := q.EnqueuePlanned("x", S, []string{"M-999"}, false); err == nil {
		t.Fatal("dependencia faltante no rechazada")
	}
	if _, err := q.SetPlan(a.ID, []string{a.ID}, false); err == nil {
		t.Fatal("autodependencia no rechazada")
	}
}

// ClaimNextSmart nunca reclama trabajo cuyas dependencias no estan
// completadas, y respeta una mision en curso.
func TestClaimNextSmart(t *testing.T) {
	q := &Queue{Path: filepath.Join(t.TempDir(), "cola.json")}
	grande, _ := q.EnqueuePlanned("grande", L, nil, false)
	hija, _ := q.EnqueuePlanned("hija", S, []string{grande.ID}, false)
	_, _ = q.EnqueuePlanned("otra hija", S, []string{grande.ID}, false)
	step, ok, err := q.ClaimNextSmart("chase")
	if err != nil || !ok || step.Mission.ID != grande.ID {
		t.Fatalf("claim = %+v ok=%v err=%v", step, ok, err)
	}
	if _, _, err := q.ClaimNextSmart("chase"); err != ErrBusy {
		t.Fatalf("segundo claim debia ser ErrBusy: %v", err)
	}
	if _, err := q.Transition(grande.ID, Completada, "chase", "",
		Evidence{Kind: "test", Ref: "ok"}); err != nil {
		t.Fatal(err)
	}
	step, ok, err = q.ClaimNextSmart("chase")
	if err != nil || !ok || step.Mission.ID != hija.ID || !step.ReadyNow {
		t.Fatalf("claim hija = %+v ok=%v err=%v", step, ok, err)
	}
}

// Pausada lista se reanuda antes de abrir trabajo nuevo no urgente.
func TestPlanPausadaPrimero(t *testing.T) {
	q := &Queue{Path: filepath.Join(t.TempDir(), "cola.json")}
	pausada, _ := q.EnqueuePlanned("pausada", L, nil, false)
	facil, _ := q.EnqueuePlanned("facil", S, nil, false)
	if _, err := q.Transition(pausada.ID, Pausada, "test", "despues"); err != nil {
		t.Fatal(err)
	}
	eqIDs(t, planIDs(t, q), []string{pausada.ID, facil.ID})
}
