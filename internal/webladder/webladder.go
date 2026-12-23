// Package webladder cosecha Agent-Reach (MIT), Scrapling (BSD-3) y
// Lightpanda (AGPL-3.0, solo proceso externo aislado, nunca mezclado):
// escalera de lectura web sin evadir muros ni bloqueos.
package webladder

type Step string

const (
	XKit       Step = "xkit"       // solo enlaces X, regla de la casa
	Direct     Step = "directo"    // fetch simple páginas públicas
	Lightpanda Step = "lightpanda" // proceso externo aislado, JS público
	Browser    Step = "navegador"  // último recurso con aprobación
)

// Plan devuelve la escalera según el tipo de enlace. Nunca incluye
// evasión de bot-walls, login ajeno ni rotación de IP/cuentas.
func Plan(isX, needsJS bool) []Step {
	if isX {
		return []Step{XKit}
	}
	if needsJS {
		return []Step{Direct, Lightpanda, Browser}
	}
	return []Step{Direct, Browser}
}
