package almacigo

import (
	"math"
	"testing"
	"time"
)

func TestPlan(t *testing.T) {
	// 5000 plantas, 10% reserva, bolsa 1.5 L, mezcla 3:1:1, germ. 85%.
	p, err := Planificar(5000, 10, 1.5, 0.6, 0.2, 0.2, 0.85, 4000)
	if err != nil {
		t.Fatal(err)
	}
	if p.Bolsas != 5500 || math.Abs(p.SustratoTotalM3-8.25) > 1e-9 || math.Abs(p.TierraM3-4.95) > 1e-9 {
		t.Fatal(p)
	}
	if p.Semillas != 6471 { // ceil(5500/0.85)
		t.Fatal(p.Semillas)
	}
}
func TestFechasYSeleccion(t *testing.T) {
	siembra := time.Date(2027, 1, 15, 0, 0, 0, 0, time.UTC)
	desde, hasta, err := VentanaTrasplante(siembra, 210, 240)
	if err != nil || desde.Month() != time.August || hasta.Before(desde) {
		t.Fatal(desde, hasta, err)
	}
	s, _ := SiembraPara(desde, 210)
	if !s.Equal(siembra) {
		t.Fatal(s)
	}
	u, _ := BolsasUtiles(1000, 0.85, 0.9)
	if u != 765 {
		t.Fatal(u)
	}
}
func TestMezclaInvalida(t *testing.T) {
	if _, err := Planificar(100, 0, 1, 0.5, 0.2, 0.2, 0.9, 4000); err == nil {
		t.Fatal("mezcla que no suma 1 aceptada")
	}
}
