package fitosanitario

import "testing"

func TestDecisiones(t *testing.T) {
	actuar, _ := Evaluar(30, 100, 0.10) // IC ~0.22-0.40
	if actuar.Decision != Actuar {
		t.Fatal(actuar)
	}
	vigilar, _ := Evaluar(2, 100, 0.10) // IC ~0.005-0.07
	if vigilar.Decision != Vigilar {
		t.Fatal(vigilar)
	}
	duda, _ := Evaluar(11, 100, 0.10) // IC cruza 0.10
	if duda.Decision != Remuestrear || duda.Faltan < 20 {
		t.Fatal(duda)
	}
}
func TestWilsonExtremos(t *testing.T) {
	inf, sup, err := Wilson(0, 50, 1.96)
	if err != nil || inf != 0 || sup <= 0 || sup > 0.1 {
		t.Fatal(inf, sup, err)
	}
	inf, sup, _ = Wilson(50, 50, 1.96)
	if sup != 1 || inf < 0.9 {
		t.Fatal(inf, sup)
	}
}
func TestErrores(t *testing.T) {
	if _, err := Evaluar(5, 4, 0.1); err == nil {
		t.Fatal("k>n aceptado")
	}
	if _, err := Evaluar(1, 10, 1.5); err == nil {
		t.Fatal("umbral inválido aceptado")
	}
}
