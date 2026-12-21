package gobernados

import (
	"testing"
	"time"
)

func TestGobiernoCorreo(t *testing.T) {
	ahora := time.Date(2026, 3, 1, 9, 0, 0, 0, time.UTC)
	aud := &Auditoria{}
	buzon := &Buzon{Auditoria: aud}
	agente := Politica{Actor: "chase", Permisos: map[Permiso]bool{LeerCorreo: true, BorradorCorreo: true}}
	dueno := Politica{Actor: "lucas", Permisos: map[Permiso]bool{EnviarCorreo: true}}

	d, err := buzon.CrearBorrador(agente, "b1", []string{"x@ejemplo.co"}, "Asunto", "Cuerpo", ahora)
	if err != nil {
		t.Fatal(err)
	}
	// Sin permiso de envío: el agente no envía.
	if err := buzon.Enviar(agente, d, ahora); err == nil {
		t.Fatal("agente sin permiso enviar no debe enviar")
	}
	// Con permiso pero sin aprobación: tampoco.
	if err := buzon.Enviar(dueno, d, ahora); err == nil {
		t.Fatal("sin aprobación no se envía")
	}
	// El creador no se autoaprueba.
	if err := buzon.Aprobar(d, "chase", ahora); err == nil {
		t.Fatal("autoaprobación debe fallar")
	}
	if err := buzon.Aprobar(d, "lucas", ahora); err != nil {
		t.Fatal(err)
	}
	if err := buzon.Enviar(dueno, d, ahora); err != nil || !d.Enviado {
		t.Fatalf("envío aprobado: %v", err)
	}
	if err := buzon.Enviar(dueno, d, ahora); err == nil {
		t.Fatal("reenvío debe fallar")
	}
	if len(aud.Registros) < 5 {
		t.Fatalf("auditoría incompleta: %d registros", len(aud.Registros))
	}
}

func TestTriajeCalendarioContactos(t *testing.T) {
	correos := []Correo{
		{ID: "1", De: "clinica@ejemplo.co", Asunto: "Cita"},
		{ID: "2", De: "promo@ejemplo.co", Asunto: "Oferta"},
	}
	out := Triaje(correos, []ReglaTriaje{{Contiene: "clinica", Etiqueta: "salud"}, {Contiene: "oferta", Etiqueta: "publicidad"}})
	if len(out[0].Etiquetas) != 1 || out[0].Etiquetas[0] != "salud" || out[1].Etiquetas[0] != "publicidad" {
		t.Fatalf("triaje: %+v", out)
	}
	base := time.Date(2026, 3, 1, 8, 0, 0, 0, time.UTC)
	eventos := []Evento{
		{ID: "e1", Titulo: "Visita", Inicio: base, Fin: base.Add(time.Hour)},
		{ID: "e2", Titulo: "Solapado", Inicio: base.Add(30 * time.Minute), Fin: base.Add(2 * time.Hour)},
		{ID: "e3", Titulo: "Lejos", Inicio: base.Add(48 * time.Hour), Fin: base.Add(49 * time.Hour)},
	}
	if v := Vencimientos(eventos, base.Add(-time.Hour), 24*time.Hour); len(v) != 2 {
		t.Fatalf("vencimientos 24h: %d", len(v))
	}
	if c := Conflictos(eventos); len(c) != 1 || c[0] != [2]string{"e1", "e2"} {
		t.Fatalf("conflictos: %v", c)
	}
	contactos := []Contacto{{Nombre: "Ana", Vereda: "Cumbarco"}, {Nombre: "Beto", Vereda: "Palmichal"}}
	sinPermiso := Politica{Actor: "x", Permisos: map[Permiso]bool{}}
	if _, err := BuscarContactos(sinPermiso, contactos, "ana"); err == nil {
		t.Fatal("contactos sin permiso debe fallar")
	}
	conPermiso := Politica{Actor: "x", Permisos: map[Permiso]bool{LeerContactos: true}}
	if r, _ := BuscarContactos(conPermiso, contactos, "cumbarco"); len(r) != 1 || r[0].Nombre != "Ana" {
		t.Fatalf("buscar: %+v", r)
	}
}
