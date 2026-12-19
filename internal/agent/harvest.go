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

	"github.com/iglm/chase/internal/session"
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
// a web page. The key binds principal + canal + sesión + the exact
// normalised order: a confirmation armed in one chat/channel can
// never be spent from another, not even by the same principal in a
// different session. One use, five minutes. The pending entry also
// persists in the state file next to the ledger (principal, canal,
// sesión, hash, expiry; never the order text), so a «confirma:» in
// a new invocation spends it only on an exact identity+hash match
// (consecuente_pruebas.go); the in-memory map is its process cache.
// Órdenes prohibidas por diseño (secretos, shell destructiva,
// borrado total, envío masivo) nunca se arman ni se confirman:
// no existe «confirma:» que las habilite.
const pendingConfirmTTL = 5 * time.Minute

var pendingConfirms = struct {
	sync.Mutex
	byHash map[string]time.Time
}{byHash: map[string]time.Time{}}

// confirmIdentity es quién confirma, por dónde y en qué sesión.
// El ID de sesión ya codifica canal:principal en todos los canales
// (telegram:<chat>, whatsapp:<from>, terminal:local,
// desktop:local, desktop:chat:<id>, api:<sesión>).
type confirmIdentity struct {
	principal string
	canal     string
	sesion    string
}

func identidadConfirmacion(sess *session.Session) confirmIdentity {
	if sess == nil {
		return identidadDesdeID("")
	}
	return identidadDesdeID(sess.ID)
}

// identidadDesdeID deriva principal+canal+sesión del ID de chat.
// Debe venir del ID, no del objeto Session: en el primer turno de
// un chat la sesión aún no existe en el store y Get devuelve nil,
// y sin identidad todos los canales caerían en la misma cubeta.
func identidadDesdeID(raw string) confirmIdentity {
	if strings.TrimSpace(raw) == "" {
		// Sin sesión (CLI/cron interno): cubeta propia, distinta de
		// cualquier canal con sesión; nunca hereda pendientes ajenos.
		return confirmIdentity{principal: "local", canal: "sin-sesion", sesion: ""}
	}
	id := strings.TrimSpace(raw)
	canal, principal, ok := strings.Cut(id, ":")
	if !ok || canal == "" || principal == "" {
		return confirmIdentity{principal: id, canal: "local", sesion: id}
	}
	return confirmIdentity{principal: principal, canal: canal, sesion: id}
}

func confirmKey(id confirmIdentity, order string) string {
	norm := strings.Join(strings.Fields(order), " ")
	sum := sha256.Sum256([]byte(id.canal + "\x00" + id.principal + "\x00" + id.sesion + "\x00" + norm))
	return hex.EncodeToString(sum[:])
}

func registerPendingConfirm(id confirmIdentity, order string) {
	if esProhibidaPorDiseno(order) {
		return // prohibida por diseño: nunca queda pendiente
	}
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
	pendingConfirms.byHash[confirmKey(id, order)] = now.Add(pendingConfirmTTL)
}

// consumePendingConfirm reports whether order is a live pending
// confirmation for this exact principal+canal+sesión, consuming it
// either way it matches (one use). Otra identidad no consume ni
// quema el pendiente ajeno.
func consumePendingConfirm(id confirmIdentity, order string) bool {
	if esProhibidaPorDiseno(order) {
		return false
	}
	key := confirmKey(id, order)
	pendingConfirms.Lock()
	defer pendingConfirms.Unlock()
	exp, ok := pendingConfirms.byHash[key]
	if !ok {
		return false
	}
	delete(pendingConfirms.byHash, key)
	return time.Now().Before(exp)
}

var fileTxUndoRe = regexp.MustCompile(`(?i)\b(deshaz|deshacer|revierte|revertir)\b.{0,30}\btransacci`)

// confirmableOrder reports whether msg is the kind of order that
// asks first somewhere downstream (permission ask, acting hands,
// MCP/CLI, deshacer filetx), so its plain form arms the pending
// confirmation that a later "confirma:" must match. Read-only chat
// never arms anything, and neither do design-prohibited orders.
func confirmableOrder(msg string) bool {
	if esProhibidaPorDiseno(msg) {
		return false
	}
	if fileTxUndoRe.MatchString(msg) {
		return true
	}
	if esOrdenCorredorPruebas(msg) {
		return true
	}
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
		{"local-exec", []*regexp.Regexp{localRunRe, cliRunRe}},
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

// permissionGate enforces allow/ask/deny before anything runs —
// in answerInner it sits before paquetesNuevosAnswer and every
// other acting route, so no package can bypass it by phrasing.
// "confirma: <orden>" satisfies ask once, only against a live
// pending confirmation of that exact order armed by the same
// principal+canal+sesión; deny is absolute; design-prohibited
// orders are refused outright and never offered a "confirma:".
func (a *Agent) permissionGate(msg string, sess *session.Session) (Reply, bool) {
	trimmed := strings.TrimSpace(msg)
	id := a.confirmID
	if id.canal == "" {
		id = identidadConfirmacion(sess)
	}
	rest, esConfirma := cutAny(trimmed, "confirma:", "confirm:")
	if !esConfirma && len(trimmed) > len("confirma ") &&
		strings.EqualFold(trimmed[:len("confirma")], "confirma") && trimmed[len("confirma")] == ' ' {
		// «confirma <orden>» sin dos puntos vale igual, pero solo
		// sobre una orden confirmable: «confirma la cita» es charla.
		if r := strings.TrimSpace(trimmed[len("confirma "):]); confirmableOrder(r) {
			rest, esConfirma = r, true
		}
	}
	if esConfirma {
		rest = strings.TrimSpace(rest)
		if esProhibidaPorDiseno(rest) {
			return rechazoProhibida(rest), true
		}
		if a.confirmedOnce || !a.consumePendingConfirmPersistido(id, rest) {
			return Reply{Text: "✋ No tengo esa orden esperando confirmación en este chat (o ya venció). Pídela primero sin «confirma:» aquí mismo y, si te pregunto, repítela igual con «confirma:».",
				Route: "permission"}, true
		}
		rep, err := a.answerConfirmed(rest, sess)
		if err != nil {
			return Reply{Text: err.Error(), Route: "permission"}, true
		}
		return rep, true
	}
	if esProhibidaPorDiseno(trimmed) {
		// No se arma, no se ofrece «confirma:» y no se secuestra el
		// texto específico de integridad/safetyGate aguas abajo.
		return Reply{}, false
	}
	if len([]rune(trimmed)) > longTextRunes {
		// Documento pegado, no una orden: longTextAnswer lo procesa
		// por trozos; la compuerta no lo convierte en ask/deny por
		// contener una URL ni arma pendientes gigantes.
		return Reply{}, false
	}
	if !a.confirmedOnce && confirmableOrder(trimmed) {
		a.registerPendingConfirmPersistido(id, trimmed)
		// Protección local: una orden consecuente precisa pide
		// confirmación ligada a su huella exacta antes de que el
		// modelo o una mano la ejecuten.
		return Reply{Text: fmt.Sprintf("✋ Antes de hacerlo necesito tu confirmación exacta. Repite con «confirma: %s» si estás seguro.", trimmed),
			Route: "permission", Origin: origenSeguridad}, true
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

func (a *Agent) answerConfirmed(msg string, sess *session.Session) (Reply, error) {
	// Run the normal flow with a guard flag on the agent, keeping
	// the same session so downstream routes see the same thread
	// (and identity) that armed and spent the confirmation.
	a.confirmedOnce = true
	defer func() { a.confirmedOnce = false }()
	return a.answer(msg, false, sess)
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
