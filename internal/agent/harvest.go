package agent

// Harvested ideas, reimplemented small (see docs/cosecha.md for
// credits and licenses): permission rules allow/ask/deny evaluated at
// one choke point (OpenCode/Claude Code), a deterministic heartbeat
// checklist (OpenClaw/Hermes), and a doctor health report (every
// serious agent CLI). None of them spends model tokens.

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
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

// Pending confirmations (C2): a "confirma: <orden>" only executes
// when that exact order was asked about first and is still fresh.
// Before this, any single message could self-grant the brake by
// carrying its own "confirma:" prefix — including text pasted from
// a web page. The store is process-wide because desktop clones the
// agent per chat request; the key is the hash of the exact
// normalised order, one use, five minutes.
const pendingConfirmTTL = 5 * time.Minute

var pendingConfirms = struct {
	sync.Mutex
	byHash map[string]time.Time
}{byHash: map[string]time.Time{}}

func confirmKey(order string) string {
	norm := strings.Join(strings.Fields(order), " ")
	sum := sha256.Sum256([]byte(norm))
	return hex.EncodeToString(sum[:])
}

func registerPendingConfirm(order string) {
	now := time.Now()
	pendingConfirms.Lock()
	defer pendingConfirms.Unlock()
	for k, exp := range pendingConfirms.byHash {
		if now.After(exp) {
			delete(pendingConfirms.byHash, k)
		}
	}
	if len(pendingConfirms.byHash) >= 64 {
		return // tope: equipo humilde, nada crece sin límite
	}
	pendingConfirms.byHash[confirmKey(order)] = now.Add(pendingConfirmTTL)
}

// consumePendingConfirm reports whether order is a live pending
// confirmation, consuming it either way it matches (one use).
func consumePendingConfirm(order string) bool {
	key := confirmKey(order)
	pendingConfirms.Lock()
	defer pendingConfirms.Unlock()
	exp, ok := pendingConfirms.byHash[key]
	if !ok {
		return false
	}
	delete(pendingConfirms.byHash, key)
	return time.Now().Before(exp)
}

// confirmableOrder reports whether msg is the kind of order that
// asks first somewhere downstream (permission ask, acting hands,
// MCP/CLI), so its plain form arms the pending confirmation that a
// later "confirma:" must match. Read-only chat never arms anything.
func confirmableOrder(msg string) bool {
	if permissionFor(classifyPermission(msg)) == "ask" {
		return true
	}
	// Acting hands ask by default; an explicit :allow means the
	// plain order already ran, so nothing must stay armed.
	asks := func(action string) bool {
		for _, part := range strings.Split(os.Getenv("CHASE_PERMISSIONS"), ",") {
			if k, v, ok := strings.Cut(strings.TrimSpace(part), ":"); ok &&
				strings.EqualFold(k, action) {
				return strings.EqualFold(strings.TrimSpace(v), "ask")
			}
		}
		return true
	}
	groups := []struct {
		action string
		res    []*regexp.Regexp
	}{
		{"local-write", []*regexp.Regexp{localMkdirRe, localWriteRe, localCopyRe, localMoveRe, localTrashRe}},
		{"local-open", []*regexp.Regexp{localOpenRe}},
		{"local-exec", []*regexp.Regexp{localRunRe, cliRunRe}},
		{"mcp-write", []*regexp.Regexp{mcpCallRe}},
	}
	for _, g := range groups {
		if !asks(g.action) {
			continue
		}
		for _, re := range g.res {
			if re.MatchString(msg) {
				return true
			}
		}
	}
	return false
}

// permissionGate enforces allow/ask/deny before anything runs.
// "confirma: <orden>" satisfies ask once, only against a live
// pending confirmation of that exact order; deny is absolute.
func (a *Agent) permissionGate(msg string) (Reply, bool) {
	trimmed := strings.TrimSpace(msg)
	if rest, ok := cutAny(trimmed, "confirma:", "confirm:"); ok {
		rest = strings.TrimSpace(rest)
		if a.confirmedOnce || !consumePendingConfirm(rest) {
			return Reply{Text: "✋ No tengo esa orden esperando confirmación (o ya venció). Pídela primero sin «confirma:» y, si te pregunto, repítela igual con «confirma:».",
				Route: "permission"}, true
		}
		rep, err := a.answerConfirmed(rest)
		if err != nil {
			return Reply{Text: err.Error(), Route: "permission"}, true
		}
		return rep, true
	}
	if !a.confirmedOnce && confirmableOrder(trimmed) {
		registerPendingConfirm(trimmed)
	}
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
