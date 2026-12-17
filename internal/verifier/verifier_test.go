package verifier

import (
	"testing"
	"time"
)

func frag(id, text string, v float64, unit string) Fragment {
	return Fragment{ID: id, Document: "lotes.pdf", Source: "10.5281/zenodo.123", Page: "p. 4",
		Text: text, SHA256: HashText(text), Value: v, Unit: unit}
}

func TestCasoBueno(t *testing.T) {
	frags := []Fragment{
		frag("f1", "total 4.200 kg", 4200, "kg"),
		frag("f2", "valor 38.220.000 pesos", 38220000, "pesos"),
		frag("f3", "lote C es el 50 %", 50, "%"),
	}
	claims := []Claim{
		{Topic: "kilos", Value: 4.2, Unit: "t", FragmentID: "f1"},        // equivalencia
		{Topic: "valor", Value: 38220000, Unit: "COP", FragmentID: "f2"}, // equivalencia
		{Topic: "parte", Value: 0.5, Unit: "fraccion", FragmentID: "f3"}, // equivalencia
	}
	res := Verify(claims, frags, Policy{RelTol: 0.001})
	if !res.OK || len(res.Retained) != 0 {
		t.Fatalf("caso bueno debe pasar: %+v", res)
	}
}

func TestFalsosRetenidos(t *testing.T) {
	frags := []Fragment{frag("f1", "total 4.200 kg", 4200, "kg")}
	cases := []Claim{
		{Topic: "inflado", Value: 5000, Unit: "kg", FragmentID: "f1"},
		{Topic: "sin-cita", Value: 4200, Unit: "kg", FragmentID: "nope"},
		{Topic: "porcentaje", Value: 150, Unit: "%", FragmentID: "f1"},
		{Topic: "negativo", Value: -5, Unit: "kg", FragmentID: "f1"},
	}
	for _, c := range cases {
		res := Verify([]Claim{c}, frags, Policy{RelTol: 0.001})
		if res.OK || len(res.Retained) != 1 {
			t.Fatalf("%s debe retenerse: %+v", c.Topic, res)
		}
	}
	// procedencia incompleta y hash falso
	bad := frag("f2", "texto", 1, "kg")
	bad.Page = ""
	if Verify([]Claim{{Topic: "x", Value: 1, Unit: "kg", FragmentID: "f2"}}, []Fragment{bad}, Policy{}).OK {
		t.Fatal("procedencia incompleta debe retenerse")
	}
	bad2 := frag("f3", "texto", 1, "kg")
	bad2.SHA256 = HashText("otro")
	if Verify([]Claim{{Topic: "x", Value: 1, Unit: "kg", FragmentID: "f3"}}, []Fragment{bad2}, Policy{}).OK {
		t.Fatal("hash falso debe retenerse")
	}
	// vencida
	old := frag("f4", "trm vieja", 4000, "COP")
	old.Expires = time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC)
	res := Verify([]Claim{{Topic: "trm", Value: 4000, Unit: "COP", FragmentID: "f4"}},
		[]Fragment{old}, Policy{Now: time.Date(2026, 12, 17, 0, 0, 0, 0, time.UTC)})
	if res.OK {
		t.Fatal("evidencia vencida debe retenerse")
	}
}
