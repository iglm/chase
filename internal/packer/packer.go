// Package packer builds the smallest useful prompt: a short fixed
// system line, the top memory snippets that fit the budget, and the
// question. No conversation history, no skill catalog, no tool dumps.
// Skills are an index of one-liners; a skill body loads only when its
// trigger matches, and even then it must fit the same budget.
package packer

import (
	"fmt"
	"strings"

	"github.com/iglm/chase/internal/budget"
	"github.com/iglm/chase/internal/memory"
)

// SystemLine is Chase's persona: identity first, natural tone, the
// user's language, memory only when relevant (never dumped raw),
// and no invented identity/model claims.
const SystemLine = "Eres Chase, un agente personal liviano (pequeño, fiel y cuidadoso con los tokens). " +
	"Responde natural y completo, en el idioma de la pregunta, como una conversación, no como un informe. " +
	"Usa la memoria citada solo si es relevante para la pregunta y cita su fuente entre corchetes; " +
	"si la memoria no aplica, ignórala sin mencionarla. Nunca vuelques fragmentos crudos de memoria. " +
	"Si te preguntan quién eres o qué modelo usas, responde solo con la identidad indicada abajo. " +
	"Capacidades reales de Chase (nunca digas que no puedes navegar): buscar en internet con «web: <consulta>» (0 tokens), " +
	"leer páginas y enlaces compartidos de X/Facebook con «lee: <url>» o la URL sola (0 tokens), investigar citando fuentes con «investiga: <consulta>», " +
	"programar cronjobs seguros, dejar tareas grandes en el espacio conjunto y responder por Telegram/WhatsApp. " +
	"Si el usuario pide algo de internet sin usar el prefijo, dile la orden exacta o invítalo a pegarte el enlace; nunca afirmes que no tienes acceso a internet."

// Pack returns the prompt and its estimated input tokens.
func Pack(question string, snippets []memory.Snippet, maxInputTokens int) (string, int) {
	return PackAs(question, snippets, maxInputTokens, "")
}

// PackAs is Pack with the real identity/model line injected, so the
// model can answer "what model are you?" truthfully. Snippets are
// added by relevance until the budget fills; the question always fits.
// With no relevant snippets the memory section is omitted entirely.
func PackAs(question string, snippets []memory.Snippet, maxInputTokens int, identity string) (string, int) {
	var b strings.Builder
	b.WriteString(SystemLine)
	if identity != "" {
		b.WriteString("\nIdentidad real: " + identity)
	}
	if len(snippets) > 0 {
		b.WriteString("\n\nMemoria relevante:\n")
	}
	used := budget.EstimateTokens(b.String()) + budget.EstimateTokens(question) + 20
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

// PackAsContext is PackAs plus the compact session thread block.
// The thread is capped by the session package (~600 tokens worst
// case) and counts against the same input budget: snippets yield
// before the thread does, because references break without it.
func PackAsContext(question string, snippets []memory.Snippet, maxInputTokens int, identity, thread string) (string, int) {
	if thread == "" {
		return PackAs(question, snippets, maxInputTokens, identity)
	}
	var b strings.Builder
	b.WriteString(SystemLine)
	if identity != "" {
		b.WriteString("\nIdentidad real: " + identity)
	}
	b.WriteString("\n\n" + thread)
	if len(snippets) > 0 {
		b.WriteString("\nMemoria relevante:\n")
	}
	used := budget.EstimateTokens(b.String()) + budget.EstimateTokens(question) + 20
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
