package agent

import (
	"regexp"
	"strings"

	"github.com/iglm/chase/internal/swarm"
)

// Automatic swarm (Lucas, 2026-12-16 09:49): subagents/Swarm
// activate by themselves according to the task. The owner does
// not ask for a prefix: if the message carries several parts
// (list, semicolons, several asks joined by "y"/"además", or an
// avalanche of lines) Chase decomposes it, announces the
// deployment and runs the parts in parallel — in series when
// they depend on each other — in waves until nothing is left
// pending. A single deep task (analyse/compare/audit/plan in
// depth) fans out to role subagents over the same task.
// Simple chat, one plain question and one plain tool call are
// never hijacked: maximum capacity, zero friction.

var (
	autoVerbRe = regexp.MustCompile(`\b(cuanto|cuánto|convierte|calcula|revisa|busca|propon|propón|analiza|compara|evalua|evalúa|investiga|resume|explica|dime|haz|hazme|crea|genera|escribe|traduce|verifica|audita|planifica|disena|diseña|lista|enumera|sha256|conviert|pasa|transforma|estima|proyecta|simula|clasifica|ordena|extrae|lee|descarga|instala|actualiza|mejora|corrige|arregla|prepara|organiza|documenta|publica|borra|envia|envía|anota|recuerda|programa)\b`)
	autoDeepRe = regexp.MustCompile(`\b(analiza a fondo|analisis completo|análisis completo|evalua a fondo|evalúa a fondo|audita|auditoria completa|auditoría completa|compara|plan completo|estrategia completa|investiga a fondo|revision completa|revisión completa|revisa todo|estudia a fondo|decide entre|pros y contras)\b`)
	autoJoinRe = regexp.MustCompile(`(?i)\s*(?:;|\by tambien\b|\by también\b|\bademas\b|\bademás\b|\btambien\b|\btambién\b|,\s*y\s+|\s+y\s+)\s*`)
	// Explicit dependency connectors between two asks in one
	// sentence. The comma/semicolon before the connector is
	// part of the split, never of a subtask.
	autoDependencySplitRe = regexp.MustCompile(`(?i)\s*[,;]?\s+(?:después|despues|luego|enseguida|a continuación|a continuacion)\s+`)
	autoPrimeroRe         = regexp.MustCompile(`(?i)^primero\s+`)
	autoTemporalHeadRe    = regexp.MustCompile(`^(de|del|el|la|los|las|un|una)\s+`)
	// Intents that own their whole message and must not be split.
	autoNoSplitRe = regexp.MustCompile(`(?i)^(anota|recuerda|recuerdame|recuérdame|programa|agenda|guarda|nota)\b`)
	// A message about one file/document is ONE task even when it
	// joins two verbs ("lee el archivo X.xlsx y dime qué dice"):
	// splitting it sent each half to a subagent and nobody read
	// the file (live failure, Lucas 2026-12-16, M-329).
	autoFileRe = regexp.MustCompile(`(?i)(\.(csv|tsv|xlsx|ods|docx|odt|pdf|epub|json|md|txt|html)\b|\b(este|ese|el) (archivo|documento|excel)\b|\bsegun este documento\b|\bsegún este documento\b)`)
)

func taskLike(s string) bool {
	s = strings.TrimSpace(s)
	if len([]rune(s)) < 4 {
		return false
	}
	low := normLow(s)
	return autoVerbRe.MatchString(low) || strings.Contains(s, "?") || strings.Contains(s, "=")
}

// autoSwarmTasks returns subtasks when the message itself is
// multi-part or deep, nil when it is ordinary single work.
var autoFollowupRe = regexp.MustCompile(`(?i)^\s*(y si|y ahora|y eso|y en|y con|y cuanto|y cuánto|ahora|entonces|con eso|con ese|con esa|lo mismo|sumale|súmale|restale|réstale|agregale|agrégale|quitale|quítale|pasalo|pásalo|mismo|misma|arriba|anterior|ese lote|esa finca|presupuesto|seguimiento)\b|\b(lote de arriba|total anterior|precio anterior|mismo total|misma dosis|con ese total|ese mismo lote)\b`)

// Compuerta del enjambre (frente 5): pedido incompleto o
// seguimiento despliega CERO subagentes. Incompleto = falta un
// slot (sin ningún dato numérico para un cálculo/conversión, el
// dueño declara que aún no tiene el dato, o la frase quedó
// cortada en un conector). El trabajo sigue en el hilo normal,
// que pide solo el slot que falta conservando los demás.
var (
	autoMissingDataRe = regexp.MustCompile(`\b(todavia no tengo|todavía no tengo|no tengo el dato|no tengo ese dato|falta el dato|falta ese dato|sin el dato|cuando tenga el dato|no se cuanto|no sé cuánto|aun no se|aún no sé)\b`)
	autoSlotVerbRe    = regexp.MustCompile(`\b(calcula|calculame|convierte|cuanto es|cuánto es|cuanto cuesta|cuánto cuesta|cuanto sale|cuánto sale|dosis de|cuantos sacos|cuántos sacos|cuantos bultos|cuántos bultos)\b`)
	autoDigitRe       = regexp.MustCompile(`\d`)
	autoCutOffRe      = regexp.MustCompile(`(?i)\b(y|con|de|para|en|a|o)\s*$`)
)

func swarmGateBlocked(msg string) bool {
	low := normLow(strings.TrimSpace(msg))
	if autoFollowupRe.MatchString(msg) || autoMissingDataRe.MatchString(low) {
		return true
	}
	if autoCutOffRe.MatchString(strings.TrimSpace(msg)) {
		return true
	}
	// Cálculo/conversión en varias partes pero sin un solo dato:
	// los slots están vacíos; desplegar subagentes solo
	// multiplicaría la repregunta.
	if autoSlotVerbRe.MatchString(low) && !autoDigitRe.MatchString(low) &&
		!autoDeepRe.MatchString(low) {
		return true
	}
	return false
}

func autoSwarmTasks(msg string) ([]string, string) {
	trimmed := strings.TrimSpace(msg)
	if trimmed == "" || autoNoSplitRe.MatchString(trimmed) || autoFileRe.MatchString(trimmed) || isDebugCode(trimmed) || planStepRe.MatchString(trimmed) || swarmGateBlocked(trimmed) {
		return nil, ""
	}
	// 0) Before the compound-question guard: explicit dependency Explicit dependency in one sentence: "primero revisa
	// el repo, después corrige el bug" / "calcula el costo,
	// luego propón la salida". Split at the connector so the
	// parts enter as ordered subtasks; swarmAnswer then runs
	// them sequentially in that declared order, each with its
	// predecessors' results — never as blind independents.
	// "después de…" (a time reference, not a second task) and
	// pieces that are not actionable never split.
	if pieces := autoDependencySplitRe.Split(trimmed, -1); len(pieces) >= 2 && len(pieces) <= 12 {
		var clean []string
		all := true
		for _, p := range pieces {
			p = strings.TrimSpace(strings.Trim(p, " ."))
			p = strings.TrimSpace(autoPrimeroRe.ReplaceAllString(p, ""))
			// A piece opening with de/del/article is a time
			// reference ("después del almuerzo…"), not a task.
			if p == "" || autoTemporalHeadRe.MatchString(normLow(p)) || !taskLike(p) {
				all = false
				break
			}
			clean = append(clean, p)
		}
		if all && len(clean) >= 2 {
			return clean, "dependencia explícita entre partes: en serie en el orden declarado"
		}
	}
	// One compound question (single ?, calculation/conversion chain) is ONE task.
	if strings.Count(trimmed, "?") <= 1 && !strings.Contains(trimmed, "\n") && !strings.Contains(trimmed, ";") {
		low := normLow(trimmed)
		if regexp.MustCompile(`\b(convierte|calcula|hectarea|hectárea|fertilizante|urea|sacos|arrobas|cargas)\b`).MatchString(low) && !strings.Contains(low, "memoria") {
			return nil, ""
		}
	}
	// 1) List / lines / semicolons: avalanche in a little queue.
	if parts := swarm.SplitTasks(trimmed); len(parts) >= 2 {
		like := 0
		for _, p := range parts {
			if taskLike(p) {
				like++
			}
		}
		// Lines/semicolons with at least two actionable parts,
		// or a clear numbered/bulleted list.
		if like >= 2 && (strings.Contains(trimmed, "\n") || strings.Contains(trimmed, ";")) {
			return parts, "varias partes en tu mensaje"
		}
	}
	// 2) Several asks joined in one sentence: "X y Y y Z",
	// "X, y Y", "X además Y". Every piece must look actionable
	// so ordinary prose ("café y plátano") is never split.
	if pieces := autoJoinRe.Split(trimmed, -1); len(pieces) >= 2 {
		var clean []string
		for _, p := range pieces {
			p = strings.TrimSpace(strings.Trim(p, " ."))
			if p != "" {
				clean = append(clean, p)
			}
		}
		if len(clean) >= 2 && len(clean) <= 12 {
			all := true
			for _, p := range clean {
				if !taskLike(p) {
					all = false
				}
			}
			if all {
				return clean, "varios pedidos en una sola frase"
			}
		}
	}
	// 3) Comma list of aspects/verbs: "revisa el costo, el
	// riesgo y la salida" stays single; three verb-led pieces
	// fan out.
	if strings.Count(trimmed, ",") >= 2 {
		pieces := strings.Split(trimmed, ",")
		var clean []string
		verbs := 0
		for _, p := range pieces {
			p = strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(p), "y "))
			if p != "" {
				clean = append(clean, p)
				if taskLike(p) {
					verbs++
				}
			}
		}
		if len(clean) >= 3 && verbs >= 3 {
			return clean, "varias acciones separadas por comas"
		}
	}
	// 4) One deep task: role subagents over the same task
	// (research, strategy, opposition, quality). Only when the
	// depth is explicit or the task is long and analytical.
	low := normLow(trimmed)
	if autoDeepRe.MatchString(low) && len([]rune(trimmed)) >= 40 {
		return []string{
			"Investigación y hechos de: " + trimmed,
			"Opciones, pros, contras y recomendación de: " + trimmed,
			"Riesgos, fallos y supuestos erróneos de: " + trimmed,
			"Verificación de cifras, completitud y coherencia de: " + trimmed,
		}, "tarea profunda: subagentes por rol sobre el mismo tema"
	}
	return nil, ""
}
