package premortem

import (
	"strings"
	"testing"
)

func TestNecesitaPremortem(t *testing.T) {
	si := []string{
		"publica el libro en Gumroad",
		"borra el servidor viejo",
		"planeemos el proyecto del kernel",
		"quiero lanzar una app de cursos",
		strings.Repeat("mision detallada ", 100),
	}
	for _, s := range si {
		if !NecesitaPremortem(s) {
			t.Errorf("debio activar: %q", s[:40])
		}
	}
	no := []string{"hola", "que hora es", "resume esto corto", "gracias"}
	for _, s := range no {
		if NecesitaPremortem(s) {
			t.Errorf("no debio activar: %q", s)
		}
	}
}

func TestPlantillaEInstruccion(t *testing.T) {
	p := Plantilla("vender el curso")
	for _, want := range []string{"vender el curso", "6 meses", "criterios de parada", "Veredicto"} {
		if !strings.Contains(p, want) {
			t.Errorf("plantilla sin %q", want)
		}
	}
	if !strings.Contains(InstruccionAutomatica(), "Pre-mortem automatico") {
		t.Error("instruccion automatica vacia")
	}
}
