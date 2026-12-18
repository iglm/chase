package agent

import (
	"fmt"
	"os"
	"strings"

	"github.com/iglm/chase/internal/cosecha"
	"github.com/iglm/chase/internal/session"
)

// cosechaAnswer cablea la cosecha Awesome-AI-Agents en el agente:
// mapa del repo 0 tokens, plan de investigación con citas y estado
// de mecanismos, todo determinista sin modelo.
func (a *Agent) cosechaAnswer(msg string, sess *session.Session) (Reply, bool) {
	low := normLow(msg)
	switch {
	case strings.Contains(low, "mapa del repo") || strings.Contains(low, "mapa de codigo") || strings.Contains(low, "mapa de código"):
		root := os.Getenv("CHASE_REPO_ROOT")
		if root == "" {
			root = "."
		}
		syms, err := cosecha.RepoMap(root, 80)
		if err != nil {
			return Reply{Text: "No pude mapear el repo: " + err.Error(), Route: "cosecha"}, true
		}
		var b strings.Builder
		fmt.Fprintf(&b, "Mapa del repo a 0 tokens (%d símbolos, primeros 80):\n", len(syms))
		for _, s := range syms {
			fmt.Fprintf(&b, "- %s %s %s\n", s.File, s.Kind, s.Name)
		}
		return Reply{Text: b.String(), Route: "cosecha"}, true
	case strings.Contains(low, "plan de investigacion") || strings.Contains(low, "plan de investigación"):
		topic := strings.TrimSpace(msg)
		for _, p := range []string{"plan de investigación", "plan de investigacion", "Plan de investigación", "Plan de investigacion"} {
			topic = strings.TrimSpace(strings.TrimPrefix(topic, p))
		}
		topic = strings.Trim(topic, ": ")
		if topic == "" {
			topic = "tema por definir"
		}
		steps := cosecha.ResearchPlan(topic)
		var b strings.Builder
		b.WriteString("Plan de investigación antes de buscar (citas por afirmación):\n")
		for i, s := range steps {
			fmt.Fprintf(&b, "%d. %s\n", i+1, s)
		}
		return Reply{Text: b.String(), Route: "cosecha"}, true
	case strings.Contains(low, "cosecha awesome") || strings.Contains(low, "mecanismos de la cosecha") || strings.Contains(low, "estado cosecha"):
		return Reply{Text: "Cosecha cableada y probada extremo a extremo: edición exacta que falla si no coincide una vez, mapa del repo a 0 tokens (di «mapa del repo»), plan de investigación con citas (di «plan de investigación: tema»), Commander DAG con contratos y límite 1..8 workers, escrituras ChangeRequest con diff y hash, sobres A2A firmados Ed25519, detector de bucles A-B-A-B y scorecard por versión con compuerta de regresión. Todo determinista, sin red ni secretos por defecto.", Route: "cosecha"}, true
	}
	return Reply{}, false
}
