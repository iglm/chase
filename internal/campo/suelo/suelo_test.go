package suelo

import (
	"math"
	"testing"
)

func TestTexturaUSDA(t *testing.T) {
	casos := []struct {
		arena, limo, arcilla float64
		want                 ClaseTextural
	}{
		{90, 5, 5, Arena},
		{80, 15, 5, ArenaFrancosa},
		{60, 30, 10, FrancoArenoso},
		{40, 40, 20, Franco},
		{20, 65, 15, FrancoLimoso},
		{10, 85, 5, Limo},
		{55, 15, 30, FrancoArcilloArenoso},
		{33, 33, 34, FrancoArcilloso},
		{10, 55, 35, FrancoArcilloLimoso},
		{50, 10, 40, ArcilloArenoso},
		{10, 45, 45, ArcilloLimoso},
		{30, 25, 45, Arcilloso},
		{40, 40, 20.4, Franco}, // suma con redondeo de laboratorio
	}
	for _, c := range casos {
		got, err := TexturaUSDA(c.arena, c.limo, c.arcilla)
		if err != nil || got != c.want {
			t.Errorf("(%v,%v,%v): %s %v, esperado %s", c.arena, c.limo, c.arcilla, got, err, c.want)
		}
	}
	if _, err := TexturaUSDA(10, 10, 10); err == nil {
		t.Error("suma 30 debió fallar")
	}
}

func TestFertilidad(t *testing.T) {
	a := AnalisisFertilidad{Ca: 4, Mg: 1.5, K: 0.4, Na: 0.1, Al: 1, H: 0.5}
	if math.Abs(a.CIC()-7.5) > 1e-12 {
		t.Errorf("CIC %v", a.CIC())
	}
	if math.Abs(a.CICEfectiva()-7) > 1e-12 {
		t.Errorf("CICE %v", a.CICEfectiva())
	}
	sat, err := a.Saturaciones()
	if err != nil {
		t.Fatal(err)
	}
	if math.Abs(sat.Bases-80) > 1e-9 {
		t.Errorf("sat bases %v", sat.Bases)
	}
	if math.Abs(sat.Ca-53.333) > 0.001 {
		t.Errorf("sat Ca %v", sat.Ca)
	}
	rel, err := a.Relaciones()
	if err != nil {
		t.Fatal(err)
	}
	if math.Abs(rel.CaMg-2.6667) > 0.001 {
		t.Errorf("Ca:Mg %v", rel.CaMg)
	}
	if math.Abs(rel.MgK-3.75) > 1e-12 {
		t.Errorf("Mg:K %v", rel.MgK)
	}
	if len(InterpretarRelaciones(rel)) != 2 {
		t.Error("interpretación")
	}
}

func TestOtros(t *testing.T) {
	if math.Abs(MateriaOrganicaDesdeCO(3)-5.172) > 1e-12 {
		t.Error("MO")
	}
	por, _ := Porosidad(1.325, 2.65)
	if math.Abs(por-50) > 1e-9 {
		t.Errorf("porosidad %v", por)
	}
	ad, _ := AguaDisponibleMm(0.32, 0.18, 60)
	if math.Abs(ad-84) > 1e-9 {
		t.Errorf("agua disponible %v", ad)
	}
	if ClasePH(5.0) != "muy ácido" || ClasePH(6.8) != "neutro" {
		t.Error("clase pH")
	}
}
