package remind

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/iglm/chase/internal/schedule"
)

// DefaultEventDuration is the calendar block given to a reminder:
// reminders are instants, but calendar clients want an end.
const DefaultEventDuration = 30 * time.Minute

// ExportICS renders reminders as an RFC 5545 iCalendar (.ics) string
// any calendar app can import. Instants are written in UTC (DTSTART
// …Z), so no VTIMEZONE block is needed and the instant is exact in
// every timezone; recurrence becomes an RRULE derived from Kind/Spec
// (daily, weekly BYDAY, monthly BYMONTHDAY, weekdays MO–FR, yearly,
// interval). Done and zero-time reminders are skipped, events are
// sorted by start, lines are CRLF-terminated and folded at 75 octets
// without splitting a UTF-8 rune, and text is escaped per RFC 5545.
// `now` is the DTSTAMP clock, supplied by the caller for determinism.
func ExportICS(reminders []Reminder, now time.Time) string {
	events := make([]Reminder, 0, len(reminders))
	for _, r := range reminders {
		if r.Done || r.When.IsZero() {
			continue
		}
		events = append(events, r)
	}
	sortReminders(events)

	var b strings.Builder
	writeLine := func(line string) {
		b.WriteString(foldICSLine(line))
		b.WriteString("\r\n")
	}
	writeLine("BEGIN:VCALENDAR")
	writeLine("VERSION:2.0")
	writeLine("PRODID:-//Chase//Remind//ES")
	writeLine("CALSCALE:GREGORIAN")
	writeLine("METHOD:PUBLISH")
	stamp := now.UTC().Format("20060102T150405Z")
	for _, r := range events {
		writeLine("BEGIN:VEVENT")
		writeLine("UID:" + icsUID(r))
		writeLine("DTSTAMP:" + stamp)
		writeLine("DTSTART:" + r.When.UTC().Format("20060102T150405Z"))
		writeLine("DTEND:" + r.When.Add(DefaultEventDuration).UTC().Format("20060102T150405Z"))
		if rule := rruleFor(r); rule != "" {
			writeLine("RRULE:" + rule)
		}
		summary := oneLine(r.Text)
		if summary == "" {
			summary = "Recordatorio"
		}
		writeLine("SUMMARY:" + escapeICS(summary))
		if desc := icsDescription(r); desc != "" {
			writeLine("DESCRIPTION:" + escapeICS(desc))
		}
		writeLine("BEGIN:VALARM")
		writeLine("TRIGGER:PT0M")
		writeLine("ACTION:DISPLAY")
		writeLine("DESCRIPTION:" + escapeICS(summary))
		writeLine("END:VALARM")
		writeLine("END:VEVENT")
	}
	writeLine("END:VCALENDAR")
	return b.String()
}

// ExportICSFromJobs is ExportICS over schedule jobs: enabled jobs
// only, with recurrence read back from each job's canonical spec.
func ExportICSFromJobs(jobs []schedule.Job, now time.Time) string {
	return ExportICS(RemindersFromJobs(jobs), now)
}

func icsUID(r Reminder) string {
	id := r.JobID
	if id == "" {
		id = r.ID
	}
	if id != "" {
		return sanitizeUID(id) + "@chase"
	}
	sum := sha256.Sum256([]byte(strings.Join([]string{
		r.ChatID, r.Text, r.When.UTC().Format(time.RFC3339), r.Spec,
	}, "|")))
	return "remind-" + hex.EncodeToString(sum[:8]) + "@chase"
}

func sanitizeUID(id string) string {
	var b strings.Builder
	for _, r := range id {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9',
			r == '-', r == '_', r == '.':
			b.WriteRune(r)
		default:
			b.WriteByte('-')
		}
	}
	if b.Len() == 0 {
		return "remind"
	}
	return b.String()
}

func icsDescription(r Reminder) string {
	var parts []string
	if r.Spec != "" {
		parts = append(parts, "Chase: "+r.Spec)
	}
	if r.JobID != "" {
		parts = append(parts, "Trabajo: "+r.JobID)
	}
	if r.Snoozes > 0 {
		parts = append(parts, fmt.Sprintf("Pospuesto %d vez/veces", r.Snoozes))
	}
	return strings.Join(parts, "\n")
}

var byDay = []string{"SU", "MO", "TU", "WE", "TH", "FR", "SA"}

// rruleFor derives the RRULE from Kind, falling back to the canonical
// schedule spec (cron fields) when Kind was not carried along.
func rruleFor(r Reminder) string {
	kind := r.Kind
	if kind == "" {
		kind = kindFromCron(r.Spec)
		if strings.HasPrefix(r.Spec, "daily:") {
			kind = KindDaily
		} else if strings.HasPrefix(r.Spec, "every:") {
			kind = KindInterval
		}
	}
	// Cron fields, when present, are the ground truth for the day.
	var dom, mon, dow string
	if f := strings.Fields(strings.TrimPrefix(r.Spec, "cron:")); len(f) == 5 {
		dom, mon, dow = f[2], f[3], f[4]
	}
	switch kind {
	case KindDaily:
		return "FREQ=DAILY"
	case KindWeekdays:
		return "FREQ=WEEKLY;BYDAY=MO,TU,WE,TH,FR"
	case KindWeekly:
		day := byDay[r.When.Weekday()]
		if n, err := strconv.Atoi(dow); err == nil && n >= 0 && n <= 7 {
			day = byDay[n%7]
		}
		return "FREQ=WEEKLY;BYDAY=" + day
	case KindMonthly:
		day := r.When.Day()
		if n, err := strconv.Atoi(dom); err == nil {
			day = n
		}
		return fmt.Sprintf("FREQ=MONTHLY;BYMONTHDAY=%d", day)
	case KindYearly:
		day, month := r.When.Day(), int(r.When.Month())
		if n, err := strconv.Atoi(dom); err == nil {
			day = n
		}
		if n, err := strconv.Atoi(mon); err == nil {
			month = n
		}
		return fmt.Sprintf("FREQ=YEARLY;BYMONTH=%d;BYMONTHDAY=%d", month, day)
	case KindInterval:
		if strings.HasPrefix(r.Spec, "every:") {
			if d, err := time.ParseDuration(strings.TrimPrefix(r.Spec, "every:")); err == nil && d > 0 {
				switch {
				case d%(7*24*time.Hour) == 0:
					return fmt.Sprintf("FREQ=WEEKLY;INTERVAL=%d", d/(7*24*time.Hour))
				case d%(24*time.Hour) == 0:
					return fmt.Sprintf("FREQ=DAILY;INTERVAL=%d", d/(24*time.Hour))
				case d%time.Hour == 0:
					return fmt.Sprintf("FREQ=HOURLY;INTERVAL=%d", d/time.Hour)
				case d%time.Minute == 0:
					return fmt.Sprintf("FREQ=MINUTELY;INTERVAL=%d", d/time.Minute)
				}
			}
		}
	}
	return ""
}

// escapeICS escapes a TEXT value per RFC 5545 §3.3.11.
func escapeICS(s string) string {
	r := strings.NewReplacer(
		`\`, `\\`,
		";", `\;`,
		",", `\,`,
		"\r\n", `\n`,
		"\n", `\n`,
		"\r", `\n`,
	)
	return r.Replace(s)
}

// foldICSLine folds a content line at 75 octets (RFC 5545 §3.1):
// continuation lines start with one space, and a multi-byte rune is
// never split across the fold.
func foldICSLine(line string) string {
	if len(line) <= 75 {
		return line
	}
	var out []string
	limit := 75
	for len(line) > limit {
		cut := limit
		for cut > 0 && !isRuneStart(line[cut]) {
			cut--
		}
		out = append(out, line[:cut])
		line = line[cut:]
		limit = 74 // continuation lines spend 1 octet on the space
	}
	out = append(out, line)
	return strings.Join(out, "\r\n ")
}

func isRuneStart(b byte) bool { return b&0xC0 != 0x80 }
