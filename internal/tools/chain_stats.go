package tools

import (
	"fmt"
	"math"
	"regexp"
	"strings"
)

// Statistical chains: least-squares regression, descriptive
// statistics with a confidence interval, binomial probabilities,
// AUDPC (area under the disease progress curve) and two-variable
// linear programming by vertices. All deterministic, all steps
// shown with substituted numbers.

// solveRegression: "x=[...], y=[...]. Ajusta por mínimos cuadrados
// y = a + b·x. Calcula pendiente, intercepto, correlación r y
// producción predicha a 1700 m."
func solveRegression(folded string) (string, bool) {
	if !hasAny(folded, "minimos cuadrados", "regresion", "regression",
		"least squares", "pendiente") {
		return "", false
	}
	xs, okX := listAfter(folded, "x")
	ys, okY := listAfter(folded, "y")
	if !okX || !okY {
		lists := bracketLists(folded)
		if len(lists) < 2 {
			return "", false
		}
		xs, ys = lists[0], lists[1]
	}
	if len(xs) != len(ys) || len(xs) < 2 {
		return "Para la regresión necesito dos listas x e y de igual longitud (mínimo 2 puntos). Ejemplo: «x=[1200, 1400, 1600], y=[18, 22, 27], ajusta por mínimos cuadrados».", true
	}
	n := float64(len(xs))
	var sx, sy float64
	for i := range xs {
		sx += xs[i]
		sy += ys[i]
	}
	mx, my := sx/n, sy/n
	var sxx, syy, sxy float64
	for i := range xs {
		dx, dy := xs[i]-mx, ys[i]-my
		sxx += dx * dx
		syy += dy * dy
		sxy += dx * dy
	}
	if sxx == 0 {
		return "No se puede ajustar la regresión: todos los valores de x son iguales (varianza cero), la pendiente no está definida.", true
	}
	c := newChain("Regresión lineal por mínimos cuadrados", folded)
	c.add("Media de x", fmt.Sprintf("Σx/%s", c.n(n)), mx, "", 4)
	c.add("Media de y", fmt.Sprintf("Σy/%s", c.n(n)), my, "", 4)
	c.add("Sxx = Σ(x−x̄)²", fmt.Sprintf("suma de cuadrados de x"), sxx, "", 4)
	c.add("Sxy = Σ(x−x̄)(y−ȳ)", "suma de productos cruzados", sxy, "", 4)
	b := c.add("Pendiente b", fmt.Sprintf("Sxy/Sxx = %s/%s", c.n(sxy), c.n(sxx)), sxy/sxx, "", 4)
	a := c.add("Intercepto a", fmt.Sprintf("ȳ − b·x̄ = %s − %s·%s", c.n(my), c.n(b), c.n(mx)), my-b*mx, "", 4)
	if syy > 0 {
		r := sxy / math.Sqrt(sxx*syy)
		c.add("Correlación r", fmt.Sprintf("Sxy/√(Sxx·Syy) = %s/√(%s·%s)", c.n(sxy), c.n(sxx), c.n(syy)), r, "", 4)
		c.add("R² (varianza explicada)", fmt.Sprintf("r² = %s²", c.n(r)), r*r, "", 4)
	}
	if px, ok := findNum(folded,
		`predich\w*\s+a\s+`+num, `prediccion\s+(?:a|en|para)\s+`+num,
		`predecir\s+(?:a|en|para)\s+`+num, `predict\w*\s+(?:at|for)\s+`+num); ok {
		c.add(fmt.Sprintf("Predicción a x=%s", c.n(px)),
			fmt.Sprintf("a + b·x = %s + %s·%s", c.n(a), c.n(b), c.n(px)), a+b*px, "", 2)
	}
	c.note("Modelo: y = a + b·x. Correlación no prueba causalidad: la recta describe la asociación en estos datos, no demuestra que x cause y.")
	// Verification: the line must pass through (x̄, ȳ) exactly.
	c.verify = fmt.Sprintf("la recta pasa por el centro de los datos: a + b·x̄ = %s + %s·%s = %s = ȳ.",
		c.n(a), c.n(b), c.n(mx), c.f(a+b*mx, 4))
	return c.render()
}

// solveDescriptiveStats: "Producción de 10 lotes: [24, 27, ...].
// Calcula media, desviación estándar muestral, error estándar e
// intervalo de confianza del 95%."
func solveDescriptiveStats(folded string) (string, bool) {
	if !hasAny(folded, "desviacion estandar", "desviacion muestral",
		"error estandar", "intervalo de confianza", "standard deviation") {
		return "", false
	}
	lists := bracketLists(folded)
	if len(lists) == 0 || len(lists[0]) < 2 {
		return "", false
	}
	vals := lists[0]
	n := float64(len(vals))
	sum := 0.0
	for _, v := range vals {
		sum += v
	}
	mean := sum / n
	ss := 0.0
	for _, v := range vals {
		ss += (v - mean) * (v - mean)
	}
	sd := math.Sqrt(ss / (n - 1))
	se := sd / math.Sqrt(n)
	c := newChain("Estadística descriptiva", folded)
	c.add("Número de datos n", "conteo de la lista", n, "", 0)
	c.add("Suma", "Σx", sum, "", 2)
	c.add("Media", fmt.Sprintf("Σx/n = %s/%s", c.n(sum), c.n(n)), mean, "", 2)
	c.add("Desviación estándar muestral s", fmt.Sprintf("√(Σ(x−media)²/(n−1)) = √(%s/%s)", c.n(ss), c.n(n-1)), sd, "", 2)
	c.add("Error estándar de la media", fmt.Sprintf("s/√n = %s/√%s", c.n(sd), c.n(n)), se, "", 2)
	z := 1.96
	if zv, ok := findNum(folded, `media\s*±\s*`+num, `\+/-\s*`+num, `mas/menos\s+`+num); ok && zv > 0 {
		z = zv
	}
	margin := z * se
	c.add("Margen del IC 95%", fmt.Sprintf("%s·error estándar = %s·%s", c.n(z), c.n(z), c.n(se)), margin, "", 2)
	c.add("IC 95% inferior", fmt.Sprintf("media − margen = %s − %s", c.n(mean), c.n(margin)), mean-margin, "", 2)
	c.add("IC 95% superior", fmt.Sprintf("media + margen = %s + %s", c.n(mean), c.n(margin)), mean+margin, "", 2)
	c.verify = fmt.Sprintf("el centro del intervalo es la media: (%s + %s)/2 = %s.",
		c.f(mean-margin, 2), c.f(mean+margin, 2), c.f(mean, 2))
	return c.render()
}

// solveBinomial: "infestación real 5%, se toman 20 frutos: número
// esperado, probabilidad de exactamente 3 y de al menos 1."
func solveBinomial(folded string) (string, bool) {
	if !strings.Contains(folded, "binomial") {
		return "", false
	}
	pPct, okP := findNum(folded, num+`\s*%`)
	nF, okN := findNum(folded,
		`se toman\s+`+num, `muestra de\s+`+num, `n\s*=\s*`+num,
		num+`\s+(?:frutos|ensayos|pruebas|plantas)\s+al azar`)
	kF, okK := findNum(folded, `exactamente\s+`+num, `exactly\s+`+num)
	if !okP || !okN {
		return "", false
	}
	n := int(math.Round(nF))
	if n <= 0 || n > 10000 || pPct < 0 || pPct > 100 {
		return "Para la binomial necesito una probabilidad entre 0% y 100% y un número de ensayos positivo y razonable.", true
	}
	p := pPct / 100
	c := newChain("Distribución binomial", folded)
	c.add("Probabilidad p", fmt.Sprintf("%s%%/100", c.n(pPct)), p, "", 4)
	c.add("Número esperado", fmt.Sprintf("n·p = %s·%s", c.n(float64(n)), c.n(p)), float64(n)*p, "", 2)
	if okK {
		k := int(math.Round(kF))
		if k < 0 || k > n {
			return fmt.Sprintf("No se puede calcular: exactamente %s éxitos es imposible con n=%s ensayos (k debe estar entre 0 y n).",
				c.n(kF), c.n(float64(n))), true
		}
		comb := binomialCoeff(n, k)
		prob := comb * math.Pow(p, float64(k)) * math.Pow(1-p, float64(n-k))
		c.add(fmt.Sprintf("Combinaciones C(%d,%d)", n, k),
			fmt.Sprintf("%d!/(%d!·%d!)", n, k, n-k), comb, "", 0)
		c.add(fmt.Sprintf("P(exactamente %d) en %%", k),
			fmt.Sprintf("C(%d,%d)·p^%d·(1−p)^%d·100", n, k, k, n-k), prob*100, "%", 2)
	}
	if hasAny(folded, "al menos 1", "al menos uno", "at least 1", "at least one") {
		none := math.Pow(1-p, float64(n))
		c.add("P(ninguno) en %", fmt.Sprintf("(1−p)^n·100 = %s^%d·100", c.n(1-p), n), none*100, "%", 2)
		c.add("P(al menos 1) en %", fmt.Sprintf("100 − P(ninguno) = 100 − %s", c.f(none*100, 2)), (1-none)*100, "%", 2)
		c.verify = fmt.Sprintf("P(ninguno) + P(al menos 1) = %s%% + %s%% = 100.00%%.",
			c.f(none*100, 2), c.f((1-none)*100, 2))
	}
	return c.render()
}

// binomialCoeff computes C(n,k) multiplicatively, staying exact
// for the small n of field sampling.
func binomialCoeff(n, k int) float64 {
	if k > n-k {
		k = n - k
	}
	r := 1.0
	for i := 0; i < k; i++ {
		r = r * float64(n-i) / float64(i+1)
	}
	return r
}

// solveAUDPC: severity (%) on days [0,15,...] was [2,5,...]:
// trapezoid area, relative AUDPC and mean daily increase.
func solveAUDPC(folded string) (string, bool) {
	if !strings.Contains(folded, "audpc") &&
		!hasAny(folded, "area bajo la curva", "area under the curve") {
		return "", false
	}
	lists := bracketLists(folded)
	if len(lists) < 2 {
		return "", false
	}
	days, sev := lists[0], lists[1]
	// If the first list is severity and the second days, the day
	// list is the one starting at 0 and strictly increasing.
	if !(len(days) > 0 && days[0] == 0) && len(sev) > 0 && sev[0] == 0 {
		days, sev = sev, days
	}
	if len(days) != len(sev) || len(days) < 2 {
		return "Para el AUDPC necesito dos listas de igual longitud: días y severidad (%).", true
	}
	c := newChain("AUDPC (área bajo la curva de progreso)", folded)
	total := 0.0
	for i := 0; i+1 < len(days); i++ {
		dt := days[i+1] - days[i]
		if dt <= 0 {
			return "No se puede calcular el AUDPC: los días deben ir en orden creciente.", true
		}
		area := (sev[i] + sev[i+1]) / 2 * dt
		total += area
		c.add(fmt.Sprintf("Trapecio días %s–%s", c.n(days[i]), c.n(days[i+1])),
			fmt.Sprintf("(%s+%s)/2·%s", c.n(sev[i]), c.n(sev[i+1]), c.n(dt)), area, "%-días", 2)
	}
	span := days[len(days)-1] - days[0]
	c.add("AUDPC total", "suma de trapecios", total, "%-días", 2)
	if span > 0 {
		c.add("AUDPC relativo", fmt.Sprintf("AUDPC/(100·%s)·100", c.n(span)),
			total/(100*span)*100, "%", 2)
		c.add("Aumento promedio de severidad",
			fmt.Sprintf("(%s−%s)/%s", c.n(sev[len(sev)-1]), c.n(sev[0]), c.n(span)),
			(sev[len(sev)-1]-sev[0])/span, "puntos/día", 4)
	}
	c.verify = fmt.Sprintf("el AUDPC relativo por el máximo posible (%s %%-días) devuelve el AUDPC: %s.",
		c.n(100*span), c.f(total/(100*span)*100/100*100*span, 2))
	return c.render()
}

// solveLinearProgram: maximize cx·x + cy·y subject to a·x + b·y <=
// rhs constraints (x,y >= 0), by enumerating feasible vertices.
func solveLinearProgram(folded string) (string, bool) {
	if !hasAny(folded, "vertices", "programacion lineal", "linear programming") {
		return "", false
	}
	// Objective margins: "x ... margen 9000 COP/kg e y ... margen
	// 6000 COP/kg" (either order).
	cx, okX := findNum(folded, `\bx\b[^.]{0,60}?margen\s+(?:de\s+)?`+num)
	cy, okY := findNum(folded, `\by\b[^.]{0,60}?margen\s+(?:de\s+)?`+num)
	if !okX || !okY {
		margins := regexp.MustCompile(`margen\s+(?:de\s+)?`+num).FindAllStringSubmatch(folded, -1)
		if len(margins) >= 2 {
			cx, _ = parseNumber(margins[0][1])
			cy, _ = parseNumber(margins[1][1])
			okX, okY = true, true
		}
	}
	type constraint struct{ a, b, rhs float64 }
	var cons []constraint
	// "2x + y <= 1400", "x + y <= 1000", also "3x+2y<=..." forms.
	re := regexp.MustCompile(`(?:` + num + `\s*\*?\s*)?x\s*\+\s*(?:` + num + `\s*\*?\s*)?y\s*<=\s*` + num)
	for _, m := range re.FindAllStringSubmatch(folded, -1) {
		a, b := 1.0, 1.0
		if m[1] != "" {
			a, _ = parseNumber(m[1])
		}
		if m[2] != "" {
			b, _ = parseNumber(m[2])
		}
		rhs, _ := parseNumber(m[3])
		cons = append(cons, constraint{a, b, rhs})
	}
	if !okX || !okY || len(cons) == 0 {
		return "", false
	}
	type point struct{ x, y float64 }
	feasible := func(p point) bool {
		if p.x < -1e-9 || p.y < -1e-9 {
			return false
		}
		for _, cn := range cons {
			if cn.a*p.x+cn.b*p.y > cn.rhs+1e-6 {
				return false
			}
		}
		return true
	}
	var cand []point
	cand = append(cand, point{0, 0})
	for _, cn := range cons {
		if cn.a != 0 {
			cand = append(cand, point{cn.rhs / cn.a, 0})
		}
		if cn.b != 0 {
			cand = append(cand, point{0, cn.rhs / cn.b})
		}
	}
	for i := 0; i < len(cons); i++ {
		for j := i + 1; j < len(cons); j++ {
			det := cons[i].a*cons[j].b - cons[j].a*cons[i].b
			if math.Abs(det) < 1e-12 {
				continue
			}
			x := (cons[i].rhs*cons[j].b - cons[j].rhs*cons[i].b) / det
			y := (cons[i].a*cons[j].rhs - cons[j].a*cons[i].rhs) / det
			cand = append(cand, point{x, y})
		}
	}
	c := newChain("Óptimo por método de vértices", folded)
	seen := map[string]bool{}
	best := point{}
	bestVal := math.Inf(-1)
	for _, p := range cand {
		if p.x < 0 && p.x > -1e-9 {
			p.x = 0
		}
		if p.y < 0 && p.y > -1e-9 {
			p.y = 0
		}
		if !feasible(p) {
			continue
		}
		key := fmt.Sprintf("%.6f,%.6f", p.x, p.y)
		if seen[key] {
			continue
		}
		seen[key] = true
		val := cx*p.x + cy*p.y
		c.add(fmt.Sprintf("Vértice (x=%s, y=%s)", c.f(p.x, 2), c.f(p.y, 2)),
			fmt.Sprintf("%s·%s + %s·%s", c.n(cx), c.n(p.x), c.n(cy), c.n(p.y)), val, "COP", 2)
		if val > bestVal {
			bestVal, best = val, p
		}
	}
	if len(c.steps) == 0 {
		return "No hay vértices factibles: las restricciones no dejan ninguna solución con x, y ≥ 0.", true
	}
	c.add("x óptimo", "vértice de mayor objetivo", best.x, "kg", 2)
	c.add("y óptimo", "vértice de mayor objetivo", best.y, "kg", 2)
	c.add("Margen máximo", fmt.Sprintf("%s·%s + %s·%s", c.n(cx), c.n(best.x), c.n(cy), c.n(best.y)), bestVal, "COP", 2)
	var checks []string
	for _, cn := range cons {
		checks = append(checks, fmt.Sprintf("%s·%s+%s·%s=%s ≤ %s",
			c.n(cn.a), c.n(best.x), c.n(cn.b), c.n(best.y), c.f(cn.a*best.x+cn.b*best.y, 2), c.n(cn.rhs)))
	}
	c.verify = "el óptimo cumple todas las restricciones: " + strings.Join(checks, "; ") + "."
	return c.render()
}
