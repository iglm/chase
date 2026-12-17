package eco

import "testing"

func TestElegirEco(t *testing.T) {
	rutas := []Ruta{
		{"herramienta-local", 0, 0.1, 0.95},
		{"modelo-pequeno", 0.001, 2, 0.9},
		{"modelo-grande", 0.05, 20, 0.99},
		{"barato-malo", 0, 0.01, 0.4},
	}
	r, ok := ElegirEco(rutas, 0.85)
	if !ok || r.Nombre != "herramienta-local" {
		t.Fatalf("eco eligió %+v", r)
	}
	if _, ok := ElegirEco(rutas, 1.1); ok {
		t.Fatal("calidad imposible no debe elegir nada")
	}
}

func TestHuella(t *testing.T) {
	h := Estimar(500, 0.02, 200) // 0.5 kWh * 200 g/kWh = 100 g
	if h.CO2g != 100 {
		t.Fatalf("CO2=%v", h.CO2g)
	}
	if Estimar(500, 0, 0).CO2g != 0 {
		t.Fatal("sin factor declarado no se inventa CO2")
	}
	total := Sumar([]Huella{h, h})
	if total.EnergiaWh != 1000 || total.CO2g != 200 {
		t.Fatalf("total=%+v", total)
	}
	if Recomendacion(Huella{EnergiaWh: 500}) == Recomendacion(Huella{}) {
		t.Fatal("recomendación debe cambiar con la huella")
	}
}
