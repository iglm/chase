package agent

import (
	"strings"

	"github.com/iglm/chase/internal/automejora"
	"github.com/iglm/chase/internal/session"
)

func (a *Agent) automejoraAnswer(msg string, sess *session.Session) (Reply, bool) {
	low := normLow(msg)
	if strings.Contains(low, "auto-mejora") || strings.Contains(low, "automejora") || strings.Contains(low, "hermes auto") || strings.Contains(low, "auto-mejora hermes") {
		_ = automejora.ShouldLearn(automejora.Signal{UserCorrected: true})
		return Reply{Text: "Auto-mejora tipo Hermes cableada con frenos: registro redactado sin secretos, umbrales en reglas a 0 tokens (>5 herramientas, recuperación, corrección tuya o técnica no trivial), skill Markdown propuesta con caso originario y prueba, puerta de regresión con cuarentena declarada si no pasa, despliegue progresivo nombre+resumen y cuerpo bajo demanda, curador semanal (obsoleta 14 días, archivada 30), memoria acotada y rollback por hash. Nunca me reescribo en silencio, nunca aflojo seguridad ni toco secretos, y un defecto de código va con suite verde y tu aprobación.", Route: "automejora"}, true
	}
	return Reply{}, false
}
