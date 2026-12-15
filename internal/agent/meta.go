package agent

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/iglm/chase/internal/buildinfo"
	"github.com/iglm/chase/internal/goal"
	"github.com/iglm/chase/internal/planner"
	"github.com/iglm/chase/internal/promptfix"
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
			return "update: hay " + rel.Tag + " pero no se aplicó: " + err.Error()
		}
		return "update: actualizado a " + rel.Tag + " (respaldo .prev guardado; reinicia el servicio para usarla)"
	}
	return "update: hay una versión nueva " + rel.Tag + " (tienes " + buildinfo.Version + "); dime /update aplicar"
}

func (a *Agent) metaAnswer(msg string) (Reply, bool) {
	trim := strings.TrimSpace(msg)
	low := normLow(trim)
	det := func(s string) (Reply, bool) { return Reply{Text: s, Route: "tool"}, true }

	// --- /update y lenguaje natural ---
	if low == "/update" || low == "busca actualizaciones" || low == "hay actualizacion" || low == "hay actualización" {
		rel, newer, err := updater.Check(context.Background())
		_ = updater.RecordCheck(a.updateStatePath(), rel.Version)
		if err != nil {
			return det("No pude buscar actualización 🐶: " + err.Error() + "\nSigues en Chase " + buildinfo.Version + ", sin cambios.")
		}
		if !newer {
			return det("Ya estás al día 🐶: Chase " + buildinfo.Version + " es la última versión publicada (" + rel.Tag + "). Búsqueda periódica cada " + updateInterval().String() + ", 0 tokens.")
		}
		return det("Hay versión nueva 🐶: " + rel.Tag + " (tienes " + buildinfo.Version + ").\n" + rel.URL + "\nDime «/update aplicar» y la instalo con checksum verificado y respaldo .prev, 0 tokens.")
	}
	if low == "/update aplicar" || low == "actualizate" || low == "actualízate" || low == "aplica la actualizacion" {
		rel, newer, err := updater.Check(context.Background())
		_ = updater.RecordCheck(a.updateStatePath(), rel.Version)
		if err != nil {
			return det("No pude buscar actualización 🐶: " + err.Error())
		}
		if !newer {
			return det("Ya estás al día 🐶: Chase " + buildinfo.Version + " (" + rel.Tag + "). Nada que aplicar.")
		}
		if err := updater.Apply(context.Background(), rel); err != nil {
			return det("No se aplicó la actualización 🐶 (nada quedó a medias): " + err.Error())
		}
		return det("Actualizado a " + rel.Tag + " ✅ con SHA-256 verificado y respaldo .prev. Reinicia Chase (o el servicio) para usar la versión nueva. 0 tokens.")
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
