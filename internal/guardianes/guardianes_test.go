package guardianes

import (
	"strings"
	"testing"
	"time"
)

func intp(i int) *int { return &i }

func TestGateCanaryBadClaimRejected(t *testing.T) {
	// Planted bad claim: strong, no evidence -> must reject.
	if Gate(Claim{Text: "ya quedó publicado", Strong: true}).Allowed {
		t.Fatal("canary: afirmación fuerte sin evidencia fue permitida")
	}
	// Self-verified -> must reject.
	c := Claim{Text: "listo", Strong: true, Evidence: []Evidence{{
		Requirement: "r", Artifact: "a", Command: "go test", ExitCode: intp(0),
		TestSummary: "ok", Producer: "chase", VerifiedBy: "chase",
	}}}
	if Gate(c).Allowed {
		t.Fatal("autoverificación permitida")
	}
	// Complete independent evidence -> allow.
	c.Evidence[0].VerifiedBy = "verificador"
	if !Gate(c).Allowed {
		t.Fatalf("evidencia completa rechazada: %v", Gate(c).Reasons)
	}
	// Failed verification -> reject.
	c.Evidence[0].ExitCode = intp(1)
	if Gate(c).Allowed {
		t.Fatal("salida distinta de cero permitida")
	}
}

func TestLeaseRetryIdempotency(t *testing.T) {
	now := time.Date(2026, 12, 25, 13, 50, 0, 0, time.UTC)
	l := Lease{TaskID: "M-556", LastBeat: now.Add(-time.Hour)}
	if !l.Stale(now, 25*time.Minute) {
		t.Fatal("lease vencido no detectado")
	}
	if RetryDelay(1, 3) != 30*time.Second || RetryDelay(4, 3) != 0 {
		t.Fatal("backoff acotado incorrecto")
	}
	for _, attempt := range []int{20, 35, 64, 100} {
		if got := RetryDelay(attempt, 200); got != 10*time.Minute {
			t.Fatalf("RetryDelay(%d, 200)=%v, esperaba 10m sin overflow", attempt, got)
		}
	}
	if IdempotencyKey("M-556", "Publicar  v0.67") == IdempotencyKey("M-556", "publicar v0.68") {
		t.Fatal("corrección suprimida por misma clave")
	}
}

func TestGateRejectsMalformedSHA256(t *testing.T) {
	c := Claim{Text: "binario listo", Strong: true, Evidence: []Evidence{{
		Requirement: "r", Artifact: "chase.tar.gz", SHA256: "no-es-sha256",
		Command: "sha256sum", ExitCode: intp(0), TestSummary: "ok",
		Producer: "chase", VerifiedBy: "verificador",
	}}}
	if Gate(c).Allowed {
		t.Fatal("SHA256 mal formado fue permitido")
	}
	c.Evidence[0].SHA256 = strings.Repeat("a", 64)
	if !Gate(c).Allowed {
		t.Fatalf("SHA256 válido rechazado: %v", Gate(c).Reasons)
	}
}

func TestJudgeAndQA(t *testing.T) {
	d := Judge([]string{"compilar", "publicar"}, []LogEntry{{Step: "compilar", ExitCode: 0}})
	if len(d) != 1 || !strings.Contains(d[0], "publicar") {
		t.Fatalf("juez no detectó discrepancia: %v", d)
	}
	_, deliver, _ := QAContinue([]QARound{{Round: 1, Checks: []string{"a"}, Regressions: []string{"a"}}}, 3)
	if deliver {
		t.Fatal("regresión permitió entregar")
	}
	_, deliver, _ = QAContinue([]QARound{{Round: 1, Checks: []string{"a"}}}, 3)
	if !deliver {
		t.Fatal("QA limpia no permitió entregar")
	}
}

func TestGuardToolNeverAutoApproves(t *testing.T) {
	if GuardTool(ToolCall{Verb: "publicar", Target: "release", UndoPlan: "rollback"}).Allowed {
		t.Fatal("publicar sin palabra del dueño permitido")
	}
	if GuardTool(ToolCall{Verb: "borrar", Target: "viejos", ApprovedByOwner: true}).Allowed {
		t.Fatal("borrar sin rollback permitido")
	}
	if !GuardTool(ToolCall{Verb: "leer", Target: "archivo"}).Allowed {
		t.Fatal("lectura bloqueada")
	}
}

func TestUsageAndLearning(t *testing.T) {
	now := time.Date(2026, 12, 25, 13, 50, 0, 0, time.UTC)
	level, rem, _, stale := UsageAlert(Usage{Used: 96, Limit: 100, ResetsAt: now.Add(time.Hour), CheckedAt: now.Add(-2 * time.Hour)}, now)
	if level != "critico" || rem != 4 || !stale {
		t.Fatalf("cuota: %s %v stale=%v", level, rem, stale)
	}
	if CanPersistSkill(Gap{Unknown: "x", Facts: []string{"f"}, CheapTest: "probar"}).Allowed {
		t.Fatal("persistir sin confirmación permitido")
	}
	if !strings.Contains(Render(), "nunca autoaprobación") {
		t.Fatal("render sin freno de autoaprobación")
	}
}
