package cosechapi

import (
	"strings"
	"sync"
	"testing"
)

func TestSeleccionMasMenos(t *testing.T) {
	s, cambios := ParseSeleccion(Seleccion{}, "-buscar_web -crear_excel basura +buscar_web")
	if s.Permitida("buscar_web") != true || s.Permitida("crear_excel") != false {
		t.Fatalf("selección mal aplicada: %+v cambios=%v", s, cambios)
	}
	if got := s.NombresApagadas(); len(got) != 1 || got[0] != "crear_excel" {
		t.Fatalf("apagadas=%v", got)
	}
}

func TestConfianzaProyectoCuarentena(t *testing.T) {
	d := ConfianzaProyecto(false, RecursoProyecto{Tipo: "skill", Nombre: "ajena"})
	if d.Cargar || !strings.Contains(d.Motivo, "cuarentena") {
		t.Fatalf("debió quedar en cuarentena: %+v", d)
	}
	if !ConfianzaProyecto(true, RecursoProyecto{Tipo: "skill", Nombre: "propia"}).Cargar {
		t.Fatal("proyecto confiable debe cargar")
	}
}

func TestColaCorreccionConcurrente(t *testing.T) {
	var c ColaCorreccion
	var wg sync.WaitGroup
	for i := 0; i < 16; i++ {
		wg.Add(1)
		go func() { defer wg.Done(); c.Agregar("corrige esto") }()
	}
	wg.Wait()
	if got := c.Drenar(); len(got) != 16 {
		t.Fatalf("correcciones=%d", len(got))
	}
	if got := c.Drenar(); len(got) != 0 {
		t.Fatalf("segundo drenado debió vaciar: %v", got)
	}
}

func TestCompactacionYRama(t *testing.T) {
	out := CompactacionEstructurada("cerrar M-450", []string{"hecho"}, nil, []string{"publicar"}, 8)
	for _, want := range []string{"Objetivo: cerrar M-450", "Hechos:", "Decisiones:", "Pendientes:"} {
		if !strings.Contains(out, want) {
			t.Fatalf("falta %q en %s", want, out)
		}
	}
	if _, ok := NuevaRama("", 1, "x"); ok {
		t.Fatal("rama sin padre debió rechazarse")
	}
	if r, ok := NuevaRama("sesion-1", 3, "alternativa"); !ok || r.DesdeTurno != 3 {
		t.Fatalf("rama válida rechazada: %+v", r)
	}
}
