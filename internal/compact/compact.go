// Package compact provides deterministic (0-token) conversation context
// compaction: keeps the system prompt and last K verbatim turns intact,
// truncates oversized tool outputs, and summarizes older turns while
// strictly respecting a target token budget.
package compact

import (
	"fmt"
	"strings"
)

// Message represents one conversation turn.
type Message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

// Options controls compaction limits.
type Options struct {
	MaxTokens int // default 4000 (estimate: 1 token ≈ 4 chars)
	KeepLast  int // verbatim trailing turns; default 6
}

// Result holds compacted messages and accounting metrics.
type Result struct {
	Messages     []Message `json:"messages"`
	TokensBefore int       `json:"tokens_before"`
	TokensAfter  int       `json:"tokens_after"`
	DroppedTurns int       `json:"dropped_turns"`
}

// EstimateTokens approximates token count conservatively (1 token ≈ 4 chars).
func EstimateTokens(msgs []Message) int {
	total := 0
	for _, m := range msgs {
		total += (len(m.Content) + 3) / 4
		total += 4 // role/overhead
	}
	return total
}

// Compact trims and summarizes msgs under opts.MaxTokens without calling an LLM.
func Compact(msgs []Message, opts Options) Result {
	if opts.MaxTokens <= 0 {
		opts.MaxTokens = 4000
	}
	if opts.KeepLast <= 0 {
		opts.KeepLast = 6
	}
	before := EstimateTokens(msgs)
	if before <= opts.MaxTokens {
		return Result{Messages: append([]Message(nil), msgs...), TokensBefore: before, TokensAfter: before}
	}

	var sys []Message
	var body []Message
	for _, m := range msgs {
		if m.Role == "system" && len(body) == 0 {
			sys = append(sys, m)
		} else {
			body = append(body, m)
		}
	}
	keep := opts.KeepLast
	if keep > len(body) {
		keep = len(body)
	}
	older := body[:len(body)-keep]
	tail := append([]Message(nil), body[len(body)-keep:]...)

	// Cap oversized individual messages in tail so one huge tool output cannot blow the budget.
	perMsgCap := (opts.MaxTokens * 4) / (keep + 1)
	if perMsgCap < 200 {
		perMsgCap = 200
	}
	for i := range tail {
		if len(tail[i].Content) > perMsgCap {
			dropped := len(tail[i].Content) - perMsgCap
			tail[i].Content = tail[i].Content[:perMsgCap] + fmt.Sprintf("\n… [truncado: %d bytes]", dropped)
		}
	}

	var out []Message
	out = append(out, sys...)
	dropped := 0
	if len(older) > 0 {
		var sb strings.Builder
		sb.WriteString("Resumen compacto de turnos anteriores:\n")
		var important []string
		var rest []string
		for _, m := range older {
			line := strings.TrimSpace(strings.ReplaceAll(m.Content, "\n", " "))
			if line == "" {
				dropped++
				continue
			}
			if len(line) > 120 {
				line = line[:120] + "…"
			}
			low := strings.ToLower(line)
			entry := fmt.Sprintf("- [%s] %s\n", m.Role, line)
			if strings.Contains(low, "error") || strings.Contains(low, "fail") ||
				strings.Contains(low, "panic") || strings.Contains(low, "sha") ||
				strings.Contains(low, ".go") || strings.Contains(low, ".md") {
				important = append(important, entry)
			} else {
				rest = append(rest, entry)
			}
			dropped++
		}
		for _, e := range important {
			sb.WriteString(e)
		}
		for _, e := range rest {
			sb.WriteString(e)
		}
		summary := sb.String()
		maxSummaryChars := opts.MaxTokens * 2
		if len(summary) > maxSummaryChars {
			summary = summary[:maxSummaryChars] + "\n… [resumen truncado]"
		}
		out = append(out, Message{Role: "system", Content: summary})
	}
	out = append(out, tail...)
	for len(out) > len(sys)+1 && EstimateTokens(out) > opts.MaxTokens {
		// Drop oldest remaining non-system message until strictly within budget.
		rm := len(sys)
		out = append(out[:rm], out[rm+1:]...)
		dropped++
	}
	return Result{
		Messages:     out,
		TokensBefore: before,
		TokensAfter:  EstimateTokens(out),
		DroppedTurns: dropped,
	}
}
