package main

// Paridad de canales (frente 3): la batería compartida de
// internal/canal contra el CLI agente (JSON Lines), un proceso
// lógico por caso con su sesión, como lo usa una plataforma.

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"github.com/iglm/chase/internal/agent"
	"github.com/iglm/chase/internal/canal"
	"github.com/iglm/chase/internal/fakemodel"
)

func TestParidadCLI(t *testing.T) {
	a, err := agent.New(t.TempDir(), t.TempDir()+"/ledger.jsonl")
	if err != nil {
		t.Fatal(err)
	}
	fakemodel.Attach(t, a)
	enviar := func(sesion, mensaje string) (string, error) {
		in, _ := json.Marshal(map[string]string{"message": mensaje, "session": sesion})
		var out strings.Builder
		if err := runAgentJSONL(a, false, strings.NewReader(string(in)+"\n"), &out); err != nil {
			return "", err
		}
		var resp agentOut
		if err := json.Unmarshal([]byte(strings.TrimSpace(out.String())), &resp); err != nil {
			return "", err
		}
		if resp.Error != "" {
			return "", fmt.Errorf("CLI: %s", resp.Error)
		}
		return resp.Reply, nil
	}
	if fallos := canal.Ejecutar("cli", enviar); len(fallos) > 0 {
		t.Fatalf("paridad CLI: %v", fallos)
	}
}
