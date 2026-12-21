package insumos

import "testing"

func TestFleteInvierteLaOferta(t *testing.T) {
	// Armenia más barata en vitrina, más cara puesta en finca por flete.
	orden, ahorro, err := Comparar([]Oferta{
		{"urea", "Armenia", 50, 170000, 600000, 10, 46, 200},
		{"urea", "Sevilla", 50, 185000, 50000, 10, 46, 200},
	})
	if err != nil {
		t.Fatal(err)
	}
	if orden[0].Proveedor != "Sevilla" || ahorro <= 0 {
		t.Fatal(orden, ahorro)
	}
	// Sevilla: (185000+5000)/50=3800/kg; /0.46 por kg N; 200 kg/ha = 760.000
	if orden[0].CostoPorKg != 3800 || orden[0].CostoPorHa != 760000 {
		t.Fatal(orden[0])
	}
}
func TestBultos(t *testing.T) {
	b, sobra, err := BultosParaArea(200, 3.2, 50) // 640 kg -> 13 bultos, sobran 10
	if err != nil || b != 13 || sobra != 10 {
		t.Fatal(b, sobra, err)
	}
}
func TestErrores(t *testing.T) {
	if _, err := Evaluar(Oferta{PresentacionKg: 0, CantidadBultos: 1}); err == nil {
		t.Fatal("presentación 0 aceptada")
	}
}
