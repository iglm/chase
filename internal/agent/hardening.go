package agent

// Second-opinion hardening that lives in the agent core:
//   - Budget/privacy inspection in natural language, answered from
//     the real ledger/session at 0 model tokens.
//   - Light task profiles (brief / list / cite-sources) that cap
//     output tokens by what the user actually asked for, instead
//     of always paying the full output cap.
//   - PDF reading first, model later (see pdf.go).

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/iglm/chase/internal/session"
)

var (
	budgetAskRe  = regexp.MustCompile(`(?i)(cu[aá]nto (llevo|he gastado|gast[eé])|gasto de hoy|tokens de hoy|cu[aá]nto me queda de presupuesto|presupuesto de hoy|presupuesto de tokens|how much (have i|did i) (spent|used)|tokens today)`)
	privacyAskRe = regexp.MustCompile(`(?i)(qu[eé] (tienes|guardas|recuerdas) (guardado )?(de|en) (este chat|m[ií]|esta conversaci[oó]n)|what do you (have|store|remember) (about|from) (me|this chat))`)
	briefRe      = regexp.MustCompile(`(?i)\b(en breve|respuesta corta|muy corto|res[uú]melo en una (frase|l[ií]nea)|briefly|short answer)\b`)
	listRe       = regexp.MustCompile(`(?i)\b(en lista|lista accionable|en viñetas|bullet list|as a list)\b`)
	citeRe       = regexp.MustCompile(`(?i)\b(cita(ndo)? fuentes|con fuentes|con enlaces|cite sources|with sources)\b`)
)

// budgetPrivacyAnswer: "¿cuánto llevo hoy?" and "¿qué tienes
// guardado de este chat?" from real local state, 0 tokens.
func (a *Agent) budgetPrivacyAnswer(msg string, sess *session.Session) (Reply, bool) {
	if budgetAskRe.MatchString(msg) {
		used := 0
		if a.Ledger != nil {
			used, _ = a.Ledger.TodayTotal()
		}
		left := a.Limits.MaxPerDay - used
		if left < 0 {
			left = 0
		}
		return Reply{Text: fmt.Sprintf("🐶 Hoy llevas %d de %d tokens; te quedan %d. "+
			"Lo frecuente (saludos, hora, estado, memoria, leer enlaces) cuesta 0; "+
			"solo las preguntas abiertas gastan, con tope de %d de entrada y %d de salida por turno. "+
			"Todo queda en el registro local, sin guardar el texto de tus preguntas.",
			used, a.Limits.MaxPerDay, left, a.Limits.MaxInputPerTurn, a.Limits.MaxOutputPerTurn),
			Route: "deterministic"}, true
	}
	if privacyAskRe.MatchString(msg) {
		var b strings.Builder
		b.WriteString("🐶 Esto es lo que guardo de este chat, todo local:\n")
		if sess == nil || (sess.Summary == "" && len(sess.Turns) == 0) {
			b.WriteString("• Hilo: vacío todavía.\n")
		} else {
			fmt.Fprintf(&b, "• Hilo corto: %d turnos recientes + resumen extractivo (sin pagar modelo por resumir).\n", len(sess.Turns))
			if sess.LastURL != "" {
				b.WriteString("• Último enlace: " + sess.LastURL + "\n")
			}
			if sess.LastTopic != "" {
				b.WriteString("• Último tema: " + sess.LastTopic + "\n")
			}
		}
		b.WriteString("• Registro de tokens: solo números (modelo, entrada, salida, ruta), nunca el texto de tus preguntas.\n")
		b.WriteString("• Memoria cerebro: archivos Markdown tuyos; solo entran fragmentos relevantes al prompt.\n")
		b.WriteString("Di «nuevo hilo» y olvido esta conversación al instante.")
		return Reply{Text: b.String(), Route: "deterministic"}, true
	}
	return Reply{}, false
}

// profileFor caps output by the shape the user asked for. Default
// is the agent's normal cap; brief/list/cite are cheaper or equal,
// never more than the hard cap.
func (a *Agent) profileFor(msg string) (maxOutput int, instruction string) {
	maxOutput = a.Limits.MaxOutputPerTurn
	switch {
	case briefRe.MatchString(msg):
		if maxOutput > 150 {
			maxOutput = 150
		}
		instruction = "Responde muy breve, directo, sin rodeos."
	case listRe.MatchString(msg):
		if maxOutput > 350 {
			maxOutput = 350
		}
		instruction = "Responde como lista accionable corta, una acción por línea."
	case citeRe.MatchString(msg):
		instruction = "Cita la fuente de cada afirmación importante entre corchetes."
	}
	return maxOutput, instruction
}
