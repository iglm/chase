package et0

import (
	"math"
	"testing"
)

// Ejemplo FAO-56 (Allen et al. 1998, ejemplo 18): Uccle, Bélgica, 6 de julio,
// lat 50,8 N, altitud 100 m, Tmax 21,5, Tmin 12,3, HRmax 84, HRmin 63,
// viento 2,78 m/s a 2 m, Rs 22,07 MJ/m²/día -> ET0 ≈ 3,97 mm/día con
// intermedios sin redondear (Rn≈13,3, Δ≈0,122, γ≈0,0665).
func TestEjemploFAO56(t *testing.T) {
	r, err := PenmanMonteith(Entrada{
		LatitudGrados: 50.8, AltitudM: 100, DiaJuliano: 187,
		Tmax: 21.5, Tmin: 12.3, HRmax: 84, HRmin: 63,
		Viento2m: 2.78, RadiacionSolar: 22.07, HorasSol: -1,
	})
	if err != nil {
		t.Fatal(err)
	}
	if math.Abs(r.ET0-3.97) > 0.03 {
		t.Errorf("ET0 ejemplo FAO: %v, esperado ~3,97", r.ET0)
	}
	if r.MetodoRs != "medida" {
		t.Errorf("método Rs %s", r.MetodoRs)
	}
	if math.Abs(r.Ra-41.09) > 0.3 {
		t.Errorf("Ra %v esperado ~41,1", r.Ra)
	}
}

func TestComponentes(t *testing.T) {
	// e°(25 °C) = 3,17 kPa (tabla FAO-56).
	if got := PresionSaturacion(25); math.Abs(got-3.167) > 0.005 {
		t.Errorf("e°(25)=%v", got)
	}
	// Δ a 25 °C ≈ 0,189 kPa/°C.
	if got := DeltaPendiente(25); math.Abs(got-0.1887) > 0.002 {
		t.Errorf("Δ(25)=%v", got)
	}
	// Presión a 1800 m ≈ 81,8 kPa.
	if got := PresionAtmosferica(1800); math.Abs(got-81.8) > 0.5 {
		t.Errorf("P(1800)=%v", got)
	}
	// Viento 3 m/s a 10 m -> ~2,24 m/s a 2 m.
	u2, err := VientoA2m(3, 10)
	if err != nil || math.Abs(u2-2.244) > 0.01 {
		t.Errorf("u2 %v %v", u2, err)
	}
}

func TestEstimacionesRs(t *testing.T) {
	base := Entrada{LatitudGrados: 4.4, AltitudM: 1500, DiaJuliano: 100,
		Tmax: 28, Tmin: 16, HRmax: 90, HRmin: 55, Viento2m: 1.5, HorasSol: -1}
	r, err := PenmanMonteith(base)
	if err != nil {
		t.Fatal(err)
	}
	if r.MetodoRs != "amplitud_termica" || r.ET0 <= 0 || r.ET0 > 8 {
		t.Errorf("amplitud: %+v", r)
	}
	base.HorasSol = 7
	r2, _ := PenmanMonteith(base)
	if r2.MetodoRs != "angstrom" {
		t.Errorf("angstrom: %s", r2.MetodoRs)
	}
	h, err := Hargreaves(4.4, 100, 28, 16)
	if err != nil || h <= 0 || h > 8 {
		t.Errorf("hargreaves %v %v", h, err)
	}
	if _, err := PenmanMonteith(Entrada{DiaJuliano: 400}); err == nil {
		t.Error("día juliano inválido debió fallar")
	}
}
