// Package notes is Chase's separate vault ("bóveda") for explicit
// notes/facts, quick lists and minimal flat tasks/projects. It is
// deliberately NOT the cerebro (internal/memory, Markdown) and NOT
// conversation history: it only holds what the owner explicitly asked
// to remember ("recuerda que…"), tick off ("agrega leche al mercado")
// or track ("tarea del proyecto X"), so those facts never depend on
// the model re-reading a chat. Every operation is deterministic and
// costs 0 tokens; internal/agent maps Spanish natural language onto
// this API and formats the answers.
//
// Persistence is one JSON file (notes.json by default) guarded by
// statefile: every mutation is a read-modify-write cycle under the
// cross-process file lock, saved with an atomic temp+rename write
// (0600) and stamped with schema_version. A file written by a newer
// Chase fails closed instead of being silently downgraded. Reads take
// no lock: the atomic rename guarantees they see a complete old or
// complete new file, never a torn one.
package notes

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"math"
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

// DefaultList is the list used when a caller passes an empty name:
// the shopping list is the one list everybody has.
const DefaultList = "mercado"

// Sentinel errors; wrap-check with errors.Is. Messages are in Spanish
// because the agent can relay them to the owner almost verbatim.
var (
	// ErrNotFound: no note/list/item/task matches the reference.
	ErrNotFound = errors.New("notes: no encontrado")
	// ErrAmbiguous: a text fragment matches several records; the
	// error message lists the candidates so the agent can ask.
	ErrAmbiguous = errors.New("notes: referencia ambigua")
	// ErrInvalid: validation failed (empty text, bad status/date,
	// limit exceeded, illegal state transition...).
	ErrInvalid = errors.New("notes: dato inválido")
)

// Size caps keep the vault a vault, not a second cerebro: a runaway
// caller fails loud instead of ballooning the file every operation
// rewrites.
const (
	maxNotes        = 5000
	maxLists        = 100
	maxItemsPerList = 500
	maxTasks        = 2000
	maxTextRunes    = 4000 // note text / task progress
	maxShortRunes   = 200  // entity, topic, title, project, list name, item
	maxTags         = 16
)

// ---------------------------------------------------------------------
// Notes / explicit facts
// ---------------------------------------------------------------------

// NoteStatus is the lifecycle of a note. Only activa notes are
// "current truth": when a fact changes, the old note becomes
// reemplazada (kept as history, pointing at its replacement) and
// archiving is the soft delete for facts that simply stop applying.
type NoteStatus string

const (
	NoteActiva      NoteStatus = "activa"
	NoteReemplazada NoteStatus = "reemplazada"
	NoteArchivada   NoteStatus = "archivada"
	// NoteStatusAll is a filter value for ListNotes/Search, never a
	// stored status.
	NoteStatusAll NoteStatus = "todas"
)

func (s NoteStatus) valid() bool {
	return s == NoteActiva || s == NoteReemplazada || s == NoteArchivada
}

// ParseNoteStatus maps owner/agent words ("vigente", "archivada",
// "todas"...) onto a NoteStatus. Empty means "default" and returns "".
func ParseNoteStatus(s string) (NoteStatus, error) {
	switch Normalize(s) {
	case "":
		return "", nil
	case "activa", "activo", "vigente", "actual":
		return NoteActiva, nil
	case "reemplazada", "reemplazado", "anterior", "vieja", "viejo":
		return NoteReemplazada, nil
	case "archivada", "archivado", "guardada", "guardado":
		return NoteArchivada, nil
	case "todas", "todos", "todo":
		return NoteStatusAll, nil
	}
	return "", fmt.Errorf("%w: estado de nota %q (usa activa, reemplazada, archivada o todas)", ErrInvalid, s)
}

// Note is one explicit fact. Entity+Topic are the replacement key:
// "Martín / colegio" holds one current fact, and remembering a new
// one cleanly replaces the old. Either may be empty (a loose note);
// with both empty there is no key and nothing is auto-replaced.
type Note struct {
	ID           string     `json:"id"`
	Entity       string     `json:"entidad,omitempty"`
	Topic        string     `json:"tema,omitempty"`
	Text         string     `json:"texto"`
	Tags         []string   `json:"etiquetas,omitempty"`
	Source       string     `json:"fuente,omitempty"` // e.g. "telegram", "whatsapp", "cli"
	Status       NoteStatus `json:"estado"`
	ReplacesID   string     `json:"reemplaza_a,omitempty"`
	ReplacedByID string     `json:"reemplazada_por,omitempty"`
	CreatedAt    time.Time  `json:"creada"`
	UpdatedAt    time.Time  `json:"actualizada"`
	// Seq is a vault-wide monotonic counter giving a stable order
	// even when several writes share a timestamp. Internal ordering
	// only; agents should not show it.
	Seq int64 `json:"seq"`
}

// NoteInput is what AddNote needs. Replace=true makes the new note
// the current fact for its Entity+Topic key: every activa note with
// the same normalized key becomes reemplazada by it.
type NoteInput struct {
	Entity  string
	Topic   string
	Text    string
	Tags    []string
	Source  string
	Replace bool
}

// AddNoteResult reports the stored note plus what it displaced, so
// the agent can say "actualizado; la nota anterior de Martín/colegio
// quedó reemplazada" instead of silently overwriting.
type AddNoteResult struct {
	Note      Note
	Replaced  []Note // activa notes this one replaced (may be empty)
	Duplicate bool   // an identical activa note already existed; nothing written
}

// NoteHit is a Search result: the note and its BM25 score (0 when the
// query had no usable terms and results are simply most-recent-first).
type NoteHit struct {
	Note  Note
	Score float64
}

// SearchOptions filters Search. Zero value = activa notes, limit 10.
type SearchOptions struct {
	Limit  int        // <=0 means 10; capped at 50
	Status NoteStatus // "" means activa; NoteStatusAll searches history too
	Entity string     // exact entity, accent/case-insensitive
	Topic  string     // exact topic, accent/case-insensitive
	Since  time.Time  // UpdatedAt >= Since (zero = no bound)
	Until  time.Time  // UpdatedAt < Until (zero = no bound)
}

// ---------------------------------------------------------------------
// Quick lists (mercado and friends)
// ---------------------------------------------------------------------

// ListItem is one line of a quick list. Done means bought/ticked.
type ListItem struct {
	ID        string     `json:"id"`
	Text      string     `json:"texto"`
	Done      bool       `json:"comprado"`
	CreatedAt time.Time  `json:"creado"`
	DoneAt    *time.Time `json:"comprado_en,omitempty"`
	Seq       int64      `json:"seq"`
}

// List is a named quick list. Items keep insertion order.
type List struct {
	Name      string     `json:"nombre"`
	Items     []ListItem `json:"items"`
	CreatedAt time.Time  `json:"creada"`
	UpdatedAt time.Time  `json:"actualizada"`
}

// ListSummary is the cheap overview of one list for "¿qué listas tengo?".
type ListSummary struct {
	Name      string
	Pending   int
	Done      int
	UpdatedAt time.Time
}

// ---------------------------------------------------------------------
// Flat tasks / minimal projects
// ---------------------------------------------------------------------

// TaskStatus is the flat task lifecycle. No subtasks, no priorities:
// a project is just a label shared by tasks.
type TaskStatus string

const (
	TaskPendiente TaskStatus = "pendiente"
	TaskEnCurso   TaskStatus = "en_curso"
	TaskEsperando TaskStatus = "esperando"
	TaskHecho     TaskStatus = "hecho"
)

func (s TaskStatus) valid() bool {
	switch s {
	case TaskPendiente, TaskEnCurso, TaskEsperando, TaskHecho:
		return true
	}
	return false
}

// ParseTaskStatus maps owner/agent words ("en curso", "terminada",
// "en espera"...) onto a TaskStatus. Empty returns "" (default).
func ParseTaskStatus(s string) (TaskStatus, error) {
	switch strings.ReplaceAll(Normalize(s), " ", "_") {
	case "":
		return "", nil
	case "pendiente", "por_hacer", "sin_empezar":
		return TaskPendiente, nil
	case "en_curso", "en_progreso", "haciendo", "empezada", "empezado":
		return TaskEnCurso, nil
	case "esperando", "en_espera", "bloqueada", "bloqueado", "pausada", "pausado":
		return TaskEsperando, nil
	case "hecho", "hecha", "terminada", "terminado", "completada", "completado", "lista", "listo":
		return TaskHecho, nil
	}
	return "", fmt.Errorf("%w: estado de tarea %q (usa pendiente, en_curso, esperando o hecho)", ErrInvalid, s)
}

// Task is one flat task. Due is an ISO date "2006-01-02" ("" = none):
// a day, not an instant, because "para el viernes" has no hour and
// timezones must not shift it. LastProgress is the free-text
// "último avance" the owner reports.
type Task struct {
	ID           string     `json:"id"`
	Project      string     `json:"proyecto,omitempty"`
	Title        string     `json:"titulo"`
	Status       TaskStatus `json:"estado"`
	Due          string     `json:"fecha_objetivo,omitempty"`
	LastProgress string     `json:"ultimo_avance,omitempty"`
	CreatedAt    time.Time  `json:"creada"`
	UpdatedAt    time.Time  `json:"actualizada"`
	DoneAt       *time.Time `json:"hecha_en,omitempty"`
	Seq          int64      `json:"seq"`
}

// TaskInput is what AddTask needs. Status "" means pendiente.
type TaskInput struct {
	Project      string
	Title        string
	Status       TaskStatus
	Due          string // "2006-01-02" or ""
	LastProgress string
}

// TaskFilter selects tasks. Zero value = everything not hecho, all
// projects — the "¿qué tengo pendiente?" view.
type TaskFilter struct {
	Project     string     // exact project, accent/case-insensitive; "" = all
	Status      TaskStatus // "" = any (subject to IncludeDone)
	IncludeDone bool       // also return hecho tasks when Status is ""
}

// TaskPatch edits a task; nil fields stay untouched. Pointers let
// the agent clear a field on purpose (e.g. Due=&"" removes the date).
type TaskPatch struct {
	Project      *string
	Title        *string
	Status       *TaskStatus
	Due          *string
	LastProgress *string
}

// ProjectSummary aggregates one project's tasks for a status view.
// Project "" means tasks without a project; the agent labels it.
type ProjectSummary struct {
	Project    string
	Pendientes int
	EnCurso    int
	Esperando  int
	Hechas     int
	NextDue    string // earliest fecha_objetivo among open tasks, "" if none
}

// ---------------------------------------------------------------------
// Store
// ---------------------------------------------------------------------

// Store is the vault handle. Path is the JSON file; Now is injectable
// for tests (nil means time.Now). Safe for concurrent use, including
// from several Chase processes sharing the file.
type Store struct {
	Path string
	Now  func() time.Time

	mu sync.Mutex // serializes this process; statefile lock does the rest
}

// New returns a Store persisting at path (created on first write).
func New(path string) *Store { return &Store{Path: path} }

// FromEnv mirrors schedule.FromEnv: CHASE_NOTES_PATH wins, otherwise
// notes.json next to the given state file (e.g. the ledger).
func FromEnv(statePath string) *Store {
	p := os.Getenv("CHASE_NOTES_PATH")
	if p == "" {
			dir := filepath.Dir(statePath)
		if statePath == "" || dir == "." {
			dir = filepath.Join(os.TempDir(), "chase-state") // never pollute cwd/repo in tests
		}
		p = filepath.Join(dir, "notes.json")
	}
	return New(p)
}

func (s *Store) now() time.Time {
	if s.Now != nil {
		return s.Now()
	}
	return time.Now()
}

// vault is the whole on-disk document (schema_version is stamped by
// statefile.MarshalWithSchemaVersion, not a field here).
type vault struct {
	Notes   []Note `json:"notas"`
	Lists   []List `json:"listas"`
	Tasks   []Task `json:"tareas"`
	NextSeq int64  `json:"siguiente_seq"`
}

func (v *vault) normalize() {
	if v.Notes == nil {
		v.Notes = []Note{}
	}
	if v.Lists == nil {
		v.Lists = []List{}
	}
	if v.Tasks == nil {
		v.Tasks = []Task{}
	}
	for i := range v.Lists {
		if v.Lists[i].Items == nil {
			v.Lists[i].Items = []ListItem{}
		}
	}
	// Keep the counter ahead of every record even if the file was
	// hand-edited or migrated from a bare list without one.
	for _, n := range v.Notes {
		if n.Seq >= v.NextSeq {
			v.NextSeq = n.Seq + 1
		}
	}
	for _, l := range v.Lists {
		for _, it := range l.Items {
			if it.Seq >= v.NextSeq {
				v.NextSeq = it.Seq + 1
			}
		}
	}
	for _, t := range v.Tasks {
		if t.Seq >= v.NextSeq {
			v.NextSeq = t.Seq + 1
		}
	}
	if v.NextSeq < 1 {
		v.NextSeq = 1
	}
}

func (v *vault) seq() int64 {
	n := v.NextSeq
	v.NextSeq++
	return n
}

// validate fails closed on a hand-corrupted vault (unknown statuses,
// duplicate ids) rather than guessing and re-saving the damage.
func (v *vault) validate() error {
	seen := map[string]bool{}
	for _, n := range v.Notes {
		if n.ID == "" || seen[n.ID] {
			return fmt.Errorf("%w: nota con id vacío o duplicado %q", ErrInvalid, n.ID)
		}
		seen[n.ID] = true
		if !n.Status.valid() {
			return fmt.Errorf("%w: nota %s con estado desconocido %q", ErrInvalid, n.ID, n.Status)
		}
	}
	for _, l := range v.Lists {
		for _, it := range l.Items {
			if it.ID == "" || seen[it.ID] {
				return fmt.Errorf("%w: item con id vacío o duplicado %q", ErrInvalid, it.ID)
			}
			seen[it.ID] = true
		}
	}
	for _, t := range v.Tasks {
		if t.ID == "" || seen[t.ID] {
			return fmt.Errorf("%w: tarea con id vacío o duplicado %q", ErrInvalid, t.ID)
		}
		seen[t.ID] = true
		if !t.Status.valid() {
			return fmt.Errorf("%w: tarea %s con estado desconocido %q", ErrInvalid, t.ID, t.Status)
		}
	}
	return nil
}

// load reads the vault. Missing or empty file = empty vault. A
// legacy unversioned object, or a bare JSON list of notes, migrates
// in memory and is rewritten versioned on the next save; a newer
// schema_version fails closed (statefile.ErrSchemaTooNew).
func (s *Store) load() (*vault, error) {
	if strings.TrimSpace(s.Path) == "" {
		return nil, fmt.Errorf("%w: Store sin Path", ErrInvalid)
	}
	b, err := os.ReadFile(s.Path)
	if os.IsNotExist(err) {
		v := &vault{}
		v.normalize()
		return v, nil
	}
	if err != nil {
		return nil, err
	}
	if len(strings.TrimSpace(string(b))) == 0 {
		v := &vault{}
		v.normalize()
		return v, nil
	}
	if err := statefile.EnsureSupportedSchema(b, SchemaVersion); err != nil {
		return nil, fmt.Errorf("notes.json: %w", err)
	}
	v := &vault{}
	trimmed := strings.TrimSpace(string(b))
	if strings.HasPrefix(trimmed, "[") {
		// Legacy bare list of notes.
		if err := json.Unmarshal(b, &v.Notes); err != nil {
			return nil, fmt.Errorf("notes.json corrupto: %w", err)
		}
	} else if err := json.Unmarshal(b, v); err != nil {
		return nil, fmt.Errorf("notes.json corrupto: %w", err)
	}
	v.normalize()
	if err := v.validate(); err != nil {
		return nil, fmt.Errorf("notes.json: %w", err)
	}
	return v, nil
}

// save writes the vault atomically (temp + rename, 0600) with its
// schema_version stamp. Callers hold the file lock.
func (s *Store) save(v *vault) error {
	v.normalize()
	b, err := statefile.MarshalWithSchemaVersion(SchemaVersion, v)
	if err != nil {
		return err
	}
	return statefile.WriteAtomic(s.Path, append(b, '\n'))
}

// mutate runs one read-modify-write cycle under the cross-process
// file lock, so telegram/whatsapp/scheduler/CLI writing at the same
// time cannot lose each other's notes. If fn returns an error,
// nothing is written.
func (s *Store) mutate(fn func(v *vault) error) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	return statefile.WithFileLock(s.Path, 0, 0, func() error {
		v, err := s.load()
		if err != nil {
			return err
		}
		before, _ := json.Marshal(v)
		if err := fn(v); err != nil {
			return err
		}
		// A no-op mutation (exact duplicate, ticking a bought item)
		// must not rewrite the file: mtime churn would look like a
		// change to sync/backup tooling watching the vault.
		after, _ := json.Marshal(v)
		if string(before) == string(after) {
			return nil
		}
		return s.save(v)
	})
}

// read loads a consistent snapshot without the lock (atomic rename).
func (s *Store) read() (*vault, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.load()
}

func newID(prefix string, taken func(string) bool) string {
	for {
		var buf [6]byte
		if _, err := rand.Read(buf[:]); err != nil {
			// crypto/rand failing is catastrophic; a timestamp id is
			// still better than crashing a chat turn.
			id := fmt.Sprintf("%s-%d", prefix, time.Now().UnixNano())
			if !taken(id) {
				return id
			}
			continue
		}
		id := prefix + "-" + hex.EncodeToString(buf[:])
		if !taken(id) {
			return id
		}
	}
}

func (v *vault) idTaken(id string) bool {
	for _, n := range v.Notes {
		if n.ID == id {
			return true
		}
	}
	for _, l := range v.Lists {
		for _, it := range l.Items {
			if it.ID == id {
				return true
			}
		}
	}
	for _, t := range v.Tasks {
		if t.ID == id {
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

// Normalize folds a string for comparison: lowercase, accents
// stripped ("café" = "cafe", "Martín" = "martin"), punctuation turned
// into spaces, whitespace collapsed. Exported so the agent can apply
// the exact same comparison the vault uses.
func Normalize(s string) string {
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

// tokenize splits normalized text into search terms.
func tokenize(s string) []string {
	n := Normalize(s)
	if n == "" {
		return nil
	}
	return strings.Fields(n)
}

// stem is a deliberately tiny Spanish plural trimmer ("leches" ->
// "lech", "huevos" -> "huevo") applied to index and query alike, so
// singular/plural mismatches still meet. No real stemming: wrong
// merges are worse than a missed plural in a fact vault.
func stem(t string) string {
	if len(t) > 5 && strings.HasSuffix(t, "es") {
		return t[:len(t)-2]
	}
	if len(t) > 4 && strings.HasSuffix(t, "s") {
		return t[:len(t)-1]
	}
	return t
}

// stopwords carry no topic: a query of only these ("¿qué recuerdas?")
// must behave like an empty query (most recent first), not drag in
// irrelevant notes.
var stopwords = map[string]bool{
	"a": true, "al": true, "algo": true, "como": true, "con": true,
	"cual": true, "cuales": true, "cuando": true, "de": true, "del": true,
	"donde": true, "el": true, "en": true, "es": true, "esta": true,
	"este": true, "esto": true, "hay": true, "la": true, "las": true,
	"le": true, "lo": true, "los": true, "me": true, "mi": true,
	"para": true, "por": true, "que": true, "quien": true, "recuerda": true,
	"recuerdas": true, "se": true, "si": true, "sin": true, "sobre": true,
	"su": true, "te": true, "tu": true, "un": true, "una": true,
	"y": true, "ya": true, "yo": true,
	"an": true, "and": true, "are": true, "do": true, "for": true,
	"in": true, "is": true, "it": true, "my": true, "of": true,
	"on": true, "the": true, "to": true, "what": true, "you": true,
}

func queryTerms(query string) []string {
	seen := map[string]bool{}
	var out []string
	for _, t := range tokenize(query) {
		t = stem(t)
		if len(t) < 2 || stopwords[t] || seen[t] {
			continue
		}
		seen[t] = true
		out = append(out, t)
	}
	return out
}

func cleanShort(field, s string) (string, error) {
	s = strings.Join(strings.Fields(s), " ")
	if len([]rune(s)) > maxShortRunes {
		return "", fmt.Errorf("%w: %s demasiado largo (máx %d caracteres)", ErrInvalid, field, maxShortRunes)
	}
	return s, nil
}

func cleanText(field, s string) (string, error) {
	s = strings.TrimSpace(s)
	if len([]rune(s)) > maxTextRunes {
		return "", fmt.Errorf("%w: %s demasiado largo (máx %d caracteres)", ErrInvalid, field, maxTextRunes)
	}
	return s, nil
}

func cleanTags(tags []string) ([]string, error) {
	if len(tags) > maxTags {
		return nil, fmt.Errorf("%w: demasiadas etiquetas (máx %d)", ErrInvalid, maxTags)
	}
	seen := map[string]bool{}
	var out []string
	for _, t := range tags {
		t, err := cleanShort("etiqueta", t)
		if err != nil {
			return nil, err
		}
		if t == "" || seen[Normalize(t)] {
			continue
		}
		seen[Normalize(t)] = true
		out = append(out, t)
	}
	return out, nil
}

// noteKey is the replacement identity of a note; "" means keyless.
func noteKey(entity, topic string) string {
	e, t := Normalize(entity), Normalize(topic)
	if e == "" && t == "" {
		return ""
	}
	return e + "\x00" + t
}

// ---------------------------------------------------------------------
// Note operations
// ---------------------------------------------------------------------

// AddNote stores a new activa note. With Replace=true (and an
// entity or topic to key on) every activa note with the same
// normalized entity+topic becomes reemplazada by the new one — the
// clean replacement that keeps exactly one current fact per key.
// An identical activa note (same key, same normalized text) is not
// duplicated: it is returned with Duplicate=true and nothing writes.
func (s *Store) AddNote(in NoteInput) (AddNoteResult, error) {
	entity, err := cleanShort("entidad", in.Entity)
	if err != nil {
		return AddNoteResult{}, err
	}
	topic, err := cleanShort("tema", in.Topic)
	if err != nil {
		return AddNoteResult{}, err
	}
	text, err := cleanText("texto", in.Text)
	if err != nil {
		return AddNoteResult{}, err
	}
	if text == "" {
		return AddNoteResult{}, fmt.Errorf("%w: la nota no puede estar vacía", ErrInvalid)
	}
	source, err := cleanShort("fuente", in.Source)
	if err != nil {
		return AddNoteResult{}, err
	}
	tags, err := cleanTags(in.Tags)
	if err != nil {
		return AddNoteResult{}, err
	}
	key := noteKey(entity, topic)
	var res AddNoteResult
	err = s.mutate(func(v *vault) error {
		for _, n := range v.Notes {
			if n.Status == NoteActiva && noteKey(n.Entity, n.Topic) == key &&
				Normalize(n.Text) == Normalize(text) {
				res = AddNoteResult{Note: n, Duplicate: true}
				return nil
			}
		}
		if len(v.Notes) >= maxNotes {
			return fmt.Errorf("%w: bóveda llena (%d notas); archiva o borra antes de agregar", ErrInvalid, maxNotes)
		}
		now := s.now()
		note := Note{
			ID: newID("n", v.idTaken), Entity: entity, Topic: topic,
			Text: text, Tags: tags, Source: source, Status: NoteActiva,
			CreatedAt: now, UpdatedAt: now, Seq: v.seq(),
		}
		if in.Replace && key != "" {
			var latest *Note
			for i := range v.Notes {
				old := &v.Notes[i]
				if old.Status == NoteActiva && noteKey(old.Entity, old.Topic) == key {
					old.Status = NoteReemplazada
					old.ReplacedByID = note.ID
					old.UpdatedAt = now
					old.Seq = v.seq()
					res.Replaced = append(res.Replaced, *old)
					if latest == nil || old.Seq > latest.Seq {
						latest = old
					}
				}
			}
			if latest != nil {
				note.ReplacesID = latest.ID
			}
		}
		v.Notes = append(v.Notes, note)
		res.Note = note
		return nil
	})
	return res, err
}

// Remember is the "recuerda que…" shortcut: AddNote with clean
// replacement by entity+topic. Remember("Martín", "colegio", "…")
// supersedes the previous current fact for that key.
func (s *Store) Remember(entity, topic, text string) (AddNoteResult, error) {
	return s.AddNote(NoteInput{Entity: entity, Topic: topic, Text: text, Replace: true})
}

// GetNote returns one note by exact id.
func (s *Store) GetNote(id string) (Note, error) {
	v, err := s.read()
	if err != nil {
		return Note{}, err
	}
	for _, n := range v.Notes {
		if n.ID == id {
			return n, nil
		}
	}
	return Note{}, fmt.Errorf("%w: nota %q", ErrNotFound, id)
}

// ListNotes returns notes newest-first. Status "" means activa (the
// current facts); NoteStatusAll returns the whole history.
func (s *Store) ListNotes(status NoteStatus) ([]Note, error) {
	if status == "" {
		status = NoteActiva
	}
	if status != NoteStatusAll && !status.valid() {
		return nil, fmt.Errorf("%w: estado de nota %q", ErrInvalid, status)
	}
	v, err := s.read()
	if err != nil {
		return nil, err
	}
	out := []Note{}
	for _, n := range v.Notes {
		if status == NoteStatusAll || n.Status == status {
			out = append(out, n)
		}
	}
	sortNotesNewest(out)
	return out, nil
}

func sortNotesNewest(notes []Note) {
	sort.Slice(notes, func(i, j int) bool {
		if !notes[i].UpdatedAt.Equal(notes[j].UpdatedAt) {
			return notes[i].UpdatedAt.After(notes[j].UpdatedAt)
		}
		return notes[i].Seq > notes[j].Seq
	})
}

// Facts returns the activa notes about one entity ("¿qué sabes de
// Martín?"), newest first, accent/case-insensitive.
func (s *Store) Facts(entity string) ([]Note, error) {
	want := Normalize(entity)
	if want == "" {
		return nil, fmt.Errorf("%w: falta la entidad", ErrInvalid)
	}
	v, err := s.read()
	if err != nil {
		return nil, err
	}
	out := []Note{}
	for _, n := range v.Notes {
		if n.Status == NoteActiva && Normalize(n.Entity) == want {
			out = append(out, n)
		}
	}
	sortNotesNewest(out)
	return out, nil
}

// findNote resolves an id or an unambiguous text fragment among
// notes in the given statuses (exact id wins; then exact normalized
// text/entity/topic; then unique substring). Ambiguity is an error
// listing candidates, never a guess.
func findNote(v *vault, ref string, statuses ...NoteStatus) (int, error) {
	ref = strings.TrimSpace(ref)
	if ref == "" {
		return -1, fmt.Errorf("%w: falta la referencia de la nota", ErrInvalid)
	}
	allowed := func(st NoteStatus) bool {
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
	for i, n := range v.Notes {
		if n.ID == ref {
			if !allowed(n.Status) {
				return -1, fmt.Errorf("%w: la nota %s está %s", ErrInvalid, n.ID, n.Status)
			}
			return i, nil
		}
	}
	want := Normalize(ref)
	var exact, partial []int
	for i, n := range v.Notes {
		if !allowed(n.Status) {
			continue
		}
		hay := Normalize(n.Entity + " " + n.Topic + " " + n.Text)
		switch {
		case Normalize(n.Text) == want || Normalize(n.Entity+" "+n.Topic) == want:
			exact = append(exact, i)
		case want != "" && strings.Contains(hay, want):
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
		return -1, fmt.Errorf("%w: ninguna nota coincide con %q", ErrNotFound, ref)
	default:
		var names []string
		for _, i := range pick {
			names = append(names, fmt.Sprintf("%s (%s)", v.Notes[i].ID, preview(v.Notes[i].Text)))
		}
		return -1, fmt.Errorf("%w: %q coincide con %d notas: %s", ErrAmbiguous, ref, len(pick), strings.Join(names, "; "))
	}
}

func preview(s string) string {
	r := []rune(strings.Join(strings.Fields(s), " "))
	if len(r) > 60 {
		return string(r[:60]) + "…"
	}
	return string(r)
}

// ReplaceNote supersedes one specific activa note (by id or unique
// fragment) with new text, keeping its entity/topic/tags/source.
// The old note becomes reemplazada; the new one points back at it.
func (s *Store) ReplaceNote(ref, newText string) (AddNoteResult, error) {
	text, err := cleanText("texto", newText)
	if err != nil {
		return AddNoteResult{}, err
	}
	if text == "" {
		return AddNoteResult{}, fmt.Errorf("%w: la nota no puede estar vacía", ErrInvalid)
	}
	var res AddNoteResult
	err = s.mutate(func(v *vault) error {
		i, err := findNote(v, ref, NoteActiva)
		if err != nil {
			return err
		}
		if Normalize(v.Notes[i].Text) == Normalize(text) {
			res = AddNoteResult{Note: v.Notes[i], Duplicate: true}
			return nil
		}
		if len(v.Notes) >= maxNotes {
			return fmt.Errorf("%w: bóveda llena (%d notas)", ErrInvalid, maxNotes)
		}
		now := s.now()
		old := &v.Notes[i]
		note := Note{
			ID: newID("n", v.idTaken), Entity: old.Entity, Topic: old.Topic,
			Text: text, Tags: old.Tags, Source: old.Source, Status: NoteActiva,
			ReplacesID: old.ID, CreatedAt: now, UpdatedAt: now, Seq: v.seq(),
		}
		old.Status = NoteReemplazada
		old.ReplacedByID = note.ID
		old.UpdatedAt = now
		old.Seq = v.seq()
		res = AddNoteResult{Note: note, Replaced: []Note{*old}}
		v.Notes = append(v.Notes, note)
		return nil
	})
	return res, err
}

// ArchiveNote soft-deletes an activa note (id or unique fragment).
// Archiving an already archivada note is a no-op success; a
// reemplazada note is history and cannot be archived.
func (s *Store) ArchiveNote(ref string) (Note, error) {
	var out Note
	err := s.mutate(func(v *vault) error {
		i, err := findNote(v, ref, NoteActiva, NoteArchivada)
		if err != nil {
			return err
		}
		n := &v.Notes[i]
		if n.Status == NoteActiva {
			n.Status = NoteArchivada
			n.UpdatedAt = s.now()
			n.Seq = v.seq()
		}
		out = *n
		return nil
	})
	return out, err
}

// RestoreNote brings an archivada note back to activa. It does not
// displace other activa notes with the same key; use Remember for a
// clean replacement.
func (s *Store) RestoreNote(ref string) (Note, error) {
	var out Note
	err := s.mutate(func(v *vault) error {
		i, err := findNote(v, ref, NoteArchivada)
		if err != nil {
			return err
		}
		n := &v.Notes[i]
		n.Status = NoteActiva
		n.UpdatedAt = s.now()
		n.Seq = v.seq()
		out = *n
		return nil
	})
	return out, err
}

// DeleteNote hard-deletes a note in any status. Prefer ArchiveNote
// unless the owner explicitly wants it gone.
func (s *Store) DeleteNote(ref string) (Note, error) {
	var out Note
	err := s.mutate(func(v *vault) error {
		i, err := findNote(v, ref)
		if err != nil {
			return err
		}
		out = v.Notes[i]
		v.Notes = append(v.Notes[:i], v.Notes[i+1:]...)
		return nil
	})
	return out, err
}

// Search ranks notes with BM25 (k1=1.2, b=0.75) over text plus
// weighted entity/topic (x3) and tags (x2), accent-insensitive, with
// a mild recency boost so a fresher fact wins ties. A query term
// with no exact match falls back to prefix matches at reduced
// weight ("caf" finds "café"). Filters (status/entity/topic/date)
// apply before ranking; IDF is computed over the filtered corpus.
// With no usable query terms it returns the filtered notes
// most-recent-first with Score 0 — the "¿qué recuerdas de X?" view.
func (s *Store) Search(query string, opts SearchOptions) ([]NoteHit, error) {
	status := opts.Status
	if status == "" {
		status = NoteActiva
	}
	if status != NoteStatusAll && !status.valid() {
		return nil, fmt.Errorf("%w: estado de nota %q", ErrInvalid, status)
	}
	limit := opts.Limit
	if limit <= 0 {
		limit = 10
	}
	if limit > 50 {
		limit = 50
	}
	v, err := s.read()
	if err != nil {
		return nil, err
	}
	wantEntity, wantTopic := Normalize(opts.Entity), Normalize(opts.Topic)
	var corpus []Note
	for _, n := range v.Notes {
		if status != NoteStatusAll && n.Status != status {
			continue
		}
		if wantEntity != "" && Normalize(n.Entity) != wantEntity {
			continue
		}
		if wantTopic != "" && Normalize(n.Topic) != wantTopic {
			continue
		}
		if !opts.Since.IsZero() && n.UpdatedAt.Before(opts.Since) {
			continue
		}
		if !opts.Until.IsZero() && !n.UpdatedAt.Before(opts.Until) {
			continue
		}
		corpus = append(corpus, n)
	}
	terms := queryTerms(query)
	if len(terms) == 0 || len(corpus) == 0 {
		sortNotesNewest(corpus)
		if len(corpus) > limit {
			corpus = corpus[:limit]
		}
		hits := make([]NoteHit, len(corpus))
		for i, n := range corpus {
			hits[i] = NoteHit{Note: n}
		}
		return hits, nil
	}

	// Weighted term frequencies per document.
	type doc struct {
		note Note
		tf   map[string]float64
		len  float64
	}
	docs := make([]doc, len(corpus))
	df := map[string]int{}
	avgLen := 0.0
	for i, n := range corpus {
		tf := map[string]float64{}
		add := func(text string, weight float64) {
			for _, t := range tokenize(text) {
				tf[stem(t)] += weight
			}
		}
		add(n.Text, 1)
		add(n.Entity+" "+n.Topic, 3)
		add(strings.Join(n.Tags, " "), 2)
		d := doc{note: n, tf: tf}
		for t, f := range tf {
			d.len += f
			df[t]++
		}
		avgLen += d.len
		docs[i] = d
	}
	avgLen /= float64(len(docs))
	if avgLen == 0 {
		avgLen = 1
	}
	now := s.now()
	var hits []NoteHit
	for _, d := range docs {
		score := 0.0
		for _, term := range terms {
			// Exact term, else prefix expansion over this doc's vocab.
			type cand struct {
				t string
				w float64
			}
			var cands []cand
			if _, ok := d.tf[term]; ok {
				cands = append(cands, cand{term, 1})
			} else if len(term) >= 3 {
				for t := range d.tf {
					if strings.HasPrefix(t, term) {
						cands = append(cands, cand{t, 0.6})
					}
				}
			}
			for _, c := range cands {
				f := d.tf[c.t]
				idf := math.Log(1 + (float64(len(docs))-float64(df[c.t])+0.5)/(float64(df[c.t])+0.5))
				score += c.w * idf * f * 2.2 / (f + 1.2*(0.25+0.75*d.len/avgLen))
			}
		}
		if score <= 0 {
			continue
		}
		ageDays := now.Sub(d.note.UpdatedAt).Hours() / 24
		if ageDays < 0 {
			ageDays = 0
		}
		score *= 1 + 0.15*math.Exp(-ageDays/180)
		hits = append(hits, NoteHit{Note: d.note, Score: score})
	}
	sort.Slice(hits, func(i, j int) bool {
		if hits[i].Score != hits[j].Score {
			return hits[i].Score > hits[j].Score
		}
		if !hits[i].Note.UpdatedAt.Equal(hits[j].Note.UpdatedAt) {
			return hits[i].Note.UpdatedAt.After(hits[j].Note.UpdatedAt)
		}
		return hits[i].Note.Seq > hits[j].Note.Seq
	})
	if len(hits) > limit {
		hits = hits[:limit]
	}
	if hits == nil {
		hits = []NoteHit{}
	}
	return hits, nil
}

// ---------------------------------------------------------------------
// List operations
// ---------------------------------------------------------------------

func cleanListName(name string) (string, error) {
	name, err := cleanShort("nombre de lista", name)
	if err != nil {
		return "", err
	}
	if name == "" {
		return DefaultList, nil
	}
	return name, nil
}

// findList locates a list by normalized name; -1 if absent.
func findList(v *vault, name string) int {
	want := Normalize(name)
	for i, l := range v.Lists {
		if Normalize(l.Name) == want {
			return i
		}
	}
	return -1
}

// ensureList returns the index of the named list, creating it if
// needed. The first-seen display name is kept ("Mercado" stays
// "Mercado" even if later calls say "mercado").
func (s *Store) ensureList(v *vault, name string) (int, error) {
	if i := findList(v, name); i >= 0 {
		return i, nil
	}
	if len(v.Lists) >= maxLists {
		return -1, fmt.Errorf("%w: demasiadas listas (máx %d)", ErrInvalid, maxLists)
	}
	now := s.now()
	v.Lists = append(v.Lists, List{Name: name, Items: []ListItem{}, CreatedAt: now, UpdatedAt: now})
	return len(v.Lists) - 1, nil
}

// addItemLocked adds or revives one item inside an open mutation.
// created=false means the item already existed: a pending duplicate
// is returned as-is, a bought one is un-ticked (asking again for
// "leche" after buying it means it is needed again).
func (s *Store) addItemLocked(v *vault, listIdx int, text string) (ListItem, bool, error) {
	l := &v.Lists[listIdx]
	want := Normalize(text)
	for i := range l.Items {
		if Normalize(l.Items[i].Text) == want {
			it := &l.Items[i]
			if it.Done {
				it.Done = false
				it.DoneAt = nil
				it.Seq = v.seq()
				l.UpdatedAt = s.now()
			}
			return *it, false, nil
		}
	}
	if len(l.Items) >= maxItemsPerList {
		return ListItem{}, false, fmt.Errorf("%w: lista %q llena (máx %d items); limpia los comprados", ErrInvalid, l.Name, maxItemsPerList)
	}
	it := ListItem{ID: newID("i", v.idTaken), Text: text, CreatedAt: s.now(), Seq: v.seq()}
	l.Items = append(l.Items, it)
	l.UpdatedAt = s.now()
	return it, true, nil
}

// AddItem adds text to a list ("" means mercado), creating the list
// if needed. created reports whether a new item was made; see
// addItemLocked for duplicate/revival semantics.
func (s *Store) AddItem(list, text string) (item ListItem, created bool, err error) {
	name, err := cleanListName(list)
	if err != nil {
		return ListItem{}, false, err
	}
	text, err = cleanShort("item", text)
	if err != nil {
		return ListItem{}, false, err
	}
	if text == "" {
		return ListItem{}, false, fmt.Errorf("%w: el item no puede estar vacío", ErrInvalid)
	}
	err = s.mutate(func(v *vault) error {
		i, err := s.ensureList(v, name)
		if err != nil {
			return err
		}
		item, created, err = s.addItemLocked(v, i, text)
		return err
	})
	return item, created, err
}

// AddItems adds several items in one locked write ("agrega leche,
// huevos y pan al mercado"). Empty strings are skipped; duplicates
// (against the list or within the batch) collapse to one item. The
// returned items are in input order, one per distinct text.
func (s *Store) AddItems(list string, texts []string) ([]ListItem, error) {
	name, err := cleanListName(list)
	if err != nil {
		return nil, err
	}
	var cleaned []string
	seen := map[string]bool{}
	for _, t := range texts {
		t, err := cleanShort("item", t)
		if err != nil {
			return nil, err
		}
		if t == "" || seen[Normalize(t)] {
			continue
		}
		seen[Normalize(t)] = true
		cleaned = append(cleaned, t)
	}
	if len(cleaned) == 0 {
		return nil, fmt.Errorf("%w: nada que agregar a la lista %q", ErrInvalid, name)
	}
	out := []ListItem{}
	err = s.mutate(func(v *vault) error {
		i, err := s.ensureList(v, name)
		if err != nil {
			return err
		}
		for _, t := range cleaned {
			it, _, err := s.addItemLocked(v, i, t)
			if err != nil {
				return err
			}
			out = append(out, it)
		}
		return nil
	})
	if err != nil {
		return nil, err // batch is atomic: nothing was added
	}
	return out, nil
}

// GetList returns a full list by name (accent/case-insensitive).
func (s *Store) GetList(name string) (List, error) {
	name, err := cleanListName(name)
	if err != nil {
		return List{}, err
	}
	v, err := s.read()
	if err != nil {
		return List{}, err
	}
	if i := findList(v, name); i >= 0 {
		return v.Lists[i], nil
	}
	return List{}, fmt.Errorf("%w: lista %q", ErrNotFound, name)
}

// ListItems returns a list's items in insertion order. A list that
// does not exist yet reads as empty, not as an error: "¿qué hay en
// el mercado?" before the first add is simply "nada".
func (s *Store) ListItems(list string) ([]ListItem, error) {
	l, err := s.GetList(list)
	if errors.Is(err, ErrNotFound) {
		return []ListItem{}, nil
	}
	if err != nil {
		return nil, err
	}
	return l.Items, nil
}

// Lists summarizes every list, most recently touched first.
func (s *Store) Lists() ([]ListSummary, error) {
	v, err := s.read()
	if err != nil {
		return nil, err
	}
	out := make([]ListSummary, 0, len(v.Lists))
	for _, l := range v.Lists {
		sum := ListSummary{Name: l.Name, UpdatedAt: l.UpdatedAt}
		for _, it := range l.Items {
			if it.Done {
				sum.Done++
			} else {
				sum.Pending++
			}
		}
		out = append(out, sum)
	}
	sort.Slice(out, func(i, j int) bool {
		if !out[i].UpdatedAt.Equal(out[j].UpdatedAt) {
			return out[i].UpdatedAt.After(out[j].UpdatedAt)
		}
		return Normalize(out[i].Name) < Normalize(out[j].Name)
	})
	return out, nil
}

// findItem resolves an item id or unambiguous fragment inside a
// list. Exact normalized text wins over substring; pending items
// win over bought ones for ticking. Ambiguity lists candidates.
func findItem(l *List, ref string, preferPending bool) (int, error) {
	ref = strings.TrimSpace(ref)
	if ref == "" {
		return -1, fmt.Errorf("%w: falta la referencia del item", ErrInvalid)
	}
	for i, it := range l.Items {
		if it.ID == ref {
			return i, nil
		}
	}
	want := Normalize(ref)
	var exact, partial []int
	for i, it := range l.Items {
		switch {
		case Normalize(it.Text) == want:
			exact = append(exact, i)
		case want != "" && strings.Contains(Normalize(it.Text), want):
			partial = append(partial, i)
		}
	}
	pick := exact
	if len(pick) == 0 {
		pick = partial
	}
	if preferPending && len(pick) > 1 {
		var pending []int
		for _, i := range pick {
			if !l.Items[i].Done {
				pending = append(pending, i)
			}
		}
		if len(pending) > 0 {
			pick = pending
		}
	}
	switch len(pick) {
	case 1:
		return pick[0], nil
	case 0:
		return -1, fmt.Errorf("%w: ningún item de %q coincide con %q", ErrNotFound, l.Name, ref)
	default:
		var names []string
		for _, i := range pick {
			names = append(names, fmt.Sprintf("%s (%s)", l.Items[i].ID, l.Items[i].Text))
		}
		return -1, fmt.Errorf("%w: %q coincide con %d items de %q: %s", ErrAmbiguous, ref, len(pick), l.Name, strings.Join(names, "; "))
	}
}

// setItemDone is the shared tick/un-tick mutation.
func (s *Store) setItemDone(list, ref string, done bool) (ListItem, error) {
	name, err := cleanListName(list)
	if err != nil {
		return ListItem{}, err
	}
	var out ListItem
	err = s.mutate(func(v *vault) error {
		i := findList(v, name)
		if i < 0 {
			return fmt.Errorf("%w: lista %q", ErrNotFound, name)
		}
		l := &v.Lists[i]
		j, err := findItem(l, ref, done)
		if err != nil {
			return err
		}
		it := &l.Items[j]
		if it.Done != done {
			it.Done = done
			it.Seq = v.seq()
			if done {
				now := s.now()
				it.DoneAt = &now
			} else {
				it.DoneAt = nil
			}
			l.UpdatedAt = s.now()
		}
		out = *it
		return nil
	})
	return out, err
}

// CheckItem ticks an item off ("tacha la leche"): ref is an id or an
// unambiguous fragment. Ticking an already-bought item is a no-op.
func (s *Store) CheckItem(list, ref string) (ListItem, error) {
	return s.setItemDone(list, ref, true)
}

// UncheckItem un-ticks an item ("destacha la leche, no la compré").
func (s *Store) UncheckItem(list, ref string) (ListItem, error) {
	return s.setItemDone(list, ref, false)
}

// RemoveItem deletes one item outright, bought or not.
func (s *Store) RemoveItem(list, ref string) (ListItem, error) {
	name, err := cleanListName(list)
	if err != nil {
		return ListItem{}, err
	}
	var out ListItem
	err = s.mutate(func(v *vault) error {
		i := findList(v, name)
		if i < 0 {
			return fmt.Errorf("%w: lista %q", ErrNotFound, name)
		}
		l := &v.Lists[i]
		j, err := findItem(l, ref, false)
		if err != nil {
			return err
		}
		out = l.Items[j]
		l.Items = append(l.Items[:j], l.Items[j+1:]...)
		l.UpdatedAt = s.now()
		return nil
	})
	return out, err
}

// ClearChecked removes every bought item from a list ("limpia los
// comprados") and reports how many went. A missing list clears 0.
func (s *Store) ClearChecked(list string) (int, error) {
	name, err := cleanListName(list)
	if err != nil {
		return 0, err
	}
	removed := 0
	err = s.mutate(func(v *vault) error {
		i := findList(v, name)
		if i < 0 {
			return nil
		}
		l := &v.Lists[i]
		kept := l.Items[:0]
		for _, it := range l.Items {
			if it.Done {
				removed++
			} else {
				kept = append(kept, it)
			}
		}
		l.Items = kept
		if removed > 0 {
			l.UpdatedAt = s.now()
		}
		return nil
	})
	return removed, err
}

// DeleteList removes a whole list and reports its item count.
func (s *Store) DeleteList(name string) (int, error) {
	name, err := cleanListName(name)
	if err != nil {
		return 0, err
	}
	removed := 0
	err = s.mutate(func(v *vault) error {
		i := findList(v, name)
		if i < 0 {
			return fmt.Errorf("%w: lista %q", ErrNotFound, name)
		}
		removed = len(v.Lists[i].Items)
		v.Lists = append(v.Lists[:i], v.Lists[i+1:]...)
		return nil
	})
	return removed, err
}

// ---------------------------------------------------------------------
// Task operations
// ---------------------------------------------------------------------

func cleanDue(due string) (string, error) {
	due = strings.TrimSpace(due)
	if due == "" {
		return "", nil
	}
	if _, err := time.Parse("2006-01-02", due); err != nil {
		return "", fmt.Errorf("%w: fecha_objetivo %q (usa AAAA-MM-DD, ej. 2026-12-20)", ErrInvalid, due)
	}
	return due, nil
}

// AddTask creates a flat task. An open task with the same normalized
// project+title is returned instead of duplicated (created=false),
// so repeating "agrega la tarea X" is harmless; a hecho twin does
// not block a fresh one.
func (s *Store) AddTask(in TaskInput) (task Task, created bool, err error) {
	project, err := cleanShort("proyecto", in.Project)
	if err != nil {
		return Task{}, false, err
	}
	title, err := cleanShort("título", in.Title)
	if err != nil {
		return Task{}, false, err
	}
	if title == "" {
		return Task{}, false, fmt.Errorf("%w: la tarea necesita título", ErrInvalid)
	}
	status := in.Status
	if status == "" {
		status = TaskPendiente
	}
	if !status.valid() {
		return Task{}, false, fmt.Errorf("%w: estado de tarea %q", ErrInvalid, status)
	}
	due, err := cleanDue(in.Due)
	if err != nil {
		return Task{}, false, err
	}
	progress, err := cleanText("último avance", in.LastProgress)
	if err != nil {
		return Task{}, false, err
	}
	err = s.mutate(func(v *vault) error {
		for _, t := range v.Tasks {
			if t.Status != TaskHecho && Normalize(t.Project) == Normalize(project) &&
				Normalize(t.Title) == Normalize(title) {
				task, created = t, false
				return nil
			}
		}
		if len(v.Tasks) >= maxTasks {
			return fmt.Errorf("%w: demasiadas tareas (máx %d); borra las hechas viejas", ErrInvalid, maxTasks)
		}
		now := s.now()
		task = Task{
			ID: newID("t", v.idTaken), Project: project, Title: title,
			Status: status, Due: due, LastProgress: progress,
			CreatedAt: now, UpdatedAt: now, Seq: v.seq(),
		}
		if status == TaskHecho {
			task.DoneAt = &now
		}
		v.Tasks = append(v.Tasks, task)
		created = true
		return nil
	})
	return task, created, err
}

// Tasks returns tasks matching the filter, ordered for action:
// earliest fecha_objetivo first (undated last), then most recently
// updated. Zero filter = all open tasks across projects.
func (s *Store) Tasks(f TaskFilter) ([]Task, error) {
	if f.Status != "" && !f.Status.valid() {
		return nil, fmt.Errorf("%w: estado de tarea %q", ErrInvalid, f.Status)
	}
	v, err := s.read()
	if err != nil {
		return nil, err
	}
	wantProject := Normalize(f.Project)
	out := []Task{}
	for _, t := range v.Tasks {
		if f.Project != "" && Normalize(t.Project) != wantProject {
			continue
		}
		if f.Status != "" {
			if t.Status != f.Status {
				continue
			}
		} else if !f.IncludeDone && t.Status == TaskHecho {
			continue
		}
		out = append(out, t)
	}
	sort.Slice(out, func(i, j int) bool {
		a, b := out[i], out[j]
		if (a.Due == "") != (b.Due == "") {
			return b.Due == "" // dated before undated
		}
		if a.Due != b.Due {
			return a.Due < b.Due
		}
		if !a.UpdatedAt.Equal(b.UpdatedAt) {
			return a.UpdatedAt.After(b.UpdatedAt)
		}
		return a.Seq > b.Seq
	})
	return out, nil
}

// Projects aggregates tasks per project, most open work first.
func (s *Store) Projects() ([]ProjectSummary, error) {
	v, err := s.read()
	if err != nil {
		return nil, err
	}
	byKey := map[string]*ProjectSummary{}
	var order []string
	for _, t := range v.Tasks {
		key := Normalize(t.Project)
		sum, ok := byKey[key]
		if !ok {
			sum = &ProjectSummary{Project: t.Project}
			byKey[key] = sum
			order = append(order, key)
		}
		switch t.Status {
		case TaskPendiente:
			sum.Pendientes++
		case TaskEnCurso:
			sum.EnCurso++
		case TaskEsperando:
			sum.Esperando++
		case TaskHecho:
			sum.Hechas++
		}
		if t.Status != TaskHecho && t.Due != "" &&
			(sum.NextDue == "" || t.Due < sum.NextDue) {
			sum.NextDue = t.Due
		}
	}
	out := make([]ProjectSummary, 0, len(order))
	for _, k := range order {
		out = append(out, *byKey[k])
	}
	open := func(p ProjectSummary) int { return p.Pendientes + p.EnCurso + p.Esperando }
	sort.Slice(out, func(i, j int) bool {
		if open(out[i]) != open(out[j]) {
			return open(out[i]) > open(out[j])
		}
		return Normalize(out[i].Project) < Normalize(out[j].Project)
	})
	return out, nil
}

// findTask resolves an id or unambiguous title fragment. Open tasks
// win over hecho ones when a fragment matches both ("marca hecha la
// de regar" after an older identical task was completed).
func findTask(v *vault, ref string) (int, error) {
	ref = strings.TrimSpace(ref)
	if ref == "" {
		return -1, fmt.Errorf("%w: falta la referencia de la tarea", ErrInvalid)
	}
	for i, t := range v.Tasks {
		if t.ID == ref {
			return i, nil
		}
	}
	want := Normalize(ref)
	var exact, partial []int
	for i, t := range v.Tasks {
		hay := Normalize(t.Project + " " + t.Title)
		switch {
		case Normalize(t.Title) == want || hay == want:
			exact = append(exact, i)
		case want != "" && strings.Contains(hay, want):
			partial = append(partial, i)
		}
	}
	pick := exact
	if len(pick) == 0 {
		pick = partial
	}
	if len(pick) > 1 {
		var open []int
		for _, i := range pick {
			if v.Tasks[i].Status != TaskHecho {
				open = append(open, i)
			}
		}
		if len(open) > 0 {
			pick = open
		}
	}
	switch len(pick) {
	case 1:
		return pick[0], nil
	case 0:
		return -1, fmt.Errorf("%w: ninguna tarea coincide con %q", ErrNotFound, ref)
	default:
		var names []string
		for _, i := range pick {
			t := v.Tasks[i]
			label := t.Title
			if t.Project != "" {
				label = t.Project + ": " + label
			}
			names = append(names, fmt.Sprintf("%s (%s, %s)", t.ID, label, t.Status))
		}
		return -1, fmt.Errorf("%w: %q coincide con %d tareas: %s", ErrAmbiguous, ref, len(pick), strings.Join(names, "; "))
	}
}

// GetTask returns one task by id or unambiguous fragment.
func (s *Store) GetTask(ref string) (Task, error) {
	v, err := s.read()
	if err != nil {
		return Task{}, err
	}
	i, err := findTask(v, ref)
	if err != nil {
		return Task{}, err
	}
	return v.Tasks[i], nil
}

// UpdateTask applies a patch to one task (id or unique fragment).
// Moving to hecho stamps DoneAt; leaving hecho clears it. Any real
// change bumps UpdatedAt.
func (s *Store) UpdateTask(ref string, patch TaskPatch) (Task, error) {
	// Validate everything before opening the mutation.
	var project, title, due, progress *string
	var status *TaskStatus
	if patch.Project != nil {
		p, err := cleanShort("proyecto", *patch.Project)
		if err != nil {
			return Task{}, err
		}
		project = &p
	}
	if patch.Title != nil {
		t, err := cleanShort("título", *patch.Title)
		if err != nil {
			return Task{}, err
		}
		if t == "" {
			return Task{}, fmt.Errorf("%w: la tarea necesita título", ErrInvalid)
		}
		title = &t
	}
	if patch.Status != nil {
		if !patch.Status.valid() {
			return Task{}, fmt.Errorf("%w: estado de tarea %q", ErrInvalid, *patch.Status)
		}
		status = patch.Status
	}
	if patch.Due != nil {
		d, err := cleanDue(*patch.Due)
		if err != nil {
			return Task{}, err
		}
		due = &d
	}
	if patch.LastProgress != nil {
		p, err := cleanText("último avance", *patch.LastProgress)
		if err != nil {
			return Task{}, err
		}
		progress = &p
	}
	var out Task
	err := s.mutate(func(v *vault) error {
		i, err := findTask(v, ref)
		if err != nil {
			return err
		}
		t := &v.Tasks[i]
		changed := false
		set := func(dst *string, val *string) {
			if val != nil && *dst != *val {
				*dst = *val
				changed = true
			}
		}
		set(&t.Project, project)
		set(&t.Title, title)
		set(&t.Due, due)
		set(&t.LastProgress, progress)
		if status != nil && t.Status != *status {
			t.Status = *status
			changed = true
			if *status == TaskHecho {
				now := s.now()
				t.DoneAt = &now
			} else {
				t.DoneAt = nil
			}
		}
		if changed {
			t.UpdatedAt = s.now()
			t.Seq = v.seq()
		}
		out = *t
		return nil
	})
	return out, err
}

// SetTaskStatus moves a task to a new status ("pasa la de regar a
// esperando"). Same-status is a no-op success.
func (s *Store) SetTaskStatus(ref string, status TaskStatus) (Task, error) {
	return s.UpdateTask(ref, TaskPatch{Status: &status})
}

// CompleteTask marks a task hecho.
func (s *Store) CompleteTask(ref string) (Task, error) {
	return s.SetTaskStatus(ref, TaskHecho)
}

// ProgressTask records the último avance. Reporting progress on a
// pendiente task also moves it to en_curso (work evidently started);
// esperando/hecho keep their status.
func (s *Store) ProgressTask(ref, avance string) (Task, error) {
	avance, err := cleanText("último avance", avance)
	if err != nil {
		return Task{}, err
	}
	if avance == "" {
		return Task{}, fmt.Errorf("%w: el avance no puede estar vacío", ErrInvalid)
	}
	var out Task
	err = s.mutate(func(v *vault) error {
		i, err := findTask(v, ref)
		if err != nil {
			return err
		}
		t := &v.Tasks[i]
		t.LastProgress = avance
		if t.Status == TaskPendiente {
			t.Status = TaskEnCurso
		}
		t.UpdatedAt = s.now()
		t.Seq = v.seq()
		out = *t
		return nil
	})
	return out, err
}

// DeleteTask removes a task outright.
func (s *Store) DeleteTask(ref string) (Task, error) {
	var out Task
	err := s.mutate(func(v *vault) error {
		i, err := findTask(v, ref)
		if err != nil {
			return err
		}
		out = v.Tasks[i]
		v.Tasks = append(v.Tasks[:i], v.Tasks[i+1:]...)
		return nil
	})
	return out, err
}

// Stats is the cheap vault overview for a status line: counts by
// kind, 0 tokens, one file read.
type Stats struct {
	NotesActivas      int
	NotesReemplazadas int
	NotesArchivadas   int
	Lists             int
	ItemsPending      int
	ItemsDone         int
	TasksOpen         int
	TasksHechas       int
}

// Stats counts the vault contents.
func (s *Store) Stats() (Stats, error) {
	v, err := s.read()
	if err != nil {
		return Stats{}, err
	}
	var st Stats
	for _, n := range v.Notes {
		switch n.Status {
		case NoteActiva:
			st.NotesActivas++
		case NoteReemplazada:
			st.NotesReemplazadas++
		case NoteArchivada:
			st.NotesArchivadas++
		}
	}
	st.Lists = len(v.Lists)
	for _, l := range v.Lists {
		for _, it := range l.Items {
			if it.Done {
				st.ItemsDone++
			} else {
				st.ItemsPending++
			}
		}
	}
	for _, t := range v.Tasks {
		if t.Status == TaskHecho {
			st.TasksHechas++
		} else {
			st.TasksOpen++
		}
	}
	return st, nil
}
