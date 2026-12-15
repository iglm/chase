// Package packer builds the smallest useful prompt: a short fixed
// system line, the top memory snippets that fit the budget, and the
// question. No conversation history, no skill catalog, no tool dumps.
// Skills are an index of one-liners; a skill body loads only when its
// trigger matches, and even then it must fit the same budget.
package packer

import (
	"fmt"
	"strings"

	"github.com/iglm/agente-liviano-go/internal/budget"
	"github.com/iglm/agente-liviano-go/internal/memory"
)

const SystemLine = "Eres un agente personal. Responde en español, natural y completo, " +
	"solo con la memoria citada; si falta, dilo. Cita la fuente entre corchetes."

// Pack returns the prompt and its estimated input tokens. Snippets are
// added by relevance until the budget fills; the question always fits.
func Pack(question string, snippets []memory.Snippet, maxInputTokens int) (string, int) {
	var b strings.Builder
	b.WriteString(SystemLine)
	b.WriteString("\n\nMemoria:\n")
	used := budget.EstimateTokens(SystemLine) + budget.EstimateTokens(question) + 20
	for _, s := range snippets {
		line := fmt.Sprintf("[%s] %s\n", s.Path, s.Text)
		cost := budget.EstimateTokens(line)
		if used+cost > maxInputTokens {
			continue
		}
		used += cost
		b.WriteString(line)
	}
	b.WriteString("\nPregunta: ")
	b.WriteString(question)
	prompt := b.String()
	return prompt, budget.EstimateTokens(prompt)
}

// SkillIndex renders skill one-liners (~15 tokens each) instead of
// loading every skill body into every turn.
type Skill struct {
	Name    string
	Summary string
	Trigger string
	Body    string // loaded only on match
}

func SkillIndex(skills []Skill) string {
	var b strings.Builder
	for _, s := range skills {
		fmt.Fprintf(&b, "- %s: %s\n", s.Name, s.Summary)
	}
	return b.String()
}

// MatchSkill returns the first skill whose trigger appears in msg.
func MatchSkill(skills []Skill, msg string) *Skill {
	low := strings.ToLower(msg)
	for i := range skills {
		if skills[i].Trigger != "" && strings.Contains(low, strings.ToLower(skills[i].Trigger)) {
			return &skills[i]
		}
	}
	return nil
}
