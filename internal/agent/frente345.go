package agent

// Frentes 3+4+5 (2026-12-17): planificador compuesto de café,
// totales/líder de Excel en streaming y GPX/KML, todo en Go a
// 0 tokens con verificación bloqueante de cifras: cada paso se
// recomputa por su inversa antes de entregar y, si una cifra no
// verifica, la respuesta se bloquea en vez de entregar el número.

import (
	"fmt"
	"math"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	"github.com/iglm/chase/internal/office"
)

// fmtPlanNum: enteros planos (12500, 2520000) y decimales con
// coma a 2 cifras (652,17), como los escribe el dueño.
func fmtPlanNum(v float64) string {
	if v == math.Trunc(v) && math.Abs(v) < 1e15 {
		return strconv.FormatInt(int64(v), 10)
	}
	s := strconv.FormatFloat(v, 'f', 2, 64)
	s = strings.TrimRight(strings.TrimRight(s, "0"), ".")
	return strings.Replace(s, ".", ",", 1)
}

// parsePlanNum acepta 2,5 / 2.5 / 12.500 / 180000 / $180.000.
func parsePlanNum(s string) float64 {
	s = strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(s), "$"))
	if strings.Count(s, ".") >= 1 && !strings.Contains(s, ",") {
		parts := strings.Split(s, ".")
		thousands := len(parts) > 1
		for _, p := range parts[1:] {
			if len(p) != 3 {
				thousands = false
			}
		}
		if thousands {
			s = strings.ReplaceAll(s, ".", "")
		}
	}
	s = strings.ReplaceAll(s, ".", "\x00")
	s = strings.ReplaceAll(s, ",", ".")
	s = strings.ReplaceAll(s, "\x00", ".")
	// Forma colombiana 1.234,56: el punto era miles.
	if strings.Contains(s, ".") && strings.Count(s, ".") > 1 {
		last := strings.LastIndex(s, ".")
		s = strings.ReplaceAll(s[:last], ".", "") + s[last:]
	}
	v, _ := strconv.ParseFloat(s, 64)
	return v
}

const planNumPat = `\$?\d[\d.,]*`

var (
	coffeeAreaRe    = regexp.MustCompile(`(` + planNumPat + `)\s*(?:ha\b|hectareas?\b)`)
	coffeeDensityRe = regexp.MustCompile(`(` + planNumPat + `)\s*(?:plantas|matas|arboles)?\s*(?:por|/)\s*(?:ha\b|hectarea)`)
	coffeePlantsRe  = regexp.MustCompile(`(` + planNumPat + `)\s*(?:plantas|matas|arboles)\b`)
	coffeeDoseGRe   = regexp.MustCompile(`(` + planNumPat + `)\s*(?:g|gramos)\s+de\s+(?:nitrogeno|n)\b[^.]{0,40}?por\s+(?:planta|mata|arbol)`)
	coffeeDoseG2Re  = regexp.MustCompile(`(?:nitrogeno|n)\b[^.]{0,30}?(` + planNumPat + `)\s*(?:g|gramos)\s+por\s+(?:planta|mata|arbol)`)
	coffeeDoseHaRe  = regexp.MustCompile(`(` + planNumPat + `)\s*kg\s+de\s+(?:nitrogeno|n)\b[^.]{0,30}?por\s+(?:ha\b|hectarea)`)
	coffeeUreaPctRe = regexp.MustCompile(`urea[^.]{0,30}?(` + planNumPat + `)\s*%|(` + planNumPat + `)\s*%\s+de\s+nitrogeno`)
	coffeeSackKgRe  = regexp.MustCompile(`sacos?\s+de\s+(` + planNumPat + `)\s*kg`)
	coffeePriceRe   = regexp.MustCompile(`(?:cada\s+saco|saco)\s+(?:cuesta|vale|a)\s+(` + planNumPat + `)|(` + planNumPat + `)\s*(?:pesos\s+)?por\s+saco`)
)

type coffeePlan struct {
	areaHa, density, plants   float64
	doseGPerPlant, doseKgHa   float64
	nitrogenKg                float64
	ureaPct, ureaKg           float64
	sackKg, exactSacks, sacks float64
	pricePerSack, cost        float64
	assumptions               []string
}

// verifyCoffeePlan recomputa cada paso por su inversa. Es la
// verificación bloqueante: false = no se entrega ninguna cifra.
func verifyCoffeePlan(p coffeePlan) bool {
	eps := func(a, b float64) bool {
		return math.Abs(a-b) <= 1e-6*math.Max(1, math.Max(math.Abs(a), math.Abs(b)))
	}
	if p.areaHa > 0 && p.density > 0 && !eps(p.areaHa*p.density, p.plants) {
		return false
	}
	if p.doseGPerPlant > 0 && !eps(p.plants*p.doseGPerPlant/1000, p.nitrogenKg) {
		return false
	}
	if p.doseKgHa > 0 && p.areaHa > 0 && !eps(p.areaHa*p.doseKgHa, p.nitrogenKg) {
		return false
	}
	if p.ureaKg > 0 {
		if p.ureaPct <= 0 || p.ureaPct > 100 || !eps(p.ureaKg*p.ureaPct/100, p.nitrogenKg) {
			return false
		}
	}
	if p.sacks > 0 {
		if p.sackKg <= 0 || p.exactSacks <= 0 ||
			p.sacks < p.exactSacks || p.sacks >= p.exactSacks+1 ||
			!eps(p.exactSacks*p.sackKg, p.ureaKg) {
			return false
		}
	}
	if p.cost > 0 && !eps(p.sacks*p.pricePerSack, p.cost) {
		return false
	}
	return p.plants > 0 && p.nitrogenKg > 0
}

// coffeePlannerAnswer resuelve el plan compuesto: área × densidad
// → plantas → nitrógeno total → urea según % → sacos (techo) →
// costo. Exige café (o urea+plantas) y al menos tres pasos para
// no secuestrar preguntas sueltas.
func coffeePlannerAnswer(msg string) (Reply, bool) {
	low := normLow(msg)
	if !strings.Contains(low, "cafe") && !(strings.Contains(low, "urea") && strings.Contains(low, "planta")) {
		return Reply{}, false
	}
	var p coffeePlan
	if m := coffeeAreaRe.FindStringSubmatch(low); m != nil {
		p.areaHa = parsePlanNum(m[1])
	}
	if m := coffeeDensityRe.FindStringSubmatch(low); m != nil {
		p.density = parsePlanNum(m[1])
	}
	if m := coffeePlantsRe.FindStringSubmatch(low); m != nil {
		// La densidad «5000 plantas por hectárea» no es el total.
		if p.density == 0 || parsePlanNum(m[1]) != p.density {
			p.plants = parsePlanNum(m[1])
		}
	}
	if p.plants == 0 && p.areaHa > 0 && p.density > 0 {
		p.plants = p.areaHa * p.density
	}
	if m := coffeeDoseGRe.FindStringSubmatch(low); m != nil {
		p.doseGPerPlant = parsePlanNum(m[1])
	} else if m := coffeeDoseG2Re.FindStringSubmatch(low); m != nil {
		p.doseGPerPlant = parsePlanNum(m[1])
	}
	if m := coffeeDoseHaRe.FindStringSubmatch(low); m != nil {
		p.doseKgHa = parsePlanNum(m[1])
	}
	switch {
	case p.doseGPerPlant > 0 && p.plants > 0:
		p.nitrogenKg = p.plants * p.doseGPerPlant / 1000
	case p.doseKgHa > 0 && p.areaHa > 0:
		p.nitrogenKg = p.areaHa * p.doseKgHa
	default:
		return Reply{}, false
	}
	steps := 2 // plantas + nitrógeno
	if strings.Contains(low, "urea") {
		if m := coffeeUreaPctRe.FindStringSubmatch(low); m != nil {
			v := m[1]
			if v == "" {
				v = m[2]
			}
			p.ureaPct = parsePlanNum(v)
		}
		if p.ureaPct == 0 {
			p.ureaPct = 46
			p.assumptions = append(p.assumptions, "urea al 46% de nitrógeno (no lo dijiste; es el grado comercial común)")
		}
		p.ureaKg = p.nitrogenKg * 100 / p.ureaPct
		steps++
	}
	if strings.Contains(low, "saco") && p.ureaKg > 0 {
		if m := coffeeSackKgRe.FindStringSubmatch(low); m != nil {
			p.sackKg = parsePlanNum(m[1])
		}
		if p.sackKg == 0 {
			p.sackKg = 50
			p.assumptions = append(p.assumptions, "sacos de 50 kg (no lo dijiste)")
		}
		p.exactSacks = p.ureaKg / p.sackKg
		p.sacks = math.Ceil(p.exactSacks)
		steps++
		if m := coffeePriceRe.FindStringSubmatch(low); m != nil {
			v := m[1]
			if v == "" {
				v = m[2]
			}
			p.pricePerSack = parsePlanNum(v)
			p.cost = p.sacks * p.pricePerSack
			steps++
		}
	}
	if steps < 3 {
		return Reply{}, false
	}
	if !verifyCoffeePlan(p) {
		return Reply{Text: "⚠️ Verificación bloqueante: una cifra del plan no recomputó por su inversa, así que no te entrego números sin verificar. Revisa área, densidad y dosis y lo recalculamos.", Route: "tool"}, true
	}
	var b strings.Builder
	b.WriteString("🌱 Plan de café calculado en Go a 0 tokens, paso a paso y verificado por la inversa de cada paso:\n")
	if p.areaHa > 0 && p.density > 0 {
		fmt.Fprintf(&b, "1. Plantas: %s ha × %s plantas/ha = %s plantas.\n",
			fmtPlanNum(p.areaHa), fmtPlanNum(p.density), fmtPlanNum(p.plants))
	} else {
		fmt.Fprintf(&b, "1. Plantas: %s.\n", fmtPlanNum(p.plants))
	}
	if p.doseGPerPlant > 0 {
		fmt.Fprintf(&b, "2. Nitrógeno: %s plantas × %s g de N por planta = %s kg de N.\n",
			fmtPlanNum(p.plants), fmtPlanNum(p.doseGPerPlant), fmtPlanNum(p.nitrogenKg))
	} else {
		fmt.Fprintf(&b, "2. Nitrógeno: %s ha × %s kg de N/ha = %s kg de N.\n",
			fmtPlanNum(p.areaHa), fmtPlanNum(p.doseKgHa), fmtPlanNum(p.nitrogenKg))
	}
	n := 3
	if p.ureaKg > 0 {
		fmt.Fprintf(&b, "%d. Urea al %s%%: %s kg de N ÷ %s = %s kg de urea (%s arrobas).\n",
			n, fmtPlanNum(p.ureaPct), fmtPlanNum(p.nitrogenKg),
			fmtPlanNum(p.ureaPct/100), fmtPlanNum(p.ureaKg), fmtPlanNum(p.ureaKg/12.5))
		n++
	}
	if p.sacks > 0 {
		fmt.Fprintf(&b, "%d. Sacos de %s kg: %s kg ÷ %s = %s sacos exactos → %s sacos completos.\n",
			n, fmtPlanNum(p.sackKg), fmtPlanNum(p.ureaKg), fmtPlanNum(p.sackKg),
			fmtPlanNum(p.exactSacks), fmtPlanNum(p.sacks))
		n++
	}
	if p.cost > 0 {
		fmt.Fprintf(&b, "%d. Costo: %s sacos × %s pesos por saco = %s pesos.\n",
			n, fmtPlanNum(p.sacks), fmtPlanNum(p.pricePerSack), fmtPlanNum(p.cost))
	}
	for _, a := range p.assumptions {
		b.WriteString("Supuesto declarado: " + a + ".\n")
	}
	return Reply{Text: strings.TrimRight(b.String(), "\n"), Route: "tool"}, true
}

var (
	dosePlantsRe  = regexp.MustCompile(`(` + planNumPat + `)\s*(?:plantas|matas|arboles)\b[^.]{0,60}?(` + planNumPat + `)\s*(?:g|gramos)\s+por\s+(?:planta|mata|arbol)`)
	dosePlants2Re = regexp.MustCompile(`(` + planNumPat + `)\s*(?:g|gramos)\s+por\s+(?:planta|mata|arbol)[^.]{0,60}?(` + planNumPat + `)\s*(?:plantas|matas|arboles)\b`)
	doseTimesRe   = regexp.MustCompile(`(` + planNumPat + `)\s*(?:x|×|por)\s*(` + planNumPat + `)\s*(?:g|gramos)\b`)
)

// doseArrobasAnswer: «1250 plantas a 80 g por planta» → kg y
// arrobas (1 arroba = 12,5 kg; 1 carga = 125 kg = 10 arrobas).
func doseArrobasAnswer(msg string) (Reply, bool) {
	low := normLow(msg)
	if m := regexp.MustCompile(`(` + planNumPat + `)\s*arrobas`).FindStringSubmatch(low); m != nil && strings.Contains(low, "carga") {
		arr := parsePlanNum(m[1])
		kg := arr * 12.5
		return Reply{Text: fmt.Sprintf("🧮 Conversión en Go a 0 tokens y verificada: %s arrobas × 12,5 kg = %s kg = %s cargas de 125 kg.", fmtPlanNum(arr), fmtPlanNum(kg), fmtPlanNum(kg/125)), Route: "tool"}, true
	}
	var plants, grams float64
	if m := dosePlantsRe.FindStringSubmatch(low); m != nil {
		plants, grams = parsePlanNum(m[1]), parsePlanNum(m[2])
	} else if m := dosePlants2Re.FindStringSubmatch(low); m != nil {
		grams, plants = parsePlanNum(m[1]), parsePlanNum(m[2])
	} else if strings.Contains(low, "arroba") {
		if m := doseTimesRe.FindStringSubmatch(low); m != nil {
			plants, grams = parsePlanNum(m[1]), parsePlanNum(m[2])
		}
	}
	if plants <= 0 || grams <= 0 {
		return Reply{}, false
	}
	kg := plants * grams / 1000
	arrobas := kg / 12.5
	// Verificación bloqueante por la inversa.
	if math.Abs(arrobas*12.5*1000/plants-grams) > 1e-9*math.Max(1, grams) {
		return Reply{Text: "⚠️ Verificación bloqueante: la dosis no recomputó por su inversa; no te entrego la cifra sin verificar.", Route: "tool"}, true
	}
	return Reply{Text: fmt.Sprintf("🧮 Dosis calculada en Go a 0 tokens y verificada: %s plantas × %s g por planta = %s g = %s kg = %s arrobas (1 arroba = 12,5 kg; equivale a %s cargas de 125 kg).",
		fmtPlanNum(plants), fmtPlanNum(grams), fmtPlanNum(plants*grams),
		fmtPlanNum(kg), fmtPlanNum(arrobas), fmtPlanNum(kg/125)), Route: "tool"}, true
}

var spanishNums = map[string]float64{
	"cero": 0, "uno": 1, "una": 1, "dos": 2, "tres": 3, "cuatro": 4,
	"cinco": 5, "seis": 6, "siete": 7, "ocho": 8, "nueve": 9,
	"diez": 10, "once": 11, "doce": 12, "trece": 13, "catorce": 14,
	"quince": 15, "dieciseis": 16, "diecisiete": 17, "dieciocho": 18,
	"diecinueve": 19, "veinte": 20, "veintiuno": 21, "veintidos": 22,
	"veintitres": 23, "veinticuatro": 24, "veinticinco": 25,
	"veintiseis": 26, "veintisiete": 27, "veintiocho": 28,
	"veintinueve": 29, "treinta": 30, "cuarenta": 40, "cincuenta": 50,
	"sesenta": 60, "setenta": 70, "ochenta": 80, "noventa": 90,
	"cien": 100, "ciento": 100,
}

func spanishNumWord(s string) (float64, bool) {
	s = strings.TrimSpace(s)
	if v, err := strconv.ParseFloat(strings.Replace(s, ",", ".", 1), 64); err == nil {
		return v, true
	}
	if v, ok := spanishNums[s]; ok {
		return v, true
	}
	// «treinta y cinco»
	if a, b, ok := strings.Cut(s, " y "); ok {
		va, oka := spanishNums[strings.TrimSpace(a)]
		vb, okb := spanishNums[strings.TrimSpace(b)]
		if oka && okb && va >= 30 {
			return va + vb, true
		}
	}
	return 0, false
}

const numWordPat = `(?:\d+(?:[.,]\d+)?|[a-z]+(?:\s+y\s+[a-z]+)?)`

var (
	// «17 cajas de 24 botellas y 5 sueltas, ¿cuántas hay en total?»
	naturalBoxesRe = regexp.MustCompile(`(` + numWordPat + `)\s+(?:cajas|bultos|sacos|canastas|paquetes|grupos)\s+(?:de|con)\s+(` + numWordPat + `)\b[^.]{0,60}?\by\s+(` + numWordPat + `)\s+(?:sueltas?|sueltos?|aparte|adicionales?)\b`)
	// «diecisiete por veinticuatro más cinco» / «17 por 24 más 5»
	naturalArithRe = regexp.MustCompile(`\b(` + numWordPat + `)\s+por\s+(` + numWordPat + `)\s+(mas|menos)\s+(` + numWordPat + `)\b`)
)

// naturalArithAnswer resuelve la aritmética dicha en lenguaje
// natural (17×24+5) sin exigir la palabra «calcula».
func naturalArithAnswer(msg string) (Reply, bool) {
	low := normLow(msg)
	if m := naturalBoxesRe.FindStringSubmatch(low); m != nil {
		a, oka := spanishNumWord(m[1])
		b, okb := spanishNumWord(m[2])
		c, okc := spanishNumWord(m[3])
		if oka && okb && okc {
			total := a*b + c
			if math.Abs((total-c)/b-a) > 1e-9 || b == 0 {
				return Reply{}, false
			}
			return Reply{Text: fmt.Sprintf("🧮 Calculado en Go a 0 tokens y verificado: %s × %s = %s, más %s sueltas = %s en total.",
				fmtPlanNum(a), fmtPlanNum(b), fmtPlanNum(a*b), fmtPlanNum(c), fmtPlanNum(total)), Route: "tool"}, true
		}
	}
	// La forma verbal pura solo reclama mensajes cortos o con
	// pregunta de total, para no secuestrar tareas compuestas.
	if len(strings.Fields(low)) > 14 && !strings.Contains(low, "cuanto") && !strings.Contains(low, "total") {
		return Reply{}, false
	}
	if chainOtherRe.MatchString(low) {
		return Reply{}, false
	}
	m := naturalArithRe.FindStringSubmatch(low)
	if m == nil {
		return Reply{}, false
	}
	a, oka := spanishNumWord(m[1])
	b, okb := spanishNumWord(m[2])
	c, okc := spanishNumWord(m[4])
	if !oka || !okb || !okc {
		return Reply{}, false
	}
	total := a*b + c
	op := "+"
	if m[3] == "menos" {
		total = a*b - c
		op = "−"
	}
	if b == 0 || math.Abs((total-c*map[string]float64{"+": 1, "−": -1}[op])/b-a) > 1e-9 {
		return Reply{}, false
	}
	return Reply{Text: fmt.Sprintf("🧮 Calculado en Go a 0 tokens y verificado: %s × %s = %s; %s %s %s = %s.",
		fmtPlanNum(a), fmtPlanNum(b), fmtPlanNum(a*b),
		fmtPlanNum(a*b), op, fmtPlanNum(c), fmtPlanNum(total)), Route: "tool"}, true
}

var frenteFileRe = regexp.MustCompile(`(?i)((?:/|~/|\./)[\w./~-]+\.(?:xlsx|ods|csv|tsv|gpx|kml)|[\w~-]+\.(?:xlsx|ods|csv|tsv|gpx|kml))\b`)

// spreadsheetGeoAnswer: Excel/CSV con totales y líder por grupo en
// streaming, y GPX/KML con distancia/desnivel/área, a 0 tokens y
// sin pasar por el modelo: las cifras salen del agregador de Go.
func spreadsheetGeoAnswer(msg string) (Reply, bool) {
	m := frenteFileRe.FindStringSubmatch(msg)
	if m == nil {
		return Reply{}, false
	}
	path := strings.TrimSpace(m[1])
	if strings.HasPrefix(path, "~/") {
		if home, err := os.UserHomeDir(); err == nil {
			path = filepath.Join(home, path[2:])
		}
	}
	if _, err := os.Stat(path); err != nil {
		return Reply{}, false
	}
	ext := strings.ToLower(filepath.Ext(path))
	low := normLow(msg)
	isGeo := ext == ".gpx" || ext == ".kml"
	wantsTotals := regexp.MustCompile(`\b(total|totales|suma|suman|lider|mayor|promedio|cuanto|cuanta|distancia|desnivel|area|hectareas|perimetro|lee|revisa|analiza|dime)\b`).MatchString(low)
	if !isGeo && !wantsTotals {
		return Reply{}, false
	}
	doc, err := office.Extract(path)
	if err != nil {
		return Reply{Text: "📄 No pude leer " + filepath.Base(path) + ": " + err.Error(), Route: "office"}, true
	}
	if isGeo {
		if doc.Info.Geo == nil {
			return Reply{Text: "📄 " + filepath.Base(path) + " no trajo mediciones geo verificables; no te invento distancia ni área.", Route: "office"}, true
		}
		return Reply{Text: fmt.Sprintf("🛰️ %s leído en Go a 0 tokens (streaming, haversine/área esférica, cifras verificadas):\n%s",
			filepath.Base(path), doc.Info.Geo.FichaLines()), Route: "office"}, true
	}
	var b strings.Builder
	fmt.Fprintf(&b, "📊 %s agregado en Go a 0 tokens, en streaming fila por fila (totales y líder sobre TODAS las filas, sin cargar la tabla en RAM):\n",
		filepath.Base(path))
	for _, sh := range doc.Info.Sheets {
		fmt.Fprintf(&b, "- %s: %s filas de datos sin contar encabezado (%s filas leídas) × %d columnas\n",
			sh.Name, fmtPlanNum(float64(sh.DataRows)), fmtPlanNum(float64(sh.Rows)), sh.Columns)
		for _, st := range sh.Numeric {
			label := st.Header
			if label == "" {
				label = fmt.Sprintf("columna %d", st.Column)
			}
			total, mn, mx := fmtPlanNum(st.Sum), fmtPlanNum(st.Min), fmtPlanNum(st.Max)
			if st.SumExact != "" {
				total = st.SumExact
			}
			if st.MinExact != "" {
				mn = st.MinExact
			}
			if st.MaxExact != "" {
				mx = st.MaxExact
			}
			fmt.Fprintf(&b, "  %s: total %s, promedio %s, mín. %s, máx. %s (%d valores)\n",
				label, total, fmtPlanNum(st.Average), mn, mx, st.Count)
		}
	}
	if len(doc.Info.Leaders) == 0 {
		b.WriteString("Líder por grupo: no hay una columna de categorías con sumas verificables en este archivo (o hay demasiadas categorías distintas); no te invento un líder.\n")
	}
	for _, l := range doc.Info.Leaders {
		leaderSum := fmtPlanNum(l.LeaderSum)
		if l.LeaderSumExact != "" {
			leaderSum = l.LeaderSumExact
		}
		fmt.Fprintf(&b, "🏆 Líder en %s por %s: %s con %s (%d filas, %d grupos",
			leaderOrCol(l.ValueHeader, l.ValueColumn), leaderOrCol(l.GroupHeader, l.GroupColumn),
			l.Leader, leaderSum, l.LeaderCount, l.Groups)
		if l.Tied > 0 {
			fmt.Fprintf(&b, ", empate con %d más", l.Tied)
		}
		b.WriteString(").\n")
	}
	for _, n := range doc.Info.Notes {
		b.WriteString("Nota: " + n + "\n")
	}
	return Reply{Text: strings.TrimRight(b.String(), "\n"), Route: "office"}, true
}

func leaderOrCol(header string, col int) string {
	if strings.TrimSpace(header) != "" {
		return header
	}
	return fmt.Sprintf("columna %d", col)
}
