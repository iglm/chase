package ta

import (
	"math"
	"testing"
	"time"

	"github.com/iglm/chase/internal/trading/broker"
)

// candlesFromCloses construye velas con Open=Close anterior (o el propio
// cierre en la primera), High/Low a ±1 del cierre y volumen constante.
func candlesFromCloses(closes []float64, volume float64) []broker.Candle {
	out := make([]broker.Candle, len(closes))
	for i, c := range closes {
		open := c
		if i > 0 {
			open = closes[i-1]
		}
		out[i] = broker.Candle{
			Time:   time.Unix(int64(i*3600), 0),
			Open:   open,
			High:   math.Max(open, c) + 1,
			Low:    math.Min(open, c) - 1,
			Close:  c,
			Volume: volume,
		}
	}
	return out
}

func rising(n int, start, step float64) []broker.Candle {
	closes := make([]float64, n)
	for i := range closes {
		closes[i] = start + step*float64(i)
	}
	return candlesFromCloses(closes, 100)
}

func approx(t *testing.T, name string, got, want, tol float64) {
	t.Helper()
	if math.IsNaN(got) || math.Abs(got-want) > tol {
		t.Errorf("%s = %v, want %v (±%v)", name, got, want, tol)
	}
}

func wantNaN(t *testing.T, name string, got float64) {
	t.Helper()
	if !math.IsNaN(got) {
		t.Errorf("%s = %v, want NaN", name, got)
	}
}

func TestSMAKnownVector(t *testing.T) {
	got := SMA([]float64{1, 2, 3, 4, 5}, 3)
	if len(got) != 5 {
		t.Fatalf("len = %d, want 5", len(got))
	}
	wantNaN(t, "SMA[0]", got[0])
	wantNaN(t, "SMA[1]", got[1])
	approx(t, "SMA[2]", got[2], 2, 1e-9)
	approx(t, "SMA[3]", got[3], 3, 1e-9)
	approx(t, "SMA[4]", got[4], 4, 1e-9)
}

func TestEMAKnownVector(t *testing.T) {
	// Semilla SMA(1,2,3)=2 en el índice 2; k=0.5: 4*.5+2*.5=3, 5*.5+3*.5=4.
	got := EMA([]float64{1, 2, 3, 4, 5}, 3)
	wantNaN(t, "EMA[0]", got[0])
	wantNaN(t, "EMA[1]", got[1])
	approx(t, "EMA[2]", got[2], 2, 1e-9)
	approx(t, "EMA[3]", got[3], 3, 1e-9)
	approx(t, "EMA[4]", got[4], 4, 1e-9)
}

func TestWMAKnownVector(t *testing.T) {
	// Pesos 1,2,3: (1*1 + 2*2 + 3*3)/6 = 14/6.
	got := WMA([]float64{1, 2, 3, 4}, 3)
	wantNaN(t, "WMA[1]", got[1])
	approx(t, "WMA[2]", got[2], 14.0/6.0, 1e-9)
	approx(t, "WMA[3]", got[3], 20.0/6.0, 1e-9)
}

func TestMovingAveragesInvalidPeriod(t *testing.T) {
	values := []float64{1, 2, 3}
	for _, period := range []int{0, -1, 4} {
		for name, series := range map[string][]float64{
			"SMA": SMA(values, period),
			"EMA": EMA(values, period),
			"WMA": WMA(values, period),
		} {
			if len(series) != len(values) {
				t.Errorf("%s period %d: len = %d", name, period, len(series))
			}
			for i, v := range series {
				if !math.IsNaN(v) {
					t.Errorf("%s period %d [%d] = %v, want NaN", name, period, i, v)
				}
			}
		}
	}
	if got := SMA(nil, 3); len(got) != 0 {
		t.Errorf("SMA(nil) len = %d, want 0", len(got))
	}
}

func TestRSIExtremes(t *testing.T) {
	up := RSI(rising(30, 100, 1), 14)
	wantNaN(t, "RSI up warmup", up[13])
	approx(t, "RSI solo sube", up[29], 100, 1e-9)

	down := RSI(rising(30, 200, -1), 14)
	approx(t, "RSI solo baja", down[29], 0, 1e-9)

	flat := RSI(rising(30, 100, 0), 14)
	approx(t, "RSI plano", flat[29], 50, 1e-9)
}

func TestRSIKnownVector(t *testing.T) {
	// Periodo 2, cierres 10, 11, 10, 11: primer RSI en el índice 2 con
	// ganancia media 0.5 y pérdida media 0.5 -> 50. Luego Wilder:
	// avgGain=(0.5+1)/2=0.75, avgLoss=(0.5+0)/2=0.25, RS=3 -> 75.
	candles := candlesFromCloses([]float64{10, 11, 10, 11}, 1)
	got := RSI(candles, 2)
	wantNaN(t, "RSI[1]", got[1])
	approx(t, "RSI[2]", got[2], 50, 1e-9)
	approx(t, "RSI[3]", got[3], 75, 1e-9)
}

func TestMACDKnownVector(t *testing.T) {
	// Cierres 1..10, fast=2, slow=3, signal=2: en una recta de pendiente 1
	// la EMA de periodo p va (p-1)/2 por detrás del precio, así que
	// MACD = 1 - 0.5 = 0.5 constante desde el índice 2, la señal siembra
	// en 0.5 y el histograma es 0.
	closes := make([]float64, 10)
	for i := range closes {
		closes[i] = float64(i + 1)
	}
	macd, signal, hist := MACD(candlesFromCloses(closes, 1), 2, 3, 2)
	wantNaN(t, "MACD[1]", macd[1])
	approx(t, "MACD[2]", macd[2], 0.5, 1e-9)
	approx(t, "MACD[9]", macd[9], 0.5, 1e-9)
	wantNaN(t, "signal[2]", signal[2])
	approx(t, "signal[9]", signal[9], 0.5, 1e-9)
	approx(t, "hist[9]", hist[9], 0, 1e-9)
}

func TestMACDStandardWarmupAndSign(t *testing.T) {
	macd, signal, hist := MACD(rising(60, 100, 1), 12, 26, 9)
	wantNaN(t, "MACD[24]", macd[24])
	if math.IsNaN(macd[25]) {
		t.Error("MACD[25] debería ser válido (slow-1)")
	}
	wantNaN(t, "signal[32]", signal[32])
	if math.IsNaN(signal[33]) {
		t.Error("signal[33] debería ser válido (slow+signal-2)")
	}
	if macd[59] <= 0 {
		t.Errorf("MACD en subida = %v, want > 0", macd[59])
	}
	if math.Abs(hist[59]) > 0.01 {
		t.Errorf("histograma en subida lineal = %v, want ~0", hist[59])
	}
}

func TestBollingerKnownVector(t *testing.T) {
	// Cierres 2,4,6 con periodo 3 y mult 2: media 4, desviación
	// poblacional sqrt(8/3) ≈ 1.63299.
	upper, mid, lower := Bollinger(candlesFromCloses([]float64{2, 4, 6}, 1), 3, 2)
	wantNaN(t, "upper[1]", upper[1])
	approx(t, "mid[2]", mid[2], 4, 1e-9)
	approx(t, "upper[2]", upper[2], 4+2*math.Sqrt(8.0/3.0), 1e-9)
	approx(t, "lower[2]", lower[2], 4-2*math.Sqrt(8.0/3.0), 1e-9)

	upper, mid, lower = Bollinger(rising(25, 100, 0), 20, 2)
	approx(t, "upper plano", upper[24], 100, 1e-9)
	approx(t, "mid plano", mid[24], 100, 1e-9)
	approx(t, "lower plano", lower[24], 100, 1e-9)
}

func TestATRConstantRange(t *testing.T) {
	// Cierre constante 100 con High/Low ±1: rango verdadero 2 siempre.
	got := ATR(rising(20, 100, 0), 14)
	wantNaN(t, "ATR[13]", got[13])
	approx(t, "ATR[14]", got[14], 2, 1e-9)
	approx(t, "ATR[19]", got[19], 2, 1e-9)
}

func TestVWAPKnownVector(t *testing.T) {
	candles := []broker.Candle{
		{Open: 10, High: 10, Low: 10, Close: 10, Volume: 1},
		{Open: 20, High: 20, Low: 20, Close: 20, Volume: 3},
	}
	got := VWAP(candles)
	approx(t, "VWAP[0]", got[0], 10, 1e-9)
	approx(t, "VWAP[1]", got[1], 17.5, 1e-9)

	// Sin volumen cae al promedio del precio típico.
	candles[0].Volume, candles[1].Volume = 0, 0
	got = VWAP(candles)
	approx(t, "VWAP sin volumen", got[1], 15, 1e-9)
}

func TestStochasticKnownVector(t *testing.T) {
	candles := []broker.Candle{
		{Open: 5, High: 10, Low: 0, Close: 5},
		{Open: 5, High: 10, Low: 0, Close: 10},
		{Open: 10, High: 10, Low: 0, Close: 0},
		{Open: 0, High: 10, Low: 0, Close: 10},
	}
	kLine, dLine := Stochastic(candles, 3, 2)
	wantNaN(t, "%K[1]", kLine[1])
	approx(t, "%K[2] cierre en el mínimo", kLine[2], 0, 1e-9)
	approx(t, "%K[3] cierre en el máximo", kLine[3], 100, 1e-9)
	wantNaN(t, "%D[2]", dLine[2])
	approx(t, "%D[3]", dLine[3], 50, 1e-9)
}

func TestADXStrongTrendAndFlat(t *testing.T) {
	got := ADX(rising(60, 100, 1), 14)
	wantNaN(t, "ADX[26]", got[26])
	if math.IsNaN(got[27]) {
		t.Error("ADX[27] debería ser válido (2*period-1)")
	}
	if got[59] < 90 {
		t.Errorf("ADX en subida constante = %v, want > 90", got[59])
	}

	flat := ADX(rising(60, 100, 0), 14)
	approx(t, "ADX plano", flat[59], 0, 1e-9)
}

func TestRelativeVolume(t *testing.T) {
	candles := candlesFromCloses([]float64{10, 10, 10, 10}, 10)
	candles[3].Volume = 30
	got := RelativeVolume(candles, 2)
	wantNaN(t, "RelVol[0]", got[0])
	approx(t, "RelVol normal", got[1], 1, 1e-9)
	// Promedio de las últimas 2 (incluida la actual): (10+30)/2 = 20.
	approx(t, "RelVol pico", got[3], 1.5, 1e-9)
}

func TestSupportResistancePivots(t *testing.T) {
	// Oscilación con mínimos pivote en 90 (Low 89) dos veces y máximos
	// pivote en 110 (High 111) dos veces, terminando en 100.
	closes := []float64{100, 95, 90, 95, 100, 105, 110, 105, 100, 95, 90, 95, 100, 105, 110, 105, 100}
	supports, resistances := SupportResistance(candlesFromCloses(closes, 100), 100)
	if len(supports) != 1 {
		t.Fatalf("soportes = %+v, want 1 nivel", supports)
	}
	approx(t, "soporte precio", supports[0].Price, 89, 1e-9)
	if supports[0].Touches != 2 || supports[0].Kind != "soporte" {
		t.Errorf("soporte = %+v, want 2 toques tipo soporte", supports[0])
	}
	if len(resistances) != 1 {
		t.Fatalf("resistencias = %+v, want 1 nivel", resistances)
	}
	approx(t, "resistencia precio", resistances[0].Price, 111, 1e-9)
	if resistances[0].Touches != 2 || resistances[0].Kind != "resistencia" {
		t.Errorf("resistencia = %+v, want 2 toques tipo resistencia", resistances[0])
	}

	supports, resistances = SupportResistance(rising(30, 100, 0), 100)
	if len(supports) != 0 || len(resistances) != 0 {
		t.Errorf("serie plana: soportes=%+v resistencias=%+v, want vacíos", supports, resistances)
	}
}

func TestTrend(t *testing.T) {
	if got := Trend(rising(250, 100, 1)); got != "alcista" {
		t.Errorf("Trend subida 250 = %q, want alcista", got)
	}
	if got := Trend(rising(250, 400, -1)); got != "bajista" {
		t.Errorf("Trend bajada 250 = %q, want bajista", got)
	}
	if got := Trend(rising(60, 100, 1)); got != "alcista" {
		t.Errorf("Trend subida 60 = %q, want alcista", got)
	}
	if got := Trend(rising(60, 100, 0)); got != "lateral" {
		t.Errorf("Trend plana = %q, want lateral", got)
	}
	if got := Trend(nil); got != "lateral" {
		t.Errorf("Trend vacío = %q, want lateral", got)
	}
}

func TestDivergenceNoneOnMonotoneAndFlat(t *testing.T) {
	if got := Divergence(rising(60, 100, 1)); got != "ninguna" {
		t.Errorf("Divergence subida = %q, want ninguna", got)
	}
	if got := Divergence(rising(60, 100, 0)); got != "ninguna" {
		t.Errorf("Divergence plana = %q, want ninguna", got)
	}
	if got := Divergence(rising(10, 100, 1)); got != "ninguna" {
		t.Errorf("Divergence corta = %q, want ninguna", got)
	}
}

func TestDivergenceBullishConstructed(t *testing.T) {
	// Caída brusca a un mínimo, rebote y segunda caída lenta a un mínimo
	// ligeramente más bajo: el precio hace mínimo más bajo pero el RSI del
	// segundo mínimo queda más alto que el del primero.
	closes := []float64{}
	price := 100.0
	for i := 0; i < 16; i++ { // base con leve subida para calentar el RSI
		closes = append(closes, price)
		price += 0.2
	}
	for i := 0; i < 6; i++ { // caída brusca
		price -= 2.5
		closes = append(closes, price)
	}
	closes = append(closes, price+1.5, price+3, price+4, price+3, price+2)
	price = closes[len(closes)-1]
	for i := 0; i < 8; i++ { // goteo bajista con rebotes: precio más bajo, RSI más alto
		price -= 0.9
		closes = append(closes, price)
		price += 0.35
		closes = append(closes, price)
	}
	closes = append(closes, price+1, price+2)
	if got := Divergence(candlesFromCloses(closes, 100)); got != "alcista" {
		t.Errorf("Divergence construida = %q, want alcista", got)
	}
}

func contains(list []string, want string) bool {
	for _, s := range list {
		if s == want {
			return true
		}
	}
	return false
}

func TestPatternsConstructed(t *testing.T) {
	cases := []struct {
		name    string
		candles []broker.Candle
		want    []string
		absent  []string
	}{
		{
			name:    "doji",
			candles: []broker.Candle{{Open: 100, High: 105, Low: 95, Close: 100.5}},
			want:    []string{"doji"},
		},
		{
			name:    "martillo y pin bar",
			candles: []broker.Candle{{Open: 100, High: 101, Low: 90, Close: 100.8}},
			want:    []string{"pin bar", "martillo"},
			absent:  []string{"estrella fugaz", "doji"},
		},
		{
			name:    "estrella fugaz y pin bar",
			candles: []broker.Candle{{Open: 100, High: 110, Low: 99.2, Close: 99.5}},
			want:    []string{"pin bar", "estrella fugaz"},
			absent:  []string{"martillo", "doji"},
		},
		{
			name: "envolvente alcista",
			candles: []broker.Candle{
				{Open: 105, High: 106, Low: 99, Close: 100},
				{Open: 99, High: 107, Low: 98, Close: 106},
			},
			want:   []string{"envolvente alcista"},
			absent: []string{"envolvente bajista"},
		},
		{
			name: "envolvente bajista",
			candles: []broker.Candle{
				{Open: 100, High: 106, Low: 99, Close: 105},
				{Open: 106, High: 107, Low: 98, Close: 99},
			},
			want:   []string{"envolvente bajista"},
			absent: []string{"envolvente alcista"},
		},
		{
			name:    "vela normal sin patrón",
			candles: []broker.Candle{{Open: 100, High: 106, Low: 99, Close: 105}},
			absent:  []string{"doji", "pin bar", "martillo", "estrella fugaz"},
		},
	}
	for _, tc := range cases {
		got := Patterns(tc.candles)
		for _, want := range tc.want {
			if !contains(got, want) {
				t.Errorf("%s: Patterns = %v, falta %q", tc.name, got, want)
			}
		}
		for _, absent := range tc.absent {
			if contains(got, absent) {
				t.Errorf("%s: Patterns = %v, sobra %q", tc.name, got, absent)
			}
		}
	}
	if got := Patterns(nil); len(got) != 0 {
		t.Errorf("Patterns(nil) = %v, want vacío", got)
	}
}

func TestAnalyzeLongSeries(t *testing.T) {
	s := Analyze(rising(250, 100, 1))
	approx(t, "Close", s.Close, 349, 1e-9)
	approx(t, "RSI", s.RSI, 100, 1e-9)
	if s.MACD <= 0 {
		t.Errorf("MACD = %v, want > 0", s.MACD)
	}
	if s.ATR <= 0 || s.VWAP <= 0 || s.ADX < 90 {
		t.Errorf("ATR/VWAP/ADX = %v/%v/%v, want positivos y ADX alto", s.ATR, s.VWAP, s.ADX)
	}
	approx(t, "RelVol", s.RelVol, 1, 1e-9)
	// SMA20 de 330..349 = 339.5; EMA20 y EMA50 por debajo del precio.
	approx(t, "SMA20", s.SMA20, 339.5, 1e-9)
	if !(s.EMA50 < s.EMA20 && s.EMA20 < s.Close) {
		t.Errorf("EMA50/EMA20/Close = %v/%v/%v, want orden alcista", s.EMA50, s.EMA20, s.Close)
	}
	if !(s.BollLower < s.BollUpper) {
		t.Errorf("Bollinger = %v..%v, want inferior < superior", s.BollLower, s.BollUpper)
	}
	if s.Trend != "alcista" {
		t.Errorf("Trend = %q, want alcista", s.Trend)
	}
	if s.Patterns == nil || s.Supports == nil || s.Resistances == nil {
		t.Error("las listas del Summary no deben ser nil")
	}
}

func TestAnalyzeEmptyAndShortNaNSafe(t *testing.T) {
	s := Analyze(nil)
	if s.Close != 0 || s.RSI != 0 || s.Trend != "lateral" || s.Divergence != "ninguna" {
		t.Errorf("Analyze(nil) = %+v", s)
	}
	if s.Patterns == nil || s.Supports == nil || s.Resistances == nil {
		t.Error("Analyze(nil): listas nil")
	}

	s = Analyze(rising(5, 100, 1))
	fields := map[string]float64{
		"RSI": s.RSI, "MACD": s.MACD, "MACDHist": s.MACDHist, "ATR": s.ATR,
		"ADX": s.ADX, "RelVol": s.RelVol, "SMA20": s.SMA20, "EMA20": s.EMA20,
		"EMA50": s.EMA50, "BollUpper": s.BollUpper, "BollLower": s.BollLower,
	}
	for name, v := range fields {
		if math.IsNaN(v) || math.IsInf(v, 0) {
			t.Errorf("Analyze corto: %s = %v, debe ser finito (0 si no hay datos)", name, v)
		}
	}
	approx(t, "Close corto", s.Close, 104, 1e-9)
	if s.VWAP <= 0 {
		t.Errorf("VWAP corto = %v, want > 0", s.VWAP)
	}
}

func TestEvaluate(t *testing.T) {
	s := Summary{Close: 100, RSI: 65, ADX: 30, RelVol: 2.5, MACDHist: 0.4, ATR: 1.2}
	cases := []struct {
		name  string
		conds []Condition
		want  bool
	}{
		{"sin condiciones", nil, true},
		{"rsi mayor", []Condition{{Indicator: "rsi", Op: ">", Value: 60}}, true},
		{"rsi menor falso", []Condition{{Indicator: "rsi", Op: "<", Value: 60}}, false},
		{"adx mayor o igual exacto", []Condition{{Indicator: "adx", Op: ">=", Value: 30}}, true},
		{"relvol menor o igual exacto", []Condition{{Indicator: "relvol", Op: "<=", Value: 2.5}}, true},
		{"close igual", []Condition{{Indicator: "close", Op: "==", Value: 100}}, true},
		{"macd_hist positivo", []Condition{{Indicator: "macd_hist", Op: ">", Value: 0}}, true},
		{"atr menor", []Condition{{Indicator: "atr", Op: "<", Value: 2}}, true},
		{"AND todas cumplen", []Condition{
			{Indicator: "rsi", Op: ">", Value: 60},
			{Indicator: "adx", Op: ">", Value: 25},
			{Indicator: "relvol", Op: ">", Value: 2},
		}, true},
		{"AND una falla", []Condition{
			{Indicator: "rsi", Op: ">", Value: 60},
			{Indicator: "adx", Op: ">", Value: 40},
		}, false},
		{"indicador inválido", []Condition{{Indicator: "stochastic", Op: ">", Value: 1}}, false},
		{"operador inválido", []Condition{{Indicator: "rsi", Op: "!=", Value: 50}}, false},
		{"valor NaN", []Condition{{Indicator: "rsi", Op: ">", Value: math.NaN()}}, false},
	}
	for _, tc := range cases {
		if got := Evaluate(s, tc.conds); got != tc.want {
			t.Errorf("%s: Evaluate = %v, want %v", tc.name, got, tc.want)
		}
	}
}
