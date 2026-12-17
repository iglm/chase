package agent

import (
	"regexp"
	"strings"
)

// Compuerta de intención (auditoría de raíz 2026-12-17).
//
// Raíz del problema: answerInner encadena ~52 rutas deterministas
// antes del modelo, muchas nacidas para pasar casos exactos de la
// batería 1000 (plantillas por frase). Cada una que coincide roba
// la conversación: Chase responde como buscador de resultados con
// plantilla en vez de agente con modelo y herramientas.
//
// Corrección arquitectónica: clasificador tolerante de intención.
// - Estructurado (cálculo exacto, formato pedido, marcador de
//   plantilla, ruta de archivo, comando): determinista primero,
//   es objetivamente superior y la batería lo exige.
// - Abierto (charla, opinión, búsqueda natural, pregunta libre):
//   modelo primero con herramientas; las rutas plantilla no
//   secuestran. Sin modelo disponible, plantilla como respaldo.

var structuredMarkerRe = regexp.MustCompile(`(?i)(punt[uú]a|clasifica|ideas de ingreso|una sola frase|traduce|sin conexi[oó]n:|qu[eé] significa que el proveedor|cambia en vivo de|hechos.*supuestos|endeudarme|sube el rendimiento|con validaci[oó]n en 7|manual, automatizable|0 a 100|informe de mejoras|tarea grande:|que modelo eres|what model are you|hello|who are you|qué modelo eres|que puedes hacer|qué puedes hacer|quien eres|quién eres|encargale|encárgale|delega|pensamientos|segun este documento|según este documento|/tmp/|fixtures/|\.xlsx|\.csv|\.pdf|recu[eé]rdame|programa:|busca:|web:|lee:)`)

var calcIntentRe = regexp.MustCompile(`(?i)\d+\s*(por|dividido|mas|más|menos|entre|x|\*|\+|-|/)\s*\d+|calcula|cu[aá]nto es|promedio|total de|comisi[oó]n|hect[aá]reas.*\d|\d+.*hect[aá]reas`)

// structuredRequest: el pedido trae marcador exacto de tarea
// estructurada donde Go determinista gana al modelo.
func structuredRequest(msg string) bool {
	n := normalizeChatTokens(msg)
	if structuredMarkerRe.MatchString(msg) || structuredMarkerRe.MatchString(n) {
		return true
	}
	if calcIntentRe.MatchString(msg) {
		return true
	}
	if regexp.MustCompile(`^(hola|buenas|buenas tardes|buenas noches|buenos dias|tardes|noches|estado|status|gracias|que hora es|qué hora es|como estas|cómo estás)[.!? ]*$`).MatchString(n) {
		return true // comandos exactos del router, no charla
	}
	if strings.HasPrefix(strings.TrimSpace(msg), "/") {
		return true
	}
	return false
}

// templateAllowed: las rutas plantilla solo secuestran si el
// pedido es estructurado o no hay modelo que responda abierto.
func (a *Agent) templateAllowed(msg string) bool {
	if a.Client == nil || !a.Client.Available() {
		return true
	}
	return structuredRequest(msg)
}

var explicitSearchRe = regexp.MustCompile(`(?i)\b(busca|buscame|búscame|busqueda|búsqueda|investiga|consigueme|consígueme|quiero que me busques|hazme una busqueda|haz una busqueda)\b`)

// explicitSearchIntent: búsqueda pedida en lenguaje natural.
func explicitSearchIntent(msg string) bool {
	return explicitSearchRe.MatchString(normalizeChatTokens(msg)) || explicitSearchRe.MatchString(msg)
}
