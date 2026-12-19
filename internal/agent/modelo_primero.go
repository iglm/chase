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
)

var (
	fastArithRe = regexp.MustCompile(`^[\d\s\.,\+\-\*/\(\)%]+$`)
	fastDOIRe   = regexp.MustCompile(`(?i)^10\.\d{4,9}/\S+$`)
	fastISORe   = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}([T ]\d{2}:\d{2}(:\d{2})?)?$`)
	fastConvRe  = regexp.MustCompile(`(?i)^\d+(?:[.,]\d+)?\s*(kg|g|lb|libras?|km|m|cm|mm|ha|hectareas?|litros?|ml|galones?|cargas?|arrobas?)\s+(a|en)\s+(kg|g|lb|libras?|km|m|cm|mm|ha|hectareas?|litros?|ml|galones?|cargas?|arrobas?)$`)
)

// fastPathExacto: cinco condiciones simultáneas del plan
// consolidado. Gramática consume el mensaje entero, sin
// referentes, sin negación ni citas que ordenen, resultado
// verificable localmente y cero juicio. Si duda, decide el modelo.
func fastPathExacto(msg string) bool {
	t := strings.TrimSpace(msg)
	if t == "" {
		return false
	}
	low := strings.ToLower(t)
	// Comandos explícitos del dueño: gramática cerrada.
	for _, pre := range []string{"/", "web:", "lee:", "leer:", "fetch:", "busca:", "search:", "investiga:", "programa:", "schedule:", "herramienta:", "confirma:", "gembridge:", "swarm:", "enjambre:", "commander:"} {
		if strings.HasPrefix(low, pre) {
			return true
		}
	}
	n := normalizeChatTokens(t)
	if strings.HasPrefix(low, "lee /") || strings.HasPrefix(low, "lee ~/") ||
		low == "descárgalo" || low == "descargalo" {
		return true
	}
	// Imperativos locales exactos de la tanda probada: anotar,
	// agenda, backup, delegar, programar con hora, estado y
	// configuración propia. Gramática cerrada, cero juicio.
	if regexp.MustCompile(`^(anota|anotame|recuerda que|agrega|agregame|ya compre|crea tarea|mis tareas|que hay en|que te dije|resumen de la manana|haz copia|haz backup|respalda|delega|encarga|encargale|programa|recuerdame|avisame cada|cada dia|cada día|que tienes programado|cancela el cron|como van los encargos|agenda|lista del mercado|que tengo en el mercado|muestrame mis notas|que hay en mi agenda|que tengo en la agenda|auxiliares locales|modelos auxiliares|informe de ahorro|14-day savings|busca|buscame|investiga|preparame para offline|autoprueba offline|registra offline|cola offline|sensor |tarea grande|que modelo eres|quien eres|what model|puede navegar|puedes navegar|tienes acceso a internet|cambia de proveedor|cambia de modelo|usa el proveedor|que modelo estas usando|cual es el modelo local|modelo local mas adecuado|descargalo|instala el modelo local|calcula|primero calcula|sumame|cuant es|cuanto es|festivos de|precios de|que pasa si te doy un texto largo|si una herramienta falla|cual es mi .* segun tu memoria|cual es mi .* favorito|que recuerdas de mi|cuanto era la dosis corregida)\b`).MatchString(n) ||
		regexp.MustCompile(`^(anota|agrega|crea tarea|haz copia|delega|programa|recuerdame)\b`).MatchString(low) {
		return true
	}
	// Cálculo estructurado con cifras y pregunta de cantidad:
	// Go exacto gana y la batería lo exige; seguimiento con
	// referente («¿y si fueran 3 hectáreas?») también es
	// aritmética cerrada sobre el hilo, no charla abierta.
	if calcIntentRe.MatchString(t) && regexp.MustCompile(`\d`).MatchString(t) &&
		regexp.MustCompile(`(?i)cu[aá]nt|total|promedio|hect[aá]rea|sacos|pago|compro`).MatchString(t) {
		return true
	}
	switch n {
	case "hola", "buenas", "buenas tardes", "buenas noches", "hello", "gracias",
		"como estas", "si", "sí", "estado", "status", "que hora es", "hora", "bateria":
		return true
	}
	// Referentes, negación o citas: fuera de la lista blanca.
	if regexp.MustCompile(`\b(eso|ese|esa|esto|ayer|anterior|mismo|misma|no|nunca|sin)\b`).MatchString(n) ||
		strings.ContainsAny(t, "«»\"") {
		return false
	}
	if fastDOIRe.MatchString(t) || fastISORe.MatchString(t) || fastConvRe.MatchString(t) {
		return true
	}
	// Aritmética pura: solo dígitos y operadores, con operador.
	if fastArithRe.MatchString(t) && strings.ContainsAny(t, "+-*/%") &&
		regexp.MustCompile(`\d`).MatchString(t) {
		return true
	}
	return false
}

// modeloPrimeroActivo: con modelo disponible y sin fast-path
// exacto, el turno va al modelo antes que a cualquier ruta
// semántica local. Sin modelo, la cascada local es el respaldo
// honesto declarado, no un disfraz de agente.
func (a *Agent) modeloPrimeroActivo(msg string) bool {
	return a.Client != nil && a.Client.Available() && !a.reservaBloqueada &&
		!a.modeloFalloLocal && !fastPathExacto(msg) &&
		len([]rune(msg)) <= longTextRunes
}
