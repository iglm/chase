package goal

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func newTestStore(t *testing.T) *Store {
	t.Helper()
	now := time.Date(2026, 12, 15, 10, 0, 0, 0, time.UTC)
	s := New(filepath.Join(t.TempDir(), "meta.json"))
	s.Now = func() time.Time {
		now = now.Add(time.Minute)
		return now
	}
	return s
}

func TestSetCreaConPlanYPasos(t *testing.T) {
	s := newTestStore(t)
	if _, ok, err := s.Current(); err != nil || ok {
		t.Fatalf("Current sin meta = ok %v, err %v", ok, err)
	}
	g, err := s.Set("calcula el promedio de kilos de la tabla de cosecha")
	if err != nil {
		t.Fatal(err)
	}
	if g.Estado != StatusActivo {
		t.Errorf("Estado = %q", g.Estado)
	}
	if g.Plan.Tipo != "datos" || g.Plan.PresupuestoTokens != 0 {
		t.Errorf("plan = %+v, quiero datos con 0 tokens", g.Plan)
	}
	if len(g.Pasos) == 0 || len(g.Pasos) != len(g.Plan.Pasos) {
		t.Fatalf("pasos = %+v, plan pasos = %+v", g.Pasos, g.Plan.Pasos)
	}
	for _, paso := range g.Pasos {
		if paso.Hecha {
			t.Error("paso recién creado marcado hecho")
		}
	}
	// Persiste: un Store nuevo sobre el mismo archivo la lee.
	otro := New(s.Path)
	actual, ok, err := otro.Current()
	if err != nil || !ok || actual.Texto != g.Texto {
		t.Errorf("Current tras reabrir = %+v, %v, %v", actual, ok, err)
	}
	if _, err := s.Set("   "); !errors.Is(err, ErrInvalid) {
		t.Errorf("Set vacío err = %v, quiero ErrInvalid", err)
	}
}

func TestSetReemplazaLaAnterior(t *testing.T) {
	s := newTestStore(t)
	if _, err := s.Set("primera meta del lote"); err != nil {
		t.Fatal(err)
	}
	segunda, err := s.Set("segunda meta: redacta el informe")
	if err != nil {
		t.Fatal(err)
	}
	actual, ok, err := s.Current()
	if err != nil || !ok || actual.Texto != segunda.Texto {
		t.Errorf("Current = %+v, quiero la segunda meta", actual)
	}
}

func TestCicloPausaReanudaCompleta(t *testing.T) {
	s := newTestStore(t)
	if _, err := s.Pause(); !errors.Is(err, ErrNotFound) {
		t.Errorf("Pause sin meta err = %v, quiero ErrNotFound", err)
	}
	if _, err := s.Set("revisa la broca del lote de café"); err != nil {
		t.Fatal(err)
	}
	g, err := s.Pause()
	if err != nil || g.Estado != StatusPausado {
		t.Fatalf("Pause = %+v, %v", g, err)
	}
	if g, err = s.Pause(); err != nil || g.Estado != StatusPausado {
		t.Errorf("Pause repetido = %+v, %v", g, err)
	}
	if g, err = s.Resume(); err != nil || g.Estado != StatusActivo {
		t.Fatalf("Resume = %+v, %v", g, err)
	}
	if g, err = s.Complete(); err != nil || g.Estado != StatusCompletado || g.Completada == nil {
		t.Fatalf("Complete = %+v, %v", g, err)
	}
	// Completar de nuevo no es error; pausar/reanudar sí.
	if _, err := s.Complete(); err != nil {
		t.Errorf("Complete repetido err = %v", err)
	}
	if _, err := s.Pause(); !errors.Is(err, ErrInvalid) {
		t.Errorf("Pause completada err = %v", err)
	}
	if _, err := s.Resume(); !errors.Is(err, ErrInvalid) {
		t.Errorf("Resume completada err = %v", err)
	}
	if _, err := s.MarkStep(1, true); !errors.Is(err, ErrInvalid) {
		t.Errorf("MarkStep completada err = %v", err)
	}
	if _, err := s.AddCriterion("otro criterio"); !errors.Is(err, ErrInvalid) {
		t.Errorf("AddCriterion completada err = %v", err)
	}
}

func TestMarkStepYCriterios(t *testing.T) {
	s := newTestStore(t)
	g, err := s.Set("haz una tabla de costos del abono")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.MarkStep(0, true); !errors.Is(err, ErrInvalid) {
		t.Errorf("MarkStep(0) err = %v", err)
	}
	if _, err := s.MarkStep(len(g.Pasos)+1, true); !errors.Is(err, ErrInvalid) {
		t.Errorf("MarkStep fuera de rango err = %v", err)
	}
	g, err = s.MarkStep(1, true)
	if err != nil || !g.Pasos[0].Hecha {
		t.Fatalf("MarkStep(1) = %+v, %v", g.Pasos, err)
	}
	if g, err = s.MarkStep(1, false); err != nil || g.Pasos[0].Hecha {
		t.Errorf("desmarcar = %+v, %v", g.Pasos, err)
	}
	if _, err := s.MarkStep(1, true); err != nil {
		t.Fatal(err)
	}

	g, err = s.AddCriterion("El total cuadra con la suma manual")
	if err != nil || len(g.Criterios) != 1 {
		t.Fatalf("AddCriterion = %+v, %v", g.Criterios, err)
	}
	// Repetido sin acentos ni mayúsculas: se ignora.
	g, err = s.AddCriterion("el total cuadra con la suma manual")
	if err != nil || len(g.Criterios) != 1 {
		t.Errorf("criterio repetido = %+v, %v", g.Criterios, err)
	}
	if _, err := s.AddCriterion(" "); !errors.Is(err, ErrInvalid) {
		t.Errorf("criterio vacío err = %v", err)
	}
}

func TestSummaryTexto(t *testing.T) {
	s := newTestStore(t)
	texto, err := s.Summary()
	if err != nil || !strings.Contains(texto, "no hay ninguna meta") {
		t.Fatalf("Summary sin meta = %q, %v", texto, err)
	}
	if _, err := s.Set("calcula el promedio de la tabla"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.MarkStep(1, true); err != nil {
		t.Fatal(err)
	}
	if _, err := s.AddCriterion("Total verificado a mano"); err != nil {
		t.Fatal(err)
	}
	texto, err = s.Summary()
	if err != nil {
		t.Fatal(err)
	}
	for _, fragmento := range []string{"Meta (activo):", "Tipo: datos", "0 tokens", "Avance: 1/", "1. [x]", "Siguiente paso: 2.", "Criterios de cumplimiento:", "Total verificado a mano"} {
		if !strings.Contains(texto, fragmento) {
			t.Errorf("Summary no trae %q:\n%s", fragmento, texto)
		}
	}
}

func TestArchivoAtomico0600YSchemaVersion(t *testing.T) {
	s := newTestStore(t)
	if _, err := s.Set("revisa el lote de plátano"); err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(s.Path)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0o600 {
		t.Errorf("permisos = %v, quiero 0600", info.Mode().Perm())
	}
	data, err := os.ReadFile(s.Path)
	if err != nil {
		t.Fatal(err)
	}
	var doc map[string]json.RawMessage
	if err := json.Unmarshal(data, &doc); err != nil {
		t.Fatal(err)
	}
	if string(doc["schema_version"]) != "1" {
		t.Errorf("schema_version = %s, quiero 1", doc["schema_version"])
	}
	if _, ok := doc["meta"]; !ok {
		t.Errorf("falta la clave meta: %s", data)
	}
	// Sin temporales abandonados junto al archivo.
	entries, err := os.ReadDir(filepath.Dir(s.Path))
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		if e.Name() != "meta.json" {
			t.Errorf("quedó un archivo de más: %s", e.Name())
		}
	}
}

func TestSchemaFuturoFallaCerrado(t *testing.T) {
	s := newTestStore(t)
	if err := os.WriteFile(s.Path, []byte(`{"schema_version":99,"meta":{"texto":"x","estado":"activo"}}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, _, err := s.Current(); err == nil {
		t.Fatal("schema_version futuro debió fallar cerrado")
	}
	if _, err := s.Set("meta nueva"); err == nil {
		t.Fatal("Set sobre schema futuro debió fallar cerrado, no degradar el archivo")
	}
}

func TestFromEnv(t *testing.T) {
	t.Setenv("CHASE_GOAL_PATH", "")
	if got := FromEnv("/tmp/estado/cuentas.json").Path; got != "/tmp/estado/meta.json" {
		t.Errorf("FromEnv = %q", got)
	}
	t.Setenv("CHASE_GOAL_PATH", "/tmp/otra/meta.json")
	if got := FromEnv("/tmp/estado/cuentas.json").Path; got != "/tmp/otra/meta.json" {
		t.Errorf("FromEnv con env = %q", got)
	}
}
