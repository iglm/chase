package agent

import (
	"strings"
	"testing"

	"github.com/iglm/chase/internal/agenteng"
)

// Before/after, measured: the old naive behavior sent capability
// and schedule questions to web search (Lucas's capture). The new
// router must fire web only where it belongs.
func TestIntentEvalBeforeAfter(t *testing.T) {
	cases := []agenteng.EvalCase{
		{Phrase: "consulta pueedes hacer cronjobs", Expect: string(IntentCapability)},
		{Phrase: "puedes hacer recordatorios", Expect: string(IntentCapability)},
		{Phrase: "cada día a las 7 dime el clima", Expect: string(IntentSchedule)},
		{Phrase: "diagnostica mi celular", Expect: string(IntentDeviceAction)},
		{Phrase: "mi celular está lento", Expect: string(IntentDeviceAction)},
		{Phrase: "eso mismo, síguele", Expect: string(IntentThread)},
		{Phrase: "cuanto es 14 por 80", Expect: string(IntentLocalTool)},
		{Phrase: "qué opinas del clima de mañana en la finca", Expect: string(IntentConversation)},
		{Phrase: "busca en internet el precio del café hoy", Expect: string(IntentWeb)},
		{Phrase: "precio del dólar hoy", Expect: string(IntentWeb)},
		{Phrase: "noticias de hoy en Colombia", Expect: string(IntentWeb)},
		{Phrase: "hola, cómo vas", Expect: string(IntentConversation)},
	}
	after := agenteng.Evaluate(cases, func(s string) string { return string(ClassifyIntent(s)) }, string(IntentWeb))
	// Naive before: anything question-like or with "consulta/hoy"
	// went to web, which is exactly the defect Lucas captured.
	before := agenteng.Evaluate(cases, func(s string) string {
		n := strings.ToLower(s)
		if strings.Contains(n, "consulta") || strings.Contains(n, "hoy") || strings.Contains(n, "puedes") || strings.Contains(n, "pueedes") {
			return string(IntentWeb)
		}
		return string(IntentConversation)
	}, string(IntentWeb))
	t.Logf("antes: aciertos %d/%d web=%d | después: aciertos %d/%d web=%d tokens~%d ms=%d",
		before.Correct, before.Total, before.WebFired, after.Correct, after.Total, after.WebFired, after.TokensEst, after.DurationMS)
	if after.Accuracy < 0.9 {
		t.Fatalf("precisión después %.2f, fallos: %v", after.Accuracy, after.Misses)
	}
	if after.WebFired != 3 {
		t.Fatalf("web debió dispararse solo 3 veces, fueron %d", after.WebFired)
	}
	if before.WebFired <= after.WebFired {
		t.Fatal("la línea base ingenua debió disparar más web que el enrutador nuevo")
	}
}
