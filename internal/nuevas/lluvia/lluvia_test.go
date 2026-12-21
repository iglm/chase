package lluvia

import (
	"testing"
	"time"
)

func serie() []Registro {
	base := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	mm := []float64{10, 0, 0, 5, 0, 0, 0, 0, 20, 0}
	var rs []Registro
	for i, v := range mm {
		rs = append(rs, Registro{base.AddDate(0, 0, i), v})
	}
	rs = append(rs, Registro{base, 2}) // duplicado: suma
	s, err := Serie(rs)
	if err != nil {
		panic(err)
	}
	return s
}
func TestAcumuladosYRacha(t *testing.T) {
	s := serie()
	hasta := time.Date(2026, 12, 10, 0, 0, 0, 0, time.UTC)
	if got := Acumulado(s, hasta, 10); got != 37 {
		t.Fatal(got)
	}
	if got := Acumulado(s, hasta, 3); got != 20 {
		t.Fatal(got)
	}
	if got := RachaSecaActual(s, hasta, 1); got != 1 {
		t.Fatal(got)
	}
	dias, max := DiasLluvia(s, hasta, 10, 1)
	if dias != 3 || max != 20 {
		t.Fatal(dias, max)
	}
}
func TestDeficitYClasificacion(t *testing.T) {
	d, _ := DeficitPct(40, 100)
	if d != -60 || ClasificarSequia(d, 5) != "sequia-severa" {
		t.Fatal(d)
	}
	if ClasificarSequia(-5, 3) != "normal" || ClasificarSequia(0, 25) != "sequia-moderada" {
		t.Fatal("clasificación")
	}
	z, _ := IndiceEstandarizado(40, 100, 30)
	if z != -2 {
		t.Fatal(z)
	}
}
