package formato

import (
	"testing"
	"time"
)

func TestTelefonosCO(t *testing.T) {
	for _, entrada := range []string{"3001234567", "300 123 4567", "+57 3001234567", "573001234567", "+57 (300) 123-4567"} {
		tel, err := NormalizarTelefonoCO(entrada)
		if err != nil || tel.E164 != "+573001234567" || !tel.EsMovil {
			t.Fatalf("%q -> %+v %v", entrada, tel, err)
		}
	}
	fijo, err := NormalizarTelefonoCO("6017430000")
	if err != nil || fijo.EsMovil {
		t.Fatalf("fijo %+v %v", fijo, err)
	}
	if f, _ := FormatearTelefonoCO("3001234567"); f != "+57 300 123 4567" {
		t.Fatalf("formato %q", f)
	}
	if u, _ := EnlaceWhatsApp("3001234567", "Hola café"); u != "https://wa.me/573001234567?text=Hola%20caf%C3%A9" {
		t.Fatalf("wa %q", u)
	}
	for _, mala := range []string{"12345", "+1 5551234567", "2001234567", ""} {
		if _, err := NormalizarTelefonoCO(mala); err == nil {
			t.Fatalf("%q debe rechazarse", mala)
		}
	}
}

func TestPesosYNumeros(t *testing.T) {
	casos := map[float64]string{
		0: "$ 0", 1500: "$ 1.500", 1234567: "$ 1.234.567",
		1234.5: "$ 1.234,50", -25000: "-$ 25.000",
	}
	for valor, esperado := range casos {
		if got := Pesos(valor); got != esperado {
			t.Fatalf("Pesos(%v)=%q != %q", valor, got, esperado)
		}
	}
	if NumeroES(1234567.891, 2) != "1.234.567,89" {
		t.Fatalf("numero %q", NumeroES(1234567.891, 2))
	}
	for texto, esperado := range map[string]float64{
		"$ 1.234.567,89": 1234567.89, "1.234.567": 1234567, "1234.56": 1234.56,
		"1.500": 1500, "25000": 25000,
	} {
		v, err := ParsearPesos(texto)
		if err != nil || v != esperado {
			t.Fatalf("ParsearPesos(%q)=%v %v", texto, v, err)
		}
	}
	if PorcentajeES(0.125, 1) != "12,5 %" {
		t.Fatalf("porcentaje %q", PorcentajeES(0.125, 1))
	}
}

func TestFechas(t *testing.T) {
	// 2026-12-20 es domingo (verificado con date del sistema al producir).
	fecha := time.Date(2026, 12, 20, 14, 30, 0, 0, time.Local)
	if FechaLarga(fecha) != "domingo, 20 de diciembre de 2026" {
		t.Fatalf("larga %q", FechaLarga(fecha))
	}
	if FechaCorta(fecha) != "20/12/2026" || Hora12(fecha) != "2:30 p. m." {
		t.Fatalf("corta %q hora %q", FechaCorta(fecha), Hora12(fecha))
	}
	leida, err := ParsearFechaCO("20/12/2026")
	if err != nil || leida.Day() != 20 || leida.Month() != 12 {
		t.Fatalf("parsear %v %v", leida, err)
	}
	if _, err := ParsearFechaCO("32/13/2026"); err == nil {
		t.Fatal("fecha imposible debe fallar")
	}
}
