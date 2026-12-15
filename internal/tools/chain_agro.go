package tools

import (
	"fmt"
	"math"
	"regexp"
	"strings"
)

// Coffee/dose/field chains: nutrient dose → commercial source →
// bags → cost; density → plants → mortality → replanting; cherry
// → parchment → cargas → income; broca monitoring → threshold →
// loss; dilution, irrigation, drying, intercrop, trapezoid lot,
// sprayer tanks and multi-unit conversion. Inputs are the labeled
// numbers in the owner's own words; nothing is assumed silently —
// every constant used appears in a step formula.

// solveNutrientSources: "Para 3.2 ha se recomiendan por hectárea
// 180 kg de N, 40 kg de P2O5 y 120 kg de K2O. Fuentes: urea al 46%
// de N (145000 COP/bulto de 50 kg), ..." → kg/ha and total kg per
// source, whole bags rounded up, total cost.
func solveNutrientSources(folded string) (string, bool) {
	if !strings.Contains(folded, "fuentes") ||
		!hasAny(folded, "bulto", "kg de n", "kg/ha") {
		return "", false
	}
	area, okA := findNum(folded, `para\s+`+num+`\s*ha\b`, num+`\s*ha\s+de\s+cafe`)
	if !positive(area, okA) {
		return "", false
	}
	// Nutrient doses: "180 kg de n", "40 kg de p2o5", "120 kg de k2o".
	doseRe := regexp.MustCompile(num + `\s*kg\s+de\s+(p2o5|k2o|n)\b`)
	doses := map[string]float64{}
	var order []string
	for _, m := range doseRe.FindAllStringSubmatch(folded, -1) {
		if _, seen := doses[m[2]]; seen {
			continue
		}
		v, _ := parseNumber(m[1])
		doses[m[2]] = v
		order = append(order, m[2])
	}
	// Sources: "urea al 46% de n (145000 cop/bulto de 50 kg)".
	srcRe := regexp.MustCompile(`([a-z][a-z ]{2,30}?)\s+al\s+` + num +
		`\s*%\s+de\s+(p2o5|k2o|n)\b\s*\(\s*` + num +
		`\s*cop/bulto\s+de\s+` + num + `\s*kg\)`)
	type source struct {
		name       string
		pct, price float64
		bagKg      float64
	}
	sources := map[string]source{}
	for _, m := range srcRe.FindAllStringSubmatch(folded, -1) {
		pct, _ := parseNumber(m[2])
		price, _ := parseNumber(m[4])
		bag, _ := parseNumber(m[5])
		sources[m[3]] = source{strings.TrimSpace(m[1]), pct, price, bag}
	}
	if len(order) == 0 {
		return "", false
	}
	for _, nut := range order {
		s, ok := sources[nut]
		if !ok || s.pct <= 0 || s.pct > 100 || s.bagKg <= 0 {
			return "", false // incomplete data: model keeps the question
		}
	}
	nutLabel := map[string]string{"n": "N", "p2o5": "P2O5", "k2o": "K2O"}
	c := newChain("Dosis por nutriente → fuente comercial → bultos → costo", folded)
	totalCost := 0.0
	for _, nut := range order {
		s := sources[nut]
		dose := doses[nut]
		kgHa := c.add(fmt.Sprintf("%s: kg/ha de %s", nutLabel[nut], s.name),
			fmt.Sprintf("dosis/fracción = %s/%s", c.n(dose), c.n(s.pct/100)),
			dose/(s.pct/100), "kg/ha", 2)
		total := c.add(fmt.Sprintf("%s: kg totales en %s ha", nutLabel[nut], c.n(area)),
			fmt.Sprintf("%s·%s", c.f(kgHa, 2), c.n(area)), kgHa*area, "kg", 2)
		bags := c.add(fmt.Sprintf("%s: bultos enteros de %s kg (hacia arriba)", nutLabel[nut], c.n(s.bagKg)),
			fmt.Sprintf("techo(%s/%s)", c.f(total, 2), c.n(s.bagKg)),
			ceilDiv(total, s.bagKg), "bultos", 0)
		cost := c.add(fmt.Sprintf("%s: costo", nutLabel[nut]),
			fmt.Sprintf("%s bultos·%s COP", c.n(bags), c.n(s.price)),
			bags*s.price, "COP", 2)
		totalCost += cost
	}
	c.add("Costo total de fertilizantes", "suma de fuentes", totalCost, "COP", 2)
	c.verify = "cada fuente comprada alcanza: bultos × kg/bulto ≥ kg totales necesarios, y el sobrante queda para la siguiente aplicación."
	return c.render()
}

// solveDensityMortality: lot area + spacing + mortality % →
// theoretical density, plants sown, alive, to replant.
func solveDensityMortality(folded string) (string, bool) {
	if !strings.Contains(folded, "mortalidad") ||
		!hasAny(folded, "densidad", "plantas/ha", "resembrar", "resiembra") {
		return "", false
	}
	area, okA := findNum(folded, `lote\s+de\s+cafe\s+de\s+`+num+`\s*hectareas`,
		`lote\s+de\s+`+num+`\s*(?:ha|hectareas)`, num+`\s*hectareas`)
	plant, okPl := findNum(folded, num+`\s*m\s+entre\s+plantas`)
	row, okR := findNum(folded, num+`\s*m\s+entre\s+surcos`)
	if !okPl || !okR {
		m := regexp.MustCompile(num + `\s*m?\s*(?:x|×|por)\s*` + num).
			FindStringSubmatch(folded)
		if m != nil {
			row, _ = parseNumber(m[1])
			plant, _ = parseNumber(m[2])
			okPl, okR = true, true
		}
	}
	mort, okM := findNum(folded, `mortalidad[^.]{0,30}?`+num+`\s*%`)
	if !positive(area, okA) || !positive(plant, okPl) ||
		!positive(row, okR) || !okM || mort < 0 || mort > 100 {
		return "", false
	}
	c := newChain("Densidad → plantas → mortalidad → resiembra", folded)
	density := c.add("Densidad teórica",
		fmt.Sprintf("10000/(%s·%s)", c.n(plant), c.n(row)),
		10000/(plant*row), "plantas/ha", 2)
	sown := c.add("Plantas sembradas en el lote",
		fmt.Sprintf("área·densidad = %s·%s", c.n(area), c.f(density, 2)),
		area*density, "plantas", 2)
	alive := c.add("Plantas vivas tras la mortalidad",
		fmt.Sprintf("sembradas·(1−%s) = %s·%s", c.n(mort/100), c.f(sown, 2), c.n(1-mort/100)),
		sown*(1-mort/100), "plantas", 2)
	c.add("Plantas a resembrar",
		fmt.Sprintf("sembradas − vivas = %s − %s", c.f(sown, 2), c.f(alive, 2)),
		sown-alive, "plantas", 2)
	c.verify = fmt.Sprintf("vivas + resiembra = %s + %s = %s plantas, la siembra inicial.",
		c.f(alive, 2), c.f(sown-alive, 2), c.f(sown, 2))
	return c.render()
}

// solveCherryToIncome: cherry kg, yield factor, kg per carga and
// price per carga → parchment kg, cargas, gross income, price/kg.
func solveCherryToIncome(folded string) (string, bool) {
	if !hasAny(folded, "cereza") ||
		!hasAny(folded, "factor de rendimiento", "pergamino") {
		return "", false
	}
	cherry, okCh := findNum(folded,
		`cosecharon\s+`+num+`\s*kg`, num+`\s*kg\s+de\s+cafe\s+cereza`,
		num+`\s*kg\s+de\s+cereza`)
	factor, okF := findNum(folded,
		`factor\s+de\s+rendimiento\s+es\s+`+num,
		`rendimiento\s+(?:de\s+)?`+num+`\s*kg\s+de\s+cereza`)
	kgCarga, okK := findNum(folded, `carga\s+equivale\s+a\s+`+num+`\s*kg`,
		`carga\s+de\s+`+num+`\s*kg`)
	price, okP := findNum(folded,
		`vende\s+a\s+`+num+`\s*cop\s+por\s+carga`,
		num+`\s*cop\s+por\s+carga`, `precio\s+(?:de\s+)?`+num+`\s*cop/carga`)
	if !positive(cherry, okCh) || !positive(factor, okF) ||
		!positive(kgCarga, okK) || !positive(price, okP) {
		return "", false
	}
	c := newChain("Cereza → pergamino seco → cargas → ingreso", folded)
	parch := c.add("Café pergamino seco",
		fmt.Sprintf("cereza/factor = %s/%s", c.n(cherry), c.n(factor)),
		cherry/factor, "kg", 2)
	cargas := c.add("Número de cargas",
		fmt.Sprintf("pergamino/%s = %s/%s", c.n(kgCarga), c.f(parch, 2), c.n(kgCarga)),
		parch/kgCarga, "cargas", 2)
	c.add("Ingreso bruto",
		fmt.Sprintf("cargas·precio = %s·%s", c.f(cargas, 2), c.n(price)),
		cargas*price, "COP", 2)
	c.add("Precio implícito por kg de pergamino seco",
		fmt.Sprintf("precio carga/%s = %s/%s", c.n(kgCarga), c.n(price), c.n(kgCarga)),
		price/kgCarga, "COP/kg", 2)
	c.verify = fmt.Sprintf("cargas × %s kg × factor %s = %s kg de cereza, la cosecha inicial.",
		c.n(kgCarga), c.n(factor), c.f(cargas*kgCarga*factor, 2))
	return c.render()
}

// solveBrocaMonitoring: branches × fruits, bored fruits, action
// threshold and loss per point above it.
func solveBrocaMonitoring(folded string) (string, bool) {
	if !strings.Contains(folded, "broca") ||
		!hasAny(folded, "umbral", "infestacion", "monitoreo") {
		return "", false
	}
	branches, okB := findNum(folded, num+`\s+ramas`)
	perBranch, okPB := findNum(folded, num+`\s+frutos\s+por\s+rama`)
	bored, okBo := findNum(folded, num+`\s+frutos\s+brocados`,
		`encontraron\s+`+num)
	threshold, okT := findNum(folded, `umbral\s+de\s+accion\s+es\s+`+num+`\s*%`,
		`umbral\s+(?:de\s+|del\s+)?`+num+`\s*%`)
	lossPer, okL := findNum(folded,
		`cada\s+punto[^.]{0,60}?causa\s+`+num+`\s*%`,
		`punto\s+porcentual[^.]{0,60}?`+num+`\s*%\s+de\s+perdida`)
	if !positive(branches, okB) || !positive(perBranch, okPB) ||
		!okBo || bored < 0 || !okT {
		return "", false
	}
	total := branches * perBranch
	if bored > total {
		return "No se puede calcular: los frutos brocados superan los frutos evaluados; revisa los datos del monitoreo.", true
	}
	c := newChain("Monitoreo de broca → infestación → umbral → pérdida", folded)
	c.add("Frutos evaluados",
		fmt.Sprintf("ramas·frutos/rama = %s·%s", c.n(branches), c.n(perBranch)),
		total, "frutos", 0)
	inf := c.add("Porcentaje de infestación",
		fmt.Sprintf("brocados/evaluados·100 = %s/%s·100", c.n(bored), c.n(total)),
		bored/total*100, "%", 2)
	excess := math.Max(0, inf-threshold)
	c.add("Puntos por encima del umbral",
		fmt.Sprintf("max(0, %s − %s)", c.f(inf, 2), c.n(threshold)), excess, "puntos", 2)
	if inf > threshold {
		c.note(fmt.Sprintf("Sí se supera el umbral de acción de %s%%.", c.n(threshold)))
	} else {
		c.note(fmt.Sprintf("No se supera el umbral de acción de %s%%.", c.n(threshold)))
	}
	if okL {
		c.add("Pérdida estimada de cosecha",
			fmt.Sprintf("exceso·pérdida por punto = %s·%s", c.f(excess, 2), c.n(lossPer)),
			excess*lossPer, "%", 2)
	}
	c.verify = fmt.Sprintf("infestación × evaluados/100 = %s × %s/100 = %s frutos brocados.",
		c.f(inf, 2), c.n(total), c.f(inf*total/100, 2))
	return c.render()
}

// solveDilution: C1V1 = C2V2 preparation, then plants and area
// covered at a per-plant volume and density.
func solveDilution(folded string) (string, bool) {
	if !hasAny(folded, "c1v1", "solucion", "concentrado") ||
		!hasAny(folded, "preparar", "dilucion", "diluir") {
		return "", false
	}
	volume, okV := findNum(folded, `preparar\s+`+num+`\s*l\b`,
		num+`\s*l\s+de\s+solucion`)
	finalPct, okF := findNum(folded, `solucion[^.]{0,40}?al\s+`+num+`\s*%`)
	concPct, okC := findNum(folded, `concentrado\s+al\s+`+num+`\s*%`)
	if !positive(volume, okV) || !positive(finalPct, okF) ||
		!positive(concPct, okC) {
		return "", false
	}
	if finalPct > concPct {
		return "No se puede preparar: la concentración final supera la del concentrado; diluir nunca concentra.", true
	}
	c := newChain("Dilución C1V1 = C2V2 → plantas → hectáreas", folded)
	conc := c.add("Litros de concentrado",
		fmt.Sprintf("V2·C2/C1 = %s·%s/%s", c.n(volume), c.n(finalPct), c.n(concPct)),
		volume*finalPct/concPct, "L", 2)
	c.add("Litros de agua",
		fmt.Sprintf("volumen − concentrado = %s − %s", c.n(volume), c.f(conc, 2)),
		volume-conc, "L", 2)
	if perPlant, ok := findNum(folded,
		`aplican\s+`+num+`\s*l\s+por\s+planta`,
		num+`\s*l\s+por\s+planta`); positive(perPlant, ok) {
		plants := c.add("Plantas alcanzadas",
			fmt.Sprintf("volumen/L por planta = %s/%s", c.n(volume), c.n(perPlant)),
			volume/perPlant, "plantas", 0)
		if density, okD := findNum(folded,
			`densidad\s+es\s+`+num+`\s*plantas/ha`,
			num+`\s*plantas/ha`); positive(density, okD) {
			c.add("Hectáreas cubiertas",
				fmt.Sprintf("plantas/densidad = %s/%s", c.f(plants, 0), c.n(density)),
				plants/density, "ha", 4)
		}
	}
	c.verify = fmt.Sprintf("concentrado × su %% = %s × %s = %s; solución final × su %% = %s × %s = %s (misma cantidad de activo).",
		c.f(conc, 2), c.n(concPct), c.f(conc*concPct, 2),
		c.n(volume), c.n(finalPct), c.f(volume*finalPct, 2))
	return c.render()
}

// solveIrrigation: net depth (mm) over area, application
// efficiency and flow → net/gross volume and irrigation hours.
func solveIrrigation(folded string) (string, bool) {
	if !hasAny(folded, "lamina", "riego", "irrigation") ||
		!hasAny(folded, "caudal", "eficiencia") {
		return "", false
	}
	depth, okD := findNum(folded, `lamina\s+neta\s+de\s+`+num+`\s*mm`,
		num+`\s*mm\s+a\s+`)
	area, okA := findNum(folded, `a\s+`+num+`\s*ha\b`, num+`\s*ha\b`)
	eff, okE := findNum(folded, `eficiencia[^.]{0,30}?`+num+`\s*%`)
	flow, okF := findNum(folded, `caudal[^.]{0,30}?`+num+`\s*l/s`)
	if !positive(depth, okD) || !positive(area, okA) ||
		!okE || eff <= 0 || eff > 100 || !positive(flow, okF) {
		return "", false
	}
	c := newChain("Riego: lámina → volumen neto/bruto → horas", folded)
	net := c.add("Volumen neto",
		fmt.Sprintf("área·lámina·10 = %s·%s·10 (1 mm sobre 1 ha = 10 m³)", c.n(area), c.n(depth)),
		area*depth*10, "m³", 2)
	gross := c.add("Volumen bruto a captar",
		fmt.Sprintf("neto/eficiencia = %s/%s", c.f(net, 2), c.n(eff/100)),
		net/(eff/100), "m³", 2)
	c.add("Horas de riego",
		fmt.Sprintf("bruto·1000/(caudal·3600) = %s·1000/(%s·3600)", c.f(gross, 2), c.n(flow)),
		gross*1000/(flow*3600), "horas", 2)
	c.verify = fmt.Sprintf("volumen bruto × eficiencia = %s × %s = %s m³, el volumen neto.",
		c.f(gross, 2), c.n(eff/100), c.f(gross*eff/100, 2))
	return c.render()
}

// solveDrying: wet-basis moisture reduction conserving dry matter.
func solveDrying(folded string) (string, bool) {
	if !strings.Contains(folded, "humedad") ||
		!hasAny(folded, "base humeda", "materia seca", "se seca") {
		return "", false
	}
	mass, okM := findNum(folded, `pesa\s+`+num+`\s*kg`, num+`\s*kg\s+con\s+humedad`)
	initial, okI := findNum(folded, `humedad\s+inicial\s+de\s+`+num+`\s*%`)
	final, okF := findNum(folded, `seca\s+hasta\s+`+num+`\s*%`,
		`humedad\s+final\s+de\s+`+num+`\s*%`)
	if !positive(mass, okM) || !okI || !okF ||
		initial < 0 || initial >= 100 || final < 0 || final >= 100 {
		return "", false
	}
	if final >= initial {
		return "No hay secado: la humedad final debe ser menor que la inicial.", true
	}
	c := newChain("Secado en base húmeda (materia seca constante)", folded)
	dry := c.add("Materia seca",
		fmt.Sprintf("masa·(1−humedad inicial) = %s·%s", c.n(mass), c.n(1-initial/100)),
		mass*(1-initial/100), "kg", 2)
	finalMass := c.add("Masa final",
		fmt.Sprintf("materia seca/(1−humedad final) = %s/%s", c.f(dry, 2), c.n(1-final/100)),
		dry/(1-final/100), "kg", 2)
	c.add("Agua retirada",
		fmt.Sprintf("masa inicial − masa final = %s − %s", c.n(mass), c.f(finalMass, 2)),
		mass-finalMass, "kg", 2)
	c.note("No basta restar la diferencia de porcentajes de la masa inicial: al salir agua, la base sobre la que se mide el % cambia; lo constante es la materia seca.")
	c.verify = fmt.Sprintf("masa final × (1−%s) = %s × %s = %s kg de materia seca, la misma del inicio.",
		c.n(final/100), c.f(finalMass, 2), c.n(1-final/100), c.f(finalMass*(1-final/100), 2))
	return c.render()
}

// solveIntercrop: coffee at a given density plus plantain at a
// spacing, bunches/plant, kg/bunch and price → plants, kg, income.
func solveIntercrop(folded string) (string, bool) {
	if !strings.Contains(folded, "platano") ||
		!hasAny(folded, "intercalado", "racimos") {
		return "", false
	}
	area, okA := findNum(folded, `en\s+`+num+`\s*ha\s+se\s+siembra`,
		num+`\s*ha\b`)
	coffeeDensity, okCD := findNum(folded,
		`cafe\s+a\s+`+num+`\s*plantas/ha`, num+`\s*plantas/ha`)
	// Spacing may use "x", "×" or "por": "4 m × 4 m".
	m := regexp.MustCompile(num + `\s*m?\s*(?:x|×|por)\s*` + num + `\s*m\b`).
		FindStringSubmatch(folded)
	bunches, okB := findNum(folded, `produce\s+en\s+el\s+ano\s+`+num+`\s+racimos`,
		num+`\s+racimos\s+de`)
	bunchKg, okBK := findNum(folded, `racimos\s+de\s+`+num+`\s*kg`)
	price, okP := findNum(folded, `vende\s+a\s+`+num+`\s*cop/kg`,
		num+`\s*cop/kg`)
	if !positive(area, okA) || !positive(coffeeDensity, okCD) ||
		m == nil || !positive(bunches, okB) ||
		!positive(bunchKg, okBK) || !positive(price, okP) {
		return "", false
	}
	row, _ := parseNumber(m[1])
	plant, _ := parseNumber(m[2])
	if row <= 0 || plant <= 0 {
		return "", false
	}
	c := newChain("Café + plátano intercalado → producción → ingreso", folded)
	c.add("Plantas de café totales",
		fmt.Sprintf("densidad·área = %s·%s", c.n(coffeeDensity), c.n(area)),
		coffeeDensity*area, "plantas", 2)
	plantainDensity := c.add("Densidad de plátano",
		fmt.Sprintf("10000/(%s·%s)", c.n(row), c.n(plant)),
		10000/(row*plant), "plantas/ha", 2)
	plantainPlants := c.add("Plantas de plátano totales",
		fmt.Sprintf("densidad·área = %s·%s", c.f(plantainDensity, 2), c.n(area)),
		plantainDensity*area, "plantas", 2)
	kg := c.add("Plátano al año",
		fmt.Sprintf("plantas·racimos·kg/racimo = %s·%s·%s",
			c.f(plantainPlants, 2), c.n(bunches), c.n(bunchKg)),
		plantainPlants*bunches*bunchKg, "kg/año", 2)
	c.add("Ingreso bruto anual del plátano",
		fmt.Sprintf("kg·precio = %s·%s", c.f(kg, 2), c.n(price)),
		kg*price, "COP/año", 2)
	c.verify = fmt.Sprintf("ingreso/precio = %s/%s = %s kg, la producción anual calculada.",
		c.f(kg*price, 2), c.n(price), c.f(kg, 2))
	return c.render()
}

// solveTrapezoidLot: trapezoid bases/height, path loss %, useful
// density → areas and estimated plants.
func solveTrapezoidLot(folded string) (string, bool) {
	if !strings.Contains(folded, "trapez") {
		return "", false
	}
	bases := regexp.MustCompile(`bases\s+de\s+` + num + `\s*m\s+y\s+` + num + `\s*m`).
		FindStringSubmatch(folded)
	height, okH := findNum(folded, `altura\s+de\s+`+num+`\s*m`)
	if bases == nil || !positive(height, okH) {
		return "", false
	}
	b1, _ := parseNumber(bases[1])
	b2, _ := parseNumber(bases[2])
	c := newChain("Lote trapezoidal → área útil → plantas", folded)
	areaM2 := c.add("Área total",
		fmt.Sprintf("(base1+base2)/2·altura = (%s+%s)/2·%s", c.n(b1), c.n(b2), c.n(height)),
		(b1+b2)/2*height, "m²", 2)
	areaHa := c.add("Área total en hectáreas",
		fmt.Sprintf("%s/10000", c.f(areaM2, 2)), areaM2/10000, "ha", 4)
	useful := areaHa
	if loss, ok := findNum(folded, `el\s+`+num+`\s*%\s+del\s+area\s+se\s+pierde`,
		num+`\s*%\s+se\s+pierde`); ok && loss >= 0 && loss < 100 {
		useful = c.add("Área útil (descontados caminos)",
			fmt.Sprintf("área·(1−%s) = %s·%s", c.n(loss/100), c.f(areaHa, 4), c.n(1-loss/100)),
			areaHa*(1-loss/100), "ha", 4)
	}
	if density, ok := findNum(folded,
		`densidad\s+util\s+es\s+`+num+`\s*plantas/ha`,
		num+`\s*plantas/ha`); positive(density, ok) {
		c.add("Plantas estimadas",
			fmt.Sprintf("área útil·densidad = %s·%s", c.f(useful, 4), c.n(density)),
			useful*density, "plantas", 2)
	}
	c.verify = fmt.Sprintf("área útil en m² = %s ha × 10000 = %s m², menor que el área total %s m².",
		c.f(useful, 4), c.f(useful*10000, 2), c.f(areaM2, 2))
	return c.render()
}

// solveSprayerTank: product L/ha in broth L/ha, tank size, area,
// active-ingredient % → totals, tanks, product per tank, kg a.i.
func solveSprayerTank(folded string) (string, bool) {
	if !hasAny(folded, "fungicida", "tanque", "caldo") ||
		!hasAny(folded, "l/ha", "ingrediente activo") {
		return "", false
	}
	productRate, okPR := findNum(folded,
		`aplica\s+a\s+`+num+`\s*l/ha\s+de\s+producto`,
		num+`\s*l/ha\s+de\s+producto`)
	brothRate, okBR := findNum(folded, `en\s+`+num+`\s*l/ha\s+de\s+caldo`,
		num+`\s*l/ha\s+de\s+caldo`)
	tank, okT := findNum(folded, `tanque\s+es\s+de\s+`+num+`\s*l`,
		`tanque\s+de\s+`+num+`\s*l`)
	area, okA := findNum(folded, `area\s+es\s+`+num+`\s*ha`, num+`\s*ha\b`)
	aiPct, okAI := findNum(folded, num+`\s*%\s+de\s+ingrediente\s+activo`)
	if !positive(productRate, okPR) || !positive(brothRate, okBR) ||
		!positive(tank, okT) || !positive(area, okA) {
		return "", false
	}
	c := newChain("Aplicación: producto → caldo → tanques → ingrediente activo", folded)
	product := c.add("Producto comercial total",
		fmt.Sprintf("dosis·área = %s·%s", c.n(productRate), c.n(area)),
		productRate*area, "L", 2)
	broth := c.add("Caldo total",
		fmt.Sprintf("%s·%s", c.n(brothRate), c.n(area)), brothRate*area, "L", 2)
	c.add("Tanques (hacia arriba)",
		fmt.Sprintf("techo(caldo/tanque) = techo(%s/%s)", c.f(broth, 2), c.n(tank)),
		ceilDiv(broth, tank), "tanques", 0)
	c.add("Producto por tanque lleno",
		fmt.Sprintf("dosis·tanque/caldo por ha = %s·%s/%s", c.n(productRate), c.n(tank), c.n(brothRate)),
		productRate*tank/brothRate, "L", 2)
	if okAI && aiPct > 0 && aiPct <= 100 {
		c.add("Ingrediente activo total (densidad 1 kg/L)",
			fmt.Sprintf("producto·%s = %s·%s", c.n(aiPct/100), c.f(product, 2), c.n(aiPct/100)),
			product*aiPct/100, "kg", 2)
	}
	c.verify = fmt.Sprintf("producto por tanque × tanques exactos (%s) = %s × %s = %s L, el producto total.",
		c.f(broth/tank, 2), c.f(productRate*tank/brothRate, 2), c.f(broth/tank, 2),
		c.f(productRate*tank/brothRate*broth/tank, 2))
	return c.render()
}

// solveMultiConvert: kg converted to several named units whose
// equivalences the prompt itself states, plus whole bags and
// remainder for the export sack.
func solveMultiConvert(folded string) (string, bool) {
	if !hasAny(folded, "equivalencias", "convierte", "convert") ||
		!strings.Contains(folded, "carga") ||
		!strings.Contains(folded, "arroba") {
		return "", false
	}
	eqRe := regexp.MustCompile(`1\s+(carga|arroba|saco\s+de\s+exportacion|quintal)\s*=\s*` + num + `\s*kg`)
	eqs := map[string]float64{}
	var order []string
	for _, m := range eqRe.FindAllStringSubmatch(folded, -1) {
		if _, seen := eqs[m[1]]; seen {
			continue
		}
		v, _ := parseNumber(m[2])
		eqs[m[1]] = v
		order = append(order, m[1])
	}
	mass, okM := findNum(folded,
		`convierte\s+`+num+`\s*kg`, `convert\s+`+num+`\s*kg`)
	if len(order) < 2 || !positive(mass, okM) {
		return "", false
	}
	plural := map[string]string{
		"carga": "cargas", "arroba": "arrobas",
		"saco de exportacion": "sacos de exportación", "quintal": "quintales",
	}
	c := newChain("Conversión encadenada de unidades cafeteras", folded)
	for _, unit := range order {
		kg := eqs[unit]
		if kg <= 0 {
			return "", false
		}
		c.add("En "+plural[unit],
			fmt.Sprintf("%s/%s", c.n(mass), c.n(kg)), mass/kg, plural[unit], 2)
	}
	if sackKg, ok := eqs["saco de exportacion"]; ok && sackKg > 0 &&
		hasAny(folded, "enteros", "sobran", "sobrante") {
		whole := math.Floor(mass / sackKg)
		c.add("Sacos enteros de exportación",
			fmt.Sprintf("piso(%s/%s)", c.n(mass), c.n(sackKg)), whole, "sacos", 0)
		c.add("Sobrante",
			fmt.Sprintf("%s − %s·%s", c.n(mass), c.n(whole), c.n(sackKg)),
			mass-whole*sackKg, "kg", 0)
		c.verify = fmt.Sprintf("sacos enteros × %s kg + sobrante = %s × %s + %s = %s kg, la masa inicial.",
			c.n(sackKg), c.n(whole), c.n(sackKg), c.f(mass-whole*sackKg, 0), c.n(mass))
	}
	return c.render()
}
