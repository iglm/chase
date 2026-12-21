package balancehidrico

import (
	"math"
	"testing"
)

func suelo() Suelo {
	return Suelo{CapacidadCampo: 0.32, PuntoMarchitez: 0.18, ProfundidadRaizM: 0.6, FraccionP: 0.5}
}

func TestTAWRAWKs(t *testing.T) {
	taw, _ := suelo().TAW()
	if math.Abs(taw-84) > 1e-9 { // 0,14*600 mm
		t.Errorf("TAW %v", taw)
	}
	raw, _ := suelo().RAW()
	if math.Abs(raw-42) > 1e-9 {
		t.Errorf("RAW %v", raw)
	}
	ks, _ := suelo().Ks(42)
	if ks != 1 {
		t.Errorf("Ks en RAW %v", ks)
	}
	ks, _ = suelo().Ks(63) // mitad entre RAW y TAW -> 0,5
	if math.Abs(ks-0.5) > 1e-12 {
		t.Errorf("Ks medio %v", ks)
	}
	ks, _ = suelo().Ks(84)
	if ks != 0 {
		t.Errorf("Ks en TAW %v", ks)
	}
}

func TestSimular(t *testing.T) {
	dias := []DiaEntrada{
		{ET0: 4, Kc: 1, Lluvia: 0, Riego: 0, FraccionEfectiva: 0.8},
		{ET0: 4, Kc: 1, Lluvia: 50, Riego: 0, FraccionEfectiva: 0.8},
		{ET0: 5, Kc: 1.1, Lluvia: 0, Riego: 10, FraccionEfectiva: 0.8},
	}
	out, err := Simular(suelo(), 40, dias)
	if err != nil {
		t.Fatal(err)
	}
	if math.Abs(out[0].Dr-44) > 1e-9 || !out[0].NecesitaRiego {
		t.Errorf("día1 %+v", out[0])
	}
	// Día 2: Ks=(84-44)/42=0,952; ETc=3,81; lluvia efectiva 40 -> Dr=7,81
	if math.Abs(out[1].Dr-7.8095) > 0.001 {
		t.Errorf("día2 Dr %v", out[1].Dr)
	}
	// Día 3: Dr 7,81 + ETc 5,5 - riego 10 = 3,31
	if math.Abs(out[2].Dr-3.3095) > 0.001 || out[2].Percolacion != 0 {
		t.Errorf("día3 %+v", out[2])
	}
	d, _ := DiasHastaRiego(suelo(), 22, 4)
	if math.Abs(d-5) > 1e-9 {
		t.Errorf("días hasta riego %v", d)
	}
	lb, _ := LaminaBruta(30, 0.75)
	if math.Abs(lb-40) > 1e-9 {
		t.Errorf("lámina bruta %v", lb)
	}
}

func TestKcCurva(t *testing.T) {
	curva := []PuntoKc{{0, 0.4}, {30, 0.4}, {60, 1.1}, {90, 1.1}, {120, 0.7}}
	kc, _ := KcEn(curva, 45)
	if math.Abs(kc-0.75) > 1e-12 {
		t.Errorf("Kc 45: %v", kc)
	}
	kc, _ = KcEn(curva, 200)
	if kc != 0.7 {
		t.Errorf("Kc final %v", kc)
	}
	kc, _ = KcEn(curva, -5)
	if kc != 0.4 {
		t.Errorf("Kc inicial %v", kc)
	}
}
