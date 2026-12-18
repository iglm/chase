package agent

import (
	"strings"
	"testing"

	"github.com/iglm/chase/internal/session"
)

func TestCosechaCableadaExtremoAExtremo(t *testing.T) {
	a := &Agent{}
	sess := &session.Session{}
	rep, ok := a.cosechaAnswer("plan de investigación: precio del café", sess)
	if !ok || !strings.Contains(rep.Text, "Citar cada afirmación") {
		t.Fatalf("plan: %+v %v", rep, ok)
	}
	rep, ok = a.cosechaAnswer("estado cosecha awesome mecanismos", sess)
	if !ok || !strings.Contains(rep.Text, "edición exacta") {
		t.Fatalf("estado: %+v %v", rep, ok)
	}
	t.Setenv("CHASE_REPO_ROOT", "../cosecha")
	rep, ok = a.cosechaAnswer("mapa del repo", sess)
	if !ok || !strings.Contains(rep.Text, "ExactEdit") {
		t.Fatalf("mapa: %+v %v", rep, ok)
	}
}

func TestAutomejoraCableada(t *testing.T) {
	a := &Agent{}
	rep, ok := a.automejoraAnswer("auto-mejora hermes", &session.Session{})
	if !ok || !strings.Contains(rep.Text, "cuarentena") {
		t.Fatalf("%+v %v", rep, ok)
	}
}
