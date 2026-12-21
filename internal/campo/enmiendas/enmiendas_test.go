package enmiendas

import (
	"math"
	"testing"
)

func TestCal(t *testing.T) {
	v, err := CalPorAluminio(2, 1.65)
	if err != nil || math.Abs(v-3.3) > 1e-12 {
		t.Errorf("cal por Al %v %v", v, err)
	}
	// CIC 10, V 40%->70%, 20 cm, DA 1,0: delta 3 cmolc/kg;
	// 3*0,5 g/kg * 2e6 kg/ha /1e6 = 3 t/ha
	v, _ = CalPorSaturacionBases(10, 0.4, 0.7, 20, 1.0)
	if math.Abs(v-3) > 1e-12 {
		t.Errorf("cal por bases %v", v)
	}
	v, _ = CalPorSaturacionBases(10, 0.7, 0.4, 20, 1.0)
	if v != 0 {
		t.Errorf("sin necesidad %v", v)
	}
	d, _ := AjustePRNT(3, 75)
	if math.Abs(d-4) > 1e-12 {
		t.Errorf("PRNT %v", d)
	}
}

func TestEleccionCal(t *testing.T) {
	casos := []struct {
		ca, mg float64
		want   TipoCal
	}{
		{4, 2, Calcitica},     // Mg alto: calcítica (regla de la casa)
		{4, 0.3, Dolomitica},  // Mg bajo
		{6, 0.55, Dolomitica}, // Ca:Mg > 10
		{1.5, 0.6, Calcitica}, // Ca:Mg < 3
		{3, 0, Dolomitica},
		{3, 0.8, Calcitica}, // intermedio, defecto calcítica
	}
	for _, c := range casos {
		got, razon, err := EleccionCal(c.ca, c.mg)
		if err != nil || got != c.want || razon == "" {
			t.Errorf("Ca %v Mg %v: %s (%s) %v", c.ca, c.mg, got, razon, err)
		}
	}
}

func TestYesoYAportes(t *testing.T) {
	// CIC 20, PSI 20->5, 30 cm, DA 1,3, pureza 90:
	// delta=3 cmolc/kg; masa=3,9e6 kg; puro=3*0,86*3,9=10,062 t; /0,9=11,18
	v, err := YesoPorSodio(20, 20, 5, 30, 1.3, 90)
	if err != nil || math.Abs(v-11.18) > 0.01 {
		t.Errorf("yeso %v %v", v, err)
	}
	ca, mg := AporteCal(2, 45, 18)
	// Ca: 2000*0,45*40,08/56,08=643,3; Mg: 2000*0,18*24,31/40,30=217,2
	if math.Abs(ca-643.3) > 0.5 || math.Abs(mg-217.2) > 0.5 {
		t.Errorf("aportes Ca %v Mg %v", ca, mg)
	}
	sat, _ := SaturacionAluminio(2, 3, 1, 0.5, 0)
	if math.Abs(sat-30.769) > 0.001 {
		t.Errorf("sat Al %v", sat)
	}
	b, _ := BultosCal(3.3, 1.5, 50)
	if b != 99 {
		t.Errorf("bultos %d", b)
	}
}
