package trazabilidad

import (
	"testing"
	"time"
)

func fecha(s string) time.Time { t, _ := time.Parse("2006-01-02", s); return t }

func TestCadenaSintetica(t *testing.T) {
	c, err := Nueva("L1", "Finca Sintética")
	if err != nil {
		t.Fatal(err)
	}
	pasos := []Eslabon{
		{Etapa: Lote, Fecha: fecha("2026-01-01"), Detalle: "lote café"},
		{Etapa: Cosecha, Fecha: fecha("2026-02-01"), Kg: 500},
		{Etapa: Beneficio, Fecha: fecha("2026-02-10"), Kg: 100, HumedadPct: 11},
		{Etapa: Calidad, Fecha: fecha("2026-02-15"), Taza: 85},
		{Etapa: Venta, Fecha: fecha("2026-02-20"), Kg: 100, MontoCOP: 1000000},
	}
	for _, e := range pasos {
		if err := c.Agregar(e); err != nil {
			t.Fatal(err)
		}
	}
	if c.Verificar() != -1 {
		t.Fatal("cadena íntegra debe verificar -1")
	}
	if r, err := c.RendimientoBeneficio(); err != nil || r != 0.2 {
		t.Fatalf("rendimiento = %v err=%v (esperado 100/500=0.2)", r, err)
	}
	payload, err := c.PayloadQR()
	if err != nil {
		t.Fatal(err)
	}
	p, err := ParsearPayloadQR(payload)
	if err != nil || p.LoteID != "L1" || p.Etapa != "venta" || !p.CoincideCon(c) {
		t.Fatalf("payload %q -> %+v err=%v", payload, p, err)
	}
	// Alterar un eslabón rompe la verificación en su índice.
	c.Eslabones[2].Kg = 999
	if idx := c.Verificar(); idx != 2 {
		t.Fatalf("alteración detectada en %d, esperado 2", idx)
	}
	// Orden de etapas: no volver de venta a cosecha.
	c2, _ := Nueva("L2", "F")
	_ = c2.Agregar(Eslabon{Etapa: Venta, Fecha: fecha("2026-01-02")})
	if err := c2.Agregar(Eslabon{Etapa: Cosecha, Fecha: fecha("2026-01-03")}); err == nil {
		t.Fatal("volver de etapa debe fallar")
	}
	if _, err := ParsearPayloadQR("CHASE1|solo|tres"); err == nil {
		t.Fatal("payload corto debe fallar")
	}
}
