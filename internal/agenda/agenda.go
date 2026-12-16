// Package agenda is Chase's local calendar: events the owner dictates
// ("agenda la reunión del viernes a las 3") stored in one JSON file
// on this machine. It is deliberately NOT a synced calendar: no
// network, no account, no invitations are sent — participants are
// plain text labels. The only way out is ExportICS, an .ics string
// the owner can import wherever they like.
//
// Persistence mirrors internal/notes: one JSON document guarded by
// statefile (cross-process file lock, atomic temp+rename write at
// 0600, schema_version stamp; a file from a newer Chase fails
// closed). Every operation is deterministic and costs 0 tokens;
// internal/agent maps Spanish natural language onto this API.
package agenda

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"
	"unicode"

	"github.com/iglm/chase/internal/statefile"
)

// SchemaVersion is the on-disk format version this package writes.
const SchemaVersion = 1

// Sentinel errors; wrap-check with errors.Is. Messages are in Spanish
// because the agent can relay them to the owner almost verbatim.
var (
	ErrNotFound  = errors.New("agenda: no encontrado")
	ErrAmbiguous = errors.New("agenda: referencia ambigua")
	ErrInvalid   = errors.New("agenda: dato inválido")
)

const (
	maxEvents       = 5000
	maxTitleRunes   = 200
	maxShortRunes   = 200 // lugar, participante
	maxDescRunes    = 4000
	maxParticipants = 50
	maxDuration     = 366 * 24 * time.Hour
)

// Status is the event lifecycle. Cancelar is a soft delete: the
// event stays as history with estado cancelado and stops appearing
// in hoy/semana/listados normales.
type Status string

const (
	StatusActivo    Status = "activo"
	StatusCancelado Status = "cancelado"
	// StatusTodas is a filter value for List, never a stored status.
	StatusTodas Status = "todas"
)

func (s Status) valid() bool { return s == StatusActivo || s == StatusCancelado }

// ParseStatus maps owner/agent words onto a Status. Empty returns ""
// (the caller's default: activo).
func ParseStatus(s string) (Status, error) {
	switch normalize(s) {
	case "":
		return "", nil
	case "activo", "activa", "vigente":
		return StatusActivo, nil
	case "cancelado", "cancelada", "anulado", "anulada":
		return StatusCancelado, nil
	case "todas", "todos", "todo":
		return StatusTodas, nil
	}
	return "", fmt.Errorf("%w: estado %q (usa activo, cancelado o todas)", ErrInvalid, s)
}

// Event is one calendar entry. Start/End are instants with their
// timezone; an all-day event starts at local midnight and End is
// the exclusive end (the next midnight for a one-day event), the
// same convention iCalendar uses for VALUE=DATE.
type Event struct {
	ID           string     `json:"id"`
	Title        string     `json:"titulo"`
	Start        time.Time  `json:"inicio"`
	End          time.Time  `json:"fin"`
	AllDay       bool       `json:"todo_el_dia,omitempty"`
	Location     string     `json:"lugar,omitempty"`
	Description  string     `json:"descripcion,omitempty"`
	Participants []string   `json:"participantes,omitempty"`
	Status       Status     `json:"estado"`
	CreatedAt    time.Time  `json:"creado"`
	UpdatedAt    time.Time  `json:"actualizado"`
	CancelledAt  *time.Time `json:"cancelado_en,omitempty"`
	Seq          int64      `json:"seq"`
}

// EventInput is what Create needs. End zero means "default length":
// one hour, or the next midnight for AllDay. With AllDay, Start is
// snapped to midnight in its own location.
type EventInput struct {
	Title        string
	Start        time.Time
	End          time.Time
	AllDay       bool
	Location     string
	Description  string
	Participants []string
}

// Filter selects events for List. From/To bound by overlap: an event
// matches when it intersects [From, To), so a multi-day event shows
// up on every day it covers. Zero bounds are open. Status "" means
// activo; StatusTodas includes cancelados. Query is an
// accent/case-insensitive substring over title, place, description
// and participants.
type Filter struct {
	From   time.Time
	To     time.Time
	Status Status
	Query  string
}

// Store is the agenda handle. Path is the JSON file; Now is
// injectable for tests and carries the owner's timezone for
// Today/ThisWeek (nil means time.Now). Safe for concurrent use,
// including from several Chase processes sharing the file.
type Store struct {
	Path string
	Now  func() time.Time

	mu sync.Mutex
}

// New returns a Store persisting at path (created on first write).
func New(path string) *Store { return &Store{Path: path} }

// FromEnv mirrors notes.FromEnv: CHASE_AGENDA_PATH wins, otherwise
// agenda.json next to the given state file (e.g. the ledger).
func FromEnv(statePath string) *Store {
	p := os.Getenv("CHASE_AGENDA_PATH")
	if p == "" {
			dir := filepath.Dir(statePath)
		if statePath == "" || dir == "." {
			dir = filepath.Join(os.TempDir(), "chase-state") // never pollute cwd/repo in tests
		}
		p = filepath.Join(dir, "agenda.json")
	}
	return New(p)
}

func (s *Store) now() time.Time {
	if s.Now != nil {
		return s.Now()
	}
	return time.Now()
}

// document is the whole on-disk file (schema_version is stamped by
// statefile.MarshalWithSchemaVersion, not a field here).
type document struct {
	Events  []Event `json:"eventos"`
	NextSeq int64   `json:"siguiente_seq"`
}

func (d *document) normalize() {
	if d.Events == nil {
		d.Events = []Event{}
	}
	for _, e := range d.Events {
		if e.Seq >= d.NextSeq {
			d.NextSeq = e.Seq + 1
		}
	}
	if d.NextSeq < 1 {
		d.NextSeq = 1
	}
}

func (d *document) seq() int64 {
	n := d.NextSeq
	d.NextSeq++
	return n
}

// validate fails closed on a hand-corrupted agenda rather than
// guessing and re-saving the damage.
func (d *document) validate() error {
	seen := map[string]bool{}
	for _, e := range d.Events {
		if e.ID == "" || seen[e.ID] {
			return fmt.Errorf("%w: evento con id vacío o duplicado %q", ErrInvalid, e.ID)
		}
		seen[e.ID] = true
		if !e.Status.valid() {
			return fmt.Errorf("%w: evento %s con estado desconocido %q", ErrInvalid, e.ID, e.Status)
		}
		if strings.TrimSpace(e.Title) == "" || e.Start.IsZero() || !e.End.After(e.Start) {
			return fmt.Errorf("%w: evento %s incompleto o con fin antes del inicio", ErrInvalid, e.ID)
		}
	}
	return nil
}

func (s *Store) load() (*document, error) {
	if strings.TrimSpace(s.Path) == "" {
		return nil, fmt.Errorf("%w: Store sin Path", ErrInvalid)
	}
	b, err := os.ReadFile(s.Path)
	if os.IsNotExist(err) {
		d := &document{}
		d.normalize()
		return d, nil
	}
	if err != nil {
		return nil, err
	}
	if len(strings.TrimSpace(string(b))) == 0 {
		d := &document{}
		d.normalize()
		return d, nil
	}
	if err := statefile.EnsureSupportedSchema(b, SchemaVersion); err != nil {
		return nil, fmt.Errorf("agenda.json: %w", err)
	}
	d := &document{}
	if strings.HasPrefix(strings.TrimSpace(string(b)), "[") {
		// Legacy bare list of events.
		if err := json.Unmarshal(b, &d.Events); err != nil {
			return nil, fmt.Errorf("agenda.json corrupto: %w", err)
		}
	} else if err := json.Unmarshal(b, d); err != nil {
		return nil, fmt.Errorf("agenda.json corrupto: %w", err)
	}
	d.normalize()
	if err := d.validate(); err != nil {
		return nil, fmt.Errorf("agenda.json: %w", err)
	}
	return d, nil
}

func (s *Store) save(d *document) error {
	d.normalize()
	b, err := statefile.MarshalWithSchemaVersion(SchemaVersion, d)
	if err != nil {
		return err
	}
	return statefile.WriteAtomic(s.Path, append(b, '\n'))
}

// mutate runs one read-modify-write cycle under the cross-process
// file lock. If fn returns an error, nothing is written; a no-op
// mutation does not rewrite the file.
func (s *Store) mutate(fn func(d *document) error) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	return statefile.WithFileLock(s.Path, 0, 0, func() error {
		d, err := s.load()
		if err != nil {
			return err
		}
		before, _ := json.Marshal(d)
		if err := fn(d); err != nil {
			return err
		}
		after, _ := json.Marshal(d)
		if string(before) == string(after) {
			return nil
		}
		return s.save(d)
	})
}

func (s *Store) read() (*document, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.load()
}

func newID(taken func(string) bool) string {
	for {
		var buf [6]byte
		if _, err := rand.Read(buf[:]); err != nil {
			id := fmt.Sprintf("e-%d", time.Now().UnixNano())
			if !taken(id) {
				return id
			}
			continue
		}
		id := "e-" + hex.EncodeToString(buf[:])
		if !taken(id) {
			return id
		}
	}
}

func (d *document) idTaken(id string) bool {
	for _, e := range d.Events {
		if e.ID == id {
			return true
		}
	}
	return false
}

// ---------------------------------------------------------------------
// Text normalization (Spanish-friendly, deterministic)
// ---------------------------------------------------------------------

var accentFold = strings.NewReplacer(
	"á", "a", "é", "e", "í", "i", "ó", "o", "ú", "u", "ü", "u", "ñ", "n",
	"à", "a", "è", "e", "ì", "i", "ò", "o", "ù", "u",
)

// normalize folds a string for comparison: lowercase, accents
// stripped, punctuation turned into spaces, whitespace collapsed.
func normalize(s string) string {
	folded := accentFold.Replace(strings.ToLower(strings.TrimSpace(s)))
	var b strings.Builder
	space := false
	for _, r := range folded {
		if unicode.IsLetter(r) || unicode.IsNumber(r) {
			b.WriteRune(r)
			space = false
		} else if !space && b.Len() > 0 {
			b.WriteByte(' ')
			space = true
		}
	}
	return strings.TrimSpace(b.String())
}

func cleanShort(field, s string) (string, error) {
	s = strings.Join(strings.Fields(s), " ")
	if len([]rune(s)) > maxShortRunes {
		return "", fmt.Errorf("%w: %s demasiado largo (máx %d caracteres)", ErrInvalid, field, maxShortRunes)
	}
	return s, nil
}

// validateInput cleans and checks an EventInput, applying the
// all-day snap and the default end. It is pure: Create uses it and
// the agent may use it to pre-check a parsed phrase.
func validateInput(in EventInput) (EventInput, error) {
	title, err := cleanShort("título", in.Title)
	if err != nil {
		return EventInput{}, err
	}
	if title == "" {
		return EventInput{}, fmt.Errorf("%w: el evento necesita título", ErrInvalid)
	}
	if len([]rune(title)) > maxTitleRunes {
		return EventInput{}, fmt.Errorf("%w: título demasiado largo (máx %d caracteres)", ErrInvalid, maxTitleRunes)
	}
	if in.Start.IsZero() {
		return EventInput{}, fmt.Errorf("%w: el evento necesita fecha y hora de inicio", ErrInvalid)
	}
	location, err := cleanShort("lugar", in.Location)
	if err != nil {
		return EventInput{}, err
	}
	desc := strings.TrimSpace(in.Description)
	if len([]rune(desc)) > maxDescRunes {
		return EventInput{}, fmt.Errorf("%w: descripción demasiado larga (máx %d caracteres)", ErrInvalid, maxDescRunes)
	}
	if len(in.Participants) > maxParticipants {
		return EventInput{}, fmt.Errorf("%w: demasiados participantes (máx %d)", ErrInvalid, maxParticipants)
	}
	var participants []string
	seen := map[string]bool{}
	for _, p := range in.Participants {
		p, err := cleanShort("participante", p)
		if err != nil {
			return EventInput{}, err
		}
		if p == "" || seen[normalize(p)] {
			continue
		}
		seen[normalize(p)] = true
		participants = append(participants, p)
	}
	start, end := in.Start, in.End
	if in.AllDay {
		start = time.Date(start.Year(), start.Month(), start.Day(), 0, 0, 0, 0, start.Location())
		if end.IsZero() {
			end = start.AddDate(0, 0, 1)
		} else {
			// Snap an explicit all-day end to the midnight that
			// closes its day; an end already at midnight is the
			// exclusive end as given.
			snapped := time.Date(end.Year(), end.Month(), end.Day(), 0, 0, 0, 0, end.Location())
			if end.After(snapped) {
				snapped = snapped.AddDate(0, 0, 1)
			}
			end = snapped
		}
	} else if end.IsZero() {
		end = start.Add(time.Hour)
	}
	if !end.After(start) {
		return EventInput{}, fmt.Errorf("%w: el fin debe ser después del inicio", ErrInvalid)
	}
	if end.Sub(start) > maxDuration {
		return EventInput{}, fmt.Errorf("%w: evento demasiado largo (máx un año)", ErrInvalid)
	}
	return EventInput{
		Title: title, Start: start, End: end, AllDay: in.AllDay,
		Location: location, Description: desc, Participants: participants,
	}, nil
}

// ValidateInput exposes validateInput for callers that parse natural
// language and want to fail before touching the store.
func ValidateInput(in EventInput) (EventInput, error) { return validateInput(in) }

// Create stores a new activo event. Repeating the exact same event
// (same normalized title, start and end, still activo) is harmless:
// the existing event comes back with created=false and nothing
// writes, so a double-sent message never duplicates the meeting. A
// cancelado twin does not block a fresh one.
func (s *Store) Create(in EventInput) (event Event, created bool, err error) {
	clean, err := validateInput(in)
	if err != nil {
		return Event{}, false, err
	}
	err = s.mutate(func(d *document) error {
		for _, e := range d.Events {
			if e.Status == StatusActivo && normalize(e.Title) == normalize(clean.Title) &&
				e.Start.Equal(clean.Start) && e.End.Equal(clean.End) && e.AllDay == clean.AllDay {
				event, created = e, false
				return nil
			}
		}
		if len(d.Events) >= maxEvents {
			return fmt.Errorf("%w: agenda llena (%d eventos)", ErrInvalid, maxEvents)
		}
		now := s.now()
		event = Event{
			ID: newID(d.idTaken), Title: clean.Title,
			Start: clean.Start, End: clean.End, AllDay: clean.AllDay,
			Location: clean.Location, Description: clean.Description,
			Participants: clean.Participants, Status: StatusActivo,
			CreatedAt: now, UpdatedAt: now, Seq: d.seq(),
		}
		d.Events = append(d.Events, event)
		created = true
		return nil
	})
	return event, created, err
}

// findEvent resolves an id or an unambiguous title fragment among
// events in the given statuses (exact id wins; then exact normalized
// title; then unique substring). Ambiguity lists candidates, never
// guesses.
func findEvent(d *document, ref string, statuses ...Status) (int, error) {
	ref = strings.TrimSpace(ref)
	if ref == "" {
		return -1, fmt.Errorf("%w: falta la referencia del evento", ErrInvalid)
	}
	allowed := func(st Status) bool {
		if len(statuses) == 0 {
			return true
		}
		for _, x := range statuses {
			if st == x {
				return true
			}
		}
		return false
	}
	for i, e := range d.Events {
		if e.ID == ref {
			if !allowed(e.Status) {
				return -1, fmt.Errorf("%w: el evento %s está %s", ErrInvalid, e.ID, e.Status)
			}
			return i, nil
		}
	}
	want := normalize(ref)
	var exact, partial []int
	for i, e := range d.Events {
		if !allowed(e.Status) {
			continue
		}
		switch {
		case normalize(e.Title) == want:
			exact = append(exact, i)
		case want != "" && strings.Contains(normalize(e.Title), want):
			partial = append(partial, i)
		}
	}
	pick := exact
	if len(pick) == 0 {
		pick = partial
	}
	switch len(pick) {
	case 1:
		return pick[0], nil
	case 0:
		return -1, fmt.Errorf("%w: ningún evento coincide con %q", ErrNotFound, ref)
	default:
		var names []string
		for _, i := range pick {
			e := d.Events[i]
			names = append(names, fmt.Sprintf("%s (%s, %s)", e.ID, e.Title, e.Start.Format("2006-01-02 15:04")))
		}
		return -1, fmt.Errorf("%w: %q coincide con %d eventos: %s", ErrAmbiguous, ref, len(pick), strings.Join(names, "; "))
	}
}

// Get returns one event by id or unambiguous title fragment, in any
// status.
func (s *Store) Get(ref string) (Event, error) {
	d, err := s.read()
	if err != nil {
		return Event{}, err
	}
	i, err := findEvent(d, ref)
	if err != nil {
		return Event{}, err
	}
	return d.Events[i], nil
}

// List returns events matching the filter, soonest first (start,
// then end, then insertion order). Zero filter = every activo event.
func (s *Store) List(f Filter) ([]Event, error) {
	status := f.Status
	if status == "" {
		status = StatusActivo
	}
	if status != StatusTodas && !status.valid() {
		return nil, fmt.Errorf("%w: estado %q", ErrInvalid, status)
	}
	if !f.From.IsZero() && !f.To.IsZero() && !f.To.After(f.From) {
		return nil, fmt.Errorf("%w: el rango termina antes de empezar", ErrInvalid)
	}
	d, err := s.read()
	if err != nil {
		return nil, err
	}
	want := normalize(f.Query)
	out := []Event{}
	for _, e := range d.Events {
		if status != StatusTodas && e.Status != status {
			continue
		}
		if !f.From.IsZero() && !e.End.After(f.From) {
			continue
		}
		if !f.To.IsZero() && !e.Start.Before(f.To) {
			continue
		}
		if want != "" {
			hay := normalize(e.Title + " " + e.Location + " " + e.Description + " " + strings.Join(e.Participants, " "))
			if !strings.Contains(hay, want) {
				continue
			}
		}
		out = append(out, e)
	}
	sortEvents(out)
	return out, nil
}

func sortEvents(events []Event) {
	sort.Slice(events, func(i, j int) bool {
		if !events[i].Start.Equal(events[j].Start) {
			return events[i].Start.Before(events[j].Start)
		}
		if !events[i].End.Equal(events[j].End) {
			return events[i].End.Before(events[j].End)
		}
		return events[i].Seq < events[j].Seq
	})
}

// dayBounds returns [midnight, next midnight) for the day containing
// t, in t's location.
func dayBounds(t time.Time) (time.Time, time.Time) {
	from := time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, t.Location())
	return from, from.AddDate(0, 0, 1)
}

// Day returns the activo events overlapping the calendar day that
// contains t (in t's location), soonest first.
func (s *Store) Day(t time.Time) ([]Event, error) {
	from, to := dayBounds(t)
	return s.List(Filter{From: from, To: to})
}

// Today is Day(s.now()): "¿qué tengo hoy?". The store clock carries
// the owner's timezone, so day boundaries are the owner's.
func (s *Store) Today() ([]Event, error) { return s.Day(s.now()) }

// Week returns the activo events overlapping the Monday–Sunday week
// that contains t (in t's location), soonest first.
func (s *Store) Week(t time.Time) ([]Event, error) {
	from, _ := dayBounds(t)
	// Go: Sunday=0 … Saturday=6. Days since Monday:
	offset := (int(from.Weekday()) + 6) % 7
	from = from.AddDate(0, 0, -offset)
	return s.List(Filter{From: from, To: from.AddDate(0, 0, 7)})
}

// ThisWeek is Week(s.now()): "¿qué tengo esta semana?".
func (s *Store) ThisWeek() ([]Event, error) { return s.Week(s.now()) }

// Cancel soft-cancels one event (id or unique title fragment among
// activos). Cancelling an already cancelado event is a no-op
// success, so repeating "cancela la reunión" is harmless.
func (s *Store) Cancel(ref string) (Event, error) {
	var out Event
	err := s.mutate(func(d *document) error {
		i, err := findEvent(d, ref, StatusActivo, StatusCancelado)
		if err != nil {
			return err
		}
		e := &d.Events[i]
		if e.Status == StatusActivo {
			now := s.now()
			e.Status = StatusCancelado
			e.CancelledAt = &now
			e.UpdatedAt = now
			e.Seq = d.seq()
		}
		out = *e
		return nil
	})
	return out, err
}
