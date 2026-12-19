package agent

import (
	"regexp"
	"strings"
)

// Intent routing, fondo (Lucas 2026-12-18): Chase must know when
// something is web search. Web is only for an explicit search
// request or external current information Chase cannot have.
// Own capabilities, scheduled tasks, device diagnosis, thread
// references and normal conversation never end in the web searcher.

type IntentRoute string

const (
	IntentLocalTool    IntentRoute = "herramienta-local"
	IntentCapability   IntentRoute = "capacidad-propia"
	IntentSchedule     IntentRoute = "tarea-programada"
	IntentDeviceAction IntentRoute = "accion-equipo-archivos"
	IntentThread       IntentRoute = "hilo"
	IntentConversation IntentRoute = "conversacion-modelo"
	IntentWeb          IntentRoute = "busqueda-web"
)

var (
	intentExplicitWebRe = regexp.MustCompile(`\b(busca|buscame|buscalo|consulta|mira|revisa|googlea)\b[^?]*\b(en internet|en la web|en google|online)\b|\b(busca|buscame|consulta)\b\s*:\s*\S+`)
	intentScheduleRe    = regexp.MustCompile(`\b(cronjobs?|cron jobs?|cron|tareas? programadas?|recordatorios?|automatizaciones?|automatizacion|programar|programa|recu[eé]rdame|av[ií]same|cada dia|cada día|todos los dias|todos los días|diariamente|cada \d+ (horas|minutos))\b`)
	intentCapabilityRe  = regexp.MustCompile(`\b(puedes|pueedes|puedes|podrias|podr[ií]as|sabes|eres capaz|te da|alcanzas|haces|tienes)\b[^?]*\b(hacer|crear|programar|recordar|automatizar|diagnosticar|reparar|buscar|leer|escribir|guardar|calcular|reuniones?|cronjobs?|cron|recordatorios?|automatizaciones?)\b|\b(que puedes hacer|qué puedes hacer|que sabes hacer|tus capacidades|para que sirves|para qué sirves)\b`)
	intentDeviceRe      = regexp.MustCompile(`\b(diagnostica|diagnosticar|repara|reparar|arregla|limpia|libera|revisa|mira)\b[^?]*\b(mi celular|mi telefono|mi teléfono|mi equipo|mi computador|mi pc|este equipo|almacenamiento|bateria|batería)\b|\b(mi celular esta lento|mi celular está lento|no quiero comprar celular)\b`)
	intentFileRe        = regexp.MustCompile(`\b(abre|lee|busca|revisa|edita|borra|mueve|copia|renombra)\b[^?]*\b(archivo|archivos|carpeta|documento|pdf|excel|nota|notas|descargas|escritorio)\b|\b(en mi carpeta|en mis archivos|en el documento|en ese pdf|en este pdf)\b`)
	intentThreadRe      = regexp.MustCompile(`^(eso|ese|esa|lo anterior|lo de antes|siguele|síguele|continua|continúa|y eso|y lo otro)\b|\b(lo que te dije|lo anterior|eso mismo|como te decia|como te decía)\b`)
	intentLocalToolRe   = regexp.MustCompile(`\b(calcula|cuanto es|cuánto es|dosis|promedio|porcentaje|que hora es|qué hora es|que dia es|qué día es|estado|status|presupuesto|tokens hoy)\b`)
	intentCurrentRe     = regexp.MustCompile(`\b(precio|precios|clima|noticias|trm|dolar|dólar|euro|horario de atencion|horario de atención|disponibilidad|stock|ultima version|última versión|version actual|versión actual|resultado de hoy|que paso hoy|qué pasó hoy)\b`)
)

// normalizeIntent fixes common typos before routing, without
// changing the person's words anywhere else.
func normalizeIntent(msg string) string {
	n := normalizeChatTokens(msg)
	repl := []struct{ a, b string }{
		{"pueedes", "puedes"}, {"puedess", "puedes"}, {"cronjobss", "cronjobs"},
		{"cron job", "cronjobs"}, {"cronjobs", "cronjobs"}, {"crons", "cron"},
		{"automatisa", "automatiza"}, {"automatisacion", "automatizacion"},
		{"recordatrio", "recordatorio"}, {"recordatorioss", "recordatorios"},
		{"programasion", "programacion"}, {"tareaa", "tarea"},
		{"busca en internett", "busca en internet"},
	}
	for _, r := range repl {
		n = strings.ReplaceAll(n, r.a, r.b)
	}
	return n
}

// ClassifyIntent is deterministic and testable. Order matters:
// explicit web wins only when the person asked for web; own
// capability/schedule/device/thread/local guards beat current
// words like "hoy" or "precio" inside a local task.
func ClassifyIntent(msg string) IntentRoute {
	n := normalizeIntent(msg)
	if intentExplicitWebRe.MatchString(n) {
		return IntentWeb
	}
	if strings.Contains(n, "cronjobs") || intentScheduleRe.MatchString(n) {
		if intentCapabilityRe.MatchString(n) || strings.Contains(n, "puedes") || strings.Contains(n, "consulta") {
			return IntentCapability
		}
		return IntentSchedule
	}
	if intentCapabilityRe.MatchString(n) {
		return IntentCapability
	}
	if intentDeviceRe.MatchString(n) || intentFileRe.MatchString(n) {
		return IntentDeviceAction
	}
	if intentThreadRe.MatchString(n) {
		return IntentThread
	}
	if intentLocalToolRe.MatchString(n) {
		return IntentLocalTool
	}
	if regexp.MustCompile(`\b(que opinas|qué opinas|tu opinion|tu opinión|que piensas|qué piensas|que te parece|qué te parece|crees que)\b`).MatchString(n) {
		return IntentConversation
	}
	if intentCurrentRe.MatchString(n) && regexp.MustCompile(`\b(hoy|actual|ultima|última|disponibilidad|stock|precio|precios|clima|noticias|trm|horario de atencion|horario de atención)\b`).MatchString(n) {
		return IntentWeb
	}
	// A plain "busca X" with an external topic is a search request;
	// "busca en mis notas/archivos/reuniones" was guarded above.
	if regexp.MustCompile(`^(busca|buscame|consulta|investiga)\b`).MatchString(n) &&
		!strings.Contains(n, "en mis") && !strings.Contains(n, "en mi") {
		return IntentWeb
	}
	return IntentConversation
}

func webAllowed(msg string) bool {
	return ClassifyIntent(msg) == IntentWeb
}
