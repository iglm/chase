package agent

import (
	"context"
	"testing"
)

type stubHandler struct {
	name    string
	score   int
	match   bool
	handled bool
	text    string
}

func (s stubHandler) Name() string                    { return s.name }
func (s stubHandler) Match(string) (int, bool)        { return s.score, s.match }
func (s stubHandler) Run(context.Context, string) (Reply, bool, error) {
	return Reply{Text: s.text, Route: s.name}, s.handled, nil
}

func TestHandlerRegistryOrderingAndFallback(t *testing.T) {
	reg := NewHandlerRegistry(
		stubHandler{name: "low", score: 10, match: true, handled: true, text: "low"},
		stubHandler{name: "high-skip", score: 90, match: true, handled: false, text: "skip"},
		stubHandler{name: "mid-b", score: 50, match: true, handled: true, text: "b"},
		stubHandler{name: "mid-a", score: 50, match: true, handled: true, text: "a"},
	)
	rep, name, ok, err := reg.Dispatch(context.Background(), "hola")
	if err != nil || !ok || name != "mid-a" || rep.Text != "a" {
		t.Fatalf("got (%+v, %q, %v, %v), want mid-a", rep, name, ok, err)
	}
}
