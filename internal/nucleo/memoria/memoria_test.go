package memoria

import (
	"testing"
	"time"
)

func TestProcedenciaVigenciaYReemplazo(t *testing.T) {
	m := Nueva()
	ahora := time.Date(2026, 12, 20, 0, 0, 0, 0, time.UTC)
	m.Reloj = func() time.Time { return ahora }
	m.Recordar(Hecho{Usuario: "ana", Clave: "precio", Valor: "10", Procedencia: "Ana en chat"})
	h2, _ := m.Recordar(Hecho{Usuario: "ana", Clave: "precio", Valor: "12", Procedencia: "Ana corrigió"})
	v, ok := m.Vigente("ana", "precio")
	if !ok || v.Valor != "12" || v.ReemplazaA == "" || h2.ID != v.ID {
		t.Fatalf("vigente: %+v", v)
	}
	if hist := m.Historial("ana", "precio"); len(hist) != 2 {
		t.Fatalf("historial auditable: %d", len(hist))
	}
	// Aislamiento y vencimiento
	m.Recordar(Hecho{Usuario: "luis", Clave: "precio", Valor: "99", Procedencia: "Luis"})
	if v, _ := m.Vigente("ana", "precio"); v.Valor != "12" {
		t.Fatal("mezcla entre usuarios")
	}
	m.Recordar(Hecho{Usuario: "ana", Clave: "cita", Valor: "lunes", Procedencia: "correo",
		VigenteHasta: ahora.Add(-time.Hour)})
	if _, ok := m.Vigente("ana", "cita"); ok {
		t.Fatal("vencido no debe estar vigente")
	}
	if len(m.Vencidos("ana")) != 1 {
		t.Fatal("vencidos")
	}
	if _, err := m.Recordar(Hecho{Usuario: "ana", Clave: "x", Valor: "y"}); err == nil {
		t.Fatal("sin procedencia debe fallar")
	}
}
