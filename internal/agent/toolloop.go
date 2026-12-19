package agent

// Fase 1: bucle de herramientas JSON cerrado (2026-12-16).
// El modelo puede pedir UNA herramienta de lectura por vuelta
// respondiendo SOLO {"herramienta":"nombre","args":{...}}. Go valida
// contra el catálogo cerrado y el esquema, ejecuta determinista
// a 0 tokens de modelo, cerca la observación podada y redactada,
// y repite máximo 4 pasos con presupuesto chequeado por vuelta y
// plazo global. Sin JSON, la respuesta se entrega como hoy; el
// bucle «me falta» sigue como red. Herramientas de escritura NO
// entran en esta fase: autonomía con frenos.

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/url"
	"regexp"
	"strings"
	"time"

	"github.com/iglm/chase/internal/audit"
	"github.com/iglm/chase/internal/budget"
	"github.com/iglm/chase/internal/memory"
	"github.com/iglm/chase/internal/packer"
	"github.com/iglm/chase/internal/tools"
)

const toolLoopMaxSteps = 20
const toolObsMaxRunes = 16000

// toolCatalogHint is the compact read-only index riding the open
// call's system prompt. Keep it short: token efficiency is law.
func toolCatalogHint() string {
	return "\nHerramientas de lectura disponibles (Go las ejecuta a 0 tokens): " +
		"buscar_memoria{consulta}, buscar_notas{consulta}, buscar_web{consulta}, leer_url{url}, calcular{expresion}. " +
		"Si necesitas una para responder con evidencia, responde SOLO un JSON exacto: {\"tool\":\"buscar_web\",\"args\":{\"consulta\":\"...\"}} sin texto alrededor. " +
		"Recibirás la observación cercada y podrás pedir otra (máximo 4) o responder final citando la evidencia. " +
		"Si no necesitas herramienta, responde normal. Nunca inventes el resultado de una herramienta."
}

type toolCall struct {
	Tool string `json:"tool"`
	// Herramienta is the wire key the model is asked for: the
	// managed-answer cleaner strips lines starting {"tool (leaked
	// tool-call guard), which would eat our contract. Parser
	// accepts both; switch the hint to "tool" once the cleaner
	// whitelists the closed catalog.
	Herramienta string         `json:"herramienta"`
	Args        map[string]any `json:"args"`
}

var toolArgSchema = map[string]string{
	"buscar_memoria": "consulta",
	"buscar_notas":   "consulta",
	"buscar_web":     "consulta",
	"leer_url":       "url",
	"calcular":       "expresion",
}

// parseToolCall extracts a tool request. ok=false means plain
// answer. looksTool=true means it tried to be JSON tool call but
// is invalid after one light repair (fences, trailing commas).
func parseToolCall(answer string) (tc toolCall, ok, looksTool bool) {
	s := strings.TrimSpace(answer)
	s = strings.TrimPrefix(s, "```json")
	s = strings.TrimPrefix(s, "```")
	s = strings.TrimSuffix(s, "```")
	s = strings.TrimSpace(s)
	if !strings.HasPrefix(s, "{") {
		return tc, false, false
	}
	if i := strings.Index(s, "{"); i > 0 {
		s = s[i:]
	}
	if j := strings.LastIndex(s, "}"); j >= 0 {
		s = s[:j+1]
	}
	repair := regexp.MustCompile(`,\s*([}\]])`)
	candidates := []string{s, repair.ReplaceAllString(s, "$1")}
	for _, c := range candidates {
		var v toolCall
		if err := json.Unmarshal([]byte(c), &v); err == nil {
			if v.Tool == "" {
				v.Tool = v.Herramienta
			}
			if v.Tool != "" {
				return v, true, true
			}
		}
	}
	return tc, false, strings.Contains(s, "\"tool\"") || strings.Contains(s, "\"herramienta\"")
}

func toolCallHash(tc toolCall) string {
	canon, _ := json.Marshal(tc.Args) // Go maps marshal sorted by key
	sum := sha256.Sum256([]byte(tc.Tool + "\x00" + string(canon)))
	return hex.EncodeToString(sum[:])
}

func pruneObs(s string) string {
	r := []rune(s)
	if len(r) <= toolObsMaxRunes {
		return s
	}
	half := toolObsMaxRunes / 2
	return string(r[:half]) + "\n…[observación podada: cabeza y cola]…\n" + string(r[len(r)-half:])
}

// execTool runs one validated read-only tool. Errors are classified
// for the model without raw traces: TRANSIENT, INVALID_ARGS,
// PERMISSION_DENIED, NOT_FOUND.
func (a *Agent) execTool(tc toolCall) (string, string) {
	argName, known := toolArgSchema[tc.Tool]
	if !known {
		return "", "PERMISSION_DENIED: herramienta fuera del catálogo cerrado de lectura"
	}
	raw, present := tc.Args[argName]
	val, isStr := raw.(string)
	if !present || !isStr || strings.TrimSpace(val) == "" || len([]rune(val)) > 500 {
		return "", "INVALID_ARGS: se espera {\"" + argName + "\":\"texto no vacío, máximo 500 caracteres\"}"
	}
	val = strings.TrimSpace(val)
	switch tc.Tool {
	case "buscar_memoria":
		var b strings.Builder
		for _, s := range a.Store.Search(val, 3000) {
			fmt.Fprintf(&b, "%s %s\n", s.Citation(), s.Text)
		}
		if b.Len() == 0 {
			return "", "NOT_FOUND: sin resultados en memoria para esa consulta"
		}
		return b.String(), ""
	case "buscar_notas":
		var b strings.Builder
		for _, s := range a.notesSnippets(val) {
			fmt.Fprintf(&b, "%s %s\n", s.Citation(), s.Text)
		}
		if b.Len() == 0 {
			return "", "NOT_FOUND: sin notas para esa consulta"
		}
		return b.String(), ""
	case "buscar_web":
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		res, _, err := a.webClient().Search(ctx, cleanSearchQuery(val))
		res = filtrarRelevantesWeb(res, cleanSearchQuery(val))
		if err != nil {
			return "", "TRANSIENT: la búsqueda web falló; puedes responder declarando el hueco"
		}
		if len(res) == 0 {
			return "", "NOT_FOUND: sin resultados web para esa consulta"
		}
		var b strings.Builder
		for i, r := range res {
			if i >= 5 {
				break
			}
			fmt.Fprintf(&b, "[%s] %s — %s\n", r.URL, r.Title, r.Snippet)
		}
		return b.String(), ""
	case "leer_url":
		u, err := url.Parse(val)
		if err != nil || (u.Scheme != "https" && u.Scheme != "http") || u.Host == "" || u.User != nil {
			return "", "INVALID_ARGS: url http(s) pública sin credenciales"
		}
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
		defer cancel()
		page, err := a.webClient().Fetch(ctx, val) // anti-SSRF inside
		if err != nil {
			msg := err.Error()
			if strings.Contains(msg, "private") || strings.Contains(msg, "loopback") || strings.Contains(msg, "SSRF") {
				return "", "PERMISSION_DENIED: destino no público bloqueado"
			}
			return "", "TRANSIENT: no pude leer esa página; declara el hueco o busca otra fuente"
		}
		text := page.Title + "\n" + page.URL + "\n" + page.Description + "\n" + page.Text
		if strings.TrimSpace(text) == "" {
			return "", "NOT_FOUND: página sin texto legible"
		}
		return text, ""
	case "calcular":
		out, ok := tools.TryIn(val, a.Cerebro)
		if !ok {
			return "", "INVALID_ARGS: expresión no calculable por las herramientas locales"
		}
		return out, ""
	}
	return "", "PERMISSION_DENIED: herramienta fuera del catálogo cerrado de lectura"
}

// toolLoop drives at most 20 tool steps after the first answer.
// Returns final answer, extra recorded spend and all observations
// (for citation verification).
func (a *Agent) toolLoop(msg, answer, systemPrompt, userPrompt string, strong bool, maxOut int, route string) (string, int, int, string) {
	deadline := turnTimeout()
	start := time.Now()
	seen := map[string]bool{}
	observations := ""
	extraIn, extraOut := 0, 0
	repaired := false
	for step := 0; step < toolLoopMaxSteps; step++ {
		tc, ok, looksTool := parseToolCall(answer)
		if !ok && !looksTool {
			return answer, extraIn, extraOut, observations
		}
		var obs string
		if !ok {
			if repaired {
				return answer, extraIn, extraOut, observations
			}
			repaired = true
			obs = "INVALID_ARGS: tu JSON de herramienta no validó. Responde SOLO {\"tool\":\"nombre\",\"args\":{...}} con el catálogo, o la respuesta final normal."
		} else {
			hash := toolCallHash(tc)
			if seen[hash] {
				obs = "INVALID_ARGS: llamada repetida bloqueada (misma herramienta y argumentos). Cambia la consulta o responde final con lo que tienes, declarando el hueco si falta."
			} else {
				seen[hash] = true
				out, classErr := a.execTool(tc)
				// Cierre de herramienta en la cadena de auditoría:
				// nombre y resultado clasificado, nunca argumentos.
				auditSummary := "ok"
				if classErr != "" {
					auditSummary = classErr
				}
				a.appendAudit(audit.Herramienta, tc.Tool, auditSummary)
				if classErr != "" {
					obs = classErr
				} else {
					obs = pruneObs(memory.RedactSecrets(out))
					observations += "\n" + obs
				}
			}
		}
		user := userPrompt + "\n\n" + packer.FenceUntrusted("observación de herramienta", obs) +
			"\n\nCon esa observación: pide otra herramienta SOLO con JSON si aún falta evidencia, o responde final citando la evidencia. No inventes resultados."
		est := budget.EstimateTokens(systemPrompt + user)
		if err := a.Ledger.Check(a.Limits, est); err != nil {
			return answer + "\n\n(Paré el bucle de herramientas: la siguiente pasada no cabe en el presupuesto de hoy; queda declarado.)", extraIn, extraOut, observations
		}
		timeout := deadline
		if deadline > 0 {
			timeout = deadline - time.Since(start)
			if timeout <= 0 {
				return answer + "\n\n(Paré el bucle de herramientas por plazo global del turno; queda declarado.)", extraIn, extraOut, observations
			}
		}
		ans, in, out, err := boundedModelCall(timeout, func(ctx context.Context) (string, int, int, error) {
			return a.Client.ManagedAskMessagesContext(ctx, systemPrompt, user, strong, maxOut)
		})
		if err != nil || strings.TrimSpace(ans) == "" {
			if in+out > 0 {
				a.recordModel(route, est, "", in, out)
				extraIn += in
				extraOut += out
			}
			return answer + "\n\n(La pasada tras la herramienta falló; te dejo la respuesta anterior con el hueco declarado.)", extraIn, extraOut, observations
		}
		in, out = a.recordModel(route, est, ans, in, out)
		extraIn += in
		extraOut += out
		answer = ans
		userPrompt = user
	}
	if _, ok, _ := parseToolCall(answer); ok {
		answer += "\n\n(Alcancé el máximo de 20 pasos de herramienta; queda declarado lo que falte.)"
	}
	return answer, extraIn, extraOut, observations
}
