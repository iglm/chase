package barras

import (
	"strings"
	"testing"
)

func TestEAN(t *testing.T) {
	c, err := EAN13("590123412345")
	if err != nil {
		t.Fatal(err)
	}
	if c.Texto != "5901234123457" || len(c.Modulos) != 95 {
		t.Fatalf("EAN13 %s módulos %d", c.Texto, len(c.Modulos))
	}
	if !strings.HasPrefix(c.Patron(), "101") || !strings.HasSuffix(c.Patron(), "101") {
		t.Fatal("guardas EAN incorrectas")
	}
	if _, err := EAN13("5901234123458"); err == nil {
		t.Fatal("control EAN13 erróneo debe fallar")
	}
	c8, err := EAN8("9638507")
	if err != nil || c8.Texto != "96385074" || len(c8.Modulos) != 67 {
		t.Fatalf("EAN8 %+v err=%v", c8, err)
	}
}

func TestCode128(t *testing.T) {
	// Todos los patrones suman 11 módulos (stop 13).
	for v, p := range patrones128 {
		suma := 0
		for _, c := range p {
			suma += int(c - '0')
		}
		esperado := 11
		if v == 106 {
			esperado = 13
		}
		if suma != esperado {
			t.Fatalf("patrón %d suma %d != %d", v, suma, esperado)
		}
	}
	c, err := Code128("CHASE123")
	if err != nil {
		t.Fatal(err)
	}
	// Start B (211214) expandido + 8 datos + control + stop: 10*11+13.
	if len(c.Modulos) != 123 {
		t.Fatalf("módulos %d != 123", len(c.Modulos))
	}
	if !strings.HasPrefix(c.Patron(), "11010010000") { // 211214
		t.Fatalf("inicio Code128B: %s", c.Patron()[:11])
	}
	// Conjunto C para dígitos pares: "123456" = startC+3 pares+control+stop.
	cc, err := Code128("123456")
	if err != nil || len(cc.Modulos) != 5*11+13 {
		t.Fatalf("Code128C módulos %d err=%v", len(cc.Modulos), err)
	}
	if _, err := Code128("café"); err == nil {
		t.Fatal("Code128 no ASCII debe fallar")
	}
	img := c.Imagen(2, 50, 10)
	if img.Bounds().Dx() != (123+20)*2 || img.Bounds().Dy() != 50 {
		t.Fatalf("imagen barras %v", img.Bounds())
	}
}
