package visitas

import (
	"math"
	"testing"
	"time"
)

func fecha(s string) time.Time { t, _ := time.Parse("2006-01-02", s); return t }

func TestAgendaSintetica(t *testing.T) {
	a := &Agenda{}
	vs := []Visita{
		{ID: "v1", Caficultor: "Ana", Vereda: "Cumbarco", Fecha: fecha("2026-03-02"), Estado: Realizada,
			Acuerdos: []Acuerdo{{Descripcion: "encalar", Responsable: "caficultor", Vence: fecha("2026-03-10")},
				{Descripcion: "muestra suelo", Responsable: "extensionista", Vence: fecha("2026-03-05"), Cumplido: true}}},
		{ID: "v2", Caficultor: "Beto", Vereda: "Palmichal", Fecha: fecha("2026-03-03"), Estado: Realizada,
			Acuerdos: []Acuerdo{{Descripcion: "poda", Responsable: "caficultor", Vence: fecha("2026-03-08")}}},
		{ID: "v3", Caficultor: "Cora", Vereda: "Cumbarco", Fecha: fecha("2026-03-20")},
	}
	for _, v := range vs {
		if err := a.Agregar(v); err != nil {
			t.Fatal(err)
		}
	}
	ahora := fecha("2026-03-15")
	venc := a.Vencidos(ahora)
	if len(venc) != 2 || venc[0].Caficultor != "Beto" || venc[0].DiasVencido != 7 || venc[1].DiasVencido != 5 {
		t.Fatalf("vencidos: %+v", venc)
	}
	if pv := a.VencidosPorVereda(ahora); pv["Cumbarco"] != 1 || pv["Palmichal"] != 1 {
		t.Fatalf("por vereda: %v", pv)
	}
	if dia := a.DelDia(fecha("2026-03-20")); len(dia) != 1 || dia[0].ID != "v3" {
		t.Fatalf("del día: %+v", dia)
	}
	// Cora nunca visitada (solo programada) + nadie más desde 2026-03-01.
	if sv := a.SinVisitarDesde(fecha("2026-03-01")); len(sv) != 1 || sv[0] != "Cora" {
		t.Fatalf("sin visitar: %v", sv)
	}
}

func TestRutaSintetica(t *testing.T) {
	// 1 grado de latitud ≈ 111.195 km con R=6371.0088.
	if d := DistanciaKm(0, 0, 1, 0); math.Abs(d-111.195) > 0.01 {
		t.Fatalf("distancia 1° lat = %v", d)
	}
	vs := []Visita{
		{ID: "lejos", TieneCoords: true, Latitud: 0, Longitud: 2},
		{ID: "cerca", TieneCoords: true, Latitud: 0, Longitud: 1},
		{ID: "sin", TieneCoords: false},
	}
	orden, km, sin := OrdenRuta(0, 0, vs)
	if orden[0].ID != "cerca" || orden[1].ID != "lejos" || orden[2].ID != "sin" || sin != 1 {
		t.Fatalf("orden: %+v sin=%d", orden, sin)
	}
	if math.Abs(km-222.39) > 0.05 { // 2 grados de longitud en el ecuador
		t.Fatalf("km ruta = %v", km)
	}
}
