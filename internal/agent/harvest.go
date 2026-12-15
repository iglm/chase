package agent

// Harvested ideas, reimplemented small (see docs/cosecha.md for
// credits and licenses): permission rules allow/ask/deny evaluated at
// one choke point (OpenCode/Claude Code), a deterministic heartbeat
// checklist (OpenClaw/Hermes), and a doctor health report (every
// serious agent CLI). None of them spends model tokens.

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/iglm/chase/internal/skills"
)

// permissionFor reads CHASE_PERMISSIONS="web:allow,x:ask,facebook:deny,
// model:allow,delegate:ask,schedule:allow,gembridge:allow".
// Default: allow (read-only actions, owner-approved channels already
// gate who can talk to Chase at all).
func permissionFor(action string) string {
	for _, part := range strings.Split(os.Getenv("CHASE_PERMISSIONS"), ",") {
		k, v, ok := strings.Cut(strings.TrimSpace(part), ":")
		if ok && strings.EqualFold(k, action) {
			switch strings.ToLower(strings.TrimSpace(v)) {
			case "allow", "ask", "deny":
				return strings.ToLower(strings.TrimSpace(v))
			}
		}
	}
	return "allow"
}

func classifyPermission(msg string) string {
	low := strings.ToLower(strings.TrimSpace(msg))
	// Natural intent classifies exactly like the legacy prefixes:
	// permissions cannot be bypassed by phrasing it in plain words.
	switch {
	case strings.HasPrefix(low, "x:") || strings.HasPrefix(low, "twitter:") ||
		xSearchRe.MatchString(msg):
		return "x"
	case strings.HasPrefix(low, "facebook:") || strings.HasPrefix(low, "fb:") ||
		fbPageRe.MatchString(msg):
		return "facebook"
	case naturalDelegateRe.MatchString(msg) ||
		strings.HasPrefix(low, "tarea grande:") || strings.HasPrefix(low, "encargo:"):
		return "delegate"
	case cronListRe.MatchString(msg) || cronCancelRe.MatchString(msg) ||
		strings.HasPrefix(low, "programa:") || strings.HasPrefix(low, "schedule:"):
		return "schedule"
	case strings.HasPrefix(low, "gembridge:"):
		return "gembridge"
	case strings.HasPrefix(low, "web:") || strings.HasPrefix(low, "investiga:") ||
		strings.HasPrefix(low, "lee:") || strings.HasPrefix(low, "fetch:") ||
		strings.HasPrefix(low, "http://") || strings.HasPrefix(low, "https://") ||
		naturalWebRe.MatchString(msg) || urlInMsgRe.MatchString(msg):
		return "web"
	}
	if _, _, ok := naturalWebIntent(msg); ok {
		return "web"
	}
	if _, _, ok := (&Agent{}).naturalSchedule(msg); ok {
		return "schedule"
	}
	return "model"
}

// permissionGate enforces allow/ask/deny before anything runs.
// "confirma: <orden>" satisfies ask once; deny is absolute.
func (a *Agent) permissionGate(msg string) (Reply, bool) {
	trimmed := strings.TrimSpace(msg)
	confirmed := false
	if rest, ok := cutAny(trimmed, "confirma:", "confirm:"); ok {
		// Rewrite in place is not possible here; the caller re-enters
		// Answer with the confirmed text via a marker reply route.
		rep, err := a.answerConfirmed(rest)
		if err != nil {
			return Reply{Text: err.Error(), Route: "permission"}, true
		}
		return rep, true
	}
	_ = confirmed
	action := classifyPermission(trimmed)
	if a.confirmedOnce && permissionFor(action) == "ask" {
		return Reply{}, false
	}
	switch permissionFor(action) {
	case "deny":
		return Reply{Text: fmt.Sprintf("⛔ Acción «%s» denegada por CHASE_PERMISSIONS. El dueño puede cambiarla en el entorno.", action),
			Route: "permission"}, true
	case "ask":
		return Reply{Text: fmt.Sprintf("✋ Acción «%s» requiere confirmación del dueño. Repite con «confirma: %s» si estás seguro.", action, trimmed),
			Route: "permission"}, true
	}
	return Reply{}, false
}

func (a *Agent) answerConfirmed(msg string) (Reply, error) {
	// Temporarily clear the ask rule for this one call by marking the
	// environment is wrong; instead run the normal flow with a guard
	// flag on the agent.
	a.confirmedOnce = true
	defer func() { a.confirmedOnce = false }()
	return a.Answer(msg, false)
}

// doctorHeartbeatAnswer: "doctor" = full health, "heartbeat"/"latido"
// = deterministic checklist (HEARTBEAT.md + crons + budget), 0 tokens,
// silent-healthy style report the owner can schedule.
func (a *Agent) doctorHeartbeatAnswer(msg string) (Reply, bool) {
	low := strings.ToLower(strings.TrimSpace(msg))
	switch low {
	case "doctor", "/doctor", "diagnostico", "diagnóstico":
		var b strings.Builder
		b.WriteString("🩺 Doctor de Chase (0 tokens)\n")
		b.WriteString(a.statusLine("es") + "\n")
		if len(a.Skills) > 0 {
			b.WriteString("• Skills (índice, cuerpo solo si coincide):\n" + skills.Index(a.Skills) + "\n")
		} else {
			b.WriteString("• Skills: ninguna (crea cerebro/skills/<nombre>/SKILL.md)\n")
		}
		b.WriteString("• Permisos: " + permissionsSummary() + "\n")
		b.WriteString("• Regla de oro: lo frecuente 0 tokens, lo abierto con presupuesto, lo grande a Gemini/GemBridge.")
		return Reply{Text: b.String(), Route: "doctor"}, true
	case "heartbeat", "latido", "/heartbeat":
		var b strings.Builder
		b.WriteString("💓 Heartbeat determinista (0 tokens)\n")
		if a.Cerebro != "" {
			if data, err := os.ReadFile(filepath.Join(a.Cerebro, "HEARTBEAT.md")); err == nil {
				text := strings.TrimSpace(string(data))
				if len([]rune(text)) > 1200 {
					text = string([]rune(text)[:1200]) + "…"
				}
				b.WriteString("Checklist HEARTBEAT.md:\n" + text + "\n")
			} else {
				b.WriteString("Sin HEARTBEAT.md en el cerebro (opcional).\n")
			}
		}
		used, limit := 0, a.Limits.MaxPerDay
		if a.Ledger != nil {
			used, _ = a.Ledger.TodayTotal()
		}
		fmt.Fprintf(&b, "• Tokens hoy: %d de %d\n• Trabajos cron: %d\n• Hora: %s\n",
			used, limit, a.cronCount(), time.Now().Format("2006-01-02 15:04"))
		if used >= limit {
			b.WriteString("⚠️ Presupuesto diario agotado: solo rutas deterministas hasta mañana.")
		} else {
			b.WriteString("✅ Todo en orden; nada requiere modelo ahora.")
		}
		return Reply{Text: b.String(), Route: "heartbeat"}, true
	case "skills", "/skills":
		if len(a.Skills) == 0 {
			return Reply{Text: "Sin skills todavía. Crea cerebro/skills/<nombre>/SKILL.md con name/description/trigger; el cuerpo solo carga si el tema coincide.", Route: "skills"}, true
		}
		return Reply{Text: "Skills disponibles (índice barato; cuerpo bajo demanda):\n" + skills.Index(a.Skills), Route: "skills"}, true
	}
	return Reply{}, false
}

func permissionsSummary() string {
	actions := []string{"web", "x", "facebook", "gembridge", "delegate", "schedule", "model"}
	var parts []string
	for _, act := range actions {
		parts = append(parts, act+"="+permissionFor(act))
	}
	return strings.Join(parts, " ")
}
