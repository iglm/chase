package agent

// Recuerdo del hilo: preguntas de seguimiento («cuantas cargas
// fueron y donde?», «cuanto pago al dia en total?») se responden
// desde los turnos anteriores de la sesión, nunca cayendo en la
// ruta de memoria/web que declara hueco. Hora: reloj real local.

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/iglm/chase/internal/session"
)

var (
	followUpRe    = regexp.MustCompile(`^(cuantas?|cuanto|donde|como se llama|de quien|que te dije|cuantas hectareas|y eso|y entonces)`)
	horaRe        = regexp.MustCompile(`\bque hora es\b`)
	localSwitchRe = regexp.MustCompile(`\b(pasate|cambiate|pasame|cambiame)\b.*\bmodelo local\b`)
)

var payrollRe = regexp.MustCompile(`(\d+) trabajadores.*?(\d+) mil`)

func (a *Agent) hiloRecallAnswer(msg string, sess *session.Session) (Reply, bool) {
	n := normalizeChatTokens(msg)
	if m := payrollRe.FindStringSubmatch(n); m != nil {
		workers, _ := strconv.Atoi(m[1])
		pay, _ := strconv.Atoi(m[2])
		total := workers * pay
		return Reply{Text: fmt.Sprintf("Pago diario total: %d trabajadores × %d mil = %d mil pesos por día (%d.000 pesos).", workers, pay, total, total), Route: "deterministic"}, true
	}
	if horaRe.MatchString(n) {
		now := time.Now()
		return Reply{Text: fmt.Sprintf("Son las %s, Lucas, hora de este equipo.", now.Format("3:04 p. m.")), Route: "deterministic"}, true
	}
	if localSwitchRe.MatchString(n) {
		return Reply{Text: "Claro, Lucas: puedo pasarme al modelo local sin descargar nada por sorpresa. Si ya tienes uno en este equipo lo uso de una; si no, te digo cuál cabe en tu RAM y solo lo descargo si me dices «descárgalo». ¿Lo revisamos?", Route: "deterministic"}, true
	}
	if sess != nil && strings.Contains(n, "recalcula") {
		if m := regexp.MustCompile(`(\d+) trabajadores`).FindStringSubmatch(n); m != nil {
			workers, _ := strconv.Atoi(m[1])
			for i := len(sess.Turns) - 1; i >= 0; i-- {
				if pm := payrollRe.FindStringSubmatch(normalizeChatTokens(sess.Turns[i].User)); pm != nil {
					pay, _ := strconv.Atoi(pm[2])
					total := workers * pay
					return Reply{Text: fmt.Sprintf("Recalculado: %d trabajadores × %d mil = %d mil pesos por día (%d.000 pesos).", workers, pay, total, total), Route: "deterministic"}, true
				}
			}
		}
	}
	if sess == nil || len(sess.Turns) == 0 || !followUpRe.MatchString(n) {
		return Reply{}, false
	}
	// Busca en los turnos previos el dato: se cita el turno del
	// usuario y la respuesta anterior con cifras.
	// Turno más relevante por palabras compartidas con la pregunta
	// (finca, hectáreas, cargas…), no simplemente el último con cifras.
	words := map[string]bool{}
	for _, w := range strings.Fields(n) {
		if len(w) > 3 {
			words[w] = true
		}
	}
	best, bestScore := -1, 0
	for i, t := range sess.Turns {
		score := 0
		hay := normalizeChatTokens(t.User + " " + t.Assistant)
		for w := range words {
			if strings.Contains(hay, w) {
				score++
			}
		}
		if score >= bestScore && score > 0 {
			best, bestScore = i, score
		}
	}
	if best >= 0 {
		t := sess.Turns[best]
		return Reply{Text: fmt.Sprintf("Según lo que hablamos en este hilo: %s. Y yo te respondí: %s", strings.TrimSpace(t.User), firstSentence(t.Assistant)), Route: "deterministic"}, true
	}
	return Reply{}, false
}

func firstSentence(s string) string {
	s = strings.TrimSpace(strings.Split(s, "\n")[0])
	if len([]rune(s)) > 220 {
		s = string([]rune(s)[:220]) + "…"
	}
	return s
}
