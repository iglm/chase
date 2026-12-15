package agent

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/iglm/chase/internal/budget"
	"github.com/iglm/chase/internal/memory"
	"github.com/iglm/chase/internal/router"
)

type fakeBridge struct {
	enabled bool
	tools   []string
	out     string
	err     error
	calls   int
}

func (f *fakeBridge) Enabled() bool { return f.enabled }
func (f *fakeBridge) AllowedTool(name string) bool {
	return strings.Contains(name, "list") || strings.Contains(name, "brief")
}
func (f *fakeBridge) ListTools(context.Context) ([]string, error) {
	f.calls++
	return f.tools, f.err
}
func (f *fakeBridge) CallTool(_ context.Context, name string, _ map[string]any) (string, error) {
	f.calls++
	return f.out, f.err
}

func testAgent(t *testing.T, b Bridge) *Agent {
	t.Helper()
	store, err := memory.Load("../../examples/cerebro")
	if err != nil {
		t.Fatal(err)
	}
	return &Agent{Store: store, Ledger: budget.NewLedger(t.TempDir() + "/l.jsonl"),
		Limits: budget.Default(), Router: &router.Router{Store: store}, Bridge: b}
}

func TestBridgeSuccessZeroTokens(t *testing.T) {
	fb := &fakeBridge{enabled: true, out: "cola: 3 misiones"}
	a := testAgent(t, fb)
	rep, err := a.Answer("gembridge: workflow_queue_list {}", false)
	if err != nil || rep.Route != "gembridge" || rep.Input+rep.Output != 0 ||
		!strings.Contains(rep.Text, "3 misiones") {
		t.Fatalf("rep=%+v err=%v", rep, err)
	}
}

func TestBridgeDownFallsBackLocal(t *testing.T) {
	fb := &fakeBridge{enabled: true, err: errors.New("connection refused")}
	a := testAgent(t, fb)
	rep, err := a.Answer("gembridge: workflow_queue_list", false)
	if err != nil || rep.Route != "gembridge-fallback" ||
		!strings.Contains(rep.Text, "sigo en local") {
		t.Fatalf("must fall back local, rep=%+v err=%v", rep, err)
	}
}

func TestBridgeDisabledFallsBackLocal(t *testing.T) {
	a := testAgent(t, &fakeBridge{enabled: false})
	rep, err := a.Answer("gembridge: estado", false)
	if err != nil || rep.Route != "gembridge-fallback" ||
		!strings.Contains(rep.Text, "no está configurado") {
		t.Fatalf("disabled must fall back, rep=%+v err=%v", rep, err)
	}
	// Nil bridge: ordinary deterministic flow untouched.
	a2 := testAgent(t, nil)
	rep, err = a2.Answer("¿qué hora es?", false)
	if err != nil || rep.Route != "deterministic" {
		t.Fatalf("local flow broken: %+v %v", rep, err)
	}
}

func TestOrdinaryQuestionNeverTouchesBridge(t *testing.T) {
	fb := &fakeBridge{enabled: true, out: "should not happen"}
	a := testAgent(t, fb)
	// No model client configured in test agent: memory route, and the
	// bridge must not be called for a non-explicit question.
	rep, _ := a.Answer("¿cómo ahorro tokens?", false)
	if fb.calls != 0 {
		t.Fatalf("bridge called %d times for ordinary question (route %s)", fb.calls, rep.Route)
	}
}

func TestBridgeEstadoListsOnlyAllowed(t *testing.T) {
	fb := &fakeBridge{enabled: true, tools: []string{
		"workflow__workflow_queue_brief", "files_delete", "exec_tool"}}
	a := testAgent(t, fb)
	rep, err := a.Answer("gembridge: estado", false)
	if err != nil || rep.Route != "gembridge" ||
		!strings.Contains(rep.Text, "queue_brief") ||
		strings.Contains(rep.Text, "files_delete") ||
		strings.Contains(rep.Text, "exec_tool") {
		t.Fatalf("estado must list only allowed: %+v %v", rep, err)
	}
}
