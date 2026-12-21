package almacen

import (
	"testing"
	"time"
)

func fecha(mes, dia int) time.Time {
	return time.Date(2027, time.Month(mes), dia, 0, 0, 0, 0, time.UTC)
}

func lotes() []Lote {
	return []Lote{
		{"fungicida", 10, "L", fecha(1, 5), fecha(9, 1)},
		{"fungicida", 6, "L", fecha(1, 20), fecha(3, 1)},
		{"urea", 20, "bulto", fecha(1, 10), time.Time{}},
	}
}
func TestFEFODespacho(t *testing.T) {
	restantes, retirado, err := Despachar(lotes(), "fungicida", 8)
	if err != nil {
		t.Fatal(err)
	}
	// Salen primero los 6 que vencen en marzo y 2 de los de septiembre.
	if len(retirado) != 2 || retirado[0].Cantidad != 6 || retirado[1].Cantidad != 2 {
		t.Fatal(retirado)
	}
	total := 0.0
	for _, l := range restantes {
		if l.Producto == "fungicida" {
			total += l.Cantidad
		}
	}
	if total != 8 {
		t.Fatal(restantes)
	}
	if _, _, err := Despachar(lotes(), "fungicida", 99); err == nil {
		t.Fatal("despachó sin stock")
	}
}
func TestAlertasYCobertura(t *testing.T) {
	hoy := fecha(2, 15)
	a := Alertas(lotes(), hoy, 30, map[string]float64{"urea": 25})
	tipos := map[string]bool{}
	for _, x := range a {
		tipos[x.Tipo] = true
	}
	if !tipos["por-vencer"] || !tipos["stock-bajo"] {
		t.Fatal(a)
	}
	d, _ := DiasCobertura(lotes(), "urea", 2)
	if d != 10 {
		t.Fatal(d)
	}
}
