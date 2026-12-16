// Package biz es el núcleo determinista de Chase Negocios (M-316):
// ruta crítica CPM con holguras, PERT, valor ganado, salud de
// proyecto con reglas visibles, KPIs con fórmula segura y semáforo,
// punto de equilibrio y margen. Todo es Go stdlib, local y de
// 0 tokens: ninguna cifra se inventa; si falta un dato o hay una
// división por cero, la función lo dice con un error claro en vez
// de devolver un cero disfrazado.
//
// Sin paywall ni licencias: todo el paquete es libre. DuckDB no se
// embebe (peso/CGO); queda anotado como módulo opcional descargable
// futuro en docs/negocios.md.
package biz

import (
	"fmt"
	"math"
	"sort"
	"strconv"
	"strings"
	"unicode"
)

// ---------------------------------------------------------------------------
// Ruta crítica (CPM)
// ---------------------------------------------------------------------------

// Task es una tarea del grafo CPM. Duration va en la unidad que el
// usuario declare (días por defecto en el chat); Deps son los IDs de
// las tareas que deben terminar antes de que esta empiece
// (finish-to-start, sin lag en esta fase).
type Task struct {
	ID       string
	Name     string
	Duration float64
	Deps     []string
}

// CPMResult trae la duración mínima del proyecto, la ruta crítica
// (holgura cero, en orden topológico) y por tarea: inicio/fin
// tempranos (ES/EF), inicio/fin tardíos (LS/LF) y holgura total.
type CPMResult struct {
	Duration float64
	Critical []string
	Order    []string
	ES       map[string]float64
	EF       map[string]float64
	LS       map[string]float64
	LF       map[string]float64
	Float    map[string]float64
}

// CriticalPath calcula CPM con paso hacia adelante y hacia atrás.
// Errores claros: sin tareas, ID duplicado o vacío, duración
// negativa o no finita, dependencia desconocida, auto-dependencia
// y ciclo de dependencias (nombra las tareas atrapadas en el ciclo).
func CriticalPath(tasks []Task) (CPMResult, error) {
	if len(tasks) == 0 {
		return CPMResult{}, fmt.Errorf("ruta crítica: no hay tareas")
	}
	byID := make(map[string]Task, len(tasks))
	for _, t := range tasks {
		id := strings.TrimSpace(t.ID)
		if id == "" {
			return CPMResult{}, fmt.Errorf("ruta crítica: tarea con ID vacío")
		}
		if _, dup := byID[id]; dup {
			return CPMResult{}, fmt.Errorf("ruta crítica: ID duplicado %q", id)
		}
		if t.Duration < 0 || math.IsNaN(t.Duration) || math.IsInf(t.Duration, 0) {
			return CPMResult{}, fmt.Errorf("ruta crítica: duración inválida en %q", id)
		}
		t.ID = id
		byID[id] = t
	}
	succ := make(map[string][]string, len(tasks))
	indeg := make(map[string]int, len(tasks))
	for id := range byID {
		indeg[id] = 0
	}
	for _, t := range byID {
		seen := map[string]bool{}
		for _, d := range t.Deps {
			d = strings.TrimSpace(d)
			if d == t.ID {
				return CPMResult{}, fmt.Errorf("ruta crítica: %q depende de sí misma", t.ID)
			}
			if _, ok := byID[d]; !ok {
				return CPMResult{}, fmt.Errorf("ruta crítica: %q depende de %q, que no existe", t.ID, d)
			}
			if seen[d] {
				continue
			}
			seen[d] = true
			succ[d] = append(succ[d], t.ID)
			indeg[t.ID]++
		}
	}
	// Kahn con cola ordenada: salida determinista.
	var ready []string
	for id, d := range indeg {
		if d == 0 {
			ready = append(ready, id)
		}
	}
	sort.Strings(ready)
	var order []string
	for len(ready) > 0 {
		id := ready[0]
		ready = ready[1:]
		order = append(order, id)
		next := append([]string(nil), succ[id]...)
		sort.Strings(next)
		for _, s := range next {
			indeg[s]--
			if indeg[s] == 0 {
				ready = append(ready, s)
			}
		}
		sort.Strings(ready)
	}
	if len(order) != len(byID) {
		var stuck []string
		for id, d := range indeg {
			if d > 0 {
				stuck = append(stuck, id)
			}
		}
		sort.Strings(stuck)
		return CPMResult{}, fmt.Errorf("ruta crítica: ciclo de dependencias entre %s", strings.Join(stuck, ", "))
	}
	res := CPMResult{
		Order: order,
		ES:    map[string]float64{}, EF: map[string]float64{},
		LS: map[string]float64{}, LF: map[string]float64{},
		Float: map[string]float64{},
	}
	for _, id := range order {
		es := 0.0
		for _, d := range byID[id].Deps {
			if ef := res.EF[strings.TrimSpace(d)]; ef > es {
				es = ef
			}
		}
		res.ES[id] = es
		res.EF[id] = es + byID[id].Duration
		if res.EF[id] > res.Duration {
			res.Duration = res.EF[id]
		}
	}
	for i := len(order) - 1; i >= 0; i-- {
		id := order[i]
		lf := res.Duration
		if len(succ[id]) > 0 {
			lf = math.Inf(1)
			for _, s := range succ[id] {
				if res.LS[s] < lf {
					lf = res.LS[s]
				}
			}
		}
		res.LF[id] = lf
		res.LS[id] = lf - byID[id].Duration
		res.Float[id] = res.LS[id] - res.ES[id]
		if math.Abs(res.Float[id]) < 1e-9 {
			res.Critical = append(res.Critical, id)
		}
	}
	// Critical quedó en orden inverso por el paso hacia atrás.
	for i, j := 0, len(res.Critical)-1; i < j; i, j = i+1, j-1 {
		res.Critical[i], res.Critical[j] = res.Critical[j], res.Critical[i]
	}
	return res, nil
}

// ---------------------------------------------------------------------------
// PERT
// ---------------------------------------------------------------------------

// PERTInput son las tres estimaciones de una tarea.
type PERTInput struct {
	Optimistic  float64
	MostLikely  float64
	Pessimistic float64
}

// PERT devuelve duración esperada (O+4M+P)/6 y desviación (P-O)/6.
func PERT(in PERTInput) (expected, sd float64, err error) {
	for _, v := range []float64{in.Optimistic, in.MostLikely, in.Pessimistic} {
		if v < 0 || math.IsNaN(v) || math.IsInf(v, 0) {
			return 0, 0, fmt.Errorf("PERT: estimaciones deben ser números >= 0")
		}
	}
	if in.Optimistic > in.MostLikely || in.MostLikely > in.Pessimistic {
		return 0, 0, fmt.Errorf("PERT: se exige optimista <= probable <= pesimista")
	}
	return (in.Optimistic + 4*in.MostLikely + in.Pessimistic) / 6,
		(in.Pessimistic - in.Optimistic) / 6, nil
}

// PERTProject suma esperados de una cadena y combina desviaciones
// como raíz de la suma de varianzas (supuesto: tareas
// independientes; se declara, no se esconde).
func PERTProject(items []PERTInput) (expected, sd float64, err error) {
	if len(items) == 0 {
		return 0, 0, fmt.Errorf("PERT: no hay tareas")
	}
	varSum := 0.0
	for _, it := range items {
		e, s, err := PERT(it)
		if err != nil {
			return 0, 0, err
		}
		expected += e
		varSum += s * s
	}
	return expected, math.Sqrt(varSum), nil
}

// ---------------------------------------------------------------------------
// Valor ganado (EVM)
// ---------------------------------------------------------------------------

// EVMInput: BAC presupuesto total, PV valor planeado al corte,
// EV valor ganado (avance real valorizado), AC costo real.
type EVMInput struct {
	BAC float64
	PV  float64
	EV  float64
	AC  float64
}

// EVMResult: los índices que no se pueden calcular (división por
// cero) quedan con su bandera Has* en false y nota explicativa;
// jamás se rellenan con 0 ni con 1.
type EVMResult struct {
	CV, SV     float64 // EV-AC, EV-PV
	CPI, SPI   float64
	HasCPI     bool
	HasSPI     bool
	EAC        float64 // BAC/CPI (supuesto: la eficiencia de costo sigue)
	EACAlt     float64 // AC+(BAC-EV) (supuesto: la desviación fue atípica)
	HasEAC     bool
	ETC        float64 // EAC-AC
	VAC        float64 // BAC-EAC
	TCPI       float64 // (BAC-EV)/(BAC-AC)
	HasTCPI    bool
	PctDone    float64 // EV/BAC*100
	HasPctDone bool
	Notes      []string
}

// EarnedValue calcula PV/EV/AC → CPI, SPI, EAC, VAC con
// interpretación honesta en español.
func EarnedValue(in EVMInput) (EVMResult, error) {
	for name, v := range map[string]float64{"BAC": in.BAC, "PV": in.PV, "EV": in.EV, "AC": in.AC} {
		if v < 0 || math.IsNaN(v) || math.IsInf(v, 0) {
			return EVMResult{}, fmt.Errorf("valor ganado: %s debe ser un número >= 0", name)
		}
	}
	r := EVMResult{CV: in.EV - in.AC, SV: in.EV - in.PV}
	if in.AC > 0 {
		r.CPI, r.HasCPI = in.EV/in.AC, true
	} else {
		r.Notes = append(r.Notes, "CPI sin dato: costo real (AC) es 0, no se divide por cero.")
	}
	if in.PV > 0 {
		r.SPI, r.HasSPI = in.EV/in.PV, true
	} else {
		r.Notes = append(r.Notes, "SPI sin dato: valor planeado (PV) es 0 al corte.")
	}
	if in.BAC > 0 {
		r.PctDone, r.HasPctDone = in.EV/in.BAC*100, true
	}
	r.EACAlt = in.AC + (in.BAC - in.EV)
	if r.HasCPI && r.CPI > 0 {
		r.EAC, r.HasEAC = in.BAC/r.CPI, true
		r.ETC = r.EAC - in.AC
		r.VAC = in.BAC - r.EAC
	} else {
		r.Notes = append(r.Notes, "EAC/VAC sin dato: necesitan un CPI válido y mayor que 0.")
	}
	if in.BAC-in.AC != 0 {
		r.TCPI, r.HasTCPI = (in.BAC-in.EV)/(in.BAC-in.AC), true
	} else {
		r.Notes = append(r.Notes, "TCPI sin dato: BAC-AC es 0 (ya se gastó todo el presupuesto).")
	}
	if r.HasCPI {
		switch {
		case r.CPI < 0.95:
			r.Notes = append(r.Notes, fmt.Sprintf("Costo: CPI %.2f — por cada 1,00 gastado se gana %.2f de valor; va sobrecosto.", r.CPI, r.CPI))
		case r.CPI > 1.05:
			r.Notes = append(r.Notes, fmt.Sprintf("Costo: CPI %.2f — se gana más valor del que cuesta; verificar que el avance (EV) no esté inflado.", r.CPI))
		default:
			r.Notes = append(r.Notes, fmt.Sprintf("Costo: CPI %.2f — cerca del presupuesto.", r.CPI))
		}
	}
	if r.HasSPI {
		switch {
		case r.SPI < 0.95:
			r.Notes = append(r.Notes, fmt.Sprintf("Tiempo: SPI %.2f — avance por debajo de lo planeado al corte; va atrasado.", r.SPI))
		case r.SPI > 1.05:
			r.Notes = append(r.Notes, fmt.Sprintf("Tiempo: SPI %.2f — avance por encima de lo planeado.", r.SPI))
		default:
			r.Notes = append(r.Notes, fmt.Sprintf("Tiempo: SPI %.2f — cerca del plan.", r.SPI))
		}
	}
	if r.HasEAC {
		r.Notes = append(r.Notes, "EAC = BAC/CPI supone que la eficiencia de costo actual se mantiene; EAC alternativo = AC+(BAC-EV) supone desviación atípica. Son escenarios, no promesas.")
	}
	return r, nil
}

// ---------------------------------------------------------------------------
// Salud de proyecto (reglas visibles)
// ---------------------------------------------------------------------------

// HealthInput reúne las señales; HasSPI/HasCPI distinguen "sin
// dato" de un índice en cero.
type HealthInput struct {
	SPI, CPI             float64
	HasSPI, HasCPI       bool
	OverdueMilestones    int
	BlockedTasks         int
	HighRisksUnmitigated int
}

// HealthResult: nivel verde|amarillo|rojo|sin_dato, motivos
// concretos y las reglas aplicadas, siempre visibles.
type HealthResult struct {
	Level   string
	Reasons []string
	Rules   []string
}

// HealthRules son las reglas públicas del semáforo; se muestran
// junto al resultado para que nadie crea que es una corazonada.
var HealthRules = []string{
	"rojo si SPI < 0,85 o CPI < 0,85 o hay hitos vencidos",
	"amarillo si SPI < 0,95 o CPI < 0,95 o hay tareas bloqueadas o riesgos altos sin mitigación",
	"verde en otro caso, solo si hay al menos una señal medida",
	"sin_dato si no hay SPI, CPI, hitos, bloqueos ni riesgos reportados",
}

// ProjectHealth aplica HealthRules tal cual.
func ProjectHealth(in HealthInput) HealthResult {
	r := HealthResult{Rules: HealthRules}
	measured := in.HasSPI || in.HasCPI || in.OverdueMilestones > 0 ||
		in.BlockedTasks > 0 || in.HighRisksUnmitigated > 0
	if !measured {
		r.Level = "sin_dato"
		r.Reasons = []string{"No hay señales medidas: sin SPI/CPI ni hitos, bloqueos o riesgos reportados no se pinta un verde inventado."}
		return r
	}
	red, yellow := false, false
	if in.HasSPI && in.SPI < 0.85 {
		red = true
		r.Reasons = append(r.Reasons, fmt.Sprintf("SPI %.2f < 0,85: atraso serio frente al plan.", in.SPI))
	} else if in.HasSPI && in.SPI < 0.95 {
		yellow = true
		r.Reasons = append(r.Reasons, fmt.Sprintf("SPI %.2f < 0,95: atraso leve.", in.SPI))
	}
	if in.HasCPI && in.CPI < 0.85 {
		red = true
		r.Reasons = append(r.Reasons, fmt.Sprintf("CPI %.2f < 0,85: sobrecosto serio.", in.CPI))
	} else if in.HasCPI && in.CPI < 0.95 {
		yellow = true
		r.Reasons = append(r.Reasons, fmt.Sprintf("CPI %.2f < 0,95: sobrecosto leve.", in.CPI))
	}
	if in.OverdueMilestones > 0 {
		red = true
		r.Reasons = append(r.Reasons, fmt.Sprintf("%d hito(s) vencido(s) sin cumplir.", in.OverdueMilestones))
	}
	if in.BlockedTasks > 0 {
		yellow = true
		r.Reasons = append(r.Reasons, fmt.Sprintf("%d tarea(s) bloqueada(s).", in.BlockedTasks))
	}
	if in.HighRisksUnmitigated > 0 {
		yellow = true
		r.Reasons = append(r.Reasons, fmt.Sprintf("%d riesgo(s) alto(s) sin mitigación.", in.HighRisksUnmitigated))
	}
	switch {
	case red:
		r.Level = "rojo"
	case yellow:
		r.Level = "amarillo"
	default:
		r.Level = "verde"
		r.Reasons = append(r.Reasons, "Ninguna regla de amarillo/rojo se disparó con las señales medidas.")
	}
	return r
}

// ---------------------------------------------------------------------------
// KPIs: catálogo mínimo, fórmula segura y semáforo vs meta
// ---------------------------------------------------------------------------

// KPI declara fórmula, unidad, meta y dirección. YellowBand es la
// tolerancia relativa para amarillo (0,10 = dentro del 10 % de la
// meta); si la meta es 0 se usa como banda absoluta.
type KPI struct {
	Key          string
	NameES       string
	NameEN       string
	Formula      string
	Unit         string
	Target       float64
	HigherBetter bool
	YellowBand   float64
}

// KPICatalog es el catálogo mínimo editable (las metas son puntos
// de partida declarados, no verdades universales).
func KPICatalog() []KPI {
	return []KPI{
		{Key: "margen_bruto_pct", NameES: "Margen bruto %", NameEN: "Gross margin %", Formula: "(ingreso - costo) / ingreso * 100", Unit: "%", Target: 30, HigherBetter: true, YellowBand: 0.15},
		{Key: "ticket_promedio", NameES: "Ticket promedio", NameEN: "Average ticket", Formula: "ingreso / ordenes", Unit: "moneda", Target: 0, HigherBetter: true, YellowBand: 0.10},
		{Key: "conversion_pct", NameES: "Conversión %", NameEN: "Conversion %", Formula: "ventas / prospectos * 100", Unit: "%", Target: 20, HigherBetter: true, YellowBand: 0.20},
		{Key: "churn_pct", NameES: "Abandono de clientes %", NameEN: "Customer churn %", Formula: "clientes_perdidos / clientes_inicio * 100", Unit: "%", Target: 5, HigherBetter: false, YellowBand: 0.20},
		{Key: "dso", NameES: "Días de cartera (DSO)", NameEN: "Days sales outstanding", Formula: "cartera / ingreso * dias", Unit: "días", Target: 30, HigherBetter: false, YellowBand: 0.20},
		{Key: "rotacion_inventario", NameES: "Rotación de inventario", NameEN: "Inventory turnover", Formula: "costo / inventario_promedio", Unit: "veces", Target: 6, HigherBetter: true, YellowBand: 0.20},
		{Key: "spi", NameES: "SPI (tiempo)", NameEN: "SPI (schedule)", Formula: "ev / pv", Unit: "índice", Target: 1, HigherBetter: true, YellowBand: 0.05},
		{Key: "cpi", NameES: "CPI (costo)", NameEN: "CPI (cost)", Formula: "ev / ac", Unit: "índice", Target: 1, HigherBetter: true, YellowBand: 0.05},
		{Key: "entregas_a_tiempo_pct", NameES: "Entregas a tiempo %", NameEN: "On-time delivery %", Formula: "a_tiempo / entregas * 100", Unit: "%", Target: 95, HigherBetter: true, YellowBand: 0.05},
		{Key: "retrabajo_pct", NameES: "Retrabajo %", NameEN: "Rework %", Formula: "retrabajos / entregas * 100", Unit: "%", Target: 5, HigherBetter: false, YellowBand: 0.20},
	}
}

// KPISemaforo compara valor contra meta: verde|amarillo|rojo.
// Con meta 0 y HigherBetter (ticket promedio) no hay semáforo
// honesto sin meta del usuario: devuelve "sin_meta".
func KPISemaforo(k KPI, value float64) string {
	if math.IsNaN(value) || math.IsInf(value, 0) {
		return "sin_dato"
	}
	if k.Target == 0 && k.HigherBetter {
		return "sin_meta"
	}
	band := k.YellowBand
	if band <= 0 {
		band = 0.10
	}
	tol := math.Abs(k.Target) * band
	if k.Target == 0 {
		tol = band
	}
	if k.HigherBetter {
		switch {
		case value >= k.Target:
			return "verde"
		case value >= k.Target-tol:
			return "amarillo"
		default:
			return "rojo"
		}
	}
	switch {
	case value <= k.Target:
		return "verde"
	case value <= k.Target+tol:
		return "amarillo"
	default:
		return "rojo"
	}
}

// EvalFormula evalúa una fórmula KPI segura: números, variables,
// + - * /, paréntesis, menos unario y funciones sum/avg/min/max/
// count/median sobre series nombradas. Nada de código arbitrario.
// División por cero, variable desconocida o serie vacía devuelven
// error "sin_dato: ..." en vez de un número inventado.
func EvalFormula(formula string, vars map[string]float64, series map[string][]float64) (float64, error) {
	p := &formulaParser{s: formula, vars: vars, series: series}
	v, err := p.expr()
	if err != nil {
		return 0, err
	}
	p.skip()
	if p.i < len(p.s) {
		return 0, fmt.Errorf("fórmula: sobra %q al final", strings.TrimSpace(p.s[p.i:]))
	}
	if math.IsNaN(v) || math.IsInf(v, 0) {
		return 0, fmt.Errorf("sin_dato: la fórmula produjo un valor no finito")
	}
	return v, nil
}

type formulaParser struct {
	s      string
	i      int
	vars   map[string]float64
	series map[string][]float64
}

func (p *formulaParser) skip() {
	for p.i < len(p.s) && (p.s[p.i] == ' ' || p.s[p.i] == '\t') {
		p.i++
	}
}

func (p *formulaParser) expr() (float64, error) {
	v, err := p.term()
	if err != nil {
		return 0, err
	}
	for {
		p.skip()
		if p.i >= len(p.s) || (p.s[p.i] != '+' && p.s[p.i] != '-') {
			return v, nil
		}
		op := p.s[p.i]
		p.i++
		rhs, err := p.term()
		if err != nil {
			return 0, err
		}
		if op == '+' {
			v += rhs
		} else {
			v -= rhs
		}
	}
}

func (p *formulaParser) term() (float64, error) {
	v, err := p.factor()
	if err != nil {
		return 0, err
	}
	for {
		p.skip()
		if p.i >= len(p.s) || (p.s[p.i] != '*' && p.s[p.i] != '/') {
			return v, nil
		}
		op := p.s[p.i]
		p.i++
		rhs, err := p.factor()
		if err != nil {
			return 0, err
		}
		if op == '*' {
			v *= rhs
		} else {
			if rhs == 0 {
				return 0, fmt.Errorf("sin_dato: división por cero en la fórmula")
			}
			v /= rhs
		}
	}
}

func (p *formulaParser) factor() (float64, error) {
	p.skip()
	if p.i >= len(p.s) {
		return 0, fmt.Errorf("fórmula: terminó de golpe, falta un valor")
	}
	c := p.s[p.i]
	switch {
	case c == '-':
		p.i++
		v, err := p.factor()
		return -v, err
	case c == '+':
		p.i++
		return p.factor()
	case c == '(':
		p.i++
		v, err := p.expr()
		if err != nil {
			return 0, err
		}
		p.skip()
		if p.i >= len(p.s) || p.s[p.i] != ')' {
			return 0, fmt.Errorf("fórmula: falta cerrar paréntesis")
		}
		p.i++
		return v, nil
	case c >= '0' && c <= '9' || c == '.':
		start := p.i
		for p.i < len(p.s) && (p.s[p.i] >= '0' && p.s[p.i] <= '9' || p.s[p.i] == '.') {
			p.i++
		}
		return strconv.ParseFloat(p.s[start:p.i], 64)
	case c == '_' || unicode.IsLetter(rune(c)):
		start := p.i
		for p.i < len(p.s) {
			r := rune(p.s[p.i])
			if r == '_' || unicode.IsLetter(r) || unicode.IsDigit(r) {
				p.i++
			} else {
				break
			}
		}
		name := strings.ToLower(p.s[start:p.i])
		p.skip()
		if p.i < len(p.s) && p.s[p.i] == '(' {
			return p.callFunc(name)
		}
		v, ok := p.vars[name]
		if !ok {
			return 0, fmt.Errorf("sin_dato: falta la variable %q", name)
		}
		return v, nil
	default:
		return 0, fmt.Errorf("fórmula: carácter no permitido %q", string(c))
	}
}

func (p *formulaParser) callFunc(name string) (float64, error) {
	switch name {
	case "sum", "avg", "min", "max", "count", "median":
	default:
		return 0, fmt.Errorf("fórmula: función no permitida %q (sum, avg, min, max, count, median)", name)
	}
	p.i++ // '('
	p.skip()
	start := p.i
	for p.i < len(p.s) {
		r := rune(p.s[p.i])
		if r == '_' || unicode.IsLetter(r) || unicode.IsDigit(r) {
			p.i++
		} else {
			break
		}
	}
	seriesName := strings.ToLower(p.s[start:p.i])
	p.skip()
	if p.i >= len(p.s) || p.s[p.i] != ')' {
		return 0, fmt.Errorf("fórmula: %s(...) espera un solo nombre de serie", name)
	}
	p.i++
	vals, ok := p.series[seriesName]
	if !ok || len(vals) == 0 {
		return 0, fmt.Errorf("sin_dato: serie %q vacía o ausente", seriesName)
	}
	switch name {
	case "count":
		return float64(len(vals)), nil
	case "sum", "avg":
		sum := 0.0
		for _, v := range vals {
			sum += v
		}
		if name == "avg" {
			return sum / float64(len(vals)), nil
		}
		return sum, nil
	case "min", "max":
		best := vals[0]
		for _, v := range vals[1:] {
			if name == "min" && v < best || name == "max" && v > best {
				best = v
			}
		}
		return best, nil
	default: // median
		sorted := append([]float64(nil), vals...)
		sort.Float64s(sorted)
		n := len(sorted)
		if n%2 == 1 {
			return sorted[n/2], nil
		}
		return (sorted[n/2-1] + sorted[n/2]) / 2, nil
	}
}

// ---------------------------------------------------------------------------
// Punto de equilibrio y margen
// ---------------------------------------------------------------------------

// BreakEvenInput: costos fijos del periodo, precio por unidad y
// costo variable por unidad, todos en la misma moneda.
type BreakEvenInput struct {
	FixedCosts   float64
	Price        float64
	VariableCost float64
}

// BreakEvenResult: unidades para no perder ni ganar, ingreso en
// ese punto, margen de contribución por unidad y su %.
type BreakEvenResult struct {
	Units         float64
	Revenue       float64
	MarginPerUnit float64
	MarginPct     float64
}

// BreakEven calcula el punto de equilibrio. Si el precio no supera
// el costo variable, no existe: se dice, no se inventa.
func BreakEven(in BreakEvenInput) (BreakEvenResult, error) {
	if in.FixedCosts < 0 || in.Price <= 0 || in.VariableCost < 0 {
		return BreakEvenResult{}, fmt.Errorf("punto de equilibrio: fijos >= 0, precio > 0 y costo variable >= 0")
	}
	margin := in.Price - in.VariableCost
	if margin <= 0 {
		return BreakEvenResult{}, fmt.Errorf("punto de equilibrio: no existe, el precio (%.2f) no supera el costo variable (%.2f); cada unidad pierde", in.Price, in.VariableCost)
	}
	units := in.FixedCosts / margin
	return BreakEvenResult{
		Units:         units,
		Revenue:       units * in.Price,
		MarginPerUnit: margin,
		MarginPct:     margin / in.Price * 100,
	}, nil
}

// GrossMargin devuelve margen bruto en moneda y %.
func GrossMargin(revenue, cost float64) (amount, pct float64, err error) {
	if revenue <= 0 {
		return 0, 0, fmt.Errorf("margen: ingreso debe ser > 0 (sin ingreso no hay margen %%)")
	}
	if cost < 0 {
		return 0, 0, fmt.Errorf("margen: costo no puede ser negativo")
	}
	amount = revenue - cost
	return amount, amount / revenue * 100, nil
}
