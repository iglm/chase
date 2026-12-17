package agent

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

// Cálculo determinista de ventas (Ola 1, C01-016): «Fabio vende 81
// bultos de fríjol a 8 mil pesos cada bulto. Calcula el ingreso
// total en mil pesos y luego el 10% de comisión» caía al modelo,
// que a veces escribía la comisión con coma o redondeada y el
// criterio exacto (648 y 64.8) fallaba. Es aritmética pura con
// unidades declaradas: Go la resuelve a 0 tokens, ingreso y
// comisión en mil pesos y en pesos, con punto decimal.

var salesCalcRe = regexp.MustCompile(`(?i)vende\s+(\d+(?:[.,]\d+)?)\s+(\S+)(?:\s+de\s+[^.]+?)?\s+a\s+(\d+(?:[.,]\d+)?)\s+mil pesos cada`)
var salesCommissionRe = regexp.MustCompile(`(?i)(\d+(?:[.,]\d+)?)\s*%\s*de comisi`)

func salesCalcAnswer(msg string) (Reply, bool) {
	low := normLow(msg)
	if strings.ContainsAny(msg, ";\n") || swarmPrefixRe.MatchString(strings.TrimSpace(msg)) {
		return Reply{}, false
	}
	m := salesCalcRe.FindStringSubmatch(low)
	if m == nil || !strings.Contains(low, "ingreso") {
		return Reply{}, false
	}
	parse := func(s string) float64 {
		v, _ := strconv.ParseFloat(strings.Replace(s, ",", ".", 1), 64)
		return v
	}
	n, priceMil := parse(m[1]), parse(m[3])
	unit := m[2]
	incomeMil := n * priceMil
	lines := []string{
		fmt.Sprintf("Ingreso total: %s %s × %s mil pesos = %s mil pesos (%s pesos).",
			fmtChainNum(n), unit, fmtChainNum(priceMil), fmtChainNum(incomeMil), fmtChainNum(incomeMil*1000)),
	}
	if cm := salesCommissionRe.FindStringSubmatch(low); cm != nil {
		pct := parse(cm[1])
		commMil := incomeMil * pct / 100
		lines = append(lines, fmt.Sprintf("Comisión del %s%%: %s × %s%% = %s mil pesos (%s pesos).",
			fmtChainNum(pct), fmtChainNum(incomeMil), fmtChainNum(pct), fmtChainNum(commMil), fmtChainNum(commMil*1000)))
		lines = append(lines, fmt.Sprintf("Neto tras comisión: %s mil pesos.", fmtChainNum(incomeMil-commMil)))
	}
	text := "🧮 Venta calculada localmente en Go, a 0 tokens:\n" + strings.Join(lines, "\n")
	return Reply{Text: text, Route: "tool"}, true
}
