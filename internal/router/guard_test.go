package router

import "testing"

func TestGuardNoHijackConversation(t *testing.T) {
	for _, msg := range []string{"qué opinas de hacer un plan para mejorar mi rutina", "no tengo un plan para hoy", "mi meta es descansar"} {
		dec := EvaluateIntentCandidates(msg, []IntentCandidate{{ToolName: "plan", Confidence: 90}})
		if dec.Action != "fallback" {
			t.Fatalf("%q: %s", msg, dec.Action)
		}
	}
}
func TestGuardClarifyTieAndExecute(t *testing.T) {
	dec := EvaluateIntentCandidates("planifica: estudiar go 2 horas", []IntentCandidate{
		{ToolName: "bloques", Confidence: 78, ClarifyHint: "horarios"},
		{ToolName: "estudio", Confidence: 72, ClarifyHint: "pomodoro"}})
	if dec.Action != "clarify" || dec.PromptHint == "" {
		t.Fatalf("%+v", dec)
	}
	dec = EvaluateIntentCandidates("cuota: monto=100", []IntentCandidate{{ToolName: "cuota", Confidence: 95}})
	if dec.Action != "execute" {
		t.Fatalf("%+v", dec)
	}
	dec = EvaluateIntentCandidates("algo", []IntentCandidate{{ToolName: "x", Confidence: 20}})
	if dec.Action != "fallback" {
		t.Fatalf("%+v", dec)
	}
}
