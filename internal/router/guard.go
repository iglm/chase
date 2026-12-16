package router

import (
	"fmt"
	"sort"
	"strings"
	"unicode"
)

// IntentCandidate is one tool's deterministic claim on a message.
// Confidence is 0..100 from structural signals, never from a model.
type IntentCandidate struct {
	ToolName    string
	Confidence  int
	Reason      string
	HasPayload  bool
	ClarifyHint string
}

// RouteDecision arbitrates candidates: execute, clarify or fallback.
type RouteDecision struct {
	Action       string
	Selected     IntentCandidate
	Alternatives []IntentCandidate
	PromptHint   string
}

var conversationalOpeners = []string{
	"que opinas", "como ves", "no se que hacer", "estoy pensando",
	"cuentame sobre", "explicame que es", "no tengo un plan",
	"mi meta es descansar", "que piensas",
}

// EvaluateIntentCandidates prevents a lone keyword from hijacking
// ordinary conversation: below 40 nothing fires, a near tie asks one
// clarifying line at 0 tokens, and only >=70 executes directly.
// Open conceptual talk without digits or structured payload falls
// back even if a candidate claims high confidence.
func EvaluateIntentCandidates(raw string, candidates []IntentCandidate) RouteDecision {
	if len(candidates) == 0 {
		return RouteDecision{Action: "fallback"}
	}
	q := norm(raw)
	structured := strings.Contains(raw, ":") || strings.Contains(raw, "=")
	hasDigit := false
	for _, r := range raw {
		if unicode.IsDigit(r) {
			hasDigit = true
			break
		}
	}
	if !structured && !hasDigit {
		for _, p := range conversationalOpeners {
			if q == p || strings.HasPrefix(q, p+" ") {
				return RouteDecision{Action: "fallback"}
			}
		}
	}
	sorted := append([]IntentCandidate(nil), candidates...)
	sort.Slice(sorted, func(i, j int) bool {
		if sorted[i].Confidence != sorted[j].Confidence {
			return sorted[i].Confidence > sorted[j].Confidence
		}
		return sorted[i].ToolName < sorted[j].ToolName
	})
	top := sorted[0]
	if top.Confidence < 40 {
		return RouteDecision{Action: "fallback"}
	}
	if len(sorted) > 1 && sorted[1].Confidence >= 40 && top.Confidence-sorted[1].Confidence < 15 {
		return RouteDecision{
			Action:       "clarify",
			Selected:     top,
			Alternatives: sorted[:2],
			PromptHint: fmt.Sprintf("¿Te refieres a `%s` (%s) o a `%s` (%s)?",
				top.ToolName, top.ClarifyHint, sorted[1].ToolName, sorted[1].ClarifyHint),
		}
	}
	if top.Confidence >= 70 {
		return RouteDecision{Action: "execute", Selected: top}
	}
	// 40..69 with a single candidate is still not certainty: ask.
	return RouteDecision{
		Action:       "clarify",
		Selected:     top,
		Alternatives: sorted[:1],
		PromptHint:   fmt.Sprintf("¿Quieres que use `%s` (%s)? Dame el dato que falta y lo hago.", top.ToolName, top.ClarifyHint),
	}
}
