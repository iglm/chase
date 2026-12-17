package agent

import (
	"regexp"
	"strings"
)

// Seamless routing (owner order 2026-12-16): whether Chase used a
// local tool, memory, web or the model is internal reasoning. The
// user gets the result, not a narration of the route ("0 tokens",
// "herramienta local", "le pasé al modelo solo..."). Detail stays
// available on explicit request — status, model, budget, usage,
// help, tools, how-it-works — and blockers/confirmations/citations
// are never stripped: only routing bragging is.

var seamlessMetaRe = regexp.MustCompile(`(?i)(^|[\s¿¡])(/status|status|estado|/estado|/model|/modelo|/help|/ayuda|status|estado del agente|que modelo|qué modelo|cual modelo|cuál modelo|modelo eres|modelo usas|presupuesto|cuantos tokens|cuántos tokens|0 tokens|declara que fue|tokens hoy|gasto|ahorro|informe de uso|que puedes hacer|qué puedes hacer|para que sirves|para qué sirves|herramientas|como funcionas|cómo funcionas|como trabajas|cómo trabajas|doctor|heartbeat|informe de mejoras|que cambio|qué cambió|notas de la version|notas de la versión|conectores|connectors|/connectors|lista mcp|lista cli|comportamientos de trabajo)(\s|$|[?.!])`)

var (
	// "(0 tokens)", "(local, 0 tokens)", "(tus propias frases, 0 tokens)"
	seamlessParenRe = regexp.MustCompile(`(?i)\s*\([^()\n]*(?:0 tokens|sin internet ni modelo|sin modelo|herramienta local|lectura-web-universal)[^()\n]*\)`)
	// trailing ", 0 tokens." / " a 0 tokens" / " cuesta 0 tokens" clauses
	seamlessTailRe      = regexp.MustCompile(`(?i)(?:,|;|:)?\s*(?:a\s+|con\s+|cuesta[n]?\s+|costó\s+|costo\s+)?0 tokens(?: de modelo)?\.?`)
	seamlessSinQuemarRe = regexp.MustCompile(`(?i),?\s*(?:y\s+)?sin quemar tokens\.?`)
	seamlessFrecuenteRe = regexp.MustCompile(`(?i)(?:lo frecuente|saludos, estado, hora y búsqueda en memoria|greetings, status, time and memory search)[^.\n]*(?:0 tokens|nunca llegan al modelo|never reach the model)[^.\n]*\.?\s*`)
	// whole narration sentences from model/local handoff
	seamlessSentenceRe = regexp.MustCompile(`(?i)(?:^|\n)\s*(?:busqué en tus [^.]*le pasé al modelo[^.]*\.|resuelto con herramienta local[^\n]*|herramienta local no alcanzó[^\n]*|esto costó 0 tokens\.?|usé (?:una )?herramienta local[^\n]*|consulté (?:el|al) modelo[^\n]*|el modelo solo redactó[^\n]*|sin gastar tokens[^\n]*)\n?`)
	seamlessSpacesRe   = regexp.MustCompile(`[ \t]{2,}`)
	seamlessPunctRe    = regexp.MustCompile(`\s+([.,;:])`)
	seamlessBlankRe    = regexp.MustCompile(`\n{3,}`)
)

// seamlessReply strips routing narration unless the user explicitly
// asked about the mechanism. Route/accounting fields are untouched:
// measurement stays internal in the ledger, visible in /status.
func seamlessReply(msg string, rep Reply) Reply {
	if rep.Text == "" || seamlessMetaRe.MatchString(" "+strings.ToLower(strings.TrimSpace(msg))+" ") {
		return rep
	}
	t := rep.Text
	t = seamlessSentenceRe.ReplaceAllString(t, "\n")
	t = seamlessFrecuenteRe.ReplaceAllString(t, "")
	t = seamlessParenRe.ReplaceAllString(t, "")
	t = seamlessSinQuemarRe.ReplaceAllString(t, ".")
	t = seamlessTailRe.ReplaceAllString(t, "")
	t = strings.ReplaceAll(t, "Resumen extractivo:", "Resumen:")
	t = strings.ReplaceAll(t, "hecho localmente", "hecho.")
	t = strings.ReplaceAll(t, "made locally.", "made.")
	t = seamlessPunctRe.ReplaceAllString(t, "$1")
	t = seamlessSpacesRe.ReplaceAllString(t, " ")
	t = seamlessBlankRe.ReplaceAllString(t, "\n\n")
	t = strings.TrimSpace(t)
	if t == "" {
		return rep // never deliver blank because of cosmetic stripping
	}
	rep.Text = t
	return rep
}
