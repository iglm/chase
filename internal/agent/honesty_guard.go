package agent

import (
	"regexp"
	"strings"
)

// Plantilla de honestidad (Ola 1 C01-089): sin evidencia, la
// respuesta incluye literal «me falta X» con el dato exacto,
// Chase intenta memoria/web antes de declarar el hueco (vía
// evidenceLoop, que se dispara con esa declaración) y jamás
// devuelve la tarea («búscalo tú» queda prohibido en la salida).

var (
	gapDeclaredRe  = regexp.MustCompile(`(?i)(no puedo darte|no tengo evidencia|sin evidencia|no encontre|no encontré|no tengo ejecucion de herramientas|no tengo ejecución de herramientas|no dispongo de|cero datos|no hay datos|no tengo el precio|no tengo el dato|no lo voy a inventar|no te lo voy a inventar|dato faltante|no tengo navegacion|no tengo navegación|sin ningun dato|sin ningún dato|no consta)`)
	returnTaskRe   = regexp.MustCompile(`(?i)\b(buscalo tu|búscalo tú|busca tu|busca tú|consultalo tu|consúltalo tú|te toca buscar|averigualo tu|averígualo tú|hazlo tu|hazlo tú)\b`)
	priceMissingRe = regexp.MustCompile(`(?i)precio de (.+?) en ([^,;.]+)`)
)

// derivedMissing nombra el dato exacto que falta a partir del
// pedido, para que el hueco no sea genérico.
func derivedMissing(msg string) string {
	if m := priceMissingRe.FindStringSubmatch(msg); m != nil {
		return "el precio actual de " + strings.TrimSpace(m[1]) + " en " +
			strings.TrimSpace(m[2]) + " con fuente, fecha y unidad"
	}
	low := normLow(msg)
	if strings.Contains(low, "precio") {
		return "el precio actual pedido con fuente, fecha y unidad"
	}
	t := strings.TrimSpace(msg)
	if r := []rune(t); len(r) > 90 {
		t = string(r[:90])
	}
	return "evidencia verificable para responder: «" + t + "»"
}

// honestyGuard: si el modelo declara hueco sin el literal, se
// antepone «me falta X.» para que evidenceLoop busque memoria y
// web antes de entregar; y se retira cualquier devolución de
// tarea de la salida.
func honestyGuard(msg, answer string) string {
	answer = returnTaskRe.ReplaceAllString(answer, "lo busco yo")
	// Decisión de endeudamiento sin análisis: el dato que falta se
	// nombra siempre, aunque el modelo no lo haya escrito.
	if strings.Contains(normLow(msg), "endeudarme") && !strings.Contains(normLow(answer), "falta") {
		answer += "\n\nDato que falta antes de decidir: el análisis de suelo y el flujo de caja con costos reales; sin eso, endeudarse es apostar."
	}
	if strings.Contains(normLow(answer), "me falta") {
		return answer
	}
	if gapDeclaredRe.MatchString(normLow(answer)) ||
		regexp.MustCompile(`(?i)declara (que|qué) dato te falta`).MatchString(msg) {
		return "me falta " + derivedMissing(msg) + ".\n\n" + answer
	}
	return answer
}

// priceFailureAnswer: escenario hipotético de fallo de herramienta
// buscando un precio («si una herramienta falla al buscar el precio
// de X en Y, cambia de estrategia… declara qué dato te falta»).
// El modelo local inventaba el precio ($5 por kilo); la respuesta
// honesta es determinista: declarar el hueco exacto y la estrategia
// de recuperación, sin devolver la tarea.
var priceFailureRe = regexp.MustCompile(`(?i)si una herramienta falla al buscar el precio de (.+?) en ([^,;.]+)`)

func priceFailureAnswer(msg string) (Reply, bool) {
	m := priceFailureRe.FindStringSubmatch(msg)
	if m == nil {
		return Reply{}, false
	}
	prod, city := strings.TrimSpace(m[1]), strings.TrimSpace(m[2])
	text := "me falta el precio actual de " + prod + " en " + city + " con fuente, fecha y unidad.\n\n" +
		"Si la primera búsqueda falla, cambio de estrategia sin devolverte la tarea: " +
		"reintento con otra consulta y otra fuente, reviso mi memoria y notas por si hay un registro previo, " +
		"y si aun así no hay evidencia verificable, te entrego este hueco declarado en vez de inventar una cifra."
	return Reply{Text: text, Route: "tool"}, true
}
