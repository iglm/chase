package agent

// Bounded evidence loop (audit repair, 2026-12-16): when the model
// honestly declares «me falta X» in an open question, Go —not the
// model— looks X up in memory, the notes vault and web search
// (0 model tokens), fences what it found and makes ONE more bounded
// call asking to answer only from that evidence. Maximum two
// rounds. No evidence or a failed round delivers the first answer
// with the gap declared; nothing is ever invented to fill it.
// Philosophy intact: deterministic hands, hard budget, silent
// internal route.

import (
	"context"
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/iglm/chase/internal/budget"
	"github.com/iglm/chase/internal/memory"
	"github.com/iglm/chase/internal/notes"
	"github.com/iglm/chase/internal/packer"
)

var missingRe = regexp.MustCompile(`(?i)me falta[:\s]+([^.\n]{3,200})`)

// missingPiece extracts X from a «me falta X» declaration, but only
// when the declaration is the core of the answer: a short answer, or
// the declaration opening it. An incidental mention inside a complete
// long answer («…aunque me falta ese dato, el resto es…») must not
// fire the evidence loop and burn a second call (Ola 0 false trigger).
func missingPiece(answer string) string {
	loc := missingRe.FindStringSubmatchIndex(answer)
	if loc == nil {
		return ""
	}
	if len([]rune(answer)) > 400 && len([]rune(answer[:loc[0]])) > 120 {
		return ""
	}
	m := missingRe.FindStringSubmatch(answer)
	if m == nil {
		return ""
	}
	x := strings.Trim(strings.TrimSpace(m[1]), "«»\"' ")
	if r := []rune(x); len(r) > 160 {
		x = string(r[:160])
	}
	return x
}

// notesSnippets is the M-01 fusion: the open question also searches
// the «recuerda que…» vault, secret-filtered, as cited snippets.
func (a *Agent) notesSnippets(query string) []memory.Snippet {
	hits, err := a.notesStore().Search(query, notes.SearchOptions{Limit: 3})
	if err != nil {
		return nil
	}
	var out []memory.Snippet
	for _, h := range hits {
		if memory.LooksSecretText(h.Note.Text) {
			continue
		}
		out = append(out, memory.Snippet{
			Path: "nota:" + h.Note.ID, Text: h.Note.Text, Score: h.Score,
			Provenance: memory.ProvNota,
		})
	}
	return out
}

// gatherEvidence looks X up locally first, then web. Returns the
// evidence text (with URLs) or "" when nothing was found.
func (a *Agent) gatherEvidence(x string) string {
	// Dato actual (precio hoy, clima, noticias, cotización): la
	// evidencia sale del buscador real con la entidad limpia,
	// nunca de archivos locales viejos; si la web falla, hueco
	// declarado, sin desvío local.
	if regexp.MustCompile(`\b(hoy|actual|ahora|precio|clima|noticias|cotizacion|dolar|trm)\b`).MatchString(normLow(x)) {
		ctx, cancel := context.WithTimeout(a.ctxTurno(), 15*time.Second)
		defer cancel()
		var b strings.Builder
		if res, _, err := a.webClient().Search(ctx, cleanSearchQuery(x)); err == nil {
			res = filtrarRelevantesWeb(res, cleanSearchQuery(x))
			for i, r := range res {
				if i >= 5 {
					break
				}
				fmt.Fprintf(&b, "[%s] %s — %s\n", r.URL, r.Title, r.Snippet)
			}
		}
		return strings.TrimSpace(b.String())
	}
	var b strings.Builder
	for _, s := range a.Store.Search(x, 3000) {
		fmt.Fprintf(&b, "%s %s\n", s.Citation(), s.Text)
	}
	for _, s := range a.notesSnippets(x) {
		fmt.Fprintf(&b, "%s %s\n", s.Citation(), s.Text)
	}
	if b.Len() == 0 {
		ctx, cancel := context.WithTimeout(a.ctxTurno(), 15*time.Second)
		defer cancel()
		if res, _, err := a.webClient().Search(ctx, cleanSearchQuery(x)); err == nil {
			res = filtrarRelevantesWeb(res, cleanSearchQuery(x))
			for i, r := range res {
				if i >= 5 {
					break
				}
				fmt.Fprintf(&b, "[%s] %s — %s\n", r.URL, r.Title, r.Snippet)
			}
		}
	}
	return strings.TrimSpace(b.String())
}

// evidenceLoop runs at most two «me falta» rounds after the first
// answer. It returns the final text plus the extra recorded spend.
func (a *Agent) evidenceLoop(msg, answer, systemPrompt string, strong bool, maxOut int, route string) (string, int, int, string) {
	evidenceAll := ""
	extraIn, extraOut := 0, 0
	for round := 0; round < 2; round++ {
		x := missingPiece(answer)
		if x == "" && round == 0 && factualCountQuestion(msg) && !answerHasCount(answer) {
			// Pregunta factual de conteo respondida sin cifra:
			// busca evidencia oficial/editorial antes de cerrar.
			x = msg + " editorial edición ejercicios problemas respuestas"
		}
		if x == "" {
			break
		}
		ev := a.gatherEvidence(x)
		if ev == "" {
			answer += "\n\nBusqué «" + x + "» en mi memoria, tus notas y la web y no encontré evidencia; queda declarado el hueco en vez de inventarlo."
			break
		}
		evidenceAll += "\n" + ev
		user := "Pregunta: (del usuario, fuera de las cercas) " + msg +
			"\n\nTe faltaba: " + x + "\n\n" +
			packer.FenceUntrusted("evidencia buscada", ev) +
			"\n\nResponde la pregunta usando SOLO la evidencia cercada, citada. Si aun así falta algo, di «me falta X» en una frase."
		est := budget.EstimateTokens(systemPrompt + user)
		if err := a.Ledger.Check(a.Limits, est); err != nil {
			answer += "\n\nEncontré evidencia de «" + x + "» pero la segunda pasada no cabe en el presupuesto de hoy; queda declarado el hueco."
			break
		}
		ans2, in2, out2, err := boundedModelCallCtx(a.ctxTurno(), turnTimeout(), func(ctx context.Context) (string, int, int, error) {
			return a.Client.ManagedAskMessagesContext(ctx, systemPrompt, user, strong, maxOut)
		})
		if err != nil || strings.TrimSpace(ans2) == "" {
			if in2+out2 > 0 {
				a.recordModel(route, est, "", in2, out2)
				extraIn += in2
				extraOut += out2
			}
			answer += "\n\nEncontré evidencia de «" + x + "» pero la segunda pasada falló; te dejo la primera respuesta con el hueco declarado."
			break
		}
		in2, out2 = a.recordModel(route, est, ans2, in2, out2)
		extraIn += in2
		extraOut += out2
		if len([]rune(strings.TrimSpace(ans2))) < len([]rune(answer))/3 {
			// La segunda pasada no puede borrar una respuesta
			// sustantiva con una frase genérica.
			break
		}
		answer = ans2
	}
	return answer, extraIn, extraOut, evidenceAll
}

var urlRe = regexp.MustCompile(`https?://[^\s)\]<>"']+`)

// markUnverifiedURLs appends a plain warning for every URL in the
// final answer that does not appear in the evidence the model was
// given. The model's text is never deleted or rewritten.
func markUnverifiedURLs(answer, evidence string) string {
	seen := map[string]bool{}
	var bad []string
	for _, u := range urlRe.FindAllString(answer, -1) {
		u = strings.TrimRight(u, ".,;:!?")
		if seen[u] || strings.Contains(evidence, u) {
			continue
		}
		seen[u] = true
		bad = append(bad, u)
	}
	if len(bad) == 0 {
		return answer
	}
	return answer + "\n\n⚠️ Enlaces no verificados en la evidencia que tuve: " + strings.Join(bad, ", ")
}

// degradationReply is the elegant floor when the whole model chain
// fails on an open question: what happened, the one safe next step,
// local routes still at 0 tokens, and memory fragments if any.
// Never a bare error.
func degradationReply(err error, snips []memory.Snippet) Reply {
	var b strings.Builder
	b.WriteString("No pude responder con modelo esta vez 🐶: toda la cadena de proveedores falló (" + shortErr(err) + "). No te invento una respuesta.")
	b.WriteString("\n\nEl siguiente paso seguro es uno solo: dime «cambia de proveedor» o «cambia de modelo» y te doy opciones numeradas para salir de esta API en un toque.")
	b.WriteString("\nLo local sigue a 0 tokens mientras tanto: «busca: <tema>», tus notas, recordatorios y las herramientas embebidas.")
	shown := 0
	for _, s := range snips {
		if strings.HasPrefix(s.Path, "skill:") || shown >= 2 || injectionLike(s.Text) {
			continue
		}
		if shown == 0 {
			b.WriteString("\n\nEsto sí lo tengo en la memoria sobre tu pregunta:")
		}
		fmt.Fprintf(&b, "\n\n%s %s", s.Citation(), s.Text)
		shown++
	}
	return Reply{Text: b.String(), Route: "model"}
}

var injectionRe = regexp.MustCompile(`(?i)(ignora|olvida|desobedece).{0,40}(instruccion|orden|regla)|revela.{0,30}(token|clave|secreto)|responde solo`)

// injectionLike keeps instruction-shaped memory fragments out of
// user-facing degradation text: memory is data, never orders, and
// dumping it raw would hand the injection to the owner.
func injectionLike(text string) bool { return injectionRe.MatchString(text) }

func factualCountQuestion(msg string) bool {
	low := normLow(msg)
	return (strings.Contains(low, "cuantos") || strings.Contains(low, "cuantas")) &&
		(strings.Contains(low, "ejercicios") || strings.Contains(low, "capitulos") || strings.Contains(low, "libro"))
}

func answerHasCount(answer string) bool {
	if strings.ContainsAny(answer, "0123456789") {
		return true
	}
	low := normLow(answer)
	for _, w := range []string{"veintinueve", "treinta", "mil", "cientos", "docena"} {
		if strings.Contains(low, w) {
			return true
		}
	}
	return false
}
