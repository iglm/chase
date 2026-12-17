package agent

import (
	"fmt"
	"strings"

	"github.com/iglm/chase/internal/graph"
)

// graphAnswer: "grafo", "grafo de café", "vecinos de café" —
// graph engineering at 0 tokens over the cerebro links.
func (a *Agent) graphAnswer(msg string) (Reply, bool) {
	low := strings.ToLower(strings.TrimSpace(msg))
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
		b.WriteString("\nEn desktop y Android está la sección visual 🕸 Grafo; aquí dime «grafo de <tema>» o «vecinos de <tema>».")
	}
	return Reply{Text: b.String(), Route: "graph"}, true
}
