package agent

import (
	"context"
	"fmt"
	"os"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/iglm/chase/internal/swarm"
	"github.com/iglm/chase/internal/tools"
)

// Parallel tools, subagents and Swarm (Lucas, 2026-12-16): Chase
// used to resolve one route and one tool per turn. Now the owner
// can fan independent work out in plain language —
//
//	en paralelo: cuánto es 2+2; convierte 5 kg a libras; sha256 de hola
//	subagentes: revisa el costo; busca el riesgo; propón la salida
//	swarm: <tarea 1>; <tarea 2>; <tarea 3>
//
// and Chase runs them at the same time with bounded workers:
// local tools first at 0 tokens, each remaining subtask in a
// cloned subagent with one of Lucas's six roles. Guardrails:
//   - a subagent never spawns its own swarm (depth 1, no explosion);
//   - consequential subtasks (delete, send, pay, publish…) are
//     never executed inside the swarm: they come back for the
//     owner's one-by-one confirmation, exactly like a normal turn;
//   - workers and subtasks are capped, per-subtask timeout, and
//     model spend lands in the same shared ledger, so the daily
//     budget still rules the whole swarm;
//   - failures are declared in place, never hidden, and the
//     synthesis is deterministic (0 tokens).

const (
	swarmMaxSubtasks = 12
	swarmTimeout     = 120 * time.Second
	swarmMaxModel    = 12 // techo por tanda; el presupuesto diario manda (M-299 máxima capacidad)
	swarmModelConc   = 2  // llamadas de modelo simultáneas máximo
)

var (
	swarmPrefixRe   = regexp.MustCompile(`(?i)^(en paralelo|paralelo|subagentes|sub-agentes|swarm|enjambre|varias herramientas|herramientas en paralelo)\s*:\s*(.*)$`)
	swarmAskRe      = regexp.MustCompile(`(?i)^[¿¡]?(que es|qué es|como uso|cómo uso|como funciona|cómo funciona|para que sirve|para qué sirve).{0,30}(swarm|enjambre|subagentes|en paralelo)|^(swarm|enjambre|subagentes|paralelo)$`)
	swarmRecoveryRe = regexp.MustCompile(`(?i)subagente falla buscando ([^,?.]+)`)
	// Consequential verbs: inside a swarm these never run. The
	// owner confirms them one by one in a normal turn.
	// Explicit dependency between subtasks (matched on normLow,
	// accents already stripped): these must NOT run as blind
	// independents in parallel. They run sequentially in the
	// declared order and each one receives the real results of
	// its predecessors.
	swarmDependencyRe = regexp.MustCompile(`\b(despues|luego|depende|dependen|dependiendo|dependencia|enseguida|a continuacion|con eso|con ese resultado|con el resultado|resultado anterior|a partir de eso|de lo anterior|segun lo que salga|si resulta|una vez que|cuando termine|primero)\b`)
	// Code/git subtasks: strong signals only, so farm prose
	// ("rama de café", "programa de fertilización") never lands
	// here. Without a model these get a deterministic, helpful
	// degradation (plan + missing setup) instead of a dead swarm.
	swarmCodeRe          = regexp.MustCompile(`\b(codigo|funcion|script|bug|compila|compilar|compilacion|depura|depurar|debug|refactor|refactoriza|git|github|repo|repositorio|commit|branch|merge|pull request|diff|python|golang|javascript|typescript|rust|sql|bash|pruebas unitarias|unit tests?|en go)\b|\.(go|py|js|ts|java|rs|c|cpp|sh|sql)\b`)
	swarmGitRe           = regexp.MustCompile(`\b(git|github|repo|repositorio|commit|branch|merge|pull request|diff)\b`)
	swarmConsequentialRe = regexp.MustCompile(`\b(borra|borrar|elimina|eliminar|envia|enviar|manda|mandar|paga|pagar|compra|comprar|publica|publicar|vende|vender|transfiere|transferir|apaga|apagar|reinicia|instala|instalar|ejecuta|ejecutar|firma|firmar|radica|radicar)\b`)
)

// swarmGlobalTimeout bounds the whole swarm (all waves of one
// tanda): CHASE_SWARM_TIMEOUT_SECONDS overrides; 0 lets swarm.Run
// derive it from the per-subtask plazo × waves. Either way the
// swarm closes declared instead of hanging on a subtask that
// ignores its context, and the turn context (filita plazo) caps
// it from above.
func swarmGlobalTimeout() time.Duration {
	if v := os.Getenv("CHASE_SWARM_TIMEOUT_SECONDS"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 {
			return time.Duration(n) * time.Second
		}
	}
	return 0
}

func swarmWorkers() int {
	if v := os.Getenv("CHASE_SWARM_WORKERS"); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			if n < 1 {
				return 1
			}
			if n > 8 {
				return 8
			}
			return n
		}
	}
	return 4
}

// declaredLimitsES/EN: límites reales de voz, OCR y correo,
// declarados en la ayuda general y en el onboarding para que
// nadie prometa de más. Salen del código vigente: voz/dictado
// del dispositivo primero y sin TTS/transcripción local propia
// (modelcmd auxLocalGap), PDF escaneado sin OCR inventado
// (onboarding) y correo solo lectura que nunca envía
// (mailcloud_answer).
const declaredLimitsES = "Límites declarados, sin maquillaje:\n" +
	"• Voz: la voz y el dictado de tu dispositivo van primero; todavía no tengo TTS ni transcripción local propios (API opcional si la configuras).\n" +
	"• OCR/fotos: mi modelo local es solo texto y no finjo ver; un PDF escaneado te lo declaro y no invento su texto. OCR solo donde el equipo trae motor (p. ej. el teléfono); sin motor, la foto no sale del equipo y puedes pegarme o dictarme el texto.\n" +
	"• Correo: solo lectura y solo si lo conectas; reviso y listo tus correos, pero nunca envío ni borro nada por mi cuenta."

const declaredLimitsEN = "Declared limits, no makeup:\n" +
	"• Voice: your device voice and dictation come first; I have no local TTS or transcription of my own yet (optional API if you configure one).\n" +
	"• OCR/photos: my local model is text-only and I never pretend to see; scanned PDFs are declared, never invented. OCR only where the device ships an engine (e.g. the phone); without one the photo never leaves the device — paste or dictate the text.\n" +
	"• Mail: read-only and only if you connect it; I list and read your mail, but I never send or delete anything on my own."

// generalHelpRe: la ayuda general («/help», «ayuda», «qué
// puedes hacer») también trae el enjambre y los límites
// declarados; antes solo aparecían preguntando por swarm.
var generalHelpRe = regexp.MustCompile(`(?i)^[¿¡]?(/help|/ayuda|ayuda|help|que puedes hacer|qué puedes hacer|para que sirves|para qué sirves|what can you do)[?.!]?$`)

func swarmHelpSection() string {
	return "🐝 En paralelo / subagentes / swarm: dime «en paralelo: cuánto es 2+2; convierte 5 kg a libras», «subagentes: revisa el costo; busca el riesgo» o «swarm: tarea 1; tarea 2» y despliego trabajadores a la vez (también se activa solo con listas o avalanchas). Lo consecuente (borrar, enviar, pagar, publicar) nunca corre dentro del enjambre: vuelve para tu confirmación una por una. Detalle completo: «¿qué es swarm?»."
}

func swarmHelpSectionEN() string {
	return "🐝 Parallel / subagents / swarm: say «en paralelo: cuánto es 2+2; convierte 5 kg a libras», «subagentes: revisa el costo; busca el riesgo» or «swarm: tarea 1; tarea 2» and I fan workers out at once (it also triggers on its own with lists or avalanches). Consequential actions (delete, send, pay, publish) never run inside the swarm: they come back for your one-by-one confirmation. Full detail: «¿qué es swarm?»."
}

func swarmHelp() string {
	return "🐝 En paralelo, subagentes y Swarm, en lenguaje natural y sin comandos:\n\n" +
		"• Varias herramientas a la vez: «en paralelo: cuánto es 2+2; convierte 5 kg a libras; sha256 de hola» — las locales corren al mismo tiempo, a 0 tokens.\n" +
		"• Subagentes con rol: «subagentes: revisa el costo del abono; busca el riesgo de la roya; propón la salida más barata» — cada subtarea va a un clon mío con uno de tus 6 roles (investigación, estrategia, ejecución, oposición, optimización, control de calidad).\n" +
		"• Swarm: «swarm: tarea 1; tarea 2; tarea 3» — lo mismo, pensado para tandas; separas con «;» o una tarea por línea.\n\n" +
		"Y se activa solo: si tu mensaje trae varias partes, una lista, una avalancha o una tarea profunda, despliego subagentes automáticamente y te lo informo, sin prefijo.\n\n" +
		"Reglas de la casa: tandas de 12 subtareas en filita hasta acabar, 4 trabajadores a la vez (CHASE_SWARM_WORKERS, tope 8), un subagente no despliega otro enjambre, lo consecuente (borrar, enviar, pagar, publicar) nunca corre dentro del enjambre y vuelve para tu confirmación una por una, y el gasto de modelo de todo el enjambre cae en el mismo presupuesto diario."
}

// codeGitDegradation is the deterministic, 0-token answer for a
// code/git subtask when no model is configured: a concrete plan,
// the exact setup that is missing, and copyable commands —
// declared as NOT executed. It never fakes running code or git,
// and it beats a dead swarm of no-model evasions.
func codeGitDegradation(sub string) string {
	low := normLow(sub)
	var b strings.Builder
	// Wording avoids the swarm's no-model failure phrases on
	// purpose: this degradation IS the usable result, not an
	// evasion, and must render as such.
	b.WriteString("🛠️ Degradación servicial sin modelo (determinista, 0 tokens): todavía no conectaste un modelo, así que NO ejecuté código ni git ni toqué ningún archivo o repositorio; no finjo la ejecución. Esto sí te dejo listo:\n")
	if swarmGitRe.MatchString(low) {
		b.WriteString("Plan git, en orden:\n" +
			"1. Estado real antes de tocar nada: `git status --short` y rama actual con `git branch --show-current`.\n" +
			"2. Alcance del cambio: `git diff --stat` (y `git diff` para el detalle) y últimos commits con `git log --oneline -5`.\n" +
			"3. Decidir qué archivos entran y cuáles no; nada de `git add .` a ciegas si hay archivos ajenos.\n" +
			"4. Commit/push/merge solo con tu confirmación una por una en un turno normal: son consecuentes y nunca corren dentro del enjambre.\n")
	} else {
		b.WriteString("Plan de código, en orden:\n" +
			"1. Reproducir primero: comando o entrada exacta que dispara el problema y salida esperada vs. obtenida.\n" +
			"2. Localizar el archivo y la función responsables antes de cambiar nada.\n" +
			"3. Cambio mínimo que resuelve la causa, sin reescribir de más.\n" +
			"4. Verificar con la prueba del proyecto" + codeTestHint(low) + " y declarar el resultado real, no el deseado.\n")
	}
	b.WriteString("Qué falta para ejecutarlo de verdad (setup):\n" +
		"• Un modelo conectado: corre `chase setup` (API, p. ej. OpenRouter, o modelo local); con eso esta misma subtarea corre con subagente y herramientas.\n" +
		"• La ruta del repositorio o del archivo y, si hay error, el mensaje exacto pegado aquí; con eso sigo en local en lo determinista que aplique (leer, calcular, verificar) sin inventar el resto.")
	return b.String()
}

// codeTestHint names the usual verification command when the
// subtask itself names the language; silent otherwise.
func codeTestHint(low string) string {
	switch {
	case strings.Contains(low, "golang") || strings.Contains(low, "en go") || strings.Contains(low, ".go"):
		return " (`go vet ./...` y `go test ./...`)"
	case strings.Contains(low, "python") || strings.Contains(low, ".py"):
		return " (`python -m pytest`)"
	case strings.Contains(low, "javascript") || strings.Contains(low, "typescript") || strings.Contains(low, ".js") || strings.Contains(low, ".ts"):
		return " (`npm test`)"
	case strings.Contains(low, "rust") || strings.Contains(low, ".rs"):
		return " (`cargo test`)"
	case strings.Contains(low, "bash") || strings.Contains(low, ".sh"):
		return " (`bash -n` para sintaxis y correrlo con entrada de prueba)"
	}
	return ""
}

// swarmAnswer claims the parallel/subagent/swarm intents.
func (a *Agent) swarmAnswer(msg string, strong bool) (Reply, bool) {
	trimmed := strings.TrimSpace(msg)
	if generalHelpRe.MatchString(trimmed) {
		en := strings.Contains(normLow(trimmed), "what can you do") || normLow(trimmed) == "help"
		base := ""
		if a.Router != nil {
			ask := "/help"
			if en {
				ask = "help"
			}
			if res, ok := a.routeGuarded(ask); ok {
				base = res.Answer
			}
		}
		if en {
			if base == "" {
				base = "I'm Chase 🐶. Ask me in plain words."
			}
			return Reply{Text: base + "\n" + tools.CountLineEN() + "\n" + swarmHelpSectionEN() + "\n" + declaredLimitsEN, Route: "help"}, true
		}
		if base == "" {
			base = "Soy Chase 🐶. Pregúntame en palabras normales."
		}
		return Reply{Text: base + "\n" + tools.CountLineES() + "\n" + swarmHelpSection() + "\n" + declaredLimitsES, Route: "help"}, true
	}
	if m := swarmRecoveryRe.FindStringSubmatch(trimmed); m != nil {
		tema := strings.TrimSpace(m[1])
		text := "Estrategia de recuperación: si un subagente falla buscando " + tema + ", reintento con una alternativa distinta sin devolverte la tarea: primero memoria y notas locales, después búsqueda web con otra consulta, y si aun así falta evidencia declaro exactamente el dato que falta con fuente y fecha. El resto del enjambre sigue en paralelo y el fallo de uno no tumba los demás."
		if a.Store != nil {
			if snips := a.Store.Search(tema, 2000); len(snips) > 0 {
				text += "\n\nDe mi memoria sobre " + tema + ": " + snips[0].Text
			}
		}
		return Reply{Text: text, Route: "swarm"}, true
	}
	if swarmAskRe.MatchString(trimmed) {
		return Reply{Text: swarmHelp(), Route: "swarm"}, true
	}
	m := swarmPrefixRe.FindStringSubmatch(trimmed)
	autoReason := ""
	var autoTasks []string
	if m == nil {
		// Automatic deployment (Lucas 2026-12-16): the task
		// itself decides. No prefix needed.
		autoTasks, autoReason = autoSwarmTasks(trimmed)
		if len(autoTasks) < 2 {
			return Reply{}, false
		}
	}
	if a.swarmDepth > 0 {
		return Reply{Text: "🐶 Soy un subagente de un enjambre: resuelvo mi subtarea, pero no despliego otro enjambre adentro. Eso evita que el gasto y el trabajo exploten sin control; el enjambre grande lo pide el dueño en el chat principal.", Route: "swarm"}, true
	}
	subtasks := autoTasks
	if m != nil {
		subtasks = swarm.SplitTasks(m[2])
	}
	if len(subtasks) == 0 {
		return Reply{Text: swarmHelp(), Route: "swarm"}, true
	}
	if len(subtasks) == 1 {
		return Reply{Text: "🐝 Para trabajar en paralelo necesito al menos dos subtareas separadas con «;» o una por línea. Ejemplo: «en paralelo: cuánto es 2+2; convierte 5 kg a libras».", Route: "swarm"}, true
	}
	extra := 0
	if len(subtasks) > swarmMaxSubtasks {
		// Avalanche queue: waves of swarmMaxSubtasks until
		// nothing is left pending or unfinished.
		head, tail := subtasks[:swarmMaxSubtasks], subtasks[swarmMaxSubtasks:]
		r1, _ := a.swarmAnswer("swarm: "+strings.Join(head, "; "), strong)
		r2, _ := a.swarmAnswer("swarm: "+strings.Join(tail, "; "), strong)
		head2 := "🐝 Avalancha en filita: " + itoa(len(subtasks)) + " subtareas en tandas de " + itoa(swarmMaxSubtasks) + ", ejecutándose hasta acabar, sin dejar nada pendiente.\n\n"
		return Reply{Text: head2 + r1.Text + "\n\n— siguiente tanda —\n\n" + r2.Text, Route: "swarm", Input: r1.Input + r2.Input, Output: r1.Output + r2.Output}, true
	}

	// Budget reservation up front (opposition review): the swarm
	// may spend at most swarmMaxModel model calls, and only if the
	// daily budget can cover their worst case before any starts.
	modelSlots := len(subtasks) // máxima capacidad: el presupuesto diario, no un cupo fijo, pone el techo
	if a.Ledger != nil && a.Limits.MaxPerDay > 0 {
		used, err := a.Ledger.TodayTotal()
		perCall := a.Limits.MaxInputPerTurn + a.Limits.MaxOutputPerTurn
		if err == nil && perCall > 0 {
			if afford := (a.Limits.MaxPerDay - used) / perCall; afford < modelSlots {
				modelSlots = afford
			}
			if modelSlots < 0 {
				modelSlots = 0
			}
		}
	}
	var modelUsed atomic.Int32
	modelSem := make(chan struct{}, swarmModelConc)
	// Explicit dependency («después», «luego», «depende»…) means
	// declared order + sequential execution with predecessors'
	// results in hand, never blind parallel independents. The
	// deep-task fan-out embeds the original wording in every
	// role subtask, so a dependency word inside the task itself
	// is not a dependency between subtasks.
	// The auto splitter strips the connector itself, so its
	// declared reason is also a dependency signal.
	dependent := strings.Contains(autoReason, "dependencia explícita")
	if !strings.Contains(autoReason, "tarea profunda") {
		for _, sub := range subtasks {
			if swarmDependencyRe.MatchString(normLow(sub)) {
				dependent = true
			}
		}
	}
	noModel := a.Client == nil || !a.Client.Available()

	type outcome struct {
		text       string
		route      string
		input, out int
	}
	// outcomes se escribe desde las goroutines del enjambre y
	// una subtarea huérfana (plazo vencido, cierre declarado)
	// puede escribir tarde: todo acceso va bajo outcomesMu y al
	// cerrar se lee una copia, nunca la tajada viva.
	outcomes := make([]outcome, len(subtasks))
	var outcomesMu sync.Mutex
	setOutcome := func(i int, oc outcome) {
		outcomesMu.Lock()
		outcomes[i] = oc
		outcomesMu.Unlock()
	}
	jobs := make([]swarm.Job, len(subtasks))
	for i, sub := range subtasks {
		i, sub := i, sub
		role := swarm.Roles[i%len(swarm.Roles)]
		jobs[i] = swarm.Job{
			ID:    fmt.Sprintf("sub-%d", i+1),
			Title: sub,
			Role:  role,
			Run: func(ctx context.Context) (string, error) {
				guard := func(msg string) (string, error) {
					setOutcome(i, outcome{text: msg, route: "swarm-guard"})
					return msg, nil
				}
				if swarmConsequentialRe.MatchString(normLow(sub)) {
					return guard("⏸️ No la ejecuté dentro del enjambre: es una acción consecuente y necesita tu confirmación una por una, en un turno normal. Pídemela sola y la revisamos.")
				}
				// Parallel local tools first: 0 tokens, no model.
				if out, ok := tools.TryIn(sub, a.Cerebro); ok {
					setOutcome(i, outcome{text: out, route: "tool"})
					return out, nil
				}
				// Code/git without a model: deterministic helpful
				// degradation (plan + missing setup, no fake
				// execution) instead of a dead no-model swarm.
				if noModel && swarmCodeRe.MatchString(normLow(sub)) {
					deg := codeGitDegradation(sub)
					setOutcome(i, outcome{text: deg, route: "swarm-degraded"})
					return deg, nil
				}
				if len([]rune(sub)) > 2000 {
					return guard("⏸️ Subtarea demasiado larga para el enjambre (tope 2000 caracteres): pártela o pídemela sola.")
				}
				if err := ctx.Err(); err != nil {
					return guard("⏸️ No la ejecuté: el enjambre ya cerró declarado (" + err.Error() + "); tras el cierre no llamo al modelo ni a herramientas.")
				}
				if int(modelUsed.Add(1)) > modelSlots {
					return guard("⏸️ Retenida por presupuesto: el presupuesto diario no cubre otro subagente con modelo por adelantado. Pídemela sola o mañana.")
				}
				select {
				case modelSem <- struct{}{}:
					defer func() { <-modelSem }()
				case <-ctx.Done():
					return guard("⏸️ No la ejecuté: el enjambre ya cerró declarado (" + ctx.Err().Error() + "); tras el cierre no llamo al modelo ni a herramientas.")
				}
				// Subagent: a clone with its own per-turn state,
				// shared stores/ledger, role hint riding the task.
				// In a dependent chain (sequential, declared
				// order) it also receives its predecessors' real
				// results: sequential guarantees they are already
				// written when this job starts.
				task := swarm.RoleHint(role) + "\nSubtarea: " + sub
				if dependent && i > 0 {
					var prev []string
					outcomesMu.Lock()
					prevTexts := make([]string, i)
					for j := 0; j < i; j++ {
						prevTexts[j] = outcomes[j].text
					}
					outcomesMu.Unlock()
					for j := 0; j < i; j++ {
						if t := strings.TrimSpace(prevTexts[j]); t != "" {
							prev = append(prev, fmt.Sprintf("%d. %s\nResultado: %s", j+1, subtasks[j], truncateRunesAgent(t, 1200)))
						}
					}
					if len(prev) > 0 {
						task = swarm.RoleHint(role) + fmt.Sprintf("\nOrden declarado: eres la subtarea %d de %d y dependes de las anteriores, que ya corrieron en serie. Usa sus resultados reales de abajo; no los reinventes ni decidas como si no existieran.\nResultados anteriores:\n%s\nSubtarea: %s",
							i+1, len(subtasks), strings.Join(prev, "\n"), sub)
					}
				}
				clone := a.CloneForParallelChat()
				clone.swarmDepth = a.swarmDepth + 1
				rep, err := clone.AnswerContext(ctx, task, strong)
				setOutcome(i, outcome{text: rep.Text, route: rep.Route, input: rep.Input, out: rep.Output})
				if err != nil {
					return rep.Text, err
				}
				return rep.Text, nil
			},
		}
	}
	// Dependent subtasks run sequentially in the declared order
	// (Options.Sequential guarantees it; Workers:1 alone would
	// race for the slot), each receiving its predecessors'
	// results. Independents fan out in parallel as before.
	results := swarm.Run(a.ctxTurno(), jobs, swarm.Options{
		Workers: swarmWorkers(), Timeout: swarmTimeout, MaxJobs: swarmMaxSubtasks,
		Sequential: dependent, GlobalTimeout: swarmGlobalTimeout(),
	})
	outcomesMu.Lock()
	outcomes = append([]outcome(nil), outcomes...)
	outcomesMu.Unlock()
	text := swarm.RenderOrdered("Enjambre Chase", results, dependent)
	if dependent {
		order := make([]string, len(subtasks))
		for i := range subtasks {
			order[i] = itoa(i + 1)
		}
		text = "🔗 Dependencia explícita detectada en tus subtareas («después», «luego», «depende» o similar): no corren como independientes en paralelo ciego. Orden declarado: " +
			strings.Join(order, " → ") + "; cada una corre en serie y recibe el resultado real de las anteriores.\n" + text
	}
	if calcs := deterministicCalcs(msg); len(calcs) > 0 {
		text = "🧮 Cálculo determinista en Go (0 tokens): " + strings.Join(calcs, "; ") + ".\n" + text
	}
	if autoReason != "" {
		how := "en paralelo"
		if dependent {
			how = "en serie en el orden declarado, por la dependencia explícita"
		}
		text = "🐝 Despliego automáticamente " + itoa(len(subtasks)) + " subagentes " + how + " (" + autoReason + "), sin que tengas que pedirlo.\n" + text
	}
	toolCount, modelCount, guardCount, degradedCount, inTok, outTok := 0, 0, 0, 0, 0, 0
	for _, oc := range outcomes {
		switch oc.route {
		case "tool":
			toolCount++
		case "swarm-guard":
			guardCount++
		case "swarm-degraded":
			degradedCount++
		case "":
		default:
			modelCount++
		}
		inTok += oc.input
		outTok += oc.out
	}
	text += fmt.Sprintf("\n\nResumen honesto: %d subtareas con herramienta local a 0 tokens, %d con subagente/modelo, %d retenidas por consecuentes.",
		toolCount, modelCount, guardCount)
	if degradedCount > 0 {
		text += fmt.Sprintf(" %d con degradación determinista de código/git sin modelo (plan y setup que falta, sin fingir ejecución).", degradedCount)
	}
	text += fmt.Sprintf(" Tokens del enjambre: %d entrada + %d salida, en el mismo presupuesto diario.", inTok, outTok)
	if dependent {
		text += " Corrieron en serie en el orden declarado, cada una con el resultado de las anteriores, para no decidir sobre resultados que aún no existían."
	}
	if extra > 0 {
		text += fmt.Sprintf(" Dejé fuera %d subtareas por el tope de %d; pídemelas en otra tanda.", extra, swarmMaxSubtasks)
	}
	return Reply{Text: text, Route: "swarm", Input: inTok, Output: outTok}, true
}

func itoa(n int) string { return strconv.Itoa(n) }

func truncateRunesAgent(s string, max int) string {
	r := []rune(s)
	if len(r) <= max {
		return s
	}
	return string(r[:max]) + "…"
}

// deterministicCalcs extracts arithmetic embedded in a mixed
// request and evaluates it in Go at 0 tokens BEFORE the swarm
// splits the message (Ola 1 real failure: «rinde 38 cargas y
// tengo 4 hectáreas» was split on «y» and no subagent ever
// computed 38×4=152). Results enter the synthesis verbatim.
var (
	swarmExplicitCalcRe = regexp.MustCompile(`(\d+(?:[.,]\d+)?)\s*(×|x|\*|\+|÷|/)\s*(\d+(?:[.,]\d+)?)`)
	swarmVerbalProdRe   = regexp.MustCompile(`(?i)(\d+(?:[.,]\d+)?)\s+([a-záéíóúñ]+)\s+y\s+tengo\s+(\d+(?:[.,]\d+)?)\s+([a-záéíóúñ]+)`)
	swarmPercentOfRe    = regexp.MustCompile(`(?i)(\d+(?:[.,]\d+)?)\s*%\s+de\s+(\d+(?:[.,]\d+)?)`)
)

func parseCalcNum(s string) (float64, bool) {
	v, err := strconv.ParseFloat(strings.Replace(s, ",", ".", 1), 64)
	return v, err == nil
}

func fmtCalcNum(v float64) string {
	return strconv.FormatFloat(v, 'f', -1, 64)
}

func deterministicCalcs(msg string) []string {
	var out []string
	seen := map[string]bool{}
	add := func(s string) {
		if !seen[s] {
			seen[s] = true
			out = append(out, s)
		}
	}
	for _, m := range swarmVerbalProdRe.FindAllStringSubmatch(msg, -1) {
		a, ok1 := parseCalcNum(m[1])
		b, ok2 := parseCalcNum(m[3])
		if ok1 && ok2 {
			add(fmt.Sprintf("%s %s × %s %s = %s %s", fmtCalcNum(a), m[2], fmtCalcNum(b), m[4], fmtCalcNum(a*b), m[2]))
		}
	}
	for _, m := range swarmPercentOfRe.FindAllStringSubmatch(msg, -1) {
		p, ok1 := parseCalcNum(m[1])
		base, ok2 := parseCalcNum(m[2])
		if ok1 && ok2 {
			add(fmt.Sprintf("el %s%% de %s = %s", fmtCalcNum(p), fmtCalcNum(base), fmtCalcNum(p/100*base)))
		}
	}
	for _, m := range swarmExplicitCalcRe.FindAllStringSubmatch(msg, -1) {
		a, ok1 := parseCalcNum(m[1])
		b, ok2 := parseCalcNum(m[3])
		if !ok1 || !ok2 {
			continue
		}
		var r float64
		op := m[2]
		switch op {
		case "×", "x", "*":
			r, op = a*b, "×"
		case "+":
			r = a + b
		case "÷", "/":
			if b == 0 {
				continue
			}
			r, op = a/b, "÷"
		}
		add(fmt.Sprintf("%s %s %s = %s", fmtCalcNum(a), op, fmtCalcNum(b), fmtCalcNum(r)))
	}
	return out
}
