package trading

// Analítica paper de Chase Trading (M-316): correlación rodante,
// calendario económico con franjas operar/precaución/no operar,
// línea base de serie temporal AR(p) honesta y registro paper con
// costos. Todo local, determinista y de 0 tokens.
//
// Límites duros de esta fase: solo análisis, paper y registro.
// Cero dinero real, cero promesas de ganancia. El calendario se
// alimenta de datos que el usuario carga (archivo o chat); Chase
// no scrapea fuentes ni inventa eventos. La línea base AR(p) NO
// es ARIMA completo: no estima parte MA ni diferenciación
// automática; se declara tal cual en cada salida.

import (
	"encoding/csv"
	"fmt"
	"io"
	"math"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/iglm/chase/internal/trading/broker"
)

// ---------------------------------------------------------------------------
// Retornos y correlación
// ---------------------------------------------------------------------------

// LogReturns devuelve ln(p[i]/p[i-1]). Precios <= 0 son error:
// un dato imposible se reporta, no se rellena en silencio.
func LogReturns(prices []float64) ([]float64, error) {
	if len(prices) < 2 {
		return nil, fmt.Errorf("retornos: se necesitan al menos 2 precios")
	}
	out := make([]float64, 0, len(prices)-1)
	for i, p := range prices {
		if p <= 0 || math.IsNaN(p) || math.IsInf(p, 0) {
			return nil, fmt.Errorf("retornos: precio inválido en la posición %d", i)
		}
		if i > 0 {
			out = append(out, math.Log(p/prices[i-1]))
		}
	}
	return out, nil
}

// Pearson es la correlación lineal entre dos series de igual
// longitud. Serie constante = correlación indefinida: error
// claro, no un 0 disfrazado.
func Pearson(x, y []float64) (float64, error) {
	if len(x) != len(y) {
		return 0, fmt.Errorf("correlación: series de distinta longitud (%d vs %d)", len(x), len(y))
	}
	if len(x) < 3 {
		return 0, fmt.Errorf("correlación: se necesitan al menos 3 puntos")
	}
	n := float64(len(x))
	var mx, my float64
	for i := range x {
		mx += x[i]
		my += y[i]
	}
	mx, my = mx/n, my/n
	var sxy, sxx, syy float64
	for i := range x {
		dx, dy := x[i]-mx, y[i]-my
		sxy += dx * dy
		sxx += dx * dx
		syy += dy * dy
	}
	if sxx == 0 || syy == 0 {
		return 0, fmt.Errorf("correlación: una serie es constante, la correlación no está definida")
	}
	return sxy / math.Sqrt(sxx*syy), nil
}

func ranks(v []float64) []float64 {
	idx := make([]int, len(v))
	for i := range idx {
		idx[i] = i
	}
	sort.SliceStable(idx, func(a, b int) bool { return v[idx[a]] < v[idx[b]] })
	out := make([]float64, len(v))
	for pos := 0; pos < len(idx); {
		end := pos
		for end+1 < len(idx) && v[idx[end+1]] == v[idx[pos]] {
			end++
		}
		avg := float64(pos+end)/2 + 1 // rango medio en empates, base 1
		for k := pos; k <= end; k++ {
			out[idx[k]] = avg
		}
		pos = end + 1
	}
	return out
}

// Spearman es la correlación de rangos (relación monótona, robusta
// a valores extremos). Correlación no es causalidad.
func Spearman(x, y []float64) (float64, error) {
	if len(x) != len(y) {
		return 0, fmt.Errorf("correlación: series de distinta longitud (%d vs %d)", len(x), len(y))
	}
	if len(x) < 3 {
		return 0, fmt.Errorf("correlación: se necesitan al menos 3 puntos")
	}
	return Pearson(ranks(x), ranks(y))
}

// RollingCorrelation devuelve la correlación en ventana móvil,
// alineada con la entrada y NaN en el calentamiento o donde la
// ventana sea constante. Úsala sobre retornos, no sobre precios.
func RollingCorrelation(x, y []float64, window int, spearman bool) ([]float64, error) {
	if len(x) != len(y) {
		return nil, fmt.Errorf("correlación rodante: series de distinta longitud (%d vs %d)", len(x), len(y))
	}
	if window < 3 {
		return nil, fmt.Errorf("correlación rodante: ventana mínima 3")
	}
	out := make([]float64, len(x))
	for i := range out {
		out[i] = math.NaN()
	}
	for i := window - 1; i < len(x); i++ {
		var v float64
		var err error
		if spearman {
			v, err = Spearman(x[i-window+1:i+1], y[i-window+1:i+1])
		} else {
			v, err = Pearson(x[i-window+1:i+1], y[i-window+1:i+1])
		}
		if err == nil {
			out[i] = v
		}
	}
	return out, nil
}

// CorrelationLabel traduce el coeficiente a palabras sin exagerar.
func CorrelationLabel(r float64) string {
	switch {
	case math.IsNaN(r):
		return "sin dato"
	case r >= 0.7:
		return "positiva fuerte (se mueven juntos; ojo, puede ser la misma apuesta)"
	case r >= 0.4:
		return "positiva moderada"
	case r > -0.4:
		return "débil o nula en esta ventana"
	case r > -0.7:
		return "negativa moderada"
	default:
		return "negativa fuerte (se mueven en contra)"
	}
}

// ---------------------------------------------------------------------------
// Calendario económico y franjas
// ---------------------------------------------------------------------------

// EconEvent es un evento cargado por el usuario. Impact:
// alto|medio|bajo. Assets vacío = afecta a todos los activos.
type EconEvent struct {
	Time     time.Time
	Name     string
	Currency string
	Impact   string
	Assets   []string
}

// WindowConfig son las ventanas de franja. Cero = valores por
// defecto del diseño (alto 30/30 min no operar; precaución 2 h
// alrededor de alto y 30/30 en medio).
type WindowConfig struct {
	HighNoTrade  time.Duration
	HighCaution  time.Duration
	MediumWindow time.Duration
}

func (c WindowConfig) withDefaults() WindowConfig {
	if c.HighNoTrade <= 0 {
		c.HighNoTrade = 30 * time.Minute
	}
	if c.HighCaution <= 0 {
		c.HighCaution = 2 * time.Hour
	}
	if c.MediumWindow <= 0 {
		c.MediumWindow = 30 * time.Minute
	}
	return c
}

// FranjaResult: franja vigente, motivos con el evento nombrado y
// el próximo evento relevante (si hay).
type FranjaResult struct {
	Franja    string // operar | precaucion | no_operar
	Reasons   []string
	NextEvent *EconEvent
}

func eventAffects(ev EconEvent, asset string) bool {
	if len(ev.Assets) == 0 || strings.TrimSpace(asset) == "" {
		return true
	}
	for _, a := range ev.Assets {
		if strings.EqualFold(strings.TrimSpace(a), strings.TrimSpace(asset)) {
			return true
		}
	}
	return false
}

// TradingWindow evalúa la franja en el instante at para un activo
// (vacío = todos). Sin eventos cargados devuelve "precaucion" con
// el motivo honesto: sin calendario no se finge vía libre.
func TradingWindow(events []EconEvent, at time.Time, asset string, cfg WindowConfig) FranjaResult {
	cfg = cfg.withDefaults()
	if len(events) == 0 {
		return FranjaResult{
			Franja:  "precaucion",
			Reasons: []string{"Sin calendario económico cargado: Chase no sabe si viene una noticia; trata el momento como precaución y carga tus eventos (CSV) para franjas reales."},
		}
	}
	res := FranjaResult{Franja: "operar"}
	var next *EconEvent
	for i := range events {
		ev := events[i]
		if !eventAffects(ev, asset) {
			continue
		}
		if ev.Time.After(at) && (next == nil || ev.Time.Before(next.Time)) {
			evCopy := ev
			next = &evCopy
		}
		diff := at.Sub(ev.Time)
		if diff < 0 {
			diff = -diff
		}
		impact := strings.ToLower(strings.TrimSpace(ev.Impact))
		switch impact {
		case "alto", "high":
			if diff <= cfg.HighNoTrade {
				res.Franja = "no_operar"
				res.Reasons = append(res.Reasons, fmt.Sprintf("Evento de impacto alto %q (%s) a %s de distancia: ventana de no operar (±%s).", ev.Name, ev.Currency, diff.Round(time.Minute), cfg.HighNoTrade))
			} else if diff <= cfg.HighCaution && res.Franja == "operar" {
				res.Franja = "precaucion"
				res.Reasons = append(res.Reasons, fmt.Sprintf("Evento de impacto alto %q (%s) en %s: precaución, tamaño reducido y spread más estricto.", ev.Name, ev.Currency, diff.Round(time.Minute)))
			}
		case "medio", "medium":
			if diff <= cfg.MediumWindow && res.Franja == "operar" {
				res.Franja = "precaucion"
				res.Reasons = append(res.Reasons, fmt.Sprintf("Evento de impacto medio %q (%s) cerca (%s): precaución.", ev.Name, ev.Currency, diff.Round(time.Minute)))
			}
		}
	}
	res.NextEvent = next
	if res.Franja == "operar" && len(res.Reasons) == 0 {
		res.Reasons = append(res.Reasons, "Ningún evento cargado cae en ventana de precaución o no operar para este activo.")
	}
	return res
}

// ParseEconEventsCSV lee el calendario que el usuario carga:
// fecha_hora,nombre,moneda,impacto,activos con encabezado.
// fecha_hora en RFC3339 (con zona) o "AAAA-MM-DD HH:MM" en UTC
// declarado. activos separados por "|" (vacío = todos).
func ParseEconEventsCSV(r io.Reader) (events []EconEvent, skipped int, err error) {
	cr := csv.NewReader(r)
	cr.FieldsPerRecord = -1
	cr.TrimLeadingSpace = true
	rows, err := cr.ReadAll()
	if err != nil {
		return nil, 0, err
	}
	for i, row := range rows {
		if len(row) < 4 {
			skipped++
			continue
		}
		t, terr := parseEventTime(row[0])
		if terr != nil {
			if i == 0 {
				continue // encabezado
			}
			skipped++
			continue
		}
		ev := EconEvent{
			Time:     t,
			Name:     strings.TrimSpace(row[1]),
			Currency: strings.ToUpper(strings.TrimSpace(row[2])),
			Impact:   strings.ToLower(strings.TrimSpace(row[3])),
		}
		if len(row) > 4 {
			for _, a := range strings.Split(row[4], "|") {
				if a = strings.TrimSpace(a); a != "" {
					ev.Assets = append(ev.Assets, a)
				}
			}
		}
		if ev.Name == "" {
			skipped++
			continue
		}
		events = append(events, ev)
	}
	if len(events) == 0 {
		return nil, skipped, fmt.Errorf("calendario: no se encontró ningún evento válido (fecha_hora,nombre,moneda,impacto,activos)")
	}
	sort.Slice(events, func(i, j int) bool { return events[i].Time.Before(events[j].Time) })
	return events, skipped, nil
}

func parseEventTime(s string) (time.Time, error) {
	s = strings.TrimSpace(s)
	if t, err := time.Parse(time.RFC3339, s); err == nil {
		return t, nil
	}
	if t, err := time.Parse("2006-01-02 15:04", s); err == nil {
		return t, nil // UTC declarado en la documentación
	}
	return time.Time{}, fmt.Errorf("hora no reconocida %q", s)
}

// ---------------------------------------------------------------------------
// Línea base AR(p) honesta (no es ARIMA completo)
// ---------------------------------------------------------------------------

// ARDisclaimer acompaña siempre la salida del modelo.
const ARDisclaimer = "Línea base AR(p) sobre log-retornos por mínimos cuadrados: NO es ARIMA completo (sin parte MA ni diferenciación automática), no predice el precio exacto y no es recomendación de inversión. El intervalo es aproximado y el error walk-forward reciente manda sobre la cifra bonita."

// ARResult trae orden elegido, coeficientes (intercepto primero),
// predicción del próximo log-retorno y precio con intervalos
// 80/95 % aproximados, y el error walk-forward sin fuga de futuro.
type ARResult struct {
	Order           int
	Coeffs          []float64
	Sigma           float64
	NextLogReturn   float64
	NextPrice       float64
	PriceLower80    float64
	PriceUpper80    float64
	PriceLower95    float64
	PriceUpper95    float64
	WalkForwardMAE  float64
	WalkForwardRMSE float64
	WalkForwardN    int
	Disclaimer      string
}

// ARBaseline ajusta AR(p) sobre log-retornos. order=0 elige p en
// 0..5 por BIC (p=0 = solo media, la caminata aleatoria con
// deriva). Exige al menos 21 precios; con menos, error claro.
func ARBaseline(prices []float64, order int) (ARResult, error) {
	if order < 0 || order > 5 {
		return ARResult{}, fmt.Errorf("línea base AR: orden entre 0 (automático) y 5")
	}
	rets, err := LogReturns(prices)
	if err != nil {
		return ARResult{}, err
	}
	if len(rets) < 20 {
		return ARResult{}, fmt.Errorf("línea base AR: se necesitan al menos 21 precios (hay %d); con menos no hay modelo honesto", len(prices))
	}
	bestP := order
	if order == 0 {
		bestBIC := math.Inf(1)
		for p := 0; p <= 5; p++ {
			_, rss, n, ferr := fitAR(rets, p)
			if ferr != nil || rss <= 0 {
				continue
			}
			bic := float64(n)*math.Log(rss/float64(n)) + float64(p+1)*math.Log(float64(n))
			if bic < bestBIC {
				bestBIC, bestP = bic, p
			}
		}
	}
	coeffs, rss, n, err := fitAR(rets, bestP)
	if err != nil {
		return ARResult{}, err
	}
	dof := n - (bestP + 1)
	if dof <= 0 {
		return ARResult{}, fmt.Errorf("línea base AR: datos insuficientes para el orden %d", bestP)
	}
	sigma := math.Sqrt(rss / float64(dof))
	next := predictAR(coeffs, rets)
	last := prices[len(prices)-1]
	res := ARResult{
		Order:         bestP,
		Coeffs:        coeffs,
		Sigma:         sigma,
		NextLogReturn: next,
		NextPrice:     last * math.Exp(next),
		Disclaimer:    ARDisclaimer,
	}
	res.PriceLower80 = last * math.Exp(next-1.2816*sigma)
	res.PriceUpper80 = last * math.Exp(next+1.2816*sigma)
	res.PriceLower95 = last * math.Exp(next-1.96*sigma)
	res.PriceUpper95 = last * math.Exp(next+1.96*sigma)
	// Walk-forward expansivo: entrenar solo con el pasado,
	// predecir el siguiente retorno, avanzar. Sin fuga de futuro.
	minTrain := len(rets) / 2
	if minTrain < 15 {
		minTrain = 15
	}
	var absSum, sqSum float64
	count := 0
	for t := minTrain; t < len(rets); t++ {
		c, _, _, ferr := fitAR(rets[:t], bestP)
		if ferr != nil {
			continue
		}
		pred := predictAR(c, rets[:t])
		e := rets[t] - pred
		absSum += math.Abs(e)
		sqSum += e * e
		count++
	}
	if count > 0 {
		res.WalkForwardMAE = absSum / float64(count)
		res.WalkForwardRMSE = math.Sqrt(sqSum / float64(count))
		res.WalkForwardN = count
	}
	return res, nil
}

func predictAR(coeffs, rets []float64) float64 {
	p := len(coeffs) - 1
	v := coeffs[0]
	for j := 1; j <= p; j++ {
		v += coeffs[j] * rets[len(rets)-j]
	}
	return v
}

// fitAR ajusta por ecuaciones normales con eliminación gaussiana.
// Devuelve coeficientes, RSS y n efectivo. Serie constante:
// RSS=0 y coeficientes = media, sin explotar.
func fitAR(rets []float64, p int) (coeffs []float64, rss float64, n int, err error) {
	n = len(rets) - p
	k := p + 1
	if n <= k {
		return nil, 0, 0, fmt.Errorf("AR(%d): datos insuficientes", p)
	}
	// A = X'X, b = X'y
	a := make([][]float64, k)
	for i := range a {
		a[i] = make([]float64, k)
	}
	b := make([]float64, k)
	row := make([]float64, k)
	for t := p; t < len(rets); t++ {
		row[0] = 1
		for j := 1; j <= p; j++ {
			row[j] = rets[t-j]
		}
		y := rets[t]
		for i := 0; i < k; i++ {
			b[i] += row[i] * y
			for j := 0; j < k; j++ {
				a[i][j] += row[i] * row[j]
			}
		}
	}
	coeffs, err = solveLinear(a, b)
	if err != nil {
		return nil, 0, 0, err
	}
	for t := p; t < len(rets); t++ {
		pred := coeffs[0]
		for j := 1; j <= p; j++ {
			pred += coeffs[j] * rets[t-j]
		}
		d := rets[t] - pred
		rss += d * d
	}
	return coeffs, rss, n, nil
}

func solveLinear(a [][]float64, b []float64) ([]float64, error) {
	k := len(b)
	m := make([][]float64, k)
	for i := range m {
		m[i] = append(append([]float64(nil), a[i]...), b[i])
	}
	for col := 0; col < k; col++ {
		pivot := col
		for r := col + 1; r < k; r++ {
			if math.Abs(m[r][col]) > math.Abs(m[pivot][col]) {
				pivot = r
			}
		}
		if math.Abs(m[pivot][col]) < 1e-12 {
			return nil, fmt.Errorf("AR: sistema singular (serie constante o colineal); prueba un orden menor")
		}
		m[col], m[pivot] = m[pivot], m[col]
		for r := 0; r < k; r++ {
			if r == col {
				continue
			}
			factor := m[r][col] / m[col][col]
			for c := col; c <= k; c++ {
				m[r][c] -= factor * m[col][c]
			}
		}
	}
	out := make([]float64, k)
	for i := 0; i < k; i++ {
		out[i] = m[i][k] / m[i][i]
	}
	return out, nil
}

// ---------------------------------------------------------------------------
// Registro paper con costos
// ---------------------------------------------------------------------------

// PaperCosts modela el costo de operar en papel como se pagaría
// en real: medio spread + deslizamiento en contra en cada lado, y
// comisión % del nocional en cada lado. Todo en %.
type PaperCosts struct {
	SpreadPct     float64 `json:"spread_pct,omitempty"`
	CommissionPct float64 `json:"commission_pct,omitempty"`
	SlippagePct   float64 `json:"slippage_pct,omitempty"`
}

// DefaultPaperCosts son los costos conservadores declarados cuando
// nadie declara otros: spread 0,10 %, comisión 0,05 % por lado y
// deslizamiento 0,05 % por lado (≈0,30 % ida y vuelta sobre el
// nocional). No son la tarifa de ningún bróker: son un suelo
// pesimista para que ningún backtest/paper salga «gratis» en
// silencio. Quien tenga tarifas reales las declara en la
// estrategia (costs) o en el ledger.
var DefaultPaperCosts = PaperCosts{SpreadPct: 0.10, CommissionPct: 0.05, SlippagePct: 0.05}

// Validate exige costos finitos, no negativos y plausibles
// (≤10 % por componente); un costo absurdo se rechaza, no se
// aplica en silencio.
func (c PaperCosts) Validate() error {
	for name, v := range map[string]float64{
		"spread_pct": c.SpreadPct, "commission_pct": c.CommissionPct, "slippage_pct": c.SlippagePct,
	} {
		if v < 0 || v > 10 || math.IsNaN(v) || math.IsInf(v, 0) {
			return fmt.Errorf("costos: %s fuera de rango [0,10] %%: %v", name, v)
		}
	}
	return nil
}

// RoundTripCostPct es el costo ida y vuelta en % del nocional de
// entrada, con la salida a exit: (entrada+salida)/entrada por el
// costo de cada lado (medio spread + deslizamiento + comisión).
func (c PaperCosts) RoundTripCostPct(entry, exit float64) float64 {
	if entry <= 0 || exit <= 0 {
		return 0
	}
	perSide := c.SpreadPct/2 + c.SlippagePct + c.CommissionPct
	return (entry + exit) / entry * perSide
}

// Describe declara los costos aplicados en una línea.
func (c PaperCosts) Describe() string {
	return fmt.Sprintf("costos declarados: spread %.3f%%, comisión %.3f%%/lado, deslizamiento %.3f%%/lado (≈%.3f%% ida y vuelta)",
		c.SpreadPct, c.CommissionPct, c.SlippagePct, c.RoundTripCostPct(100, 100))
}

// SharpePerTrade es el Sharpe por operación: media/desviación
// muestral de los retornos netos % por operación, tasa libre de
// riesgo 0 y SIN anualizar (la frecuencia de operaciones no se
// conoce; anualizar inventaría un dato). ok=false con menos de 2
// operaciones o desviación cero: sin dato, nunca un 0 disfrazado.
func SharpePerTrade(netPcts []float64) (float64, bool) {
	if len(netPcts) < 2 {
		return 0, false
	}
	var mean float64
	for _, v := range netPcts {
		mean += v
	}
	mean /= float64(len(netPcts))
	var ss float64
	for _, v := range netPcts {
		ss += (v - mean) * (v - mean)
	}
	sd := math.Sqrt(ss / float64(len(netPcts)-1))
	if sd == 0 {
		return 0, false
	}
	return mean / sd, true
}

// SharpeNote declara la convención del Sharpe en cada salida.
const SharpeNote = "Sharpe por operación (media/desviación muestral de retornos netos tras costos, tasa libre de riesgo 0, sin anualizar: la frecuencia no se conoce)"

// CompoundedEquityPct compone retornos % por operación:
// Π(1+r/100)−1, en %. Sumar % a secas infla la curva.
func CompoundedEquityPct(netPcts []float64) float64 {
	factor := 1.0
	for _, v := range netPcts {
		factor *= 1 + v/100
	}
	return (factor - 1) * 100
}

// PaperTradePnL calcula bruto, costos y neto de una operación
// paper cerrada. side BUY|SELL. Los costos siempre restan.
func PaperTradePnL(side string, qty, entry, exit float64, costs PaperCosts) (gross, costTotal, net float64, err error) {
	side = strings.ToUpper(strings.TrimSpace(side))
	if side != "BUY" && side != "SELL" {
		return 0, 0, 0, fmt.Errorf("paper: lado debe ser BUY o SELL")
	}
	if qty <= 0 || entry <= 0 || exit <= 0 {
		return 0, 0, 0, fmt.Errorf("paper: cantidad y precios deben ser > 0")
	}
	if costs.SpreadPct < 0 || costs.CommissionPct < 0 || costs.SlippagePct < 0 {
		return 0, 0, 0, fmt.Errorf("paper: los costos no pueden ser negativos")
	}
	gross = (exit - entry) * qty
	if side == "SELL" {
		gross = -gross
	}
	frictionPct := costs.SpreadPct/2 + costs.SlippagePct
	costTotal = qty*(entry+exit)*frictionPct/100 +
		qty*(entry+exit)*costs.CommissionPct/100
	return gross, costTotal, gross - costTotal, nil
}

// PaperTradeRecord es la ficha de una operación paper cerrada.
type PaperTradeRecord struct {
	Symbol string
	Side   string
	Qty    float64
	Entry  float64
	Exit   float64
	Gross  float64
	Costs  float64
	Net    float64
	Reason string
}

// PaperLedger es el registro paper con costos y con el motor de
// riesgo existente como veto: stop-loss obligatorio, límites y
// kill switch por pérdida diaria aplican igual que en el resto
// del paquete. Nunca toca un bróker real.
type PaperLedger struct {
	Balance        float64
	InitialBalance float64
	Costs          PaperCosts
	Risk           *RiskEngine
	Trades         []PaperTradeRecord
	open           *paperOpen
}

type paperOpen struct {
	symbol, side string
	qty, entry   float64
	stopLoss     float64
}

// NewPaperLedger crea el registro con saldo virtual y costos.
// Costos en cero = DefaultPaperCosts conservadores declarados:
// operar en papel nunca sale gratis por omisión. Para modelar
// otro escenario se declaran costos explícitos > 0.
func NewPaperLedger(balance float64, costs PaperCosts, risk *RiskEngine) *PaperLedger {
	if balance <= 0 {
		balance = 10000
	}
	if costs == (PaperCosts{}) {
		costs = DefaultPaperCosts
	}
	if risk == nil {
		risk = NewRiskEngine(RiskConfig{Mode: "paper", ReadOnly: true})
	}
	return &PaperLedger{Balance: balance, InitialBalance: balance, Costs: costs, Risk: risk}
}

// Open abre una posición paper validada por el motor de riesgo
// (incluido el kill switch). Una posición a la vez en esta fase.
func (l *PaperLedger) Open(symbol, side string, qty, price, stopLoss float64) error {
	if l.open != nil {
		return fmt.Errorf("paper: ya hay posición abierta en %s", l.open.symbol)
	}
	req := broker.OrderRequest{
		Symbol: symbol, Side: strings.ToUpper(strings.TrimSpace(side)),
		Type: "MARKET", Quantity: qty, Price: price, StopLoss: stopLoss,
	}
	if err := l.Risk.Validate(req, l.Balance, true); err != nil {
		return err
	}
	l.open = &paperOpen{symbol: strings.ToUpper(strings.TrimSpace(symbol)), side: req.Side, qty: qty, entry: price, stopLoss: stopLoss}
	return nil
}

// Close cierra la posición paper al precio dado, aplica costos,
// actualiza el saldo virtual y alimenta el kill switch con el
// PnL neto % sobre el saldo previo.
func (l *PaperLedger) Close(price float64, reason string) (PaperTradeRecord, error) {
	if l.open == nil {
		return PaperTradeRecord{}, fmt.Errorf("paper: no hay posición abierta")
	}
	gross, costTotal, net, err := PaperTradePnL(l.open.side, l.open.qty, l.open.entry, price, l.Costs)
	if err != nil {
		return PaperTradeRecord{}, err
	}
	rec := PaperTradeRecord{
		Symbol: l.open.symbol, Side: l.open.side, Qty: l.open.qty,
		Entry: l.open.entry, Exit: price, Gross: gross, Costs: costTotal,
		Net: net, Reason: reason,
	}
	before := l.Balance
	l.Balance += net
	l.Trades = append(l.Trades, rec)
	l.open = nil
	if before > 0 {
		l.Risk.RecordPnL(net / before * 100)
	}
	return rec, nil
}

// Summary resume el registro: operaciones, neto tras costos y
// saldo virtual. Sin maquillaje: si los costos comen la
// estrategia, el neto lo muestra.
func (l *PaperLedger) Summary() string {
	net, costs := 0.0, 0.0
	wins := 0
	for _, t := range l.Trades {
		net += t.Net
		costs += t.Costs
		if t.Net > 0 {
			wins++
		}
	}
	winRate := 0.0
	if len(l.Trades) > 0 {
		winRate = float64(wins) / float64(len(l.Trades)) * 100
	}
	initial := l.InitialBalance
	if initial <= 0 {
		initial = l.Balance - net
	}
	equityPct := 0.0
	if initial > 0 {
		equityPct = (l.Balance/initial - 1) * 100
	}
	var rets []float64
	running := initial
	for _, t := range l.Trades {
		if running > 0 {
			rets = append(rets, t.Net/running*100)
		}
		running += t.Net
	}
	sharpe := "Sharpe sin dato (se necesitan ≥2 operaciones con dispersión)"
	if v, ok := SharpePerTrade(rets); ok {
		sharpe = fmt.Sprintf("Sharpe por operación %.2f", v)
	}
	return fmt.Sprintf("paper: %d operación(es) cerrada(s), acierto neto %.1f%%, PnL neto tras costos %.2f (costos totales %.2f), saldo virtual %.2f, equity compuesta %.2f%% sobre el saldo inicial, %s. %s. %s. Paper no garantiza resultados reales.",
		len(l.Trades), winRate, net, costs, l.Balance, equityPct, sharpe, l.Costs.Describe(), SharpeNote)
}

// ParsePricesCSV lee una columna de precios (o la última columna
// numérica de un CSV OHLCV simple) para correlación/línea base.
// Se usa strconv para no aceptar basura en silencio.
func ParsePricesCSV(r io.Reader) ([]float64, error) {
	cr := csv.NewReader(r)
	cr.FieldsPerRecord = -1
	cr.TrimLeadingSpace = true
	rows, err := cr.ReadAll()
	if err != nil {
		return nil, err
	}
	var prices []float64
	for i, row := range rows {
		if len(row) == 0 {
			continue
		}
		v, perr := strconv.ParseFloat(strings.TrimSpace(row[len(row)-1]), 64)
		if perr != nil {
			if i == 0 {
				continue
			}
			return nil, fmt.Errorf("precios: fila %d no numérica %q", i+1, row[len(row)-1])
		}
		prices = append(prices, v)
	}
	if len(prices) == 0 {
		return nil, fmt.Errorf("precios: ninguna fila válida")
	}
	return prices, nil
}
