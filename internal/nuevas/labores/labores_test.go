package labores

import (
	"testing"
	"time"
)

func dia(d int, lluvia, prob, viento float64) Dia {
	return Dia{Fecha: time.Date(2026, 12, d, 12, 0, 0, 0, time.UTC), LluviaMm: lluvia, ProbLluvia: prob, VientoKmh: viento, TempMaxC: 26}
}
func TestAspersionMejorDiaSeco(t *testing.T) {
	plan, err := Planificar(Aspersion, []Dia{dia(21, 8, 0.9, 5), dia(22, 0, 0.1, 6), dia(23, 0, 0.1, 25)}, false)
	if err != nil {
		t.Fatal(err)
	}
	if plan[0].Fecha.Day() != 22 || !plan[0].Apto || plan[2].Apto {
		t.Fatalf("%+v", plan)
	}
}
func TestFertilizacionLluviaSuave(t *testing.T) {
	suave, _ := Evaluar(Fertilizacion, dia(21, 8, 0.8, 5), false)
	seco, _ := Evaluar(Fertilizacion, dia(22, 0, 0.05, 5), false)
	aguacero, _ := Evaluar(Fertilizacion, dia(23, 40, 1, 5), false)
	if !(suave.Puntaje > seco.Puntaje && seco.Puntaje > aguacero.Puntaje) {
		t.Fatal(suave, seco, aguacero)
	}
}
func TestLunaNuevaYLlena(t *testing.T) {
	nueva := FaseLuna(time.Date(2000, 1, 6, 18, 14, 0, 0, time.UTC))
	if nueva.Nombre != "nueva" || nueva.Iluminacion > 0.01 {
		t.Fatal(nueva)
	}
	llena := FaseLuna(time.Date(2000, 1, 21, 12, 0, 0, 0, time.UTC))
	if llena.Iluminacion < 0.95 {
		t.Fatal(llena)
	}
}
func TestErrores(t *testing.T) {
	if _, err := Evaluar("riego", dia(21, 0, 0, 0), false); err == nil {
		t.Fatal("labor desconocida aceptada")
	}
	if _, err := Evaluar(Poda, dia(21, 0, 2, 0), false); err == nil {
		t.Fatal("probabilidad >1 aceptada")
	}
}
