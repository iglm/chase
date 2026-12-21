package agent

// Doctrina de Lucas (2026-12-19): modelo primero para pensar,
// local primero para ejecutar, reglas para proteger, caché para
// ahorrar, modelo para verificar. Ningún router semántico local
// clasifica intención antes que el modelo. Lo local solo responde
// sin modelo en la lista blanca cerrada exacta; todo lo demás lo
// recibe primero el modelo, que según su criterio conversa o
// invoca herramientas locales/web y sintetiza la respuesta.

import (
	"regexp"
	"strings"

	"github.com/iglm/chase/internal/tools"
)

var (
	fastArithRe = regexp.MustCompile(`^[\d\s\.,\+\-\*/\(\)%]+$`)
	fastDOIRe   = regexp.MustCompile(`(?i)^10\.\d{4,9}/\S+$`)
	fastISORe   = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}([T ]\d{2}:\d{2}(:\d{2})?)?$`)
	fastConvRe  = regexp.MustCompile(`(?i)^\d+(?:[.,]\d+)?\s*(kg|g|lb|libras?|km|m|cm|mm|ha|hectareas?|litros?|ml|galones?|cargas?|arrobas?)\s+(a|en)\s+(kg|g|lb|libras?|km|m|cm|mm|ha|hectareas?|litros?|ml|galones?|cargas?|arrobas?)$`)
)

// fastPathExacto es sintaxis formal cerrada, sin efectos y sin
// interpretar intención: /hora, calc: <expresión>, sha256: <texto>,
// aritmética pura, DOI solo, fecha ISO real o conversión exacta.
// Saludos, estado en lenguaje natural, preguntas y comandos
// naturales van al modelo. Otros comandos con barra son sintaxis
// formal del dueño y se tratan como estado/comando, no como charla.
func fastPathExacto(msg string) bool {
	t := strings.TrimSpace(msg)
	if t == "" {
		return false
	}
	low := strings.ToLower(t)
	if low == "/hora" || strings.HasPrefix(low, "calc:") || strings.HasPrefix(low, "sha256:") {
		return true
	}
	for _, pre := range []string{"web:", "busca:", "lee:", "leer:", "fetch:", "gembridge:", "registra offline:", "confirma:", "programa:", "schedule:", "commander:", "swarm:", "enjambre:", "herramienta:"} {
		if strings.HasPrefix(low, pre) {
			return true
		}
	}
	if strings.HasPrefix(low, "/") {
		return true
	}
	// Descubrimiento de herramientas locales: forma explícita
	// cerrada («herramientas», «ayuda <nombre>», «busca
	// herramienta <tema>») que Go resuelve a 0 tokens sin
	// interpretar charla (0.36).
	if tools.DescubrimientoReclama(t) {
		return true
	}
	n := normalizeChatTokens(t)
	if regexp.MustCompile(`\b(eso|ese|esa|esto|ayer|anterior|mismo|misma|no|nunca|sin)\b`).MatchString(n) ||
		strings.ContainsAny(t, "«»\"") {
		return false
	}
	if fastDOIRe.MatchString(t) || fastISORe.MatchString(t) || fastConvRe.MatchString(t) {
		return true
	}
	return fastArithRe.MatchString(t) && strings.ContainsAny(t, "+-*/%") &&
		regexp.MustCompile(`\d`).MatchString(t)
}

// modeloPrimeroActivo: con modelo disponible y sin fast-path
// exacto, el turno va al modelo antes que a cualquier ruta
// semántica local. Sin modelo, la cascada local es el respaldo
// honesto declarado, no un disfraz de agente.
func (a *Agent) modeloPrimeroActivo(msg string) bool {
	return a.Client != nil && a.Client.Available() && !a.reservaBloqueada &&
		!a.modeloFalloLocal && !fastPathExacto(msg)
}
