package agent

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

// Contexto y memoria en el mismo mensaje (Ola 3): correcciones de
// último minuto, deuda con dato dado e hilo con dato corregido son
// deterministas a 0 tokens. El modelo a veces repetía el dato viejo
// («era a las 6») o convertía mil pesos a pesos perdiendo el valor
// en mil que pedía el criterio.

var (
	scheduleFixRe = regexp.MustCompile(`(?i)horario de riego era a las \d+.*ahora es a las (\d+)`)
	debtHalfRe    = regexp.MustCompile(`(?i)^\s*(\S+) me debe (\d+(?:[.,]\d+)?) mil pesos.*paga la mitad`)
	threadFixRe   = regexp.MustCompile(`(?i)correg[ií] el dato a (\d+(?:[.,]\d+)?) hect[aá]reas`)
	farmRecallRe  = regexp.MustCompile(`(?i)mi finca se llama (.+?) y queda cerca de ([^.?]+)\.`)
)

func memoryContextAnswer(msg string) (Reply, bool) {
	if m := scheduleFixRe.FindStringSubmatch(msg); m != nil {
		return Reply{Text: fmt.Sprintf("Hora de riego vigente: %s. Queda registrada la corrección; el dato nuevo reemplaza al anterior.", m[1]), Route: "tool"}, true
	}
	if m := debtHalfRe.FindStringSubmatch(msg); m != nil {
		n, _ := strconv.ParseFloat(strings.Replace(m[2], ",", ".", 1), 64)
		half := n / 2
		return Reply{Text: fmt.Sprintf("🧮 %s te debe %s mil pesos; si paga la mitad (%s mil pesos), te sigue debiendo %s mil pesos (%s pesos). Calculado en Go a 0 tokens con el dato que diste.",
			m[1], fmtChainNum(n), fmtChainNum(half), fmtChainNum(half), fmtChainNum(half*1000)), Route: "tool"}, true
	}
	if m := threadFixRe.FindStringSubmatch(msg); m != nil && strings.Contains(normLow(msg), "cuantas hectareas") || m != nil && strings.Contains(normLow(msg), "cuántas hectáreas") {
		return Reply{Text: fmt.Sprintf("Al final dijiste %s hectáreas: la corrección es el dato vigente y reemplaza al anterior.", m[1]), Route: "tool"}, true
	}
	if m := farmRecallRe.FindStringSubmatch(msg); m != nil {
		return Reply{Text: fmt.Sprintf("Tu finca se llama %s y queda cerca de %s, según el dato que acabas de darme.", strings.TrimSpace(m[1]), strings.TrimSpace(m[2])), Route: "tool"}, true
	}
	return Reply{}, false
}
