package cosecha

import (
	"math"
	"testing"
)

func cerca(a, b float64) bool { return math.Abs(a-b) < 1e-9 }

func TestCadenaCompleta(t *testing.T) {
	r, err := Calcular(Entrada{CerezaKg: 5000, FactorCerezaPergamino: 5, HumedadMedidaPct: 20, HumedadObjetivoPct: 11, RendimientoTrilla: 0.8, Arboles: 5000, AreaHa: 1, PrecioCargaPergamino: 2000000})
	if err != nil {
		t.Fatal(err)
	}
	// 1000 kg a 20% -> 1000*80/89 seco; excelso 80%; cargas /125.
	seco := 1000.0 * 80 / 89
	if !cerca(r.PergaminoSecoKg, seco) || !cerca(r.ExcelsoKg, seco*0.8) || !cerca(r.CargasPergamino, seco/125) {
		t.Fatalf("%+v seco=%v", r, seco)
	}
	if !cerca(r.CerezaPorArbolKg, 1) || !cerca(r.IngresoEstimado, seco/125*2000000) {
		t.Fatalf("%+v", r)
	}
}
func TestSinCorreccionSiMismaHumedad(t *testing.T) {
	r, _ := Calcular(Entrada{CerezaKg: 450, FactorCerezaPergamino: 4.5, HumedadMedidaPct: 11, HumedadObjetivoPct: 11, RendimientoTrilla: 1})
	if !cerca(r.PergaminoSecoKg, 100) {
		t.Fatal(r)
	}
}
func TestMuestreoYFactorReal(t *testing.T) {
	total, por, err := EstimarCerezaLote(30, 20, 4000)
	if err != nil || total != 6000 || por != 1.5 {
		t.Fatal(total, por, err)
	}
	f, _ := FactorReal(5200, 1000)
	if !cerca(f, 5.2) {
		t.Fatal(f)
	}
}
func TestErrores(t *testing.T) {
	for _, e := range []Entrada{{FactorCerezaPergamino: 0}, {CerezaKg: 1, FactorCerezaPergamino: 5, HumedadMedidaPct: 100}, {CerezaKg: 1, FactorCerezaPergamino: 5, RendimientoTrilla: 2}} {
		if _, err := Calcular(e); err == nil {
			t.Fatalf("sin error: %+v", e)
		}
	}
}
