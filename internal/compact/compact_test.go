package compact

import (
	"strings"
	"testing"
)

func TestCompactRespectsBudgetAndKeepsSystemAndTail(t *testing.T) {
	msgs := []Message{{Role: "system", Content: "Eres Chase."}}
	for i := 0; i < 20; i++ {
		msgs = append(msgs, Message{Role: "user", Content: strings.Repeat("detalle importante ", 40)})
	}
	res := Compact(msgs, Options{MaxTokens: 300, KeepLast: 2})
	if res.TokensAfter > 300 {
		t.Fatalf("TokensAfter=%d exceeds budget 300", res.TokensAfter)
	}
	if res.DroppedTurns == 0 || res.Messages[0].Role != "system" {
		t.Fatalf("expected system preserved and turns compacted: %+v", res)
	}
}

func TestCompactPrioritizesErrorsAndPaths(t *testing.T) {
	msgs := []Message{
		{Role: "system", Content: "Eres Chase."},
		{Role: "user", Content: strings.Repeat("ruido neutro ", 60)},
		{Role: "assistant", Content: "ERROR al compilar internal/agent/filosofia.go"},
		{Role: "user", Content: "mensaje reciente"},
	}
	res := Compact(msgs, Options{MaxTokens: 120, KeepLast: 1})
	if res.DroppedTurns == 0 || len(res.Messages) < 3 {
		t.Fatalf("expected summary message, got %+v", res)
	}
	summary := res.Messages[1].Content
	if !strings.Contains(summary, "ERROR") || !strings.Contains(summary, "filosofia.go") {
		t.Fatalf("summary lost important error/path: %s", summary)
	}
}
