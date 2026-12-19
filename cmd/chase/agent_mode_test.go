package main

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/iglm/chase/internal/agent"
	"github.com/iglm/chase/internal/fakemodel"
)

func TestAgentJSONLMultiTurno(t *testing.T) {
	a, err := agent.New(t.TempDir(), t.TempDir()+"/ledger.jsonl")
	if err != nil {
		t.Fatal(err)
	}
	fakemodel.Attach(t, a)
	in := strings.NewReader(
		"{\"message\":\"convierte 2 cargas a kilos\",\"session\":\"plataforma-1\"}\n" +
			"{\"message\":\"¿de qué hablamos?\",\"session\":\"plataforma-1\"}\n" +
			"{json roto\n" +
			"{\"message\":\"\"}\n")
	var out strings.Builder
	if err := runAgentJSONL(a, false, in, &out); err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSpace(out.String()), "\n")
	if len(lines) != 4 {
		t.Fatalf("esperaba 4 líneas JSON, llegaron %d: %s", len(lines), out.String())
	}
	var first, second, third, fourth agentOut
	for i, dst := range []*agentOut{&first, &second, &third, &fourth} {
		if err := json.Unmarshal([]byte(lines[i]), dst); err != nil {
			t.Fatalf("línea %d no es JSON: %v", i, err)
		}
	}
	if !strings.Contains(first.Reply, "250") || first.Session != "cli:plataforma-1" {
		t.Fatalf("primer turno: %+v", first)
	}
	if !strings.Contains(second.Reply, "cargas") {
		t.Fatalf("segundo turno sin hilo: %+v", second)
	}
	if third.Error == "" || fourth.Error == "" {
		t.Fatalf("errores deben venir como {\"error\":...} sin matar el loop: %+v %+v", third, fourth)
	}
}
