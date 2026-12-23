package seguridad

import (
	"testing"
	"time"
)

func planEjemplo() Plan {
	return Plan{
		Objetivo:           "organizar documentos",
		AlcanceRutas:       []string{"/home/usuario/documentos"},
		AccionesPermitidas: []string{"leer", "mover"},
		AprobadoPor:        "operador",
		Vence:              time.Now().Add(time.Hour),
	}
}

func TestPlanApruebaDentroDeAlcance(t *testing.T) {
	if err := planEjemplo().Validar("leer", "/home/usuario/documentos/a.txt", time.Now()); err != nil {
		t.Fatal(err)
	}
}

func TestPlanRechazaFueraDeAlcanceYEscape(t *testing.T) {
	p := planEjemplo()
	if err := p.Validar("leer", "/etc/passwd", time.Now()); err == nil {
		t.Fatal("debió rechazar ruta fuera de alcance")
	}
	if err := p.Validar("leer", "/home/usuario/documentos/../../etc/passwd", time.Now()); err == nil {
		t.Fatal("debió rechazar escape con ../")
	}
	if err := p.Validar("borrar", "/home/usuario/documentos/a.txt", time.Now()); err == nil {
		t.Fatal("debió rechazar acción no aprobada")
	}
}

func TestPlanVencidoYSinAprobacion(t *testing.T) {
	p := planEjemplo()
	if err := p.Validar("leer", "", time.Now().Add(2*time.Hour)); err == nil {
		t.Fatal("debió rechazar plan vencido")
	}
	p.AprobadoPor = ""
	if err := p.Validar("leer", "", time.Now()); err == nil {
		t.Fatal("debió rechazar plan sin aprobación")
	}
}

func TestAuditoriaCadenaCadenaIntegraYDetectaAlteracion(t *testing.T) {
	var a AuditoriaCadena
	ahora := time.Now()
	a.Anotar("leer", "a.txt", ahora)
	a.Anotar("mover", "a.txt -> b.txt", ahora.Add(time.Second))
	if err := a.Verificar(); err != nil {
		t.Fatal(err)
	}
	a.Entradas[0].Detalle = "alterado"
	if err := a.Verificar(); err == nil {
		t.Fatal("debió detectar la alteración")
	}
}
