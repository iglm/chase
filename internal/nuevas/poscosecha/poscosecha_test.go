package poscosecha

import (
	"math"
	"testing"
)

func TestFermentacion(t *testing.T) {
	minH, maxH, err := VentanaFermentacion(20, 18)
	if err != nil || math.Abs(minH-14.4) > 1e-9 || math.Abs(maxH-21.6) > 1e-9 {
		t.Fatal(minH, maxH, err)
	}
	// A 10°C tarda el doble; a 30°C la mitad.
	frio, _, _ := VentanaFermentacion(10, 18)
	calido, _, _ := VentanaFermentacion(30, 18)
	if math.Abs(frio-28.8) > 1e-9 || math.Abs(calido-7.2) > 1e-9 {
		t.Fatal(frio, calido)
	}
	r, _ := RiesgoSobrefermentacion(40, 20, 18)
	if r[:5] != "sobre" {
		t.Fatal(r)
	}
}
func TestSecado(t *testing.T) {
	k, err := CalibrarK(50, 30, 10, 10) // -ln(20/40)/10 = ln2/10
	if err != nil || math.Abs(k-math.Ln2/10) > 1e-12 {
		t.Fatal(k, err)
	}
	h, _ := HumedadSecado(50, 10, k, 10)
	if math.Abs(h-30) > 1e-9 {
		t.Fatal(h)
	}
	horas, _ := HorasParaHumedad(50, 10, k, 11)
	h2, _ := HumedadSecado(50, 10, k, horas)
	if math.Abs(h2-11) > 1e-9 {
		t.Fatal(horas, h2)
	}
	masa, _ := MasaFinalSecado(100, 20, 11)
	if math.Abs(masa-100.0*80/89) > 1e-9 {
		t.Fatal(masa)
	}
}
