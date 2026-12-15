package notes

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/iglm/chase/internal/statefile"
)

// testStore returns a store with a controllable clock.
func testStore(t *testing.T) (*Store, *time.Time) {
	t.Helper()
	now := time.Date(2026, 12, 15, 6, 0, 0, 0, time.UTC)
	s := New(filepath.Join(t.TempDir(), "sub", "notes.json"))
	s.Now = func() time.Time { return now }
	return s, &now
}

func mustRemember(t *testing.T, s *Store, entity, topic, text string) AddNoteResult {
	t.Helper()
	res, err := s.Remember(entity, topic, text)
	if err != nil {
		t.Fatalf("Remember(%q,%q,%q): %v", entity, topic, text, err)
	}
	return res
}

func TestRememberReplacesCleanlyByEntityTopic(t *testing.T) {
	s, now := testStore(t)
	first := mustRemember(t, s, "Martín", "colegio", "Estudia en el colegio Monterrosales")
	if len(first.Replaced) != 0 || first.Note.Status != NoteActiva {
		t.Fatalf("primera nota mal: %+v", first)
	}
	*now = now.Add(time.Hour)
	// Same key, different case/accents: clean replacement.
	second := mustRemember(t, s, "martin", "COLEGIO", "Se cambió al colegio San José")
	if len(second.Replaced) != 1 || second.Replaced[0].ID != first.Note.ID {
		t.Fatalf("debió reemplazar la primera: %+v", second)
	}
	if second.Note.ReplacesID != first.Note.ID {
		t.Fatalf("reemplaza_a mal: %+v", second.Note)
	}
	old, err := s.GetNote(first.Note.ID)
	if err != nil || old.Status != NoteReemplazada || old.ReplacedByID != second.Note.ID {
		t.Fatalf("la vieja debió quedar reemplazada apuntando a la nueva: %+v err=%v", old, err)
	}
	// Exactly one activa for the key; history keeps both.
	activas, _ := s.ListNotes("")
	if len(activas) != 1 || activas[0].ID != second.Note.ID {
		t.Fatalf("activas mal: %+v", activas)
	}
	todas, _ := s.ListNotes(NoteStatusAll)
	if len(todas) != 2 {
		t.Fatalf("historial mal: %d notas", len(todas))
	}
	// A different topic for the same entity is a different fact.
	mustRemember(t, s, "Martín", "deporte", "Entrena patinaje 4 horas al día")
	facts, err := s.Facts("MARTIN")
	if err != nil || len(facts) != 2 {
		t.Fatalf("Facts mal: %+v err=%v", facts, err)
	}
}

func TestAddNoteWithoutReplaceAndDuplicate(t *testing.T) {
	s, _ := testStore(t)
	a, err := s.AddNote(NoteInput{Entity: "finca", Topic: "lote 3", Text: "Sembrado en marzo"})
	if err != nil {
		t.Fatal(err)
	}
	b, err := s.AddNote(NoteInput{Entity: "finca", Topic: "lote 3", Text: "Tiene 2000 árboles"})
	if err != nil || len(b.Replaced) != 0 {
		t.Fatalf("sin Replace no debe reemplazar: %+v err=%v", b, err)
	}
	// Exact duplicate (normalized) is not stored twice.
	dup, err := s.AddNote(NoteInput{Entity: "FINCA", Topic: "lote 3", Text: "  sembrado en MARZO "})
	if err != nil || !dup.Duplicate || dup.Note.ID != a.Note.ID {
		t.Fatalf("duplicada mal: %+v err=%v", dup, err)
	}
	activas, _ := s.ListNotes(NoteActiva)
	if len(activas) != 2 {
		t.Fatalf("debían ser 2 activas, hay %d", len(activas))
	}
	// Loose notes (no key) never auto-replace each other.
	mustRemember(t, s, "", "", "Comprar abono la próxima semana")
	mustRemember(t, s, "", "", "Llamar al agrónomo")
	activas, _ = s.ListNotes(NoteActiva)
	if len(activas) != 4 {
		t.Fatalf("notas sueltas mal: %d activas", len(activas))
	}
	if _, err := s.AddNote(NoteInput{Text: "   "}); !errors.Is(err, ErrInvalid) {
		t.Fatalf("nota vacía debió fallar: %v", err)
	}
}

func TestReplaceArchiveRestoreDeleteNote(t *testing.T) {
	s, _ := testStore(t)
	n := mustRemember(t, s, "Chase", "veterinario", "Control cada 6 meses")
	res, err := s.ReplaceNote("veterinario", "Control cada 3 meses por la edad")
	if err != nil || len(res.Replaced) != 1 || res.Note.Entity != "Chase" || res.Note.Topic != "veterinario" {
		t.Fatalf("ReplaceNote mal: %+v err=%v", res, err)
	}
	// The reemplazada one is history: cannot archive or re-replace it.
	if _, err := s.ArchiveNote(n.Note.ID); err == nil {
		t.Fatal("archivar una reemplazada debió fallar")
	}
	arch, err := s.ArchiveNote(res.Note.ID)
	if err != nil || arch.Status != NoteArchivada {
		t.Fatalf("ArchiveNote mal: %+v err=%v", arch, err)
	}
	// Idempotent.
	if arch, err = s.ArchiveNote(res.Note.ID); err != nil || arch.Status != NoteArchivada {
		t.Fatalf("archivar dos veces mal: %+v err=%v", arch, err)
	}
	if activas, _ := s.ListNotes(""); len(activas) != 0 {
		t.Fatalf("archivada no debe salir en activas: %+v", activas)
	}
	back, err := s.RestoreNote(res.Note.ID)
	if err != nil || back.Status != NoteActiva {
		t.Fatalf("RestoreNote mal: %+v err=%v", back, err)
	}
	del, err := s.DeleteNote(back.ID)
	if err != nil || del.ID != back.ID {
		t.Fatalf("DeleteNote mal: %+v err=%v", del, err)
	}
	if _, err := s.GetNote(back.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("borrada debió dar ErrNotFound: %v", err)
	}
	if _, err := s.ArchiveNote("no existe esto"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("fragmento sin match debió dar ErrNotFound: %v", err)
	}
}

func TestAmbiguousFragmentFailsWithCandidates(t *testing.T) {
	s, _ := testStore(t)
	mustRemember(t, s, "finca", "lote 1", "Café variedad Castillo")
	mustRemember(t, s, "finca", "lote 2", "Café variedad Cenicafé")
	_, err := s.ArchiveNote("café variedad")
	if !errors.Is(err, ErrAmbiguous) || !strings.Contains(err.Error(), "2 notas") {
		t.Fatalf("debió ser ambiguo con candidatos: %v", err)
	}
	// A unique fragment works.
	if _, err := s.ArchiveNote("Cenicafé"); err != nil {
		t.Fatalf("fragmento único debió funcionar: %v", err)
	}
}

func TestSearchBM25AccentsDatesAndFilters(t *testing.T) {
	s, now := testStore(t)
	mustRemember(t, s, "finca", "fertilización", "El café responde bien al abono orgánico con compost")
	mustRemember(t, s, "finca", "plagas", "La broca del café se controla con cosecha oportuna")
	mustRemember(t, s, "Martín", "deporte", "Entrena patinaje de velocidad todos los días")
	*now = now.Add(48 * time.Hour)
	mustRemember(t, s, "mercado", "precios", "El café pergamino subió de precio esta semana")

	// Accent-insensitive, entity/topic weighted: fertilización note wins
	// for "abono cafe" even though three notes mention café.
	hits, err := s.Search("abono cafe", SearchOptions{})
	if err != nil || len(hits) == 0 || hits[0].Note.Topic != "fertilización" {
		t.Fatalf("Search abono cafe mal: %+v err=%v", hits, err)
	}
	if hits[0].Score <= 0 {
		t.Fatalf("score debió ser positivo: %+v", hits[0])
	}
	// Plural/singular meet via the tiny stemmer.
	hits, _ = s.Search("precios del cafe", SearchOptions{})
	if len(hits) == 0 || hits[0].Note.Topic != "precios" {
		t.Fatalf("Search precios mal: %+v", hits)
	}
	// Prefix fallback.
	hits, _ = s.Search("patin", SearchOptions{})
	if len(hits) != 1 || hits[0].Note.Entity != "Martín" {
		t.Fatalf("Search por prefijo mal: %+v", hits)
	}
	// Entity filter + empty query = most recent facts of that entity.
	hits, _ = s.Search("¿qué recuerdas?", SearchOptions{Entity: "finca"})
	if len(hits) != 2 || hits[0].Score != 0 {
		t.Fatalf("Search sin términos mal: %+v", hits)
	}
	// Date window [Since, Until) on UpdatedAt.
	since := time.Date(2026, 12, 16, 0, 0, 0, 0, time.UTC)
	hits, _ = s.Search("café", SearchOptions{Since: since})
	if len(hits) != 1 || hits[0].Note.Topic != "precios" {
		t.Fatalf("Search desde fecha mal: %+v", hits)
	}
	hits, _ = s.Search("café", SearchOptions{Until: since})
	if len(hits) != 2 {
		t.Fatalf("Search hasta fecha mal: %+v", hits)
	}
	// Limit and status filter: replaced notes stay out by default.
	mustRemember(t, s, "mercado", "precios", "El café pergamino bajó de precio")
	hits, _ = s.Search("cafe pergamino precio", SearchOptions{Limit: 1})
	if len(hits) != 1 || !strings.Contains(hits[0].Note.Text, "bajó") {
		t.Fatalf("Search debió traer la vigente: %+v", hits)
	}
	hits, _ = s.Search("pergamino", SearchOptions{Status: NoteStatusAll})
	if len(hits) != 2 || hits[0].Note.Status != NoteActiva || hits[1].Note.Status != NoteReemplazada {
		t.Fatalf("Search todas debió incluir historial: %+v", hits)
	}
	if _, err := s.Search("x", SearchOptions{Status: "inventado"}); !errors.Is(err, ErrInvalid) {
		t.Fatalf("estado inválido debió fallar: %v", err)
	}
}

func TestListsMercadoLifecycle(t *testing.T) {
	s, _ := testStore(t)
	// Empty vault: mercado reads as empty, not an error.
	items, err := s.ListItems("")
	if err != nil || len(items) != 0 {
		t.Fatalf("mercado vacío mal: %+v err=%v", items, err)
	}
	leche, created, err := s.AddItem("", "leche")
	if err != nil || !created || leche.Done {
		t.Fatalf("AddItem leche mal: %+v created=%v err=%v", leche, created, err)
	}
	// Batch add with duplicates inside and against the list.
	batch, err := s.AddItems("Mercado", []string{"huevos", "pan", "LECHE", "huevos", "  "})
	if err != nil || len(batch) != 3 {
		t.Fatalf("AddItems mal: %+v err=%v", batch, err)
	}
	items, _ = s.ListItems("mercado")
	if len(items) != 3 || items[0].Text != "leche" || items[2].Text != "pan" {
		t.Fatalf("orden/contenido mal: %+v", items)
	}
	// Tick by fragment, idempotent, then clear bought.
	done, err := s.CheckItem("", "huev")
	if err != nil || !done.Done || done.DoneAt == nil {
		t.Fatalf("CheckItem mal: %+v err=%v", done, err)
	}
	if again, err := s.CheckItem("", done.ID); err != nil || !again.Done {
		t.Fatalf("tachar dos veces mal: %+v err=%v", again, err)
	}
	// Re-adding a bought item revives it as pending.
	if _, err := s.CheckItem("", "pan"); err != nil {
		t.Fatal(err)
	}
	revived, created, err := s.AddItem("", "pan")
	if err != nil || created || revived.Done {
		t.Fatalf("re-agregar comprado debió revivirlo: %+v created=%v err=%v", revived, created, err)
	}
	removed, err := s.ClearChecked("")
	if err != nil || removed != 1 {
		t.Fatalf("ClearChecked mal: %d err=%v", removed, err)
	}
	items, _ = s.ListItems("")
	if len(items) != 2 {
		t.Fatalf("tras limpiar debían quedar 2: %+v", items)
	}
	// Untick + remove + summaries + delete list.
	if _, err := s.CheckItem("", "leche"); err != nil {
		t.Fatal(err)
	}
	if it, err := s.UncheckItem("", "leche"); err != nil || it.Done || it.DoneAt != nil {
		t.Fatalf("UncheckItem mal: %+v err=%v", it, err)
	}
	if _, _, err := s.AddItem("ferretería", "tornillos"); err != nil {
		t.Fatal(err)
	}
	lists, err := s.Lists()
	if err != nil || len(lists) != 2 {
		t.Fatalf("Lists mal: %+v err=%v", lists, err)
	}
	if _, err := s.RemoveItem("", "pan"); err != nil {
		t.Fatal(err)
	}
	if n, err := s.DeleteList("FERRETERIA"); err != nil || n != 1 {
		t.Fatalf("DeleteList mal: %d err=%v", n, err)
	}
	if _, err := s.DeleteList("ferretería"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("borrar lista ausente debió dar ErrNotFound: %v", err)
	}
	if _, err := s.CheckItem("no-existe", "leche"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("tachar en lista ausente debió dar ErrNotFound: %v", err)
	}
	if _, _, err := s.AddItem("", " "); !errors.Is(err, ErrInvalid) {
		t.Fatalf("item vacío debió fallar: %v", err)
	}
}

func TestListAmbiguousFragment(t *testing.T) {
	s, _ := testStore(t)
	if _, err := s.AddItems("", []string{"leche entera", "leche deslactosada"}); err != nil {
		t.Fatal(err)
	}
	if _, err := s.CheckItem("", "leche"); !errors.Is(err, ErrAmbiguous) {
		t.Fatalf("tachar ambiguo debió fallar: %v", err)
	}
	// Exact text wins over substring ambiguity.
	it, err := s.CheckItem("", "leche entera")
	if err != nil || !it.Done {
		t.Fatalf("match exacto mal: %+v err=%v", it, err)
	}
	// Now "leche" prefers the pending one.
	it, err = s.CheckItem("", "leche")
	if err != nil || it.Text != "leche deslactosada" {
		t.Fatalf("debió tachar la pendiente: %+v err=%v", it, err)
	}
}

func TestTasksLifecycleAndProjects(t *testing.T) {
	s, now := testStore(t)
	regar, created, err := s.AddTask(TaskInput{Project: "finca", Title: "Regar el lote 3", Due: "2026-12-20"})
	if err != nil || !created || regar.Status != TaskPendiente {
		t.Fatalf("AddTask mal: %+v created=%v err=%v", regar, created, err)
	}
	// Duplicate open task collapses.
	dup, created, err := s.AddTask(TaskInput{Project: "FINCA", Title: "regar el lote 3"})
	if err != nil || created || dup.ID != regar.ID {
		t.Fatalf("duplicada mal: %+v created=%v err=%v", dup, created, err)
	}
	if _, _, err := s.AddTask(TaskInput{Title: "Comprar abono", Due: "2026-12-18"}); err != nil {
		t.Fatal(err)
	}
	if _, _, err := s.AddTask(TaskInput{Project: "libro", Title: "Revisar capítulo 4"}); err != nil {
		t.Fatal(err)
	}
	// Ordering: earliest due first, undated last.
	open, err := s.Tasks(TaskFilter{})
	if err != nil || len(open) != 3 || open[0].Title != "Comprar abono" || open[2].Project != "libro" {
		t.Fatalf("orden de tareas mal: %+v err=%v", open, err)
	}
	// Progress moves pendiente -> en_curso and stamps avance.
	*now = now.Add(time.Hour)
	prog, err := s.ProgressTask("regar", "Regué la mitad, falta la parte alta")
	if err != nil || prog.Status != TaskEnCurso || prog.LastProgress == "" {
		t.Fatalf("ProgressTask mal: %+v err=%v", prog, err)
	}
	// Esperando keeps status on progress; patch can clear the date.
	wait, err := s.SetTaskStatus("abono", TaskEsperando)
	if err != nil || wait.Status != TaskEsperando {
		t.Fatalf("SetTaskStatus mal: %+v err=%v", wait, err)
	}
	empty := ""
	patched, err := s.UpdateTask(wait.ID, TaskPatch{Due: &empty})
	if err != nil || patched.Due != "" {
		t.Fatalf("limpiar fecha mal: %+v err=%v", patched, err)
	}
	// Complete: leaves the open view, DoneAt stamped, reopening clears it.
	done, err := s.CompleteTask("capítulo 4")
	if err != nil || done.Status != TaskHecho || done.DoneAt == nil {
		t.Fatalf("CompleteTask mal: %+v err=%v", done, err)
	}
	open, _ = s.Tasks(TaskFilter{})
	if len(open) != 2 {
		t.Fatalf("hecha no debe salir en abiertas: %+v", open)
	}
	hechas, _ := s.Tasks(TaskFilter{Status: TaskHecho})
	if len(hechas) != 1 {
		t.Fatalf("filtro hecho mal: %+v", hechas)
	}
	reopened, err := s.SetTaskStatus(done.ID, TaskPendiente)
	if err != nil || reopened.DoneAt != nil {
		t.Fatalf("reabrir mal: %+v err=%v", reopened, err)
	}
	// Project filter + summaries.
	finca, _ := s.Tasks(TaskFilter{Project: "finca"})
	if len(finca) != 1 {
		t.Fatalf("filtro proyecto mal: %+v", finca)
	}
	projects, err := s.Projects()
	if err != nil || len(projects) != 3 {
		t.Fatalf("Projects mal: %+v err=%v", projects, err)
	}
	for _, p := range projects {
		if p.Project == "finca" && (p.EnCurso != 1 || p.NextDue != "2026-12-20") {
			t.Fatalf("resumen finca mal: %+v", p)
		}
	}
	// Validation + ambiguity + delete.
	if _, _, err := s.AddTask(TaskInput{Title: "X", Due: "20/12/2026"}); !errors.Is(err, ErrInvalid) {
		t.Fatalf("fecha no ISO debió fallar: %v", err)
	}
	if _, _, err := s.AddTask(TaskInput{Title: "X", Due: "2026-02-30"}); !errors.Is(err, ErrInvalid) {
		t.Fatalf("fecha imposible debió fallar: %v", err)
	}
	if _, _, err := s.AddTask(TaskInput{Title: " "}); !errors.Is(err, ErrInvalid) {
		t.Fatalf("título vacío debió fallar: %v", err)
	}
	if _, _, err := s.AddTask(TaskInput{Project: "finca", Title: "Regar el lote 4"}); err != nil {
		t.Fatal(err)
	}
	if _, err := s.CompleteTask("regar el lote"); !errors.Is(err, ErrAmbiguous) {
		t.Fatalf("fragmento ambiguo debió fallar: %v", err)
	}
	if _, err := s.DeleteTask("lote 4"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.GetTask("lote 4"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("borrada debió dar ErrNotFound: %v", err)
	}
}

func TestParseStatusesSpanish(t *testing.T) {
	for in, want := range map[string]NoteStatus{
		"": "", "activa": NoteActiva, "Vigente": NoteActiva,
		"reemplazada": NoteReemplazada, "archivada": NoteArchivada, "todas": NoteStatusAll,
	} {
		got, err := ParseNoteStatus(in)
		if err != nil || got != want {
			t.Fatalf("ParseNoteStatus(%q)=%q err=%v, quiero %q", in, got, err, want)
		}
	}
	if _, err := ParseNoteStatus("inventado"); !errors.Is(err, ErrInvalid) {
		t.Fatalf("estado inventado debió fallar: %v", err)
	}
	for in, want := range map[string]TaskStatus{
		"": "", "pendiente": TaskPendiente, "por hacer": TaskPendiente,
		"en curso": TaskEnCurso, "en_curso": TaskEnCurso, "haciendo": TaskEnCurso,
		"esperando": TaskEsperando, "en espera": TaskEsperando,
		"hecho": TaskHecho, "terminada": TaskHecho, "lista": TaskHecho,
	} {
		got, err := ParseTaskStatus(in)
		if err != nil || got != want {
			t.Fatalf("ParseTaskStatus(%q)=%q err=%v, quiero %q", in, got, err, want)
		}
	}
	if _, err := ParseTaskStatus("inventado"); !errors.Is(err, ErrInvalid) {
		t.Fatalf("estado inventado debió fallar: %v", err)
	}
	if Normalize("  Café   MARTÍN, lote-3 ") != "cafe martin lote 3" {
		t.Fatalf("Normalize mal: %q", Normalize("  Café   MARTÍN, lote-3 "))
	}
}

func TestPersistenceSchemaPermsAndNoRewriteOnNoop(t *testing.T) {
	s, _ := testStore(t)
	mustRemember(t, s, "finca", "altura", "La finca está a 1450 msnm")
	if _, _, err := s.AddItem("", "café"); err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(s.Path)
	if err != nil || info.Mode().Perm() != 0o600 {
		t.Fatalf("permisos mal: %v err=%v", info.Mode(), err)
	}
	data, err := os.ReadFile(s.Path)
	if err != nil || !strings.Contains(string(data), `"schema_version":1`) ||
		!strings.Contains(string(data), `"notas"`) || !strings.Contains(string(data), `"listas"`) ||
		!strings.Contains(string(data), `"tareas"`) || !strings.Contains(string(data), `"estado":"activa"`) {
		t.Fatalf("formato en disco mal: %s err=%v", data, err)
	}
	// No temp leftovers, lock released.
	entries, _ := os.ReadDir(filepath.Dir(s.Path))
	if len(entries) != 1 || entries[0].Name() != "notes.json" {
		t.Fatalf("quedan archivos: %v", entries)
	}
	// A duplicate/no-op must not rewrite the file.
	before, _ := os.Stat(s.Path)
	res := mustRemember(t, s, "finca", "altura", "la finca esta a 1450 msnm")
	if !res.Duplicate {
		t.Fatalf("debió ser duplicada: %+v", res)
	}
	after, _ := os.Stat(s.Path)
	if !before.ModTime().Equal(after.ModTime()) {
		t.Fatal("un no-op reescribió la bóveda")
	}
	// A fresh Store on the same path sees everything (restart).
	s2 := New(s.Path)
	stats, err := s2.Stats()
	if err != nil || stats.NotesActivas != 1 || stats.Lists != 1 || stats.ItemsPending != 1 {
		t.Fatalf("Stats tras reabrir mal: %+v err=%v", stats, err)
	}
}

func TestFutureSchemaAndCorruptionFailClosed(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "notes.json")
	s := New(path)
	// Future schema: never load-and-resave (would destroy fields).
	if err := os.WriteFile(path, []byte(`{"schema_version":99,"notas":[]}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := s.ListNotes(""); !errors.Is(err, statefile.ErrSchemaTooNew) {
		t.Fatalf("schema futuro debió fallar cerrado: %v", err)
	}
	if _, _, err := s.AddItem("", "leche"); !errors.Is(err, statefile.ErrSchemaTooNew) {
		t.Fatalf("escribir sobre schema futuro debió fallar: %v", err)
	}
	// Corrupt JSON and unknown stored status also fail loud.
	if err := os.WriteFile(path, []byte(`{roto`), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := s.ListNotes(""); err == nil {
		t.Fatal("JSON roto debió fallar")
	}
	bad := `{"schema_version":1,"notas":[{"id":"n-x","texto":"hola","estado":"inventado","creada":"2026-12-15T06:00:00Z","actualizada":"2026-12-15T06:00:00Z","seq":1}],"listas":[],"tareas":[],"siguiente_seq":2}`
	if err := os.WriteFile(path, []byte(bad), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := s.ListNotes(""); !errors.Is(err, ErrInvalid) {
		t.Fatalf("estado desconocido en disco debió fallar: %v", err)
	}
}

func TestLegacyBareListMigrates(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "notes.json")
	legacy := `[{"id":"n-vieja","entidad":"finca","tema":"altura","texto":"1450 msnm","estado":"activa","creada":"2026-01-01T00:00:00Z","actualizada":"2026-01-01T00:00:00Z","seq":1}]`
	if err := os.WriteFile(path, []byte(legacy), 0o600); err != nil {
		t.Fatal(err)
	}
	s := New(path)
	notes, err := s.ListNotes("")
	if err != nil || len(notes) != 1 || notes[0].ID != "n-vieja" {
		t.Fatalf("legacy mal: %+v err=%v", notes, err)
	}
	// Next write rewrites versioned, keeping the migrated note.
	if _, _, err := s.AddItem("", "leche"); err != nil {
		t.Fatal(err)
	}
	data, _ := os.ReadFile(path)
	if !strings.Contains(string(data), `"schema_version":1`) || !strings.Contains(string(data), "n-vieja") {
		t.Fatalf("migración mal: %s", data)
	}
}

func TestConcurrentWritersLoseNothing(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "notes.json")
	// Two Store instances on one file simulate two Chase processes;
	// the statefile lock must serialize their read-modify-writes.
	a, b := New(path), New(path)
	const n = 20
	var wg sync.WaitGroup
	errs := make(chan error, 2*n)
	for i := 0; i < n; i++ {
		wg.Add(2)
		go func(i int) {
			defer wg.Done()
			_, _, err := a.AddItem("", "item-a-"+strings.Repeat("x", i+1))
			errs <- err
		}(i)
		go func(i int) {
			defer wg.Done()
			_, err := b.Remember("entidad", "tema-"+strings.Repeat("y", i+1), "hecho concurrente")
			errs <- err
		}(i)
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		if err != nil {
			t.Fatalf("escritor concurrente falló: %v", err)
		}
	}
	stats, err := a.Stats()
	if err != nil || stats.ItemsPending != n || stats.NotesActivas != n {
		t.Fatalf("se perdieron escrituras: %+v err=%v", stats, err)
	}
}

func TestFromEnv(t *testing.T) {
	t.Setenv("CHASE_NOTES_PATH", "/tmp/otra/notas.json")
	if got := FromEnv("/var/chase/ledger.json").Path; got != "/tmp/otra/notas.json" {
		t.Fatalf("CHASE_NOTES_PATH mal: %s", got)
	}
	t.Setenv("CHASE_NOTES_PATH", "")
	if got := FromEnv("/var/chase/ledger.json").Path; got != "/var/chase/notes.json" {
		t.Fatalf("ruta por defecto mal: %s", got)
	}
}
