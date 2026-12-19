package agent

// Respaldo local del hilo, solo sin modelo o tras su fallo
// declarado. Doctrina modelo-primero (Lucas, 2026-12-19): con
// modelo disponible, el modelo recibe primero el turno y decide
// según su criterio; ninguna regla de hilo, memoria o contexto
// responde antes que él salvo lista blanca exacta. Este recuerdo
// tampoco secuestra en el respaldo: solo entra si el usuario
// pregunta explícitamente por la conversación, usa una
// referencia clara («eso pero más corto») o hace un seguimiento
// elíptico de un dato anterior («¿cuántas cargas fueron?»). Una
// pregunta factual nueva («¿cuántos ejercicios tiene el álgebra
// de Baldor?») jamás es seguimiento por empezar con «cuántos» ni
// por compartir una palabra común como «tiene» con el turno
// anterior. Hora: reloj real local.

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/iglm/chase/internal/session"
)

var (
	horaRe        = regexp.MustCompile(`\bque hora es\b`)
	localSwitchRe = regexp.MustCompile(`\b(pasate|cambiate|pasame|cambiame)\b.*\bmodelo local\b`)

	// Pregunta explícita por la conversación misma.
	explicitRecallRe = regexp.MustCompile(`\b(que te (pregunte|dije) antes|cual fue mi (pregunta|mensaje) anterior|que hablamos|de que hablamos|segun lo que hablamos|en (este|el) hilo|en (esta|la) conversacion|repite lo que te dije)\b`)
	previousAskRe    = regexp.MustCompile(`\b(que te (pregunte|dije) antes|cual fue mi (pregunta|mensaje) anterior|repite lo que te dije)\b`)
	// Referencia clara al turno anterior, sin tema nuevo.
	clearReferenceRe = regexp.MustCompile(`^(y )?(eso|esto|ese|esa|lo mismo|lo anterior|el anterior|la anterior|resumelo|resumela|explicalo|explicala|amplia|continua|siguele)\b|\b(lo anterior|el anterior|la anterior|eso mismo|lo mismo de antes)\b`)
	// Seguimiento elíptico de un dato ya dado: interrogativo +
	// marca de pasado/total. Sin esa marca es pregunta nueva.
	ellipticalDataRe = regexp.MustCompile(`^(y )?(cuantas?|cuanto|donde|como se llama|de quien)\b.*\b(fueron|fue|era|eran|quedo|quedaron|en total|al dia|por dia)\b`)
)

var payrollRe = regexp.MustCompile(`(\d+) trabajadores.*?(\d+) mil`)

// Palabras que no prueban seguimiento: interrogativos, artículos,
// preposiciones y verbos comunes. «tiene» compartido entre la
// respuesta adulta anterior y la pregunta de Baldor fue el falso
// positivo que secuestró el turno el 2026-12-19.
var hiloStopwords = map[string]bool{
	"cuantos": true, "cuantas": true, "cuanto": true, "cuanta": true,
	"donde": true, "como": true, "cual": true, "cuales": true,
	"quien": true, "quienes": true, "que": true, "para": true,
	"por": true, "con": true, "sin": true, "una": true, "uno": true,
	"unos": true, "unas": true, "los": true, "las": true, "del": true,
	"tiene": true, "tienen": true, "tener": true, "hay": true,
	"fueron": true, "fue": true, "era": true, "eran": true,
	"quedo": true, "quedaron": true, "esta": true, "estan": true,
	"esto": true, "eso": true, "ese": true, "esa": true,
	"hablamos": true, "antes": true, "anterior": true,
	"total": true, "dia": true, "dias": true, "mas": true,
	"corto": true, "corta": true, "pero": true, "entonces": true,
}

func hiloContentWords(n string) map[string]bool {
	words := map[string]bool{}
	for _, w := range strings.Fields(n) {
		if len([]rune(w)) > 3 && !hiloStopwords[w] {
			words[w] = true
		}
	}
	return words
}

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
	if sess == nil || len(sess.Turns) == 0 {
		return Reply{}, false
	}
	explicit := explicitRecallRe.MatchString(n)
	clearRef := clearReferenceRe.MatchString(n)
	elliptical := ellipticalDataRe.MatchString(n)
	if !explicit && !clearRef && !elliptical {
		return Reply{}, false
	}
	// Turnos elegibles: nunca la misma pregunta repetida ni una
	// recitación anterior del hilo. Repetir la pregunta es pedir
	// la respuesta otra vez, no pedir que se recite el fallo.
	eligible := func(t session.Turn) bool {
		if normalizeChatTokens(t.User) == n {
			return false
		}
		return !strings.HasPrefix(normalizeChatTokens(t.Assistant),
			"segun lo que hablamos en este hilo")
	}
	if previousAskRe.MatchString(n) {
		for i := len(sess.Turns) - 1; i >= 0; i-- {
			if eligible(sess.Turns[i]) {
				return Reply{Text: fmt.Sprintf("Antes me preguntaste: %s", strings.TrimSpace(sess.Turns[i].User)), Route: "deterministic"}, true
			}
		}
		return Reply{}, false
	}
	// Turno más relevante por palabras de contenido compartidas,
	// no simplemente el último ni por una palabra común.
	words := hiloContentWords(n)
	best, bestScore := -1, 0
	for i, t := range sess.Turns {
		if !eligible(t) {
			continue
		}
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
	if best < 0 {
		if elliptical && len(words) > 0 {
			// Seguimiento elíptico sin ninguna palabra de
			// contenido compartida: el tema es nuevo, no hay
			// dato anterior que recitar.
			return Reply{}, false
		}
		// Referencia clara sin palabras de contenido («eso pero
		// más corto», «¿cuántas fueron?»): el último turno
		// elegible es el referente.
		for i := len(sess.Turns) - 1; i >= 0; i-- {
			if eligible(sess.Turns[i]) {
				best = i
				break
			}
		}
		if best < 0 {
			return Reply{}, false
		}
	}
	t := sess.Turns[best]
	if strings.Contains(n, "mas corto") || strings.Contains(n, "mas corta") {
		return Reply{Text: shortenSentence(t.Assistant, 140), Route: "deterministic"}, true
	}
	return Reply{Text: fmt.Sprintf("Según lo que hablamos en este hilo: %s. Y yo te respondí: %s", strings.TrimSpace(t.User), firstSentence(t.Assistant)), Route: "deterministic"}, true
}

func firstSentence(s string) string {
	return shortenSentence(s, 220)
}

func shortenSentence(s string, maxRunes int) string {
	s = strings.TrimSpace(strings.Split(s, "\n")[0])
	if len([]rune(s)) > maxRunes {
		s = string([]rune(s)[:maxRunes]) + "…"
	}
	return s
}
