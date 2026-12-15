package remind

import (
	"fmt"
	"strings"
	"time"

	"github.com/iglm/chase/internal/schedule"
)

// SummaryOptions tunes MorningSummary. The zero value is Spanish, no
// weather line, and the standard cap of 5 overdue items.
type SummaryOptions struct {
	Lang       string // "es" (default) or "en"
	Weather    string // optional pre-rendered weather line, shown verbatim (one line)
	MaxOverdue int    // overdue cap; <=0 means 5, and 5 is also the hard maximum
}

// MaxOverdueShown is the hard cap on overdue items in the summary:
// the morning message stays a glance, not a backlog dump.
const MaxOverdueShown = 5

var (
	weekdayES = []string{"domingo", "lunes", "martes", "miércoles", "jueves", "viernes", "sábado"}
	monthES   = []string{"", "enero", "febrero", "marzo", "abril", "mayo", "junio",
		"julio", "agosto", "septiembre", "octubre", "noviembre", "diciembre"}
)

// MorningSummary renders the deterministic morning template — no model,
// same input, same output:
//
//	☀️ Buenos días — martes 15 de diciembre de 2026
//	🌦️ Clima: soleado, 24 °C            (only when Weather is given)
//	📌 Hoy (2):
//	• 07:00 llamar a Juan
//	• 17:00 revisar el lote
//	⚠️ Vencidos (mostrando 5 de 8):
//	• 2026-12-10 09:00 pagar la factura
//	• … y 3 más
//
// "Hoy" is today's calendar day in loc, sorted by time (an item whose
// hour already passed today stays under Hoy); "vencidos" are items
// from before today, oldest first, capped at MaxOverdueShown. Done
// reminders and future days are excluded. Reminder text and weather
// are collapsed to one line each so they cannot break the template.
func MorningSummary(reminders []Reminder, now time.Time, loc *time.Location, opts SummaryOptions) string {
	if loc == nil {
		loc = now.Location()
	}
	now = now.In(loc)
	en := opts.Lang == "en"
	maxOverdue := opts.MaxOverdue
	if maxOverdue <= 0 || maxOverdue > MaxOverdueShown {
		maxOverdue = MaxOverdueShown
	}
	today := startOfDay(now, loc)
	tomorrow := today.AddDate(0, 0, 1)
	var dueToday, overdue []Reminder
	for _, r := range reminders {
		if r.Done || r.When.IsZero() {
			continue
		}
		when := r.When.In(loc)
		switch {
		case !when.Before(today) && when.Before(tomorrow):
			dueToday = append(dueToday, r)
		case when.Before(today):
			overdue = append(overdue, r)
		}
	}
	sortReminders(dueToday)
	sortReminders(overdue)

	var b strings.Builder
	if en {
		fmt.Fprintf(&b, "☀️ Good morning — %s, %s %d, %d\n",
			now.Weekday(), now.Month(), now.Day(), now.Year())
	} else {
		fmt.Fprintf(&b, "☀️ Buenos días — %s %d de %s de %d\n",
			weekdayES[now.Weekday()], now.Day(), monthES[now.Month()], now.Year())
	}
	if weather := oneLine(opts.Weather); weather != "" {
		label := "Clima"
		if en {
			label = "Weather"
		}
		fmt.Fprintf(&b, "🌦️ %s: %s\n", label, weather)
	}
	if len(dueToday) == 0 {
		if en {
			b.WriteString("📌 Nothing scheduled for today.\n")
		} else {
			b.WriteString("📌 Hoy no tienes recordatorios.\n")
		}
	} else {
		label := "Hoy"
		if en {
			label = "Today"
		}
		fmt.Fprintf(&b, "📌 %s (%d):\n", label, len(dueToday))
		for _, r := range dueToday {
			fmt.Fprintf(&b, "• %s %s\n", r.When.In(loc).Format("15:04"), summaryText(r, en))
		}
	}
	if len(overdue) > 0 {
		shown := overdue
		if len(shown) > maxOverdue {
			shown = shown[:maxOverdue]
		}
		if en {
			fmt.Fprintf(&b, "⚠️ Overdue (showing %d of %d):\n", len(shown), len(overdue))
		} else {
			fmt.Fprintf(&b, "⚠️ Vencidos (mostrando %d de %d):\n", len(shown), len(overdue))
		}
		for _, r := range shown {
			fmt.Fprintf(&b, "• %s %s\n", r.When.In(loc).Format("2006-01-02 15:04"), summaryText(r, en))
		}
		if rest := len(overdue) - len(shown); rest > 0 {
			if en {
				fmt.Fprintf(&b, "• … and %d more\n", rest)
			} else {
				fmt.Fprintf(&b, "• … y %d más\n", rest)
			}
		}
	}
	return strings.TrimRight(b.String(), "\n")
}

func summaryText(r Reminder, en bool) string {
	if text := oneLine(r.Text); text != "" {
		return text
	}
	if en {
		return "(no text)"
	}
	return "(sin texto)"
}

// MorningSummaryFromJobs is MorningSummary over schedule jobs (e.g.
// schedule.Store.List): enabled jobs only, NextRun as the instant.
// A recurring job appears on the day of its next run; a job whose
// next run is in the past counts as overdue.
func MorningSummaryFromJobs(jobs []schedule.Job, now time.Time, loc *time.Location, opts SummaryOptions) string {
	return MorningSummary(RemindersFromJobs(jobs), now, loc, opts)
}
