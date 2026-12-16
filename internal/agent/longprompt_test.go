package agent

import (
	"strings"
	"testing"

	"github.com/iglm/chase/internal/budget"
)

// Lucas 2026-12-15 19:20: a huge prompt must be eaten whole and
// executed, with no artificial size/chunk/daily-budget limit.
// >10 chunks used to fall back to extractive; daily budget used
// to cut it. Both must now execute through map + hierarchical
// reduce, with spend recorded.
func TestHugePromptNoLimits(t *testing.T) {
	a, calls := naturalAgent(t)
	// Daily budget already exhausted: explicit huge prompt still runs.
	if err := a.Ledger.Record(budget.Entry{Input: a.Limits.MaxPerDay, Route: "cheap"}); err != nil {
		t.Fatal(err)
	}
	para := strings.Repeat("Objetivo: auditar cada parte con evidencia y entregar el resultado completo sin omitir requisitos. ", 40)
	var b strings.Builder
	b.WriteString("Ejecuta esta misión completa paso a paso:\n\n")
	for i := 0; i < 16; i++ { // ~64k chars => well over 10 chunks
		b.WriteString(para)
		b.WriteString("\n\n")
	}
	rep, err := a.Answer(b.String(), false)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(rep.Route, "longtext+") {
		t.Fatalf("huge prompt must execute with model, route=%q text=%.200q", rep.Route, rep.Text)
	}
	if !strings.Contains(rep.Text, "sin límite de tamaño ni de trozos") ||
		!strings.Contains(rep.Text, "Síntesis final") {
		t.Fatalf("huge prompt reply incomplete: %.300q", rep.Text)
	}
	if *calls < 12 {
		t.Fatalf("expected >10 map calls + reduce, got %d", *calls)
	}
	if rep.Input == 0 || rep.Output == 0 {
		t.Fatalf("spend must be recorded/reported: %+v", rep)
	}
}

// batchNotes never truncates: every note survives regrouping.
func TestBatchNotesNeverTruncates(t *testing.T) {
	notes := []string{
		strings.Repeat("a", 9000),
		"nota corta con requisito exacto 12345",
		strings.Repeat("b", 9000),
	}
	batches := batchNotes(notes, "ejecuta todo", 2000)
	joined := ""
	for _, batch := range batches {
		for _, n := range batch {
			joined += n
		}
	}
	if !strings.Contains(joined, "requisito exacto 12345") ||
		strings.Count(joined, "a") < 9000 || strings.Count(joined, "b") < 9000 {
		t.Fatalf("notes truncated in batching: %d chars", len(joined))
	}
}
