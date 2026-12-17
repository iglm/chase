package agent

import (
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/iglm/chase/internal/graph"
)

var fechaRe = regexp.MustCompile(`\d{4}-\d{2}-\d{2}`)

// graphAnswer: "grafo", "grafo de café", "vecinos de café",
// "hechos de <tema>", "historia de <tema>",
// "qué era verdad el 2026-01-15 sobre <tema>" — graph
// engineering and temporal facts at 0 tokens.
func (a *Agent) graphAnswer(msg string) (Reply, bool) {
	low := strings.ToLower(strings.TrimSpace(msg))
	if strings.HasPrefix(low, "hechos de ") || strings.HasPrefix(low, "historia de ") ||
		strings.HasPrefix(low, "qué era verdad") || strings.HasPrefix(low, "que era verdad") ||
		low == "hechos temporales" {
		return a.temporalFactsAnswer(msg, low)
	}
	topic := ""
	switch {
	case low == "grafo" || low == "/grafo" || low == "graph" || low == "interconexiones":
	case strings.HasPrefix(low, "grafo de "):
		topic = strings.TrimSpace(msg[len("grafo de "):])
	case strings.HasPrefix(low, "vecinos de "):
		topic = strings.TrimSpace(msg[len("vecinos de "):])
	default:
		return Reply{}, false
	}
	g, err := graph.Build(a.Cerebro)
	if err != nil {
		return Reply{Text: "No pude construir el grafo: " + err.Error(), Route: "graph"}, true
	}
	var b strings.Builder
	fmt.Fprintf(&b, "🕸 Grafo de interconexiones (local, 0 tokens): %d notas, %d etiquetas, %d enlaces faltantes, %d conexiones, %d huérfanas, %d componentes.",
		g.Stats.Notes, g.Stats.Tags, g.Stats.Missing, g.Stats.Edges, g.Stats.Orphans, g.Stats.Components)
	if len(g.Stats.Hubs) > 0 {
		fmt.Fprintf(&b, "\nCentros: %s.", strings.Join(g.Stats.Hubs, ", "))
	}
	if topic != "" {
		ids := g.Find(topic)
		if len(ids) == 0 {
			fmt.Fprintf(&b, "\nNo encontré un nodo «%s» en el grafo.", topic)
		} else {
			labels := map[string]string{}
			for _, n := range g.Nodes {
				labels[n.ID] = n.Label
			}
			for _, id := range ids[:min(3, len(ids))] {
				var names []string
				for _, nb := range g.Neighbors(id, 1) {
					names = append(names, labels[nb])
				}
				fmt.Fprintf(&b, "\n• %s → vecinos: %s", labels[id], strings.Join(names, ", "))
			}
		}
	} else {
		b.WriteString("\nEn desktop y Android está la sección visual 🕸 Grafo; aquí dime «grafo de <tema>», «vecinos de <tema>», «hechos de <tema>» o «qué era verdad el 2026-01-15 sobre <tema>».")
	}
	return Reply{Text: b.String(), Route: "graph"}, true
}

func (a *Agent) temporalFactsAnswer(msg, low string) (Reply, bool) {
	facts, err := graph.BuildFacts(a.Cerebro)
	if err != nil {
		return Reply{Text: "No pude leer los hechos temporales: " + err.Error(), Route: "graph"}, true
	}
	topic := ""
	history := strings.HasPrefix(low, "historia de ")
	at := time.Now().UTC()
	switch {
	case strings.HasPrefix(low, "hechos de "):
		topic = strings.TrimSpace(msg[len("hechos de "):])
	case history:
		topic = strings.TrimSpace(msg[len("historia de "):])
	case strings.Contains(low, "era verdad"):
		if d := fechaRe.FindString(msg); d != "" {
			if t, e := time.Parse("2006-01-02", d); e == nil {
				at = t
			}
		}
		if i := strings.LastIndex(low, " sobre "); i >= 0 {
			topic = strings.TrimSpace(msg[i+len(" sobre "):])
		}
	}
	var found []graph.Fact
	if history {
		found = graph.FactHistory(facts, topic)
	} else {
		found = graph.FactsAt(facts, at, topic)
	}
	if len(found) == 0 {
		return Reply{Text: "No hay hechos temporales declarados para eso en tu cerebro. Declara uno así en una nota: hecho: Finca X | estado | renovada | desde 2026-01-15", Route: "graph"}, true
	}
	var b strings.Builder
	if history {
		fmt.Fprintf(&b, "🕰 Historia temporal (local, 0 tokens), lo superado no se borra:")
	} else {
		fmt.Fprintf(&b, "🕰 Hechos vigentes el %s (local, 0 tokens):", at.Format("2006-01-02"))
	}
	for _, f := range found[:min(20, len(found))] {
		window := ""
		if !f.ValidFrom.IsZero() {
			window = " desde " + f.ValidFrom.Format("2006-01-02")
		}
		if !f.ValidTo.IsZero() {
			window += " hasta " + f.ValidTo.Format("2006-01-02")
		}
		state := ""
		if f.Invalid {
			state = " [superado]"
		}
		fmt.Fprintf(&b, "\n• %s — %s → %s%s%s (fuente: %s)", f.Subject, f.Relation, f.Object, window, state, f.Source)
	}
	return Reply{Text: b.String(), Route: "graph"}, true
}
