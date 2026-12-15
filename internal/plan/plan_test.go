package plan

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func store(t *testing.T) *Store {
	t.Helper()
	s := New(filepath.Join(t.TempDir(), "planes.json"))
	s.Now = func() time.Time { return time.Date(2026, 12, 15, 17, 0, 0, 0, time.UTC) }
	return s
}

func TestBuildCincoCamposYRutas(t *testing.T) {
	p := Build("calcula el promedio de la tabla de costos", time.Now())
	if p.Objetivo == "" || len(p.Pasos) == 0 || p.CriterioParada == "" || len(p.Verificacion) == 0 {
		t.Fatalf("plan sin 5 campos: %+v", p)
	}
	if p.PresupuestoTokens != 0 {
		t.Fatalf("cálculo local debe presupuestar 0, dio %d", p.PresupuestoTokens)
	}
	for _, s := range p.Pasos {
		if s.Ruta != RutaLocal {
			t.Fatalf("paso con presupuesto 0 no puede ser %s", s.Ruta)
		}
	}
	if p.Tamano != "S" && p.Tamano != "M" {
		t.Fatalf("tamaño inesperado %s", p.Tamano)
	}
}

func TestBuildVacioPreguntaPrimero(t *testing.T) {
	p := Build("", time.Now())
	if len(p.Pasos) == 0 || p.Pasos[0].Ruta != RutaPregunta {
		t.Fatalf("sin objetivo el primer paso debe preguntar: %+v", p.Pasos)
	}
	if next := p.Next(); next == nil || next.Num != 1 {
		t.Fatalf("siguiente debe ser la pregunta: %+v", next)
	}
}

func TestPersistenciaYEvidenciaObligatoria(t *testing.T) {
	s := store(t)
	p, err := s.Create("calcula el promedio de la tabla")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.MarkDone(1, "  "); !errors.Is(err, ErrInvalid) {
		t.Fatalf("hecho sin evidencia debe fallar cerrado: %v", err)
	}
	if _, err := s.MarkDone(1, "promedio 42,5 sobre 10 filas"); err != nil {
		t.Fatal(err)
	}
	// Releer de disco: el estado sobrevive entre sesiones.
	otro := New(s.Path)
	activo, err := otro.Active()
	if err != nil || activo.ID != p.ID || activo.Pasos[0].Estado != PasoHecho {
		t.Fatalf("estado no persistió: %+v %v", activo, err)
	}
	if fi, err := os.Stat(s.Path); err != nil || fi.Mode().Perm() != 0o600 {
		t.Fatalf("planes.json debe ser 0600: %v %v", fi, err)
	}
}

func TestExecuteLocalBatchParaEnModeloYAntiBucle(t *testing.T) {
	s := store(t)
	if _, err := s.Create("calcula la suma de la tabla"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.AddStep("convierte 2 cargas a kilos", RutaLocal); err != nil {
		t.Fatal(err)
	}
	// Runner que solo resuelve el paso agregado; el primero falla.
	run := func(st Step) (string, bool) {
		if strings.Contains(st.Accion, "convierte") {
			return "250 kg", true
		}
		return "", false
	}
	for i := 1; i <= MaxIntentosPaso; i++ {
		p, reporte, err := s.ExecuteLocalBatch(run)
		if err != nil {
			t.Fatal(err)
		}
		if i < MaxIntentosPaso && p.Pasos[0].Estado != PasoPendiente {
			t.Fatalf("intento %d: estado %s reporte %s", i, p.Pasos[0].Estado, reporte)
		}
		if i == MaxIntentosPaso && p.Pasos[0].Estado != PasoBloqueado {
			t.Fatalf("anti-bucle debe bloquear: %+v", p.Pasos[0])
		}
	}
	// Dependencia: el paso convertido nunca corrió tras el bloqueo.
	p, _ := s.Active()
	for _, st := range p.Pasos {
		if strings.Contains(st.Accion, "convierte") && st.Estado == PasoHecho {
			t.Fatal("paso dependiente corrió sin su dependencia hecha")
		}
	}
}

func TestExecuteLocalBatchCompletaConEvidencia(t *testing.T) {
	s := store(t)
	if _, err := s.Create("calcula la suma de la tabla"); err != nil {
		t.Fatal(err)
	}
	p, reporte, err := s.ExecuteLocalBatch(func(st Step) (string, bool) { return "hecho: " + st.Accion, true })
	if err != nil {
		t.Fatal(err)
	}
	if ok, faltan := p.DoneCheck(); !ok {
		t.Fatalf("done-check debe pasar: %v\n%s", faltan, reporte)
	}
	if p.Estado != "completado" || !strings.Contains(p.Summary(), "cierre verificado") {
		t.Fatalf("resumen de cierre mal: %s", p.Summary())
	}
}

func TestSinPlanActivo(t *testing.T) {
	s := store(t)
	if _, err := s.Active(); !errors.Is(err, ErrNotFound) {
		t.Fatalf("esperaba ErrNotFound: %v", err)
	}
}
