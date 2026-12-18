package agent

import (
	"strings"
	"testing"
)

func TestWasmAnswerRunsDemoPlasmid(t *testing.T) {
	a := &Agent{}
	rep, ok := a.wasmAnswer("plásmido wasm")
	if !ok || !strings.Contains(rep.Text, "add(19, 23) = 42") {
		t.Fatalf("ok=%v text=%q", ok, rep.Text)
	}
	if _, ok := a.wasmAnswer("hola chase"); ok {
		t.Fatal("no debe secuestrar mensajes normales")
	}
}
