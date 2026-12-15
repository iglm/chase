package tools

import (
	"fmt"
	"math"
	"regexp"
	"strings"
)

// Financial chains: French-amortization loan, NPV with payback,
// Fisher real rate, break-even, monthly cash flow, profit matrix,
// depreciation/hour cost, harvest crew and the simplified coffee
// price model. Each step feeds the next and the verification line
// closes the loop (balance back to zero, matrix cell recomputed…).

// solveLoan: "crédito de 18000000 COP en 36 cuotas mensuales
// iguales con interés de 1.4% mensual vencido… cuota, total,
// intereses y saldo después de la cuota 12."
func solveLoan(folded string) (string, bool) {
	if !hasAny(folded, "cuotas mensuales", "cuota mensual", "anualidad",
		"monthly payments", "amortizacion") {
		return "", false
	}
	principal, okP := findNum(folded,
		`credito\s+(?:cafetero\s+)?de\s+`+num, `prestamo\s+de\s+`+num,
		`capital\s+(?:de\s+)?`+num, `loan\s+of\s+`+num)
	nF, okN := findNum(folded, num+`\s+cuotas`, num+`\s+(?:monthly\s+)?payments`)
	// Insurance ("seguro") is part of the real payment in Colombian
	// loans and must never be silently ignored: either a fixed
	// monthly amount or a monthly % on the outstanding balance.
	// Extract it first so its % is not mistaken for the interest.
	seguroFijo, okSegFijo := findNum(folded,
		`seguro(?:\s+de\s+vida(?:\s+deudores)?)?\s+(?:mensual\s+)?de\s+`+num+`\s*(?:cop|pesos)?\s*(?:mensual|al\s+mes)?`,
		`seguro\s+mensual\s+de\s+`+num, `insurance\s+of\s+`+num+`\s*(?:cop\s*)?(?:monthly|per\s+month)`)
	seguroPct, okSegPct := findNum(folded,
		`seguro(?:\s+de\s+vida(?:\s+deudores)?)?\s+(?:de\s+|del\s+)?`+num+`\s*%\s*(?:mensual|sobre\s+el\s+saldo)`,
		`insurance\s+of\s+`+num+`\s*%\s*monthly`)
	if okSegPct {
		okSegFijo = false // % form wins; the fixed regex may have grabbed the %
	}
	rateText := folded
	if okSegPct {
		// Blank the insurance % so the generic rate pattern below
		// cannot claim it as interest.
		rateText = regexp.MustCompile(`seguro[^0-9%]{0,30}`+num+`\s*%`).ReplaceAllString(folded, "seguro")
	}
	ratePct, okR := findNum(rateText,
		`interes\s+de\s+`+num+`\s*%\s*mensual`, num+`\s*%\s*mensual`,
		num+`\s*%\s*monthly`)
	if !positive(principal, okP) || !positive(nF, okN) || !okR || ratePct < 0 {
		return "", false
	}
	n := math.Round(nF)
	i := ratePct / 100
	c := newChain("Crédito en cuotas iguales (anualidad)", folded)
	var payment float64
	if i == 0 {
		payment = principal / n
		c.add("Cuota mensual (sin interés)", fmt.Sprintf("P/n = %s/%s", c.n(principal), c.n(n)), payment, "COP", 2)
	} else {
		payment = principal * i / (1 - math.Pow(1+i, -n))
		c.add("Cuota mensual", fmt.Sprintf("P·i/(1−(1+i)^−n) = %s·%s/(1−(1+%s)^−%s)",
			c.n(principal), c.n(i), c.n(i), c.n(n)), payment, "COP", 2)
	}
	total := payment * n
	c.add("Total pagado (capital + intereses)", fmt.Sprintf("cuota·n = %s·%s", c.f(payment, 2), c.n(n)), total, "COP", 2)
	c.add("Intereses totales", fmt.Sprintf("total − capital = %s − %s", c.f(total, 2), c.n(principal)), total-principal, "COP", 2)
	if okSegFijo && seguroFijo > 0 {
		segTotal := c.add("Seguro total", fmt.Sprintf("seguro mensual·n = %s·%s", c.f(seguroFijo, 2), c.n(n)), seguroFijo*n, "COP", 2)
		c.add("Cuota mensual con seguro", fmt.Sprintf("cuota + seguro = %s + %s", c.f(payment, 2), c.f(seguroFijo, 2)), payment+seguroFijo, "COP", 2)
		c.add("Total pagado con seguro", fmt.Sprintf("total + seguro total = %s + %s", c.f(total, 2), c.f(segTotal, 2)), total+segTotal, "COP", 2)
		c.note("El seguro fijo no amortiza capital: el saldo baja solo con la cuota de capital + intereses.")
	}
	if okSegPct && seguroPct > 0 {
		// Monthly insurance on the outstanding balance, simulated
		// month by month; it does not amortize principal.
		bal, segTotal, segFirst, segLast := principal, 0.0, 0.0, 0.0
		for m := 0; m < int(n); m++ {
			seg := bal * seguroPct / 100
			if m == 0 {
				segFirst = seg
			}
			segLast = seg
			segTotal += seg
			bal = bal*(1+i) - payment
		}
		c.add("Seguro primera cuota", fmt.Sprintf("saldo inicial·%s%% = %s·%s", c.n(seguroPct), c.n(principal), c.n(seguroPct/100)), segFirst, "COP", 2)
		c.add("Seguro última cuota", "sobre el saldo antes de la última cuota", segLast, "COP", 2)
		segTot := c.add("Seguro total", "suma del seguro mensual sobre el saldo decreciente", segTotal, "COP", 2)
		c.add("Cuota con seguro (primera)", fmt.Sprintf("cuota + seguro = %s + %s", c.f(payment, 2), c.f(segFirst, 2)), payment+segFirst, "COP", 2)
		c.add("Total pagado con seguro", fmt.Sprintf("total + seguro total = %s + %s", c.f(total, 2), c.f(segTot, 2)), total+segTot, "COP", 2)
		c.note("El seguro sobre el saldo baja cada mes y no amortiza capital; la cuota con seguro varía.")
	}
	if kF, ok := findNum(folded,
		`saldo\s+despues\s+de\s+(?:pagar\s+)?la\s+cuota\s+`+num,
		`saldo\s+(?:tras|al)\s+(?:la\s+cuota\s+)?`+num,
		`balance\s+after\s+payment\s+`+num); ok && kF >= 0 && kF <= n {
		k := math.Round(kF)
		var bal float64
		if i == 0 {
			bal = principal - payment*k
		} else {
			g := math.Pow(1+i, k)
			bal = principal*g - payment*(g-1)/i
		}
		c.add(fmt.Sprintf("Saldo después de la cuota %s", c.n(k)),
			fmt.Sprintf("P(1+i)^k − cuota·((1+i)^k−1)/i, k=%s", c.n(k)), bal, "COP", 2)
	}
	// Verification: amortizing the payment over the full term
	// must return the balance to (numerically) zero.
	endBal := principal*math.Pow(1+i, n) - payment*(math.Pow(1+i, n)-1)/i
	if i == 0 {
		endBal = principal - payment*n
	}
	c.verify = fmt.Sprintf("amortizando esa cuota las %s veces el saldo final es %s COP (≈ 0).",
		c.n(n), c.f(endBal, 2))
	return c.render()
}

// solveNPV: "cuesta hoy 25000000. Flujos [..] al final de los años
// 1 a 5. Tasa de descuento 12% anual: VP, VPN, conviene y año
// fraccionario de recuperación simple."
func solveNPV(folded string) (string, bool) {
	if !hasAny(folded, "vpn", "npv", "valor presente", "tasa de descuento",
		"discount rate") {
		return "", false
	}
	flows, okF := listAfter(folded, "flujos")
	if !okF {
		lists := bracketLists(folded)
		if len(lists) == 0 {
			return "", false
		}
		flows = lists[0]
	}
	ratePct, okR := findNum(folded,
		`tasa\s+de\s+descuento\s+es\s+`+num+`\s*%`,
		`descuento\s+(?:de\s+|del\s+)?`+num+`\s*%`,
		`discount\s+rate\s+(?:is\s+)?`+num+`\s*%`)
	cost, okC := findNum(folded,
		`cuesta\s+hoy\s+`+num, `inversion\s+(?:inicial\s+)?(?:de\s+)?`+num,
		`costo\s+inicial\s+(?:de\s+)?`+num, `costs?\s+today\s+`+num)
	if !okF || len(flows) == 0 || !okR || ratePct <= -100 {
		return "", false
	}
	r := ratePct / 100
	c := newChain("Valor presente neto (VPN)", folded)
	vp := 0.0
	for t, fl := range flows {
		disc := fl / math.Pow(1+r, float64(t+1))
		vp += disc
		c.add(fmt.Sprintf("VP flujo año %d", t+1),
			fmt.Sprintf("%s/(1+%s)^%d", c.n(fl), c.n(r), t+1), disc, "COP", 2)
	}
	c.add("Valor presente de los flujos", "suma de los VP", vp, "COP", 2)
	if okC {
		vpn := c.add("VPN", fmt.Sprintf("VP − inversión = %s − %s", c.f(vp, 2), c.n(cost)), vp-cost, "COP", 2)
		if vpn > 0 {
			c.note("Criterio VPN > 0: sí conviene; el proyecto crea valor por encima de la tasa de descuento.")
		} else if vpn < 0 {
			c.note("Criterio VPN > 0: no conviene; a esta tasa de descuento el proyecto destruye valor.")
		} else {
			c.note("VPN = 0: indiferente frente a la tasa de descuento.")
		}
		// Simple (undiscounted) fractional payback by interpolation.
		acc := -cost
		payback := math.NaN()
		for t, fl := range flows {
			if acc+fl >= 0 && fl > 0 {
				payback = float64(t) + (-acc)/fl
				break
			}
			acc += fl
		}
		if !math.IsNaN(payback) {
			c.add("Recuperación simple (sin descontar)",
				"interpolación lineal en el año en que el acumulado cruza cero",
				payback, "años", 2)
		} else {
			c.note("Recuperación simple: los flujos dados no alcanzan a recuperar la inversión.")
		}
		c.verify = fmt.Sprintf("VPN + inversión = %s + %s = %s = VP de los flujos.",
			c.f(vpn, 2), c.n(cost), c.f(vpn+cost, 2))
	}
	return c.render()
}

// solveFisher: nominal rate, inflation, capital and years → exact
// real rate, nominal final amount and purchasing power today.
func solveFisher(folded string) (string, bool) {
	if !hasAny(folded, "fisher", "tasa real", "real rate") {
		return "", false
	}
	nomPct, okNom := findNum(folded,
		`rinde\s+`+num+`\s*%\s*nominal`, num+`\s*%\s*nominal`,
		`nominal\s+(?:de\s+)?`+num+`\s*%`)
	infPct, okInf := findNum(folded,
		`inflacion\s+es\s+`+num+`\s*%`, `inflacion\s+(?:de\s+)?`+num+`\s*%`,
		`inflation\s+(?:is\s+)?`+num+`\s*%`)
	capital, okCap := findNum(folded,
		`capital\s+inicial\s+de\s+`+num, `capital\s+de\s+`+num)
	years, okY := findNum(folded, `a\s+`+num+`\s+anos`, `por\s+`+num+`\s+anos`,
		num+`\s+anos`, num+`\s+years`)
	if !okNom || !okInf || infPct <= -100 {
		return "", false
	}
	nom, inf := nomPct/100, infPct/100
	real := (1+nom)/(1+inf) - 1
	c := newChain("Tasa real exacta de Fisher", folded)
	c.add("Tasa real anual", fmt.Sprintf("((1+%s)/(1+%s) − 1)·100", c.n(nom), c.n(inf)), real*100, "%", 2)
	c.note(fmt.Sprintf("La resta simple nominal − inflación daría %s%%: es una aproximación, no la tasa exacta.",
		c.f(nomPct-infPct, 2)))
	if positive(capital, okCap) && positive(years, okY) {
		final := c.add("Monto nominal final",
			fmt.Sprintf("%s·(1+%s)^%s", c.n(capital), c.n(nom), c.n(years)),
			capital*math.Pow(1+nom, years), "COP", 2)
		c.add("Poder de compra en pesos de hoy",
			fmt.Sprintf("monto/(1+%s)^%s = %s/(1+%s)^%s", c.n(inf), c.n(years), c.f(final, 2), c.n(inf), c.n(years)),
			final/math.Pow(1+inf, years), "COP", 2)
		c.verify = fmt.Sprintf("capital·(1+tasa real)^años = %s·(1+%s)^%s = %s COP, el mismo poder de compra.",
			c.n(capital), c.n(real), c.n(years), c.f(capital*math.Pow(1+real, years), 2))
	}
	return c.render()
}

// solveBreakEven: fixed costs, variable cost per carga, price per
// carga (and area / kg per carga when given).
func solveBreakEven(folded string) (string, bool) {
	if !hasAny(folded, "equilibrio", "break-even", "break even", "margen de contribucion") {
		return "", false
	}
	// The profit-matrix solver also says "equilibrio"; it runs
	// first, and a matrix prompt carries bracket lists.
	if strings.Contains(folded, "matriz") {
		return "", false
	}
	fixed, okF := findNum(folded,
		`costos?\s+fijos?\s+(?:anuales\s+)?de\s+`+num, `fijos\s+de\s+`+num)
	variable, okV := findNum(folded,
		`costo\s+variable\s+de\s+`+num, `variable\s+de\s+`+num)
	price, okP := findNum(folded,
		`precio\s+de\s+venta\s+de\s+`+num, `precio\s+de\s+`+num)
	if !positive(fixed, okF) || !okV || !positive(price, okP) {
		return "", false
	}
	margin := price - variable
	if margin <= 0 {
		return "No hay punto de equilibrio: el precio no supera el costo variable por carga, cada carga vendida pierde o no aporta.", true
	}
	c := newChain("Punto de equilibrio", folded)
	c.add("Margen de contribución por carga",
		fmt.Sprintf("precio − costo variable = %s − %s", c.n(price), c.n(variable)), margin, "COP/carga", 2)
	units := c.add("Cargas de equilibrio al año",
		fmt.Sprintf("costos fijos/margen = %s/%s", c.n(fixed), c.n(margin)), fixed/margin, "cargas", 2)
	if area, ok := findNum(folded, `finca\s+de\s+`+num+`\s*ha`, num+`\s*ha\b`); positive(area, ok) {
		c.add("Cargas de equilibrio por hectárea",
			fmt.Sprintf("%s/%s", c.f(units, 2), c.n(area)), units/area, "cargas/ha", 2)
	}
	if kgPer, ok := findNum(folded, `carga\s+de\s+`+num+`\s*kg`); positive(kgPer, ok) {
		c.add("Kg de equilibrio",
			fmt.Sprintf("cargas·%s = %s·%s", c.n(kgPer), c.f(units, 2), c.n(kgPer)), units*kgPer, "kg", 2)
	}
	c.verify = fmt.Sprintf("cargas de equilibrio × margen = %s × %s = %s COP = costos fijos.",
		c.f(units, 2), c.n(margin), c.f(units*margin, 2))
	return c.render()
}

// solveCashFlow: opening balance plus monthly income/expense lists
// → month-end balances, minimum and minimum credit to stay >= 0.
func solveCashFlow(folded string) (string, bool) {
	if !hasAny(folded, "saldo inicial", "flujo de caja", "cash flow") {
		return "", false
	}
	income, okI := listAfter(folded, "ingresos")
	expense, okE := listAfter(folded, "egresos")
	if !okI || !okE {
		lists := bracketLists(folded)
		if len(lists) < 2 {
			return "", false
		}
		income, expense = lists[0], lists[1]
	}
	if len(income) != len(expense) || len(income) == 0 {
		return "Para el flujo necesito listas de ingresos y egresos de igual longitud, mes a mes.", true
	}
	opening, _ := findNum(folded, `saldo\s+inicial[:\s]+`+snum)
	months := []string{"ene", "feb", "mar", "abr", "may", "jun",
		"jul", "ago", "sep", "oct", "nov", "dic"}
	c := newChain("Flujo de caja mes a mes", folded)
	bal := opening
	minBal, minIdx := math.Inf(1), 0
	for t := range income {
		prev := bal
		bal = bal + income[t] - expense[t]
		label := fmt.Sprintf("mes %d", t+1)
		if t < len(months) {
			label = months[t]
		}
		c.add("Saldo final "+label,
			fmt.Sprintf("%s + %s − %s", c.n(prev), c.n(income[t]), c.n(expense[t])),
			bal, "COP", 0)
		if bal < minBal {
			minBal, minIdx = bal, t
		}
	}
	minLabel := fmt.Sprintf("mes %d", minIdx+1)
	if minIdx < len(months) {
		minLabel = months[minIdx]
	}
	c.add("Saldo mínimo ("+minLabel+")", "mínimo de los saldos finales", minBal, "COP", 0)
	credit := math.Max(0, -minBal)
	c.add("Crédito mínimo para nunca quedar negativo",
		"max(0, −saldo mínimo)", credit, "COP", 0)
	c.verify = fmt.Sprintf("saldo mínimo + crédito = %s + %s = %s COP (nunca negativo, sin intereses).",
		c.f(minBal, 0), c.f(credit, 0), c.f(minBal+credit, 0))
	return c.render()
}

// solveProfitMatrix: profit/ha = yield × price − cost for a grid
// of yields (rows) and prices (columns), plus break-even yield.
func solveProfitMatrix(folded string) (string, bool) {
	if !strings.Contains(folded, "matriz") ||
		!hasAny(folded, "utilidad", "profit") {
		return "", false
	}
	yields, okY := listAfter(folded, "rendimientos")
	prices, okP := listAfter(folded, "precios")
	if !okY || !okP {
		lists := bracketLists(folded)
		if len(lists) < 2 {
			return "", false
		}
		yields, prices = lists[0], lists[1]
	}
	cost, okC := findNum(folded,
		`costo\s+total\s+es\s+`+num, `costo\s+(?:de\s+)?`+num+`\s*cop/ha`)
	if !okC || len(yields) == 0 || len(prices) == 0 ||
		len(yields)*len(prices) > 100 {
		return "", false
	}
	c := newChain("Matriz de utilidad por hectárea", folded)
	c.note("Utilidad = rendimiento × precio − costo. Filas: rendimientos (cargas/ha); columnas: precios (COP/carga).")
	// One step per cell: every matrix entry is individually
	// verifiable, not a bare grid of numbers.
	for _, y := range yields {
		for _, p := range prices {
			c.add(fmt.Sprintf("Utilidad con %s cargas/ha a %s COP/carga", c.n(y), c.n(p)),
				fmt.Sprintf("%s·%s − %s", c.n(y), c.n(p), c.n(cost)),
				y*p-cost, "COP/ha", 0)
		}
	}
	if pEq, ok := findNum(folded,
		`equilibrio\s+a\s+precio\s+de\s+`+num, `precio\s+de\s+`+num+`\s*cop/carga,\s+con`); positive(pEq, ok) {
		c.add("Rendimiento de equilibrio",
			fmt.Sprintf("costo/precio = %s/%s", c.n(cost), c.n(pEq)), cost/pEq, "cargas/ha", 2)
		c.verify = fmt.Sprintf("rendimiento de equilibrio × precio = %s × %s = %s COP/ha = costo (utilidad cero).",
			c.f(cost/pEq, 2), c.n(pEq), c.f(cost/pEq*pEq, 0))
	}
	return c.render()
}

// solveDepreciation: linear depreciation + maintenance + energy →
// cost per hour and per year.
func solveDepreciation(folded string) (string, bool) {
	if !hasAny(folded, "depreciacion", "depreciation") {
		return "", false
	}
	cost, okC := findNum(folded, `cuesta\s+`+num, `costo\s+(?:de\s+)?`+num)
	residual, okR := findNum(folded, `valor\s+residual\s+`+num, `residual\s+(?:de\s+)?`+num)
	life, okL := findNum(folded, `vida\s+util\s+`+num+`\s+anos`, num+`\s+anos\s+de\s+vida`)
	hours, okH := findNum(folded, num+`\s+horas/ano`, num+`\s+horas\s+al\s+ano`)
	maint, _ := findNum(folded, `mantenimiento\s+`+num)
	energy, _ := findNum(folded, `energia\s+`+num)
	if !positive(cost, okC) || !okR || !positive(life, okL) || !positive(hours, okH) {
		return "", false
	}
	if residual > cost {
		return "No se puede depreciar: el valor residual supera el costo del equipo.", true
	}
	c := newChain("Depreciación y costo por hora", folded)
	dep := c.add("Depreciación anual lineal",
		fmt.Sprintf("(costo − residual)/vida útil = (%s−%s)/%s", c.n(cost), c.n(residual), c.n(life)),
		(cost-residual)/life, "COP/año", 2)
	perHour := c.add("Costo total por hora",
		fmt.Sprintf("depreciación/horas + mantenimiento/horas + energía = %s/%s + %s/%s + %s",
			c.f(dep, 2), c.n(hours), c.n(maint), c.n(hours), c.n(energy)),
		dep/hours+maint/hours+energy, "COP/hora", 2)
	c.add("Costo anual total",
		fmt.Sprintf("costo por hora·horas = %s·%s", c.f(perHour, 2), c.n(hours)),
		perHour*hours, "COP/año", 2)
	c.verify = fmt.Sprintf("depreciación + mantenimiento + energía anual = %s + %s + %s = %s COP/año.",
		c.f(dep, 2), c.n(maint), c.f(energy*hours, 2), c.f(dep+maint+energy*hours, 2))
	return c.render()
}

// solveHarvestCrew: kg/day for D days, kg per picker-day, day wage
// → pickers (rounded up), daily/total cost, cost per kg.
func solveHarvestCrew(folded string) (string, bool) {
	if !hasAny(folded, "recolectores", "recoleccion", "pickers") ||
		!hasAny(folded, "jornal", "kg/dia") {
		return "", false
	}
	perDay, okD := findNum(folded,
		`entran\s+`+num+`\s*kg`, num+`\s*kg\s+de\s+cereza\s+por\s+dia`,
		num+`\s*kg/dia`)
	days, okDays := findNum(folded, `durante\s+`+num+`\s+dias`, `por\s+`+num+`\s+dias`)
	perPicker, okPP := findNum(folded,
		`recoge\s+en\s+promedio\s+`+num, `promedio\s+`+num+`\s*kg/dia`,
		`cada\s+recolector\s+recoge\s+`+num)
	wage, okW := findNum(folded, `jornal\s+completo\s+cuesta\s+`+num,
		`jornal\s+(?:cuesta\s+|de\s+)?`+num)
	if !positive(perDay, okD) || !positive(perPicker, okPP) || !positive(wage, okW) {
		return "", false
	}
	c := newChain("Cuadrilla y costo de recolección", folded)
	pickers := c.add("Recolectores por día (hacia arriba)",
		fmt.Sprintf("techo(%s/%s)", c.n(perDay), c.n(perPicker)),
		ceilDiv(perDay, perPicker), "recolectores", 0)
	daily := c.add("Costo diario de recolección",
		fmt.Sprintf("%s·%s", c.n(pickers), c.n(wage)), pickers*wage, "COP/día", 2)
	if positive(days, okDays) {
		c.add("Costo total del pico",
			fmt.Sprintf("costo diario·días = %s·%s", c.f(daily, 2), c.n(days)),
			daily*days, "COP", 2)
		c.add("Cereza total del pico",
			fmt.Sprintf("%s·%s", c.n(perDay), c.n(days)), perDay*days, "kg", 2)
	}
	c.add("Costo de recolección por kg",
		fmt.Sprintf("costo diario/kg del día = %s/%s", c.f(daily, 2), c.n(perDay)),
		daily/perDay, "COP/kg", 2)
	c.verify = fmt.Sprintf("%s recolectores × %s kg/día = %s kg/día de capacidad, suficiente para los %s kg/día que entran.",
		c.n(pickers), c.n(perPicker), c.f(pickers*perPicker, 2), c.n(perDay))
	return c.render()
}

// solveCoffeePrice: simplified carga price from bolsa +
// differential (US cents/lb), TRM and lb per carga, with optional
// yield-factor adjustment precio × base/real.
func solveCoffeePrice(folded string) (string, bool) {
	if !hasAny(folded, "bolsa", "diferencial") ||
		!strings.Contains(folded, "trm") {
		return "", false
	}
	kgCarga, okK := findNum(folded, `carga\s+de\s+`+num+`\s*kg`)
	lbPerKg, okLb := findNum(folded, `1\s*kg\s*=\s*`+num+`\s*libras`)
	bolsa, okB := findNum(folded, `bolsa\s*=\s*`+num, `bolsa\s+de\s+`+num)
	diff, okD := findNum(folded, `diferencial\s*=\s*`+num, `diferencial\s+de\s+`+num)
	trm, okT := findNum(folded, `trm\s*=\s*`+num, `trm\s+de\s+`+num)
	if !positive(kgCarga, okK) || !positive(lbPerKg, okLb) ||
		!okB || !okD || !positive(trm, okT) {
		return "", false
	}
	c := newChain("Precio por carga (modelo bolsa + diferencial)", folded)
	lb := c.add("Libras por carga",
		fmt.Sprintf("%s·%s", c.n(kgCarga), c.n(lbPerKg)), kgCarga*lbPerKg, "lb", 2)
	usdLb := c.add("Precio USD/libra",
		fmt.Sprintf("(bolsa + diferencial)/100 = (%s+%s)/100", c.n(bolsa), c.n(diff)),
		(bolsa+diff)/100, "USD/lb", 2)
	price := c.add("Precio por carga sin ajuste",
		fmt.Sprintf("USD/lb·TRM·libras = %s·%s·%s", c.n(usdLb), c.n(trm), c.f(lb, 2)),
		usdLb*trm*lb, "COP/carga", 2)
	if real, okR := findNum(folded, `factor\s+de\s+rendimiento\s+real\s+es\s+`+num); okR {
		if base, okBase := findNum(folded, `base\s+de\s+`+num); positive(base, okBase) && real > 0 {
			adj := c.add("Precio ajustado por factor de rendimiento",
				fmt.Sprintf("precio·base/real = %s·%s/%s", c.f(price, 2), c.n(base), c.n(real)),
				price*base/real, "COP/carga", 2)
			c.verify = fmt.Sprintf("precio ajustado × real/base = %s × %s/%s = %s COP, el precio sin ajuste.",
				c.f(adj, 2), c.n(real), c.n(base), c.f(adj*real/base, 2))
		}
	}
	c.note("Modelo simplificado del ejercicio: no incluye costos de trilla, transporte ni descuentos de calidad.")
	return c.render()
}
