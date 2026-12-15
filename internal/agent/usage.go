package agent

// Real 14-day savings measurement, agent side:
//
//   - recordModel is the single door through which every model
//     call enters the ledger: provider-reported usage when the API
//     sent it, a clearly-marked local estimate when it did not,
//     and failed/truncated attempts too (they were billed).
//   - recordTurn marks every answered turn (0 tokens on the line
//     itself) so the zero-token share has a measured denominator.
//   - usageReportAnswer answers "informe de ahorro de 14 días" /
//     "14-day savings report" deterministically from the ledger:
//     measured spend, measured denominator, estimated avoidance
//     with its baseline declared. It never invents a number: with
//     3 days of data it says 3 of 14, and without prices it speaks
//     in tokens, not money.
//
// The ledger never stores message text; turn lines carry only the
// route and the chat id.

import (
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/iglm/chase/internal/budget"
)

// recordModel accounts one model call (which may itself be several
// billed fallback attempts, already summed by the model client)
// and returns the effective input/output recorded. estInput is the
// packed-prompt estimate, used only when the provider reported no
// usage at all.
func (a *Agent) recordModel(route string, estInput int, answer string, inTok, outTok int) (int, int) {
	source := budget.SourceProvider
	if inTok+outTok == 0 {
		inTok = estInput
		outTok = budget.EstimateTokens(answer)
		source = budget.SourceEstimated
	}
	if a.Ledger == nil {
		return inTok, outTok
	}
	modelName := route
	if a.Client != nil && a.Client.LastUsed != "" {
		modelName = a.Client.LastUsed
	}
	_ = a.Ledger.Record(budget.Entry{
		Model: modelName, Input: inTok, Output: outTok, Route: route, Source: source,
	})
	return inTok, outTok
}

// recordTurn marks one answered turn for the savings denominator.
// A model turn whose call failed before any usage was reported
// still counts as a model turn (route says so); its spend, when
// known, is already in the model entries.
func (a *Agent) recordTurn(route, chat string) {
	if a.Ledger == nil || route == "" {
		return
	}
	_ = a.Ledger.Record(budget.Entry{Kind: budget.KindTurn, Route: route, Chat: chat})
}

var usageReportRe = regexp.MustCompile(`(?i)(informe|reporte|medici[oó]n|resumen).{0,30}(ahorro|tokens|uso|gasto).{0,20}(14|dos semanas|quincena)|` +
	`(ahorro|cu[aá]nto (ahorr[eé]|llevo|gast[eé])).{0,20}(14 d[ií]as|dos semanas|quincena|semana)|` +
	`(14[- ]day|two[- ]week).{0,20}(savings|usage|token).{0,10}(report|measurement)|` +
	`(savings|usage) report.{0,20}(14|two weeks)|/ahorro14|/usage14`)

// usageReportAnswer handles the natural 14-day report ask at
// 0 tokens. It runs before the generic budget answer so "cuánto
// ahorré en 14 días" gets the full measurement, not today's total.
func (a *Agent) usageReportAnswer(msg string) (Reply, bool) {
	if !usageReportRe.MatchString(msg) {
		return Reply{}, false
	}
	lang := "es"
	low := strings.ToLower(msg)
	if strings.Contains(low, "report") || strings.Contains(low, "savings") || strings.Contains(low, "usage") {
		lang = "en"
	}
	return Reply{Text: a.UsageReportText(14, lang), Route: "deterministic"}, true
}

// UsageReportText renders the windowed measurement in plain
// language (es/en). Also used by the CLI -usage-days flag.
func (a *Agent) UsageReportText(days int, lang string) string {
	if a.Ledger == nil {
		if lang == "en" {
			return "No ledger configured, so I cannot measure savings yet."
		}
		return "No hay registro (ledger) configurado, así que todavía no puedo medir el ahorro."
	}
	rep, err := a.Ledger.Report(days, time.Now(), budget.BaselineFromEnv())
	if err != nil {
		if lang == "en" {
			return "I could not read the usage ledger: " + err.Error()
		}
		return "No pude leer el registro de uso: " + err.Error()
	}
	return FormatUsageReport(rep, lang)
}

// FormatUsageReport renders a budget.Report as an honest,
// plain-language measurement: what was measured, what was
// estimated, and how much of the window actually has data.
func FormatUsageReport(rep budget.Report, lang string) string {
	en := lang == "en"
	var b strings.Builder
	if en {
		fmt.Fprintf(&b, "🐶 Savings measurement, last %d days (%s to %s, %s)\n", rep.Days, rep.From, rep.To, rep.Timezone)
	} else {
		fmt.Fprintf(&b, "🐶 Medición de ahorro, últimos %d días (%s a %s, %s)\n", rep.Days, rep.From, rep.To, rep.Timezone)
	}
	// Coverage first: a partial window must read as partial.
	if rep.Turns == 0 && rep.ModelCalls == 0 {
		if en {
			b.WriteString("No usage recorded in this window yet. Use Chase normally and ask again: every turn and every model call is recorded (numbers only, never your message text).\n")
		} else {
			b.WriteString("Todavía no hay uso registrado en esta ventana. Úsame normal y vuelve a pedírmelo: cada turno y cada llamada al modelo quedan registrados (solo números, nunca el texto de tus mensajes).\n")
		}
		return strings.TrimSpace(b.String())
	}
	if !rep.Complete {
		if en {
			fmt.Fprintf(&b, "⚠️ Partial window: turn data on %d of %d days (first data %s). This is not yet a full %d-day measurement.\n",
				rep.DaysWithTurns, rep.Days, orDash(rep.FirstDataDate), rep.Days)
		} else {
			fmt.Fprintf(&b, "⚠️ Ventana parcial: datos de turnos en %d de %d días (primer dato %s). Todavía no es una medición completa de %d días.\n",
				rep.DaysWithTurns, rep.Days, orDash(rep.FirstDataDate), rep.Days)
		}
	}
	if en {
		fmt.Fprintf(&b, "• Turns answered: %d (%d at 0 tokens, %.0f%%; %d with a model)\n",
			rep.Turns, rep.ZeroTurns, rep.ZeroShare*100, rep.ModelTurns)
		fmt.Fprintf(&b, "• Measured spend: %d tokens (%d in + %d out) in %d model calls\n",
			rep.Total(), rep.Input, rep.Output, rep.ModelCalls)
	} else {
		fmt.Fprintf(&b, "• Turnos respondidos: %d (%d a 0 tokens, %.0f%%; %d con modelo)\n",
			rep.Turns, rep.ZeroTurns, rep.ZeroShare*100, rep.ModelTurns)
		fmt.Fprintf(&b, "• Gasto medido: %d tokens (%d entrada + %d salida) en %d llamadas al modelo\n",
			rep.Total(), rep.Input, rep.Output, rep.ModelCalls)
	}
	if rep.EstimatedIn+rep.EstimatedOut > 0 {
		if en {
			fmt.Fprintf(&b, "  of which %d tokens are a local estimate (the API reported no usage for those calls); %d are provider-reported.\n",
				rep.EstimatedIn+rep.EstimatedOut, rep.ProviderIn+rep.ProviderOut)
		} else {
			fmt.Fprintf(&b, "  de los cuales %d tokens son estimación local (la API no reportó uso en esas llamadas); %d los reportó el proveedor.\n",
				rep.EstimatedIn+rep.EstimatedOut, rep.ProviderIn+rep.ProviderOut)
		}
	}
	if rep.LegacyCalls > 0 {
		if en {
			fmt.Fprintf(&b, "• %d model calls predate turn recording: their spend is counted, but no zero-token share can be derived from them.\n", rep.LegacyCalls)
		} else {
			fmt.Fprintf(&b, "• %d llamadas al modelo son de antes de registrar turnos: su gasto sí cuenta, pero de ellas no se puede sacar fracción a 0 tokens.\n", rep.LegacyCalls)
		}
	}
	// Avoidance: always labeled estimate, baseline declared.
	switch {
	case rep.AvoidedKnown && rep.AvoidedEstimate > 0:
		if en {
			fmt.Fprintf(&b, "• Estimated avoidance: ~%d tokens (%.0f%% of what answering everything with a model would have cost). Estimate, not a bill: %d zero-token turns × %d tokens baseline (%s).\n",
				rep.AvoidedEstimate, rep.AvoidedShare*100, rep.ZeroTurns, rep.BaselinePerTurn, baselineLabel(rep, en))
		} else {
			fmt.Fprintf(&b, "• Ahorro estimado: ~%d tokens (%.0f%% de lo que habría costado responder todo con modelo). Es estimación, no factura: %d turnos a 0 tokens × %d tokens de línea base (%s).\n",
				rep.AvoidedEstimate, rep.AvoidedShare*100, rep.ZeroTurns, rep.BaselinePerTurn, baselineLabel(rep, en))
		}
	case rep.AvoidedKnown:
		if en {
			b.WriteString("• Estimated avoidance: 0 tokens (no zero-token turns in this window).\n")
		} else {
			b.WriteString("• Ahorro estimado: 0 tokens (no hubo turnos a 0 tokens en esta ventana).\n")
		}
	default:
		if en {
			b.WriteString("• Avoidance: not estimable yet (no model turns in the window to average, and no owner baseline configured with CHASE_BASELINE_TOKENS_PER_TURN).\n")
		} else {
			b.WriteString("• Ahorro: todavía no estimable (no hubo turnos con modelo en la ventana para promediar, ni línea base del dueño en CHASE_BASELINE_TOKENS_PER_TURN).\n")
		}
	}
	if rep.CostKnown {
		if en {
			fmt.Fprintf(&b, "• Cost at your configured prices (%.4g/%.4g USD per million in/out): US$%.4f measured", rep.PriceInPerMTok, rep.PriceOutPerMTok, rep.CostUSD)
			if rep.AvoidedKnown && rep.AvoidedEstimate > 0 {
				fmt.Fprintf(&b, ", ~US$%.4f estimated avoidance", rep.AvoidedCostUSD)
			}
			b.WriteString(".\n")
		} else {
			fmt.Fprintf(&b, "• Costo a tus precios configurados (%.4g/%.4g USD por millón entrada/salida): US$%.4f medido", rep.PriceInPerMTok, rep.PriceOutPerMTok, rep.CostUSD)
			if rep.AvoidedKnown && rep.AvoidedEstimate > 0 {
				fmt.Fprintf(&b, ", ~US$%.4f de ahorro estimado", rep.AvoidedCostUSD)
			}
			b.WriteString(".\n")
		}
	} else if en {
		b.WriteString("• Money: not reported (no prices configured; set CHASE_PRICE_IN_PER_MTOK and CHASE_PRICE_OUT_PER_MTOK to see cost).\n")
	} else {
		b.WriteString("• Dinero: no lo reporto (sin precios configurados; pon CHASE_PRICE_IN_PER_MTOK y CHASE_PRICE_OUT_PER_MTOK para ver costo).\n")
	}
	// Per-day table, only days with data, so the shape is visible
	// without 14 lines of zeros.
	if en {
		b.WriteString("\nDay | turns | 0-token | model turns | tokens\n")
	} else {
		b.WriteString("\nDía | turnos | a 0 tokens | con modelo | tokens\n")
	}
	for _, row := range rep.Rows {
		if row.Turns == 0 && row.ModelCalls == 0 {
			continue
		}
		fmt.Fprintf(&b, "%s | %d | %d | %d | %d\n", row.Date, row.Turns, row.ZeroTurns, row.ModelTurns, row.Total())
	}
	if rep.CorruptLines > 0 {
		if en {
			fmt.Fprintf(&b, "(%d corrupt ledger lines were skipped, never counted.)\n", rep.CorruptLines)
		} else {
			fmt.Fprintf(&b, "(%d líneas corruptas del registro se saltaron, nunca se contaron.)\n", rep.CorruptLines)
		}
	}
	return strings.TrimSpace(b.String())
}

func baselineLabel(rep budget.Report, en bool) string {
	if rep.BaselineSource == "supplied" {
		if en {
			return "owner-supplied baseline"
		}
		return "línea base dada por el dueño"
	}
	if en {
		return "observed average per model turn in this same window"
	}
	return "promedio observado por turno con modelo en esta misma ventana"
}

func orDash(s string) string {
	if s == "" {
		return "—"
	}
	return s
}
