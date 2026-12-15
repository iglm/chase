package agenda

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/iglm/chase/internal/statefile"
)

// bogota is UTC-5 year-round; a fixed zone keeps the tests honest
// about day boundaries without depending on tzdata.
var bogota = time.FixedZone("America/Bogota", -5*60*60)

func testStore(t *testing.T) (*Store, *time.Time) {
	t.Helper()
	// Tuesday 2026-12-15 06:00 in Bogotá.
	now := time.Date(2026, 12, 15, 6, 0, 0, 0, bogota)
	s := New(filepath.Join(t.TempDir(), "sub", "agenda.json"))
	s.Now = func() time.Time { return now }
	return s, &now
}

func mustCreate(t *testing.T, s *Store, in EventInput) Event {
	t.Helper()
	ev, created, err := s.Create(in)
	if err != nil {
		t.Fatalf("Create(%+v): %v", in, err)
	}
	if !created {
		t.Fatalf("Create(%+v): created=false, evento %+v", in, ev)
	}
	return ev
}

func TestCreateDefaultsAndDuplicateIsHarmless(t *testing.T) {
	s, _ := testStore(t)
	start := time.Date(2026, 12, 18, 15, 0, 0, 0, bogota)
	ev := mustCreate(t, s, EventInput{
		Title: "  Reunión   con Julián ", Start: start,
		Location: "Oficina", Participants: []string{"Julián", "julian", " "},
	})
	if ev.Title != "Reunión con Julián" || ev.Status != StatusActivo {
		t.Fatalf("evento mal limpiado: %+v", ev)
	}
	if !ev.End.Equal(start.Add(time.Hour)) {
		t.Fatalf("fin por defecto debió ser +1h: %v", ev.End)
	}
	if len(ev.Participants) != 1 {
		t.Fatalf("participantes debieron deduplicarse: %v", ev.Participants)
	}
	again, created, err := s.Create(EventInput{Title: "reunion con julian", Start: start})
	if err != nil || created || again.ID != ev.ID {
		t.Fatalf("duplicado exacto debió devolver el mismo: %+v created=%v err=%v", again, created, err)
	}
	all, err := s.List(Filter{})
	if err != nil || len(all) != 1 {
		t.Fatalf("listado mal: %v err=%v", all, err)
	}
	// The file on disk is versioned, atomic-written and 0600.
	info, err := os.Stat(s.Path)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0o600 {
		t.Fatalf("permisos del archivo: %v, quiero 0600", info.Mode().Perm())
	}
	raw, _ := os.ReadFile(s.Path)
	if v, ok := statefile.PeekSchemaVersion(raw); !ok || v != SchemaVersion {
		t.Fatalf("schema_version en disco: %d ok=%v", v, ok)
	}
	if !strings.Contains(string(raw), `"eventos"`) || !strings.Contains(string(raw), `"titulo"`) {
		t.Fatalf("JSON sin campos en español: %s", raw)
	}
}

func TestCreateValidation(t *testing.T) {
	s, _ := testStore(t)
	start := time.Date(2026, 12, 18, 15, 0, 0, 0, bogota)
	cases := []EventInput{
		{Start: start},       // sin título
		{Title: "Sin fecha"}, // sin inicio
		{Title: "Al revés", Start: start, End: start}, // fin == inicio
		{Title: "Al revés", Start: start, End: start.Add(-time.Hour)},
		{Title: strings.Repeat("x", maxTitleRunes+1), Start: start},
		{Title: "Eterno", Start: start, End: start.AddDate(2, 0, 0)},
	}
	for i, in := range cases {
		if _, _, err := s.Create(in); !errors.Is(err, ErrInvalid) {
			t.Fatalf("caso %d: err=%v, quiero ErrInvalid", i, err)
		}
	}
	if _, err := os.Stat(s.Path); !os.IsNotExist(err) {
		t.Fatalf("una validación fallida no debió crear el archivo: %v", err)
	}
}

func TestAllDaySnap(t *testing.T) {
	s, _ := testStore(t)
	ev := mustCreate(t, s, EventInput{
		Title: "Feria del café", AllDay: true,
		Start: time.Date(2026, 12, 20, 9, 30, 0, 0, bogota),
	})
	wantStart := time.Date(2026, 12, 20, 0, 0, 0, 0, bogota)
	if !ev.Start.Equal(wantStart) || !ev.End.Equal(wantStart.AddDate(0, 0, 1)) {
		t.Fatalf("todo el día mal: %v → %v", ev.Start, ev.End)
	}
	// Explicit end inside a later day closes at that day's midnight.
	ev2 := mustCreate(t, s, EventInput{
		Title: "Congreso", AllDay: true,
		Start: time.Date(2027, 1, 10, 8, 0, 0, 0, bogota),
		End:   time.Date(2027, 1, 12, 17, 0, 0, 0, bogota),
	})
	if !ev2.End.Equal(time.Date(2027, 1, 13, 0, 0, 0, 0, bogota)) {
		t.Fatalf("fin todo-el-día mal: %v", ev2.End)
	}
}

func TestTodayAndWeekBoundaries(t *testing.T) {
	s, _ := testStore(t) // martes 2026-12-15 06:00 Bogotá
	hoy := mustCreate(t, s, EventInput{Title: "Visita finca", Start: time.Date(2026, 12, 15, 9, 0, 0, 0, bogota)})
	// An event that started yesterday and covers today must appear.
	largo := mustCreate(t, s, EventInput{
		Title: "Gira regional",
		Start: time.Date(2026, 12, 14, 8, 0, 0, 0, bogota),
		End:   time.Date(2026, 12, 16, 18, 0, 0, 0, bogota),
	})
	domingo := mustCreate(t, s, EventInput{Title: "Mercado domingo", Start: time.Date(2026, 12, 20, 7, 0, 0, 0, bogota)})
	lunes := mustCreate(t, s, EventInput{Title: "Semana siguiente", Start: time.Date(2026, 12, 21, 7, 0, 0, 0, bogota)})
	ayer := mustCreate(t, s, EventInput{Title: "Ya pasó", Start: time.Date(2026, 12, 14, 7, 0, 0, 0, bogota)})

	today, err := s.Today()
	if err != nil {
		t.Fatal(err)
	}
	if len(today) != 2 || today[0].ID != largo.ID || today[1].ID != hoy.ID {
		t.Fatalf("hoy mal (quiero gira+visita, en orden): %+v", today)
	}
	week, err := s.ThisWeek()
	if err != nil {
		t.Fatal(err)
	}
	// Monday 14 → Sunday 20: ayer, gira, hoy, domingo. Not lunes 21.
	if len(week) != 4 {
		t.Fatalf("semana mal: %d eventos %+v", len(week), week)
	}
	ids := map[string]bool{}
	for _, e := range week {
		ids[e.ID] = true
	}
	if !ids[ayer.ID] || !ids[domingo.ID] || ids[lunes.ID] {
		t.Fatalf("semana con límites malos: %+v", week)
	}
	// Day/Week with an explicit instant agree with the clock versions.
	day, _ := s.Day(time.Date(2026, 12, 15, 23, 59, 0, 0, bogota))
	if len(day) != len(today) {
		t.Fatalf("Day explícito difiere de Today: %+v", day)
	}
}

func TestCancelSoftAndIdempotent(t *testing.T) {
	s, now := testStore(t)
	ev := mustCreate(t, s, EventInput{Title: "Reunión con Julián", Start: time.Date(2026, 12, 15, 15, 0, 0, 0, bogota)})
	*now = now.Add(time.Hour)
	cancelled, err := s.Cancel("reunion con julian") // fragmento sin acentos
	if err != nil || cancelled.Status != StatusCancelado || cancelled.CancelledAt == nil {
		t.Fatalf("cancelar mal: %+v err=%v", cancelled, err)
	}
	today, _ := s.Today()
	if len(today) != 0 {
		t.Fatalf("el cancelado sigue en hoy: %+v", today)
	}
	todas, _ := s.List(Filter{Status: StatusTodas})
	if len(todas) != 1 || todas[0].ID != ev.ID {
		t.Fatalf("el historial debió conservarlo: %+v", todas)
	}
	again, err := s.Cancel(ev.ID)
	if err != nil || again.Status != StatusCancelado {
		t.Fatalf("cancelar dos veces debió ser no-op: %+v err=%v", again, err)
	}
	// Recreating after cancelling makes a fresh event.
	fresh, created, err := s.Create(EventInput{Title: "Reunión con Julián", Start: ev.Start})
	if err != nil || !created || fresh.ID == ev.ID {
		t.Fatalf("recrear tras cancelar mal: %+v created=%v err=%v", fresh, created, err)
	}
	if _, err := s.Cancel("no existe esto"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("cancelar inexistente: err=%v", err)
	}
}

func TestAmbiguousFragmentListsCandidates(t *testing.T) {
	s, _ := testStore(t)
	mustCreate(t, s, EventInput{Title: "Reunión Julián", Start: time.Date(2026, 12, 16, 9, 0, 0, 0, bogota)})
	mustCreate(t, s, EventInput{Title: "Reunión Alfredo", Start: time.Date(2026, 12, 16, 11, 0, 0, 0, bogota)})
	if _, err := s.Cancel("reunion"); !errors.Is(err, ErrAmbiguous) {
		t.Fatalf("fragmento ambiguo: err=%v, quiero ErrAmbiguous", err)
	}
	ev, err := s.Get("alfredo")
	if err != nil || ev.Title != "Reunión Alfredo" {
		t.Fatalf("fragmento único mal: %+v err=%v", ev, err)
	}
}

func TestListQueryAndRange(t *testing.T) {
	s, _ := testStore(t)
	mustCreate(t, s, EventInput{Title: "Cata de café", Location: "Sevilla", Start: time.Date(2026, 12, 16, 9, 0, 0, 0, bogota)})
	mustCreate(t, s, EventInput{Title: "Revisión plátano", Start: time.Date(2026, 12, 17, 9, 0, 0, 0, bogota)})
	hits, err := s.List(Filter{Query: "cafe sevilla"})
	if err != nil || len(hits) != 1 || hits[0].Title != "Cata de café" {
		t.Fatalf("búsqueda mal: %+v err=%v", hits, err)
	}
	ranged, err := s.List(Filter{
		From: time.Date(2026, 12, 17, 0, 0, 0, 0, bogota),
		To:   time.Date(2026, 12, 18, 0, 0, 0, 0, bogota),
	})
	if err != nil || len(ranged) != 1 || ranged[0].Title != "Revisión plátano" {
		t.Fatalf("rango mal: %+v err=%v", ranged, err)
	}
	if _, err := s.List(Filter{From: time.Now(), To: time.Now().Add(-time.Hour)}); !errors.Is(err, ErrInvalid) {
		t.Fatalf("rango invertido: err=%v", err)
	}
}

func TestExportICS(t *testing.T) {
	s, now := testStore(t)
	ev := mustCreate(t, s, EventInput{
		Title: "Reunión, café; panela", Location: "Finca El Venado",
		Description: "Llevar muestras\nde suelo", Participants: []string{"Julián"},
		Start: time.Date(2026, 12, 18, 15, 0, 0, 0, bogota),
		End:   time.Date(2026, 12, 18, 16, 30, 0, 0, bogota),
	})
	mustCreate(t, s, EventInput{Title: "Feria", AllDay: true, Start: time.Date(2026, 12, 20, 0, 0, 0, 0, bogota)})
	gone := mustCreate(t, s, EventInput{Title: "Cancelada", Start: time.Date(2026, 12, 19, 9, 0, 0, 0, bogota)})
	if _, err := s.Cancel(gone.ID); err != nil {
		t.Fatal(err)
	}
	ics, err := s.ExportICS()
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		"BEGIN:VCALENDAR\r\n", "VERSION:2.0\r\n", "END:VCALENDAR\r\n",
		"UID:" + ev.ID + "@chase-agenda\r\n",
		"DTSTAMP:" + now.UTC().Format("20060102T150405Z") + "\r\n",
		"DTSTART:20261218T200000Z\r\n", // 15:00 Bogotá = 20:00 UTC
		"DTEND:20261218T213000Z\r\n",
		`SUMMARY:Reunión\, café\; panela`,
		"LOCATION:Finca El Venado\r\n",
		`DESCRIPTION:Llevar muestras\nde suelo\nParticipantes: Julián`,
		"DTSTART;VALUE=DATE:20261220\r\n", "DTEND;VALUE=DATE:20261221\r\n",
		"STATUS:CANCELLED\r\n", "STATUS:CONFIRMED\r\n",
	} {
		if !strings.Contains(ics, want) {
			t.Fatalf("ICS sin %q:\n%s", want, ics)
		}
	}
	if strings.Contains(ics, "ATTENDEE") {
		t.Fatalf("el ICS no debe llevar ATTENDEE (nadie recibe correo):\n%s", ics)
	}
	for _, line := range strings.Split(ics, "\r\n") {
		if len(line) > 75 {
			t.Fatalf("línea ICS sin plegar (%d octetos): %q", len(line), line)
		}
	}
	// RenderICS is pure and deterministic for a fixed clock.
	events, _ := s.List(Filter{Status: StatusTodas})
	if RenderICS(events, *now) != ics {
		t.Fatal("RenderICS no es determinista")
	}
}

func TestSchemaTooNewFailsClosed(t *testing.T) {
	s, _ := testStore(t)
	if err := os.MkdirAll(filepath.Dir(s.Path), 0o700); err != nil {
		t.Fatal(err)
	}
	future := []byte(`{"schema_version":99,"eventos":[]}` + "\n")
	if err := os.WriteFile(s.Path, future, 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := s.List(Filter{}); !errors.Is(err, statefile.ErrSchemaTooNew) {
		t.Fatalf("schema futura: err=%v", err)
	}
	if _, _, err := s.Create(EventInput{Title: "X", Start: time.Now()}); !errors.Is(err, statefile.ErrSchemaTooNew) {
		t.Fatalf("crear sobre schema futura: err=%v", err)
	}
	raw, _ := os.ReadFile(s.Path)
	if string(raw) != string(future) {
		t.Fatal("el archivo de una versión futura fue reescrito")
	}
}

func TestFromEnv(t *testing.T) {
	t.Setenv("CHASE_AGENDA_PATH", "/tmp/otra/agenda.json")
	if got := FromEnv("/var/chase/ledger.json").Path; got != "/tmp/otra/agenda.json" {
		t.Fatalf("CHASE_AGENDA_PATH mal: %s", got)
	}
	t.Setenv("CHASE_AGENDA_PATH", "")
	if got := FromEnv("/var/chase/ledger.json").Path; got != "/var/chase/agenda.json" {
		t.Fatalf("ruta por defecto mal: %s", got)
	}
}

func TestParseStatus(t *testing.T) {
	for in, want := range map[string]Status{
		"": "", "activa": StatusActivo, "cancelada": StatusCancelado, "todas": StatusTodas,
	} {
		got, err := ParseStatus(in)
		if err != nil || got != want {
			t.Fatalf("ParseStatus(%q)=%q err=%v, quiero %q", in, got, err, want)
		}
	}
	if _, err := ParseStatus("pospuesto"); !errors.Is(err, ErrInvalid) {
		t.Fatalf("estado desconocido: err=%v", err)
	}
}
