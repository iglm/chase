package model

import (
	"os"
	"sort"
	"strconv"
	"strings"
	"unicode"
)

// Small-context management (Lucas, 2026-12-15): in Hermes a local
// model with a tiny context window was a hard limit, because the
// agent stuffed history, tool catalogs and evidence into every
// call. In Chase the window is NOT the agent's memory: state,
// tools, retrieval and planning live in Go at 0 tokens, and the
// model only ever sees one micro-task that Chase has paged to fit
// the declared window, with room reserved for its answer.
//
//   - Window: CHASE_MODEL_CONTEXT_TOKENS (alias
//     CHASE_CONTEXT_TOKENS) declares the real window of the
//     configured model, e.g. 2048 for a small Ollama/llama.cpp
//     model. Unset + tiny profile = assume 2048, the safe floor
//     of local runtimes, instead of overflowing silently.
//   - Output is reserved first (never more than a quarter of
//     the window), then system instructions, then the question
//     verbatim, then evidence lines ranked by relevance to the
//     question, deduplicated, in original order.
//   - What does not fit is paged out deterministically at
//     0 tokens and the omission is declared inside the prompt:
//     the full evidence stays in Chase's local memory/graph and
//     can be re-paged on the next micro-task. Nothing is cut
//     head+tail blindly and nothing is silently lost.
//   - If the provider still rejects the call for context length
//     (declared window larger than the real one), Chase halves
//     the budget and retries, up to twice, instead of failing.
//
// Long pastes keep their own map/reduce in the agent layer; the
// chunk size there adapts to this same window.

const defaultTinyContextTokens = 2048

// ContextWindowTokens reports the declared context window for
// the current profile, or 0 when unknown and not tiny (no
// shrink beyond the profile contract).
func (c *Client) ContextWindowTokens(strong bool) int {
	for _, key := range []string{"CHASE_MODEL_CONTEXT_TOKENS", "CHASE_CONTEXT_TOKENS"} {
		if v := strings.TrimSpace(os.Getenv(key)); v != "" {
			if n, err := strconv.Atoi(v); err == nil && n >= 256 {
				return n
			}
		}
	}
	if c.ProfileFor(strong) == ProfileTiny {
		return defaultTinyContextTokens
	}
	return 0
}

// EstimateContextTokens is a conservative token estimate for
// window fitting: denser than prose average (runes/3), so a
// prompt that fits by this estimate fits the real tokenizer
// with margin for chat-template overhead.
func EstimateContextTokens(s string) int {
	n := len([]rune(s))
	if n == 0 {
		return 0
	}
	est := (n + 2) / 3
	if w := len(strings.Fields(s)); w > est {
		est = w
	}
	return est
}

// contextPlan is one fitted call: system+user within the input
// budget, output reserved, omissions declared.
type contextPlan struct {
	system  string
	user    string
	maxOut  int
	omitted int
}

// planContext fits system+user into window tokens. window<=0
// means unknown: return unchanged. scale<1 shrinks further
// (overflow retry).
func planContext(system, user string, maxOutput, window int, scale float64) contextPlan {
	if window <= 0 {
		return contextPlan{system: system, user: user, maxOut: maxOutput}
	}
	if scale <= 0 || scale > 1 {
		scale = 1
	}
	w := int(float64(window) * scale)
	if w < 256 {
		w = 256
	}
	// Reserve the answer first: a model that cannot finish
	// inside its window is worse than one that saw less evidence.
	out := maxOutput
	if out <= 0 {
		out = 400
	}
	if out > w/4 {
		out = w / 4
	}
	if out < 48 {
		out = 48
	}
	inputBudget := w - out - 48 // chat template + safety margin
	if inputBudget < 128 {
		inputBudget = 128
	}
	if EstimateContextTokens(system)+EstimateContextTokens(user) <= inputBudget {
		return contextPlan{system: system, user: user, maxOut: out}
	}

	// System gets at most 30% of the input budget; the contract
	// line rides first, identity/rules tail is preserved.
	sysBudget := inputBudget * 3 / 10
	sys := shrinkSystem(system, sysBudget)
	userBudget := inputBudget - EstimateContextTokens(sys)

	task, evidence := splitTask(user)
	taskFit := task
	if EstimateContextTokens(taskFit) > userBudget*2/3 {
		taskFit = capRunes(taskFit, userBudget, userBudget)
	}
	evBudget := userBudget - EstimateContextTokens(taskFit) - 40 // omission marker
	kept, omitted := pageEvidence(evidence, task, evBudget)
	var b strings.Builder
	if kept != "" {
		b.WriteString(kept)
		b.WriteString("\n")
	}
	if omitted > 0 {
		b.WriteString("[contexto recortado por Chase para modelo pequeño: " +
			strconv.Itoa(omitted) + " líneas de evidencia paginadas fuera por ventana de " +
			strconv.Itoa(w) + " tokens; siguen en la memoria local de Chase, no las inventes]\n")
	}
	b.WriteString(taskFit)
	return contextPlan{system: sys, user: b.String(), maxOut: out, omitted: omitted}
}

func shrinkSystem(system string, budget int) string {
	if EstimateContextTokens(system) <= budget {
		return system
	}
	lines := strings.Split(system, "\n")
	// Keep head lines (contract/persona) and tail lines
	// (identity, fence rule) until the budget fills.
	var head, tail []string
	used := 0
	i, j := 0, len(lines)-1
	for i <= j {
		if used+EstimateContextTokens(lines[i]) <= budget {
			head = append(head, lines[i])
			used += EstimateContextTokens(lines[i])
			i++
		} else {
			break
		}
		if i > j {
			break
		}
		if used+EstimateContextTokens(lines[j]) <= budget {
			tail = append([]string{lines[j]}, tail...)
			used += EstimateContextTokens(lines[j])
			j--
		} else {
			break
		}
	}
	joined := strings.Join(append(head, tail...), "\n")
	if EstimateContextTokens(joined) > budget {
		joined = capRunes(joined, budget*2, budget)
	}
	return joined
}

// splitTask separates the owner's task/question (kept verbatim,
// outside any fences) from the evidence that can be paged.
func splitTask(user string) (task, evidence string) {
	for _, marker := range []string{"\nMensaje actual del dueño:", "\nPregunta:", "\nQuestion:", "Pregunta: (del usuario"} {
		if i := strings.LastIndex(user, marker); i >= 0 {
			return strings.TrimSpace(user[i:]), strings.TrimSpace(user[:i])
		}
	}
	// No marker: a short first line is the instruction, the rest
	// is evidence; a long single block is its own task and gets
	// paged by relevance to its head+tail.
	if i := strings.Index(user, "\n"); i > 0 && i < 240 {
		return strings.TrimSpace(user[:i]), strings.TrimSpace(user[i+1:])
	}
	return "", user
}

func foldTerms(s string) map[string]bool {
	terms := map[string]bool{}
	for _, w := range strings.FieldsFunc(strings.ToLower(s), func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsNumber(r)
	}) {
		if len([]rune(w)) >= 4 {
			terms[w] = true
		}
	}
	return terms
}

// pageEvidence selects evidence lines that fit budget tokens,
// ranked by term overlap with the task, presence of figures or
// citations, and early position; duplicates drop out. Kept
// lines return in original order.
func pageEvidence(evidence, task string, budget int) (string, int) {
	if evidence == "" || budget <= 0 {
		if evidence == "" {
			return "", 0
		}
		return "", len(strings.Split(evidence, "\n"))
	}
	if EstimateContextTokens(evidence) <= budget {
		return evidence, 0
	}
	terms := foldTerms(task)
	type line struct {
		idx, score, cost int
		text             string
	}
	seen := map[string]bool{}
	var lines []line
	omitted := 0
	for i, raw := range strings.Split(evidence, "\n") {
		t := strings.TrimSpace(raw)
		if t == "" {
			continue
		}
		key := strings.ToLower(strings.Join(strings.Fields(t), " "))
		if seen[key] {
			omitted++
			continue
		}
		seen[key] = true
		score := 0
		low := strings.ToLower(t)
		for term := range terms {
			if strings.Contains(low, term) {
				score += 3
			}
		}
		if strings.ContainsAny(t, "0123456789") {
			score++
		}
		if strings.HasPrefix(t, "[") || strings.Contains(t, "http") {
			score++ // citation/source line
		}
		if i < 6 {
			score++ // head context
		}
		lines = append(lines, line{idx: i, score: score, cost: EstimateContextTokens(t) + 1, text: t})
	}
	ranked := append([]line(nil), lines...)
	sort.SliceStable(ranked, func(a, b int) bool {
		if ranked[a].score != ranked[b].score {
			return ranked[a].score > ranked[b].score
		}
		return ranked[a].idx < ranked[b].idx
	})
	keep := map[int]bool{}
	used := 0
	for _, ln := range ranked {
		if used+ln.cost > budget {
			continue
		}
		keep[ln.idx] = true
		used += ln.cost
	}
	var out []string
	for _, ln := range lines {
		if keep[ln.idx] {
			out = append(out, ln.text)
		} else {
			omitted++
		}
	}
	// A single oversized line (no line breaks) still pages in
	// head+tail form instead of vanishing whole.
	if len(out) == 0 && len(lines) > 0 {
		return capRunes(lines[0].text, budget*2, budget), omitted
	}
	return strings.Join(out, "\n"), omitted
}

// isContextOverflow reports provider errors that mean the real
// window is smaller than declared: halve and retry, never fail
// the turn for a window the owner did not declare exactly.
func isContextOverflow(err error) bool {
	if err == nil {
		return false
	}
	low := strings.ToLower(err.Error())
	for _, marker := range []string{
		"context length", "maximum context", "context_length_exceeded",
		"too many tokens", "prompt too long", "exceeds the context",
		"num_ctx", "n_ctx", "context window", "input is too long",
		"reduce the length",
		// llama.cpp en vivo (Qwen2.5 1.5B, 2026-12-20): «request
		// (N tokens) exceeds the available context size (2048
		// tokens)» no calzaba con ningún marcador y el turno
		// caía al respaldo en vez de partir el presupuesto.
		"context size", "available context", "exceeds the available",
	} {
		if strings.Contains(low, marker) {
			return true
		}
	}
	return false
}
