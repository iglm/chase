package mercado

import (
	"math"
	"testing"
	"time"
)

func dato(v float64, f string) Dato {
	t, _ := time.Parse("2006-01-02", f)
	return Dato{Valor: v, Fecha: t, Fuente: "dado en prueba sintética"}
}

func TestIngresoNetoSintetico(t *testing.T) {
	// 100 kg, precio 10000, transporte 200, comisión 2% -> neto/kg 9600.
	o := Oferta{Comprador: "A", PrecioKgCOP: dato(10000, "2026-03-01"), TransporteKg: 200, ComisionPct: 2}
	r, err := IngresoNeto(100, o)
	if err != nil || r.NetoKgCOP != 9600 || r.IngresoNetoCOP != 960000 {
		t.Fatalf("%+v err=%v", r, err)
	}
	// Sin dato no se inventa precio.
	if _, err := IngresoNeto(100, Oferta{Comprador: "X"}); err == nil {
		t.Fatal("precio ausente debe fallar")
	}
	// Bolsa: (200+50) cent/lb = 2.5 USD/lb * 2.20462 * TRM 4000 = 22046.2
	p, err := PrecioBolsaCOPkg(dato(200, "2026-03-01"), 50, dato(4000, "2026-03-01"))
	if err != nil || math.Abs(p-22046.226) > 0.01 {
		t.Fatalf("bolsa COP/kg = %v err=%v", p, err)
	}
	// Equilibrio: costo 960000, 100kg, transporte 200, comisión 2% -> 10000.
	pe, err := PrecioEquilibrio(100, 960000, 200, 0, 2)
	if err != nil || math.Abs(pe-10000) > 1e-9 {
		t.Fatalf("equilibrio = %v", pe)
	}
	// Escenario dado -10%: precio 9000 -> neto/kg 9000*.98-200=8620.
	e, _ := Escenario(100, o, -10)
	if e.NetoKgCOP != 8620 {
		t.Fatalf("escenario: %+v", e)
	}
	// Comparar ordena por neto.
	otra := Oferta{Comprador: "B", PrecioKgCOP: dato(10100, "2026-03-01"), TransporteKg: 500}
	comp, _ := CompararOfertas(100, []Oferta{o, otra})
	if comp[0].Comprador != "A" { // A neto 9600 > B neto 9600? B:10100-500=9600 empate, orden estable no garantizado
		// empate exacto: cualquiera primero, pero ambos 960000
		if comp[0].IngresoNetoCOP != 960000 {
			t.Fatalf("comparación: %+v", comp)
		}
	}
}

func TestAlertasYDatoVencido(t *testing.T) {
	ahora, _ := time.Parse("2006-01-02", "2026-03-10")
	serie := []Dato{dato(9000, "2026-03-01"), dato(10500, "2026-03-02")}
	al := Alertas(serie, 10000, ahora, 3)
	// umbral alcanzado + dato vencido (8 días > 3)
	if len(al) != 2 {
		t.Fatalf("alertas: %+v", al)
	}
	if v, _ := VariacionPct(serie[0], serie[1]); math.Abs(v-16.6667) > 0.001 {
		t.Fatalf("variación = %v", v)
	}
	if !math.IsNaN(MediaMovil(serie, 3)) || MediaMovil(serie, 2) != 9750 {
		t.Fatal("media móvil sintética")
	}
	if al := Alertas(nil, 10000, ahora, 3); len(al) != 1 || al[0].Tipo != "dato_vencido" {
		t.Fatalf("sin datos: %+v", al)
	}
}
