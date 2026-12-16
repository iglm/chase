package ta

import (
	"math"
	"testing"

	"github.com/iglm/chase/internal/trading/broker"
)

func mkCandles(closes []float64) []broker.Candle {
	out := make([]broker.Candle, len(closes))
	for i, c := range closes {
		out[i] = broker.Candle{Open: c, High: c + 1, Low: c - 1, Close: c, Volume: 10}
	}
	return out
}

func TestExtraOBV(t *testing.T) {
	obv := OBV(mkCandles([]float64{10, 11, 11, 9}))
	want := []float64{0, 10, 10, 0}
	for i := range want {
		if obv[i] != want[i] {
			t.Errorf("OBV[%d] = %v, quiero %v", i, obv[i], want[i])
		}
	}
	if len(OBV(nil)) != 0 {
		t.Error("OBV vacío debe dar serie vacía")
	}
}

func TestExtraCCIWilliamsROC(t *testing.T) {
	flat := mkCandles([]float64{10, 10, 10, 10, 10})
	cci := CCI(flat, 3)
	if cci[4] != 0 || !math.IsNaN(cci[0]) {
		t.Errorf("CCI plano = %v (warmup %v)", cci[4], cci[0])
	}
	up := mkCandles([]float64{10, 11, 12, 13, 14})
	if CCI(up, 3)[4] <= 0 {
		t.Error("CCI en subida debe ser positivo")
	}
	wr := WilliamsR(up, 3)
	// Última ventana: H máx 15, L mín 11, cierre 14 → -100*(15-14)/4 = -25.
	if math.Abs(wr[4]-(-25)) > 1e-9 {
		t.Errorf("WilliamsR = %v, quiero -25", wr[4])
	}
	flatCandle := []broker.Candle{{High: 10, Low: 10, Close: 10}, {High: 10, Low: 10, Close: 10}}
	if WilliamsR(flatCandle, 2)[1] != -50 {
		t.Error("WilliamsR plano debe dar -50 neutro")
	}
	roc := ROC([]float64{100, 110, 121}, 1)
	if math.Abs(roc[1]-10) > 1e-9 || math.Abs(roc[2]-10) > 1e-9 || !math.IsNaN(roc[0]) {
		t.Errorf("ROC = %v", roc)
	}
	if !math.IsNaN(ROC([]float64{0, 5}, 1)[1]) {
		t.Error("ROC con base 0 debe ser NaN, no infinito")
	}
}

func TestExtraMFIDonchianKeltner(t *testing.T) {
	up := mkCandles([]float64{10, 11, 12, 13, 14, 15})
	if mfi := MFI(up, 3); mfi[5] != 100 {
		t.Errorf("MFI solo subida = %v, quiero 100", mfi[5])
	}
	flat := mkCandles([]float64{10, 10, 10, 10})
	if mfi := MFI(flat, 2); mfi[3] != 50 {
		t.Errorf("MFI plano = %v, quiero 50", mfi[3])
	}
	upper, lower, mid := Donchian(up, 3)
	if upper[5] != 16 || lower[5] != 12 || mid[5] != 14 {
		t.Errorf("Donchian = %v %v %v", upper[5], lower[5], mid[5])
	}
	ku, km, kl := Keltner(up, 3, 2)
	if math.IsNaN(km[5]) || !(ku[5] > km[5] && km[5] > kl[5]) {
		t.Errorf("Keltner = %v %v %v", ku[5], km[5], kl[5])
	}
	if !math.IsNaN(km[0]) {
		t.Error("Keltner debe tener NaN en calentamiento")
	}
}

func TestExtraPivotsSupertrend(t *testing.T) {
	p, r1, s1, r2, s2, _, _ := PivotPoints(broker.Candle{High: 12, Low: 9, Close: 11})
	// P = 32/3 ≈ 10.667; R1 = 2P-9; S1 = 2P-12; R2 = P+3; S2 = P-3.
	if math.Abs(p-32.0/3) > 1e-9 || math.Abs(r1-(64.0/3-9)) > 1e-9 || math.Abs(s1-(64.0/3-12)) > 1e-9 {
		t.Errorf("pivotes P=%v R1=%v S1=%v", p, r1, s1)
	}
	if math.Abs(r2-(p+3)) > 1e-9 || math.Abs(s2-(p-3)) > 1e-9 {
		t.Errorf("R2=%v S2=%v", r2, s2)
	}
	var closes []float64
	for i := 0; i < 30; i++ {
		closes = append(closes, 100+float64(i))
	}
	line, trendUp := Supertrend(mkCandles(closes), 10, 3)
	last := len(closes) - 1
	if math.IsNaN(line[last]) || !trendUp[last] || line[last] >= closes[last] {
		t.Errorf("Supertrend alcista: línea=%v up=%v cierre=%v", line[last], trendUp[last], closes[last])
	}
	if !math.IsNaN(line[0]) {
		t.Error("Supertrend debe tener NaN en calentamiento")
	}
	// Periodo inválido: todo NaN, sin panic.
	for _, v := range CCI(mkCandles(closes), 0) {
		if !math.IsNaN(v) {
			t.Error("periodo 0 debe dar todo NaN")
			break
		}
	}
}
