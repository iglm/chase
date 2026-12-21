package gemelo

import (
	"math"
	"testing"
	"time"
)

func fecha(s string) time.Time { t, _ := time.Parse("2006-01-02", s); return t }

func TestResumenSintetico(t *testing.T) {
	f := &Finca{Nombre: "Sintética"}
	if err := f.AgregarLote(Lote{ID: "L1", Nombre: "Lote uno", Cultivo: "café", AreaHa: 2}); err != nil {
		t.Fatal(err)
	}
	evs := []Evento{
		{ID: "e1", LoteID: "L1", Tipo: Labor, Fecha: fecha("2026-01-10"), Detalle: "fertilización"},
		{ID: "e2", LoteID: "L1", Tipo: Clima, Fecha: fecha("2026-01-11"), LluviaMm: 12, TempC: 20, TieneTemp: true},
		{ID: "e3", LoteID: "L1", Tipo: Clima, Fecha: fecha("2026-01-12"), LluviaMm: 8, TempC: 22, TieneTemp: true},
		{ID: "e4", LoteID: "L1", Tipo: Cosecha, Fecha: fecha("2026-02-01"), CantidadKg: 1000},
		{ID: "e5", LoteID: "L1", Tipo: Costo, Fecha: fecha("2026-01-15"), MontoCOP: 400000},
		{ID: "e6", LoteID: "L1", Tipo: Ingreso, Fecha: fecha("2026-02-05"), MontoCOP: 1500000},
	}
	for _, e := range evs {
		if err := f.AgregarEvento(e); err != nil {
			t.Fatal(err)
		}
	}
	r, err := f.ResumenLote("L1", time.Time{}, time.Time{})
	if err != nil {
		t.Fatal(err)
	}
	// Paridad a mano: 1000kg/2ha=500; lluvia 20; temp media 21; margen 1.1M;
	// costo/kg 400; costo/ha 200000.
	if r.RendimientoKgHa != 500 || r.LluviaMm != 20 || r.DiasConLluvia != 2 ||
		r.TempMediaC != 21 || r.MargenCOP != 1100000 || r.CostoPorKgCOP != 400 || r.CostoPorHaCOP != 200000 {
		t.Fatalf("resumen inesperado: %+v", r)
	}
	if d := f.DiasSinLabor("L1", fecha("2026-01-20")); d != 10 {
		t.Fatalf("días sin labor = %d, esperado 10", d)
	}
	// Sin cosecha en enero: costo/kg NaN, no cero.
	rEnero, _ := f.ResumenLote("L1", fecha("2026-01-01"), fecha("2026-01-31"))
	if !math.IsNaN(rEnero.CostoPorKgCOP) {
		t.Fatalf("costo/kg sin cosecha debe ser NaN, dado %v", rEnero.CostoPorKgCOP)
	}
	// Validaciones.
	if err := f.AgregarEvento(Evento{ID: "e1", LoteID: "L1", Tipo: Nota, Fecha: fecha("2026-01-01")}); err == nil {
		t.Fatal("duplicado debe fallar")
	}
	if err := f.AgregarEvento(Evento{ID: "x", LoteID: "no", Tipo: Nota, Fecha: fecha("2026-01-01")}); err == nil {
		t.Fatal("lote inexistente debe fallar")
	}
	// Ida y vuelta JSON revalidada.
	b, _ := f.MarshalJSON()
	g, err := DesdeJSON(b)
	if err != nil || len(g.Eventos) != 6 {
		t.Fatalf("JSON: %v eventos=%d", err, len(g.Eventos))
	}
	if s := f.SerieMensual("L1", Cosecha); s["2026-02"] != 1000 {
		t.Fatalf("serie mensual: %v", s)
	}
}
