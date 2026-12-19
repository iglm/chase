package agent

import (
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	"github.com/iglm/chase/internal/statefile"
)

// Visible reasoning: OFF by default (owner order 2026-12-19,
// captura de Telegram: que deje de poner al final pensamientos,
// traza, ruta y tokens). The trace is internal and only shows
// when the owner asks ("muestra tu razonamiento") or sets
// CHASE_SHOW_REASONING=1. Historically (2026-12-16) it was ON;
// that order is superseded. When shown, a reply carries a short
// "🧠 Pensamientos" block after the answer:
// how Chase routed the turn and, when the model returned its own
// reasoning (reasoning_content / reasoning / <think>), those
// thoughts verbatim but capped and secret-redacted, never mixed
// into the answer itself. The owner can turn it on in natural
// language ("muestra tu razonamiento") or with
// CHASE_SHOW_REASONING=1; the preference persists next to
// the ledger so Telegram, desktop, terminal and WhatsApp agree.
// This deliberately supersedes the silent-route narration rule
// for the trace block only: the answer body stays clean, the
// thoughts live in their own clearly marked section.

const reasoningMarker = "\n\n🧠 Pensamientos: "

const reasoningCapRunes = 1500

var (
	reasoningOnRe  = regexp.MustCompile(`(?i)^/?(muestra|mostrar|enseña|ensena|activa|activar|enciende|prende|show|enable|turn on)\b.*\b(razonamiento|reasoning|pensamientos|thoughts)\b|^/(reasoning|pensamientos|razonamiento)\s+(on|si|sí|yes)$`)
	reasoningOffRe = regexp.MustCompile(`(?i)^/?(oculta|ocultar|esconde|apaga|apagar|desactiva|desactivar|hide|disable|turn off)\b.*\b(razonamiento|reasoning|pensamientos|thoughts)\b|^/(reasoning|pensamientos|razonamiento)\s+(off|no)$`)
	// Secrets must never ride along in shown thoughts, even if a
	// model echoes one back.
	reasoningSecretRe = regexp.MustCompile(`(?i)(sk-[a-z0-9_-]{8,}|ghp_[a-z0-9]{8,}|github_pat_[a-z0-9_]{8,}|xox[baprs]-[a-z0-9-]{8,}|bearer\s+[a-z0-9._-]{8,}|(api[_-]?key|token|clave|contraseña|password)\s*[:=]\s*\S+)`)
)

func (a *Agent) reasoningPrefPath() string {
	if a.LedgerPath == "" {
		return ""
	}
	return filepath.Join(filepath.Dir(a.LedgerPath), "reasoning-pref.json")
}

// showReasoning: env wins when set (0/false/no/off hides,
// 1/true/yes/on shows); otherwise the persisted owner
// preference; default OFF per the owner's 2026-12-19 order.
func (a *Agent) showReasoning() bool {
	switch strings.ToLower(strings.TrimSpace(os.Getenv("CHASE_SHOW_REASONING"))) {
	case "0", "false", "no", "off":
		return false
	case "1", "true", "yes", "si", "sí", "on":
		return true
	}
	if a.reasoningPref != nil {
		return *a.reasoningPref
	}
	if p := a.reasoningPrefPath(); p != "" {
		if data, err := os.ReadFile(p); err == nil {
			var pref struct {
				Show *bool `json:"show"`
			}
			if json.Unmarshal(data, &pref) == nil && pref.Show != nil {
				return *pref.Show
			}
		}
	}
	return false
}

func (a *Agent) setShowReasoning(show bool) {
	a.reasoningPref = &show
	if p := a.reasoningPrefPath(); p != "" {
		data, _ := json.Marshal(map[string]bool{"show": show})
		_ = statefile.WriteAtomic(p, data)
	}
}

// reasoningToggleAnswer handles "muestra/oculta tu razonamiento"
// in natural language, in every channel, before any other route
// can claim the phrase.
func (a *Agent) reasoningToggleAnswer(msg string) (Reply, bool) {
	low := strings.ToLower(strings.TrimSpace(msg))
	switch {
	case reasoningOffRe.MatchString(low):
		a.setShowReasoning(false)
		return Reply{Text: "Listo 🐶: ya no te muestro mis pensamientos. Cuando quieras verlos otra vez dime «muestra tu razonamiento».", Route: "deterministic"}, true
	case reasoningOnRe.MatchString(low):
		a.setShowReasoning(true)
		return Reply{Text: "Listo 🐶: de ahora en adelante te muestro mis pensamientos al final de cada respuesta, en un bloque aparte para no mezclarlos con la respuesta. Si te estorba, dime «oculta tu razonamiento».", Route: "deterministic"}, true
	}
	return Reply{}, false
}

func reasoningRouteName(route string) string {
	switch route {
	case "cheap", "strong", "model":
		return "le pregunté al modelo de IA"
	case "gembridge":
		return "usé la mano externa opcional (GemBridge)"
	case "gembridge-fallback":
		return "la mano externa no respondió y resolví local"
	case "memory":
		return "busqué en tu memoria local"
	case "modelo-local":
		return "respondí con un modelo local offline, sin API ni internet"
	case "web":
		return "busqué en la web y cité fuentes"
	case "tool", "localtools":
		return "usé una herramienta local de este equipo"
	case "deterministic":
		return "resolví con reglas locales, sin modelo"
	case "schedule":
		return "revisé tu agenda local"
	case "delegate":
		return "preparé un encargo para la mano externa opcional"
	case "pdf":
		return "leí el documento en este equipo"
	case "graph":
		return "consulté el grafo local de notas"
	case "permission":
		return "me detuve a pedirte confirmación antes de actuar"
	case "budget":
		return "revisé el presupuesto antes de gastar"
	case "":
		return "resolví el turno"
	default:
		return "ruta interna: " + route
	}
}

func redactReasoning(s string) string {
	return reasoningSecretRe.ReplaceAllString(s, "[secreto oculto]")
}

func capReasoning(s string) string {
	r := []rune(strings.TrimSpace(s))
	if len(r) <= reasoningCapRunes {
		return string(r)
	}
	return string(r[:reasoningCapRunes]) + "\n… (pensamiento recortado para no inundarte)"
}

// withReasoning appends the thoughts block to a finished reply.
// The answer body is untouched; the block is clearly separated
// and stripped again before the turn is recorded in the thread,
// so thoughts never pollute the conversation context.
func (a *Agent) withReasoning(rep Reply) Reply {
	extra := a.pendingThoughts
	a.pendingThoughts = nil
	if rep.Text == "" {
		return rep
	}
	if !a.showReasoning() {
		// Sin bloque de pensamientos por defecto. Solo un fallo de
		// auditoría se declara en claro: es un hecho que el dueño
		// debe saber, no traza interna de ruta/tokens.
		for _, line := range extra {
			if strings.Contains(line, "Auditoría: no pude") {
				rep.Text += "\n\n" + strings.TrimSpace(strings.TrimPrefix(line, "•"))
			}
		}
		return rep
	}
	// Una sola línea breve (Lucas, 2026-12-17): ruta, modelo y
	// tokens sin bloque de tres líneas que tape la conversación.
	// Se apaga con «oculta tu razonamiento» o CHASE_SHOW_REASONING=0.
	routeName := reasoningRouteName(rep.Route)
	// Pie veraz (equipo 2026-12-18): la ruta web solo afirma
	// citas si la respuesta trae enlaces reales; búsqueda vacía
	// se declara como vacía, nunca como citada.
	if rep.Route == "web" && !strings.Contains(rep.Text, "http://") && !strings.Contains(rep.Text, "https://") {
		routeName = "busqué en la web y no hubo resultados verificables que citar"
	}
	parts := []string{routeName}
	for _, line := range extra {
		if s := strings.TrimSpace(strings.TrimPrefix(line, "•")); s != "" {
			parts = append(parts, s)
		}
	}
	if a.Client != nil &&
		(rep.Route == "cheap" || rep.Route == "strong" || rep.Route == "model" || rep.Input+rep.Output > 0) {
		if used := a.Client.LastSnapshot().Used; used != "" {
			parts = append(parts, used)
		}
	}
	if rep.Input+rep.Output > 0 {
		parts = append(parts, strconv.Itoa(rep.Input)+"+"+strconv.Itoa(rep.Output)+" tokens")
	}
	var b strings.Builder
	b.WriteString(reasoningMarker)
	b.WriteString(strings.Join(parts, " · ") + ".")
	// The model's internal reasoning (think/reasoning channel, often
	// in English) is never shown: Pensamientos carries only Chase's
	// own deterministic summary in Spanish (Ola 0 leak).
	rep.Text += b.String()
	return rep
}

// stripReasoning removes the thoughts block before a reply is
// recorded in the session thread or reused as context.
func stripReasoning(text string) string {
	if i := strings.Index(text, reasoningMarker); i >= 0 {
		return strings.TrimSpace(text[:i])
	}
	return text
}
