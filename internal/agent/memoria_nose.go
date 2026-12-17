package agent

// «No sé» correcto (frente 4): una pregunta explícita por un dato
// personal o por lo que Chase recuerda se responde desde la
// memoria de primera mano o se declara el hueco — nunca la
// inventa el modelo. Solo secuestra formas inequívocas y cortas:
//
//   - «según tu memoria / en tu memoria / qué recuerdas de… /
//     qué te dije sobre…»: con aciertos cita los fragmentos; sin
//     aciertos, «no sé» con el hueco nombrado.
//   - «cuál es mi <dato personal>»: con aciertos sigue al modelo
//     con la evidencia cercada (síntesis natural); sin aciertos,
//     «no sé» determinista a 0 tokens.
//   - Si solo hay un hecho externo en cuarentena, se declara
//     como externo sin confirmar, sin citarlo como hecho: la
//     procedencia manda sobre la fluidez.

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/iglm/chase/internal/notes"
)

var (
	memoriaExplicitaRe = regexp.MustCompile(`(?i)\b(seg[uú]n tu memoria|en tu memoria|de tu memoria|` +
		`qu[eé] recuerdas|recuerdas (mi|mis|cu[aá]l|cu[aá]ndo|d[oó]nde|qu[eé])|` +
		`qu[eé] te dije|qu[eé] sabes de m[ií]|what do you remember|according to your memory)\b`)
	datoPersonalRe = regexp.MustCompile(`(?i)\b(cu[aá]l es mi|cu[aá]ndo es mi|d[oó]nde (queda|est[aá]|vive) mi|` +
		`c[oó]mo se llama mi|what is my|when is my)\s+` +
		`(comida|color|plato|bebida|canci[oó]n|libro|pel[ií]cula)\s+favorit[oa]\b|` +
		`\b(cu[aá]l es mi|cu[aá]ndo es mi|c[oó]mo se llama mi)\s+` +
		`(talla|cumplea[nñ]os|finca|perro|gato|esposa|esposo|hijo|hija|alergia|altura|edad|apodo|mascota)\b`)
)

// La forma general de privacidad («¿qué recuerdas de mí?», sin
// tema) es de budgetPrivacyAnswer, no de esta ruta.
var memoriaCompuestaRe = regexp.MustCompile(`(?i)\b(calcula|c[aá]lculo|cruza|adem[aá]s|y tambi[eé]n|y dime|cu[aá]ntas|cu[aá]ntos)\b`)

var memoriaGeneralRe = regexp.MustCompile(`(?i)^\s*¿?\s*qu[eé] (recuerdas|guardas|tienes|sabes) (guardado )?(de|en) (m[ií]|este chat|esta conversaci[oó]n)\s*\??\s*$`)

// memoriaNoSeAnswer devuelve (respuesta, true) solo cuando la
// pregunta es de memoria personal y toca responder o declarar.
// Corre temprano, antes de la búsqueda web y del resumen de
// privacidad: ambos secuestraban el dato personal («qué
// recuerdas de mi talla» como resumen, «cuál es mi color
// favorito» como búsqueda en internet).
func (a *Agent) memoriaNoSeAnswer(msg string) (Reply, bool) {
	if memoriaGeneralRe.MatchString(msg) {
		return Reply{}, false
	}
	// Prefijo explícito de web manda: el dueño pidió internet.
	low := strings.ToLower(strings.TrimSpace(msg))
	for _, pre := range []string{"web:", "lee:", "fetch:", "investiga:", "busca en internet", "busca en la web"} {
		if strings.HasPrefix(low, pre) {
			return Reply{}, false
		}
	}
	// Pedido compuesto o largo («busca en tu memoria X, cruza
	// eso con un cálculo…») no es una pregunta de memoria: es
	// trabajo mixto y sigue su ruta (swarm/modelo con evidencia).
	if len([]rune(msg)) > 140 || memoriaCompuestaRe.MatchString(msg) {
		return Reply{}, false
	}
	explicita := memoriaExplicitaRe.MatchString(msg)
	if !explicita && !datoPersonalRe.MatchString(msg) {
		return Reply{}, false
	}
	snips := a.Store.Search(msg, 4000)
	snips = append(snips, a.notesSnippets(msg)...)
	if len(snips) > 0 {
		if !explicita {
			return Reply{}, false // hay evidencia: el modelo sintetiza cercado
		}
		var b strings.Builder
		b.WriteString("Esto tengo en mi memoria de primera mano 🐶:")
		for i, s := range snips {
			if i >= 3 {
				break
			}
			fmt.Fprintf(&b, "\n\n%s %s", s.Citation(), s.Text)
		}
		return Reply{Text: b.String(), Route: "memory"}, true
	}
	// La bóveda de notas puede tener el dato aunque sea secreto
	// («qué te dije del wifi»): notesSnippets lo filtra del
	// prompt, pero la ruta de notas sí lo responde al dueño.
	if hits, err := a.notesStore().Search(msg, notes.SearchOptions{Limit: 3}); err == nil && len(hits) > 0 {
		return Reply{}, false
	}
	// Sin primera mano: si solo hay cuarentena, se nombra la
	// procedencia sin citar el dato como hecho.
	if q := a.Store.SearchQuarantine(msg, 2000); len(q) > 0 {
		return Reply{Text: fmt.Sprintf("No sé de primera mano 🐶: no lo tengo en tu memoria ni en tus notas. "+
			"Solo tengo un dato externo en cuarentena (procedencia: %s, en %s) sin confirmar por ti, "+
			"y no te lo doy como hecho. No te invento el dato; si me lo confirmas, lo guardo como tuyo.", q[0].Provenance, q[0].Path),
			Route: "memory"}, true
	}
	return Reply{Text: "No sé 🐶: no lo tengo en tu memoria ni en tus notas. No te invento el dato. " +
		"Si me lo dices («anota que…»), queda guardado y la próxima vez te lo respondo de una.",
		Route: "memory"}, true
}
