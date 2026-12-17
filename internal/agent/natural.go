package agent

// Natural intent, no commands to learn. Lucas does not memorise
// prefixes, so Chase infers the route from plain words:
//
//	busca quién es… / busca precio…      -> web (research/search)
//	lee/mira este enlace <url>           -> fetch (universal reader)
//	recuerdame mañana a las 7…           -> safe cron (one-shot/daily)
//	encárgale a Gemini que…              -> shared-space assignment
//	qué tienes programado / cancela…     -> cron list/cancel
//
// Explicit prefixes (web:, lee:, programa:…) keep working as a
// legacy shortcut, never as a requirement. Deterministic regex
// intent only: classifying costs 0 tokens, and ordinary questions
// without an action verb or current-info signal still go to
// memory/model exactly as before (no surprise egress).

import (
	"context"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/iglm/chase/internal/remind"
	"github.com/iglm/chase/internal/schedule"
)

func stripAccents(s string) string {
	r := strings.NewReplacer("á", "a", "é", "e", "í", "i", "ó", "o", "ú", "u", "ü", "u", "ñ", "n")
	return r.Replace(s)
}

func normLow(s string) string {
	return stripAccents(strings.ToLower(strings.TrimSpace(s)))
}

// --- Web / read intent ---------------------------------------------

var (
	// busca/búscame/consulta/investiga/googlea/averigua + topic.
	// Excludes "busca:" (memory), "busca en memoria", "busca en X".
	naturalSearchRe = regexp.MustCompile(`(?i)^(?:por favor\s+|porfa\s+|en\s+(?:internet|la\s*web|google)\s+)?(busca|buscar|buscame|búscame|consulta|consultar|investiga|investigar|googlea|averigua|averiguar|search|find|look up)\s+(.+)$`)
	// quién es/fue + Proper Name (2+ capitalised words).
	whoIsRe = regexp.MustCompile(`(?i)^(?:¿?\s*)(?:dime|sabes|cuentame|cuéntame)?\s*(?:quién|quien|who)\s+(?:es|fue|era|is|was)\s+([\p{L}][\p{L}'-]+(?:\s+(?:de|del|la|los|las)?\s*[\p{L}][\p{L}'-]+)+)\s*\??$`)
	// Current-info signals that belong on the web, not in memory.
	currentInfoRe  = regexp.MustCompile(`(?i)^(precio|clima|noticias|que paso|qué pasó|ultimas noticias|últimas noticias|dolar|dólar|trm)\b|\b(precio actual|precio de hoy|cuanto vale|cuánto vale|valor del|valor de la|cotizacion|cotización|a cuanto esta|a cuánto está|cuanto pagan|cuanto cuesta|cuánto cuesta|a como esta|a cómo está|clima hoy|noticias de hoy|que paso hoy|qué pasó hoy)\b|\b(precio|dolar|dólar|trm|clima)\b.{0,30}\b(hoy|actual|ahora)\b`)
	readLinkRe     = regexp.MustCompile(`(?i)\b(lee|leer|abre|abrir|mira|mirar|revisa|revisar|resume|resumeme|resúmeme|que dice|qué dice|fetch|read|open)\b`)
	memorySearchRe = regexp.MustCompile(`(?i)^(busca|buscar|search)\s+(en\s+)?(tu\s+|la\s+|mi\s+)?(memoria|cerebro)\s*[:,-]?\s*(.+)$`)
	xSearchRe      = regexp.MustCompile(`(?i)^(busca|buscar|mira|revisa)\s+(en\s+)?(x|twitter)\s*[:,-]?\s*(.+)$`)
	// Topic first, verb last — how Lucas actually writes it:
	// "lucas Mateo Tabares búscalo en laweb". Without this the
	// message fell to the model, which pretended it had searched
	// and claimed there was no public figure. Never again.
	suffixSearchRe   = regexp.MustCompile(`(?i)^(.+?)[ ,]+(buscalo|búscalo|buscala|búscala|buskalo|busquenlo|búsquenlo|buscame eso|búscame eso|busca eso|investígalo|investígalo|investigalo|averigualo|averígualo|googlealo|googleálo|miralo|míralo)\s*(en\s*(la\s*web|internet|google)|enlaweb)?\s*(por favor|porfa)?\s*[.!?]*$`)
	prefixLoSearchRe = regexp.MustCompile(`(?i)^(por favor\s+|porfa\s+)?(buscalo|búscalo|buscala|búscala|busca|buscar|investiga)\s+en\s*(la\s*web|internet|google|laweb)\s*[:,-]?\s*(.+)$`)
	fbPageRe         = regexp.MustCompile(`(?i)\b(mi facebook|mi pagina de facebook|mi página de facebook|que hay en mi facebook|qué hay en mi facebook|publicaciones de mi pagina|publicaciones de mi página)\b`)
)

// naturalWebIntent returns (query, research, ok). research=true
// means synthesise with citations (factual who/what questions);
// plain search returns cited results at 0 model tokens.
var marketAssetRe = regexp.MustCompile(`(?i)\b(oro|gold|xau|plata|silver|petroleo|petróleo|oil|bitcoin|btc|ethereum|eth|ada|trx|bnb|eur\s*/\s*usd|eurusd|usd\s*/\s*cop|usdcop|dolar|dólar)\b`)
var marketAskRe = regexp.MustCompile(`(?i)\b(analiza|analizar|revisa|revisar|mira|mirar|como va|cómo va|como esta|cómo está|tendencia|al alza|a la baja|ala baja|sube|baja|precio|cotiza|cotizacion|cotización)\b`)

// marketWebIntent: "puedes analizar el oro, está en tendencia al
// alza o ala baja?" (Lucas, exact words) goes straight to cited
// web research. Chase executes; it never answers by asking the
// owner to rephrase as "busca precio del oro hoy" (M-317).
func marketWebIntent(msg string) (string, bool) {
	low := normLow(msg)
	if !marketAssetRe.MatchString(low) || !marketAskRe.MatchString(low) {
		return "", false
	}
	asset := marketAssetRe.FindString(low)
	return asset + " precio actual tendencia semanal y mensual alza o baja", true
}

func naturalWebIntent(msg string) (string, bool, bool) {
	trimmed := strings.TrimSpace(msg)
	if q, ok := marketWebIntent(trimmed); ok {
		return q, true, true
	}
	if m := suffixSearchRe.FindStringSubmatch(trimmed); m != nil {
		if topic := strings.TrimSpace(m[1]); topic != "" {
			return topic, true, true
		}
	}
	if m := prefixLoSearchRe.FindStringSubmatch(trimmed); m != nil {
		return strings.TrimSpace(m[4]), true, true
	}
	if m := whoIsRe.FindStringSubmatch(trimmed); m != nil {
		name := strings.TrimSpace(m[1])
		first := normLow(strings.Fields(name)[0])
		if first != "mi" && first != "tu" && first != "ese" && first != "esa" && first != "el" && first != "la" {
			return name, true, true
		}
	}
	if m := naturalSearchRe.FindStringSubmatch(trimmed); m != nil {
		verb, topic := normLow(m[1]), strings.TrimSpace(m[2])
		lowTopic := normLow(topic)
		// Legacy/memory/social routes keep their own handlers.
		if strings.HasPrefix(topic, ":") || strings.HasPrefix(lowTopic, "en memoria") ||
			strings.HasPrefix(lowTopic, "en tu memoria") || strings.HasPrefix(lowTopic, "en mi memoria") || strings.HasPrefix(lowTopic, "en el cerebro") ||
			strings.HasPrefix(lowTopic, "en x ") || strings.HasPrefix(lowTopic, "en twitter") ||
			strings.HasPrefix(lowTopic, "x:") || strings.HasPrefix(lowTopic, "web:") {
			return "", false, false
		}
		topic = strings.TrimPrefix(topic, "en internet ")
		topic = strings.TrimPrefix(topic, "en la web ")
		topic = strings.TrimPrefix(topic, "en google ")
		research := strings.HasPrefix(verb, "investiga") ||
			regexp.MustCompile(`(?i)^(quien|quién|que|qué|cuando|cuándo|donde|dónde|como|cómo|por que|por qué)\b`).MatchString(topic)
		return topic, research, true
	}
	if currentInfoRe.MatchString(trimmed) && len(strings.Fields(trimmed)) <= 12 {
		return trimmed, false, true
	}
	// Tool-first, Perplexity-style: a factual question goes to web
	// research with cited sources by default, instead of the bare
	// model answering from memory with no attribution. Opinion,
	// creative, personal and arithmetic stay conversational.
	if factualQuestion(trimmed) {
		return trimmed, true, true
	}
	return "", false, false
}

var (
	factualRe        = regexp.MustCompile(`^(que|quien|cuando|donde|cual|cuanto|cuanta|cuantos|cuantas|por que|es cierto que|explicame que es|que significa|what|who|when|where|which|how many|how much)\b`)
	factualExcludeRe = regexp.MustCompile(`\b(que tengo|que hago|mi finca|mi agenda|mi perro|mi mercado|mis recordatorios|cuantos dias hay entre|cuantas plantas|que dosis|opinas|opinion|piensas|deberia|escribe|poema|cuento|que sabes de|mi nombre|mis tareas|mis notas|como hago|como puedo|que tareas|que hora|que fecha|que dia|what time|what model|que modelo|quien eres|who are you|que eres|cuanto es [0-9]|cuanto es .*\b(mas|menos|por|entre)\b)`)
)

func factualQuestion(msg string) bool {
	low := strings.Trim(normLow(msg), "¿?¡! ")
	if factualExcludeRe.MatchString(low) || strings.Contains(low, "memoria") {
		return false
	}
	if !factualRe.MatchString(low) {
		return false
	}
	return len(strings.Fields(low)) >= 3
}

// naturalSearchAnswer runs web search/research with a memory
// fallback: if no provider is configured or the search fails,
// Chase says so and still answers from cerebro memory instead of
// the old dead end ("no encontré nada en la memoria").
func (a *Agent) naturalSearchAnswer(ctx context.Context, query string, research, strong bool) Reply {
	// Entidad limpia, sin la instrucción pegada; buscador real;
	// si falla, hueco declarado — nunca desvío a archivos
	// locales como si fueran el dato actual.
	query = cleanSearchQuery(query)
	if !a.webClient().SearchEnabled() {
		return webFailureReply(query, "La búsqueda web está apagada por configuración (CHASE_WEB_DEFAULT_SEARCH=off), así que no pude buscar en internet. ")
	}
	if research {
		return a.researchAnswer(ctx, query, strong)
	}
	results, provider, err := a.webClient().Search(ctx, query)
	if err != nil || len(results) == 0 {
		return webFailureReply(query, "La búsqueda web falló esta vez. ")
	}
	return Reply{Text: formatResults(results, provider), Route: "web"}
}

func (a *Agent) memoryFallback(query, note string) Reply {
	var b strings.Builder
	b.WriteString(note)
	snips := a.Store.Search(query, 4000)
	if len(snips) == 0 {
		b.WriteString("En mi memoria tampoco tengo nada sobre: " + query +
			". No te invento el dato; en cuanto la búsqueda responda, lo traigo citado yo solo.")
		return Reply{Text: b.String(), Route: "memory"}
	}
	b.WriteString("Esto sí lo tengo en la memoria:")
	for i, s := range snips {
		if i >= 3 {
			break
		}
		fmt.Fprintf(&b, "\n\n[%s] %s", s.Path, s.Text)
	}
	return Reply{Text: b.String(), Route: "memory"}
}

// --- Delegate intent ------------------------------------------------

var naturalDelegateRe = regexp.MustCompile(`(?i)^(?:(?:deja|dejar|pon|poner|crea|crear)\s+(?:una\s+)?tarea grande(?:\s+para gemini)?\s*[:,-]?\s*(.+)|(?:una\s+)?tarea grande\s+para gemini\s*[:,-]?\s*(.+)|(?:una\s+)?tarea grande\s*:\s*(.+))$|^(encargale|encárgale|encarga|delega|delegale|delégale)\s+(esto\s+)?(a\s+)?gemini\s*(que\s+|:,-\s*)?\s*(.+)$|^que gemini se encargue de\s+(.+)$|^(pon|deja|dejar)\s+esto en el espacio (conjunto|compartido)\s*[:,-]?\s*(.+)$`)
var delegateListRe = regexp.MustCompile(`(?i)^(como van|cómo van|qué|cuales|cuáles|lista|muestra).{0,30}(encargos|tareas grandes|tareas de gemini)|^(encargos|tareas grandes)$`)

// --- Schedule intent ------------------------------------------------

var (
	cronListRe   = regexp.MustCompile(`(?i)^(que|qué|cuales|cuáles).{0,40}(programado|programados|recordatorios|cron)|^(mis recordatorios|recordatorios|trabajos programados)$`)
	cronCancelRe = regexp.MustCompile(`(?i)^(cancela|cancelar|borra|borrar|elimina|eliminar|quita)\b.*\b(CRON-[A-Za-z0-9]+)\b`)
	// recuérdame/avísame/programa/agenda/pon un recordatorio …
	scheduleVerbRe = regexp.MustCompile(`(?i)^(recuerdame|recuérdame|avisame|avísame|programa|programar|agenda|agendar|ponme|pon|crea|crear)\b\s*(un recordatorio|una alarma|un cron)?\s*[:,-]?\s*(.*)$`)
	everyRe        = regexp.MustCompile(`(?i)\bcada\s+(\d+)\s*(minutos?|mins?|m|horas?|h)\b`)
	dailyRe        = regexp.MustCompile(`(?i)\b(cada dia|cada día|todos los dias|todos los días|diario|diariamente|cada manana|cada mañana)\b`)
	weekdayRe      = regexp.MustCompile(`(?i)\b(?:los|todos los|cada)\s+(lunes|martes|miercoles|miércoles|jueves|viernes|sabados|sábados|domingos)\b`)
	onceDayRe      = regexp.MustCompile(`(?i)\b(hoy|manana|mañana|pasado manana|pasado mañana)\b`)
	timeRe         = regexp.MustCompile(`(?i)\b(?:a las|a la|alas)\s+(\d{1,2})(?::(\d{2}))?\s*(am|pm|de la manana|de la mañana|de la tarde|de la noche)?\b|\b(\d{1,2}):(\d{2})\b`)
	inRe           = regexp.MustCompile(`(?i)\ben\s+(\d+)\s*(minutos?|mins?|horas?)\b`)
)

var weekdayNum = map[string]int{
	"domingos": 0, "lunes": 1, "martes": 2, "miercoles": 3, "miércoles": 3,
	"jueves": 4, "viernes": 5, "sabados": 6, "sábados": 6,
}

func parseClock(m []string) (hour, min int, ok bool) {
	// timeRe groups: 1,2,3 = "a las H[:MM] [ampm]"; 4,5 = "HH:MM".
	if m[4] != "" {
		hour, _ = strconv.Atoi(m[4])
		min, _ = strconv.Atoi(m[5])
		return hour, min, hour <= 23 && min <= 59
	}
	hour, _ = strconv.Atoi(m[1])
	if m[2] != "" {
		min, _ = strconv.Atoi(m[2])
	}
	suffix := normLow(m[3])
	switch {
	case suffix == "pm" || strings.Contains(suffix, "tarde") || strings.Contains(suffix, "noche"):
		if hour < 12 {
			hour += 12
		}
	case suffix == "am" || strings.Contains(suffix, "manana"):
		if hour == 12 {
			hour = 0
		}
	}
	return hour, min, hour <= 23 && min <= 59
}

// naturalSchedule parses plain words into (specWords, payload, ok).
// Payload is what remains after removing the verb and time phrase.
func (a *Agent) naturalSchedule(msg string) (string, string, bool) {
	trimmed := strings.TrimSpace(msg)
	m := scheduleVerbRe.FindStringSubmatch(trimmed)
	hasVerb := m != nil || regexp.MustCompile(`(?i)\b(dime|avisame|avísame|recuerdame|recuérdame)\b`).MatchString(trimmed)
	rest := trimmed
	if m != nil {
		rest = strings.TrimSpace(m[3])
	}
	low := normLow(rest)

	// cada X minutos/horas
	if em := everyRe.FindStringSubmatchIndex(rest); em != nil && hasVerb {
		n, _ := strconv.Atoi(rest[em[2]:em[3]])
		unit := normLow(rest[em[4]:em[5]])
		spec := fmt.Sprintf("cada %dm", n)
		if strings.HasPrefix(unit, "h") {
			spec = fmt.Sprintf("cada %dh", n)
		}
		return spec, cleanPayload(rest, em), true
	}
	// en X minutos/horas -> one-shot
	if im := inRe.FindStringSubmatchIndex(rest); im != nil && hasVerb {
		n, _ := strconv.Atoi(rest[im[2]:im[3]])
		d := time.Duration(n) * time.Minute
		if strings.HasPrefix(normLow(rest[im[4]:im[5]]), "h") {
			d = time.Duration(n) * time.Hour
		}
		when := a.scheduleNow().Add(d)
		return "once " + when.Format("2006-01-02 15:04"), cleanPayload(rest, im), true
	}
	tm := timeRe.FindStringSubmatch(rest)
	tmIdx := timeRe.FindStringSubmatchIndex(rest)
	if tm == nil {
		return "", "", false
	}
	hour, min, ok := parseClock(tm)
	if !ok {
		return "", "", false
	}
	hm := fmt.Sprintf("%02d:%02d", hour, min)
	payload := cleanPayload(rest, tmIdx)
	// los lunes a las 7 …
	if wm := weekdayRe.FindStringSubmatch(low); wm != nil && hasVerb {
		payload = cleanPayload(payload, weekdayRe.FindStringIndex(payload))
		return fmt.Sprintf("cron %d %d * * %d", min, hour, weekdayNum[wm[1]]), payload, true
	}
	// cada día / diario a las 7 …
	if dailyRe.MatchString(low) && hasVerb {
		payload = cleanPayload(payload, dailyRe.FindStringIndex(payload))
		return "diario " + hm, payload, true
	}
	// hoy/mañana/pasado mañana a las 7 … (verb required: a bare
	// "mañana a las 7" in conversation is not an order)
	if dm := onceDayRe.FindStringSubmatch(low); dm != nil && hasVerb {
		days := map[string]int{"hoy": 0, "manana": 1, "mañana": 1, "pasado manana": 2, "pasado mañana": 2}[dm[1]]
		now := a.scheduleNow()
		when := time.Date(now.Year(), now.Month(), now.Day()+days, hour, min, 0, 0, now.Location())
		if !when.After(now) {
			when = when.AddDate(0, 0, 1)
		}
		payload = cleanPayload(payload, onceDayRe.FindStringIndex(payload))
		return "once " + when.Format("2006-01-02 15:04"), payload, true
	}
	// "recuérdame a las 7 …" with no day: next occurrence, one-shot.
	if hasVerb {
		now := a.scheduleNow()
		when := time.Date(now.Year(), now.Month(), now.Day(), hour, min, 0, 0, now.Location())
		if !when.After(now) {
			when = when.AddDate(0, 0, 1)
		}
		return "once " + when.Format("2006-01-02 15:04"), payload, true
	}
	return "", "", false
}

func (a *Agent) scheduleNow() time.Time {
	loc := time.Local
	if a.Schedule != nil && a.Schedule.Loc != nil {
		loc = a.Schedule.Loc
	}
	return time.Now().In(loc)
}

// cleanPayload removes the matched span and leading filler verbs.
func cleanPayload(s string, idx []int) string {
	if idx != nil && len(idx) >= 2 && idx[0] >= 0 {
		s = strings.TrimSpace(s[:idx[0]] + " " + s[idx[1]:])
	}
	s = strings.Join(strings.Fields(s), " ")
	for _, p := range []string{"que ", "de ", "para ", "por favor ", "dime ", "avisame ", "avísame ", "recuerdame ", "recuérdame "} {
		if strings.HasPrefix(normLow(s), normLow(p)) {
			s = strings.TrimSpace(s[len(p):])
		}
	}
	return strings.Trim(s, " :,-")
}

// naturalScheduleAnswer creates/lists/cancels from plain words.
func (a *Agent) naturalScheduleAnswer(msg string) (Reply, bool) {
	if a.Schedule == nil {
		return Reply{}, false
	}
	trimmed := strings.TrimSpace(msg)
	if m := cronCancelRe.FindStringSubmatch(trimmed); m != nil {
		done, err := a.Schedule.Remove(m[2])
		if err != nil {
			return Reply{Text: "⏰ " + err.Error(), Route: "schedule"}, true
		}
		if !done {
			return Reply{Text: "⏰ No existe el trabajo " + strings.ToUpper(m[2]) + ". Pregúntame «qué tienes programado».", Route: "schedule"}, true
		}
		return Reply{Text: "⏰ Cancelado " + strings.ToUpper(m[2]) + " 🐶.", Route: "schedule"}, true
	}
	if regexp.MustCompile(`(?i)^(cancela|borra|elimina|quita)\b.*\b(recordatorio|alarma|cron)\b`).MatchString(trimmed) && !cronCancelRe.MatchString(trimmed) {
		jobs, _ := a.Schedule.List()
		if len(jobs) == 0 {
			return Reply{Text: "⏰ No tienes recordatorios programados, así que no cancelé nada.", Route: "schedule"}, true
		}
		var b strings.Builder
		b.WriteString("⏰ ¿Cuál cancelo? No cancelé nada todavía:\n")
		for _, j := range jobs {
			b.WriteString("• " + schedule.Describe(j) + "\n")
		}
		b.WriteString("Dime «cancela el CRON-XXXXXX».")
		return Reply{Text: b.String(), Route: "schedule"}, true
	}
	if cronListRe.MatchString(trimmed) {
		jobs, err := a.Schedule.List()
		if err != nil {
			return Reply{Text: "⏰ " + err.Error(), Route: "schedule"}, true
		}
		if len(jobs) == 0 {
			return Reply{Text: "⏰ No tengo nada programado. Dime natural, ej.: «recuérdame mañana a las 7 buscar el precio del café» o «cada día a las 7 dime el precio del café».", Route: "schedule"}, true
		}
		var b strings.Builder
		b.WriteString("⏰ Esto tengo programado:\n")
		for _, j := range jobs {
			b.WriteString("• " + schedule.Describe(j) + "\n")
		}
		b.WriteString("Cancela con «cancela el CRON-XXXXXX».")
		return Reply{Text: b.String(), Route: "schedule"}, true
	}
	if p, pok, perr := remind.Parse(trimmed, a.scheduleNow(), a.scheduleNow().Location()); pok && perr == nil && scheduleVerbRe.MatchString(trimmed) {
		spec, payload := p.SpecWords, p.Text
		if payload == "" {
			return Reply{Text: "⏰ ¿Qué quieres que te recuerde?", Route: "schedule"}, true
		}
		action, actPayload := classifyAction(payload)
		job, err := a.Schedule.Add(spec, action, actPayload, time.Now())
		if err != nil {
			return Reply{Text: "⏰ " + err.Error(), Route: "schedule"}, true
		}
		return Reply{Text: "⏰ Programado 🐶\n" + schedule.Describe(job) +
			"\nCuando suene puedes responder «en media hora», «déjalo para mañana» o «listo».", Route: "schedule"}, true
	}
	spec, payload, ok := a.naturalSchedule(trimmed)
	if !ok {
		return Reply{}, false
	}
	if payload == "" {
		return Reply{Text: "⏰ ¿Qué quieres que haga a esa hora? Ej.: «recuérdame mañana a las 7 buscar el precio del café».", Route: "schedule"}, true
	}
	action, actPayload := classifyAction(payload)
	job, err := a.Schedule.Add(spec, action, actPayload, time.Now())
	if err != nil {
		return Reply{Text: "⏰ " + err.Error(), Route: "schedule"}, true
	}
	return Reply{Text: "⏰ Programado 🐶\n" + schedule.Describe(job) +
		"\nCorre solo, con el mismo presupuesto de tokens y sin shell. Pregúntame «qué tienes programado» o cancela con «cancela el " + job.ID + "».",
		Route: "schedule"}, true
}
