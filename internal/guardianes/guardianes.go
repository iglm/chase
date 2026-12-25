// Package guardianes is Chase's own deterministic (0-token, no network,
// no credentials) guard layer against the four classic agent failures:
// silent stalls, false delivery claims, quality regressions and runaway
// permission/quota use. It never auto-approves anything: sensitive verbs
// always require the owner's explicit word, and a claim without evidence
// can never be marked complete.
package guardianes

import (
	"fmt"
	"sort"
	"strings"
	"time"
)

// ---------- 1. Keepalive: lease, checkpoint, bounded retry ----------

// Lease is a heartbeat record for a long task.
type Lease struct {
	TaskID     string
	StartedAt  time.Time
	LastBeat   time.Time
	Checkpoint string // last verified step, resumable
	Attempt    int
}

// Stale reports whether the lease missed its heartbeat window.
// Unknown is a formal state: stale does not mean failed nor succeeded.
func (l Lease) Stale(now time.Time, window time.Duration) bool {
	if window <= 0 {
		window = 25 * time.Minute
	}
	return now.Sub(l.LastBeat) > window
}

// RetryDelay is bounded exponential backoff; attempt starts at 1.
// It returns 0 when retries are exhausted, so callers must stop and
// report instead of looping forever.
func RetryDelay(attempt, maxAttempts int) time.Duration {
	if attempt < 1 || maxAttempts < 1 || attempt > maxAttempts {
		return 0
	}
	const maxDelay = 10 * time.Minute
	d := 30 * time.Second
	for i := 1; i < attempt; i++ {
		if d >= maxDelay/2 {
			return maxDelay
		}
		d *= 2
	}
	if d > maxDelay {
		return maxDelay
	}
	return d
}

// IdempotencyKey binds an intention to a stable key created BEFORE the
// first attempt, so a retry after a timeout cannot duplicate effects.
// A corrected intention is a different key, never suppressed.
func IdempotencyKey(taskID, intention string) string {
	return strings.TrimSpace(taskID) + ":" + strings.Join(strings.Fields(strings.ToLower(intention)), "-")
}

// ---------- 2. Evidence gate: no bluff ----------

// Evidence is what a delivery claim must carry.
type Evidence struct {
	Requirement string // original requirement it maps to
	Artifact    string // path or URL verified at destination
	SHA256      string // optional for URLs; if set, must be 64 hex chars
	Command     string // verification command actually run
	ExitCode    *int   // nil = not run
	TestSummary string // e.g. "go test ./... ok"
	VerifiedBy  string // must differ from Producer for strong claims
	Producer    string
}

// Claim is a statement the agent wants to make.
type Claim struct {
	Text     string
	Strong   bool // "done", "published", "fixed", "improved"
	Evidence []Evidence
}

// GateResult is the verdict; Reasons lists every missing piece.
type GateResult struct {
	Allowed bool
	Reasons []string
}

func isHexSHA256(s string) bool {
	if len(s) != 64 {
		return false
	}
	for i := 0; i < len(s); i++ {
		c := s[i]
		if !((c >= '0' && c <= '9') || (c >= 'a' && c <= 'f') || (c >= 'A' && c <= 'F')) {
			return false
		}
	}
	return true
}

// Gate rejects strong claims without complete, independently verified
// evidence. A planted bad claim must fail here (canary-tested).
func Gate(c Claim) GateResult {
	var r []string
	if strings.TrimSpace(c.Text) == "" {
		r = append(r, "afirmación vacía")
	}
	if c.Strong && len(c.Evidence) == 0 {
		r = append(r, "afirmación fuerte sin evidencia")
	}
	for i, e := range c.Evidence {
		p := fmt.Sprintf("evidencia %d: ", i+1)
		if strings.TrimSpace(e.Requirement) == "" {
			r = append(r, p+"sin requisito original")
		}
		if strings.TrimSpace(e.Artifact) == "" {
			r = append(r, p+"sin artefacto verificado en destino")
		}
		if sha := strings.TrimSpace(e.SHA256); sha != "" && !isHexSHA256(sha) {
			r = append(r, p+"SHA256 inválido (se esperan 64 caracteres hexadecimales)")
		}
		if strings.TrimSpace(e.Command) == "" || e.ExitCode == nil {
			r = append(r, p+"sin comando de verificación con código de salida")
		} else if *e.ExitCode != 0 {
			r = append(r, p+"verificación con salida distinta de cero")
		}
		if strings.TrimSpace(e.TestSummary) == "" {
			r = append(r, p+"sin resultado de pruebas")
		}
		if c.Strong && (e.VerifiedBy == "" || e.VerifiedBy == e.Producer) {
			r = append(r, p+"verificador no independiente del productor")
		}
	}
	return GateResult{Allowed: len(r) == 0, Reasons: r}
}

// ---------- 3. Independent judge: claim vs log ----------

// LogEntry is one real execution record.
type LogEntry struct {
	Step     string
	ExitCode int
	Artifact string
}

// Judge compares claimed steps against the execution log and returns
// discrepancies. It trusts the log, never the claim.
func Judge(claimed []string, log []LogEntry) []string {
	done := map[string]bool{}
	for _, e := range log {
		if e.ExitCode == 0 {
			done[strings.ToLower(strings.TrimSpace(e.Step))] = true
		}
	}
	var out []string
	for _, s := range claimed {
		if !done[strings.ToLower(strings.TrimSpace(s))] {
			out = append(out, "sin registro exitoso en log: "+s)
		}
	}
	sort.Strings(out)
	return out
}

// ---------- 4. QA loop + regression ----------

// QARound is one quality iteration.
type QARound struct {
	Round       int
	Checks      []string // acceptance checks re-run this round
	Failed      []string
	Regressions []string // previously passing checks now failing
}

// QAContinue decides whether another round is warranted and whether
// delivery is allowed. Regressions always block delivery.
func QAContinue(rounds []QARound, maxRounds int) (continueLoop, canDeliver bool, reason string) {
	if len(rounds) == 0 {
		return true, false, "sin rondas de QA todavía"
	}
	last := rounds[len(rounds)-1]
	if len(last.Regressions) > 0 {
		return len(rounds) < maxRounds, false, "regresión detectada: " + strings.Join(last.Regressions, ", ")
	}
	if len(last.Failed) > 0 {
		if len(rounds) >= maxRounds {
			return false, false, "fallos persistentes tras agotar rondas: escalar, no entregar"
		}
		return true, false, "fallos por corregir: " + strings.Join(last.Failed, ", ")
	}
	if len(last.Checks) == 0 {
		return true, false, "ronda sin chequeos de aceptación no cuenta"
	}
	return false, true, "aceptación completa sin regresiones"
}

// ---------- 5. Tool guard: permissions with verb + undo ----------

// Sensitive verbs always need the owner's explicit word per piece.
// There is deliberately NO auto-approval rule in this package.
var SensitiveVerbs = map[string]bool{
	"pagar": true, "firmar": true, "publicar": true, "enviar": true,
	"borrar": true, "crear-cuenta": true, "usar-clave": true, "desplegar": true,
}

// ToolCall is a proposed action.
type ToolCall struct {
	Verb            string
	Target          string
	ApprovedByOwner bool
	UndoPlan        string // how to revert; required for destructive verbs
}

// GuardTool allows, or blocks with the exact reason.
func GuardTool(c ToolCall) GateResult {
	var r []string
	v := strings.ToLower(strings.TrimSpace(c.Verb))
	if SensitiveVerbs[v] && !c.ApprovedByOwner {
		r = append(r, "verbo sensible '"+v+"' sin palabra expresa del dueño por pieza")
	}
	if (v == "borrar" || v == "desplegar" || v == "publicar") && strings.TrimSpace(c.UndoPlan) == "" {
		r = append(r, "sin plan de reversión/rollback")
	}
	if strings.TrimSpace(c.Target) == "" {
		r = append(r, "sin destino concreto")
	}
	return GateResult{Allowed: len(r) == 0, Reasons: r}
}

// ---------- 6. Usage / quota ----------

// Usage is a quota snapshot with honest freshness.
type Usage struct {
	Provider  string
	Used      float64
	Limit     float64
	ResetsAt  time.Time
	CheckedAt time.Time
}

// UsageAlert returns "", "aviso" or "critico" plus remaining and
// time to reset. Stale snapshots are declared, never presented fresh.
func UsageAlert(u Usage, now time.Time) (level string, remaining float64, toReset time.Duration, stale bool) {
	remaining = u.Limit - u.Used
	if remaining < 0 {
		remaining = 0
	}
	toReset = u.ResetsAt.Sub(now)
	stale = now.Sub(u.CheckedAt) > time.Hour
	if u.Limit <= 0 {
		return "sin-limite-declarado", remaining, toReset, stale
	}
	pct := remaining / u.Limit
	switch {
	case pct <= 0.05:
		level = "critico"
	case pct <= 0.20:
		level = "aviso"
	default:
		level = ""
	}
	return level, remaining, toReset, stale
}

// ---------- 7. Active learning + critical thinking ----------

// Gap is a recorded unknown with a cheap test, never a guess dressed
// as fact. Persistent skills require owner confirmation before saving.
type Gap struct {
	Unknown        string
	Facts          []string
	Assumptions    []string
	CheapTest      string // <= 7 days, reversible
	OwnerConfirmed bool
}

// CanPersistSkill: learning may be proposed freely, persisted only
// with owner confirmation and a cheap test defined.
func CanPersistSkill(g Gap) GateResult {
	var r []string
	if strings.TrimSpace(g.Unknown) == "" {
		r = append(r, "desconocido no nombrado")
	}
	if len(g.Facts) == 0 {
		r = append(r, "sin hechos separados de supuestos")
	}
	if strings.TrimSpace(g.CheapTest) == "" {
		r = append(r, "sin prueba barata")
	}
	if !g.OwnerConfirmed {
		r = append(r, "sin confirmación del dueño para persistir")
	}
	return GateResult{Allowed: len(r) == 0, Reasons: r}
}

// Render is the /guardianes command text: the whole contract in
// Spanish, deterministic, 0 tokens.
func Render() string {
	return strings.Join([]string{
		"Guardianes de Chase (determinista, 0 tokens, sin red):",
		"1. Latido: tarea larga con lease y checkpoint; vencido = estado desconocido, no éxito ni fracaso; reintento acotado con clave de idempotencia previa.",
		"2. Evidencia: afirmación fuerte (listo/publicado/arreglado) exige artefacto en destino, comando con salida 0, pruebas y verificador distinto del productor.",
		"3. Juez: lo afirmado se contrasta contra el log real de ejecución; sin registro exitoso, no ocurrió.",
		"4. QA: rondas de aceptación con regresión; regresión o fallo persistente bloquea la entrega.",
		"5. Permisos: pagar, firmar, publicar, enviar, borrar, cuentas, claves y desplegar exigen palabra expresa por pieza; nunca autoaprobación; destructivo exige rollback.",
		"6. Cuota: uso, restante y reinicio con frescura declarada; aviso al 20%, crítico al 5%.",
		"7. Aprendizaje: desconocido nombrado, hechos/supuestos separados, prueba barata; persistir skill solo con confirmación del dueño.",
	}, "\n")
}
