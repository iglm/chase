package poblacion

import (
	"math"
	"testing"
)

func TestDensidad(t *testing.T) {
	p, err := PlantasHaMarco(2, 1) // café 2x1 m
	if err != nil || p != 5000 {
		t.Errorf("marco %v %v", p, err)
	}
	p, _ = PlantasHaMarco(3, 3) // cacao 3x3
	if math.Abs(p-1111.111) > 0.001 {
		t.Errorf("cacao %v", p)
	}
	tri, _ := PlantasHaTresbolillo(3)
	if math.Abs(tri-1283.0) > 0.5 {
		t.Errorf("tresbolillo %v", tri)
	}
	d, _ := DistanciaParaDensidad(5000)
	if math.Abs(d-1.4142) > 0.001 {
		t.Errorf("distancia %v", d)
	}
	ef, _ := PlantasEfectivas(5000, 10)
	if ef != 4500 {
		t.Errorf("efectivas %v", ef)
	}
}

func TestHumedadYCargas(t *testing.T) {
	// 1000 kg al 20 % -> al 12 %: 1000*80/88=909,09
	v, err := AjusteHumedad(1000, 20, 12)
	if err != nil || math.Abs(v-909.0909) > 0.001 {
		t.Errorf("humedad %v", v)
	}
	ms, _ := MateriaSeca(1000, 20)
	if ms != 800 {
		t.Errorf("MS %v", ms)
	}
	cargas, arrobas := CargasCafe(1250)
	if cargas != 10 || arrobas != 100 {
		t.Errorf("cargas %v arrobas %v", cargas, arrobas)
	}
	perg, _ := CerezaAPergamino(5000, 5)
	if perg != 1000 {
		t.Errorf("pergamino %v", perg)
	}
	exc, _ := PergaminoAExcelso(1000, 0.8)
	if exc != 800 {
		t.Errorf("excelso %v", exc)
	}
	r, _ := RendimientoKgHa(2500, 2)
	if r != 1250 {
		t.Errorf("rendimiento %v", r)
	}
	if RendimientoDesdePlanta(0.5, 5000) != 2500 {
		t.Error("rendimiento planta")
	}
}

func TestMuestreo(t *testing.T) {
	est, err := EstimarMuestreo([]float64{0.4, 0.5, 0.6, 0.5, 0.5})
	if err != nil {
		t.Fatal(err)
	}
	if math.Abs(est.Media-0.5) > 1e-12 {
		t.Errorf("media %v", est.Media)
	}
	if est.IC95Inferior >= 0.5 || est.IC95Superior <= 0.5 {
		t.Errorf("IC %+v", est)
	}
	ic, _ := IndiceCosecha(40, 100)
	if ic != 0.4 {
		t.Errorf("IC %v", ic)
	}
}
