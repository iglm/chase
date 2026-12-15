// Package remind is Chase's deterministic, 0-token reminder layer on
// top of internal/schedule: it turns plain Spanish or English words
// ("en 20 minutos", "mañana a las 7", "el viernes por la tarde",
// "todos los lunes", "el 15 de cada mes", "días hábiles a las 7",
// "esta noche", "tomorrow at 7", "every weekday") into a concrete
// instant plus the exact specWords internal/schedule already accepts,
// so a reminder is just a schedule.Job and inherits its allowlist,
// budget, locking and missed-run rules. No model is ever called.
//
// Around that parser the package keeps the last active reminder per
// chat (so a bare "en media hora", "déjalo para mañana" or "listo"
// can snooze or close it), renders the morning summary from a fixed
// template, and exports reminders as an .ics calendar. Everything is
// anchored to a caller-supplied timezone and a caller-supplied clock:
// Parse never reads time.Now itself, which keeps it deterministic and
// testable with a fixed clock.
//
// Conventions (all deterministic, documented here once):
//   - Minute precision, matching schedule specs. Relative times are
//     rounded UP to the next minute so a reminder never fires early.
//   - No time given: 09:00. Day-part buckets: madrugada 05:00,
//     mañana/morning 09:00, tarde/afternoon 15:00, evening 19:00,
//     noche/night/esta noche/tonight 20:00, mediodía/noon 12:00,
//     medianoche/midnight 00:00.
//   - "a las 7" with no day, a bare bucket ("por la tarde") and a
//     named weekday ("el viernes") mean the NEXT such occurrence.
//   - "hoy a las 7" / "esta noche a las 9" with the time already past
//     is an error (ErrPast), never a silent roll to tomorrow: the day
//     was explicit. With no explicit time, "hoy"/"esta tarde" inside
//     their window mean "in one hour" instead of failing.
//   - "días hábiles"/"weekdays" is Monday–Friday. There is no holiday
//     calendar; public holidays are not skipped.
//   - Monthly day 29–31 skips months that lack the day (the same
//     behaviour as the cron spec it compiles to), never clamps.
package remind

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/iglm/chase/internal/schedule"
)

// Kind classifies a parsed reminder's recurrence.
type Kind string

const (
	KindOnce     Kind = "once"     // one shot: hoy/mañana/viernes/en 20 minutos
	KindDaily    Kind = "daily"    // todos los días / every day
	KindWeekly   Kind = "weekly"   // todos los lunes / every Monday
	KindMonthly  Kind = "monthly"  // el 15 de cada mes
	KindYearly   Kind = "yearly"   // el 15 de diciembre de cada año
	KindWeekdays Kind = "weekdays" // días hábiles, de lunes a viernes
	KindInterval Kind = "interval" // cada 2 horas / every 30 minutes
)

// ErrPast marks an explicitly dated reminder whose instant is already
// past ("hoy a las 7" said at 10:00). Callers should ask, not guess.
var ErrPast = errors.New("remind: esa hora ya pasó")

// ErrInvalid marks a recognised temporal phrase with impossible values
// ("a las 25", "el 32 de cada mes", "en 0 minutos").
var ErrInvalid = errors.New("remind: hora o fecha inválida")

// ErrNoActive marks a snooze/done reply for a chat with no active
// reminder to apply it to.
var ErrNoActive = errors.New("remind: no hay recordatorio activo en este chat")

// Default hours for phrases without an explicit clock.
const (
	DefaultHour   = 9  // mañana / el viernes / el 15 de cada mes, no time said
	MorningHour   = 9  // por la mañana / in the morning
	AfternoonHour = 15 // por la tarde / in the afternoon
	EveningHour   = 19 // in the evening
	NightHour     = 20 // esta noche / tonight / por la noche
)

// Parsed is one temporal phrase resolved against a fixed clock.
type Parsed struct {
	When      time.Time     // next occurrence, in the location given to Parse
	Kind      Kind          // recurrence class
	Text      string        // message with the temporal phrase and verb removed
	Lang      string        // "es", "en", or "" when the phrase had no language cue
	Spec      string        // canonical internal/schedule spec (once:/daily:/cron:/every:)
	SpecWords string        // words schedule.ParseSpec / Store.Add accept for Spec
	Weekday   time.Weekday  // KindWeekly only
	MonthDay  int           // KindMonthly / KindYearly only
	Month     time.Month    // KindYearly only
	Interval  time.Duration // KindInterval only
}

// Reminder is one concrete reminder: what summary, .ics export and the
// per-chat active store work with. It mirrors schedule.Job's fields
// that matter here; use ReminderFromJob to convert.
type Reminder struct {
	ID      string    `json:"id,omitempty"`      // schedule.Job ID when known
	ChatID  string    `json:"chat_id,omitempty"` // owning chat, for the active store
	Text    string    `json:"text"`              // what to remind
	When    time.Time `json:"when"`              // next (or snoozed) instant
	Kind    Kind      `json:"kind,omitempty"`    // recurrence, "" means once
	Spec    string    `json:"spec,omitempty"`    // canonical schedule spec, if any
	JobID   string    `json:"job_id,omitempty"`  // schedule.Job ID, if scheduled
	Done    bool      `json:"done,omitempty"`    // closed; excluded from summary/.ics
	Snoozes int       `json:"snoozes,omitempty"` // how many times it was postponed
	Created time.Time `json:"created,omitempty"` // when it became active
	Updated time.Time `json:"updated,omitempty"` // last snooze/state change
}

// Reminder builds the Reminder for this parse in a chat.
func (p Parsed) Reminder(chatID string) Reminder {
	return Reminder{
		ChatID: chatID, Text: p.Text, When: p.When,
		Kind: p.Kind, Spec: p.Spec,
	}
}

// ReminderFromJob converts a schedule.Job. The job's NextRun is the
// reminder instant; Payload is the text; a disabled job is Done.
func ReminderFromJob(j schedule.Job) Reminder {
	kind := KindOnce
	switch {
	case strings.HasPrefix(j.Spec, "daily:"):
		kind = KindDaily
	case strings.HasPrefix(j.Spec, "every:"):
		kind = KindInterval
	case strings.HasPrefix(j.Spec, "cron:"):
		kind = kindFromCron(j.Spec)
	}
	return Reminder{
		ID: j.ID, JobID: j.ID, Text: j.Payload, When: j.NextRun,
		Kind: kind, Spec: j.Spec, Done: !j.Enabled, Created: j.Created,
	}
}

// RemindersFromJobs converts a job list (e.g. schedule.Store.List).
func RemindersFromJobs(jobs []schedule.Job) []Reminder {
	out := make([]Reminder, 0, len(jobs))
	for _, j := range jobs {
		out = append(out, ReminderFromJob(j))
	}
	return out
}

func kindFromCron(spec string) Kind {
	f := strings.Fields(strings.TrimPrefix(spec, "cron:"))
	if len(f) != 5 {
		return KindOnce
	}
	// cron: min hour dom mon dow
	switch {
	case f[4] == "1-5":
		return KindWeekdays
	case f[2] != "*" && f[3] != "*":
		return KindYearly
	case f[2] != "*":
		return KindMonthly
	case f[4] != "*":
		return KindWeekly
	default:
		return KindDaily
	}
}

// AddToSchedule stores this reminder through the existing scheduler:
// the parsed SpecWords go to schedule.Store.Add unchanged, so the
// action allowlist, payload validation, 50-job cap and file locking
// all apply exactly as for any other job. An empty action means
// schedule.ActionMessage; an empty payload means the parsed Text.
// Note schedule rejects interval jobs under 5 minutes; Parse already
// refuses those, and one-shot "en 2 minutos" is unaffected.
func (p Parsed) AddToSchedule(store *schedule.Store, action, payload string, now time.Time) (schedule.Job, error) {
	if store == nil {
		return schedule.Job{}, fmt.Errorf("remind: falta el schedule.Store")
	}
	if p.SpecWords == "" {
		return schedule.Job{}, fmt.Errorf("%w: recordatorio sin horario", ErrInvalid)
	}
	if strings.TrimSpace(action) == "" {
		action = schedule.ActionMessage
	}
	if strings.TrimSpace(payload) == "" {
		payload = p.Text
	}
	return store.Add(p.SpecWords, action, payload, now)
}

// NextAfter recomputes the occurrence strictly after `after` for a
// recurring parse, using When's clock and location as the anchor. For
// KindOnce it returns When only while it is still in the future.
func (p Parsed) NextAfter(after time.Time) (time.Time, bool) {
	loc := p.When.Location()
	after = after.In(loc)
	h, m := p.When.Hour(), p.When.Minute()
	switch p.Kind {
	case KindOnce, "":
		if p.When.After(after) {
			return p.When, true
		}
		return time.Time{}, false
	case KindInterval:
		if p.Interval <= 0 {
			return time.Time{}, false
		}
		if !p.When.After(after) {
			k := after.Sub(p.When)/p.Interval + 1
			return p.When.Add(k * p.Interval), true
		}
		return p.When, true
	case KindDaily:
		return nextDaily(after, h, m, loc), true
	case KindWeekdays:
		return nextWeekdays(after, h, m, loc), true
	case KindWeekly:
		return nextWeekday(after, p.Weekday, h, m, loc), true
	case KindMonthly:
		return nextMonthly(after, p.MonthDay, h, m, loc), true
	case KindYearly:
		return nextYearly(after, p.Month, p.MonthDay, h, m, loc), true
	}
	return time.Time{}, false
}

// --- calendar helpers (all in loc, minute precision) -----------------

func at(day time.Time, hour, min int, loc *time.Location) time.Time {
	return time.Date(day.Year(), day.Month(), day.Day(), hour, min, 0, 0, loc)
}

func startOfDay(t time.Time, loc *time.Location) time.Time {
	t = t.In(loc)
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, loc)
}

// ceilMinute rounds up to the next whole minute (never earlier than
// asked); an already-exact minute is unchanged.
func ceilMinute(t time.Time) time.Time {
	tr := t.Truncate(time.Minute)
	if tr.Equal(t) {
		return t
	}
	return tr.Add(time.Minute)
}

func nextDaily(after time.Time, h, m int, loc *time.Location) time.Time {
	next := at(after, h, m, loc)
	if !next.After(after) {
		next = next.AddDate(0, 0, 1)
	}
	return next
}

func isWeekday(d time.Weekday) bool { return d >= time.Monday && d <= time.Friday }

func nextWeekdays(after time.Time, h, m int, loc *time.Location) time.Time {
	next := at(after, h, m, loc)
	for !next.After(after) || !isWeekday(next.Weekday()) {
		next = next.AddDate(0, 0, 1)
	}
	return next
}

func nextWeekday(after time.Time, wd time.Weekday, h, m int, loc *time.Location) time.Time {
	next := at(after, h, m, loc)
	for next.Weekday() != wd || !next.After(after) {
		next = next.AddDate(0, 0, 1)
	}
	return next
}

func daysIn(year int, month time.Month) int {
	return time.Date(year, month+1, 0, 0, 0, 0, 0, time.UTC).Day()
}

// nextMonthly skips months lacking the day, like the cron spec.
func nextMonthly(after time.Time, day, h, m int, loc *time.Location) time.Time {
	for i := 0; i < 24; i++ {
		base := time.Date(after.Year(), after.Month()+time.Month(i), 1, 0, 0, 0, 0, loc)
		if day > daysIn(base.Year(), base.Month()) {
			continue
		}
		next := time.Date(base.Year(), base.Month(), day, h, m, 0, 0, loc)
		if next.After(after) {
			return next
		}
	}
	return after.AddDate(0, 1, 0) // unreachable for day 1..31
}

func nextYearly(after time.Time, month time.Month, day, h, m int, loc *time.Location) time.Time {
	for i := 0; i < 9; i++ {
		year := after.Year() + i
		if day > daysIn(year, month) {
			continue // 29 Feb: leap years only
		}
		next := time.Date(year, month, day, h, m, 0, 0, loc)
		if next.After(after) {
			return next
		}
	}
	return after.AddDate(1, 0, 0) // unreachable for a valid month/day
}

// specFor builds the canonical schedule spec and the specWords that
// schedule.ParseSpec accepts for it. They are kept in lockstep and
// verified against schedule in the tests.
func specFor(kind Kind, when time.Time, weekday time.Weekday, monthDay int, month time.Month, interval time.Duration) (spec, words string) {
	h, m := when.Hour(), when.Minute()
	switch kind {
	case KindDaily:
		hm := fmt.Sprintf("%02d:%02d", h, m)
		return "daily:" + hm, "diario " + hm
	case KindWeekly:
		expr := fmt.Sprintf("%d %d * * %d", m, h, int(weekday))
		return "cron:" + expr, "cron " + expr
	case KindWeekdays:
		expr := fmt.Sprintf("%d %d * * 1-5", m, h)
		return "cron:" + expr, "cron " + expr
	case KindMonthly:
		expr := fmt.Sprintf("%d %d %d * *", m, h, monthDay)
		return "cron:" + expr, "cron " + expr
	case KindYearly:
		expr := fmt.Sprintf("%d %d %d %d *", m, h, monthDay, int(month))
		return "cron:" + expr, "cron " + expr
	case KindInterval:
		return "every:" + interval.String(), "cada " + interval.String()
	default: // once
		stamp := when.Format("2006-01-02 15:04")
		return "once:" + stamp, "once " + stamp
	}
}

// oneLine collapses whitespace (including newlines) for templates and
// calendar fields, so user text can never break the layout.
func oneLine(s string) string {
	return strings.Join(strings.Fields(s), " ")
}
