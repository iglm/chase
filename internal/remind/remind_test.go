package remind

import (
	"errors"
	"path/filepath"
	"testing"
	"time"

	"github.com/iglm/chase/internal/schedule"
)

func bogota(t *testing.T) *time.Location {
	t.Helper()
	loc, err := time.LoadLocation("America/Bogota")
	if err != nil {
		t.Fatal(err)
	}
	return loc
}

// Fixed clock for most tests: Tuesday 2026-12-15 06:00 Bogotá.
func tueMorning(loc *time.Location) time.Time {
	return time.Date(2026, 12, 15, 6, 0, 0, 0, loc)
}

func TestParseSpanish(t *testing.T) {
	loc := bogota(t)
	now := tueMorning(loc)
	cases := []struct {
		in, when, text string
		kind           Kind
	}{
		{"recuérdame en 20 minutos llamar a Juan", "2026-12-15 06:20", "llamar a Juan", KindOnce},
		{"en media hora revisar el lote", "2026-12-15 06:30", "revisar el lote", KindOnce},
		{"dentro de una hora y media salir", "2026-12-15 07:30", "salir", KindOnce},
		{"en hora y media salir", "2026-12-15 07:30", "salir", KindOnce},
		{"en dos horas llamar", "2026-12-15 08:00", "llamar", KindOnce},
		{"en 1 hora y 30 minutos llamar", "2026-12-15 07:30", "llamar", KindOnce},
		{"en 3 días pagar", "2026-12-18 06:00", "pagar", KindOnce},
		{"en una semana pagar", "2026-12-22 06:00", "pagar", KindOnce},
		{"en un mes pagar", "2027-01-15 06:00", "pagar", KindOnce},
		{"mañana a las 7 llamar a Juan", "2026-12-16 07:00", "llamar a Juan", KindOnce},
		{"recuérdame llamar a Juan mañana a las 7", "2026-12-16 07:00", "llamar a Juan", KindOnce},
		{"mañana a las 7 de la noche cenar", "2026-12-16 19:00", "cenar", KindOnce},
		{"mañana por la mañana llamar", "2026-12-16 09:00", "llamar", KindOnce},
		{"mañana por la tarde llamar", "2026-12-16 15:00", "llamar", KindOnce},
		{"mañana llamar", "2026-12-16 09:00", "llamar", KindOnce},
		{"pasado mañana a las ocho y media salir", "2026-12-17 08:30", "salir", KindOnce},
		{"hoy a las 7 llamar", "2026-12-15 07:00", "llamar", KindOnce},
		{"hoy llamar", "2026-12-15 18:00", "llamar", KindOnce},
		{"esta noche llamar", "2026-12-15 20:00", "llamar", KindOnce},
		{"esta noche a las 9 llamar", "2026-12-15 21:00", "llamar", KindOnce},
		{"esta tarde llamar", "2026-12-15 15:00", "llamar", KindOnce},
		{"esta mañana llamar", "2026-12-15 09:00", "llamar", KindOnce},
		{"el viernes por la tarde revisar", "2026-12-18 15:00", "revisar", KindOnce},
		{"el viernes a las 5 de la tarde revisar", "2026-12-18 17:00", "revisar", KindOnce},
		{"este viernes revisar", "2026-12-18 09:00", "revisar", KindOnce},
		{"el lunes revisar", "2026-12-21 09:00", "revisar", KindOnce},
		{"todos los lunes a las 7 revisar", "2026-12-21 07:00", "revisar", KindWeekly},
		{"los viernes a las 17:30 revisar", "2026-12-18 17:30", "revisar", KindWeekly},
		{"cada lunes revisar", "2026-12-21 09:00", "revisar", KindWeekly},
		{"el 15 de cada mes a las 8 pagar", "2026-12-15 08:00", "pagar", KindMonthly},
		{"el 10 de cada mes pagar", "2027-01-10 09:00", "pagar", KindMonthly},
		{"el día 1 de cada mes pagar", "2027-01-01 09:00", "pagar", KindMonthly},
		{"el quince de cada mes a las 5 de la mañana pagar", "2027-01-15 05:00", "pagar", KindMonthly},
		{"días hábiles a las 7 salir", "2026-12-15 07:00", "salir", KindWeekdays},
		{"todos los días hábiles salir", "2026-12-15 09:00", "salir", KindWeekdays},
		{"de lunes a viernes a las 6:30 salir", "2026-12-15 06:30", "salir", KindWeekdays},
		{"todos los días a las 7 tomar la pastilla", "2026-12-15 07:00", "tomar la pastilla", KindDaily},
		{"cada día a las 5 de la mañana salir", "2026-12-16 05:00", "salir", KindDaily},
		{"cada mañana a las 7 salir", "2026-12-15 07:00", "salir", KindDaily},
		{"diario a las 7 salir", "2026-12-15 07:00", "salir", KindDaily},
		{"todas las noches cenar", "2026-12-15 20:00", "cenar", KindDaily},
		{"cada 2 horas revisar", "2026-12-15 08:00", "revisar", KindInterval},
		{"cada 30 minutos revisar", "2026-12-15 06:30", "revisar", KindInterval},
		{"cada hora revisar", "2026-12-15 07:00", "revisar", KindInterval},
		{"a las 7 llamar", "2026-12-15 07:00", "llamar", KindOnce},
		{"a las 5 llamar", "2026-12-16 05:00", "llamar", KindOnce},
		{"a las siete y cuarto de la tarde llamar", "2026-12-15 19:15", "llamar", KindOnce},
		{"a las ocho menos cuarto llamar", "2026-12-15 07:45", "llamar", KindOnce},
		{"a mediodía almorzar", "2026-12-15 12:00", "almorzar", KindOnce},
		{"a medianoche cerrar", "2026-12-16 00:00", "cerrar", KindOnce},
		{"por la tarde llamar", "2026-12-15 15:00", "llamar", KindOnce},
		{"por la mañana llamar", "2026-12-15 09:00", "llamar", KindOnce},
		{"el 20 de diciembre a las 7 viajar", "2026-12-20 07:00", "viajar", KindOnce},
		{"el 20 de diciembre de cada año celebrar", "2026-12-20 09:00", "celebrar", KindYearly},
		{"el 10 de diciembre viajar", "2027-12-10 09:00", "viajar", KindOnce},
		{"2026-12-20 07:00 viajar", "2026-12-20 07:00", "viajar", KindOnce},
		{"mañana a las siete y cuarto de la tarde llamar", "2026-12-16 19:15", "llamar", KindOnce},
		{"recuerdame manana a las 7 llamar", "2026-12-16 07:00", "llamar", KindOnce},
		{"el miercoles revisar", "2026-12-16 09:00", "revisar", KindOnce},
		{"dias habiles a las 7 salir", "2026-12-15 07:00", "salir", KindWeekdays},
		{"cada día hábil a las 7 salir", "2026-12-15 07:00", "salir", KindWeekdays},
		{"a la 1 de la tarde almorzar", "2026-12-15 13:00", "almorzar", KindOnce},
		{"mañana a las 7:30 de la mañana llamar", "2026-12-16 07:30", "llamar", KindOnce},
		{"el próximo viernes revisar", "2026-12-18 09:00", "revisar", KindOnce},
	}
	store := &schedule.Store{Loc: loc}
	for _, c := range cases {
		p, ok, err := Parse(c.in, now, loc)
		if err != nil || !ok {
			t.Errorf("%q: ok=%v err=%v", c.in, ok, err)
			continue
		}
		if got := p.When.Format("2006-01-02 15:04"); got != c.when {
			t.Errorf("%q: when=%s want %s", c.in, got, c.when)
		}
		if p.Kind != c.kind {
			t.Errorf("%q: kind=%s want %s", c.in, p.Kind, c.kind)
		}
		if p.Text != c.text {
			t.Errorf("%q: text=%q want %q", c.in, p.Text, c.text)
		}
		if p.Lang != "es" && c.in != "2026-12-20 07:00 viajar" {
			t.Errorf("%q: lang=%q want es", c.in, p.Lang)
		}
		// Integration contract: specWords round-trip through schedule
		// and schedule's own Next agrees with our When.
		spec, err := schedule.ParseSpec(p.SpecWords)
		if err != nil || spec != p.Spec {
			t.Errorf("%q: ParseSpec(%q)=%q,%v want %q", c.in, p.SpecWords, spec, err, p.Spec)
		}
		next, err := store.Next(p.Spec, now)
		if err != nil || !next.Equal(p.When) {
			t.Errorf("%q: schedule.Next(%q)=%v,%v want %v", c.in, p.Spec, next, err, p.When)
		}
	}
}

func TestParseEnglish(t *testing.T) {
	loc := bogota(t)
	now := tueMorning(loc)
	cases := []struct {
		in, when, text string
		kind           Kind
	}{
		{"remind me in 20 minutes to call John", "2026-12-15 06:20", "call John", KindOnce},
		{"in half an hour call", "2026-12-15 06:30", "call", KindOnce},
		{"in an hour call", "2026-12-15 07:00", "call", KindOnce},
		{"in two hours call", "2026-12-15 08:00", "call", KindOnce},
		{"in 3 days pay", "2026-12-18 06:00", "pay", KindOnce},
		{"tomorrow at 7 call John", "2026-12-16 07:00", "call John", KindOnce},
		{"tomorrow at 7pm call", "2026-12-16 19:00", "call", KindOnce},
		{"tomorrow morning call", "2026-12-16 09:00", "call", KindOnce},
		{"tomorrow afternoon call", "2026-12-16 15:00", "call", KindOnce},
		{"tomorrow evening call", "2026-12-16 19:00", "call", KindOnce},
		{"today at 7 call", "2026-12-15 07:00", "call", KindOnce},
		{"tonight call", "2026-12-15 20:00", "call", KindOnce},
		{"tonight at 9 call", "2026-12-15 21:00", "call", KindOnce},
		{"this afternoon call", "2026-12-15 15:00", "call", KindOnce},
		{"on Friday in the afternoon review", "2026-12-18 15:00", "review", KindOnce},
		{"next Friday at 5pm review", "2026-12-18 17:00", "review", KindOnce},
		{"Friday at 5pm review", "2026-12-18 17:00", "review", KindOnce},
		{"every Monday at 7 review", "2026-12-21 07:00", "review", KindWeekly},
		{"on Mondays at 7 review", "2026-12-21 07:00", "review", KindWeekly},
		{"Mondays at 7 review", "2026-12-21 07:00", "review", KindWeekly},
		{"on the 15th of every month at 8 pay", "2026-12-15 08:00", "pay", KindMonthly},
		{"monthly on the 15th pay", "2026-12-15 09:00", "pay", KindMonthly},
		{"every weekday at 7 leave", "2026-12-15 07:00", "leave", KindWeekdays},
		{"on weekdays leave", "2026-12-15 09:00", "leave", KindWeekdays},
		{"business days at 9 leave", "2026-12-15 09:00", "leave", KindWeekdays},
		{"Monday to Friday at 7 leave", "2026-12-15 07:00", "leave", KindWeekdays},
		{"every day at 7 take the pill", "2026-12-15 07:00", "take the pill", KindDaily},
		{"daily at 7 leave", "2026-12-15 07:00", "leave", KindDaily},
		{"every morning leave", "2026-12-15 09:00", "leave", KindDaily},
		{"every 2 hours check", "2026-12-15 08:00", "check", KindInterval},
		{"every 30 minutes check", "2026-12-15 06:30", "check", KindInterval},
		{"at seven thirty call", "2026-12-15 07:30", "call", KindOnce},
		{"half past seven call", "2026-12-15 07:30", "call", KindOnce},
		{"quarter to eight call", "2026-12-15 07:45", "call", KindOnce},
		{"December 20 at 7 travel", "2026-12-20 07:00", "travel", KindOnce},
		{"December 20, 2026 travel", "2026-12-20 09:00", "travel", KindOnce},
		{"at seven in the evening call", "2026-12-15 19:00", "call", KindOnce},
	}
	store := &schedule.Store{Loc: loc}
	for _, c := range cases {
		p, ok, err := Parse(c.in, now, loc)
		if err != nil || !ok {
			t.Errorf("%q: ok=%v err=%v", c.in, ok, err)
			continue
		}
		if got := p.When.Format("2006-01-02 15:04"); got != c.when {
			t.Errorf("%q: when=%s want %s", c.in, got, c.when)
		}
		if p.Kind != c.kind || p.Text != c.text {
			t.Errorf("%q: kind=%s text=%q want %s/%q", c.in, p.Kind, p.Text, c.kind, c.text)
		}
		if p.Lang != "en" {
			t.Errorf("%q: lang=%q want en", c.in, p.Lang)
		}
		spec, err := schedule.ParseSpec(p.SpecWords)
		if err != nil || spec != p.Spec {
			t.Errorf("%q: ParseSpec(%q)=%q,%v want %q", c.in, p.SpecWords, spec, err, p.Spec)
		}
		next, err := store.Next(p.Spec, now)
		if err != nil || !next.Equal(p.When) {
			t.Errorf("%q: schedule.Next(%q)=%v,%v want %v", c.in, p.Spec, next, err, p.When)
		}
	}
}

func TestParseEdgeClocks(t *testing.T) {
	loc := bogota(t)
	// Friday 16:00: today's afternoon bucket already passed.
	fri := time.Date(2026, 12, 18, 16, 0, 0, 0, loc)
	for in, want := range map[string]string{
		"el viernes por la tarde revisar":    "2026-12-25 15:00", // next Friday
		"el viernes a las 17 revisar":        "2026-12-18 17:00", // still today
		"todos los viernes a las 15 revisar": "2026-12-25 15:00",
		"días hábiles a las 7 salir":         "2026-12-21 07:00", // Monday
		"por la tarde llamar":                "2026-12-18 17:00", // inside window: +1h
	} {
		p, ok, err := Parse(in, fri, loc)
		if err != nil || !ok || p.When.Format("2006-01-02 15:04") != want {
			t.Errorf("%q @fri16: %v ok=%v err=%v want %s", in, p.When, ok, err, want)
		}
	}
	// Saturday: weekdays jump to Monday.
	sat := time.Date(2026, 12, 19, 10, 0, 0, 0, loc)
	p, _, _ := Parse("días hábiles salir", sat, loc)
	if got := p.When.Format("2006-01-02 15:04"); got != "2026-12-21 09:00" {
		t.Errorf("sábado días hábiles=%s want 2026-12-21 09:00", got)
	}
	// Late night: esta noche still tonight (+1h), esta tarde is past.
	night := time.Date(2026, 12, 18, 21, 30, 0, 0, loc)
	p, ok, err := Parse("esta noche llamar", night, loc)
	if !ok || err != nil || p.When.Format("15:04") != "22:30" {
		t.Errorf("esta noche 21:30: %v ok=%v err=%v", p.When, ok, err)
	}
	if _, ok, err := Parse("esta tarde llamar", night, loc); !ok || !errors.Is(err, ErrPast) {
		t.Errorf("esta tarde 21:30: ok=%v err=%v want ErrPast", ok, err)
	}
	late := time.Date(2026, 12, 18, 23, 30, 0, 0, loc)
	if _, ok, err := Parse("hoy llamar", late, loc); !ok || !errors.Is(err, ErrPast) {
		t.Errorf("hoy 23:30: ok=%v err=%v want ErrPast", ok, err)
	}
	// Monthly 31 skips February; monthly 29 skips non-leap February.
	jan31 := time.Date(2026, 1, 31, 10, 0, 0, 0, loc)
	p, _, _ = Parse("el 31 de cada mes a las 9 pagar", jan31, loc)
	if got := p.When.Format("2006-01-02"); got != "2026-03-31" {
		t.Errorf("mensual 31=%s want 2026-03-31", got)
	}
	jan30 := time.Date(2027, 1, 30, 10, 0, 0, 0, loc)
	p, _, _ = Parse("el 29 de cada mes pagar", jan30, loc)
	if got := p.When.Format("2006-01-02"); got != "2027-03-29" {
		t.Errorf("mensual 29=%s want 2027-03-29", got)
	}
	// Relative times round UP to the minute, never early.
	withSec := time.Date(2026, 12, 15, 6, 0, 45, 0, loc)
	p, _, _ = Parse("en 20 minutos llamar", withSec, loc)
	if got := p.When.Format("15:04:05"); got != "06:21:00" {
		t.Errorf("en 20m con segundos=%s want 06:21:00", got)
	}
	p, _, _ = Parse("en 30 segundos llamar", withSec, loc)
	if got := p.When.Format("15:04:05"); got != "06:02:00" { // 06:01:15, ceil
		t.Errorf("en 30s=%s want 06:02:00", got)
	}
}

func TestParseTimezoneAnchoring(t *testing.T) {
	loc := bogota(t)
	// now given in UTC, phrase anchored to Bogotá.
	nowUTC := time.Date(2026, 12, 15, 11, 0, 0, 0, time.UTC)
	p, ok, err := Parse("mañana a las 7 llamar", nowUTC, loc)
	if !ok || err != nil {
		t.Fatal(ok, err)
	}
	if p.When.Location() != loc || p.When.Format("2006-01-02 15:04 -07:00") != "2026-12-16 07:00 -05:00" {
		t.Fatalf("anclaje Bogotá: %v", p.When)
	}
	// DST: New York springs forward 2026-03-08; tomorrow 07:00 is EDT.
	ny, err := time.LoadLocation("America/New_York")
	if err != nil {
		t.Fatal(err)
	}
	before := time.Date(2026, 3, 7, 12, 0, 0, 0, ny)
	p, _, _ = Parse("tomorrow at 7 call", before, ny)
	if got := p.When.Format("2006-01-02 15:04 -07:00"); got != "2026-03-08 07:00 -04:00" {
		t.Fatalf("DST NY: %s want 2026-03-08 07:00 -04:00", got)
	}
}

func TestParseInvalidAndNotTemporal(t *testing.T) {
	loc := bogota(t)
	now := tueMorning(loc)
	for _, in := range []string{
		"a las 25 llamar", "a las 7:99 llamar", "el 32 de cada mes pagar",
		"en 0 minutos llamar", "cada 2 minutos revisar",
		"el 31 de febrero de 2027 viajar", "mañana a las 13 pm llamar",
		"cada 2 meses pagar",
	} {
		if _, ok, err := Parse(in, now, loc); !ok || !errors.Is(err, ErrInvalid) {
			t.Errorf("%q: ok=%v err=%v want ErrInvalid", in, ok, err)
		}
	}
	for _, in := range []string{
		"hoy a las 5 llamar", "esta noche a las 5 de la mañana llamar",
		"el 10 de diciembre de 2026 viajar",
	} {
		if _, ok, err := Parse(in, now, loc); !ok || !errors.Is(err, ErrPast) {
			t.Errorf("%q: ok=%v err=%v want ErrPast", in, ok, err)
		}
	}
	for _, in := range []string{
		"comprar café", "el viernes pasado fui a la finca",
		"mi diario de campo", "la mañana está bonita", "good morning", "",
	} {
		if _, ok, err := Parse(in, now, loc); ok || err != nil {
			t.Errorf("%q: ok=%v err=%v want no temporal", in, ok, err)
		}
	}
}

func TestAddToScheduleAndNextAfter(t *testing.T) {
	loc := bogota(t)
	now := tueMorning(loc)
	dir := t.TempDir()
	store := &schedule.Store{
		Path:    filepath.Join(dir, "schedule.json"),
		LogPath: filepath.Join(dir, "schedule.log.jsonl"), Loc: loc,
	}
	p, _, _ := Parse("mañana a las 7 llamar a Juan", now, loc)
	job, err := p.AddToSchedule(store, "", "", now)
	if err != nil {
		t.Fatal(err)
	}
	if job.Spec != "once:2026-12-16 07:00" || job.Payload != "llamar a Juan" ||
		job.Action != schedule.ActionMessage || !job.NextRun.Equal(p.When) {
		t.Fatalf("job=%+v", job)
	}
	p, _, _ = Parse("todos los lunes a las 7 revisar el lote", now, loc)
	job, err = p.AddToSchedule(store, schedule.ActionMessage, "", now)
	if err != nil || job.Spec != "cron:0 7 * * 1" {
		t.Fatalf("weekly job=%+v err=%v", job, err)
	}
	if _, err := p.AddToSchedule(nil, "", "", now); err == nil {
		t.Fatal("store nil debió fallar")
	}
	empty, _, _ := Parse("mañana a las 7", now, loc)
	if _, err := empty.AddToSchedule(store, "", "", now); err == nil {
		t.Fatal("sin texto debió fallar en schedule")
	}

	// NextAfter per kind.
	daily, _, _ := Parse("todos los días a las 7 salir", now, loc)
	if next, ok := daily.NextAfter(time.Date(2026, 12, 15, 7, 0, 0, 0, loc)); !ok ||
		next.Format("2006-01-02") != "2026-12-16" {
		t.Errorf("daily NextAfter=%v %v", next, ok)
	}
	weekly, _, _ := Parse("todos los lunes a las 7 salir", now, loc)
	if next, _ := weekly.NextAfter(weekly.When); next.Format("2006-01-02") != "2026-12-28" {
		t.Errorf("weekly NextAfter=%v want 2026-12-28", next)
	}
	monthly, _, _ := Parse("el 15 de cada mes pagar", now, loc)
	if next, _ := monthly.NextAfter(monthly.When); next.Format("2006-01-02") != "2027-01-15" {
		t.Errorf("monthly NextAfter=%v want 2027-01-15", next)
	}
	weekdays, _, _ := Parse("días hábiles a las 7 salir", now, loc)
	fri := time.Date(2026, 12, 18, 8, 0, 0, 0, loc)
	if next, _ := weekdays.NextAfter(fri); next.Format("2006-01-02") != "2026-12-21" {
		t.Errorf("weekdays NextAfter=%v want lunes 2026-12-21", next)
	}
	interval, _, _ := Parse("cada 2 horas revisar", now, loc)
	if next, _ := interval.NextAfter(now.Add(5 * time.Hour)); !next.Equal(now.Add(6 * time.Hour)) {
		t.Errorf("interval NextAfter=%v want +6h", next)
	}
	once, _, _ := Parse("mañana a las 7 llamar", now, loc)
	if _, ok := once.NextAfter(once.When); ok {
		t.Error("once NextAfter tras su hora debió ser false")
	}
}
