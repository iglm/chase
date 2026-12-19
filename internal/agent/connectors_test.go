package agent

import (
	"strings"
	"testing"
)

func TestConnectorsChatSurface(t *testing.T) {
	a := testAgent(t, nil)
	fakeNaturalModel(t, a)
	for _, msg := range []string{"conectores", "/connectors", "lista mcp", "lista cli", "qué conectores tienes"} {
		rep, err := a.Answer(msg, false)
		if err != nil || rep.Origin != origenModelo && !strings.HasPrefix(msg, "/") {
			t.Fatalf("%q -> %+v err=%v", msg, rep, err)
		}
	}
	rep, _ := a.Answer("cli git --version", false)
	if !strings.Contains(rep.Text, "confirma:") {
		t.Fatalf("cli must ask first: %s", rep.Text)
	}
	rep, _ = a.Answer("mcp no-existe", false)
	if !strings.Contains(rep.Text, "lista mcp") {
		t.Fatalf("unknown mcp: %s", rep.Text)
	}
}
