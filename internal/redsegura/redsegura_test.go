package redsegura

import (
	"strings"
	"testing"
	"time"
)

var ahora = time.Date(2026, 12, 25, 11, 9, 0, 0, time.UTC)

func rep(n int) *int { return &n }

func fuente(nombre string, propia bool, r *int, vel float64) Fuente {
	return Fuente{Nombre: nombre, Propia: propia, Reputacion: r, VelocidadMbps: vel,
		Procedencia: "medicion casa", Fecha: ahora.Add(-24 * time.Hour),
		Observaciones: Observaciones{Exitos: 5, Fallos: 1, Ultima: ahora.Add(-time.Hour)}}
}

func TestFailClosedSinVerificar(t *testing.T) {
	d := Evaluar([]Fuente{fuente("tercero-rapido", false, nil, 900)}, UsoPublico, ahora)
	if d.Permitido || !strings.Contains(d.Motivo, "fallar cerrado") {
		t.Fatalf("debia fallar cerrado: %+v", d)
	}
	if len(d.Declaraciones) == 0 || !strings.Contains(d.Declaraciones[0], "no verificada") {
		t.Fatalf("debia declarar no verificado: %+v", d)
	}
}

func TestSensibleNuncaTercero(t *testing.T) {
	d := Evaluar([]Fuente{fuente("tercero", false, rep(99), 900)}, UsoSensible, ahora)
	if d.Permitido {
		t.Fatalf("sensible por tercero permitido: %+v", d)
	}
	d = Evaluar([]Fuente{fuente("servidor-propio", true, rep(80), 50)}, UsoSensible, ahora)
	if !d.Permitido || d.Elegida != "servidor-propio" {
		t.Fatalf("propia debia pasar: %+v", d)
	}
}

func TestConfianzaSobreVelocidad(t *testing.T) {
	d := Evaluar([]Fuente{
		fuente("rapida-dudosa", true, rep(60), 900),
		fuente("lenta-confiable", true, rep(95), 40),
	}, UsoPublico, ahora)
	if d.Elegida != "lenta-confiable" {
		t.Fatalf("velocidad gano a confianza: %+v", d)
	}
}

func TestPatrullaYCuota(t *testing.T) {
	f := fuente("sin-patrulla", true, rep(90), 100)
	f.Observaciones = Observaciones{Exitos: 1, Ultima: ahora}
	if Evaluar([]Fuente{f}, UsoPublico, ahora).Permitido {
		t.Fatal("sin patrulla no se promueve")
	}
	g := fuente("cuota-caducada", true, rep(90), 100)
	g.Cuota = Cuota{Limite: 30, Usado: 1, Unidad: "GiB", Vence: ahora.Add(-time.Hour), Declarada: true}
	if Evaluar([]Fuente{g}, UsoPublico, ahora).Permitido {
		t.Fatal("cuota caducada debia bloquear")
	}
	if rest, caduco := (Cuota{Limite: 30, Usado: 45}).Restante(ahora); rest != 0 || caduco {
		t.Fatalf("restante honesto: %v %v", rest, caduco)
	}
}

func TestMedicionVencidaNoVerificada(t *testing.T) {
	f := fuente("vieja", true, rep(99), 100)
	f.Fecha = ahora.Add(-60 * 24 * time.Hour)
	if Evaluar([]Fuente{f}, UsoPublico, ahora).Permitido {
		t.Fatal("medicion vencida debia declarar no verificado")
	}
}

func TestPuertaSieteCandidatos(t *testing.T) {
	cs := SieteCandidatos()
	if len(cs) != 7 {
		t.Fatalf("quiero 7, hay %d", len(cs))
	}
	esperado := map[string]string{
		"muse-active-learning": "concepto", "Lieflat Less AI Tone": "idea",
		"muse-xkit": "concepto", "find-skills": "concepto",
		"muse-video-prompt-skill": "concepto", "Agent Reach": "concepto",
		"Remotion": "idea",
	}
	for _, c := range cs {
		v := PuertaAuditoria(c)
		if v.Estado != esperado[c.Nombre] {
			t.Errorf("%s: %s, quiero %s", c.Nombre, v.Estado, esperado[c.Nombre])
		}
		if !v.RequiereConfirmacionDueno {
			t.Errorf("%s sin confirmacion del dueno", c.Nombre)
		}
	}
	if PuertaAuditoria(Candidato{Nombre: "x"}).Estado != "bloqueado" {
		t.Fatal("sin licencia debe bloquear")
	}
	p := Plantilla("")
	for _, s := range []string{"falla cerrado", "Remotion", "Sin proxy residencial"} {
		if !strings.Contains(p, s) {
			t.Errorf("plantilla sin %q", s)
		}
	}
}
