package cultivo

import (
	"math"
	"testing"
)

func parametros(calibrado bool) Parametros {
	return Parametros{TempBase: 10, TempOptima: 30, GDDFloracion: 600, GDDMadurez: 1200,
		LAIMax: 4, CoefExtincion: 0.6, RUE: 1.4, IndiceCosecha: 0.4,
		CapacidadCampoMM: 120, FraccionEstres: 0.5,
		Procedencia: "parámetros de prueba sintéticos", Calibrado: calibrado}
}
func clima(lluvia float64) []DiaClima {
	c := make([]DiaClima, 180)
	for i := range c {
		c[i] = DiaClima{Tmin: 18, Tmax: 28, LluviaMM: lluvia, Radiacion: 18, ET0: 4}
	}
	return c
}

func TestEscenariosYAdvertencia(t *testing.T) {
	secano := Escenario{Nombre: "secano", FactorNitrogeno: 1, FactorSombra: 1, AguaInicialMM: 60}
	riego := Escenario{Nombre: "riego", RiegoMM: []float64{5}, FactorNitrogeno: 1, FactorSombra: 1, AguaInicialMM: 60}
	rSeco, err := Simular(parametros(false), clima(0.5), secano)
	if err != nil {
		t.Fatal(err)
	}
	rRiego, err := Simular(parametros(false), clima(0.5), riego)
	if err != nil {
		t.Fatal(err)
	}
	if !(rRiego.RendimientoKgHa > rSeco.RendimientoKgHa) {
		t.Errorf("riego %.0f debió superar secano %.0f", rRiego.RendimientoKgHa, rSeco.RendimientoKgHa)
	}
	if len(rSeco.Advertencias) == 0 {
		t.Error("sin calibrar debe advertir")
	}
	rCal, _ := Simular(parametros(true), clima(0.5), secano)
	if len(rCal.Advertencias) != 0 {
		t.Errorf("calibrado no debe advertir: %v", rCal.Advertencias)
	}
	// sombra reduce biomasa
	sombra := secano
	sombra.FactorSombra = 0.5
	rSombra, _ := Simular(parametros(true), clima(5), sombra)
	rSol, _ := Simular(parametros(true), clima(5), secano)
	if !(rSombra.BiomasaKgHa < rSol.BiomasaKgHa) {
		t.Error("sombra debió reducir biomasa")
	}
	// sin procedencia no hay simulación
	p := parametros(true)
	p.Procedencia = ""
	if _, err := Simular(p, clima(1), secano); err == nil {
		t.Error("sin procedencia debió fallar")
	}
	t.Logf("secano=%.0f riego=%.0f kg/ha dias=%d estresFlor=%.2f", rSeco.RendimientoKgHa, rRiego.RendimientoKgHa, rSeco.DiasCiclo, rSeco.EstresFloracion)
}

func TestMonteCarlo(t *testing.T) {
	esc := []Escenario{
		{Nombre: "secano", FactorNitrogeno: 0.8, FactorSombra: 1, AguaInicialMM: 60},
		{Nombre: "riego", RiegoMM: []float64{4}, FactorNitrogeno: 0.8, FactorSombra: 1, AguaInicialMM: 60},
	}
	inc := Incertidumbre{CVParametros: 0.1, CVLluvia: 0.3, CVRadiacion: 0.05, DesvTemp: 1, Repeticiones: 200, Semilla: 42}
	res, err := CompararEscenarios(parametros(false), clima(1), esc, inc)
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range res {
		if !(r.P10 <= r.P50 && r.P50 <= r.P90) {
			t.Errorf("percentiles desordenados: %+v", r)
		}
		if math.IsNaN(r.P50) {
			t.Error("P50 NaN")
		}
	}
	if !(res[1].P50 > res[0].P50) {
		t.Errorf("P50 riego %.0f <= secano %.0f", res[1].P50, res[0].P50)
	}
	// reproducibilidad con semilla
	res2, _ := CompararEscenarios(parametros(false), clima(1), esc, inc)
	if res[0].P50 != res2[0].P50 {
		t.Error("misma semilla debe reproducir")
	}
	t.Logf("secano P10/P50/P90=%.0f/%.0f/%.0f riego=%.0f/%.0f/%.0f",
		res[0].P10, res[0].P50, res[0].P90, res[1].P10, res[1].P50, res[1].P90)
}
