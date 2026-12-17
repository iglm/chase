package agent

import (
	"context"
	"fmt"
	"os"
	"regexp"
	"strconv"
	"strings"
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
	swarmDependencyRe    = regexp.MustCompile(`\b(luego|despues|con eso|con ese resultado|primero|si resulta|a partir de eso|enseguida)\b`)
	swarmConsequentialRe = regexp.MustCompile(`\b(borra|borrar|elimina|eliminar|envia|enviar|manda|mandar|paga|pagar|compra|comprar|publica|publicar|vende|vender|transfiere|transferir|apaga|apagar|reinicia|instala|instalar|ejecuta|ejecutar|firma|firmar|radica|radicar)\b`)
)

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
			return Reply{Text: base + "\n" + swarmHelpSectionEN() + "\n" + declaredLimitsEN, Route: "help"}, true
		}
		if base == "" {
			base = "Soy Chase 🐶. Pregúntame en palabras normales."
		}
		return Reply{Text: base + "\n" + swarmHelpSection() + "\n" + declaredLimitsES, Route: "help"}, true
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
	dependent := false
	for _, sub := range subtasks {
		if swarmDependencyRe.MatchString(normLow(sub)) {
			dependent = true
		}
	}

	type outcome struct {
		text       string
		route      string
		input, out int
	}
	outcomes := make([]outcome, len(subtasks))
	jobs := make([]swarm.Job, len(subtasks))
	for i, sub := range subtasks {
		i, sub := i, sub
		role := swarm.Roles[i%len(swarm.Roles)]
		jobs[i] = swarm.Job{
			ID:    fmt.Sprintf("sub-%d", i+1),
			Title: sub,
			Role:  role,
			Run: func(ctx context.Context) (string, error) {
				if swarmConsequentialRe.MatchString(normLow(sub)) {
					outcomes[i] = outcome{route: "swarm-guard"}
					return "⏸️ No la ejecuté dentro del enjambre: es una acción consecuente y necesita tu confirmación una por una, en un turno normal. Pídemela sola y la revisamos.", nil
				}
				// Parallel local tools first: 0 tokens, no model.
				if out, ok := tools.TryIn(sub, a.Cerebro); ok {
					outcomes[i] = outcome{text: out, route: "tool"}
					return out, nil
				}
				if len([]rune(sub)) > 2000 {
					outcomes[i] = outcome{route: "swarm-guard"}
					return "⏸️ Subtarea demasiado larga para el enjambre (tope 2000 caracteres): pártela o pídemela sola.", nil
				}
				if int(modelUsed.Add(1)) > modelSlots {
					outcomes[i] = outcome{route: "swarm-guard"}
					return "⏸️ Retenida por presupuesto: el presupuesto diario no cubre otro subagente con modelo por adelantado. Pídemela sola o mañana.", nil
				}
				modelSem <- struct{}{}
				defer func() { <-modelSem }()
				// Subagent: a clone with its own per-turn state,
				// shared stores/ledger, role hint riding the task.
				clone := a.CloneForParallelChat()
				clone.swarmDepth = a.swarmDepth + 1
				rep, err := clone.Answer(swarm.RoleHint(role)+"\nSubtarea: "+sub, strong)
				outcomes[i] = outcome{text: rep.Text, route: rep.Route, input: rep.Input, out: rep.Output}
				if err != nil {
					return rep.Text, err
				}
				return rep.Text, nil
			},
		}
	}
	workers := swarmWorkers()
	if dependent {
		workers = 1 // subtareas dependientes: en serie, no en paralelo ciego
	}
	results := swarm.Run(context.Background(), jobs, swarm.Options{
		Workers: workers, Timeout: swarmTimeout, MaxJobs: swarmMaxSubtasks,
	})
	text := swarm.Render("Enjambre Chase", results)
	if calcs := deterministicCalcs(msg); len(calcs) > 0 {
		text = "🧮 Cálculo determinista en Go (0 tokens): " + strings.Join(calcs, "; ") + ".\n" + text
	}
	if autoReason != "" {
		text = "🐝 Despliego automáticamente " + itoa(len(subtasks)) + " subagentes en paralelo (" + autoReason + "), sin que tengas que pedirlo.\n" + text
	}
	toolCount, modelCount, guardCount, inTok, outTok := 0, 0, 0, 0, 0
	for _, oc := range outcomes {
		switch oc.route {
		case "tool":
			toolCount++
		case "swarm-guard":
			guardCount++
		case "":
		default:
			modelCount++
		}
		inTok += oc.input
		outTok += oc.out
	}
	text += fmt.Sprintf("\n\nResumen honesto: %d subtareas con herramienta local a 0 tokens, %d con subagente/modelo, %d retenidas por consecuentes. Tokens del enjambre: %d entrada + %d salida, en el mismo presupuesto diario.",
		toolCount, modelCount, guardCount, inTok, outTok)
	if dependent {
		text += " Detecté lenguaje de dependencia entre subtareas, así que corrieron en serie para no decidir sobre resultados que aún no existían."
	}
	if extra > 0 {
		text += fmt.Sprintf(" Dejé fuera %d subtareas por el tope de %d; pídemelas en otra tanda.", extra, swarmMaxSubtasks)
	}
	return Reply{Text: text, Route: "swarm", Input: inTok, Output: outTok}, true
}

func itoa(n int) string { return strconv.Itoa(n) }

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
