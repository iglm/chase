package remind

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/iglm/chase/internal/schedule"
)

func testActiveStore(t *testing.T, loc *time.Location) *ActiveStore {
	t.Helper()
	return NewActiveStore(filepath.Join(t.TempDir(), "remind.json"), loc)
}

func TestActiveStoreLifecycleAndPersistence(t *testing.T) {
	loc := bogota(t)
	now := tueMorning(loc)
	s := testActiveStore(t, loc)
	if _, ok, err := s.Active("chat-1"); ok || err != nil {
		t.Fatalf("vacío: ok=%v err=%v", ok, err)
	}
	r := Reminder{ChatID: "chat-1", Text: "llamar a Juan",
		When: now.Add(14 * time.Hour), Kind: KindOnce, JobID: "CRON-ABC123",
		Created: now}
	if err := s.SetActive(r); err != nil {
		t.Fatal(err)
	}
	if err := s.SetActive(Reminder{ChatID: "chat-2", Text: "pagar",
		When: now.Add(time.Hour), Created: now}); err != nil {
		t.Fatal(err)
	}
	// Replace per chat, not append.
	r.Text = "llamar a María"
	if err := s.SetActive(r); err != nil {
		t.Fatal(err)
	}
	// A fresh store value (another process) reads the same state.
	other := NewActiveStore(s.Path, loc)
	got, ok, err := other.Active("chat-1")
	if !ok || err != nil || got.Text != "llamar a María" || got.JobID != "CRON-ABC123" {
		t.Fatalf("releído: %+v ok=%v err=%v", got, ok, err)
	}
	list, err := other.ListActive()
	if err != nil || len(list) != 2 || list[0].ChatID != "chat-2" {
		t.Fatalf("lista ordenada por hora: %+v err=%v", list, err)
	}
	// On disk: schema_version stamped, 0600, no temp leftovers.
	data, err := os.ReadFile(s.Path)
	if err != nil || !strings.Contains(string(data), `"schema_version":1`) {
		t.Fatalf("schema: %s err=%v", data, err)
	}
	info, err := os.Stat(s.Path)
	if err != nil || info.Mode().Perm() != 0o600 {
		t.Fatalf("permisos: %v err=%v", info.Mode(), err)
	}
	entries, _ := os.ReadDir(filepath.Dir(s.Path))
	if len(entries) != 1 {
		t.Fatalf("quedan temporales: %v", entries)
	}
	found, err := s.Clear("chat-1")
	if !found || err != nil {
		t.Fatalf("clear: %v %v", found, err)
	}
	if found, _ := s.Clear("chat-1"); found {
		t.Fatal("segundo clear debió ser false")
	}
	// Validation.
	for _, bad := range []Reminder{
		{Text: "x", When: now},
		{ChatID: "c", When: now},
		{ChatID: "c", Text: "x"},
	} {
		if err := s.SetActive(bad); !errors.Is(err, ErrInvalid) {
			t.Errorf("SetActive(%+v) err=%v want ErrInvalid", bad, err)
		}
	}
}

func TestActiveStoreLegacyCorruptAndFutureSchema(t *testing.T) {
	loc := bogota(t)
	s := testActiveStore(t, loc)
	legacy := `{"chat-1":{"chat_id":"chat-1","text":"pagar","when":"2026-12-15T20:00:00-05:00"}}`
	if err := os.WriteFile(s.Path, []byte(legacy), 0o600); err != nil {
		t.Fatal(err)
	}
	if r, ok, err := s.Active("chat-1"); !ok || err != nil || r.Text != "pagar" {
		t.Fatalf("legacy: %+v ok=%v err=%v", r, ok, err)
	}
	if _, err := s.Clear("chat-1"); err != nil {
		t.Fatal(err)
	}
	data, _ := os.ReadFile(s.Path)
	if !strings.Contains(string(data), `"schema_version":1`) {
		t.Fatalf("legacy no migró: %s", data)
	}
	if err := os.WriteFile(s.Path, []byte(`{"schema_version":99,"active":{}}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, _, err := s.Active("chat-1"); err == nil {
		t.Fatal("schema futuro debe fallar cerrado")
	}
	if err := os.WriteFile(s.Path, []byte(`{roto`), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, _, err := s.Active("chat-1"); err == nil {
		t.Fatal("JSON corrupto debe fallar")
	}
}

func TestActiveStoreConcurrentChatsDoNotLoseWrites(t *testing.T) {
	loc := bogota(t)
	now := tueMorning(loc)
	s := testActiveStore(t, loc)
	other := NewActiveStore(s.Path, loc)
	var wg sync.WaitGroup
	errs := make(chan error, 20)
	for i := 0; i < 20; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			st := s
			if i%2 == 1 {
				st = other
			}
			errs <- st.SetActive(Reminder{
				ChatID: "chat-" + string(rune('a'+i)), Text: "recordatorio",
				When: now.Add(time.Hour), Created: now,
			})
		}(i)
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		if err != nil {
			t.Fatal(err)
		}
	}
	list, err := s.ListActive()
	if err != nil || len(list) != 20 {
		t.Fatalf("activos=%d err=%v want 20 sin pérdidas", len(list), err)
	}
}

func TestParseSnooze(t *testing.T) {
	loc := bogota(t)
	now := time.Date(2026, 12, 15, 20, 5, 0, 0, loc) // Tuesday night
	cases := []struct {
		in     string
		action SnoozeAction
		until  string
	}{
		{"en media hora", SnoozeDelay, "2026-12-15 20:35"},
		{"in 20 minutes", SnoozeDelay, "2026-12-15 20:25"},
		{"dentro de una hora", SnoozeDelay, "2026-12-15 21:05"},
		{"más tarde", SnoozeDelay, "2026-12-15 21:05"},
		{"en un rato", SnoozeDelay, "2026-12-15 20:35"},
		{"snooze", SnoozeDelay, "2026-12-15 20:15"},
		{"posponlo 20 minutos", SnoozeDelay, "2026-12-15 20:25"},
		{"snooze for 15 minutes", SnoozeDelay, "2026-12-15 20:20"},
		{"déjalo para mañana", SnoozeTomorrow, "2026-12-16 09:00"}, // sin original: 09:00
		{"para mañana a las 7", SnoozeTomorrow, "2026-12-16 07:00"},
		{"tomorrow morning", SnoozeTomorrow, "2026-12-16 09:00"},
		{"leave it for tomorrow", SnoozeTomorrow, "2026-12-16 09:00"},
		{"a las 9 de la noche", SnoozeAt, "2026-12-15 21:00"},
		{"el viernes por la tarde", SnoozeAt, "2026-12-18 15:00"},
		{"listo", SnoozeDone, ""},
		{"hecho", SnoozeDone, ""},
		{"ya lo hice", SnoozeDone, ""},
		{"done", SnoozeDone, ""},
	}
	for _, c := range cases {
		sn, ok, err := ParseSnooze(c.in, now, loc)
		if err != nil || !ok {
			t.Errorf("%q: ok=%v err=%v", c.in, ok, err)
			continue
		}
		if sn.Action != c.action {
			t.Errorf("%q: action=%s want %s", c.in, sn.Action, c.action)
		}
		if c.until != "" && sn.Until.Format("2006-01-02 15:04") != c.until {
			t.Errorf("%q: until=%s want %s", c.in, sn.Until.Format("2006-01-02 15:04"), c.until)
		}
	}
	for _, in := range []string{"gracias por todo", "todos los lunes", "¿cómo va el café?", ""} {
		if _, ok, err := ParseSnooze(in, now, loc); ok || err != nil {
			t.Errorf("%q: ok=%v err=%v want no snooze", in, ok, err)
		}
	}
}

func TestApplySnoozeFlow(t *testing.T) {
	loc := bogota(t)
	s := testActiveStore(t, loc)
	created := time.Date(2026, 12, 15, 6, 0, 0, 0, loc)
	p, _, _ := Parse("esta noche llamar a Juan", created, loc)
	r, err := s.SetActiveParsed("chat-1", p, "CRON-ABC123", created)
	if err != nil || r.When.Format("15:04") != "20:00" {
		t.Fatalf("activo: %+v err=%v", r, err)
	}
	fired := time.Date(2026, 12, 15, 20, 5, 0, 0, loc)

	// Ordinary chat text: not a snooze, state untouched.
	if _, ok, err := s.ApplySnooze("chat-1", "gracias, ¿y el precio del café?", fired); ok || err != nil {
		t.Fatalf("texto normal: ok=%v err=%v", ok, err)
	}
	if got, _, _ := s.Active("chat-1"); got.Snoozes != 0 {
		t.Fatalf("estado tocado por texto normal: %+v", got)
	}

	// en media hora
	res, ok, err := s.ApplySnooze("chat-1", "en media hora", fired)
	if !ok || err != nil || res.Done || res.Until.Format("15:04") != "20:35" ||
		res.Reminder.Snoozes != 1 || res.Spec != "once:2026-12-15 20:35" {
		t.Fatalf("snooze media hora: %+v ok=%v err=%v", res, ok, err)
	}
	if spec, err := schedule.ParseSpec(res.SpecWords); err != nil || spec != res.Spec {
		t.Fatalf("SpecWords snooze: %q -> %q %v", res.SpecWords, spec, err)
	}

	// déjalo para mañana keeps the (snoozed) time of day, 20:35.
	res, ok, err = s.ApplySnooze("chat-1", "déjalo para mañana", fired)
	if !ok || err != nil || res.Action != SnoozeTomorrow ||
		res.Until.Format("2006-01-02 15:04") != "2026-12-16 20:35" ||
		res.Reminder.Snoozes != 2 {
		t.Fatalf("snooze mañana: %+v ok=%v err=%v", res, ok, err)
	}
	// Persisted for a fresh store value.
	if got, ok, _ := NewActiveStore(s.Path, loc).Active("chat-1"); !ok ||
		got.When.Format("2006-01-02 15:04") != "2026-12-16 20:35" {
		t.Fatalf("persistido: %+v ok=%v", got, ok)
	}

	// listo closes and clears.
	res, ok, err = s.ApplySnooze("chat-1", "listo", fired)
	if !ok || err != nil || !res.Done || res.Spec != "" || !res.Reminder.Done {
		t.Fatalf("listo: %+v ok=%v err=%v", res, ok, err)
	}
	if _, ok, _ := s.Active("chat-1"); ok {
		t.Fatal("tras listo no debe quedar activo")
	}
	// Recognised reply with nothing active: ErrNoActive, ok=true.
	if _, ok, err := s.ApplySnooze("chat-1", "listo", fired); !ok || !errors.Is(err, ErrNoActive) {
		t.Fatalf("listo sin activo: ok=%v err=%v", ok, err)
	}
	if _, ok, err := s.ApplySnooze("chat-1", "en media hora", fired); !ok || !errors.Is(err, ErrNoActive) {
		t.Fatalf("snooze sin activo: ok=%v err=%v", ok, err)
	}
	// Unrecognised with nothing active stays a normal message.
	if _, ok, err := s.ApplySnooze("chat-1", "hola", fired); ok || err != nil {
		t.Fatalf("hola sin activo: ok=%v err=%v", ok, err)
	}
}
