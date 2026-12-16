package tools

// Cableado en chat de Chase Negocios + Trading analítico paper
// (M-316), a 0 tokens y en español natural. Solo reclama el
// mensaje cuando la intención es clara (valor ganado, ruta
// crítica, kpi, pareto, rfm, correlación, franja de trading…);
// si faltan datos devuelve el formato con ejemplo en vez de
// dejar que el modelo improvise la aritmética. Todo libre, sin
// paywall. Trading: solo análisis/paper/registro, cero dinero
// real y cero promesas de ganancia.

import (
	"fmt"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/iglm/chase/internal/biz"
	"github.com/iglm/chase/internal/trading"
)

var bizKVRe = regexp.MustCompile(`([a-z][a-z0-9_]*)\s*=\s*(-?[0-9]+(?:[.,][0-9]+)?)`)
var bizNumRe = regexp.MustCompile(`-?[0-9]+(?:[.,][0-9]+)?`)

func bizParseNum(s string) float64 {
	v, _ := strconv.ParseFloat(strings.Replace(s, ",", ".", 1), 64)
	return v
}

func bizKVs(folded string) map[string]float64 {
	out := map[string]float64{}
	for _, m := range bizKVRe.FindAllStringSubmatch(folded, -1) {
		out[m[1]] = bizParseNum(m[2])
	}
	return out
}

func bizFmt(v float64) string {
	s := strconv.FormatFloat(v, 'f', 2, 64)
	s = strings.TrimRight(strings.TrimRight(s, "0"), ".")
	if s == "-0" {
		s = "0"
	}
	return strings.Replace(s, ".", ",", 1)
}

var bizWordRe = map[string]*regexp.Regexp{
	"pert": regexp.MustCompile(`\bpert\b`),
	"kpi":  regexp.MustCompile(`\bkpis?\b`),
	"rfm":  regexp.MustCompile(`\brfm\b`),
}

func tryBizTrading(payload, folded string) (string, bool) {
	switch {
	case strings.Contains(folded, "valor ganado") || strings.Contains(folded, "earned value"):
		return bizEarnedValue(folded), true
	case strings.Contains(folded, "ruta critica") || strings.Contains(folded, "critical path"):
		return bizCriticalPath(folded), true
	case strings.Contains(folded, "salud del proyecto") || strings.Contains(folded, "project health"):
		return bizHealth(folded), true
	case strings.Contains(folded, "punto de equilibrio") || strings.Contains(folded, "break even") || strings.Contains(folded, "breakeven"):
		return bizBreakEven(folded), true
	case strings.Contains(folded, "margen bruto"):
		return bizMargin(folded), true
	case strings.Contains(folded, "pareto") || strings.Contains(folded, "analisis abc"):
		return bizPareto(payload, folded), true
	case bizWordRe["rfm"].MatchString(folded):
		return bizRFM(payload), true
	case strings.Contains(folded, "franja de trading") || strings.Contains(folded, "calendario economico") || strings.Contains(folded, "puedo operar"):
		return bizTradingWindow(payload, folded), true
	case strings.Contains(folded, "correlacion") && !strings.Contains(folded, "grafica"):
		return bizCorrelation(folded), true
	case strings.Contains(folded, "linea base ar") || strings.Contains(folded, "arima"):
		return bizARBaseline(folded), true
	case bizWordRe["pert"].MatchString(folded):
		return bizPERT(folded), true
	case bizWordRe["kpi"].MatchString(folded):
		return bizKPI(folded), true
	}
	return "", false
}

func bizEarnedValue(folded string) string {
	kv := bizKVs(folded)
	bac, okBAC := kv["bac"]
	pv, okPV := kv["pv"]
	ev, okEV := kv["ev"]
	ac, okAC := kv["ac"]
	if !(okBAC && okPV && okEV && okAC) {
		return "Valor ganado (0 tokens): dime presupuesto total y corte así:\n" +
			"«valor ganado: bac=100000000 pv=50000000 ev=40000000 ac=50000000»\n" +
			"BAC = presupuesto total · PV = valor planeado al corte · EV = avance real valorizado · AC = costo real. Sin esos 4 datos no invento el índice."
	}
	r, err := biz.EarnedValue(biz.EVMInput{BAC: bac, PV: pv, EV: ev, AC: ac})
	if err != nil {
		return "Valor ganado: " + err.Error()
	}
	var b strings.Builder
	fmt.Fprintf(&b, "Valor ganado (0 tokens): avance %s%% del presupuesto. CV=%s · SV=%s", bizFmt(r.PctDone), bizFmt(r.CV), bizFmt(r.SV))
	if r.HasCPI {
		fmt.Fprintf(&b, " · CPI=%s", bizFmt(r.CPI))
	}
	if r.HasSPI {
		fmt.Fprintf(&b, " · SPI=%s", bizFmt(r.SPI))
	}
	if r.HasEAC {
		fmt.Fprintf(&b, " · EAC=%s · VAC=%s", bizFmt(r.EAC), bizFmt(r.VAC))
	}
	fmt.Fprintf(&b, " · EAC alternativo=%s.", bizFmt(r.EACAlt))
	for _, n := range r.Notes {
		b.WriteString("\n• " + n)
	}
	return b.String()
}

func bizCriticalPath(folded string) string {
	// Formato: ruta critica: a:3; b:5; c:2>a; d:1>b,c
	idx := strings.Index(folded, ":")
	if idx < 0 {
		return bizCriticalPathUsage()
	}
	var tasks []biz.Task
	for _, seg := range strings.Split(folded[idx+1:], ";") {
		seg = strings.TrimSpace(seg)
		if seg == "" {
			continue
		}
		parts := strings.SplitN(seg, ":", 2)
		if len(parts) != 2 {
			return bizCriticalPathUsage()
		}
		id := strings.TrimSpace(parts[0])
		rest := strings.TrimSpace(parts[1])
		var deps []string
		if gt := strings.Index(rest, ">"); gt >= 0 {
			for _, d := range strings.Split(rest[gt+1:], ",") {
				if d = strings.TrimSpace(d); d != "" {
					deps = append(deps, d)
				}
			}
			rest = strings.TrimSpace(rest[:gt])
		}
		dur, err := strconv.ParseFloat(strings.Replace(rest, ",", ".", 1), 64)
		if err != nil || id == "" {
			return bizCriticalPathUsage()
		}
		tasks = append(tasks, biz.Task{ID: id, Duration: dur, Deps: deps})
	}
	if len(tasks) == 0 {
		return bizCriticalPathUsage()
	}
	res, err := biz.CriticalPath(tasks)
	if err != nil {
		return "Ruta crítica: " + err.Error()
	}
	var b strings.Builder
	fmt.Fprintf(&b, "Ruta crítica (0 tokens): duración mínima %s. Críticas (holgura 0): %s.\n", bizFmt(res.Duration), strings.Join(res.Critical, " → "))
	ids := append([]string(nil), res.Order...)
	sort.Strings(ids)
	for _, id := range ids {
		fmt.Fprintf(&b, "• %s: inicio temprano %s, fin temprano %s, holgura %s\n", id, bizFmt(res.ES[id]), bizFmt(res.EF[id]), bizFmt(res.Float[id]))
	}
	b.WriteString("Si una tarea crítica se atrasa, se atrasa todo el proyecto; las demás tienen holgura para absorber.")
	return b.String()
}

func bizCriticalPathUsage() string {
	return "Ruta crítica CPM (0 tokens). Formato: «ruta crítica: permiso:3; obra:5>permiso; apertura:1>obra; pintura:2» " +
		"(nombre:duración y tras > las tareas que deben terminar antes, separadas por coma). Las duraciones van en la unidad que uses, días por ejemplo."
}

func bizPERT(folded string) string {
	kv := bizKVs(folded)
	o, okO := kv["optimista"]
	m, okM := kv["probable"]
	p, okP := kv["pesimista"]
	if !(okO && okM && okP) {
		return "PERT (0 tokens): «pert: optimista=2 probable=5 pesimista=14». Devuelve duración esperada (O+4M+P)/6 y desviación (P-O)/6."
	}
	e, sd, err := biz.PERT(biz.PERTInput{Optimistic: o, MostLikely: m, Pessimistic: p})
	if err != nil {
		return "PERT: " + err.Error()
	}
	return fmt.Sprintf("PERT (0 tokens): duración esperada %s, desviación %s. Lectura honesta: lo normal es caer cerca de %s ± %s; el pesimista %s sigue siendo posible, no es una promesa de fecha.",
		bizFmt(e), bizFmt(sd), bizFmt(e), bizFmt(sd), bizFmt(p))
}

func bizHealth(folded string) string {
	kv := bizKVs(folded)
	in := biz.HealthInput{}
	if v, ok := kv["spi"]; ok {
		in.SPI, in.HasSPI = v, true
	}
	if v, ok := kv["cpi"]; ok {
		in.CPI, in.HasCPI = v, true
	}
	in.OverdueMilestones = int(kv["hitos_vencidos"])
	in.BlockedTasks = int(kv["bloqueadas"])
	in.HighRisksUnmitigated = int(kv["riesgos_altos"])
	h := biz.ProjectHealth(in)
	var b strings.Builder
	fmt.Fprintf(&b, "Salud del proyecto (0 tokens): %s.\n", strings.ToUpper(h.Level))
	for _, r := range h.Reasons {
		b.WriteString("• " + r + "\n")
	}
	b.WriteString("Reglas visibles: " + strings.Join(h.Rules, "; ") + ".")
	if !in.HasSPI && !in.HasCPI {
		b.WriteString("\nEjemplo completo: «salud del proyecto: spi=0,78 cpi=1,04 hitos_vencidos=1 bloqueadas=2 riesgos_altos=1».")
	}
	return b.String()
}

func bizBreakEven(folded string) string {
	kv := bizKVs(folded)
	fixed, okF := kv["fijos"]
	price, okP := kv["precio"]
	variable, okV := kv["variable"]
	if !(okF && okP && okV) {
		return "Punto de equilibrio (0 tokens): «punto de equilibrio: fijos=1000000 precio=50000 variable=30000» (costos fijos del periodo, precio por unidad, costo variable por unidad, misma moneda)."
	}
	r, err := biz.BreakEven(biz.BreakEvenInput{FixedCosts: fixed, Price: price, VariableCost: variable})
	if err != nil {
		return "Punto de equilibrio: " + err.Error()
	}
	return fmt.Sprintf("Punto de equilibrio (0 tokens): %s unidades (ingreso %s). Cada unidad deja %s de margen de contribución (%s%% del precio). Por debajo de %s unidades se pierde; por encima, cada unidad extra aporta %s antes de otros gastos.",
		bizFmt(r.Units), bizFmt(r.Revenue), bizFmt(r.MarginPerUnit), bizFmt(r.MarginPct), bizFmt(r.Units), bizFmt(r.MarginPerUnit))
}

func bizMargin(folded string) string {
	kv := bizKVs(folded)
	revenue, okR := kv["ingreso"]
	cost, okC := kv["costo"]
	if !(okR && okC) {
		return "Margen bruto (0 tokens): «margen bruto: ingreso=1000000 costo=700000»."
	}
	amount, pct, err := biz.GrossMargin(revenue, cost)
	if err != nil {
		return "Margen bruto: " + err.Error()
	}
	return fmt.Sprintf("Margen bruto (0 tokens): %s (%s%% del ingreso). Es antes de costos fijos, impuestos y financiación; no es la utilidad final.", bizFmt(amount), bizFmt(pct))
}

func bizKPI(folded string) string {
	catalog := biz.KPICatalog()
	kv := bizKVs(folded)
	for _, k := range catalog {
		if !strings.Contains(folded, k.Key) {
			continue
		}
		if len(kv) == 0 {
			return fmt.Sprintf("KPI %s (0 tokens): fórmula «%s», unidad %s, meta de partida %s (%s mejor). Dame las variables así: «kpi %s ingreso=1000 costo=700». La meta es editable: no es una verdad universal.",
				k.NameES, k.Formula, k.Unit, bizFmt(k.Target), map[bool]string{true: "mayor", false: "menor"}[k.HigherBetter], k.Key)
		}
		v, err := biz.EvalFormula(k.Formula, kv, nil)
		if err != nil {
			return fmt.Sprintf("KPI %s: %s. Fórmula: %s.", k.NameES, err.Error(), k.Formula)
		}
		return fmt.Sprintf("KPI %s (0 tokens): %s %s · semáforo %s frente a meta %s. Fórmula usada: %s. Si tu meta es otra, el semáforo cambia: dime la meta y lo recalculo.",
			k.NameES, bizFmt(v), k.Unit, biz.KPISemaforo(k, v), bizFmt(k.Target), k.Formula)
	}
	var b strings.Builder
	b.WriteString("KPIs disponibles (0 tokens, catálogo mínimo editable):\n")
	for _, k := range catalog {
		fmt.Fprintf(&b, "• %s (%s): %s · meta %s %s\n", k.Key, k.NameES, k.Formula, bizFmt(k.Target), k.Unit)
	}
	b.WriteString("Uso: «kpi margen_bruto_pct ingreso=1000 costo=700». División por cero o variable ausente = sin_dato declarado, nunca un 0 inventado.")
	return b.String()
}

func bizPareto(payload, folded string) string {
	// Formato en chat: pareto: cafe=80 panela=15 cacao=5
	// o CSV pegado tras pareto: con filas nombre,monto.
	kv := bizKVs(folded)
	var items []biz.NamedAmount
	skipped := 0
	if len(kv) >= 2 {
		for name, amount := range kv {
			items = append(items, biz.NamedAmount{Name: name, Amount: amount})
		}
	} else if idx := strings.Index(payload, ":"); idx >= 0 && strings.Contains(payload[idx:], ",") {
		var err error
		items, skipped, err = biz.ParseNamedAmountsCSV(strings.NewReader(strings.TrimSpace(payload[idx+1:])))
		if err != nil {
			return "Pareto: " + err.Error()
		}
	}
	if len(items) == 0 {
		return "Pareto/ABC (0 tokens): «pareto: cafe=80 panela=15 cacao=5» o pega un CSV nombre,monto tras «pareto:». Clase A acumula ~80 % del total, B hasta ~95 %, C el resto."
	}
	rows, err := biz.Pareto(items)
	if err != nil {
		return "Pareto: " + err.Error()
	}
	var b strings.Builder
	b.WriteString("Pareto/ABC (0 tokens):\n")
	for _, r := range rows {
		fmt.Fprintf(&b, "• [%s] %s: %s (%s%%, acumulado %s%%)\n", r.Class, r.Name, bizFmt(r.Amount), bizFmt(r.SharePct), bizFmt(r.CumPct))
	}
	if skipped > 0 {
		fmt.Fprintf(&b, "Filas omitidas por ilegibles: %d (no se rellenaron).\n", skipped)
	}
	b.WriteString("Lectura: cuida primero la clase A; es donde un error o una mejora más pesa.")
	return b.String()
}

func bizRFM(payload string) string {
	idx := strings.Index(payload, ":")
	if idx < 0 || !strings.Contains(payload[idx:], ",") {
		return "RFM (0 tokens): pega tus ventas así:\nrfm:\ncliente,fecha,monto\nAna,2026-12-01,100000\nAna,2026-12-10,50000\nLuis,2026-06-01,20000\n" +
			"Calculo recencia, frecuencia y monto por cliente con puntajes 1-5 por quintiles y segmento (campeones, leales, en riesgo, dormidos…). Tus datos no salen del equipo."
	}
	txs, skipped, err := biz.ParseTransactionsCSV(strings.NewReader(strings.TrimSpace(payload[idx+1:])))
	if err != nil {
		return "RFM: " + err.Error()
	}
	rows, err := biz.RFM(txs, time.Time{})
	if err != nil {
		return "RFM: " + err.Error()
	}
	var b strings.Builder
	fmt.Fprintf(&b, "RFM (0 tokens, corte = última compra del archivo): %d cliente(s).\n", len(rows))
	limit := len(rows)
	if limit > 20 {
		limit = 20
	}
	for _, r := range rows[:limit] {
		fmt.Fprintf(&b, "• %s [%s] R=%d F=%d M=%d · última compra hace %d días · %d compra(s) · total %s\n",
			r.Customer, r.Segment, r.R, r.F, r.M, r.RecencyDays, r.Frequency, bizFmt(r.Monetary))
	}
	if len(rows) > limit {
		fmt.Fprintf(&b, "… y %d cliente(s) más.\n", len(rows)-limit)
	}
	if skipped > 0 {
		fmt.Fprintf(&b, "Filas omitidas por ilegibles: %d.\n", skipped)
	}
	if len(rows) < 5 {
		b.WriteString("Ojo: con menos de 5 clientes los quintiles son gruesos; tómalo como orientación.\n")
	}
	b.WriteString("Segmentos: campeones = recientes, frecuentes y de buen monto; en_riesgo = compraban seguido y se enfriaron; dormidos = hace mucho que no vuelven.")
	return b.String()
}

func bizCorrelation(folded string) string {
	// Formato: correlacion: 1 2 3 4 | 2 4 6 8
	idx := strings.Index(folded, ":")
	if idx < 0 || !strings.Contains(folded[idx:], "|") {
		return "Correlación (0 tokens): «correlación: 1 2 3 4 5 | 2 4 6 8 10» (dos series separadas por |). " +
			"Para activos usa retornos, no precios: dos precios que suben por tendencia correlacionan bonito y engañan. Correlación no es causalidad."
	}
	parts := strings.SplitN(folded[idx+1:], "|", 2)
	parse := func(s string) []float64 {
		var out []float64
		for _, m := range bizNumRe.FindAllString(s, -1) {
			out = append(out, bizParseNum(m))
		}
		return out
	}
	x, y := parse(parts[0]), parse(parts[1])
	pearson, err := trading.Pearson(x, y)
	if err != nil {
		return "Correlación: " + err.Error()
	}
	spearman, err := trading.Spearman(x, y)
	if err != nil {
		return "Correlación: " + err.Error()
	}
	return fmt.Sprintf("Correlación (0 tokens, %d puntos): Pearson %s · Spearman %s — %s. Es asociación en esta ventana, no causalidad ni promesa de que se mantenga; si dos posiciones correlacionan fuerte, en la práctica pueden ser la misma apuesta.",
		len(x), bizFmt(pearson), bizFmt(spearman), trading.CorrelationLabel(pearson))
}

func bizTradingWindow(payload, folded string) string {
	asset := ""
	for _, sym := range []string{"xauusd", "eurusd", "usdcop", "wti", "usoil", "adausd", "trxusd", "bnbusd", "oro", "petroleo"} {
		if strings.Contains(folded, sym) {
			asset = strings.ToUpper(sym)
			break
		}
	}
	at := time.Now()
	// Eventos pegados tras el primer salto de línea, formato CSV
	// del calendario: fecha_hora,nombre,moneda,impacto,activos.
	var events []trading.EconEvent
	skipped := 0
	if nl := strings.Index(payload, "\n"); nl >= 0 {
		evs, sk, err := trading.ParseEconEventsCSV(strings.NewReader(strings.TrimSpace(payload[nl+1:])))
		if err == nil {
			events, skipped = evs, sk
		}
	}
	res := trading.TradingWindow(events, at, asset, trading.WindowConfig{})
	var b strings.Builder
	label := map[string]string{"operar": "OPERAR", "precaucion": "PRECAUCIÓN", "no_operar": "NO OPERAR"}[res.Franja]
	fmt.Fprintf(&b, "Franja de trading (0 tokens, análisis/paper): %s", label)
	if asset != "" {
		fmt.Fprintf(&b, " para %s", asset)
	}
	b.WriteString(".\n")
	for _, r := range res.Reasons {
		b.WriteString("• " + r + "\n")
	}
	if res.NextEvent != nil {
		fmt.Fprintf(&b, "Próximo evento cargado: %s (%s, impacto %s) el %s.\n", res.NextEvent.Name, res.NextEvent.Currency, res.NextEvent.Impact, res.NextEvent.Time.Format("2006-01-02 15:04 MST"))
	}
	if skipped > 0 {
		fmt.Fprintf(&b, "Filas de calendario omitidas: %d.\n", skipped)
	}
	b.WriteString("Carga tu calendario pegando tras «franja de trading XAUUSD» una línea por evento: fecha_hora,nombre,moneda,impacto,activos (ej. 2026-12-16 15:30,CPI,USD,alto,XAUUSD|EURUSD; hora UTC si no lleva zona). Chase no scrapea ni inventa eventos. Esto es análisis y paper: ninguna franja promete ganancias y operar puede producir pérdidas.")
	return b.String()
}

func bizARBaseline(folded string) string {
	idx := strings.Index(folded, ":")
	var prices []float64
	if idx >= 0 {
		for _, m := range bizNumRe.FindAllString(folded[idx+1:], -1) {
			prices = append(prices, bizParseNum(m))
		}
	}
	if len(prices) < 21 {
		return "Línea base de serie temporal (0 tokens): pega al menos 21 precios así: «línea base ar: 100 101 100,5 …». " +
			"Ajusto un AR(p) sobre log-retornos por mínimos cuadrados con intervalo y error walk-forward. Ojo honesto: NO es ARIMA completo (sin parte MA ni diferenciación automática) y no predice el precio exacto."
	}
	res, err := trading.ARBaseline(prices, 0)
	if err != nil {
		return "Línea base AR: " + err.Error()
	}
	return fmt.Sprintf("Línea base AR(%d) (0 tokens, %d precios): próximo precio estimado %s, intervalo 80%% [%s, %s], 95%% [%s, %s]. Error walk-forward reciente: MAE de log-retorno %s en %d pasos sin fuga de futuro. %s",
		res.Order, len(prices), bizFmt(res.NextPrice), bizFmt(res.PriceLower80), bizFmt(res.PriceUpper80),
		bizFmt(res.PriceLower95), bizFmt(res.PriceUpper95), bizFmt(res.WalkForwardMAE), res.WalkForwardN, res.Disclaimer)
}
