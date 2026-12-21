package agent

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/iglm/chase/internal/automejora"
	"github.com/iglm/chase/internal/session"
	"github.com/iglm/chase/internal/skillcatalog"
)

// automejoraAnswer: automejora real (registro persistente con cadena
// de hashes) y catálogo seleccionable de skills, en sintaxis cerrada
// a 0 tokens antes del modelo, sin secuestrar conversación abierta.
func (a *Agent) automejoraAnswer(msg string, sess *session.Session) (Reply, bool) {
	if rep, ok := a.arnesAnswer(msg, sess); ok {
		return rep, true
	}
	low := normLow(msg)
	trim := strings.TrimSpace(low)

	if trim == "/skills" || trim == "que skills tienes" || trim == "qué skills tienes" ||
		trim == "lista de skills" || strings.HasPrefix(trim, "busca una skill para ") ||
		strings.HasPrefix(trim, "/skills buscar ") || strings.HasPrefix(trim, "skills buscar ") {
		query := ""
		for _, p := range []string{"busca una skill para ", "/skills buscar ", "skills buscar "} {
			if strings.HasPrefix(trim, p) {
				query = strings.TrimSpace(strings.TrimPrefix(trim, p))
			}
		}
		idx, err := skillcatalog.Load()
		if err != nil {
			return Reply{Text: "El catálogo de skills no cargó: " + err.Error(), Route: "skills"}, true
		}
		hits := idx.Skills
		if query != "" {
			hits = skillcatalog.Search(idx, query)
		}
		if len(hits) == 0 {
			return Reply{Text: fmt.Sprintf("Ninguna de mis %d skills encaja con «%s». Dime el oficio o la tarea y te propongo crearla con automejora, con tu aprobación.", len(idx.Skills), query), Route: "skills"}, true
		}
		var b strings.Builder
		fmt.Fprintf(&b, "Skills (%d de %d, catálogo seleccionable: solo se carga la que uses):\n", len(hits), len(idx.Skills))
		for i, s := range hits {
			fmt.Fprintf(&b, "%d) %s [%s] — %s\n", i+1, s.Name, s.Category, s.Description)
		}
		b.WriteString("Pídeme la tarea en palabras ordinarias y la skill que encaje se activa sola; el núcleo local funciona sin ninguna cuenta de nube.")
		return Reply{Text: b.String(), Route: "skills"}, true
	}

	if strings.Contains(low, "auto-mejora") || strings.Contains(low, "automejora") ||
		strings.Contains(low, "que has aprendido") || strings.Contains(low, "qué has aprendido") ||
		strings.Contains(low, "que hay en cuarentena") || strings.Contains(low, "qué hay en cuarentena") {
		_ = automejora.ShouldLearn(automejora.Signal{UserCorrected: true})
		parte := "sin registro todavía"
		if a.Cerebro != "" {
			if reg, err := automejora.Open(filepath.Join(a.Cerebro, "automejora")); err == nil {
				if s, err := reg.Summary(); err == nil {
					parte = s
				}
			}
		}
		return Reply{Text: "Auto-mejora tipo Hermes con frenos y registro real: " + parte + ". Registro append-only redactado sin secretos con cadena de hashes, propuesta con caso originario y prueba, puerta de regresión con cuarentena si no pasa, aprobación solo con tu palabra, aplicación reversible con respaldo y rollback por hash, curaduría 14/30 días. Nunca me reescribo en silencio ni aflojo seguridad.", Route: "automejora"}, true
	}
	return Reply{}, false
}
