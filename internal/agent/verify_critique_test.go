package agent

import (
	"strings"
	"testing"
)

func TestVerifyWithCritiqueSimpleUntouched(t *testing.T) {
	res, visible := VerifyWithCritique("hola", "Hola, ¿en qué te ayudo?",
		VerifyEvidence{}, 0, 0, nil)
	if !res.OK || visible != "" {
		t.Fatalf("simple con ruido: %+v %q", res, visible)
	}
}

func TestVerifyWithCritiqueComplexInformeVisible(t *testing.T) {
	req := "Hazme un plan y una estrategia con presupuesto y riesgos, paso a paso"
	draft := "Hechos: hay 10 módulos. Supuesto: precio bajo. Desconocido: demanda. " +
		"Riesgo: publicar sin validar. Siguiente paso: preventa medida con alternativa clara " +
		"y recomendación de no escalar el gasto hasta tener pagos reales comprobados."
	res, visible := VerifyWithCritique(req, draft,
		VerifyEvidence{Text: "10 módulos"}, 0, 0, nil)
	if !strings.Contains(visible, "Informe de Mejoras") ||
		!strings.Contains(visible, "Autocrítica interna") {
		t.Fatalf("visible incompleto: %q", visible)
	}
	_ = res
}
