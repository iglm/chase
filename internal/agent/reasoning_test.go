package agent

import (
	"strings"
	"testing"

	"github.com/iglm/chase/internal/model"
)

func TestReasoningBlockShownByDefaultAndToggleOffOn(t *testing.T) {
	a := testAgent(t, nil)
	rep, err := a.Answer("hola", false)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rep.Text, "🧠 Pensamientos") {
		t.Fatalf("default must show thoughts: %q", rep.Text)
	}
	if strings.Contains(rep.Text, "0 tokens") {
		t.Fatalf("thoughts block must not brag about tokens: %q", rep.Text)
	}
	rep, err = a.Answer("oculta tu razonamiento", false)
	if err != nil || strings.Contains(rep.Text, "🧠 Pensamientos") {
		t.Fatalf("toggle off reply must be clean: %+v err=%v", rep, err)
	}
	rep, err = a.Answer("hola", false)
	if err != nil || strings.Contains(rep.Text, "🧠 Pensamientos") {
		t.Fatalf("after toggle off, no block: %+v err=%v", rep, err)
	}
	rep, err = a.Answer("muestra tu razonamiento", false)
	if err != nil || !strings.Contains(rep.Text, "🧠 Pensamientos") {
		t.Fatalf("toggle on must show block again: %+v err=%v", rep, err)
	}
}

func TestReasoningEnvOffWins(t *testing.T) {
	t.Setenv("CHASE_SHOW_REASONING", "0")
	a := testAgent(t, nil)
	rep, err := a.Answer("hola", false)
	if err != nil || strings.Contains(rep.Text, "🧠 Pensamientos") {
		t.Fatalf("env off must hide thoughts: %+v err=%v", rep, err)
	}
}

func TestReasoningModelThoughtsRedactedAndCapped(t *testing.T) {
	a := testAgent(t, nil)
	a.Client = &model.Client{}
	a.Client.LastUsed = "modelo-x@ejemplo"
	a.Client.LastReasoning = "pienso con api_key=sk-secreto123456789 y sigo " + strings.Repeat("mucho ", 600)
	rep := a.withReasoning(Reply{Text: "Respuesta.", Route: "cheap", Input: 10, Output: 5})
	if !strings.Contains(rep.Text, "Pensamiento del modelo:") ||
		!strings.Contains(rep.Text, "modelo-x@ejemplo") ||
		!strings.Contains(rep.Text, "entrada 10, salida 5") {
		t.Fatalf("model thoughts missing: %q", rep.Text)
	}
	if strings.Contains(rep.Text, "sk-secreto") {
		t.Fatalf("secret leaked into thoughts: %q", rep.Text)
	}
	if !strings.Contains(rep.Text, "pensamiento recortado") {
		t.Fatalf("long reasoning must be capped: %q", rep.Text)
	}
	if stripReasoning(rep.Text) != "Respuesta." {
		t.Fatalf("strip must recover clean answer: %q", stripReasoning(rep.Text))
	}
}

func TestReasoningStaleModelThoughtsNotShownOnLocalTurn(t *testing.T) {
	a := testAgent(t, nil)
	a.Client = &model.Client{}
	a.Client.LastReasoning = "pensamiento viejo de otro turno"
	rep := a.withReasoning(Reply{Text: "Hola.", Route: "deterministic"})
	if strings.Contains(rep.Text, "pensamiento viejo") {
		t.Fatalf("stale reasoning leaked into local turn: %q", rep.Text)
	}
}
