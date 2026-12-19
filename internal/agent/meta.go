package agent

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/iglm/chase/internal/budget"
	"github.com/iglm/chase/internal/buildinfo"
	"github.com/iglm/chase/internal/goal"
	"github.com/iglm/chase/internal/packer"
	"github.com/iglm/chase/internal/plan"
	"github.com/iglm/chase/internal/planner"
	"github.com/iglm/chase/internal/promptfix"
	"github.com/iglm/chase/internal/session"
	"github.com/iglm/chase/internal/tools"
	"github.com/iglm/chase/internal/transfer"
	"github.com/iglm/chase/internal/updater"
)

// metaAnswer: /update, /goal, planificación previa y mejorador de
// prompts. Todo determinista y 0 tokens de modelo: la red solo se
// toca al buscar/aplicar actualización, nunca para pensar.
func (a *Agent) goalStore() *goal.Store {
	if a.Goals == nil {
		a.Goals = goal.FromEnv(a.LedgerPath)
	}
	return a.Goals
}

func (a *Agent) updateStatePath() string {
	if p := os.Getenv("CHASE_UPDATE_STATE"); p != "" {
		return p
	}
	dir := filepath.Dir(a.LedgerPath)
	if dir == "" || dir == "." {
		dir = a.Cerebro
	}
	return filepath.Join(dir, "update-state.json")
}

func updateInterval() time.Duration {
	if v := os.Getenv("CHASE_UPDATE_INTERVAL_HOURS"); v != "" {
		if h, err := strconv.Atoi(v); err == nil && h > 0 {
			return time.Duration(h) * time.Hour
		}
	}
	return 24 * time.Hour
}

// PeriodicUpdateCheck is called by the scheduler daemon: at most
// once per interval it asks GitHub for the latest release (0 model
// tokens). It only reports; it applies solely when the owner set
// CHASE_AUTO_UPDATE=1. Returns "" when nothing is due or new.
func (a *Agent) PeriodicUpdateCheck(ctx context.Context) string {
	if os.Getenv("CHASE_UPDATE_CHECK") == "off" {
		return ""
	}
	due, err := updater.PeriodicDue(a.updateStatePath(), updateInterval())
	if err != nil || !due {
		return ""
	}
	rel, newer, err := updater.Check(ctx)
	_ = updater.RecordCheck(a.updateStatePath(), rel.Version)
	if err != nil {
		return "update: no pude buscar actualización: " + err.Error()
	}
	if !newer {
		return ""
	}
	if os.Getenv("CHASE_AUTO_UPDATE") == "1" {
		if err := updater.Apply(ctx, rel); err != nil {
			if errors.Is(err, updater.ErrStagedUpdate) {
				return "update: " + rel.Tag + " lista; sal de Chase y vuelve a abrirlo para usarla"
			}
			return "update: hay " + rel.Tag + " pero no se aplicó: " + err.Error()
		}
		return "update: actualizado a " + rel.Tag + "; reinicia Chase para usarla"
	}
	return "update: hay una versión nueva " + rel.Tag + " (tienes " + buildinfo.Version + "); dime /update"
}

// executePlanBatch corre la racha local y, si el siguiente paso es
// RutaModelo, por fin lo ejecuta (audit C3): UNA llamada acotada
// fuera del lock del plan, con contexto mínimo (objetivo + acción +
// evidencia de dependencias cercada), tope = resto del presupuesto
// del plan y plazo del turno. Sin modelo o sin presupuesto, para
// declarado, como antes. Máximo 3 pasos modelo por turno.
func (a *Agent) executePlanBatch(store *plan.Store) (plan.Plan, string, error) {
	var reportes []string
	for modeloPasos := 0; ; {
		p, reporte, err := store.ExecuteLocalBatch(func(st plan.Step) (string, bool) {
			return tools.TryIn(st.Accion, a.Cerebro)
		})
		if err != nil {
			return p, strings.Join(reportes, "\n"), err
		}
		if reporte != "" {
			reportes = append(reportes, reporte)
		}
		next := p.Next()
		if next == nil || next.Ruta != plan.RutaModelo || modeloPasos >= 3 {
			return p, strings.Join(reportes, "\n"), nil
		}
		if a.Client == nil || !a.Client.Available() {
			reportes = append(reportes, fmt.Sprintf("Paso %d [modelo] esperando: no hay modelo configurado; lo local ya quedó hecho a 0 tokens.", next.Num))
			return p, strings.Join(reportes, "\n"), nil
		}
		var deps strings.Builder
		for _, d := range next.DependeDe {
			for _, st := range p.Pasos {
				if st.Num == d && st.Evidencia != "" {
					fmt.Fprintf(&deps, "Paso %d evidencia: %s\n", d, recortaRunas(st.Evidencia, 400))
				}
			}
		}
		user := "Objetivo del plan: " + recortaRunas(p.Objetivo, 500) +
			"\nPaso a resolver: " + recortaRunas(next.Accion, 500)
		if deps.Len() > 0 {
			user += "\n" + packer.FenceUntrusted("evidencia de pasos previos", deps.String())
		}
		system := "Eres Chase ejecutando UN paso de un plan. Responde solo el resultado del paso, breve y verificable, sin inventar datos que no estén en la evidencia. En esta llamada no tienes herramientas ni navegación." + packer.FenceRule
		est := budget.EstimateTokens(system) + budget.EstimateTokens(user)
		resto := p.PresupuestoTokens - p.TokensSpent
		maxOut := resto - est
		if maxOut > 500 {
			maxOut = 500
		}
		if maxOut < 50 {
			reportes = append(reportes, fmt.Sprintf("Paso %d [modelo] fuera de presupuesto del plan (%d/%d tokens): no llamo al modelo.", next.Num, p.TokensSpent, p.PresupuestoTokens))
			return p, strings.Join(reportes, "\n"), nil
		}
		if a.Ledger != nil {
			if err := a.Ledger.Check(a.Limits, est); err != nil {
				reportes = append(reportes, fmt.Sprintf("Paso %d [modelo] parado por presupuesto del turno/día: %v", next.Num, err))
				return p, strings.Join(reportes, "\n"), nil
			}
		}
		answer, inTok, outTok, err := boundedModelCall(turnTimeout(), func(ctx context.Context) (string, int, int, error) {
			return a.Client.ManagedAskMessagesContext(ctx, system, user, false, maxOut)
		})
		inTok, outTok = a.recordModel("cheap", est, answer, inTok, outTok)
		if err != nil || strings.TrimSpace(answer) == "" {
			reportes = append(reportes, fmt.Sprintf("Paso %d [modelo] no salió (%v); queda pendiente, sin marcar nada hecho.", next.Num, err))
			return p, strings.Join(reportes, "\n"), nil
		}
		gasto := inTok + outTok
		if gasto > resto {
			gasto = resto // el techo del plan manda en su contabilidad
		}
		p2, err := store.RecordModelStep(next.Num, answer, gasto)
		if err != nil {
			reportes = append(reportes, "Paso modelo respondido pero no registrado: "+err.Error())
			return p, strings.Join(reportes, "\n"), nil
		}
		modeloPasos++
		reportes = append(reportes, fmt.Sprintf("✅ Paso %d hecho con modelo (%d tokens del presupuesto del plan) — evidencia: %s", next.Num, gasto, recortaRunas(strings.TrimSpace(answer), 200)))
		_ = p2
	}
}

func recortaRunas(s string, max int) string {
	r := []rune(s)
	if len(r) <= max {
		return s
	}
	return string(r[:max]) + "…"
}

// ultimoTurnoHablaDelPlan (audit M4): un «sigue» pelado solo ejecuta
// el plan si el turno anterior de ESTE hilo habló del plan; si no,
// es continuar la conversación y no debe secuestrarlo un plan viejo.
func ultimoTurnoHablaDelPlan(sess *session.Session) bool {
	if sess == nil || len(sess.Turns) == 0 {
		return false
	}
	last := sess.Turns[len(sess.Turns)-1]
	texto := normLow(last.User + " " + last.Assistant)
	return strings.Contains(texto, "plan") || strings.Contains(texto, "paso ")
}

// metaAnswer sin hilo (CLI/tests): «sigue» pelado no secuestra plan.
func (a *Agent) metaAnswer(msg string) (Reply, bool) {
	return a.metaAnswerSess(msg, nil)
}

func (a *Agent) metaAnswerSess(msg string, sess *session.Session) (Reply, bool) {
	trim := strings.TrimSpace(msg)
	low := normLow(trim)
	det := func(s string) (Reply, bool) { return Reply{Text: s, Route: "tool"}, true }

	// --- versión: determinista, nunca web/modelo (M-205) ---
	switch low {
	case "/version", "/versión", "version", "versión", "que version eres", "qué versión eres", "que version tienes", "qué versión tienes", "cual es tu version", "cuál es tu versión", "what version are you", "your version":
		return det("🐶 Chase " + buildinfo.Version + ".")
	}

	// --- modo reunión local, sin bot ni nube ---
	if rep, ok := a.meetingAnswer(trim, low); ok {
		return rep, true
	}

	// --- modelo local sin fricción, igual que en terminal ---
	if rep, ok := a.localModelAnswer(trim, low); ok {
		return rep, true
	}

	if rep, ok := a.selfConfigAnswer(trim); ok {
		return rep, true
	}

	// --- cambio fácil de proveedor/modelo en lenguaje natural ---
	if rep, ok := a.proveedorAnswer(trim, low); ok {
		return rep, true
	}

	// --- probar modelos EJECUTA pruebas reales, nunca lista ---
	if rep, ok := a.probarModelosAnswer(trim); ok {
		return rep, true
	}

	// --- /model: catálogo vivo de la API y cambio de modelo ---
	if rep, ok := a.modelAnswer(trim, low); ok {
		return rep, true
	}

	// --- herramientas por clase auxiliar (imagen/voz/decisión) ---
	if rep, ok := a.auxToolAnswer(trim, low); ok {
		return rep, true
	}

	// --- /update y lenguaje natural ---
	// Lucas 2026-12-15: «simplemente si le digo /update se actualiza
	// y ya», sin «/update aplicar» (ese alias viejo sigue valiendo).
	// Corrección 2026-12-16: fuera la narración innecesaria
	// (tokens, checksum, respaldo, tag duplicado), pero el informe
	// de mejoras SE QUEDA en /update (Lucas: «informe mejoras
	// dejarlo»). Solo las preguntas («hay actualización»)
	// consultan sin aplicar y sin informe.
	if low == "busca actualizaciones" || low == "hay actualizacion" || low == "hay actualización" {
		rel, newer, err := updater.Check(context.Background())
		_ = updater.RecordCheck(a.updateStatePath(), rel.Version)
		if err != nil {
			return det("No pude buscar actualización 🐶: " + err.Error() + "\nSigues en Chase " + buildinfo.Version + ", sin cambios.")
		}
		if !newer {
			return det("Ya estás al día 🐶: Chase " + buildinfo.Version + ".")
		}
		return det("Hay versión nueva 🐶: " + rel.Tag + " (tienes " + buildinfo.Version + "). Dime «/update» y se actualiza solo.")
	}
	// Informe de mejoras también a demanda explícita.
	if low == "/update informe" || low == "informe de mejoras" || low == "que cambio" || low == "qué cambió" ||
		low == "que cambio en esta version" || low == "qué cambió en esta versión" ||
		low == "notas de la version" || low == "notas de la versión" || low == "que trae la version" || low == "qué trae la versión" {
		rel, _, err := updater.Check(context.Background())
		_ = updater.RecordCheck(a.updateStatePath(), rel.Version)
		if err != nil {
			return det("No pude buscar las notas 🐶: " + err.Error())
		}
		if informe := updater.FetchImprovements(context.Background(), rel); informe != "" {
			return det(informe)
		}
		if rel.URL != "" {
			return det("Notas de la versión: " + rel.URL)
		}
		return det("Sin notas de mejoras para " + rel.Tag + " 🐶.")
	}
	if low == "/update" || low == "/update aplicar" || low == "actualizate" || low == "actualízate" || low == "aplica la actualizacion" || low == "actualiza chase" {
		rel, newer, err := updater.Check(context.Background())
		_ = updater.RecordCheck(a.updateStatePath(), rel.Version)
		if err != nil {
			return det("No pude buscar actualización 🐶: " + err.Error() + "\nSigues en Chase " + buildinfo.Version + ", sin cambios.")
		}
		// Informe de mejoras: se queda (orden Lucas 2026-12-16).
		informe := updater.FetchImprovements(context.Background(), rel)
		if informe != "" {
			informe = "\n\n" + informe
		} else if rel.URL != "" {
			informe = "\n\nNotas de la versión: " + rel.URL
		}
		if !newer {
			return det("Ya estás al día 🐶: Chase " + buildinfo.Version + "." + informe)
		}
		if err := updater.Apply(context.Background(), rel); err != nil {
			if errors.Is(err, updater.ErrStagedUpdate) {
				return det("Actualización a " + rel.Tag + " lista ✅. Sal de Chase (escribe salir), espera unos segundos y vuelve a abrirlo: se aplica sola al salir." + informe)
			}
			return det("No se aplicó la actualización 🐶 (nada quedó a medias): " + err.Error() + informe)
		}
		return det("Actualizado a " + rel.Tag + " ✅. Reinicia Chase para usar la versión nueva." + informe)
	}

	// --- Ejecutar la meta: «sí» tras un /goal EJECUTA, no saluda ---
	// Lucas 2026-12-15: /goal buscar repositorios… y al decir «si»
	// Chase respondió el saludo genérico (la afirmación de 2 letras
	// caía en el router de ruido). Una afirmación corta con meta
	// activa es la orden de ejecutar esa meta ya planificada.
	if !a.executingGoal && isGoalExecuteTrigger(low) {
		if rep, ok := a.executeGoal(); ok {
			return rep, true
		}
		// Sin meta activa, una afirmación pelada no es un saludo:
		// se pregunta a qué, sin fingir que se hizo algo.
		if isBareAffirmation(low) {
			return det("¿Sí a qué, Lucas? 🐶 No tengo ninguna meta activa esperando. Dime qué quieres que haga, o crea una con «/goal <lo que quieres lograr>» y al decir «sí» la ejecuto de una.")
		}
	}

	// --- /goal ---
	if low == "/goal" || low == "cual es mi meta" || low == "cuál es mi meta" || low == "en que va mi meta" {
		s, err := a.goalStore().Summary()
		if err != nil {
			return det("No pude leer la meta: " + err.Error())
		}
		return det(s)
	}
	for _, pre := range []string{"/goal ", "mi meta es ", "nueva meta: ", "nueva meta ", "goal: "} {
		if strings.HasPrefix(low, pre) {
			text := strings.TrimSpace(trim[len(pre):])
			g, err := a.goalStore().Set(text)
			if err != nil {
				return det("No pude guardar la meta: " + err.Error())
			}
			return det("Meta guardada 🎯 y planificada antes de ejecutar (0 tokens):\n\n" + goal.Summarize(g) + "\n\nDime «sí» o «ejecuta la meta» y la hago ya, sin que repitas el pedido.")
		}
	}
	if low == "/goal completar" || low == "meta completada" || low == "complete la meta" {
		g, err := a.goalStore().Complete()
		if err != nil {
			return det("No pude completar la meta: " + err.Error())
		}
		return det("Meta completada ✅: " + g.Texto)
	}
	if low == "/goal pausar" || low == "pausa la meta" {
		if _, err := a.goalStore().Pause(); err != nil {
			return det("No pude pausar la meta: " + err.Error())
		}
		return det("Meta pausada ⏸. Dime «reanuda la meta» cuando quieras.")
	}
	if low == "/goal reanudar" || low == "reanuda la meta" {
		g, err := a.goalStore().Resume()
		if err != nil {
			return det("No pude reanudar la meta: " + err.Error())
		}
		return det("Meta reanudada 🎯:\n\n" + goal.Summarize(g))
	}
	if strings.HasPrefix(low, "criterio de la meta:") || strings.HasPrefix(low, "agrega criterio ") {
		text := strings.TrimSpace(trim[strings.Index(trim, ":")+1:])
		if strings.HasPrefix(low, "agrega criterio ") {
			text = strings.TrimSpace(trim[len("agrega criterio "):])
		}
		g, err := a.goalStore().AddCriterion(text)
		if err != nil {
			return det("No pude agregar el criterio: " + err.Error())
		}
		return det("Criterio agregado 🎯:\n\n" + goal.Summarize(g))
	}
	if strings.HasPrefix(low, "paso ") && strings.HasSuffix(low, " hecho") {
		nStr := strings.TrimSpace(strings.TrimSuffix(strings.TrimPrefix(low, "paso "), " hecho"))
		if n, err := strconv.Atoi(nStr); err == nil {
			g, err := a.goalStore().MarkStep(n, true)
			if err != nil {
				return det("No pude marcar el paso: " + err.Error())
			}
			return det(fmt.Sprintf("Paso %d hecho ✅:\n\n%s", n, goal.Summarize(g)))
		}
	}

	// --- Motor de planes ejecutables (internal/plan, 0 tokens) ---
	planStore := func() *plan.Store {
		if a.Plans == nil {
			a.Plans = plan.FromEnv(a.LedgerPath)
		}
		return a.Plans
	}
	for _, pre := range []string{"/plan ", "crea plan: ", "crea un plan: ", "nuevo plan: "} {
		if strings.HasPrefix(low, pre) && low != "/plan estado" {
			p, err := planStore().Create(strings.TrimSpace(trim[len(pre):]))
			if err != nil {
				return det("No pude crear el plan: " + err.Error())
			}
			return det("Plan creado 🗺 y guardado paso a paso (0 tokens):\n\n" + p.Summary() + "\n\nDime «ejecuta el plan» y corro en lote los pasos locales.")
		}
	}
	if low == "/plan" || low == "/plan estado" || low == "estado del plan" || low == "en que va el plan" {
		p, err := planStore().Active()
		if err != nil {
			return det("No hay plan activo. Dime «crea plan: <objetivo>» y lo armo antes de ejecutar.")
		}
		return det(p.Summary())
	}
	if low == "ejecuta el plan" || low == "/plan ejecutar" || low == "ejecuta los pasos locales del plan" {
		p, reporte, err := a.executePlanBatch(planStore())
		if err != nil {
			return det("No pude ejecutar el plan: " + err.Error())
		}
		return det("Ejecución en lote de pasos locales (0 tokens):\n" + reporte + "\n\n" + p.Summary())
	}
	for _, pre := range []string{"agrega paso al plan: ", "agrega al plan: "} {
		if strings.HasPrefix(low, pre) {
			p, err := planStore().AddStep(strings.TrimSpace(trim[len(pre):]), plan.RutaLocal)
			if err != nil {
				return det("No pude agregar el paso: " + err.Error())
			}
			return det("Paso agregado al plan ✅:\n\n" + p.Summary())
		}
	}
	if strings.HasPrefix(low, "paso del plan ") {
		rest := strings.TrimSpace(trim[len("paso del plan "):])
		parts := strings.SplitN(rest, ":", 2)
		if n, err := strconv.Atoi(strings.TrimSpace(strings.TrimSuffix(parts[0], " hecho"))); err == nil && len(parts) == 2 {
			p, err := planStore().MarkDone(n, parts[1])
			if err != nil {
				return det("No pude marcar el paso: " + err.Error())
			}
			return det(fmt.Sprintf("Paso %d del plan hecho ✅ con evidencia:\n\n%s", n, p.Summary()))
		}
		return det("Dime así: «paso del plan 2 hecho: <evidencia concreta>». Sin evidencia no lo marco.")
	}
	if low == "verifica el plan" || low == "/plan verificar" {
		p, err := planStore().Active()
		if err != nil {
			return det("No hay plan activo para verificar.")
		}
		if ok, faltan := p.DoneCheck(); ok {
			return det("Cierre verificado ✅: todos los pasos hechos con evidencia.\n\n" + p.Summary())
		} else {
			return det("Todavía no cierra ⛔, falta:\n- " + strings.Join(faltan, "\n- ") + "\n\n" + p.Summary())
		}
	}

	// Arquitectura planificador-ejecutor: racha, pausa, omisión, doctor.
	for _, pre := range []string{"planifica y ejecuta: ", "planifica y ejecuta ", "haz un plan para "} {
		if strings.HasPrefix(low, pre) && (pre != "haz un plan para " || strings.HasSuffix(low, " y ejecutalo") || strings.HasSuffix(low, " y ejecútalo")) {
			req := strings.TrimSpace(trim[len(pre):])
			req = strings.TrimSuffix(strings.TrimSuffix(req, " y ejecútalo"), " y ejecutalo")
			if _, err := planStore().Create(req); err != nil {
				return det("No pude crear el plan: " + err.Error())
			}
			p, reporte, err := a.executePlanBatch(planStore())
			if err != nil {
				return det("Plan creado, pero no pude ejecutar la racha local: " + err.Error())
			}
			return det("Plan creado y racha local ejecutada a 0 tokens:\n" + reporte + "\n\n" + p.Summary() + "\n" + p.DoneGateMetrics())
		}
	}
	if low == "sigue el plan" || low == "continua el plan" || low == "continúa el plan" || low == "ejecuta el siguiente paso" || low == "sigue" {
		if activo, err := planStore().Active(); err == nil && (low != "sigue" || (activo.Next() != nil && ultimoTurnoHablaDelPlan(sess))) {
			p, reporte, err := a.executePlanBatch(planStore())
			if err != nil {
				return det("No pude seguir el plan: " + err.Error())
			}
			return det("Sigo el plan a 0 tokens:\n" + reporte + "\n\n" + p.Summary())
		}
		if low != "sigue" {
			return det("No hay plan activo. Dime «crea plan: <objetivo>».")
		}
	}
	if low == "pausa el plan" || low == "cancela el plan" || low == "reanuda el plan" {
		estado := plan.PlanPausado
		if low == "cancela el plan" {
			estado = plan.PlanCancelado
		}
		if low == "reanuda el plan" {
			estado = plan.PlanActivo
		}
		p, err := planStore().SetPlanState(estado)
		if err != nil {
			return det("No pude cambiar el estado del plan: " + err.Error())
		}
		return det("Plan " + estado + " ✅:\n\n" + p.Summary())
	}
	if low == "plan doctor" || low == "/plan doctor" {
		return det(planStore().Doctor())
	}
	for _, pre := range []string{"salta paso ", "omite paso ", "salta el paso ", "omite el paso "} {
		if strings.HasPrefix(low, pre) {
			if n, err := strconv.Atoi(strings.TrimSpace(low[len(pre):])); err == nil {
				p, err := planStore().SkipStep(n, "omitido por el dueño")
				if err != nil {
					return det("No pude omitir el paso: " + err.Error())
				}
				return det(fmt.Sprintf("Paso %d omitido ⏭️, dependientes desbloqueados:\n\n%s", n, p.Summary()))
			}
		}
	}
	if strings.HasPrefix(low, "el dato es ") {
		kv := strings.TrimSpace(trim[len("el dato es "):])
		if i := strings.Index(kv, "="); i > 0 {
			p, err := planStore().SupplyMissingInput(strings.TrimSpace(kv[:i]), strings.TrimSpace(kv[i+1:]))
			if err != nil {
				return det("No pude inyectar el dato: " + err.Error())
			}
			return det("Dato recibido ✅, plan desbloqueado sin repetir lo hecho. Dime «sigue el plan»:\n\n" + p.Summary())
		}
	}

	// --- /context-transfer: handoff anti-degradación, 6 puntos, 0 tokens ---
	if low == "/context-transfer" || low == "context-transfer" || low == "transferencia de contexto" ||
		strings.HasPrefix(low, "/context-transfer ") || strings.HasPrefix(low, "context-transfer: ") {
		nota := ""
		if i := strings.Index(trim, " "); i > 0 && (strings.HasPrefix(low, "/context-transfer ") || strings.HasPrefix(low, "context-transfer: ")) {
			nota = strings.TrimSpace(strings.TrimPrefix(trim[i+1:], ":"))
		}
		in := transfer.Input{
			Personas:   []string{"Dueño (decide y aprueba)", "Chase (ejecuta local a 0 tokens; no depende de servidor, GemBridge ni Gemini)"},
			Decisiones: []string{"Herramienta local primero, modelo después: lo determinista cuesta 0 tokens", "Productor ≠ verificador: ningún paso se marca hecho sin evidencia"},
			Nota:       nota,
		}
		if g, ok, err := a.goalStore().Current(); err == nil && ok {
			in.Objetivo = g.Texto + " (meta " + string(g.Estado) + ")"
			for i, s := range g.Pasos {
				if s.Hecha {
					in.Hechas = append(in.Hechas, fmt.Sprintf("Meta paso %d: %s", i+1, s.Texto))
				} else {
					in.Pendientes = append(in.Pendientes, fmt.Sprintf("Meta paso %d: %s", i+1, s.Texto))
				}
			}
			for _, c := range g.Criterios {
				in.Decisiones = append(in.Decisiones, "Criterio de la meta: "+c)
			}
		}
		if p, err := planStore().Active(); err == nil {
			if in.Objetivo == "" {
				in.Objetivo = p.Objetivo
			}
			in.Referencias = append(in.Referencias, "plan_id: "+p.ID+" (tamaño "+p.Tamano+", estado "+p.Estado+")")
			for _, s := range p.Pasos {
				linea := fmt.Sprintf("Plan paso %d [%s/%s]: %s", s.Num, s.Ruta, s.Estado, s.Accion)
				if s.Estado == plan.PasoHecho {
					if s.Evidencia != "" {
						linea += " — evidencia: " + s.Evidencia
					}
					in.Hechas = append(in.Hechas, linea)
				} else if s.Estado != plan.PasoOmitido && s.Estado != plan.PasoObsoleto {
					in.Pendientes = append(in.Pendientes, linea)
				}
			}
			if nx := p.Next(); nx != nil {
				in.Siguiente = fmt.Sprintf("ejecuta el plan (siguiente elegible: paso %d, ruta %s: %s)", nx.Num, nx.Ruta, nx.Accion)
			} else if ok, _ := p.DoneCheck(); ok {
				in.Siguiente = "verifica el plan (todos los pasos hechos con evidencia)"
			}
		}
		if a.Cerebro != "" {
			in.Referencias = append(in.Referencias, "cerebro local: "+a.Cerebro)
		}
		in.Referencias = append(in.Referencias, "repo: https://github.com/iglm/chase", "versión Chase: "+buildinfo.Version)
		return det(transfer.Build(in).Render())
	}

	// --- Planificación previa ---
	for _, pre := range []string{"planifica: ", "planifica ", "plan: ", "antes de ejecutar planifica ", "haz un plan para "} {
		if strings.HasPrefix(low, pre) {
			req := strings.TrimSpace(trim[len(pre):])
			return det("Plan antes de ejecutar 🗺 (0 tokens; una buena planificación ahorra horas):\n\n" + planner.Build(req).Format())
		}
	}

	// --- Mejorador de prompts ---
	for _, pre := range []string{"mejora este prompt: ", "mejora el prompt: ", "mejora mi prompt: ", "traduce mi peticion: ", "traduce mi petición: ", "/prompt "} {
		if strings.HasPrefix(low, pre) {
			text := strings.TrimSpace(trim[len(pre):])
			r := promptfix.Improve(text)
			var b strings.Builder
			b.WriteString("Prompt mejorado ✍️ (0 tokens, sin inventar datos):\n\n")
			b.WriteString(r.Mejorado)
			if len(r.Cambios) > 0 {
				b.WriteString("\n\nCambios: " + strings.Join(r.Cambios, "; "))
			}
			if len(r.Preguntas) > 0 {
				b.WriteString("\n\nPara afinarlo dime: " + strings.Join(r.Preguntas, " "))
			}
			return det(b.String())
		}
	}
	return Reply{}, false
}

// isBareAffirmation: afirmaciones cortas que, con una meta activa
// esperando, significan «ejecútala ya». normLow ya quitó acentos.
func isBareAffirmation(low string) bool {
	switch strings.Trim(low, " .!¡") {
	case "si", "dale", "hazlo", "ejecutalo", "ejecuta", "adelante",
		"ok", "vale", "de una", "hagale", "yes", "go", "procede",
		"haz eso", "ejecuta eso", "listo hazlo", "si hazlo", "si dale":
		return true
	}
	return false
}

func isGoalExecuteTrigger(low string) bool {
	if isBareAffirmation(low) {
		return true
	}
	switch strings.Trim(low, " .!¡") {
	case "/goal ejecutar", "ejecuta la meta", "ejecutar la meta",
		"haz la meta", "cumple la meta", "ejecuta mi meta",
		"dale a la meta", "a ejecutar la meta":
		return true
	}
	return false
}

// fixGoalTypos corrige los typos frecuentes del dueño antes de
// ejecutar, para que la búsqueda no muera por una letra («githun»).
func fixGoalTypos(text string) string {
	repl := []struct{ from, to string }{
		{"githun", "github"}, {"githb", "github"}, {"git hub", "github"},
		{"guit hub", "github"}, {"repositorioa", "repositorios"},
	}
	out := text
	low := strings.ToLower(out)
	for _, r := range repl {
		for {
			i := strings.Index(low, r.from)
			if i < 0 {
				break
			}
			out = out[:i] + r.to + out[i+len(r.from):]
			low = strings.ToLower(out)
		}
	}
	return out
}

// executeGoal corre la meta activa de verdad: si es una búsqueda,
// busca en la web y entrega el listado citado a 0 tokens de modelo;
// si no, reentra al pipeline normal con el texto de la meta (las
// herramientas locales y el modelo resuelven como si lo acabara de
// pedir). Solo marca pasos/completa si el resultado no fue un
// fallo declarado: lo que no se hizo, no se finge hecho.
func (a *Agent) executeGoal() (Reply, bool) {
	g, ok, err := a.goalStore().Current()
	if err != nil || !ok || g.Estado == goal.StatusCompletado {
		return Reply{}, false
	}
	if g.Estado == goal.StatusPausado {
		if _, err := a.goalStore().Resume(); err != nil {
			return Reply{Text: "No pude reanudar la meta: " + err.Error(), Route: "tool"}, true
		}
	}
	text := fixGoalTypos(g.Texto)
	var rep Reply
	if query, _, isWeb := naturalWebIntent(text); isWeb {
		q := strings.TrimSpace(query)
		ql := normLow(q)
		// «busca en github repositorios de trading… y dame el
		// listado» -> consulta limpia con github como término.
		q = strings.TrimPrefix(q, "en github ")
		q = strings.TrimPrefix(q, "en GitHub ")
		for _, tail := range []string{" y dame el listado", " y dame la lista", " dame el listado", " y listalos", " y lístalos"} {
			q = strings.TrimSuffix(q, tail)
		}
		if strings.Contains(ql, "github") && !strings.Contains(normLow(q), "github") {
			q += " github"
		}
		rep = a.naturalSearchAnswer(context.Background(), strings.TrimSpace(q), false, false)
	} else {
		a.executingGoal = true
		r, err := a.answerInner(text, false, nil)
		a.executingGoal = false
		if err != nil && r.Text == "" {
			return Reply{Text: "Intenté ejecutar tu meta 🎯 «" + g.Texto + "» y falló: " + err.Error() + "\nLa meta sigue activa, sin marcar nada como hecho.", Route: "tool"}, true
		}
		rep = r
	}
	fallo := strings.Contains(rep.Text, "búsqueda falló") ||
		strings.Contains(rep.Text, "búsqueda web está apagada") ||
		strings.Contains(rep.Text, "no tengo modelo configurado")
	header := "Ejecutando tu meta 🎯: " + g.Texto + "\n\n"
	if fallo {
		return Reply{Text: header + rep.Text + "\n\nLa meta sigue activa (no marqué pasos: esto todavía no salió). Dime «sí» para reintentarla.", Route: rep.Route, Input: rep.Input, Output: rep.Output}, true
	}
	for i := range g.Pasos {
		_, _ = a.goalStore().MarkStep(i+1, true)
	}
	done, _ := a.goalStore().Complete()
	return Reply{Text: header + rep.Text + "\n\n✅ Meta ejecutada y completada (" + fmt.Sprint(len(done.Pasos)) + "/" + fmt.Sprint(len(done.Pasos)) + " pasos).", Route: rep.Route, Input: rep.Input, Output: rep.Output}, true
}

func (a *Agent) activeGoalContext() string {
	g, ok, err := a.goalStore().Current()
	if err != nil || !ok || g.Estado != goal.StatusActivo {
		return ""
	}
	return "\nMeta activa guardada por el dueño [fuente=archivo-meta confianza=alta]: " + g.Texto +
		". Si el último mensaje la confirma («sí», «ejecuta la meta»), invoca meta_chase{consulta:\"ejecuta la meta\"}; si no la confirma, no la ejecutes ni la recites."
}
