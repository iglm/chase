package calendario

import (
	"strings"
	"testing"
	"time"
)

func TestGenerarYParsear(t *testing.T) {
	ics := Generar([]Evento{
		{UID: "visita-1@chase", Titulo: "Visita finca; lote, norte",
			Descripcion: "Revisar roya\nLlevar lupa y una descripción suficientemente larga para forzar el plegado de línea del ICS generado",
			Lugar:       "Vereda El Venado",
			Inicio:      time.Date(2026, 12, 21, 14, 0, 0, 0, time.UTC),
			Fin:         time.Date(2026, 12, 21, 16, 0, 0, 0, time.UTC),
			RRULE:       "FREQ=WEEKLY;COUNT=4"},
		{UID: "cosecha@chase", Titulo: "Inicio cosecha", TodoElDia: true,
			Inicio: time.Date(2026, 12, 22, 0, 0, 0, 0, time.Local)},
	}, "Labores")
	for _, linea := range strings.Split(ics, "\r\n") {
		if len(linea) > 75 {
			t.Fatalf("línea ICS de %d octetos: %q", len(linea), linea)
		}
	}
	eventos, err := Parsear(ics)
	if err != nil || len(eventos) != 2 {
		t.Fatalf("eventos %d err=%v", len(eventos), err)
	}
	e := eventos[0]
	if e.Titulo != "Visita finca; lote, norte" || !strings.Contains(e.Descripcion, "roya\nLlevar") {
		t.Fatalf("evento %+v", e)
	}
	if e.Inicio.Hour() != 14 || e.RRULE != "FREQ=WEEKLY;COUNT=4" {
		t.Fatalf("inicio/rrule %+v", e)
	}
	if !eventos[1].TodoElDia || eventos[1].Inicio.Day() != 22 {
		t.Fatalf("todo el día %+v", eventos[1])
	}
}

func TestParsearExternoConDuracion(t *testing.T) {
	ics := "BEGIN:VCALENDAR\r\nVERSION:2.0\r\nBEGIN:VEVENT\r\nUID:x\r\n" +
		"DTSTART:20261221T090000Z\r\nDURATION:PT1H30M\r\nSUMMARY:Reunión\r\n" +
		"END:VEVENT\r\nEND:VCALENDAR\r\n"
	eventos, err := Parsear(ics)
	if err != nil || len(eventos) != 1 {
		t.Fatalf("%v %v", eventos, err)
	}
	if eventos[0].Fin.Sub(eventos[0].Inicio) != 90*time.Minute {
		t.Fatalf("duración %v", eventos[0].Fin.Sub(eventos[0].Inicio))
	}
}
