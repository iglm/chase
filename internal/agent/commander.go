package agent

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/iglm/chase/internal/session"
)

// Commander por dentro (Bloque 7): una tarea grande numerada se
// parte ANTES de enrutar; ninguna palabra secuestra el conjunto.
// Cada parte corre por el router completo (con su compuerta), la
// que falla se declara en su fila y las demás llegan igual.
var commanderPartRe = regexp.MustCompile(`(?m)^\s*(\d{1,2})[.)]\s+`)

func splitCommanderParts(msg string) []string {
	locs := commanderPartRe.FindAllStringSubmatchIndex(msg, -1)
	if len(locs) < 3 {
		return nil
	}
	// Numeración 1..N en orden, si no, no es tarea multipartes.
	for i, l := range locs {
		if msg[l[2]:l[3]] != fmt.Sprint(i+1) {
			return nil
		}
	}
	parts := make([]string, 0, len(locs))
	for i, l := range locs {
		end := len(msg)
		if i+1 < len(locs) {
			end = locs[i+1][0]
		}
		part := strings.TrimSpace(msg[l[1]:end])
		if part != "" {
			parts = append(parts, part)
		}
	}
	if len(parts) < 3 {
		return nil
	}
	return parts
}

func (a *Agent) commanderAnswer(msg string, sess *session.Session) (Reply, bool) {
	parts := splitCommanderParts(msg)
	if parts == nil {
		return Reply{}, false
	}
	var b strings.Builder
	fmt.Fprintf(&b, "Tarea de %d partes, resuelta parte por parte:\n", len(parts))
	in, out := 0, 0
	for i, part := range parts {
		rep, err := a.answerInner(part, false, sess)
		text := strings.TrimSpace(rep.Text)
		if err != nil || text == "" {
			text = "fallida declarada: esta parte no verificó; las demás siguen."
		}
		// Una fila por parte, sin volcar bloques internos.
		text = strings.Join(strings.Fields(text), " ")
		if len([]rune(text)) > 600 {
			text = string([]rune(text)[:600]) + "…"
		}
		fmt.Fprintf(&b, "\n%d. %s", i+1, text)
		in += rep.Input
		out += rep.Output
	}
	return Reply{Text: b.String(), Route: "commander", Input: in, Output: out}, true
}
