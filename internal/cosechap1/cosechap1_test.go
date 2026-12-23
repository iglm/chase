package cosechap1

import "testing"

func TestP1(t *testing.T) {
	apps := CatalogoSeguro([]App{{"a", "", "MIT"}, {"b", "", "AGPL-3.0"}})
	if len(apps) != 1 || apps[0].Nombre != "a" {
		t.Fatal("catálogo")
	}
	if len(Vecinos([]Relacion{{"Lucas", "vive", "Sevilla", "2026"}}, "Sevilla")) != 1 {
		t.Fatal("grafo")
	}
	if ValidarSkill("x", "y", "GPL-3.0") == nil {
		t.Fatal("skill")
	}
	if !DecisionSiNo(0.9, 0.5) || Elegir(map[string]float64{"a": 1, "b": 2}) != "b" {
		t.Fatal("decisión")
	}
	if ModeloLocal(12) == ModeloLocal(2) {
		t.Fatal("modelo")
	}
	b := Briefing(map[string]func() string{"a": func() string { return "1" }, "b": func() string { return "2" }})
	if len(b) != 2 {
		t.Fatal("briefing")
	}
}
