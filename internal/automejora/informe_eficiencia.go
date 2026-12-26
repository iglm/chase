package automejora

import (
	"fmt"
	"strings"
)

// FormatEfficiencyReport genera un informe conciso en Markdown con el total de
// llamadas registradas, las tasas de éxito por ruta y las candidatas de
// promoción determinista a 0 tokens obtenidas de u.Suggestions().
func FormatEfficiencyReport(u *UsageTracker) string {
	var b strings.Builder
	b.WriteString("## Informe de eficiencia\n\n")

	if u == nil {
		b.WriteString("- Total de llamadas: **0**\n\n")
		b.WriteString("Sin datos de uso registrados.\n")
		return b.String()
	}

	rates := u.RouteRates()
	suggs := u.Suggestions()

	u.mu.Lock()
	totalCalls := u.profile.TotalTurns
	u.mu.Unlock()

	sumRates := 0
	for _, r := range rates {
		sumRates += r.Total
	}
	if totalCalls < sumRates {
		totalCalls = sumRates
	}

	fmt.Fprintf(&b, "- Total de llamadas: **%d**\n\n", totalCalls)

	b.WriteString("### Tasa de éxito por ruta\n\n")
	if len(rates) == 0 {
		b.WriteString("Sin rutas registradas.\n")
	} else {
		b.WriteString("| Ruta | OK | Fallos | Total | Éxito |\n")
		b.WriteString("| --- | ---: | ---: | ---: | ---: |\n")
		for _, r := range rates {
			fmt.Fprintf(&b, "| `%s` | %d | %d | %d | %.1f%% |\n",
				r.Route, r.OK, r.Fail, r.Total, r.SuccessRate*100)
		}
	}

	b.WriteString("\n### Candidatas a promoción (0 tokens)\n\n")
	if len(suggs) == 0 {
		b.WriteString("Sin candidatas por ahora.\n")
	} else {
		for _, s := range suggs {
			label := s.Signature
			if label == "" {
				label = s.Sample
			}
			if label == "" {
				label = s.Key
			}
			if s.Route != "" {
				fmt.Fprintf(&b, "- `%s` (ruta: `%s`, %d veces): %s\n",
					label, s.Route, s.Count, s.Reason)
			} else {
				fmt.Fprintf(&b, "- `%s` (%d veces): %s\n",
					label, s.Count, s.Reason)
			}
		}
	}

	return b.String()
}
