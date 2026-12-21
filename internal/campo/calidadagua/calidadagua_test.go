package calidadagua

import (
	"math"
	"testing"
)

func TestRASyTDS(t *testing.T) {
	// Na 6, Ca 4, Mg 2 -> 6/sqrt(3)=3,464
	ras, err := RAS(6, 4, 2)
	if err != nil || math.Abs(ras-3.4641) > 0.001 {
		t.Errorf("RAS %v %v", ras, err)
	}
	if TDSDesdeCE(1.5) != 960 {
		t.Error("TDS")
	}
	if math.Abs(CEDesdeTDS(960)-1.5) > 1e-12 {
		t.Error("CE")
	}
	if _, err := RAS(1, 0, 0); err == nil {
		t.Error("RAS sin Ca+Mg debió fallar")
	}
}

func TestRestriccionesFAO29(t *testing.T) {
	if RestriccionSalinidad(0.5) != SinRestriccion {
		t.Error("salinidad baja")
	}
	if RestriccionSalinidad(1.5) != RestriccionLeve {
		t.Error("salinidad media")
	}
	if RestriccionSalinidad(4) != RestriccionSevera {
		t.Error("salinidad alta")
	}
	// RAS bajo con CE alta: sin restricción de infiltración.
	if RestriccionInfiltracion(2, 1.0) != SinRestriccion {
		t.Error("infiltración ok")
	}
	// RAS alto con CE muy baja: severa (agua que dispersa arcillas).
	if RestriccionInfiltracion(15, 0.3) != RestriccionSevera {
		t.Error("infiltración severa")
	}
	if RestriccionInfiltracion(15, 2.0) != RestriccionLeve {
		t.Error("infiltración leve")
	}
}

func TestInforme(t *testing.T) {
	inf, err := Evaluar(Analisis{CE: 1.2, Na: 6, Ca: 4, Mg: 2, Cl: 5, B: 0.5, HCO3: 2, PH: 7.4})
	if err != nil {
		t.Fatal(err)
	}
	if inf.ClaseUSSL != "C3-S1" {
		t.Errorf("USSL %s", inf.ClaseUSSL)
	}
	if inf.Dureza != 300 {
		t.Errorf("dureza %v", inf.Dureza)
	}
	if inf.Toxicidad["cloruro"] != RestriccionLeve {
		t.Error("toxicidad Cl")
	}
	if inf.Toxicidad["boro"] != SinRestriccion {
		t.Error("toxicidad B")
	}
	na, _ := PorcentajeSodio(6, 4, 2, 0)
	if math.Abs(na-50) > 1e-9 {
		t.Errorf("%%Na %v", na)
	}
}
