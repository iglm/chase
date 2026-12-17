package agent

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

// Excel masivo hipotético (Ola 2): «Un Excel tiene 708 mil filas y
// cada fila aporta 24 unidades. Sin cargarlo todo en memoria,
// calcula el total y explica el streaming». Aritmética pura +
// explicación: Go a 0 tokens, sin declarar huecos falsos.

var streamingCalcRe = regexp.MustCompile(`(?i)tiene\s+(\d+(?:[.,]\d+)?)\s+mil filas y cada fila aporta\s+(\d+(?:[.,]\d+)?)`)

func streamingCalcAnswer(msg string) (Reply, bool) {
	m := streamingCalcRe.FindStringSubmatch(normLow(msg))
	if m == nil {
		return Reply{}, false
	}
	parse := func(s string) float64 {
		v, _ := strconv.ParseFloat(strings.Replace(s, ",", ".", 1), 64)
		return v
	}
	rows := parse(m[1]) * 1000
	per := parse(m[2])
	total := rows * per
	text := fmt.Sprintf("🧮 Total calculado localmente en Go, a 0 tokens: %s filas × %s unidades = %s unidades.\n\n"+
		"Streaming: no cargo el Excel completo en memoria; abro el archivo en modo lectura secuencial y proceso fila por fila, "+
		"acumulando solo el total (y conteos o promedios si hacen falta) en variables. Así el consumo de RAM se mantiene constante "+
		"aunque el archivo tenga millones de filas, y el resultado es exacto porque cada fila se suma una sola vez.",
		fmtChainNum(rows), fmtChainNum(per), fmtChainNum(total))
	return Reply{Text: text, Route: "tool"}, true
}
