// Package contextpack cosecha la idea de toon-format/toon (MIT):
// serializar datos tabulares de forma compacta para ahorrar tokens,
// sin copiar su código. Formato propio, legible y reversible en lo tabular.
package contextpack

import (
	"fmt"
	"sort"
	"strings"
)

// PackRows convierte filas homogéneas en cabecera + filas CSV-like,
// mucho más compacto que JSON repetido. Devuelve texto y ahorro estimado.
func PackRows(name string, rows []map[string]string) (string, int) {
	if len(rows) == 0 {
		return name + "[0]:\n", 0
	}
	keys := make([]string, 0, len(rows[0]))
	for k := range rows[0] {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	var b strings.Builder
	fmt.Fprintf(&b, "%s[%d]{%s}:\n", name, len(rows), strings.Join(keys, ","))
	jsonLen := 0
	for _, r := range rows {
		vals := make([]string, len(keys))
		for i, k := range keys {
			vals[i] = quote(r[k])
			jsonLen += len(k) + len(r[k]) + 6
		}
		b.WriteString("  " + strings.Join(vals, ",") + "\n")
	}
	return b.String(), jsonLen - b.Len()
}

func quote(s string) string {
	if strings.ContainsAny(s, ",\"\n") {
		return "\"" + strings.ReplaceAll(s, "\"", "\"\"") + "\""
	}
	return s
}

// EstimateTokens aproximación conservadora 4 caracteres/token.
func EstimateTokens(s string) int { return (len([]rune(s)) + 3) / 4 }
