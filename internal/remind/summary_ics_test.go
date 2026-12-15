package remind

import (
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/iglm/chase/internal/schedule"
)

func TestMorningSummaryTemplate(t *testing.T) {
	loc := bogota(t)
	now := time.Date(2026, 12, 15, 6, 0, 0, 0, loc) // Tuesday
	at := func(day, h, m int) time.Time {
		return time.Date(2026, 12, day, h, m, 0, 0, loc)
	}
	reminders := []Reminder{
		{Text: "revisar el lote", When: at(15, 17, 0)},
		{Text: "llamar a Juan", When: at(15, 7, 0)},
		{Text: "temprano ya pasó hoy", When: at(15, 5, 0)}, // hoy, no vencido
		{Text: "mañana no va", When: at(16, 7, 0)},
		{Text: "hecho no va", When: at(15, 8, 0), Done: true},
		{Text: "con\nsalto de línea", When: at(15, 9, 0)},
	}
	// 8 vencidos: solo se muestran los 5 más viejos.
	for i := 0; i < 8; i++ {
		reminders = append(reminders, Reminder{
			Text: "vencido " + string(rune('a'+i)), When: at(7+i, 9, 0),
		})
	}
	got := MorningSummary(reminders, now, loc, SummaryOptions{Weather: "soleado,\n24 °C"})
	want := "☀️ Buenos días — martes 15 de diciembre de 2026\n" +
		"🌦️ Clima: soleado, 24 °C\n" +
		"📌 Hoy (4):\n" +
		"• 05:00 temprano ya pasó hoy\n" +
		"• 07:00 llamar a Juan\n" +
		"• 09:00 con salto de línea\n" +
		"• 17:00 revisar el lote\n" +
		"⚠️ Vencidos (mostrando 5 de 8):\n" +
		"• 2026-12-07 09:00 vencido a\n" +
		"• 2026-12-08 09:00 vencido b\n" +
		"• 2026-12-09 09:00 vencido c\n" +
		"• 2026-12-10 09:00 vencido d\n" +
		"• 2026-12-11 09:00 vencido e\n" +
		"• … y 3 más"
	if got != want {
		t.Fatalf("resumen:\n%s\n--- want:\n%s", got, want)
	}
	// Deterministic: same input, same output, input order irrelevant.
	rev := make([]Reminder, len(reminders))
	for i, r := range reminders {
		rev[len(reminders)-1-i] = r
	}
	if again := MorningSummary(rev, now, loc, SummaryOptions{Weather: "soleado, 24 °C"}); again != want {
		t.Fatalf("no determinista:\n%s", again)
	}
}

func TestMorningSummaryVariants(t *testing.T) {
	loc := bogota(t)
	now := tueMorning(loc)
	empty := MorningSummary(nil, now, loc, SummaryOptions{})
	if empty != "☀️ Buenos días — martes 15 de diciembre de 2026\n📌 Hoy no tienes recordatorios." {
		t.Fatalf("vacío:\n%s", empty)
	}
	en := MorningSummary(nil, now, loc, SummaryOptions{Lang: "en", Weather: "sunny 24C"})
	if en != "☀️ Good morning — Tuesday, December 15, 2026\n🌦️ Weather: sunny 24C\n📌 Nothing scheduled for today." {
		t.Fatalf("en:\n%s", en)
	}
	// MaxOverdue above the cap is clamped to 5; below is honoured.
	var overdue []Reminder
	for i := 0; i < 7; i++ {
		overdue = append(overdue, Reminder{Text: "v",
			When: time.Date(2026, 12, 1+i, 9, 0, 0, 0, loc)})
	}
	clamped := MorningSummary(overdue, now, loc, SummaryOptions{MaxOverdue: 99})
	if !strings.Contains(clamped, "mostrando 5 de 7") {
		t.Fatalf("tope 5:\n%s", clamped)
	}
	two := MorningSummary(overdue, now, loc, SummaryOptions{MaxOverdue: 2})
	if !strings.Contains(two, "mostrando 2 de 7") || !strings.Contains(two, "… y 5 más") {
		t.Fatalf("tope 2:\n%s", two)
	}
	// From jobs: disabled excluded, NextRun is the instant.
	jobs := []schedule.Job{
		{ID: "CRON-1", Spec: "daily:07:00", Payload: "pastilla", Enabled: true,
			NextRun: time.Date(2026, 12, 15, 7, 0, 0, 0, loc)},
		{ID: "CRON-2", Spec: "once:2026-12-15 08:00", Payload: "apagado", Enabled: false,
			NextRun: time.Date(2026, 12, 15, 8, 0, 0, 0, loc)},
		{ID: "CRON-3", Spec: "once:2026-12-14 08:00", Payload: "atrasado", Enabled: true,
			NextRun: time.Date(2026, 12, 14, 8, 0, 0, 0, loc)},
	}
	fromJobs := MorningSummaryFromJobs(jobs, now, loc, SummaryOptions{})
	if !strings.Contains(fromJobs, "• 07:00 pastilla") ||
		!strings.Contains(fromJobs, "2026-12-14 08:00 atrasado") ||
		strings.Contains(fromJobs, "apagado") {
		t.Fatalf("desde jobs:\n%s", fromJobs)
	}
}

func TestExportICS(t *testing.T) {
	loc := bogota(t)
	now := tueMorning(loc)
	reminders := []Reminder{
		{ID: "CRON-ABC123", JobID: "CRON-ABC123", Text: "llamar a Juan, María; revisar \\ lote",
			When: time.Date(2026, 12, 16, 7, 0, 0, 0, loc), Kind: KindOnce,
			Spec: "once:2026-12-16 07:00"},
		{Text: "revisar los lunes", When: time.Date(2026, 12, 21, 7, 0, 0, 0, loc),
			Kind: KindWeekly, Spec: "cron:0 7 * * 1"},
		{Text: "pagar el 15", When: time.Date(2026, 12, 15, 9, 0, 0, 0, loc),
			Kind: KindMonthly, Spec: "cron:0 9 15 * *"},
		{Text: "salir hábiles", When: time.Date(2026, 12, 15, 7, 0, 0, 0, loc),
			Kind: KindWeekdays, Spec: "cron:0 7 * * 1-5"},
		{Text: "pastilla", When: time.Date(2026, 12, 15, 7, 0, 0, 0, loc),
			Kind: KindDaily, Spec: "daily:07:00"},
		{Text: "cumpleaños", When: time.Date(2026, 12, 20, 9, 0, 0, 0, loc),
			Kind: KindYearly, Spec: "cron:0 9 20 12 *"},
		{Text: "cada dos horas", When: time.Date(2026, 12, 15, 8, 0, 0, 0, loc),
			Kind: KindInterval, Spec: "every:2h0m0s"},
		{Text: "hecho no va", When: now, Done: true},
	}
	ics := ExportICS(reminders, now)
	for _, want := range []string{
		"BEGIN:VCALENDAR\r\n", "VERSION:2.0\r\n", "PRODID:-//Chase//Remind//ES\r\n",
		"UID:CRON-ABC123@chase\r\n",
		"DTSTAMP:20261215T110000Z\r\n", // 06:00 Bogotá = 11:00 UTC
		"DTSTART:20261216T120000Z\r\n", // 07:00 Bogotá = 12:00 UTC
		"DTEND:20261216T123000Z\r\n",   // +30m
		`SUMMARY:llamar a Juan\, María\; revisar \\ lote` + "\r\n",
		"RRULE:FREQ=WEEKLY;BYDAY=MO\r\n",
		"RRULE:FREQ=MONTHLY;BYMONTHDAY=15\r\n",
		"RRULE:FREQ=WEEKLY;BYDAY=MO,TU,WE,TH,FR\r\n",
		"RRULE:FREQ=DAILY\r\n",
		"RRULE:FREQ=YEARLY;BYMONTH=12;BYMONTHDAY=20\r\n",
		"RRULE:FREQ=HOURLY;INTERVAL=2\r\n",
		"BEGIN:VALARM\r\n", "TRIGGER:PT0M\r\n", "END:VCALENDAR\r\n",
	} {
		if !strings.Contains(ics, want) {
			t.Errorf("ICS sin %q:\n%s", want, ics)
		}
	}
	if strings.Contains(ics, "hecho no va") {
		t.Errorf("ICS incluyó un Done:\n%s", ics)
	}
	if n := strings.Count(ics, "BEGIN:VEVENT"); n != 7 {
		t.Errorf("VEVENT=%d want 7", n)
	}
	// No bare LF: every line ending is CRLF.
	if strings.Contains(strings.ReplaceAll(ics, "\r\n", ""), "\n") {
		t.Errorf("ICS con LF suelto:\n%q", ics)
	}
	// Deterministic UID for reminders without an ID.
	if ExportICS(reminders, now) != ics {
		t.Error("ICS no determinista")
	}
	// Empty export is still a valid calendar skeleton.
	empty := ExportICS(nil, now)
	if !strings.HasPrefix(empty, "BEGIN:VCALENDAR\r\n") ||
		!strings.HasSuffix(empty, "END:VCALENDAR\r\n") ||
		strings.Contains(empty, "VEVENT") {
		t.Errorf("ICS vacío:\n%q", empty)
	}
}

func TestExportICSFoldingAndFromJobs(t *testing.T) {
	loc := bogota(t)
	now := tueMorning(loc)
	long := strings.Repeat("revisar el lote de café pergamino seco ", 6) // >75 octets, UTF-8
	ics := ExportICS([]Reminder{{Text: long, When: now.Add(time.Hour)}}, now)
	for _, line := range strings.Split(strings.TrimSuffix(ics, "\r\n"), "\r\n") {
		if len(line) > 75 {
			t.Errorf("línea ICS de %d octetos: %q", len(line), line)
		}
		if !utf8.ValidString(line) {
			t.Errorf("línea ICS parte un rune: %q", line)
		}
	}
	// Unfolding recovers the summary.
	unfolded := strings.ReplaceAll(ics, "\r\n ", "")
	if !strings.Contains(unfolded, "SUMMARY:"+strings.TrimSpace(long)) {
		t.Errorf("SUMMARY no se recupera al desplegar:\n%s", unfolded)
	}
	// From jobs: RRULE read back from the canonical cron spec.
	jobs := []schedule.Job{
		{ID: "CRON-W", Spec: "cron:30 17 * * 5", Payload: "viernes", Enabled: true,
			NextRun: time.Date(2026, 12, 18, 17, 30, 0, 0, loc)},
		{ID: "CRON-OFF", Spec: "daily:07:00", Payload: "apagado", Enabled: false,
			NextRun: now},
	}
	fromJobs := ExportICSFromJobs(jobs, now)
	if !strings.Contains(fromJobs, "RRULE:FREQ=WEEKLY;BYDAY=FR\r\n") ||
		!strings.Contains(fromJobs, "UID:CRON-W@chase\r\n") ||
		strings.Contains(fromJobs, "apagado") {
		t.Errorf("ICS desde jobs:\n%s", fromJobs)
	}
	// ReminderFromJob kind mapping.
	if r := ReminderFromJob(jobs[0]); r.Kind != KindWeekly || r.Text != "viernes" {
		t.Errorf("ReminderFromJob: %+v", r)
	}
}
