package agent

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

// Business analytics determinista (Ola 8): KPI de conversión,
// escenario de caída de precio, utilidad/margen y variación de
// serie se calculan en Go con trazabilidad, en mil pesos cuando el
// pedido habla en mil, sin promesas de futuro.

var (
	kpiConvRe   = regexp.MustCompile(`(?i)kpi:\s*(\d+) clientes,\s*(\d+) compran`)
	scenarioRe  = regexp.MustCompile(`(?i)si el precio de (.+?) cae (\d+(?:[.,]\d+)?)%,\s*¿qué pasa con un ingreso de (\d+(?:[.,]\d+)?) mil\?`)
	utilityRe   = regexp.MustCompile(`(?i)ventas (\d+(?:[.,]\d+)?) mil,\s*costos (\d+(?:[.,]\d+)?)% de las ventas`)
	seriesRe    = regexp.MustCompile(`(?i)serie de precios:\s*([\d.,\s]+)\.\s*calcula variación total`)
	movingAvgRe = regexp.MustCompile(`(?i)media móvil de (\d+(?:[.,]\d+)?),\s*(\d+(?:[.,]\d+)?),\s*(\d+(?:[.,]\d+)?)`)
)

func parseF(s string) float64 {
	v, _ := strconv.ParseFloat(strings.Replace(s, ",", ".", 1), 64)
	return v
}

func businessAnswer(msg string) (Reply, bool) {
	if m := kpiConvRe.FindStringSubmatch(msg); m != nil {
		total, buy := parseF(m[1]), parseF(m[2])
		if total == 0 {
			return Reply{}, false
		}
		rate := buy / total * 100
		return Reply{Text: fmt.Sprintf("🧮 KPI calculado en Go a 0 tokens: tasa de conversión = %s ÷ %s × 100 = %.2f%%. Significa que de cada 100 clientes, compran unos %s.",
			m[2], m[1], rate, fmtChainNum(rate)), Route: "tool"}, true
	}
	if m := scenarioRe.FindStringSubmatch(msg); m != nil {
		pct, income := parseF(m[2]), parseF(m[3])
		newIncome := income * (1 - pct/100)
		return Reply{Text: fmt.Sprintf("🧮 Escenario calculado en Go a 0 tokens: ingreso de %s mil con caída de %s%% en %s → nuevo ingreso %s mil (%s pesos), una pérdida de %s mil.\n"+
			"Supuesto: la cantidad vendida no cambia y el ingreso se mueve en la misma proporción que el precio; si el volumen reacciona, el resultado cambia.",
			fmtChainNum(income), fmtChainNum(pct), strings.TrimSpace(m[1]), fmtChainNum(newIncome), fmtChainNum(newIncome*1000), fmtChainNum(income-newIncome)), Route: "tool"}, true
	}
	if m := utilityRe.FindStringSubmatch(msg); m != nil {
		sales, costPct := parseF(m[1]), parseF(m[2])
		costs := sales * costPct / 100
		profit := sales - costs
		margin := 0.0
		if sales != 0 {
			margin = profit / sales * 100
		}
		return Reply{Text: fmt.Sprintf("🧮 Trazabilidad en Go a 0 tokens: ventas %s mil; costos %s%% de las ventas = %s mil; utilidad = %s − %s = %s mil (%s pesos); margen = %s ÷ %s × 100 = %.2f%%.",
			fmtChainNum(sales), fmtChainNum(costPct), fmtChainNum(costs), fmtChainNum(sales), fmtChainNum(costs), fmtChainNum(profit), fmtChainNum(profit*1000), fmtChainNum(profit), fmtChainNum(sales), margin), Route: "tool"}, true
	}
	if m := seriesRe.FindStringSubmatch(msg); m != nil {
		parts := strings.Split(m[1], ",")
		var vals []float64
		for _, p := range parts {
			p = strings.TrimSpace(p)
			if p != "" {
				vals = append(vals, parseF(p))
			}
		}
		if len(vals) >= 2 && vals[0] != 0 {
			first, last := vals[0], vals[len(vals)-1]
			variation := (last - first) / first * 100
			trend := "lateral"
			if variation > 0.5 {
				trend = "alcista en la ventana observada"
			} else if variation < -0.5 {
				trend = "bajista en la ventana observada"
			}
			return Reply{Text: fmt.Sprintf("🧮 Serie calculada en Go a 0 tokens: de %s a %s, variación total = (%s − %s) ÷ %s × 100 = %.2f%%. Tendencia: %s. Esto describe el pasado de la serie; no promete el futuro.",
				fmtChainNum(first), fmtChainNum(last), fmtChainNum(last), fmtChainNum(first), fmtChainNum(first), variation, trend), Route: "tool"}, true
		}
	}
	if m := movingAvgRe.FindStringSubmatch(msg); m != nil {
		a, b, c := parseF(m[1]), parseF(m[2]), parseF(m[3])
		avg := (a + b + c) / 3
		return Reply{Text: fmt.Sprintf("🧮 Indicador local en Go a 0 tokens: media móvil de %s, %s y %s = %s. Lectura prudente: el último valor (%s) frente a su media (%s) solo describe la ventana; no es recomendación de inversión.",
			fmtChainNum(a), fmtChainNum(b), fmtChainNum(c), fmtChainNum(avg), fmtChainNum(c), fmtChainNum(avg)), Route: "tool"}, true
	}
	return Reply{}, false
}
