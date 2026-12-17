package tramo150auto

import (
	"strings"
	"testing"
	"time"
)

func TestQueueAntiStarvation(t *testing.T) {
	now := time.Now()
	tasks := []Task{
		{ID: "nueva-urgente", Urgency: 9, EnqueuedAt: now},
		{ID: "vieja-pequena", Urgency: 2, EnqueuedAt: now.Add(-200 * time.Hour), DueAt: now.Add(-time.Hour)},
		{ID: "bloqueada", Urgency: 10, DependsOn: []string{"nueva-urgente"}, EnqueuedAt: now},
	}
	ordered, overdue, over := OrderQueue(tasks, now, 10)
	if len(ordered) != 2 || ordered[0].ID != "vieja-pequena" {
		t.Fatalf("%+v", ordered)
	}
	if len(overdue) != 1 || over {
		t.Fatalf("%v %v", overdue, over)
	}
}

func TestDAGResumeAndCycle(t *testing.T) {
	steps := []Step{{ID: "a", Done: true, Result: "ok"}, {ID: "b", DependsOn: []string{"a"}}, {ID: "c", DependsOn: []string{"b"}}}
	if err := ValidateDAG(steps); err != nil {
		t.Fatal(err)
	}
	next := NextSteps(steps)
	if len(next) != 1 || next[0].ID != "b" {
		t.Fatalf("%+v", next)
	}
	if err := ValidateDAG([]Step{{ID: "a", DependsOn: []string{"b"}}, {ID: "b", DependsOn: []string{"a"}}}); err == nil {
		t.Fatal("ciclo aceptado")
	}
}

func TestArbiterTriggersScheduler(t *testing.T) {
	acc, rej := Arbitrate([]WorkerResult{
		{"investigador", "roya en lote 3", []string{"foto.jpg"}, true},
		{"ejecutor", "roya en lote 3", []string{"foto.jpg"}, true},
		{"auditor", "sin pruebas", nil, true},
	})
	if len(acc) != 1 || len(rej) != 2 {
		t.Fatalf("%+v %v", acc, rej)
	}
	e := NewTriggerEngine([]Trigger{{"t1", "red", "sincronizar"}})
	if len(e.Fire("red", "inst-1")) != 1 || len(e.Fire("red", "inst-1")) != 0 {
		t.Fatal("trigger no fue una-sola-vez")
	}
	now := time.Now()
	run, wait := PlanRun([]ScheduledJob{
		{ID: "net", NeedsNet: true, DueAt: now.Add(-time.Hour)},
		{ID: "pesado", Heavy: true, DueAt: now.Add(-time.Hour)},
		{ID: "ligero", DueAt: now.Add(-time.Hour)},
	}, Conditions{Online: false, BatteryPct: 20, Now: now, MaxCatchUp: 5})
	if len(run) != 1 || run[0] != "ligero" || len(wait) != 2 {
		t.Fatalf("%v %v", run, wait)
	}
}

func TestConnectorSpecialistHandoff(t *testing.T) {
	spec := ConnectorSpec{Name: "correo", CanRead: []string{"inbox"}, CanSend: false}
	if ok, _ := CheckConnector(spec, ConnectorAction{Kind: "send", Target: "x"}); ok {
		t.Fatal("envío fuera de permiso")
	}
	if ok, prev := CheckConnector(spec, ConnectorAction{Kind: "read", Target: "inbox", DryRun: true}); !ok || !strings.Contains(prev, "simulación") {
		t.Fatal(prev)
	}
	pack := SpecialistPack{Name: "finca", Trade: "finca", Tools: []string{"riego"}, Brakes: []string{"gastar"}}
	if err := pack.Validate(); err != nil || pack.Allows("gastar") {
		t.Fatal(err)
	}
	key := []byte("clave-local")
	h := SealHandoff(Handoff{TaskID: "t1", State: "mitad", Version: 2, At: time.Now()}, key)
	if err := VerifyHandoff(h, key, 1); err != nil {
		t.Fatal(err)
	}
	h.State = "alterado"
	if err := VerifyHandoff(h, key, 1); err == nil {
		t.Fatal("relevo alterado aceptado")
	}
}

func TestColdAuditRoutines(t *testing.T) {
	if blocked, _ := ColdAudit(ConsequentialAction{Kind: "borrar", OnlyCopy: true}); !blocked {
		t.Fatal("única copia no bloqueada")
	}
	if blocked, _ := ColdAudit(ConsequentialAction{Kind: "enviar", Recipient: "a@b.co", ConfirmedBy: "Lucas"}); blocked {
		t.Fatal("envío seguro bloqueado")
	}
	var events []UsageEvent
	for i := 0; i < 14; i++ {
		events = append(events, UsageEvent{"resumen del día", time.Now()})
	}
	props := DetectRoutines(events, 14, 5)
	if len(props) != 1 || props[0].PerWeek != 7 {
		t.Fatalf("%+v", props)
	}
}
