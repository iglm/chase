package agent

// Detailed `status`, asked by Lucas 2026-12-15: API balance of
// the provider in use, tokens spent with the model, well detailed.
// The balance is queried live from the provider's own account
// endpoint when it has one (model.Balance, cached 60s, 0 model
// tokens); the token detail is measured from the local ledger
// (budget.Detail). Anything the provider does not expose is said
// plainly, never invented. No secrets, ever.

import (
	"fmt"
	"strings"
	"time"

	"github.com/iglm/chase/internal/budget"
	"github.com/iglm/chase/internal/buildinfo"
	"github.com/iglm/chase/internal/localmodel"
	"github.com/iglm/chase/internal/model"
	"github.com/iglm/chase/internal/tools"
)

func money(v float64, currency string) string {
	if currency == "" || currency == "USD" {
		return fmt.Sprintf("US$%.4f", v)
	}
	return fmt.Sprintf("%.4f %s", v, currency)
}

// balanceLine renders the live balance honestly in one line.
func balanceLine(bal model.Balance, lang string) string {
	note := bal.NoteES
	if lang != "" && lang != "es" {
		note = bal.NoteEN
	}
	if bal.Err != "" {
		if lang != "" && lang != "es" {
			return "could not query it (" + bal.Err + "); measured local spend below"
		}
		return "no pude consultarlo (" + bal.Err + "); el gasto medido local va abajo"
	}
	var parts []string
	if bal.RemainingUSD != nil {
		if lang != "" && lang != "es" {
			parts = append(parts, "remaining "+money(*bal.RemainingUSD, bal.Currency))
		} else {
			parts = append(parts, "quedan "+money(*bal.RemainingUSD, bal.Currency))
		}
	}
	if bal.UsedUSD != nil {
		if lang != "" && lang != "es" {
			parts = append(parts, "spent "+money(*bal.UsedUSD, bal.Currency))
		} else {
			parts = append(parts, "gastado "+money(*bal.UsedUSD, bal.Currency))
		}
	}
	if bal.LimitUSD != nil {
		if lang != "" && lang != "es" {
			parts = append(parts, "cap "+money(*bal.LimitUSD, bal.Currency))
		} else {
			parts = append(parts, "tope "+money(*bal.LimitUSD, bal.Currency))
		}
	}
	if bal.IsFreeTier {
		if lang != "" && lang != "es" {
			parts = append(parts, "free tier")
		} else {
			parts = append(parts, "tier gratis")
		}
	}
	if len(parts) == 0 {
		return note
	}
	return strings.Join(parts, " · ") + " (" + note + ")"
}

// detailedStatus is the full status: provider, models, live API
// balance, today's tokens by model, week/all-time totals, daily
// budget left, estimated cost when a rate is known, and the rest
// of the real state (memory, bridge, web, social, cron).
func (a *Agent) detailedStatus(lang string) string {
	en := lang != "" && lang != "es"
	var d budget.Detail
	if a.Ledger != nil {
		d, _ = a.Ledger.Detail(time.Now())
	}
	used := d.TodayTotalTokens()
	paras, terms := 0, 0
	turboIndexed, turboPacked, turboFloat := 0, 0, 0
	if a.Store != nil {
		paras, terms = a.Store.Stats()
		turboIndexed, _, turboPacked, turboFloat = a.Store.HybridStats()
	}
	bridge := a.Bridge != nil && a.Bridge.Enabled()
	shared := a.Shared != nil && a.Shared.Enabled()
	pct := 0.0
	if a.Limits.MaxPerDay > 0 {
		pct = 100 * float64(used) / float64(a.Limits.MaxPerDay)
	}
	left := a.Limits.MaxPerDay - used
	if left < 0 {
		left = 0
	}

	var b strings.Builder
	if en {
		fmt.Fprintf(&b, "🐶 Chase status\n• Version: %s\n• %s\n", buildinfo.Version, tools.CountLineEN())
	} else {
		fmt.Fprintf(&b, "🐶 Estado de Chase\n• Versión: %s\n• %s\n", buildinfo.Version, tools.CountLineES())
	}

	// Provider + models + live balance.
	var bal model.Balance
	if a.Client != nil && a.Client.Available() {
		if en {
			fmt.Fprintf(&b, "• Provider: %s\n• Daily model: %s", a.providerName(), a.Client.Snapshot().Cheap)
			if a.Client.Snapshot().Strong != "" {
				fmt.Fprintf(&b, " · Strong model: %s (only when asked)", a.Client.Snapshot().Strong)
			}
			b.WriteString("\n")
			if names := a.Client.ChainNames(); len(names) > 1 {
				fmt.Fprintf(&b, "• Automatic fallback: %s\n", strings.Join(names[1:], " → "))
			}
			if used := a.Client.LastSnapshot().Used; used != "" {
				fmt.Fprintf(&b, "• Last model that answered: %s\n", used)
			}
		} else {
			fmt.Fprintf(&b, "• Proveedor: %s\n• Modelo diario: %s vía %s", a.providerName(), a.Client.Snapshot().Cheap, a.providerName())
			if a.Client.Snapshot().Strong != "" {
				fmt.Fprintf(&b, " · Modelo fuerte: %s (solo si se pide)", a.Client.Snapshot().Strong)
			}
			b.WriteString("\n")
			if names := a.Client.ChainNames(); len(names) > 1 {
				fmt.Fprintf(&b, "• Respaldo automático: %s\n", strings.Join(names[1:], " → "))
			}
			if used := a.Client.LastSnapshot().Used; used != "" {
				fmt.Fprintf(&b, "• Último modelo que respondió: %s\n", used)
			}
		}
		if en {
			fmt.Fprintf(&b, "• Model source: %s\n", a.fuenteModeloLinea())
		} else {
			fmt.Fprintf(&b, "• %s\n", a.fuenteModeloLinea())
		}
		// Último fallo real del principal (p. ej. el HTTP 400 de
		// contexto del Qwen local): /status lo nombra, no lo
		// esconde tras el respaldo que respondió.
		if fb := a.Client.LastSnapshot().Fallback; fb != "" {
			if en {
				fmt.Fprintf(&b, "• Last primary failure: %s\n", fb)
			} else {
				fmt.Fprintf(&b, "• Último fallo del principal: %s\n", fb)
			}
		}
		// Auxiliary models by class (Hermes-style); local tools
		// first, aux only when local cannot do it.
		{
			var parts []string
			for _, slot := range a.Client.AuxModels() {
				if slot.Configured {
					m := slot.Model
					if slot.Auto {
						m += " (auto)"
					}
					parts = append(parts, string(slot.Class)+"="+m)
				}
			}
			if en {
				if len(parts) > 0 {
					fmt.Fprintf(&b, "• Auxiliary models: %s (local tools first)\n", strings.Join(parts, " · "))
				} else {
					b.WriteString("• Auxiliary models: none configured (/model auxiliares)\n")
				}
			} else {
				if len(parts) > 0 {
					fmt.Fprintf(&b, "• Modelos auxiliares: %s (herramientas locales primero)\n", strings.Join(parts, " · "))
				} else {
					b.WriteString("• Modelos auxiliares: ninguno configurado (/model auxiliares)\n")
				}
			}
		}
		// Modo híbrido y paquete auxiliar medido en disco
		// (M-627): el estado declara qué corre local, qué queda
		// en la API paga y qué auxiliares propios existen de
		// verdad, sin disfrazar el principal de auxiliar.
		if snap := a.Client.Snapshot(); snap.Hybrid {
			if en {
				fmt.Fprintf(&b, "• Hybrid mode: daily work on the local model at 0 cost; paid API %s as strong tier and first fallback\n", snap.APIModel)
			} else {
				fmt.Fprintf(&b, "• Modo híbrido: lo diario corre con el modelo local a 0 costo; tu API paga (%s) queda como modelo fuerte y primer respaldo\n", snap.APIModel)
			}
		}
		bal = a.Client.Balance()
		if en {
			fmt.Fprintf(&b, "• API balance: %s\n", balanceLine(bal, lang))
		} else {
			fmt.Fprintf(&b, "• Saldo API: %s\n", balanceLine(bal, lang))
		}
	} else if en {
		b.WriteString("• Model: not configured (deterministic + memory, 0 tokens)\n• API balance: no model configured\n")
	} else {
		b.WriteString("• Modelo: sin configurar (determinista + memoria, 0 tokens)\n• Saldo API: sin modelo configurado\n")
	}

	{
		var parts []string
		for _, it := range localmodel.AuxPackStatus(localModelDir()) {
			estado := "descargado"
			if !it.Present {
				estado = "sin descargar"
			}
			if en {
				if it.Present {
					estado = "downloaded"
				} else {
					estado = "not downloaded"
				}
			}
			parts = append(parts, fmt.Sprintf("%s=%s (%s)", it.Class, it.ModelID, estado))
		}
		if en {
			fmt.Fprintf(&b, "• Local auxiliary pack: %s\n", strings.Join(parts, " · "))
		} else {
			fmt.Fprintf(&b, "• Paquete auxiliar local: %s\n", strings.Join(parts, " · "))
		}
	}

	// Today's measured tokens, detailed.
	if en {
		fmt.Fprintf(&b, "• Tokens today: %d of %d (%.0f%%) · %d left of the daily budget\n",
			used, a.Limits.MaxPerDay, pct, left)
		fmt.Fprintf(&b, "  - Input %d · Output %d · Model calls %d\n", d.TodayInput, d.TodayOutput, d.TodayCalls)
		if d.TodayEstimatedIn+d.TodayEstimatedOut > 0 {
			fmt.Fprintf(&b, "  - Provider-reported %d · locally estimated %d (API reported no usage)\n",
				d.TodayProviderIn+d.TodayProviderOut, d.TodayEstimatedIn+d.TodayEstimatedOut)
		}
		fmt.Fprintf(&b, "  - Turns today: %d (%d at 0 tokens, %d with model", d.TodayTurns, d.TodayZeroTurns, d.TodayModelTurns)
		if d.TodayDelegatedTurns > 0 {
			fmt.Fprintf(&b, ", %d delegated", d.TodayDelegatedTurns)
		}
		b.WriteString(")\n")
	} else {
		fmt.Fprintf(&b, "• Tokens hoy: %d de %d (%.0f%%) · quedan %d del presupuesto diario\n",
			used, a.Limits.MaxPerDay, pct, left)
		fmt.Fprintf(&b, "  - Entrada %d · Salida %d · Llamadas al modelo %d\n", d.TodayInput, d.TodayOutput, d.TodayCalls)
		if d.TodayEstimatedIn+d.TodayEstimatedOut > 0 {
			fmt.Fprintf(&b, "  - Reportados por la API %d · estimados localmente %d (la API no reportó uso)\n",
				d.TodayProviderIn+d.TodayProviderOut, d.TodayEstimatedIn+d.TodayEstimatedOut)
		}
		fmt.Fprintf(&b, "  - Turnos hoy: %d (%d a 0 tokens, %d con modelo", d.TodayTurns, d.TodayZeroTurns, d.TodayModelTurns)
		if d.TodayDelegatedTurns > 0 {
			fmt.Fprintf(&b, ", %d delegados", d.TodayDelegatedTurns)
		}
		b.WriteString(")\n")
	}
	for _, m := range d.TodayByModel {
		if en {
			fmt.Fprintf(&b, "  - %s: %d tokens (%d in + %d out, %d calls)\n", m.Model, m.Total(), m.Input, m.Output, m.Calls)
		} else {
			fmt.Fprintf(&b, "  - %s: %d tokens (%d entrada + %d salida, %d llamadas)\n", m.Model, m.Total(), m.Input, m.Output, m.Calls)
		}
	}

	// Estimated cost of today, only with a real rate: the
	// provider-reported one (legacy /balance) or owner prices.
	if used > 0 {
		if bal.RateUSDPerMTok != nil {
			cost := float64(used) / 1e6 * *bal.RateUSDPerMTok
			if en {
				fmt.Fprintf(&b, "• Estimated cost today: US$%.6f (provider rate US$%.4f/Mtok for %s)\n", cost, *bal.RateUSDPerMTok, a.Client.Snapshot().Cheap)
			} else {
				fmt.Fprintf(&b, "• Costo estimado hoy: US$%.6f (tarifa del proveedor US$%.4f/Mtok para %s)\n", cost, *bal.RateUSDPerMTok, a.Client.Snapshot().Cheap)
			}
		} else if in, out, ok := budget.PricesFromEnv(); ok {
			cost := float64(d.TodayInput)/1e6*in + float64(d.TodayOutput)/1e6*out
			if en {
				fmt.Fprintf(&b, "• Estimated cost today: US$%.6f (your configured prices)\n", cost)
			} else {
				fmt.Fprintf(&b, "• Costo estimado hoy: US$%.6f (tus precios configurados)\n", cost)
			}
		}
	}

	// Week + all-time measured totals.
	if en {
		fmt.Fprintf(&b, "• Last 7 days: %d tokens (%d in + %d out, %d calls)\n", d.WeekInput+d.WeekOutput, d.WeekInput, d.WeekOutput, d.WeekCalls)
		fmt.Fprintf(&b, "• All recorded: %d tokens (%d in + %d out, %d calls)\n", d.AllInput+d.AllOutput, d.AllInput, d.AllOutput, d.AllCalls)
	} else {
		fmt.Fprintf(&b, "• Últimos 7 días: %d tokens (%d entrada + %d salida, %d llamadas)\n", d.WeekInput+d.WeekOutput, d.WeekInput, d.WeekOutput, d.WeekCalls)
		fmt.Fprintf(&b, "• Total registrado: %d tokens (%d entrada + %d salida, %d llamadas)\n", d.AllInput+d.AllOutput, d.AllInput, d.AllOutput, d.AllCalls)
	}
	if d.CorruptLines > 0 {
		if en {
			fmt.Fprintf(&b, "• Ledger: %d corrupt lines skipped, never counted\n", d.CorruptLines)
		} else {
			fmt.Fprintf(&b, "• Registro: %d líneas corruptas saltadas, nunca contadas\n", d.CorruptLines)
		}
	}

	gb := "apagado (100 % local)"
	if en {
		gb = "off (fully local)"
	}
	if bridge {
		if en {
			gb = "on (optional, read-only, local fallback)"
		} else {
			gb = "encendido (opcional, solo lectura, fallback local)"
		}
	}
	if shared {
		if en {
			gb += "; shared assignments on"
		} else {
			gb += "; encargos compartidos activos"
		}
	}
	if en {
		fmt.Fprintf(&b, "• Per turn: max %d in / %d out\n• Memory: %d paragraphs, %d terms; turbovec-companion hybrid index: %d paragraphs at 4-bit, %d bytes vs %d float32\n• GemBridge: %s\n• Web: %s\n• Social: %s\n• Cron jobs: %d",
			a.Limits.MaxInputPerTurn, a.Limits.MaxOutputPerTurn, paras, terms, turboIndexed, turboPacked, turboFloat, gb, a.webStatus("en"), a.socialStatus("en"), a.cronCount())
	} else {
		fmt.Fprintf(&b, "• Por turno: máx. %d entrada / %d salida\n• Memoria: %d párrafos, %d términos; índice híbrido turbovec-companion: %d párrafos a 4-bit, %d bytes vs %d en float32\n• GemBridge: %s\n• Web: %s\n• Social: %s\n• Trabajos cron: %d",
			a.Limits.MaxInputPerTurn, a.Limits.MaxOutputPerTurn, paras, terms, turboIndexed, turboPacked, turboFloat, gb, a.webStatus("es"), a.socialStatus("es"), a.cronCount())
	}
	return b.String()
}
