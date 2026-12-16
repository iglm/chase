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

	"github.com/iglm/chase/internal/buildinfo"
	"github.com/iglm/chase/internal/goal"
	"github.com/iglm/chase/internal/plan"
	"github.com/iglm/chase/internal/planner"
	"github.com/iglm/chase/internal/promptfix"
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
		informe := updater.FetchImprovements(ctx, rel)
		if informe != "" {
			informe = "\n" + informe
		}
		if err := updater.Apply(ctx, rel); err != nil {
			if errors.Is(err, updater.ErrStagedUpdate) {
				return "update: " + rel.Tag + " quedó preparada y se aplica sola al salir de Chase; vuelve a abrirlo para usarla" + informe
			}
			return "update: hay " + rel.Tag + " pero no se aplicó: " + err.Error()
		}
		return "update: actualizado a " + rel.Tag + " (respaldo .prev guardado; reinicia el servicio para usarla)" + informe
	}
	return "update: hay una versión nueva " + rel.Tag + " (tienes " + buildinfo.Version + "); dime /update y se actualiza solo, con informe de mejoras"
}

func (a *Agent) metaAnswer(msg string) (Reply, bool) {
	trim := strings.TrimSpace(msg)
	low := normLow(trim)
	det := func(s string) (Reply, bool) { return Reply{Text: s, Route: "tool"}, true }

	// --- versión: determinista, nunca web/modelo (M-205) ---
	switch low {
	case "/version", "/versión", "version", "versión", "que version eres", "qué versión eres", "que version tienes", "qué versión tienes", "cual es tu version", "cuál es tu versión", "what version are you", "your version":
		return det("🐶 Chase " + buildinfo.Version + " (0 tokens).")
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
	// y ya», sin «/update aplicar» (ese alias viejo sigue valiendo),
	// y al actualizar Chase muestra un informe pequeño de mejoras.
	// Solo las preguntas («hay actualización») consultan sin aplicar.
	if low == "busca actualizaciones" || low == "hay actualizacion" || low == "hay actualización" {
		rel, newer, err := updater.Check(context.Background())
		_ = updater.RecordCheck(a.updateStatePath(), rel.Version)
		if err != nil {
			return det("No pude buscar actualización 🐶: " + err.Error() + "\nSigues en Chase " + buildinfo.Version + ", sin cambios.")
		}
		if !newer {
			return det("Ya estás al día 🐶: Chase " + buildinfo.Version + " es la última versión publicada (" + rel.Tag + "). Búsqueda periódica cada " + updateInterval().String() + ", 0 tokens.")
		}
		return det("Hay versión nueva 🐶: " + rel.Tag + " (tienes " + buildinfo.Version + ").\n" + rel.URL + "\nDime «/update» y se actualiza solo, con checksum verificado, respaldo .prev e informe de mejoras, 0 tokens.")
	}
	if low == "/update" || low == "/update aplicar" || low == "actualizate" || low == "actualízate" || low == "aplica la actualizacion" || low == "actualiza chase" {
		rel, newer, err := updater.Check(context.Background())
		_ = updater.RecordCheck(a.updateStatePath(), rel.Version)
		if err != nil {
			return det("No pude buscar actualización 🐶: " + err.Error() + "\nSigues en Chase " + buildinfo.Version + ", sin cambios.")
		}
		// Informe de mejoras: de las notas de la release, o del
		// documento de versión si la API dio 403. Nunca bloquea.
		informe := updater.FetchImprovements(context.Background(), rel)
		if informe != "" {
			informe = "\n\n" + informe
		} else if rel.URL != "" {
			informe = "\n\nNotas de la versión: " + rel.URL
		}
		if !newer {
			return det("Ya estás al día 🐶: Chase " + buildinfo.Version + " (" + rel.Tag + "). Nada que actualizar." + informe)
		}
		if err := updater.Apply(context.Background(), rel); err != nil {
			if errors.Is(err, updater.ErrStagedUpdate) {
				return det("Actualización a " + rel.Tag + " preparada ✅ con SHA-256 verificado 🐶. Windows no deja reemplazar chase.exe mientras está abierto, así que sal de Chase (escribe salir), espera unos segundos y vuelve a abrirlo: la versión nueva se aplica sola al salir. 0 tokens." + informe)
			}
			return det("No se aplicó la actualización 🐶 (nada quedó a medias): " + err.Error() + informe)
		}
		return det("Actualizado a " + rel.Tag + " ✅ con SHA-256 verificado y respaldo .prev. Reinicia Chase (o el servicio) para usar la versión nueva. 0 tokens." + informe)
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
			return det("Meta guardada 🎯 y planificada antes de ejecutar (0 tokens):\n\n" + goal.Summarize(g))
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
		p, reporte, err := planStore().ExecuteLocalBatch(func(st plan.Step) (string, bool) {
			return tools.TryIn(st.Accion, a.Cerebro)
		})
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
			p, reporte, err := planStore().ExecuteLocalBatch(func(st plan.Step) (string, bool) { return tools.TryIn(st.Accion, a.Cerebro) })
			if err != nil {
				return det("Plan creado, pero no pude ejecutar la racha local: " + err.Error())
			}
			return det("Plan creado y racha local ejecutada a 0 tokens:\n" + reporte + "\n\n" + p.Summary() + "\n" + p.DoneGateMetrics())
		}
	}
	if low == "sigue el plan" || low == "continua el plan" || low == "continúa el plan" || low == "ejecuta el siguiente paso" || low == "sigue" {
		if activo, err := planStore().Active(); err == nil && (low != "sigue" || activo.Next() != nil) {
			p, reporte, err := planStore().ExecuteLocalBatch(func(st plan.Step) (string, bool) { return tools.TryIn(st.Accion, a.Cerebro) })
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
