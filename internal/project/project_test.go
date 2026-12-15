package project

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func newTestStore(t *testing.T) (*Store, *time.Time) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "proyectos.json")
	now := time.Date(2026, 12, 15, 10, 0, 0, 0, time.UTC)
	s := New(path)
	s.Now = func() time.Time {
		now = now.Add(time.Minute)
		return now
	}
	return s, &now
}

func TestCreateActiveAndPausePrevious(t *testing.T) {
	s, _ := newTestStore(t)
	if _, ok, err := s.Current(); err != nil || ok {
		t.Fatalf("Current on empty = ok %v, err %v", ok, err)
	}
	libro, err := s.Create("Libro de café", "Terminar el capítulo 3")
	if err != nil {
		t.Fatal(err)
	}
	if libro.Status != StatusActivo {
		t.Errorf("Status = %q", libro.Status)
	}
	app, err := s.Create("App de finca", "Publicar la versión 1")
	if err != nil {
		t.Fatal(err)
	}
	if app.Status != StatusActivo {
		t.Errorf("app Status = %q", app.Status)
	}
	current, ok, err := s.Current()
	if err != nil || !ok || current.Name != "App de finca" {
		t.Errorf("Current = %+v, %v, %v", current, ok, err)
	}
	previous, err := s.Get("libro de cafe") // accent-insensitive
	if err != nil {
		t.Fatal(err)
	}
	if previous.Status != StatusPausado {
		t.Errorf("previous Status = %q, want pausado", previous.Status)
	}
	if _, err := s.Create("libro de cafe", "otro objetivo"); !errors.Is(err, ErrExists) {
		t.Errorf("duplicate create err = %v, want ErrExists", err)
	}
	if _, err := s.Create("", "objetivo"); !errors.Is(err, ErrInvalid) {
		t.Errorf("empty name err = %v", err)
	}
	if _, err := s.Create("Sin objetivo", "  "); !errors.Is(err, ErrInvalid) {
		t.Errorf("empty goal err = %v", err)
	}
}

func TestOpenClosePauseLifecycle(t *testing.T) {
	s, _ := newTestStore(t)
	if _, err := s.Create("Proyecto A", "Objetivo A"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Create("Proyecto B", "Objetivo B"); err != nil {
		t.Fatal(err)
	}
	opened, err := s.Open("proyecto a")
	if err != nil {
		t.Fatal(err)
	}
	if opened.Status != StatusActivo {
		t.Errorf("opened Status = %q", opened.Status)
	}
	if b, err := s.Get("Proyecto B"); err != nil || b.Status != StatusPausado {
		t.Errorf("B after open A = %q, %v", b.Status, err)
	}

	closed, err := s.Close("") // active one
	if err != nil {
		t.Fatal(err)
	}
	if closed.Status != StatusCerrado || closed.ClosedAt == nil {
		t.Errorf("closed = %+v", closed)
	}
	if _, ok, err := s.Current(); err != nil || ok {
		t.Errorf("Current after close = ok %v, err %v", ok, err)
	}
	// Closing again is idempotent, not an error.
	again, err := s.Close("Proyecto A")
	if err != nil || again.Status != StatusCerrado {
		t.Errorf("close again = %+v, %v", again, err)
	}
	if _, err := s.Pause("Proyecto A"); !errors.Is(err, ErrInvalid) {
		t.Errorf("pause closed err = %v, want ErrInvalid", err)
	}
	// Reopening a closed project clears ClosedAt.
	reopened, err := s.Open("Proyecto A")
	if err != nil {
		t.Fatal(err)
	}
	if reopened.Status != StatusActivo || reopened.ClosedAt != nil {
		t.Errorf("reopened = %+v", reopened)
	}
	paused, err := s.Pause("")
	if err != nil {
		t.Fatal(err)
	}
	if paused.Status != StatusPausado {
		t.Errorf("paused Status = %q", paused.Status)
	}
	if _, err := s.Get(""); !errors.Is(err, ErrNotFound) {
		t.Errorf("Get with no active err = %v, want ErrNotFound", err)
	}
	if _, err := s.Open("no existe"); !errors.Is(err, ErrNotFound) {
		t.Errorf("Open missing err = %v", err)
	}
	if _, err := s.Open(""); !errors.Is(err, ErrInvalid) {
		t.Errorf("Open empty err = %v", err)
	}
}

func TestTasksAndVerifications(t *testing.T) {
	s, _ := newTestStore(t)
	if _, err := s.Create("Libro", "Publicar el libro"); err != nil {
		t.Fatal(err)
	}
	t1, err := s.AddTask("", "Escribir el capítulo 3")
	if err != nil {
		t.Fatal(err)
	}
	t2, err := s.AddTask("", "Revisar referencias")
	if err != nil {
		t.Fatal(err)
	}
	if t1.ID != "t1" || t2.ID != "t2" || t1.Status != TaskPendiente {
		t.Errorf("tasks = %+v %+v", t1, t2)
	}
	done, err := s.CompleteTask("", "t1")
	if err != nil {
		t.Fatal(err)
	}
	if done.Status != TaskHecha || done.DoneAt == nil {
		t.Errorf("done = %+v", done)
	}
	blocked, err := s.SetTaskStatus("", "revisar referencias", TaskBloqueada, "falta el DOI")
	if err != nil {
		t.Fatal(err)
	}
	if blocked.Status != TaskBloqueada || blocked.Note != "falta el DOI" || blocked.DoneAt != nil {
		t.Errorf("blocked = %+v", blocked)
	}
	if _, err := s.SetTaskStatus("", "t9", TaskHecha, ""); !errors.Is(err, ErrNotFound) {
		t.Errorf("missing task err = %v", err)
	}
	if _, err := s.SetTaskStatus("", "t2", "inventado", ""); !errors.Is(err, ErrInvalid) {
		t.Errorf("bad task status err = %v", err)
	}
	if _, err := s.AddTask("", "  "); !errors.Is(err, ErrInvalid) {
		t.Errorf("empty task err = %v", err)
	}

	v1, err := s.AddVerification("", "go test pasa", VerificationOK, "ok github.com/iglm/chase")
	if err != nil {
		t.Fatal(err)
	}
	v2, err := s.AddVerification("", "PDF verificado a ojo", "", "")
	if err != nil {
		t.Fatal(err)
	}
	if v1.ID != "v1" || v2.ID != "v2" || v2.Result != VerificationPendiente {
		t.Errorf("verifications = %+v %+v", v1, v2)
	}
	if _, err := s.AddVerification("", "x", "masomenos", ""); !errors.Is(err, ErrInvalid) {
		t.Errorf("bad result err = %v", err)
	}
}

func TestAmbiguousReferences(t *testing.T) {
	s, _ := newTestStore(t)
	if _, err := s.Create("Libro de café", "Objetivo"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Create("Libro de plátano", "Objetivo"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Open("libro"); !errors.Is(err, ErrAmbiguous) {
		t.Errorf("Open(libro) err = %v, want ErrAmbiguous", err)
	}
	if _, err := s.AddTask("", "Revisar el capítulo 1"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.AddTask("", "Revisar el capítulo 2"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.CompleteTask("", "revisar el capitulo"); !errors.Is(err, ErrAmbiguous) {
		t.Errorf("CompleteTask ambiguous err = %v, want ErrAmbiguous", err)
	}
}

func TestFilesNextStepGoalAndSummary(t *testing.T) {
	s, _ := newTestStore(t)
	if _, err := s.Create("Libro de café", "Publicar la edición 2026"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.AddFile("", "capitulo-03.md"); err != nil {
		t.Fatal(err)
	}
	p, err := s.AddFile("", "Capitulo-03.MD") // duplicate, ignored
	if err != nil {
		t.Fatal(err)
	}
	if len(p.Files) != 1 {
		t.Errorf("Files = %v, want 1 entry", p.Files)
	}
	if _, err := s.AddFile("", "referencias.bib"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.SetNextStep("", "Corregir la tabla de fertilización"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.SetGoal("", "Publicar la edición 2026 con DOI"); err != nil {
		t.Fatal(err)
	}
	for _, title := range []string{"Escribir", "Revisar", "Diagramar", "Publicar"} {
		if _, err := s.AddTask("", title); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := s.CompleteTask("", "t1"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.SetTaskStatus("", "t2", TaskEnCurso, ""); err != nil {
		t.Fatal(err)
	}
	if _, err := s.AddVerification("", "compila", VerificationOK, ""); err != nil {
		t.Fatal(err)
	}
	if _, err := s.AddVerification("", "portada", VerificationFallo, "se corta el título"); err != nil {
		t.Fatal(err)
	}

	summary, err := s.Summary("")
	if err != nil {
		t.Fatal(err)
	}
	if summary.TasksTotal != 4 || summary.TasksHechas != 1 || summary.TasksEnCurso != 1 ||
		summary.TasksPendientes != 2 || summary.ProgressPercent != 25 {
		t.Errorf("summary tasks = %+v", summary)
	}
	if summary.VerificationsOK != 1 || summary.VerificationsFallo != 1 {
		t.Errorf("summary verifications = %+v", summary)
	}
	for _, want := range []string{
		"Proyecto «Libro de café» (activo)",
		"Objetivo: Publicar la edición 2026 con DOI",
		"Tareas: 1/4 hechas (25%)",
		"Verificaciones: 1 ok, 1 con fallo, 0 pendientes",
		"Archivos: capitulo-03.md, referencias.bib",
		"Siguiente paso: Corregir la tabla de fertilización",
		"- t2 Revisar (en_curso)",
	} {
		if !strings.Contains(summary.Text, want) {
			t.Errorf("summary text missing %q:\n%s", want, summary.Text)
		}
	}
	if summary.String() != summary.Text {
		t.Error("Summary.String() != Text")
	}
}

func TestPersistenceSchemaAndPermissions(t *testing.T) {
	s, _ := newTestStore(t)
	if _, err := s.Create("Persistente", "Sobrevivir al reinicio"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.AddTask("", "Tarea guardada"); err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(s.Path)
	if err != nil {
		t.Fatal(err)
	}
	if perm := info.Mode().Perm(); perm != 0o600 {
		t.Errorf("file perm = %o, want 600", perm)
	}
	raw, err := os.ReadFile(s.Path)
	if err != nil {
		t.Fatal(err)
	}
	var probe struct {
		SchemaVersion int `json:"schema_version"`
	}
	if err := json.Unmarshal(raw, &probe); err != nil {
		t.Fatal(err)
	}
	if probe.SchemaVersion != SchemaVersion {
		t.Errorf("schema_version = %d, want %d", probe.SchemaVersion, SchemaVersion)
	}
	if !strings.Contains(string(raw), `"objetivo": "Sobrevivir al reinicio"`) {
		t.Errorf("file missing objetivo:\n%s", raw)
	}

	// A fresh Store over the same file sees the same project.
	reloaded := New(s.Path)
	current, ok, err := reloaded.Current()
	if err != nil || !ok || current.Name != "Persistente" || len(current.Tasks) != 1 {
		t.Errorf("reloaded Current = %+v, %v, %v", current, ok, err)
	}
	projects, err := reloaded.List()
	if err != nil || len(projects) != 1 {
		t.Errorf("List = %v, %v", projects, err)
	}
}

func TestSchemaTooNewAndCorruptFailClosed(t *testing.T) {
	s, _ := newTestStore(t)
	if err := os.MkdirAll(filepath.Dir(s.Path), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(s.Path, []byte(`{"schema_version":99,"proyectos":[]}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := s.List(); err == nil {
		t.Error("schema_version 99 must fail closed")
	}
	if _, err := s.Create("X", "Y"); err == nil {
		t.Error("mutation over newer schema must fail closed")
	}
	if err := os.WriteFile(s.Path, []byte("{no es json"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := s.List(); err == nil {
		t.Error("corrupt JSON must fail")
	}
	// Two active projects in a hand-edited file: invalid.
	two := `{"schema_version":1,"proyectos":[` +
		`{"nombre":"A","objetivo":"a","estado":"activo","tareas":[],"verificaciones":[]},` +
		`{"nombre":"B","objetivo":"b","estado":"activo","tareas":[],"verificaciones":[]}]}`
	if err := os.WriteFile(s.Path, []byte(two), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := s.List(); !errors.Is(err, ErrInvalid) {
		t.Errorf("two active err = %v, want ErrInvalid", err)
	}
}

func TestParseHelpers(t *testing.T) {
	if st, err := ParseStatus("abierto"); err != nil || st != StatusActivo {
		t.Errorf("ParseStatus(abierto) = %q, %v", st, err)
	}
	if st, err := ParseTaskStatus("en curso"); err != nil || st != TaskEnCurso {
		t.Errorf("ParseTaskStatus(en curso) = %q, %v", st, err)
	}
	if st, err := ParseTaskStatus("en_curso"); err != nil || st != TaskEnCurso {
		t.Errorf("ParseTaskStatus(en_curso) = %q, %v", st, err)
	}
	if st, err := ParseTaskStatus("lista"); err != nil || st != TaskHecha {
		t.Errorf("ParseTaskStatus(lista) = %q, %v", st, err)
	}
	if r, err := ParseVerificationResult("pasó"); err != nil || r != VerificationOK {
		t.Errorf("ParseVerificationResult(pasó) = %q, %v", r, err)
	}
	if r, err := ParseVerificationResult(""); err != nil || r != VerificationPendiente {
		t.Errorf("ParseVerificationResult(\"\") = %q, %v", r, err)
	}
	if _, err := ParseStatus("inventado"); !errors.Is(err, ErrInvalid) {
		t.Errorf("ParseStatus bad err = %v", err)
	}
	if got := Normalize("  ¡Café, Martín!  "); got != "cafe martin" {
		t.Errorf("Normalize = %q", got)
	}
}
