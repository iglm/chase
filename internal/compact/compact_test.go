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
