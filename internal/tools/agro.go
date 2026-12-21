package tools

import (
	"fmt"
	"math"
	"regexp"
	"strings"
)

// Percentages, interest, planting density, fertilizer dose, rule of
// three and averages. These are the everyday farm-and-money sums
// that should never cost a model call or come back hallucinated.

var (
	// 15% de 200 / 15% of 200 / 15 por ciento de 200
	percentOfRe = regexp.MustCompile(`(` + numberPattern + `)\s*(?:%|por ciento|percent)\s+(?:de|of)\s+(` + numberPattern + `)`)
	// qué porcentaje es 30 de 200 / what percent is 30 of 200
	whatPercentRe = regexp.MustCompile(`(?:que porcentaje es|what percent(?:age)? is)\s+(` + numberPattern + `)\s+(?:de|of)\s+(` + numberPattern + `)`)
	// 200 con 15% de descuento / descuento del 15% a 200 / 15% off 200
	discountRe  = regexp.MustCompile(`(` + numberPattern + `)\s+con\s+(?:un\s+)?(` + numberPattern + `)\s*(?:%|por ciento)\s+de descuento`)
	discountRe2 = regexp.MustCompile(`descuento\s+(?:del\s+|de\s+)?(` + numberPattern + `)\s*(?:%|por ciento)\s+(?:a|sobre)\s+(` + numberPattern + `)`)
	// aumenta 200 en 15% / 200 más el 15% / increase 200 by 15%
	increaseRe  = regexp.MustCompile(`(?:aumenta|incrementa|increase)\s+(` + numberPattern + `)\s+(?:en|by)\s+(?:un\s+)?(` + numberPattern + `)\s*(?:%|por ciento|percent)`)
	increaseRe2 = regexp.MustCompile(`(` + numberPattern + `)\s+mas\s+(?:el\s+)?(` + numberPattern + `)\s*(?:%|por ciento)`)
)

func tryPercent(orig, folded string) (string, bool) {
	if m := whatPercentRe.FindStringSubmatch(folded); m != nil {
		part, _ := parseNumber(m[1])
		total, _ := parseNumber(m[2])
		if total == 0 {
			return "No se puede sacar porcentaje sobre cero.", true
		}
		pct := part / total * 100
		if !isFinite(pct) {
			return nonFiniteMsg, true
		}
		return fmt.Sprintf("%s es el %s%% de %s.",
			formatNumber(part), formatNumber(roundTo(pct, 4)), formatNumber(total)), true
	}
	if m := discountRe.FindStringSubmatch(folded); m != nil {
		base, _ := parseNumber(m[1])
		pct, _ := parseNumber(m[2])
		return discountAnswer(base, pct), true
	}
	if m := discountRe2.FindStringSubmatch(folded); m != nil {
		pct, _ := parseNumber(m[1])
		base, _ := parseNumber(m[2])
		return discountAnswer(base, pct), true
	}
	if m := increaseRe.FindStringSubmatch(folded); m != nil {
		base, _ := parseNumber(m[1])
		pct, _ := parseNumber(m[2])
		return increaseAnswer(base, pct), true
	}
	if m := increaseRe2.FindStringSubmatch(folded); m != nil {
		base, _ := parseNumber(m[1])
		pct, _ := parseNumber(m[2])
		return increaseAnswer(base, pct), true
	}
	if m := percentOfRe.FindStringSubmatch(folded); m != nil {
		// Interest phrasing ("12% anual") is claimed earlier by
		// tryInterest; a bare "% de" here is a plain percentage.
		pct, _ := parseNumber(m[1])
		base, _ := parseNumber(m[2])
		result := base * pct / 100
		if !isFinite(result) {
			return nonFiniteMsg, true
		}
		return fmt.Sprintf("El %s%% de %s es %s.",
			formatNumber(pct), formatNumber(base),
			formatNumber(roundTo(result, 6))), true
	}
	return "", false
}

func discountAnswer(base, pct float64) string {
	off := base * pct / 100
	if !isFinite(off) || !isFinite(base-off) {
		return nonFiniteMsg
	}
	return fmt.Sprintf("%s con %s%% de descuento queda en %s (descuento de %s).",
		formatNumber(base), formatNumber(pct),
		formatNumber(roundTo(base-off, 2)), formatNumber(roundTo(off, 2)))
}

func increaseAnswer(base, pct float64) string {
	up := base * pct / 100
	if !isFinite(up) || !isFinite(base+up) {
		return nonFiniteMsg
	}
	return fmt.Sprintf("%s aumentado en %s%% queda en %s (aumento de %s).",
		formatNumber(base), formatNumber(pct),
		formatNumber(roundTo(base+up, 2)), formatNumber(roundTo(up, 2)))
}

// tryInterest handles "interés simple/compuesto de CAPITAL al TASA%
// anual por N años/meses" (EN: "simple/compound interest on CAPITAL
// at RATE% for N years/months"). The rate is annual unless the text
// says "mensual", in which case it is converted to an annual rate
// for compound and used directly per month for simple.
func tryInterest(orig, folded string) (string, bool) {
	compound := strings.Contains(folded, "interes compuesto") ||
		strings.Contains(folded, "compound interest")
	simple := strings.Contains(folded, "interes simple") ||
		strings.Contains(folded, "simple interest")
	if !compound && !simple {
		return "", false
	}
	nums := numbersIn(folded)
	if len(nums) < 3 {
		return "Para el interés necesito capital, tasa y plazo. Ejemplo: «interés simple de 1000000 al 12% anual por 2 años».", true
	}
	capital, ratePct, term := nums[0], nums[1], nums[2]
	if capital < 0 || ratePct < 0 || term < 0 {
		return "Capital, tasa y plazo deben ser números positivos.", true
	}
	years := term
	termLabel := fmt.Sprintf("%s años", formatNumber(term))
	if strings.Contains(folded, "mes") || strings.Contains(folded, "month") {
		years = term / 12
		termLabel = fmt.Sprintf("%s meses", formatNumber(term))
	}
	annualRate := ratePct / 100
	rateLabel := fmt.Sprintf("%s%% anual", formatNumber(ratePct))
	if strings.Contains(folded, "mensual") || strings.Contains(folded, "monthly") {
		rateLabel = fmt.Sprintf("%s%% mensual", formatNumber(ratePct))
		if compound {
			annualRate = math.Pow(1+ratePct/100, 12) - 1
		} else {
			annualRate = ratePct / 100 * 12
		}
	}
	var total float64
	kind := "simple"
	if compound {
		kind = "compuesto"
		total = capital * math.Pow(1+annualRate, years)
	} else {
		total = capital * (1 + annualRate*years)
	}
	if !isFinite(annualRate) || !isFinite(total) || !isFinite(total-capital) {
		return nonFiniteMsg, true
	}
	return fmt.Sprintf("Interés %s: capital %s al %s por %s → interés %s, total %s.",
		kind, formatNumber(capital), rateLabel, termLabel,
		formatNumber(roundTo(total-capital, 2)), formatNumber(roundTo(total, 2))), true
}

var (
	// 1,5 x 1 m / 1.5 por 1 / 2x2
	spacingRe = regexp.MustCompile(`(` + unsignedNumberPattern + `)\s*(?:x|por)\s*(` + unsignedNumberPattern + `)`)
	// distancia entre surcos 1,5 ... entre plantas 1
	surcoRe  = regexp.MustCompile(`(?:surcos?|hileras?|rows?)\D{0,20}?(` + unsignedNumberPattern + `)`)
	plantaRe = regexp.MustCompile(`(?:plantas?|sitios?|plants?)\D{0,20}?(` + unsignedNumberPattern + `)`)
	// "1,5 m entre surcos y 1 m entre plantas": number first.
	surcoBeforeRe  = regexp.MustCompile(`(` + unsignedNumberPattern + `)\s*m?\s*entre\s+(?:surcos?|hileras?)`)
	plantaBeforeRe = regexp.MustCompile(`(` + unsignedNumberPattern + `)\s*m?\s*entre\s+(?:plantas?|sitios?)`)
	// dosis 200 kg/ha en 2 hectáreas / para 3 ha, bultos de 50 kg
	doseRe     = regexp.MustCompile(`(` + unsignedNumberPattern + `)\s*(?:kg\s*/\s*ha|kilos?\s+por\s+hectareas?)`)
	areaRe     = regexp.MustCompile(`(?:en|para|de)\s+(` + unsignedNumberPattern + `)\s*(?:ha|hectareas?)\b`)
	bultoRe    = regexp.MustCompile(`bultos?\s+de\s+(` + unsignedNumberPattern + `)\s*kg`)
	densityRe  = regexp.MustCompile(`(` + unsignedNumberPattern + `)\s*plantas?\s*/\s*ha`)
	gramsPerRe = regexp.MustCompile(`(` + unsignedNumberPattern + `)\s*g\s*/\s*planta`)

	// Symbolic dose/density units: their presence alone (even with
	// no number yet, "dosis en kg/ha") is tool intent.
	agroUnitRe = regexp.MustCompile(`(?:kg\s*/\s*ha|g\s*/\s*planta|plantas?\s*/\s*ha)`)
	// Advice-seeking phrasing. A recommendation question belongs to
	// the model, not to a deterministic calculator, unless it also
	// carries a computable pattern (see tryAgro).
	agroAdviceRe = regexp.MustCompile(`\b(?:recomiendas|recomienda|recomendar|recomendada|recomendado|recomendacion|sugieres|sugiere|aconsejas|aconseja|conviene|deberia|debo|que fertilizante|cual fertilizante|que dosis|cual dosis|que densidad|cual densidad|como fertilizar|what fertilizer|which fertilizer|what dose|which dose)\b`)
)

// tryAgro handles planting density and fertilizer dose.
//
// It only claims a message that carries numbers or symbolic units
// to compute with. A bare keyword ("dosis de fertilizante",
// "densidad de siembra") or a recommendation question ("¿qué
// fertilizante me recomiendas para café?", "¿cuál dosis
// recomiendas en 2 hectáreas?") falls through to the model: the
// old behavior answered those with a missing-data lecture and
// stole the question. An advice question that DOES carry a
// computable pattern ("¿qué densidad da 1,5 x 1 m?", "dosis
// recomendada de 200 kg/ha en 2 hectáreas, ¿cuántos bultos?")
// still computes, and a numeric but incomplete attempt ("dosis
// 200 en 2 hectáreas", no kg/ha) still gets the helpful error.
func tryAgro(orig, folded string) (string, bool) {
	isDensity := strings.Contains(folded, "densidad") ||
		strings.Contains(folded, "plantas por hectarea") ||
		strings.Contains(folded, "planting density")
	isDose := strings.Contains(folded, "dosis") ||
		strings.Contains(folded, "fertilizante") ||
		strings.Contains(folded, "fertilizer")
	if !isDensity && !isDose {
		return "", false
	}
	if !strings.ContainsAny(folded, "0123456789") && !agroUnitRe.MatchString(folded) {
		return "", false
	}
	if agroAdviceRe.MatchString(folded) && !agroComputable(folded, isDensity) {
		return "", false
	}
	if isDensity {
		return plantingDensity(folded)
	}
	return fertilizerDose(folded)
}

// agroComputable reports whether folded carries a pattern the
// density/dose handlers can actually compute from, as opposed to
// a stray number (an area, a plant count) inside an advice
// question.
func agroComputable(folded string, isDensity bool) bool {
	if isDensity {
		if spacingRe.MatchString(folded) {
			return true
		}
		hasSurco := surcoBeforeRe.MatchString(folded) || surcoRe.MatchString(folded)
		hasPlanta := plantaBeforeRe.MatchString(folded) || plantaRe.MatchString(folded)
		if hasSurco && hasPlanta {
			return true
		}
		tresbolillo := strings.Contains(folded, "tresbolillo") ||
			strings.Contains(folded, "triangular") || strings.Contains(folded, "triangulo")
		return tresbolillo && len(numbersIn(folded)) > 0
	}
	if doseRe.MatchString(folded) {
		return true
	}
	return gramsPerRe.MatchString(folded) && densityRe.MatchString(folded)
}

// plantingDensity: plantas/ha = 10.000 / (distancia surcos ×
// distancia plantas). Tresbolillo (equilateral triangle) packs
// 2/√3 ≈ 1,1547 times more for the same spacing.
var negativeAgroRe = regexp.MustCompile(`-\s*\d`)

func plantingDensity(folded string) (string, bool) {
	if negativeAgroRe.MatchString(folded) {
		return "Las distancias de siembra deben ser positivas; un valor negativo no tiene sentido en el lote.", true
	}
	tresbolillo := strings.Contains(folded, "tresbolillo") ||
		strings.Contains(folded, "triangular") || strings.Contains(folded, "triangulo")
	var row, plant float64
	if m := spacingRe.FindStringSubmatch(folded); m != nil {
		row, _ = parseNumber(m[1])
		plant, _ = parseNumber(m[2])
	} else {
		if m := surcoBeforeRe.FindStringSubmatch(folded); m != nil {
			row, _ = parseNumber(m[1])
		} else if m := surcoRe.FindStringSubmatch(folded); m != nil {
			row, _ = parseNumber(m[1])
		}
		if m := plantaBeforeRe.FindStringSubmatch(folded); m != nil {
			plant, _ = parseNumber(m[1])
		} else if m := plantaRe.FindStringSubmatch(folded); m != nil {
			plant, _ = parseNumber(m[1])
		}
		if row > 0 && plant == 0 && tresbolillo {
			plant = row
		}
		if row == 0 && plant == 0 {
			// "densidad tresbolillo a 2 m": single spacing.
			if nums := numbersIn(folded); len(nums) == 1 {
				row, plant = nums[0], nums[0]
			}
		}
	}
	if row <= 0 || plant <= 0 {
		return "Para la densidad necesito las distancias en metros. Ejemplo: «densidad de siembra 1,5 x 1 m» (surcos x plantas).", true
	}
	if !isFinite(row * plant) {
		return nonFiniteMsg, true
	}
	density := 10000 / (row * plant)
	shape := "en cuadro"
	if tresbolillo {
		density *= 2 / math.Sqrt(3)
		shape = "en tresbolillo"
	}
	if !isFinite(density) {
		return nonFiniteMsg, true
	}
	return fmt.Sprintf("Densidad %s a %s m entre surcos y %s m entre plantas: %s plantas/ha.",
		shape, formatNumber(row), formatNumber(plant),
		formatNumber(math.Round(density))), true
}

// fertilizerDose covers three shapes:
//   - "dosis 200 kg/ha en 2 hectáreas" → total kg and 50 kg bultos
//     (bulto size overridable: "bultos de 25 kg")
//   - "dosis 200 kg/ha con 5000 plantas/ha" → gramos por planta
//   - "dosis 40 g/planta con 5000 plantas/ha" → kg/ha
func fertilizerDose(folded string) (string, bool) {
	if negativeAgroRe.MatchString(folded) {
		return "La dosis, el área y la densidad deben ser positivas; un valor negativo no se convierte en positivo en silencio.", true
	}
	density := 0.0
	if m := densityRe.FindStringSubmatch(folded); m != nil {
		density, _ = parseNumber(m[1])
	}
	if m := gramsPerRe.FindStringSubmatch(folded); m != nil && density > 0 {
		g, _ := parseNumber(m[1])
		kgHa := g * density / 1000
		if !isFinite(kgHa) {
			return nonFiniteMsg, true
		}
		return fmt.Sprintf("%s g/planta con %s plantas/ha equivale a %s kg/ha.",
			formatNumber(g), formatNumber(density), formatNumber(roundTo(kgHa, 2))), true
	}
	m := doseRe.FindStringSubmatch(folded)
	if m == nil {
		return "Para la dosis necesito la cantidad en kg/ha. Ejemplo: «dosis 200 kg/ha en 2 hectáreas» o «dosis 200 kg/ha con 5000 plantas/ha».", true
	}
	dose, _ := parseNumber(m[1])
	if density > 0 {
		g := dose * 1000 / density
		if !isFinite(g) {
			return nonFiniteMsg, true
		}
		return fmt.Sprintf("Dosis de %s kg/ha con %s plantas/ha: %s g por planta.",
			formatNumber(dose), formatNumber(density), formatNumber(roundTo(g, 1))), true
	}
	area := 1.0
	if am := areaRe.FindStringSubmatch(folded); am != nil {
		area, _ = parseNumber(am[1])
	}
	bulto := 50.0
	if bm := bultoRe.FindStringSubmatch(folded); bm != nil {
		bulto, _ = parseNumber(bm[1])
	}
	if area <= 0 || bulto <= 0 {
		return "El área y el tamaño del bulto deben ser positivos.", true
	}
	totalKg := dose * area
	bultos := totalKg / bulto
	if !isFinite(totalKg) || !isFinite(bultos) {
		return nonFiniteMsg, true
	}
	return fmt.Sprintf("Dosis de %s kg/ha en %s ha: %s kg en total, o sea %s bultos de %s kg.",
		formatNumber(dose), formatNumber(area), formatNumber(roundTo(totalKg, 2)),
		formatNumber(roundTo(bultos, 2)), formatNumber(bulto)), true
}

// tryRuleOfThree: "regla de tres: 5 kg cuestan 20000, cuánto
// cuestan 8" → 8 × 20000 / 5. The three numbers are taken in order.
func tryRuleOfThree(orig, folded string) (string, bool) {
	if !strings.Contains(folded, "regla de tres") && !strings.Contains(folded, "regla de 3") &&
		!strings.Contains(folded, "rule of three") {
		return "", false
	}
	// Numbers after the keyword, in order (the "tres"/"3" of the
	// phrase itself must not count).
	idx := strings.Index(folded, "regla de")
	if idx < 0 {
		idx = strings.Index(folded, "rule of three")
	}
	rest := folded[idx:]
	rest = strings.Replace(rest, "regla de tres", "", 1)
	rest = strings.Replace(rest, "regla de 3", "", 1)
	rest = strings.Replace(rest, "rule of three", "", 1)
	nums := numbersIn(rest)
	if len(nums) < 3 {
		return "Para la regla de tres necesito tres números. Ejemplo: «regla de tres: 5 kg cuestan 20000, cuánto cuestan 8».", true
	}
	a, b, c := nums[0], nums[1], nums[2]
	if a == 0 {
		return "En la regla de tres el primer número no puede ser cero.", true
	}
	result := c * b / a
	if !isFinite(result) {
		return nonFiniteMsg, true
	}
	return fmt.Sprintf("Regla de tres: si %s equivale a %s, entonces %s equivale a %s.",
		formatNumber(a), formatNumber(b), formatNumber(c),
		formatNumber(roundTo(result, 6))), true
}

// tryAverage: "promedio de 10, 20 y 30" / "average of 10 20 30".
// Numbers are separated by commas, spaces or "y"; a decimal comma
// inside a number ("3,5") stays part of that number because the
// number regex consumes it when digits follow the comma directly.
func tryAverage(orig, folded string) (string, bool) {
	for _, kw := range []string{"promedio de ", "promedio: ", "average of ", "media de "} {
		if rest, ok := payloadAfter(folded, folded, kw); ok {
			nums := numbersIn(rest)
			// Guard against prose: every token must be a number,
			// a separator or "y/and".
			cleaned := numberRe.ReplaceAllString(rest, " ")
			for _, w := range strings.Fields(cleaned) {
				if w != "y" && w != "and" && w != "," {
					return "", false
				}
			}
			if len(nums) == 0 {
				return "", false
			}
			sum := 0.0
			for _, n := range nums {
				sum += n
			}
			avg := sum / float64(len(nums))
			if !isFinite(sum) || !isFinite(avg) {
				return nonFiniteMsg, true
			}
			return fmt.Sprintf("Promedio de %s números: %s (suma %s).",
				formatNumber(float64(len(nums))),
				formatNumber(roundTo(avg, 6)),
				formatNumber(roundTo(sum, 6))), true
		}
	}
	return "", false
}
