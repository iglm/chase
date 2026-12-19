package agent

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/iglm/chase/internal/packer"
	"github.com/iglm/chase/internal/session"
)

// Orígenes finales permitidos por la invariante de Lucas
// (2026-12-19). Memoria, resumen y caché son evidencia de contexto,
// nunca origen de una respuesta final sin pedido explícito de
// recuerdo; incluso entonces el modelo compone la respuesta.
const (
	origenModelo    = "modelo"
	origenFastPath  = "fast-path"
	origenSistema   = "estado-del-sistema"
	origenDegradado = "degradado"
	origenSeguridad = "seguridad"
)

var explicitRecallRequestRe = regexp.MustCompile(`(?i)\b(qu[eé] hablamos|de qu[eé] hablamos|res[uú]meme (el|este) hilo|resumen del hilo|qu[eé] te (dije|pregunt[eé])|cu[aá]l fue mi (pregunta|mensaje) anterior|repite (eso|lo anterior|mi [uú]ltima pregunta|lo que te dije)|cita (eso|lo anterior)|recuerda lo que hablamos)\b`)
var negatedRecallRe = regexp.MustCompile(`(?i)\b(no me repitas|no repitas|sin repetir|no resumas|no me resumas)\b`)

func explicitRecallRequest(msg string) bool {
	return explicitRecallRequestRe.MatchString(msg) && !negatedRecallRe.MatchString(msg)
}

func promptHash() string {
	sum := sha256.Sum256([]byte(packer.SystemLine + conversationalHint + toolCatalogHint()))
	return hex.EncodeToString(sum[:])
}

func formalFastPathAnswer(msg string) (Reply, bool) {
	t := strings.TrimSpace(msg)
	low := strings.ToLower(t)
	switch {
	case low == "/hora":
		return Reply{Text: "Son las " + time.Now().Format("3:04 p. m.") + ", hora de este equipo.", Route: "deterministic", Origin: origenFastPath}, true
	case strings.HasPrefix(low, "sha256:"):
		text := strings.TrimSpace(t[len("sha256:"):])
		sum := sha256.Sum256([]byte(text))
		return Reply{Text: hex.EncodeToString(sum[:]), Route: "deterministic", Origin: origenFastPath}, true
	case strings.HasPrefix(low, "calc:"):
		expr := strings.TrimSpace(t[len("calc:"):])
		if v, ok := evalPureArithmetic(expr); ok {
			return Reply{Text: formatArithmetic(v), Route: "deterministic", Origin: origenFastPath}, true
		}
		return Reply{Text: "Expresión aritmética formal no válida.", Route: "deterministic", Origin: origenFastPath}, true
	case fastPathExacto(t) && fastArithRe.MatchString(t):
		if v, ok := evalPureArithmetic(t); ok {
			return Reply{Text: formatArithmetic(v), Route: "deterministic", Origin: origenFastPath}, true
		}
	}
	return Reply{}, false
}

func formatArithmetic(v float64) string {
	return strconv.FormatFloat(v, 'f', -1, 64)
}

// evalPureArithmetic evalúa solo dígitos y operadores. No interpreta
// lenguaje natural ni referentes.
func evalPureArithmetic(expr string) (float64, bool) {
	expr = strings.ReplaceAll(strings.TrimSpace(expr), ",", ".")
	if expr == "" || !fastArithRe.MatchString(expr) {
		return 0, false
	}
	pos := 0
	var parseExpr func() (float64, bool)
	var parseTerm func() (float64, bool)
	var parseFactor func() (float64, bool)
	skip := func() {
		for pos < len(expr) && (expr[pos] == ' ' || expr[pos] == '\t') {
			pos++
		}
	}
	parseFactor = func() (float64, bool) {
		skip()
		if pos >= len(expr) {
			return 0, false
		}
		if expr[pos] == '+' || expr[pos] == '-' {
			sign := 1.0
			if expr[pos] == '-' {
				sign = -1
			}
			pos++
			v, ok := parseFactor()
			return sign * v, ok
		}
		if expr[pos] == '(' {
			pos++
			v, ok := parseExpr()
			skip()
			if !ok || pos >= len(expr) || expr[pos] != ')' {
				return 0, false
			}
			pos++
			return v, true
		}
		start := pos
		for pos < len(expr) && ((expr[pos] >= '0' && expr[pos] <= '9') || expr[pos] == '.') {
			pos++
		}
		if start == pos {
			return 0, false
		}
		v, err := strconv.ParseFloat(expr[start:pos], 64)
		return v, err == nil
	}
	parseTerm = func() (float64, bool) {
		v, ok := parseFactor()
		for ok {
			skip()
			if pos >= len(expr) || (expr[pos] != '*' && expr[pos] != '/' && expr[pos] != '%') {
				return v, true
			}
			op := expr[pos]
			pos++
			rhs, ok2 := parseFactor()
			if !ok2 || ((op == '/' || op == '%') && rhs == 0) {
				return 0, false
			}
			switch op {
			case '*':
				v *= rhs
			case '/':
				v /= rhs
			case '%':
				v = float64(int64(v) % int64(rhs))
			}
		}
		return 0, false
	}
	parseExpr = func() (float64, bool) {
		v, ok := parseTerm()
		for ok {
			skip()
			if pos >= len(expr) || (expr[pos] != '+' && expr[pos] != '-') {
				return v, true
			}
			op := expr[pos]
			pos++
			rhs, ok2 := parseTerm()
			if !ok2 {
				return 0, false
			}
			if op == '+' {
				v += rhs
			} else {
				v -= rhs
			}
		}
		return 0, false
	}
	v, ok := parseExpr()
	skip()
	return v, ok && pos == len(expr)
}

func replyOrigin(msg string, rep Reply) string {
	if rep.Origin != "" {
		return rep.Origin
	}
	switch rep.Route {
	case "cheap", "strong", "model", "modelo-local", "web", "tool", "localtools", "gembridge":
		return origenModelo
	case "permission", "budget", "budget-reserva":
		return origenSistema
	case "memory", "cache", "summary", "resumen":
		return "memoria-resumen-cache"
	case "deterministic":
		if fastPathExacto(msg) {
			return origenFastPath
		}
		return "regla-local"
	default:
		if rep.Input+rep.Output > 0 {
			return origenModelo
		}
		return origenSistema
	}
}

func qualityBlockReason(msg string, rep Reply, sess *session.Session) string {
	text := strings.TrimSpace(stripReasoning(rep.Text))
	low := strings.ToLower(text)
	origin := replyOrigin(msg, rep)
	if !explicitRecallRequest(msg) {
		if strings.HasPrefix(low, "según lo que hablamos") ||
			strings.HasPrefix(low, "segun lo que hablamos") ||
			strings.HasPrefix(low, "resumen de lo anterior") ||
			strings.HasPrefix(low, "resumen extractivo") {
			return "resumen o recitación del hilo no pedidos"
		}
		if origin == "memoria-resumen-cache" {
			return "origen memoria/resumen/caché sin pedido explícito de recuerdo"
		}
		if sess != nil && origin != origenSeguridad && origin != origenFastPath && origin != origenSistema {
			for _, turn := range sess.Turns {
				if text == "" || (text != strings.TrimSpace(turn.Assistant) && text != strings.TrimSpace(turn.User)) {
					continue
				}
				if normalizeChatTokens(msg) == normalizeChatTokens(turn.User) {
					continue
				}
				// Eco del modelo solo si es largo y la pregunta
				// actual no comparte tema con el turno repetido;
				// variantes de la misma pregunta pueden repetir
				// la misma respuesta breve.
				if origin == origenModelo && (len([]rune(text)) < 120 || compartenTema(msg, turn.User)) {
					continue
				}
				return "eco literal del historial"
			}
		}
	}
	if origin == "regla-local" {
		return "regla local respondió lenguaje natural antes que el modelo"
	}
	return ""
}

func degradedReply(reason string) Reply {
	return Reply{
		Text:   "Modo degradado: " + reason + ". No sustituyo al modelo con recuerdo, memoria ni caché, y no invento la respuesta. Revisa la configuración del modelo, dime «cambia de proveedor» o inténtalo de nuevo cuando vuelva.",
		Route:  "degraded",
		Origin: origenDegradado,
	}
}

func (a *Agent) guardTurnOrigin(msg string, strong bool, sess *session.Session, rep Reply, err error) (Reply, error) {
	if err != nil || rep.Text == "" {
		rep.Origin = replyOrigin(msg, rep)
		return rep, err
	}
	reason := qualityBlockReason(msg, rep, sess)
	if reason == "" {
		rep.Origin = replyOrigin(msg, rep)
		return rep, nil
	}
	a.appendAudit("turno", "puerta-calidad", "respuesta bloqueada: "+reason+"; ruta="+rep.Route)
	if a.Client != nil && a.Client.Available() && !a.qualityRetry {
		a.qualityRetry = true
		retry, retryErr := a.answerModelFirst(msg, strong, sess)
		a.qualityRetry = false
		if retryErr == nil && strings.TrimSpace(retry.Text) != "" &&
			qualityBlockReason(msg, retry, sess) == "" {
			retry.Origin = replyOrigin(msg, retry)
			retry.Trace = "puerta de calidad bloqueó «" + reason + "» y reencaminó una vez al modelo"
			return retry, nil
		}
	}
	reasonDegraded := "bloqueé una respuesta que no atendía la pregunta actual (" + reason + ") y el modelo no pudo rehacerla"
	if a.Client == nil || !a.Client.Available() {
		reasonDegraded = "no tengo modelo configurado; bloqueé una respuesta local que no atendía la pregunta actual (" + reason + ")"
	}
	out := degradedReply(reasonDegraded)
	out.Input, out.Output = rep.Input, rep.Output
	out.Trace = "puerta de calidad bloqueó «" + reason + "»; sin sustitución por recuerdo/memoria/caché"
	return out, nil
}

func (a *Agent) addTurnTrace(msg string, rep Reply) Reply {
	rep.Origin = replyOrigin(msg, rep)
	modelCalled := rep.ModelCalled || rep.Origin == origenModelo || rep.Input+rep.Output > 0
	contexto := rep.ContextTrace
	if contexto == "" {
		contexto = "último mensaje literal; sin fragmentos de historial/memoria inyectados"
	}
	motivo := "pregunta actual atendida por su origen declarado"
	if rep.Trace != "" {
		motivo = rep.Trace
	}
	trace := fmt.Sprintf("traza: ruta=%s; motivo=%s; recuerdo_explícito=%s; modelo_llamado=%s; contexto=%s; origen=%s; prompt_sha256=%s",
		rep.Route, motivo, siNo(explicitRecallRequest(msg)), siNo(modelCalled), contexto, rep.Origin, promptHash())
	a.pendingThoughts = append(a.pendingThoughts, trace)
	return rep
}

func siNo(v bool) string {
	if v {
		return "sí"
	}
	return "no"
}

var memoriaReferenteRe = regexp.MustCompile(`(?i)(eso|ese|esa|esto|ayer|anterior|mismo|misma|archivo|documento|tarea en curso|lo que te dije|lo que te conté|lo que te conte|según (mi|tu) nota|segun (mi|tu) nota|recuerda|recuerdas|memoria)`)

func memoriaPertinentePorPedidoOReferente(msg string) bool {
	return explicitRecallRequest(msg) || memoriaReferenteRe.MatchString(msg)
}

func compartenTema(a, b string) bool {
	ta := map[string]bool{}
	for _, w := range strings.Fields(normalizeChatTokens(a)) {
		if len([]rune(w)) > 3 {
			ta[w] = true
		}
	}
	for _, w := range strings.Fields(normalizeChatTokens(b)) {
		if len([]rune(w)) > 3 && ta[w] {
			return true
		}
	}
	return false
}
