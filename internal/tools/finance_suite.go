package tools

import (
	"errors"
	"fmt"
	"math"
	"regexp"
	"strings"
)

type AmortizationRow struct {
	Period    int
	Payment   float64
	Interest  float64
	Principal float64
	Balance   float64
}

// BuildAmortizationSchedule genera tabla de amortización "frances" (cuota fija) o "aleman" (abono fijo a capital).
func BuildAmortizationSchedule(principal, periodicRate float64, periods int, system string) ([]AmortizationRow, float64, error) {
	if principal <= 0 || periods <= 0 {
		return nil, 0, errors.New("capital y períodos deben ser mayores a cero")
	}
	if periodicRate < 0 {
		return nil, 0, errors.New("la tasa periódica no puede ser negativa")
	}
	sys := strings.ToLower(strings.TrimSpace(system))
	rows := make([]AmortizationRow, 0, periods)
	bal := principal
	var totalInterest float64

	switch sys {
	case "aleman", "alemán":
		fixedPrincipal := principal / float64(periods)
		for t := 1; t <= periods; t++ {
			interest := bal * periodicRate
			pmt := fixedPrincipal + interest
			bal -= fixedPrincipal
			if bal < 1e-8 {
				bal = 0
			}
			totalInterest += interest
			rows = append(rows, AmortizationRow{
				Period: t, Payment: pmt, Interest: interest, Principal: fixedPrincipal, Balance: bal,
			})
		}
	default: // Sistema Francés (cuota fija)
		var pmt float64
		if periodicRate == 0 {
			pmt = principal / float64(periods)
		} else {
			pow := math.Pow(1+periodicRate, float64(periods))
			pmt = principal * (periodicRate * pow) / (pow - 1)
		}
		for t := 1; t <= periods; t++ {
			interest := bal * periodicRate
			amort := pmt - interest
			bal -= amort
			if bal < 1e-8 {
				bal = 0
			}
			totalInterest += interest
			rows = append(rows, AmortizationRow{
				Period: t, Payment: pmt, Interest: interest, Principal: amort, Balance: bal,
			})
		}
	}
	return rows, totalInterest, nil
}

// ConvertRate convierte entre tasas efectivas periódicas/anuales.
func ConvertRate(rate float64, periodsFrom, periodsTo float64) (float64, error) {
	if rate <= -1.0 {
		return 0, errors.New("la tasa no puede ser menor o igual a -100%")
	}
	if periodsFrom <= 0 || periodsTo <= 0 {
		return 0, errors.New("los períodos deben ser mayores a cero")
	}
	ea := math.Pow(1+rate, periodsFrom) - 1
	return math.Pow(1+ea, 1.0/periodsTo) - 1, nil
}

// ComputeNPV calcula el Valor Presente Neto dado rate (decimal) y flujos [CF0, CF1, ...].
func ComputeNPV(rate float64, flows []float64) (float64, error) {
	if rate <= -1.0 {
		return 0, errors.New("tasa de descuento inválida (<= -100%)")
	}
	if len(flows) == 0 {
		return 0, errors.New("se requieren flujos de caja")
	}
	var npv float64
	for t, cf := range flows {
		npv += cf / math.Pow(1+rate, float64(t))
	}
	return npv, nil
}

// SolveIRR calcula la TIR mediante Newton-Raphson con respaldo de bisección a tolerancia 1e-9.
func SolveIRR(flows []float64) (float64, error) {
	if len(flows) < 2 {
		return 0, errors.New("se requieren al menos 2 flujos (inversión inicial y retorno)")
	}
	hasPos, hasNeg := false, false
	for _, f := range flows {
		if f > 0 {
			hasPos = true
		}
		if f < 0 {
			hasNeg = true
		}
	}
	if !hasPos || !hasNeg {
		return 0, errors.New("los flujos deben tener al menos un valor negativo y uno positivo para que exista TIR real")
	}

	r := 0.10
	for iter := 0; iter < 100; iter++ {
		if r <= -0.999999 {
			break
		}
		var fVal, dfVal float64
		for t, cf := range flows {
			denom := math.Pow(1+r, float64(t))
			fVal += cf / denom
			if t > 0 {
				dfVal -= float64(t) * cf / (denom * (1 + r))
			}
		}
		if math.Abs(fVal) < 1e-9 {
			return r, nil
		}
		if math.Abs(dfVal) < 1e-14 {
			break
		}
		next := r - fVal/dfVal
		if math.Abs(next-r) < 1e-10 {
			return next, nil
		}
		r = next
	}

	lo, hi := -0.99, 10.0
	fLo, _ := ComputeNPV(lo, flows)
	fHi, _ := ComputeNPV(hi, flows)
	if fLo*fHi > 0 {
		return 0, errors.New("no converge a una TIR única en el rango [-99%, 1000%]")
	}
	for iter := 0; iter < 200; iter++ {
		mid := (lo + hi) / 2
		fMid, _ := ComputeNPV(mid, flows)
		if math.Abs(fMid) < 1e-9 || (hi-lo)/2 < 1e-10 {
			return mid, nil
		}
		if fLo*fMid <= 0 {
			hi = mid
		} else {
			lo = mid
			fLo = fMid
		}
	}
	return (lo + hi) / 2, nil
}

// ComputePayback calcula payback simple y descontado en períodos (retorna -1 si no recupera la inversión).
func ComputePayback(discountRate float64, flows []float64) (simple, discounted float64, err error) {
	if len(flows) < 2 || flows[0] >= 0 {
		return 0, 0, errors.New("el flujo inicial CF0 debe ser negativo (inversión)")
	}
	cumSimple := flows[0]
	cumDisc := flows[0]
	simple, discounted = -1, -1

	for t := 1; t < len(flows); t++ {
		cf := flows[t]
		if simple < 0 && cf > 0 {
			if cumSimple+cf >= 0 {
				simple = float64(t-1) + (-cumSimple / cf)
			}
		}
		cumSimple += cf

		dcf := cf / math.Pow(1+discountRate, float64(t))
		if discounted < 0 && dcf > 0 {
			if cumDisc+dcf >= 0 {
				discounted = float64(t-1) + (-cumDisc / dcf)
			}
		}
		cumDisc += dcf
	}
	return simple, discounted, nil
}

func ComputeMarginAndMarkup(cost, price float64) (marginPct, markupPct, profit float64, err error) {
	if cost <= 0 || price <= 0 {
		return 0, 0, 0, errors.New("costo y precio deben ser mayores a cero")
	}
	profit = price - cost
	marginPct = (profit / price) * 100.0
	markupPct = (profit / cost) * 100.0
	return marginPct, markupPct, profit, nil
}

func ComputeBreakEven(fixedCost, unitPrice, unitVarCost float64) (units, revenue float64, err error) {
	contrib := unitPrice - unitVarCost
	if contrib <= 0 {
		return 0, 0, errors.New("el precio de venta debe ser mayor al costo variable unitario")
	}
	units = fixedCost / contrib
	revenue = units * unitPrice
	return units, revenue, nil
}

func ComputeCAGR(beginVal, endVal, years float64) (float64, error) {
	if beginVal <= 0 || endVal <= 0 || years <= 0 {
		return 0, errors.New("valor inicial, final y años deben ser mayores a cero")
	}
	return math.Pow(endVal/beginVal, 1.0/years) - 1.0, nil
}

func detectRatePeriod(s string) (float64, string) {
	low := strings.ToLower(s)
	switch {
	case strings.Contains(low, "efectiva anual") || strings.Contains(low, "efectivo anual") || strings.Contains(low, " ea"):
		return 1, "Efectiva Anual (EA)"
	case strings.Contains(low, "mes vencido") || strings.Contains(low, "mensual") || strings.Contains(low, " mv"):
		return 12, "Mes Vencido (MV)"
	case strings.Contains(low, "trimestre vencido") || strings.Contains(low, "trimestral") || strings.Contains(low, " tv"):
		return 4, "Trimestre Vencido (TV)"
	case strings.Contains(low, "semestre vencido") || strings.Contains(low, "semestral") || strings.Contains(low, " sv"):
		return 2, "Semestre Vencido (SV)"
	case strings.Contains(low, "diari"):
		return 365, "Diaria (DV)"
	default:
		return 0, ""
	}
}

var reRateConv = regexp.MustCompile(`(?i)convierte\s+(\d+(?:[.,]\d+)?)\s*%?\s*(.+?)\s+a\s+(.+)`)

// reFinanceEval matches TIR/VPN/VAN/payback as whole words only:
// a substring match hijacked phrases like "partir la aplicación"
// (contains "tir") into the finance suite (real-test defect M-220).
var reFinanceEval = regexp.MustCompile(`\b(tir|vpn|van|payback)\b`)

func RunFinanceSuite(input string) (string, bool) {
	low := strings.ToLower(strings.TrimSpace(input))

	// 1. Conversión de tasas
	if m := reRateConv.FindStringSubmatch(input); len(m) == 4 {
		pFrom, nameFrom := detectRatePeriod(m[2])
		pTo, nameTo := detectRatePeriod(m[3])
		if pFrom > 0 && pTo > 0 {
			val, err := ParseFlexibleNumber(m[1])
			if err != nil {
				return "Tasa inválida: " + err.Error(), true
			}
			res, err := ConvertRate(val/100.0, pFrom, pTo)
			if err != nil {
				return "Error: " + err.Error(), true
			}
			ea := math.Pow(1+val/100.0, pFrom) - 1
			return fmt.Sprintf("Resultado — %s%% %s = %s%% %s\n• Desglose: Tasa Efectiva Anual (EA) equivalente = %s%%\n• Fórmula: (1 + %.6f)^(%g/%g) - 1",
				FormatFloatClean(val, 4), nameFrom, FormatFloatClean(res*100, 4), nameTo,
				FormatFloatClean(ea*100, 4), val/100.0, pFrom, pTo), true
		}
	}

	// 2. Tabla de amortización (francesa o alemana)
	if strings.Contains(low, "amortizaci") {
		nums := ExtractNumbers(input)
		if len(nums) < 3 {
			return "Indica capital, tasa periódica (%) y número de cuotas (ej: amortizacion francesa capital 10000000 tasa 1.5% en 12 cuotas).", true
		}
		sys := "frances"
		sysLabel := "Francés (cuota fija)"
		if strings.Contains(low, "aleman") || strings.Contains(low, "alemán") {
			sys = "aleman"
			sysLabel = "Alemán (abono fijo a capital)"
		}
		capital, ratePct, periods := nums[0], nums[1], int(math.Round(nums[2]))
		rows, totalInt, err := BuildAmortizationSchedule(capital, ratePct/100.0, periods, sys)
		if err != nil {
			return "Error: " + err.Error(), true
		}
		var b strings.Builder
		fmt.Fprintf(&b, "Resultado — Tabla de Amortización Sistema %s (Capital = %s | Tasa = %s%% | Plazo = %d):\n",
			sysLabel, FormatFloatClean(capital, 2), FormatFloatClean(ratePct, 4), periods)
		fmt.Fprintf(&b, "• Total intereses: %s | Total pagado: %s\n", FormatFloatClean(totalInt, 2), FormatFloatClean(capital+totalInt, 2))
		limit := len(rows)
		if limit > 6 {
			limit = 6
		}
		for i := 0; i < limit; i++ {
			r := rows[i]
			fmt.Fprintf(&b, "  Período %d: Cuota=%s | Capital=%s | Interés=%s | Saldo=%s\n",
				r.Period, FormatFloatClean(r.Payment, 2), FormatFloatClean(r.Principal, 2),
				FormatFloatClean(r.Interest, 2), FormatFloatClean(r.Balance, 2))
		}
		if len(rows) > 6 {
			last := rows[len(rows)-1]
			fmt.Fprintf(&b, "  ... Período %d (final): Cuota=%s | Capital=%s | Interés=%s | Saldo=%s\n",
				last.Period, FormatFloatClean(last.Payment, 2), FormatFloatClean(last.Principal, 2),
				FormatFloatClean(last.Interest, 2), FormatFloatClean(last.Balance, 2))
		}
		b.WriteString("• Fórmula: Cuota_francesa = P·[i(1+i)^n / ((1+i)^n - 1)]")
		return b.String(), true
	}

	// 3. TIR, VPN y Payback
	if reFinanceEval.MatchString(low) {
		nums := ExtractNumbers(input)
		if len(nums) < 3 {
			return "Para TIR/VPN/Payback indica tasa y flujos (ej: calcula tir y vpn al 10% de inversión -50000 y flujos 15000, 20000, 25000).", true
		}
		ratePct := nums[0]
		flows := nums[1:]
		npv, errNPV := ComputeNPV(ratePct/100.0, flows)
		irr, errIRR := SolveIRR(flows)
		pbSimple, pbDisc, errPB := ComputePayback(ratePct/100.0, flows)

		var b strings.Builder
		fmt.Fprintf(&b, "Resultado — Evaluación Financiera (tasa = %s%%, períodos = %d):\n", FormatFloatClean(ratePct, 2), len(flows)-1)
		if errNPV == nil {
			fmt.Fprintf(&b, "• VPN / VAN: %s\n", FormatFloatClean(npv, 2))
		}
		if errIRR == nil {
			fmt.Fprintf(&b, "• TIR: %s%% por período\n", FormatFloatClean(irr*100, 4))
		} else {
			fmt.Fprintf(&b, "• TIR: no calculable (%s)\n", errIRR.Error())
		}
		if errPB == nil {
			if pbSimple >= 0 {
				fmt.Fprintf(&b, "• Payback simple: %s períodos | Payback descontado: %s períodos\n",
					FormatFloatClean(pbSimple, 2), FormatFloatClean(pbDisc, 2))
			} else {
				b.WriteString("• Payback: la inversión no se recupera dentro del horizonte de flujos.\n")
			}
		}
		b.WriteString("• Fórmula: VPN = Σ CF_t / (1+r)^t | TIR: r tal que VPN(r) = 0")
		return b.String(), true
	}

	// 4. Punto de equilibrio
	if strings.Contains(low, "punto de equilibrio") {
		nums := ExtractNumbers(input)
		if len(nums) < 3 {
			return "Indica costos fijos, precio de venta unitario y costo variable unitario.", true
		}
		units, rev, err := ComputeBreakEven(nums[0], nums[1], nums[2])
		if err != nil {
			return "Error: " + err.Error(), true
		}
		return fmt.Sprintf("Resultado — Punto de Equilibrio: %s unidades (%s en ventas)\n• Desglose: Margen de contribución unitario = %s\n• Fórmula: PE_u = Costos_Fijos / (Precio_Unit - Costo_Var_Unit)",
			FormatFloatClean(units, 2), FormatFloatClean(rev, 2), FormatFloatClean(nums[1]-nums[2], 2)), true
	}

	// 5. Margen y Markup
	if strings.Contains(low, "margen") && strings.Contains(low, "markup") {
		nums := ExtractNumbers(input)
		if len(nums) < 2 {
			return "Indica costo y precio de venta (ej: costo 45000, precio 60000: dame margen y markup).", true
		}
		margin, markup, profit, err := ComputeMarginAndMarkup(nums[0], nums[1])
		if err != nil {
			return "Error: " + err.Error(), true
		}
		return fmt.Sprintf("Resultado — Margen: %s%% | Markup: %s%%\n• Desglose: Costo = %s | Precio = %s | Utilidad bruta = %s\n• Fórmulas: Margen = (P - C)/P | Markup = (P - C)/C",
			FormatFloatClean(margin, 2), FormatFloatClean(markup, 2),
			FormatFloatClean(nums[0], 2), FormatFloatClean(nums[1], 2), FormatFloatClean(profit, 2)), true
	}

	// 6. CAGR y ROI
	if strings.Contains(low, "cagr") || strings.Contains(low, "crecimiento anual compuesto") {
		nums := ExtractNumbers(input)
		if len(nums) < 3 {
			return "Indica valor inicial, valor final y años (ej: cagr de 10000 a 16105 en 5 años).", true
		}
		cagr, err := ComputeCAGR(nums[0], nums[1], nums[2])
		if err != nil {
			return "Error: " + err.Error(), true
		}
		roi := ((nums[1] - nums[0]) / nums[0]) * 100.0
		return fmt.Sprintf("Resultado — CAGR: %s%% anual (ROI acumulado: %s%%)\n• Fórmula: (Valor_Final / Valor_Inicial)^(1/n) - 1",
			FormatFloatClean(cagr*100, 4), FormatFloatClean(roi, 2)), true
	}

	return "", false
}
