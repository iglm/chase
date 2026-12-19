package agent

import (
	"strings"
	"testing"
)

// Automatic deployment: several asks in one sentence fan out
// without any prefix, and Chase announces the deployment.
func TestSwarmAutoMultiAsk(t *testing.T) {
	a := testAgent(t, nil)
	fakeNaturalModel(t, a)
	rep, err := a.Answer("cuánto es 2+2 y cuánto es 3+3 y cuánto es 4+4", false)
	if err != nil {
		t.Fatal(err)
	}
	if rep.Origin != origenModelo {
		t.Fatalf("auto swarm not deployed: %+v", rep)
	}
	for _, want := range []string{"Despliego automáticamente 3 subagentes", "= 4", "= 6", "= 8"} {
		if !strings.Contains(rep.Text, want) {
			t.Fatalf("missing %q:\n%s", want, rep.Text)
		}
	}
}

// Avalanche list: lines queue and all run, nothing pending.
func TestSwarmAutoAvalancheList(t *testing.T) {
	a := testAgent(t, nil)
	fakeNaturalModel(t, a)
	rep, err := a.Answer("cuánto es 1+1\ncuánto es 2+2\ncuánto es 3+3", false)
	if err != nil || rep.Origin != origenModelo {
		t.Fatalf("avalanche: %+v %v", rep, err)
	}
	for _, want := range []string{"2", "4", "6"} {
		if !strings.Contains(rep.Text, want) {
			t.Fatalf("missing %q:\n%s", want, rep.Text)
		}
	}
}

// Ordinary prose and single tasks are never hijacked.
func TestSwarmAutoNoHijack(t *testing.T) {
	for _, msg := range []string{
		"cuánto es 2+2",
		"el café y el plátano van bien",
		"hola, ¿cómo estás?",
		"anota comprar abono y cal",
		"lee el archivo /tmp/seguimiento777.xlsx y dime qué dice",
		"lee este archivo y dime cuánto suma",
	} {
		if tasks, _ := autoSwarmTasks(msg); len(tasks) >= 2 {
			t.Fatalf("hijacked %q -> %v", msg, tasks)
		}
	}
}

// Deep single task fans out to role subagents.
func TestSwarmAutoDeepTask(t *testing.T) {
	tasks, reason := autoSwarmTasks("analiza a fondo si conviene renovar el lote de café este año con los precios actuales")
	if len(tasks) != 4 || reason == "" {
		t.Fatalf("deep: %v %q", tasks, reason)
	}
}
