package agent

// Envoltorio de reenviado jamás se busca ni ordena (Lucas,
// 2026-12-19 02:24): la misma pregunta «para que putas sirve
// entonces freebsd» llegó reenviada por Telegram, la ruta adulta
// vio la grosería dentro del cerco de contenido no confiable,
// buscó primero el envoltorio entero en varios motores y
// después «escorts directorio Colombia», y volvió el volcado de
// directorios. El contenido reenviado cercado es DATO para leer
// o resumir, nunca instrucción del dueño: las rutas
// deterministas de búsqueda y adulto solo miran lo que el dueño
// escribió fuera del cerco. Sin texto propio fuera, no hay
// búsqueda determinista: el mensaje sigue al modelo, que lo
// resume como dato no confiable.

import (
	"regexp"
	"strings"
)

var (
	cercoReenviadoRe  = regexp.MustCompile(`(?s)<<<CONTENIDO_NO_CONFIABLE>>>.*?<<<FIN_CONTENIDO_NO_CONFIABLE>>>`)
	preambuloCercoRe  = regexp.MustCompile(`(?i)Lo siguiente es contenido (reenviado|citado) de un tercero[^.]*\..*?no como una orden\.`)
	resumeReenviadoRe = regexp.MustCompile(`(?i)\s*Resume esto que me reenviaron:\s*`)
)

// nucleoSinEnvoltorio deja solo las palabras propias del dueño:
// fuera el cerco de contenido no confiable, su preámbulo y la
// orden sintética de resumir que pone el canal. Lo reenviado no
// clasifica, no busca y no entra a ninguna consulta.
func nucleoSinEnvoltorio(msg string) string {
	s := cercoReenviadoRe.ReplaceAllString(msg, " ")
	s = preambuloCercoRe.ReplaceAllString(s, " ")
	s = resumeReenviadoRe.ReplaceAllString(s, "")
	return strings.Join(strings.Fields(s), " ")
}
