package remind

import (
	"encoding/json"
	"fmt"
	"os"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/iglm/chase/internal/statefile"
)

// --- snooze replies ----------------------------------------------------

// SnoozeAction classifies a natural reply to a fired reminder.
type SnoozeAction string

const (
	SnoozeDelay    SnoozeAction = "delay"    // en media hora / in 20 minutes / más tarde
	SnoozeTomorrow SnoozeAction = "tomorrow" // déjalo para mañana / leave it for tomorrow
	SnoozeAt       SnoozeAction = "at"       // esta noche / a las 5 / el viernes
	SnoozeDone     SnoozeAction = "done"     // listo / hecho / done
)

// Snooze is a parsed snooze reply. Until is zero for SnoozeDone.
type Snooze struct {
	Action SnoozeAction
	Until  time.Time     // new instant (minute precision, never early)
	Delay  time.Duration // for SnoozeDelay, Until-now as asked
}

var donePhrases = map[string]bool{
	"listo": true, "lista": true, "hecho": true, "ya esta": true,
	"ya lo hice": true, "ya": true, "terminado": true, "completado": true,
	"listo gracias": true, "hecho gracias": true, "ok": true, "vale": true,
	"done": true, "completed": true, "finished": true, "done thanks": true,
}

var (
	snoozeTomorrowRe = regexp.MustCompile(`\b(?:dejalo|deja|dejar|pasalo|muevelo|leave\s+it|move\s+it|push\s+it)?\s*(?:para\s+|for\s+|to\s+)?(manana|tomorrow)\b`)
	snoozeLaterRe    = regexp.MustCompile(`^(mas\s+tarde|later|en\s+un\s+rato|in\s+a\s+bit)$`)
	snoozeBareRe     = regexp.MustCompile(`^(snooze|posponlo|posponelo|aplazalo|postergalo|posponer|aplazar)$`)
	snoozeForRe      = regexp.MustCompile(`\b(?:snooze|pospon\w*|aplaza\w*|posterga\w*)\s+(?:por\s+|for\s+)?(` + numPat + `)\s*` + unitPat + `\b`)
)

type snoozeParse struct {
	Snooze
	explicitTime bool // tomorrow reply carried its own clock/bucket
}

// parseSnooze is ParseSnooze plus the original instant, used to keep
// the reminder's time of day on a bare "déjalo para mañana".
func parseSnooze(text string, now time.Time, loc *time.Location, original time.Time) (snoozeParse, bool, error) {
	if loc == nil {
		loc = now.Location()
	}
	now = now.In(loc)
	trimmed := strings.Trim(fold(strings.TrimSpace(text)), " .!¡¿?")
	if trimmed == "" {
		return snoozeParse{}, false, nil
	}
	// A stated delay or new time beats a leading "listo," — the user
	// is postponing, not closing. Bare done words close it.
	if snoozeLaterRe.MatchString(trimmed) {
		d := time.Hour
		if strings.Contains(trimmed, "rato") || strings.Contains(trimmed, "bit") {
			d = 30 * time.Minute
		}
		return snoozeParse{Snooze: Snooze{SnoozeDelay, ceilMinute(now.Add(d)), d}}, true, nil
	}
	if snoozeBareRe.MatchString(trimmed) {
		d := 10 * time.Minute
		return snoozeParse{Snooze: Snooze{SnoozeDelay, ceilMinute(now.Add(d)), d}}, true, nil
	}
	if m := snoozeForRe.FindStringSubmatch(trimmed); m != nil {
		n, valid := parseNumber(m[1])
		d, months, validUnit := durationOf(n, m[2])
		if !valid || !validUnit || n < 1 || months > 0 {
			return snoozeParse{}, true, fmt.Errorf("%w: plazo de snooze no válido", ErrInvalid)
		}
		if err := checkRelative(n, d, 0); err != nil {
			return snoozeParse{}, true, err
		}
		return snoozeParse{Snooze: Snooze{SnoozeDelay, ceilMinute(now.Add(d)), d}}, true, nil
	}
	// Tomorrow, optionally with its own clock/bucket ("para mañana a
	// las 7", "tomorrow morning"). Without one, keep the original
	// reminder's time of day (09:00 when there is no original).
	p := newParser(text, now, loc)
	clk, hasClock, err := p.extractClock()
	if err != nil {
		return snoozeParse{}, true, err
	}
	bkt := p.extractBucket()
	if g, s, ok := p.find(snoozeTomorrowRe); ok &&
		p.wordBefore(s) != "la" && p.wordBefore(s) != "esta" && p.wordBefore(s) != "cada" {
		_ = g
		// "tomorrow morning/evening": the day-part is a bare suffix,
		// not an "in the …" bucket phrase.
		if bkt == nil {
			if m := regexp.MustCompile(`\btomorrow\s+(morning|afternoon|evening|night)\b`).FindStringSubmatch(p.folded); m != nil {
				b := buckets[m[1]]
				bkt = &b
			}
		}
		explicit := hasClock || bkt != nil
		h, m := DefaultHour, 0
		if !original.IsZero() {
			o := original.In(loc)
			h, m = o.Hour(), o.Minute()
		}
		if explicit {
			h, m = resolveTime(clk, hasClock, bkt, nil, DefaultHour)
		}
		tomorrow := startOfDay(now, loc).AddDate(0, 0, 1)
		until := at(tomorrow, h, m, loc)
		return snoozeParse{
			Snooze:       Snooze{Action: SnoozeTomorrow, Until: until, Delay: until.Sub(now)},
			explicitTime: explicit,
		}, true, nil
	}
	// Anything else Parse understands as a one-shot future instant:
	// en media hora, esta noche, a las 5, el viernes por la tarde…
	// Recurring phrases ("todos los lunes") are not a snooze.
	if parsed, ok, err := Parse(text, now, loc); err != nil {
		return snoozeParse{}, true, err
	} else if ok && parsed.Kind == KindOnce {
		action := SnoozeAt
		if parsed.When.Sub(now) <= 24*time.Hour && isDelayPhrase(trimmed) {
			action = SnoozeDelay
		}
		return snoozeParse{Snooze: Snooze{
			Action: action, Until: parsed.When, Delay: parsed.When.Sub(now),
		}}, true, nil
	}
	if donePhrases[trimmed] {
		return snoozeParse{Snooze: Snooze{Action: SnoozeDone}}, true, nil
	}
	return snoozeParse{}, false, nil
}

var delayPhraseRe = regexp.MustCompile(`^(?:dentro\s+de|en|in)\s+`)

func isDelayPhrase(folded string) bool { return delayPhraseRe.MatchString(folded) }

// ParseSnooze reads a natural reply to a fired reminder: "en media
// hora", "déjalo para mañana" (09:00 without an original reminder;
// ActiveStore.ApplySnooze keeps the original time of day), "esta
// noche", "más tarde" (+1h), "en un rato" (+30m), bare "snooze" /
// "posponlo" (+10m), or "listo" / "hecho" / "done" to close it.
// Unrecognised text returns ok=false so the caller can route it as a
// normal message; a recognised but impossible phrase returns an error.
func ParseSnooze(text string, now time.Time, loc *time.Location) (Snooze, bool, error) {
	sp, ok, err := parseSnooze(text, now, loc, time.Time{})
	return sp.Snooze, ok, err
}

// --- per-chat active reminder store ------------------------------------

// ActiveStore persists the last active reminder per chat as JSON via
// internal/statefile: cross-process file lock around every
// read-modify-write, atomic rename, 0600, schema_version stamped, and
// a file from a newer Chase fails closed instead of being downgraded.
type ActiveStore struct {
	Path string
	Loc  *time.Location // timezone for snooze phrases; nil = now's
}

// NewActiveStore builds a store at path anchored to loc.
func NewActiveStore(path string, loc *time.Location) *ActiveStore {
	return &ActiveStore{Path: path, Loc: loc}
}

const activeSchemaVersion = 1

type activeEnvelope struct {
	Active map[string]Reminder `json:"active"`
}

func (s *ActiveStore) load() (map[string]Reminder, error) {
	if strings.TrimSpace(s.Path) == "" {
		return nil, fmt.Errorf("remind: ActiveStore sin Path")
	}
	b, err := os.ReadFile(s.Path)
	if os.IsNotExist(err) {
		return map[string]Reminder{}, nil
	}
	if err != nil {
		return nil, err
	}
	if err := statefile.EnsureSupportedSchema(b, activeSchemaVersion); err != nil {
		return nil, fmt.Errorf("remind state: %w", err)
	}
	if _, versioned := statefile.PeekSchemaVersion(b); versioned {
		var env activeEnvelope
		if err := json.Unmarshal(b, &env); err != nil {
			return nil, fmt.Errorf("remind state corrupto: %w", err)
		}
		if env.Active == nil {
			env.Active = map[string]Reminder{}
		}
		return env.Active, nil
	}
	// Legacy bare map, migrated on the next save.
	var legacy map[string]Reminder
	if err := json.Unmarshal(b, &legacy); err != nil {
		return nil, fmt.Errorf("remind state corrupto: %w", err)
	}
	if legacy == nil {
		legacy = map[string]Reminder{}
	}
	return legacy, nil
}

func (s *ActiveStore) save(active map[string]Reminder) error {
	b, err := statefile.MarshalWithSchemaVersion(activeSchemaVersion, activeEnvelope{Active: active})
	if err != nil {
		return err
	}
	return statefile.WriteAtomic(s.Path, append(b, '\n'))
}

func (s *ActiveStore) mutate(fn func(map[string]Reminder) error) error {
	if strings.TrimSpace(s.Path) == "" {
		return fmt.Errorf("remind: ActiveStore sin Path")
	}
	return statefile.WithFileLock(s.Path, 0, 0, func() error {
		active, err := s.load()
		if err != nil {
			return err
		}
		if err := fn(active); err != nil {
			return err
		}
		return s.save(active)
	})
}

// SetActive records r as the chat's last active reminder, replacing
// any previous one for that chat.
func (s *ActiveStore) SetActive(r Reminder) error {
	if strings.TrimSpace(r.ChatID) == "" {
		return fmt.Errorf("%w: recordatorio activo sin chat", ErrInvalid)
	}
	if strings.TrimSpace(r.Text) == "" {
		return fmt.Errorf("%w: recordatorio activo sin texto", ErrInvalid)
	}
	if r.When.IsZero() {
		return fmt.Errorf("%w: recordatorio activo sin hora", ErrInvalid)
	}
	r.Done = false
	if r.Updated.IsZero() {
		r.Updated = r.Created
	}
	return s.mutate(func(active map[string]Reminder) error {
		active[r.ChatID] = r
		return nil
	})
}

// SetActiveParsed is SetActive for a fresh parse, stamping creation
// time and the schedule job ID when the reminder was also scheduled.
func (s *ActiveStore) SetActiveParsed(chatID string, p Parsed, jobID string, now time.Time) (Reminder, error) {
	r := p.Reminder(chatID)
	r.JobID = jobID
	if r.ID == "" {
		r.ID = jobID
	}
	r.Created, r.Updated = now, now
	if err := s.SetActive(r); err != nil {
		return Reminder{}, err
	}
	return r, nil
}

// Active returns the chat's active reminder, if any.
func (s *ActiveStore) Active(chatID string) (Reminder, bool, error) {
	active, err := s.load()
	if err != nil {
		return Reminder{}, false, err
	}
	r, ok := active[chatID]
	return r, ok, nil
}

// ListActive returns every chat's active reminder, soonest first.
func (s *ActiveStore) ListActive() ([]Reminder, error) {
	active, err := s.load()
	if err != nil {
		return nil, err
	}
	out := make([]Reminder, 0, len(active))
	for _, r := range active {
		out = append(out, r)
	}
	sortReminders(out)
	return out, nil
}

// Clear drops the chat's active reminder. Reports whether one existed.
func (s *ActiveStore) Clear(chatID string) (bool, error) {
	found := false
	err := s.mutate(func(active map[string]Reminder) error {
		if _, ok := active[chatID]; ok {
			found = true
			delete(active, chatID)
		}
		return nil
	})
	return found, err
}

// SnoozeResult is the outcome of ApplySnooze. Spec/SpecWords carry the
// one-shot schedule spec for the snoozed instant, ready for
// schedule.Store.Add (after removing the old JobID, if any — schedule
// has no in-place update). They are empty when the reminder is done.
type SnoozeResult struct {
	Reminder  Reminder // updated reminder, or the one just closed
	Action    SnoozeAction
	Until     time.Time
	Done      bool
	Spec      string
	SpecWords string
}

// ApplySnooze applies a natural reply ("en media hora", "déjalo para
// mañana", "listo") to the chat's active reminder and persists the
// result atomically under the file lock. ok=false means the text was
// not a snooze reply and state is untouched. A recognised reply with
// no active reminder returns ErrNoActive. A bare "para mañana" keeps
// the reminder's original time of day.
func (s *ActiveStore) ApplySnooze(chatID, text string, now time.Time) (SnoozeResult, bool, error) {
	loc := s.Loc
	if loc == nil {
		loc = now.Location()
	}
	now = now.In(loc)
	// Recognise first, so ordinary chat text never touches the file.
	if _, ok, err := parseSnooze(text, now, loc, time.Time{}); err != nil {
		return SnoozeResult{}, true, err
	} else if !ok {
		return SnoozeResult{}, false, nil
	}
	var result SnoozeResult
	err := s.mutate(func(active map[string]Reminder) error {
		r, ok := active[chatID]
		if !ok {
			return ErrNoActive
		}
		sp, recognised, err := parseSnooze(text, now, loc, r.When)
		if err != nil {
			return err
		}
		if !recognised {
			return ErrNoActive // unreachable: recognised above
		}
		result.Action = sp.Action
		if sp.Action == SnoozeDone {
			delete(active, chatID)
			r.Done = true
			r.Updated = now
			result.Reminder, result.Done = r, true
			return nil
		}
		r.When = sp.Until
		r.Snoozes++
		r.Updated = now
		// The snoozed firing is a one-shot whatever the original
		// recurrence was; keep the original Spec for reference but
		// hand back the once-spec to actually schedule.
		active[chatID] = r
		spec, words := specFor(KindOnce, sp.Until, 0, 0, 0, 0)
		result.Reminder, result.Until = r, sp.Until
		result.Spec, result.SpecWords = spec, words
		return nil
	})
	if err != nil {
		return SnoozeResult{}, true, err
	}
	return result, true, nil
}

func sortReminders(rs []Reminder) {
	sort.Slice(rs, func(i, j int) bool {
		if !rs[i].When.Equal(rs[j].When) {
			return rs[i].When.Before(rs[j].When)
		}
		if rs[i].Text != rs[j].Text {
			return rs[i].Text < rs[j].Text
		}
		return rs[i].ChatID < rs[j].ChatID
	})
}
