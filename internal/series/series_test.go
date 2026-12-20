package series

import (
	"encoding/json"
	"math"
	"os"
	"testing"
	"time"
)

// Fixtures sintéticos, idénticos a los del oráculo (paridad Python stdlib).

func cafeDiario() Series {
	inicio := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC) // lunes
	pts := make([]Point, 60)
	for i := range pts {
		pts[i] = Point{
			Time:  inicio.AddDate(0, 0, i),
			Value: float64(1500 + 3*i + (i%7)*10 - (i%5)*4),
		}
	}
	s, err := New(pts)
	if err != nil {
		panic(err)
	}
	return s
}

func lluviaMensual() Series {
	vals := []float64{42, 38, 85, 120, 160, 95, 60, 55, 110, 175, 190, 90,
		48, 40, 92, 128, 168, 102, 64, 58, 118, 182, 198, 96}
	pts := make([]Point, len(vals))
	for i, v := range vals {
		pts[i] = Point{Time: time.Date(2022+i/12, time.Month(i%12+1), 1, 0, 0, 0, 0, time.UTC), Value: v}
	}
	s, err := New(pts)
	if err != nil {
		panic(err)
	}
	return s
}

// cerca compara con tolerancia relativa 1e-9 y devuelve si coincidió,
// para que la prueba de paridad pueda imprimir su conteo X/Y en el log.
func cerca(t *testing.T, nombre string, got, want float64) bool {
	t.Helper()
	tol := 1e-9 * math.Max(1, math.Abs(want))
	if math.Abs(got-want) > tol {
		t.Errorf("%s: got %.12g, want %.12g", nombre, got, want)
		return false
	}
	return true
}

func TestNewOrdenaYValida(t *testing.T) {
	d := func(dia int, v float64) Point {
		return Point{Time: time.Date(2024, 1, dia, 0, 0, 0, 0, time.UTC), Value: v}
	}
	s, err := New([]Point{d(3, 30), d(1, 10), d(2, 20)})
	if err != nil {
		t.Fatal(err)
	}
	if s.Len() != 3 || s.Points[0].Value != 10 || s.Points[2].Value != 30 {
		t.Errorf("serie no ordenada: %+v", s.Points)
	}
	if _, err := New([]Point{d(1, 1), d(1, 2)}); err == nil {
		t.Error("fecha duplicada debió fallar")
	}
	if _, err := New([]Point{d(1, math.NaN())}); err == nil {
		t.Error("NaN debió fallar")
	}
	if _, err := New([]Point{{Value: 1}}); err == nil {
		t.Error("fecha cero debió fallar")
	}
}

func TestRemuestreoDiarioSemanalMensual(t *testing.T) {
	cafe := cafeDiario()
	diario, err := cafe.Resample(Daily, AggMean)
	if err != nil || diario.Len() != 60 {
		t.Fatalf("diario: n=%d err=%v", diario.Len(), err)
	}
	semanal, err := cafe.Resample(Weekly, AggMean)
	if err != nil {
		t.Fatal(err)
	}
	if semanal.Len() != 9 { // 8 semanas completas + 4 días, desde un lunes
		t.Fatalf("semanal: n=%d, want 9", semanal.Len())
	}
	if semanal.Points[0].Time.Weekday() != time.Monday {
		t.Errorf("bucket semanal no empieza en lunes: %v", semanal.Points[0].Time)
	}
	mensual, err := cafe.Resample(Monthly, AggSum)
	if err != nil || mensual.Len() != 2 {
		t.Fatalf("mensual: n=%d err=%v", mensual.Len(), err)
	}
	cerca(t, "suma enero café", mensual.Points[0].Value, 48525)
	if mensual.Points[1].Time.Month() != time.February || mensual.Points[1].Time.Day() != 1 {
		t.Errorf("bucket mensual mal fechado: %v", mensual.Points[1].Time)
	}
	// Lluvia ya es mensual: remuestrear mensual suma = identidad por mes.
	lluvia, err := lluviaMensual().Resample(Monthly, AggSum)
	if err != nil || lluvia.Len() != 24 {
		t.Fatalf("lluvia mensual: n=%d err=%v", lluvia.Len(), err)
	}
	cerca(t, "lluvia ene-2022", lluvia.Points[0].Value, 42)
}

func TestRemuestreoAgregaciones(t *testing.T) {
	cafe := cafeDiario()
	enero := func(agg Aggregation) float64 {
		s, err := cafe.Resample(Monthly, agg)
		if err != nil {
			t.Fatal(err)
		}
		return s.Points[0].Value
	}
	cerca(t, "count enero", enero(AggCount), 31)
	cerca(t, "first enero", enero(AggFirst), cafe.Points[0].Value)
	cerca(t, "last enero", enero(AggLast), cafe.Points[30].Value)
	if !(enero(AggMin) <= enero(AggMean) && enero(AggMean) <= enero(AggMax)) {
		t.Error("min <= media <= max no se cumple en enero")
	}
	if _, err := cafe.Resample(Frequency(9), AggMean); err == nil {
		t.Error("frecuencia inválida debió fallar")
	}
	if _, err := cafe.Resample(Daily, Aggregation(9)); err == nil {
		t.Error("agregación inválida debió fallar")
	}
	// Sin datos en un bucket no se inventa: serie con un hueco mensual.
	conHueco, _ := New([]Point{
		{Time: time.Date(2024, 1, 15, 0, 0, 0, 0, time.UTC), Value: 1},
		{Time: time.Date(2024, 3, 15, 0, 0, 0, 0, time.UTC), Value: 3},
	})
	rem, err := conHueco.Resample(Monthly, AggMean)
	if err != nil || rem.Len() != 2 {
		t.Errorf("remuestreo inventó febrero: n=%d err=%v", rem.Len(), err)
	}
}

func TestMediaMovilSimple(t *testing.T) {
	sma, err := cafeDiario().MovingAverage(7)
	if err != nil {
		t.Fatal(err)
	}
	if sma.Len() != 54 {
		t.Fatalf("SMA7 n=%d, want 54", sma.Len())
	}
	cerca(t, "SMA7 primero", sma.Points[0].Value, 1532.7142857142858)
	cerca(t, "SMA7 último", sma.Points[sma.Len()-1].Value, 1688.2857142857142)
	uno, err := cafeDiario().MovingAverage(1)
	if err != nil || uno.Len() != 60 {
		t.Errorf("SMA1: n=%d err=%v", uno.Len(), err)
	}
	if _, err := cafeDiario().MovingAverage(0); err == nil {
		t.Error("ventana 0 debió fallar")
	}
	if _, err := cafeDiario().MovingAverage(61); err == nil {
		t.Error("ventana mayor que la serie debió fallar")
	}
}

func TestMediaMovilExponencial(t *testing.T) {
	ema, err := cafeDiario().ExponentialMovingAverage(0.3)
	if err != nil {
		t.Fatal(err)
	}
	if ema.Len() != 60 {
		t.Fatalf("EMA n=%d, want 60", ema.Len())
	}
	cerca(t, "EMA semilla", ema.Points[0].Value, 1500)
	cerca(t, "EMA0.3 último", ema.Points[59].Value, 1684.2748634469726)
	span, err := cafeDiario().ExponentialMovingAverageSpan(10)
	if err != nil {
		t.Fatal(err)
	}
	cerca(t, "EMA span10 último", span.Points[59].Value, 1680.4942821078873)
	identidad, err := cafeDiario().ExponentialMovingAverage(1)
	if err != nil {
		t.Fatal(err)
	}
	cerca(t, "EMA alpha=1 es identidad", identidad.Points[59].Value, cafeDiario().Points[59].Value)
	for _, alpha := range []float64{0, -0.1, 1.5} {
		if _, err := cafeDiario().ExponentialMovingAverage(alpha); err == nil {
			t.Errorf("alpha %v debió fallar", alpha)
		}
	}
}

func TestTendenciaLinealExacta(t *testing.T) {
	pts := make([]Point, 10)
	for i := range pts {
		pts[i] = Point{Time: time.Date(2024, 1, 1+i, 0, 0, 0, 0, time.UTC), Value: 100 + 2*float64(i)}
	}
	s, _ := New(pts)
	tr, err := s.LinearTrend()
	if err != nil {
		t.Fatal(err)
	}
	cerca(t, "pendiente exacta", tr.SlopePerDay, 2)
	cerca(t, "intercepto exacto", tr.Intercept, 100)
	cerca(t, "R2 exacto", tr.RSquared, 1)
	cerca(t, "resid sd exacta", tr.ResidualStdDev, 0)
	cerca(t, "predicción", tr.Predict(time.Date(2024, 1, 21, 0, 0, 0, 0, time.UTC)), 140)
}

func TestTendenciaFixtures(t *testing.T) {
	tr, err := cafeDiario().LinearTrend()
	if err != nil {
		t.Fatal(err)
	}
	cerca(t, "café pendiente/día", tr.SlopePerDay, 3.0072242289524866)
	cerca(t, "café intercepto", tr.Intercept, 1520.7868852459017)
	cerca(t, "café R2", tr.RSquared, 0.8641687552758082)
	cerca(t, "café resid sd", tr.ResidualStdDev, 21.000435484087316)
	tl, err := lluviaMensual().LinearTrend()
	if err != nil {
		t.Fatal(err)
	}
	cerca(t, "lluvia pendiente/día", tl.SlopePerDay, 0.0738271748814863)
	if _, err := lluviaMensual().Resample(Monthly, AggMean); err != nil {
		t.Fatal(err)
	}
	una, _ := New([]Point{{Time: time.Now(), Value: 1}})
	if _, err := una.LinearTrend(); err == nil {
		t.Error("tendencia con 1 punto debió fallar")
	}
}

func TestIndicesEstacionales(t *testing.T) {
	mes, err := lluviaMensual().SeasonalIndices(ByMonth)
	if err != nil {
		t.Fatal(err)
	}
	if len(mes) != 12 {
		t.Fatalf("índices por mes: %d, want 12", len(mes))
	}
	cerca(t, "lluvia índice ene", mes[1], 0.4295942720763723)
	cerca(t, "lluvia índice jul", mes[7], 0.5918854415274463)
	cerca(t, "lluvia índice nov", mes[11], 1.8520286396181385)
	if !(mes[11] > 1 && mes[1] < 1) {
		t.Error("noviembre lluvioso y enero seco no se reflejan en los índices")
	}
	semana, err := cafeDiario().SeasonalIndices(ByWeekday)
	if err != nil {
		t.Fatal(err)
	}
	if len(semana) != 7 {
		t.Fatalf("índices por día de semana: %d, want 7", len(semana))
	}
	cerca(t, "café índice lunes", semana[int(time.Monday)], 0.9794622208415311)
	cerca(t, "café índice domingo", semana[int(time.Sunday)], 1.0217458838148494)
}

func TestDescomposicionEstacional(t *testing.T) {
	dec, err := lluviaMensual().Decompose(ByMonth)
	if err != nil {
		t.Fatal(err)
	}
	if dec.Trend.Len() != 24 || dec.Residual.Len() != 24 || len(dec.Seasonal) != 24 {
		t.Fatalf("descomposición incompleta: %d/%d/%d",
			dec.Trend.Len(), dec.Residual.Len(), len(dec.Seasonal))
	}
	cerca(t, "tendencia descomp. primero", dec.Trend.Points[0].Value, 99.85386553244682)
	cerca(t, "tendencia descomp. último", dec.Trend.Points[23].Value, 109.66016350614215)
	maxResid := 0.0
	lluvia := lluviaMensual()
	for i, r := range dec.Residual.Points {
		// Identidad multiplicativa: valor = tendencia*índice + residuo.
		reconstruido := dec.Trend.Points[i].Value*dec.Seasonal[i] + r.Value
		cerca(t, "reconstrucción", reconstruido, lluvia.Points[i].Value)
		maxResid = math.Max(maxResid, math.Abs(r.Value))
	}
	cerca(t, "residuo máximo", maxResid, 4.314298000990249)
}

func TestPronosticoLinealConIntervalo(t *testing.T) {
	pron, err := cafeDiario().ForecastLinear(7, Daily, 1.96)
	if err != nil {
		t.Fatal(err)
	}
	if len(pron) != 7 {
		t.Fatalf("pronóstico n=%d, want 7", len(pron))
	}
	// Último dato 2024-02-29; el pronóstico arranca 2024-03-01.
	if pron[0].Time.Format("2006-01-02") != "2024-03-01" {
		t.Errorf("primer paso en %v, want 2024-03-01", pron[0].Time)
	}
	cerca(t, "pron1 valor", pron[0].Value, 1701.2203389830509)
	cerca(t, "pron1 inferior", pron[0].Lower, 1658.6758312117245)
	cerca(t, "pron1 superior", pron[0].Upper, 1743.7648467543772)
	cerca(t, "pron7 valor", pron[6].Value, 1719.2636843567657)
	for _, p := range pron {
		if !(p.Lower < p.Value && p.Value < p.Upper) {
			t.Errorf("intervalo no contiene el valor: %+v", p)
		}
	}
	if pron[6].Upper-pron[6].Lower <= pron[0].Upper-pron[0].Lower {
		t.Error("el intervalo debe ensancharse con el horizonte")
	}
	// Mensual sobre lluvia: 2024-01, 2024-02, 2024-03.
	pm, err := lluviaMensual().ForecastLinear(3, Monthly, 0) // z=0 -> 1.96
	if err != nil {
		t.Fatal(err)
	}
	if pm[0].Time.Format("2006-01") != "2024-01" || pm[2].Time.Format("2006-01") != "2024-03" {
		t.Errorf("pronóstico mensual mal fechado: %v .. %v", pm[0].Time, pm[2].Time)
	}
	if _, err := cafeDiario().ForecastLinear(0, Daily, 1.96); err == nil {
		t.Error("0 pasos debió fallar")
	}
}

func cafeConHuecos() Series {
	cafe := cafeDiario()
	var pts []Point
	for i, p := range cafe.Points {
		if i == 10 || i == 11 || i == 25 {
			continue
		}
		pts = append(pts, p)
	}
	s, err := New(pts)
	if err != nil {
		panic(err)
	}
	return s
}

func TestDeteccionDeHuecos(t *testing.T) {
	huecos, err := cafeConHuecos().Gaps(Daily)
	if err != nil {
		t.Fatal(err)
	}
	if len(huecos) != 3 {
		t.Fatalf("huecos=%d, want 3", len(huecos))
	}
	esperados := []string{"2024-01-11", "2024-01-12", "2024-01-26"}
	for i, h := range huecos {
		if h.Format("2006-01-02") != esperados[i] {
			t.Errorf("hueco %d en %v, want %s", i, h, esperados[i])
		}
	}
	sin, err := cafeDiario().Gaps(Daily)
	if err != nil || len(sin) != 0 {
		t.Errorf("serie completa reportó huecos: %v %v", sin, err)
	}
	// Mensual: lluvia sin 2022-06.
	var pts []Point
	for _, p := range lluviaMensual().Points {
		if p.Time.Format("2006-01") == "2022-06" {
			continue
		}
		pts = append(pts, p)
	}
	s, _ := New(pts)
	hm, err := s.Gaps(Monthly)
	if err != nil || len(hm) != 1 || hm[0].Format("2006-01") != "2022-06" {
		t.Errorf("hueco mensual: %v %v", hm, err)
	}
}

func TestRellenoDeclarado(t *testing.T) {
	s := cafeConHuecos()
	lineal, err := s.FillGaps(Daily, FillLinear)
	if err != nil {
		t.Fatal(err)
	}
	if lineal.Series.Len() != 60 || len(lineal.Filled) != 3 {
		t.Fatalf("relleno lineal: n=%d imputados=%d", lineal.Series.Len(), len(lineal.Filled))
	}
	cerca(t, "lineal día 10", lineal.Series.Points[10].Value, 1546.6666666666667)
	cerca(t, "lineal día 11", lineal.Series.Points[11].Value, 1562.3333333333333)
	cerca(t, "lineal día 25", lineal.Series.Points[25].Value, 1605)
	// Lo imputado queda declarado con fecha, nunca silencioso.
	if lineal.Filled[0].Format("2006-01-02") != "2024-01-11" {
		t.Errorf("imputado declarado mal fechado: %v", lineal.Filled)
	}
	forward, err := s.FillGaps(Daily, FillForward)
	if err != nil {
		t.Fatal(err)
	}
	cerca(t, "forward día 10", forward.Series.Points[10].Value, 1531)
	backward, err := s.FillGaps(Daily, FillBackward)
	if err != nil {
		t.Fatal(err)
	}
	cerca(t, "backward día 11", backward.Series.Points[11].Value, cafeDiario().Points[12].Value)
	cero, err := s.FillGaps(Daily, FillZero)
	if err != nil {
		t.Fatal(err)
	}
	cerca(t, "cero día 10", cero.Series.Points[10].Value, 0)
	media, err := s.FillGaps(Daily, FillMean)
	if err != nil {
		t.Fatal(err)
	}
	cerca(t, "media día 10", media.Series.Points[10].Value, 1610.982456140351)
	// Más de un punto por periodo: exige remuestrear antes, no adivina.
	if _, err := cafeDiario().FillGaps(Monthly, FillLinear); err == nil {
		t.Error("relleno con varios puntos por mes debió fallar")
	}
	if _, err := s.FillGaps(Daily, FillMethod(9)); err == nil {
		t.Error("método inválido debió fallar")
	}
}

func TestVariacionPorcentual(t *testing.T) {
	p1, err := cafeDiario().PctChange(1)
	if err != nil || p1.Len() != 59 {
		t.Fatalf("pct1: n=%d err=%v", p1.Len(), err)
	}
	cerca(t, "café pct1 último", p1.Points[p1.Len()-1].Value, 0.5350772889417321)
	p7, err := cafeDiario().PctChange(7)
	if err != nil {
		t.Fatal(err)
	}
	cerca(t, "café pct7 último", p7.Points[p7.Len()-1].Value, 0.7747318235995282)
	// Interanual de lluvia: diciembre 90 -> 96 = +6.666...%.
	p12, err := lluviaMensual().PctChange(12)
	if err != nil || p12.Len() != 12 {
		t.Fatalf("pct12: n=%d err=%v", p12.Len(), err)
	}
	cerca(t, "lluvia pct12 último", p12.Points[p12.Len()-1].Value, 6.666666666666665)
	// Base cero: se omite, no se inventa.
	conCero, _ := New([]Point{
		{Time: time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC), Value: 0},
		{Time: time.Date(2024, 1, 2, 0, 0, 0, 0, time.UTC), Value: 50},
		{Time: time.Date(2024, 1, 3, 0, 0, 0, 0, time.UTC), Value: 75},
	})
	pc, err := conCero.PctChange(1)
	if err != nil || pc.Len() != 1 {
		t.Fatalf("pct con base cero: n=%d err=%v", pc.Len(), err)
	}
	cerca(t, "pct tras cero", pc.Points[0].Value, 50)
	if _, err := cafeDiario().PctChange(0); err == nil {
		t.Error("rezago 0 debió fallar")
	}
}

// TestParidadOraculoPython contrasta 39 métricas contra testdata/paridad.json,
// generado por el oráculo Python stdlib (no embarcado).
func TestParidadOraculoPython(t *testing.T) {
	raw, err := os.ReadFile("testdata/paridad.json")
	if err != nil {
		t.Fatalf("falta la fixture de paridad: %v", err)
	}
	var esperado map[string]float64
	if err := json.Unmarshal(raw, &esperado); err != nil {
		t.Fatal(err)
	}
	cafe, lluvia := cafeDiario(), lluviaMensual()
	semanal, _ := cafe.Resample(Weekly, AggMean)
	mensualSuma, _ := cafe.Resample(Monthly, AggSum)
	mensualMedia, _ := cafe.Resample(Monthly, AggMean)
	diario, _ := cafe.Resample(Daily, AggMean)
	sma, _ := cafe.MovingAverage(7)
	ema, _ := cafe.ExponentialMovingAverage(0.3)
	emaSpan, _ := cafe.ExponentialMovingAverageSpan(10)
	tr, _ := cafe.LinearTrend()
	tl, _ := lluvia.LinearTrend()
	pron, _ := cafe.ForecastLinear(7, Daily, 1.96)
	idxSem, _ := cafe.SeasonalIndices(ByWeekday)
	idxMes, _ := lluvia.SeasonalIndices(ByMonth)
	dec, _ := lluvia.Decompose(ByMonth)
	p1, _ := cafe.PctChange(1)
	p7, _ := cafe.PctChange(7)
	p12, _ := lluvia.PctChange(12)
	huecos, _ := cafeConHuecos().Gaps(Daily)
	lineal, _ := cafeConHuecos().FillGaps(Daily, FillLinear)
	forward, _ := cafeConHuecos().FillGaps(Daily, FillForward)
	media, _ := cafeConHuecos().FillGaps(Daily, FillMean)
	suma2022 := 0.0
	for _, p := range lluvia.Points[:12] {
		suma2022 += p.Value
	}
	maxResid := 0.0
	for _, r := range dec.Residual.Points {
		maxResid = math.Max(maxResid, math.Abs(r.Value))
	}
	obtenido := map[string]float64{
		"cafe_diario_n":                    float64(diario.Len()),
		"cafe_ema03_ultimo":                ema.Points[59].Value,
		"cafe_ema_span10_ultimo":           emaSpan.Points[59].Value,
		"cafe_idx_domingo":                 idxSem[int(time.Sunday)],
		"cafe_idx_lunes":                   idxSem[int(time.Monday)],
		"cafe_intercepto":                  tr.Intercept,
		"cafe_mensual_media_feb":           mensualMedia.Points[1].Value,
		"cafe_mensual_suma_ene":            mensualSuma.Points[0].Value,
		"cafe_pct1_ultimo":                 p1.Points[p1.Len()-1].Value,
		"cafe_pct7_ultimo":                 p7.Points[p7.Len()-1].Value,
		"cafe_pendiente_dia":               tr.SlopePerDay,
		"cafe_r2":                          tr.RSquared,
		"cafe_resid_sd":                    tr.ResidualStdDev,
		"cafe_semanal_media_0":             semanal.Points[0].Value,
		"cafe_semanal_media_1":             semanal.Points[1].Value,
		"cafe_semanal_n":                   float64(semanal.Len()),
		"cafe_sma7_primero":                sma.Points[0].Value,
		"cafe_sma7_ultimo":                 sma.Points[sma.Len()-1].Value,
		"huecos_n":                         float64(len(huecos)),
		"lluvia_descomp_resid_max_abs":     maxResid,
		"lluvia_descomp_tendencia_primero": dec.Trend.Points[0].Value,
		"lluvia_descomp_tendencia_ultimo":  dec.Trend.Points[23].Value,
		"lluvia_idx_ene":                   idxMes[1],
		"lluvia_idx_jul":                   idxMes[7],
		"lluvia_idx_nov":                   idxMes[11],
		"lluvia_mensual_suma_2022":         suma2022,
		"lluvia_pct12_ultimo":              p12.Points[p12.Len()-1].Value,
		"lluvia_pendiente_dia":             tl.SlopePerDay,
		"pron1_inf":                        pron[0].Lower,
		"pron1_sup":                        pron[0].Upper,
		"pron1_valor":                      pron[0].Value,
		"pron7_inf":                        pron[6].Lower,
		"pron7_sup":                        pron[6].Upper,
		"pron7_valor":                      pron[6].Value,
		"relleno_forward_10":               forward.Series.Points[10].Value,
		"relleno_lineal_10":                lineal.Series.Points[10].Value,
		"relleno_lineal_11":                lineal.Series.Points[11].Value,
		"relleno_lineal_25":                lineal.Series.Points[25].Value,
		"relleno_media":                    media.Series.Points[10].Value,
	}
	if len(obtenido) != len(esperado) {
		t.Errorf("métricas Go=%d, oráculo=%d; deben coincidir en número",
			len(obtenido), len(esperado))
	}
	coincidencias := 0
	for nombre, want := range esperado {
		got, ok := obtenido[nombre]
		if !ok {
			t.Errorf("métrica del oráculo sin contraparte Go: %s", nombre)
			continue
		}
		if cerca(t, "paridad "+nombre, got, want) {
			coincidencias++
		}
	}
	t.Logf("paridad oráculo Python stdlib: %d/%d métricas coinciden (tol rel 1e-9)",
		coincidencias, len(esperado))
	if coincidencias != len(esperado) {
		t.Errorf("paridad incompleta: %d/%d", coincidencias, len(esperado))
	}
}
