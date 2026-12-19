package agent

import (
	"regexp"
	"strings"
)

// capabilityScheduleAnswer resolves own-capability and scheduled
// task questions locally, in natural language, never via web.
func (a *Agent) capabilityScheduleAnswer(msg string) (Reply, bool) {
	route := ClassifyIntent(msg)
	if route != IntentCapability && route != IntentSchedule {
		return Reply{}, false
	}
	n := normalizeIntent(msg)
	if n == "que puedes hacer" || n == "qué puedes hacer" || strings.HasPrefix(n, "agenda ") || n == "automatizaciones" || strings.Contains(n, "que automatizaciones tengo") {
		return Reply{}, false // ayuda general y agenda tienen su ruta local propia
	}
	// Complete schedule orders create the real job through the
	// existing safe scheduler / automations.
	if route == IntentSchedule {
		if strings.HasPrefix(n, "crea automatizacion") || strings.HasPrefix(n, "nueva automatizacion") {
			if rep, ok := a.handsAnswer(msg); ok {
				return rep, true
			}
		}
		if rep, ok := a.naturalScheduleAnswer(msg); ok {
			return rep, true
		}
		if regexp.MustCompile(`\b(cronjobs?|cron|tarea programada|automatizacion|recordatorio)\b`).MatchString(n) {
			return Reply{Text: "Sí, puedo programarlo yo mismo aquí, sin buscar en la web 🐶. Me faltan solo estos datos: qué quieres que haga, cuándo empieza y cada cuánto se repite. Ejemplo completo: «cada día a las 7 dime el clima» o «recuérdame mañana a las 7 buscar el precio del café». Cuando me lo digas completo, lo creo de verdad, te muestro su código CRON y cómo cancelarlo con «cancela el CRON-XXXXXX».", Route: "schedule"}, true
		}
	}
	if strings.Contains(n, "cron") || strings.Contains(n, "programad") || strings.Contains(n, "recordatorio") || strings.Contains(n, "automatiza") {
		jobs := 0
		if a.Schedule != nil {
			if list, err := a.Schedule.List(); err == nil {
				jobs = len(list)
			}
		}
		return Reply{Text: "Sí, puedo hacer cronjobs y tareas programadas yo mismo, sin irme a buscar en la web 🐶. Puedo recordarte algo una vez, repetir una tarea cada día o cada ciertas horas, y correr acciones seguras de Chase sin shell: avisos, clima, precio, estado, búsqueda programada o encargos, con el mismo presupuesto de tokens. Hoy tienes " + itoa(jobs) + " trabajo(s) programado(s); pregúntame «qué tienes programado» para verlos.\n\nPara crear uno dime solo: qué hago, cuándo y cada cuánto. Ejemplo: «cada día a las 7 dime el clima» o «recuérdame mañana a las 7 buscar el precio del café». Al crearlo te muestro la prueba con su código CRON y la cancelación exacta: «cancela el CRON-XXXXXX».", Route: "schedule"}, true
	}
	return Reply{Text: "Eso es capacidad propia de Chase, así que te respondo aquí mismo sin buscar en la web 🐶. Puedo trabajar local a 0 tokens en lo frecuente, diagnosticar tu equipo, leer archivos que autorices, recordar, programar tareas y automatizaciones, hacer modo reunión local y usar modelo local o API según tu configuración. Dime qué quieres lograr y lo hago o te pido solo el dato que falte.", Route: "capability"}, true
}
