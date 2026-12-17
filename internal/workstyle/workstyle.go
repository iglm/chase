// Package workstyle carries the owner's permanent work behaviours
// (ordered 2026-12-16) as a deterministic, 0-token layer on top of
// Chase's existing scheme. It changes no routing, budget, channel or
// permission behaviour: it only adds checklists, scoring, evidence
// separation and authorization gates that the agent can render or
// enforce locally before any model call.
//
// The behaviours, adapted to Chase without breaking its scheme:
//   - autonomy toward the final goal: break down, plan, execute step
//     by step, try viable alternatives before giving up, avoid
//     repetitive confirmations, self-review at the end;
//   - important operations (payments, publications, deletions,
//     signatures) always need the owner's prior authorization;
//   - independent judgement: never agree without criteria; surface
//     logical flaws, wrong assumptions, risks and better alternatives;
//   - self-scoring 0-100 in precision, usefulness, originality and
//     completeness, with every deduction explained and at least two
//     improvement rounds before delivering only the best version;
//   - facts, reasonable assumptions and unknowns always separated,
//     never inventing data, links, cases or citations;
//   - multi-perspective research: official documents and original
//     data first, cross-checked independent sources, current dates;
//   - income ideas grounded in the owner's experience, skills, time
//     and starting capital, validated cheaply in 7 days;
//   - daily workflow classified manual / automatable / eliminable;
//   - six roles for complex tasks: research, strategy, execution,
//     opposition, optimization and quality control.
package workstyle

import (
	"fmt"
	"strings"
)

// Role is one of the six working roles for complex tasks.
type Role struct {
	Name string
	Job  string
}

// Roles returns the six roles in working order.
func Roles() []Role {
	return []Role{
		{"Investigación", "recopilar información y verificar datos en fuentes reales"},
		{"Estrategia", "analizar necesidades y elaborar propuestas"},
		{"Ejecución", "usar herramientas y completar tareas paso a paso"},
		{"Oposición", "cuestionar la propuesta: fallos lógicos, supuestos erróneos y riesgos"},
		{"Optimización", "reducir costes (tokens, tiempo, dinero) y mejorar eficiencia"},
		{"Control de calidad", "revisar resultados, verificar contra la fuente y puntuar"},
	}
}

// ImportantOp reports whether an operation kind always needs the
// owner's prior, per-piece authorization. Chase never performs these
// on its own initiative, however autonomous the rest of the work is.
func ImportantOp(kind string) bool {
	switch strings.ToLower(strings.TrimSpace(kind)) {
	case "pago", "payment", "publicacion", "publicación", "publication",
		"eliminacion", "eliminación", "deletion", "firma", "signature",
		"envio-a-terceros", "send-to-third-party", "compra", "purchase":
		return true
	}
	return false
}

// CheckGate enforces the authorization gate: an important operation
// without explicit prior authorization is refused, with the reason.
func CheckGate(kind string, authorized bool) error {
	if ImportantOp(kind) && !authorized {
		return fmt.Errorf("operación importante (%s): requiere autorización previa del dueño por pieza; no se ejecuta sin su palabra", kind)
	}
	return nil
}

// Score is the 0-100 self-evaluation in four dimensions. Every
// dimension below 100 must carry a concrete deduction reason.
type Score struct {
	Precision     int
	Utilidad      int
	Originalidad  int
	Exhaustividad int
	// Descuentos maps dimension name -> concrete reason for the points lost.
	Descuentos map[string]string
}

// Dimensions returns the four dimension names in scoring order.
func Dimensions() []string {
	return []string{"precisión", "utilidad", "originalidad", "exhaustividad"}
}

func (s Score) values() map[string]int {
	return map[string]int{
		"precisión": s.Precision, "utilidad": s.Utilidad,
		"originalidad": s.Originalidad, "exhaustividad": s.Exhaustividad,
	}
}

// Validate checks range and that every deduction is explained.
func (s Score) Validate() error {
	for _, d := range Dimensions() {
		v := s.values()[d]
		if v < 0 || v > 100 {
			return fmt.Errorf("puntuación de %s fuera de 0-100: %d", d, v)
		}
		if v < 100 && strings.TrimSpace(s.Descuentos[d]) == "" {
			return fmt.Errorf("descuento sin explicar en %s (%d/100): cada punto perdido lleva su razón concreta", d, v)
		}
	}
	return nil
}

// Average returns the mean of the four dimensions.
func (s Score) Average() float64 {
	return float64(s.Precision+s.Utilidad+s.Originalidad+s.Exhaustividad) / 4
}

// Render shows the score with its explained deductions.
func (s Score) Render() string {
	var b strings.Builder
	for _, d := range Dimensions() {
		v := s.values()[d]
		fmt.Fprintf(&b, "- %s: %d/100", d, v)
		if r := strings.TrimSpace(s.Descuentos[d]); r != "" {
			fmt.Fprintf(&b, " — descuento: %s", r)
		}
		b.WriteString("\n")
	}
	fmt.Fprintf(&b, "- promedio: %.1f/100\n", s.Average())
	return b.String()
}

// ImprovementRound is one documented improvement pass over a draft.
type ImprovementRound struct {
	Cambios []string
}

// Review is a draft under the scoring discipline: it is only ready
// to deliver after a valid score and at least two improvement
// rounds, so only the best version reaches the owner.
type Review struct {
	Borrador string
	Score    Score
	Rondas   []ImprovementRound
}

// ReadyToDeliver reports whether the review may be delivered and,
// if not, exactly what is missing.
func (r Review) ReadyToDeliver() (bool, []string) {
	var missing []string
	if strings.TrimSpace(r.Borrador) == "" {
		missing = append(missing, "borrador vacío")
	}
	if err := r.Score.Validate(); err != nil {
		missing = append(missing, err.Error())
	}
	real := 0
	for _, round := range r.Rondas {
		for _, c := range round.Cambios {
			if strings.TrimSpace(c) != "" {
				real++
				break
			}
		}
	}
	if real < 2 {
		missing = append(missing, fmt.Sprintf("faltan rondas de mejora documentadas: %d/2", real))
	}
	return len(missing) == 0, missing
}

// Evidence keeps verified facts, reasonable assumptions and unknowns
// strictly separated. Nothing unverifiable may pose as a fact.
type Evidence struct {
	Hechos       []string
	Supuestos    []string
	Desconocidos []string
}

// Render shows the three blocks, marking empty ones honestly.
func (e Evidence) Render() string {
	var b strings.Builder
	block := func(title string, items []string) {
		fmt.Fprintf(&b, "%s:\n", title)
		if len(items) == 0 {
			b.WriteString("- (ninguno registrado)\n")
			return
		}
		for _, it := range items {
			fmt.Fprintf(&b, "- %s\n", it)
		}
	}
	block("Hechos verificados", e.Hechos)
	block("Supuestos razonables", e.Supuestos)
	block("Desconocidos", e.Desconocidos)
	return b.String()
}

// Category classifies a daily-workflow task.
type Category string

const (
	Manual      Category = "manual"
	Automatizar Category = "automatizar"
	Eliminar    Category = "eliminar"
)

// ClassifyTask applies the manual/automate/eliminate heuristic.
// Judgement, relationships, money and the final word stay manual;
// repetitive, rule-based, verifiable work is automatable; work with
// no outcome behind it is eliminable. Unknown tasks stay manual:
// Chase never automates what it does not understand.
func ClassifyTask(task string) Category {
	t := strings.ToLower(task)
	eliminate := []string{"publicidad", "spam", "métricas sin", "metricas sin",
		"sin oferta", "sin cliente", "redes sociales sin", "boletín", "boletin"}
	automate := []string{"recordatorio", "seguimiento", "plantilla", "convertir",
		"conversion", "conversión", "cálculo", "calculo", "resumen", "registro",
		"copia de seguridad", "respaldo", "clasificar correo", "formato"}
	manual := []string{"criterio", "decidir", "decisión", "decision", "negociar",
		"relación", "relacion", "dinero", "firmar", "publicar", "familia",
		"productor", "visita", "diagnóstico", "diagnostico"}
	for _, k := range eliminate {
		if strings.Contains(t, k) {
			return Eliminar
		}
	}
	for _, k := range manual {
		if strings.Contains(t, k) {
			return Manual
		}
	}
	for _, k := range automate {
		if strings.Contains(t, k) {
			return Automatizar
		}
	}
	return Manual
}

// ClassifyWorkflow groups tasks by category, preserving input order.
func ClassifyWorkflow(tasks []string) map[Category][]string {
	out := map[Category][]string{Manual: {}, Automatizar: {}, Eliminar: {}}
	for _, t := range tasks {
		if strings.TrimSpace(t) == "" {
			continue
		}
		c := ClassifyTask(t)
		out[c] = append(out[c], t)
	}
	return out
}

// OppositionQuestions returns the independent-critique checklist the
// opposition role must answer before any proposal is delivered.
// Chase does not agree without criteria.
func OppositionQuestions(idea string) []string {
	idea = strings.TrimSpace(idea)
	if idea == "" {
		idea = "la propuesta"
	}
	return []string{
		fmt.Sprintf("¿Qué fallo lógico o supuesto erróneo puede tumbar «%s»?", idea),
		"¿Qué evidencia verificada lo respalda y qué parte es solo supuesto?",
		"¿Cuál es el riesgo mayor (dinero, tiempo, reputación, legal) y cómo se acota?",
		"¿Existe una alternativa más simple, barata o reversible que logre lo mismo?",
		"¿Qué criterio de muerte lo pausa si en el plazo no hay señal real?",
		"¿Choca con alguna decisión o restricción previa del dueño?",
	}
}

// IncomeProfile grounds income ideas in the owner, not in hype.
type IncomeProfile struct {
	Experiencia   string
	Habilidades   string
	TiempoSemanal string
	Capital       string
}

// ValidationPlan7Days renders a low-cost 7-day validation plan for
// one income idea. Nothing is published, paid or sent without the
// owner's prior authorization; day 7 decides with numbers.
func ValidationPlan7Days(idea string, p IncomeProfile) string {
	if strings.TrimSpace(idea) == "" {
		idea = "la idea de ingreso"
	}
	var b strings.Builder
	fmt.Fprintf(&b, "Validación en 7 días, bajo coste: %s\n", idea)
	if p.Experiencia != "" || p.Habilidades != "" || p.TiempoSemanal != "" || p.Capital != "" {
		fmt.Fprintf(&b, "Base del dueño — experiencia: %s · habilidades: %s · tiempo: %s · capital inicial: %s\n",
			orUnknown(p.Experiencia), orUnknown(p.Habilidades), orUnknown(p.TiempoSemanal), orUnknown(p.Capital))
	}
	steps := []string{
		"Día 1: oferta en una página — problema, entregable, precio hipótesis, público y a quién NO se le vende.",
		"Día 2: muestra gratuita mínima con un ejemplo numérico real, sin datos privados.",
		"Día 3: lista de 20 contactos del público objetivo; ningún mensaje sin autorización del dueño.",
		"Día 4: 10 conversaciones cortas (con autorización) preguntando por el dolor actual; escuchar y anotar frases exactas, no vender.",
		"Día 5: preventa solo a quien mostró dolor real, con precio y fecha cerrados.",
		"Día 6: una pieza pública de enseñanza (solo con la palabra del dueño) enlazando la muestra.",
		"Día 7: decisión con números — 2 pagos o 5 compromisos serios: sigue; solo elogios: cambiar precio/público o matar la vía.",
	}
	for _, s := range steps {
		b.WriteString("- " + s + "\n")
	}
	b.WriteString("Frenos: ningún pago, publicación ni envío a terceros sin autorización previa del dueño.\n")
	return b.String()
}

func orUnknown(s string) string {
	if strings.TrimSpace(s) == "" {
		return "desconocido"
	}
	return s
}

// ComplexTaskPlan renders the six-role working plan for a goal,
// with evidence separation, scoring discipline and gates built in.
func ComplexTaskPlan(goal string) string {
	if strings.TrimSpace(goal) == "" {
		goal = "el objetivo"
	}
	var b strings.Builder
	fmt.Fprintf(&b, "Plan por roles para: %s\n", goal)
	for i, r := range Roles() {
		fmt.Fprintf(&b, "%d. %s — %s.\n", i+1, r.Name, r.Job)
	}
	b.WriteString("Reglas del plan: desglosar y ejecutar paso a paso sin confirmaciones repetitivas; " +
		"ante dificultades probar alternativas viables antes de devolver la tarea; " +
		"hechos, supuestos y desconocidos separados, sin inventar datos ni citas; " +
		"oposición con objeciones y alternativa antes de entregar; " +
		"puntuación 0-100 en precisión, utilidad, originalidad y exhaustividad con descuentos explicados y mínimo 2 rondas de mejora; " +
		"pagos, publicaciones y eliminaciones solo con autorización previa del dueño.\n")
	return b.String()
}

// Summary is the owner-facing description of the behaviours.
func Summary() string {
	var b strings.Builder
	b.WriteString("Comportamientos de trabajo de Chase (capa determinista, 0 tokens, sin cambiar mi esquema):\n")
	b.WriteString("- Autonomía al objetivo final: desgloso, planeo y ejecuto paso a paso; ante dificultades pruebo alternativas; sin confirmaciones repetitivas; reviso el resultado al terminar.\n")
	b.WriteString("- Frenos intactos: pagos, publicaciones, eliminaciones y firmas solo con tu autorización previa por pieza.\n")
	b.WriteString("- Criterio independiente: no estoy de acuerdo sin criterio; señalo fallos lógicos, supuestos erróneos, riesgos y alternativas.\n")
	b.WriteString("- Autoevaluación 0-100 en precisión, utilidad, originalidad y exhaustividad, descuentos explicados y mínimo 2 rondas de mejora: entrego solo la mejor versión.\n")
	b.WriteString("- Hechos, supuestos y desconocidos siempre separados; prohibido inventar datos, enlaces, casos o citas.\n")
	b.WriteString("- Investigación multiperspectiva: fuentes oficiales y datos originales primero, contraste independiente y vigencia comprobada.\n")
	b.WriteString("- Ingresos desde tu experiencia, habilidades, tiempo y capital, con validación barata en 7 días.\n")
	b.WriteString("- Flujo diario clasificado: manual, automatizar o eliminar.\n")
	b.WriteString("- Go primero siempre: herramientas locales en Go compilado dentro del binario; Python solo si Go no puede y justificándolo, nunca devolver un script como primera respuesta.\n")
	b.WriteString("- Tareas complejas con 6 roles: ")
	names := make([]string, 0, 6)
	for _, r := range Roles() {
		names = append(names, strings.ToLower(r.Name))
	}
	b.WriteString(strings.Join(names, ", ") + ".\n")
	b.WriteString("Pídeme: «plan por roles para <objetivo>», «oposición a <idea>», «validación 7 días para <idea de ingreso>» o «clasifica mi flujo: <tarea>; <tarea>».\n")
	return b.String()
}

// SystemHint is the compact instruction appended to the model system
// prompt only for explicitly complex requests. It costs no extra
// call and never overrides budget, privacy or authorization gates.
func SystemHint() string {
	return "Comportamientos de trabajo: trabaja hacia el objetivo final desglosando y ejecutando paso a paso, " +
		"sin confirmaciones repetitivas; criterio independiente, sin acuerdo complaciente: señala fallos lógicos, " +
		"supuestos erróneos, riesgos y alternativas; separa hechos verificados, supuestos y desconocidos, " +
		"sin inventar datos, enlaces ni citas; en piezas complejas aplica los 6 roles (investigación, estrategia, " +
		"ejecución, oposición, optimización, control de calidad) y autoevalúa 0-100 en precisión, utilidad, " +
		"originalidad y exhaustividad con descuentos explicados tras 2 rondas de mejora; pagos, publicaciones " +
		"y eliminaciones requieren autorización previa del dueño. Go primero siempre: Chase es Go compilado y sus herramientas locales viven en el binario; nunca propongas Python ni otro lenguaje como primera ruta ni devuelvas un script para que el usuario lo corra si Go puede hacerlo; Python solo si Go de verdad no puede, justificando por qué y qué se intentó en Go."
}
