// Package project is Chase's persistent project mode ("modo
// proyecto"): one JSON file holding the owner's projects — goal
// (objetivo), files (archivos), tasks (tareas), verifications
// (verificaciones), status (estado) and next step (siguiente paso) —
// so a multi-day piece of work survives between chats and channels
// instead of living only in conversation history. internal/agent
// maps Spanish natural language ("crea el proyecto del libro",
// "agrega la tarea de revisar el capítulo 3", "¿en qué va el
// proyecto?") onto this API; every operation is deterministic and
// costs 0 tokens.
//
// Exactly one project is activo at a time: that is the current
// project, and operations that omit the project name act on it.
// Creating or opening a project pauses the previously active one;
// closing the active one leaves no current project until another is
// opened. Persistence mirrors internal/notes: every mutation is a
// read-modify-write cycle under the cross-process file lock, saved
// atomically (temp + rename, 0600) and stamped with schema_version
// via internal/statefile. A file written by a newer Chase fails
// closed instead of being silently downgraded.
package project

import (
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
	"unicode/utf8"

	"github.com/iglm/chase/internal/statefile"
)

// SchemaVersion is the on-disk format version this package writes.
const SchemaVersion = 1

// Sentinel errors; wrap-check with errors.Is. Messages are in Spanish
// because the agent can relay them to the owner almost verbatim.
var (
	// ErrNotFound: no project/task matches the reference, or there is
	// no active project when one was required.
	ErrNotFound = errors.New("project: no encontrado")
	// ErrAmbiguous: a fragment matches several projects/tasks; the
	// error message lists the candidates so the agent can ask.
	ErrAmbiguous = errors.New("project: referencia ambigua")
	// ErrExists: a project with that name already exists.
	ErrExists = errors.New("project: el proyecto ya existe")
	// ErrInvalid: validation failed (empty name/goal/title, unknown
	// status/result, size cap exceeded...).
	ErrInvalid = errors.New("project: dato inválido")
)

// Size caps keep the file small enough to rewrite on every mutation.
const (
	maxProjects      = 200
	maxTasks         = 1000 // per project
	maxVerifications = 1000 // per project
	maxFiles         = 500  // per project
	maxNameRunes     = 120
	maxShortRunes    = 300  // goal, next step, task title, file path
	maxLongRunes     = 2000 // notes and evidence
)

// Status is a project's lifecycle. At most one project is activo:
// the current one. Pausado projects wait; cerrado projects are done
// but can be reopened with Open.
type Status string

const (
	StatusActivo  Status = "activo"
	StatusPausado Status = "pausado"
	StatusCerrado Status = "cerrado"
)

func (s Status) valid() bool {
	return s == StatusActivo || s == StatusPausado || s == StatusCerrado
}

// ParseStatus maps owner/agent words onto a Status. Empty returns "".
func ParseStatus(s string) (Status, error) {
	switch Normalize(s) {
	case "":
		return "", nil
	case "activo", "activa", "abierto", "abierta", "en curso":
		return StatusActivo, nil
	case "pausado", "pausada", "en pausa":
		return StatusPausado, nil
	case "cerrado", "cerrada", "terminado", "terminada", "finalizado", "finalizada":
		return StatusCerrado, nil
	}
	return "", fmt.Errorf("%w: estado de proyecto %q (usa activo, pausado o cerrado)", ErrInvalid, s)
}

// TaskStatus is a task's lifecycle inside a project.
type TaskStatus string

const (
	TaskPendiente TaskStatus = "pendiente"
	TaskEnCurso   TaskStatus = "en_curso"
	TaskHecha     TaskStatus = "hecha"
	TaskBloqueada TaskStatus = "bloqueada"
)

func (s TaskStatus) valid() bool {
	return s == TaskPendiente || s == TaskEnCurso || s == TaskHecha || s == TaskBloqueada
}

// ParseTaskStatus maps owner/agent words onto a TaskStatus. Empty
// returns "".
func ParseTaskStatus(s string) (TaskStatus, error) {
	switch Normalize(s) {
	case "":
		return "", nil
	case "pendiente", "por hacer", "sin empezar":
		return TaskPendiente, nil
	case "en curso", "en progreso", "empezada", "empezado", "haciendo":
		return TaskEnCurso, nil
	case "hecha", "hecho", "terminada", "terminado", "completada", "completado", "lista", "listo":
		return TaskHecha, nil
	case "bloqueada", "bloqueado", "trabada", "trabado":
		return TaskBloqueada, nil
	}
	return "", fmt.Errorf("%w: estado de tarea %q (usa pendiente, en_curso, hecha o bloqueada)", ErrInvalid, s)
}

// VerificationResult is the outcome recorded for one verification:
// the check was run and passed (ok), was run and failed (fallo), or
// is still owed (pendiente).
type VerificationResult string

const (
	VerificationOK        VerificationResult = "ok"
	VerificationFallo     VerificationResult = "fallo"
	VerificationPendiente VerificationResult = "pendiente"
)

func (r VerificationResult) valid() bool {
	return r == VerificationOK || r == VerificationFallo || r == VerificationPendiente
}

// ParseVerificationResult maps owner/agent words onto a
// VerificationResult. Empty means pendiente: recording a check that
// still has to run is the common case.
func ParseVerificationResult(s string) (VerificationResult, error) {
	switch Normalize(s) {
	case "", "pendiente", "por verificar", "sin verificar":
		return VerificationPendiente, nil
	case "ok", "aprobada", "aprobado", "paso", "pasada", "pasado", "bien", "correcta", "correcto":
		return VerificationOK, nil
	case "fallo", "fallada", "fallado", "no paso", "mal", "error":
		return VerificationFallo, nil
	}
	return "", fmt.Errorf("%w: resultado de verificación %q (usa ok, fallo o pendiente)", ErrInvalid, s)
}

// Task is one unit of work inside a project. ID is short and stable
// ("t1", "t2", ... per project) so the owner can say "marca la t3
// como hecha".
type Task struct {
	ID        string     `json:"id"`
	Title     string     `json:"titulo"`
	Status    TaskStatus `json:"estado"`
	Note      string     `json:"nota,omitempty"`
	CreatedAt time.Time  `json:"creada"`
	UpdatedAt time.Time  `json:"actualizada"`
	DoneAt    *time.Time `json:"terminada,omitempty"`
}

// Verification is one recorded check: what was verified, how it came
// out, and the evidence (command output, file, link...) backing it.
type Verification struct {
	ID          string             `json:"id"` // "v1", "v2", ... per project
	Description string             `json:"descripcion"`
	Result      VerificationResult `json:"resultado"`
	Evidence    string             `json:"evidencia,omitempty"`
	CreatedAt   time.Time          `json:"creada"`
}

// Project is one persistent project. Files are paths/names as the
// owner gave them (existence is not required: a file may be planned
// before it exists). NextStep is the single next action, kept
// explicit so resuming never starts from "¿en qué íbamos?".
type Project struct {
	Name          string         `json:"nombre"`
	Goal          string         `json:"objetivo"`
	Status        Status         `json:"estado"`
	Files         []string       `json:"archivos,omitempty"`
	Tasks         []Task         `json:"tareas"`
	Verifications []Verification `json:"verificaciones"`
	NextStep      string         `json:"siguiente_paso,omitempty"`
	CreatedAt     time.Time      `json:"creado"`
	UpdatedAt     time.Time      `json:"actualizado"`
	ClosedAt      *time.Time     `json:"cerrado,omitempty"`
}

// Summary is a project's state at a glance, with Text ready for the
// agent to relay in Spanish almost verbatim.
type Summary struct {
	Project            Project
	TasksTotal         int
	TasksPendientes    int
	TasksEnCurso       int
	TasksHechas        int
	TasksBloqueadas    int
	VerificationsTotal int
	VerificationsOK    int
	VerificationsFallo int
	VerificationsPend  int
	ProgressPercent    int // hecha tasks / total tasks; 0 when no tasks
	Text               string
}

func (s Summary) String() string { return s.Text }

// Store is the projects-file handle. Path is the JSON file; Now is
// injectable for tests (nil means time.Now). Safe for concurrent
// use, including from several Chase processes sharing the file.
type Store struct {
	Path string
	Now  func() time.Time

	mu sync.Mutex // serializes this process; statefile lock does the rest
}

// New returns a Store persisting at path (created on first write).
func New(path string) *Store { return &Store{Path: path} }

// FromEnv mirrors notes.FromEnv: CHASE_PROJECT_PATH wins, otherwise
// proyectos.json next to the given state file (e.g. the ledger).
func FromEnv(statePath string) *Store {
	p := os.Getenv("CHASE_PROJECT_PATH")
	if p == "" {
		p = filepath.Join(filepath.Dir(statePath), "proyectos.json")
	}
	return New(p)
}

func (s *Store) now() time.Time {
	if s.Now != nil {
		return s.Now()
	}
	return time.Now()
}

// file is the whole on-disk document (schema_version is stamped by
// statefile.MarshalWithSchemaVersion, not a field here). The current
// project is derived: the one with Status activo.
type file struct {
	Projects []Project `json:"proyectos"`
}

func (f *file) normalize() {
	if f.Projects == nil {
		f.Projects = []Project{}
	}
	for i := range f.Projects {
		if f.Projects[i].Tasks == nil {
			f.Projects[i].Tasks = []Task{}
		}
		if f.Projects[i].Verifications == nil {
			f.Projects[i].Verifications = []Verification{}
		}
	}
}

// validate fails closed on a hand-corrupted file (duplicate names,
// unknown statuses, two active projects) rather than guessing and
// re-saving the damage.
func (f *file) validate() error {
	seen := map[string]bool{}
	active := 0
	for _, p := range f.Projects {
		key := Normalize(p.Name)
		if key == "" || seen[key] {
			return fmt.Errorf("%w: proyecto con nombre vacío o duplicado %q", ErrInvalid, p.Name)
		}
		seen[key] = true
		if !p.Status.valid() {
			return fmt.Errorf("%w: proyecto %q con estado desconocido %q", ErrInvalid, p.Name, p.Status)
		}
		if p.Status == StatusActivo {
			active++
		}
		taskIDs := map[string]bool{}
		for _, t := range p.Tasks {
			if t.ID == "" || taskIDs[t.ID] {
				return fmt.Errorf("%w: tarea con id vacío o duplicado %q en %q", ErrInvalid, t.ID, p.Name)
			}
			taskIDs[t.ID] = true
			if !t.Status.valid() {
				return fmt.Errorf("%w: tarea %s con estado desconocido %q", ErrInvalid, t.ID, t.Status)
			}
		}
		verIDs := map[string]bool{}
		for _, v := range p.Verifications {
			if v.ID == "" || verIDs[v.ID] {
				return fmt.Errorf("%w: verificación con id vacío o duplicado %q en %q", ErrInvalid, v.ID, p.Name)
			}
			verIDs[v.ID] = true
			if !v.Result.valid() {
				return fmt.Errorf("%w: verificación %s con resultado desconocido %q", ErrInvalid, v.ID, v.Result)
			}
		}
	}
	if active > 1 {
		return fmt.Errorf("%w: hay %d proyectos activos y solo puede haber uno", ErrInvalid, active)
	}
	return nil
}

func (s *Store) load() (*file, error) {
	if strings.TrimSpace(s.Path) == "" {
		return nil, fmt.Errorf("%w: Store sin Path", ErrInvalid)
	}
	b, err := os.ReadFile(s.Path)
	if os.IsNotExist(err) {
		f := &file{}
		f.normalize()
		return f, nil
	}
	if err != nil {
		return nil, err
	}
	if len(strings.TrimSpace(string(b))) == 0 {
		f := &file{}
		f.normalize()
		return f, nil
	}
	if err := statefile.EnsureSupportedSchema(b, SchemaVersion); err != nil {
		return nil, fmt.Errorf("proyectos.json: %w", err)
	}
	f := &file{}
	if err := json.Unmarshal(b, f); err != nil {
		return nil, fmt.Errorf("proyectos.json corrupto: %w", err)
	}
	f.normalize()
	if err := f.validate(); err != nil {
		return nil, fmt.Errorf("proyectos.json: %w", err)
	}
	return f, nil
}

// save writes the file atomically (temp + rename, 0600) with its
// schema_version stamp. Callers hold the lock.
func (s *Store) save(f *file) error {
	f.normalize()
	b, err := statefile.MarshalWithSchemaVersion(SchemaVersion, f)
	if err != nil {
		return err
	}
	// Indent for human inspection: the owner may open this file.
	var pretty json.RawMessage = b
	indented, err := json.MarshalIndent(pretty, "", "  ")
	if err == nil {
		b = indented
	}
	return statefile.WriteAtomic(s.Path, append(b, '\n'))
}

// mutate runs one read-modify-write cycle under the cross-process
// file lock. If fn returns an error, nothing is written; a no-op
// mutation does not rewrite the file (mtime churn looks like change
// to sync/backup tooling).
func (s *Store) mutate(fn func(f *file) error) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if strings.TrimSpace(s.Path) == "" {
		return fmt.Errorf("%w: Store sin Path", ErrInvalid)
	}
	return statefile.WithFileLock(s.Path, 0, 0, func() error {
		f, err := s.load()
		if err != nil {
			return err
		}
		before, _ := json.Marshal(f)
		if err := fn(f); err != nil {
			return err
		}
		after, _ := json.Marshal(f)
		if string(before) == string(after) {
			return nil
		}
		return s.save(f)
	})
}

func (s *Store) read() (*file, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.load()
}

// ---------------------------------------------------------------------
// Reference resolution
// ---------------------------------------------------------------------

// resolveIndex maps a project reference onto an index in f. Empty ref
// means the active project. Exact normalized name wins; otherwise a
// unique normalized fragment matches; several fragments are
// ErrAmbiguous with candidates listed.
func resolveIndex(f *file, ref string) (int, error) {
	ref = strings.TrimSpace(ref)
	if ref == "" {
		for i, p := range f.Projects {
			if p.Status == StatusActivo {
				return i, nil
			}
		}
		return -1, fmt.Errorf("%w: no hay proyecto activo (crea uno o abre uno existente)", ErrNotFound)
	}
	folded := Normalize(ref)
	if folded == "" {
		return -1, fmt.Errorf("%w: referencia %q", ErrInvalid, ref)
	}
	var partial []int
	for i, p := range f.Projects {
		if Normalize(p.Name) == folded {
			return i, nil
		}
		if strings.Contains(Normalize(p.Name), folded) {
			partial = append(partial, i)
		}
	}
	switch len(partial) {
	case 1:
		return partial[0], nil
	case 0:
		return -1, fmt.Errorf("%w: proyecto %q", ErrNotFound, ref)
	default:
		names := make([]string, len(partial))
		for i, idx := range partial {
			names[i] = f.Projects[idx].Name
		}
		sort.Strings(names)
		return -1, fmt.Errorf("%w: %q coincide con %s", ErrAmbiguous, ref, strings.Join(names, ", "))
	}
}

// resolveTask maps a task reference (id "t3" or unique title
// fragment) onto an index in p.Tasks.
func resolveTask(p *Project, ref string) (int, error) {
	ref = strings.TrimSpace(ref)
	if ref == "" {
		return -1, fmt.Errorf("%w: referencia de tarea vacía", ErrInvalid)
	}
	for i, t := range p.Tasks {
		if strings.EqualFold(t.ID, ref) {
			return i, nil
		}
	}
	folded := Normalize(ref)
	var partial []int
	for i, t := range p.Tasks {
		if Normalize(t.Title) == folded {
			return i, nil
		}
		if strings.Contains(Normalize(t.Title), folded) {
			partial = append(partial, i)
		}
	}
	switch len(partial) {
	case 1:
		return partial[0], nil
	case 0:
		return -1, fmt.Errorf("%w: tarea %q en el proyecto %q", ErrNotFound, ref, p.Name)
	default:
		labels := make([]string, len(partial))
		for i, idx := range partial {
			labels[i] = p.Tasks[idx].ID + " " + p.Tasks[idx].Title
		}
		return -1, fmt.Errorf("%w: tarea %q coincide con %s", ErrAmbiguous, ref, strings.Join(labels, "; "))
	}
}

// pauseActiveLocked pauses whichever project is activo (except
// exceptIdx), enforcing the one-active invariant. Callers hold the
// lock. The paused project's UpdatedAt is left alone: being displaced
// is not work on it.
func pauseActiveLocked(f *file, exceptIdx int) {
	for i := range f.Projects {
		if i != exceptIdx && f.Projects[i].Status == StatusActivo {
			f.Projects[i].Status = StatusPausado
		}
	}
}

func checkText(field, value string, maxRunes int, required bool) (string, error) {
	value = strings.TrimSpace(value)
	if required && value == "" {
		return "", fmt.Errorf("%w: falta %s", ErrInvalid, field)
	}
	if utf8.RuneCountInString(value) > maxRunes {
		return "", fmt.Errorf("%w: %s demasiado largo (máx. %d caracteres)", ErrInvalid, field, maxRunes)
	}
	for _, r := range value {
		if unicode.IsControl(r) && r != '\n' && r != '\t' {
			return "", fmt.Errorf("%w: %s contiene caracteres de control", ErrInvalid, field)
		}
	}
	return value, nil
}

// ---------------------------------------------------------------------
// Project lifecycle
// ---------------------------------------------------------------------

// Create registers a new project and makes it the active one (the
// previously active project, if any, becomes pausado). A name that
// already exists — accent/case-insensitively — is ErrExists: use
// Open to resume it instead of silently duplicating it.
func (s *Store) Create(name, goal string) (Project, error) {
	name, err := checkText("el nombre del proyecto", name, maxNameRunes, true)
	if err != nil {
		return Project{}, err
	}
	goal, err = checkText("el objetivo del proyecto", goal, maxShortRunes, true)
	if err != nil {
		return Project{}, err
	}
	var created Project
	err = s.mutate(func(f *file) error {
		if len(f.Projects) >= maxProjects {
			return fmt.Errorf("%w: ya hay %d proyectos (máx.)", ErrInvalid, maxProjects)
		}
		for _, p := range f.Projects {
			if Normalize(p.Name) == Normalize(name) {
				return fmt.Errorf("%w: %q ya existe (ábrelo para retomarlo)", ErrExists, p.Name)
			}
		}
		now := s.now()
		pauseActiveLocked(f, -1)
		created = Project{
			Name:          name,
			Goal:          goal,
			Status:        StatusActivo,
			Tasks:         []Task{},
			Verifications: []Verification{},
			CreatedAt:     now,
			UpdatedAt:     now,
		}
		f.Projects = append(f.Projects, created)
		return nil
	})
	return created, err
}

// Open makes an existing project the active one, resuming it from
// pausado or cerrado (ClosedAt is cleared). The previously active
// project becomes pausado. Opening the already-active project is a
// no-op that returns it.
func (s *Store) Open(ref string) (Project, error) {
	if strings.TrimSpace(ref) == "" {
		return Project{}, fmt.Errorf("%w: falta el nombre del proyecto a abrir", ErrInvalid)
	}
	var opened Project
	err := s.mutate(func(f *file) error {
		idx, err := resolveIndex(f, ref)
		if err != nil {
			return err
		}
		pauseActiveLocked(f, idx)
		p := &f.Projects[idx]
		if p.Status != StatusActivo {
			p.Status = StatusActivo
			p.ClosedAt = nil
			p.UpdatedAt = s.now()
		}
		opened = *p
		return nil
	})
	return opened, err
}

// Close marks a project cerrado (empty ref means the active one).
// Closing the active project leaves no current project. Closing an
// already-cerrado project returns it unchanged: in chat, repeating
// "cierra el proyecto" is not an error worth scolding about.
func (s *Store) Close(ref string) (Project, error) {
	var closed Project
	err := s.mutate(func(f *file) error {
		idx, err := resolveIndex(f, ref)
		if err != nil {
			return err
		}
		p := &f.Projects[idx]
		if p.Status != StatusCerrado {
			now := s.now()
			p.Status = StatusCerrado
			p.ClosedAt = &now
			p.UpdatedAt = now
		}
		closed = *p
		return nil
	})
	return closed, err
}

// Pause marks a project pausado (empty ref means the active one),
// leaving no current project when the active one is paused. Pausing
// a cerrado project is ErrInvalid: closed is closed until reopened.
func (s *Store) Pause(ref string) (Project, error) {
	var paused Project
	err := s.mutate(func(f *file) error {
		idx, err := resolveIndex(f, ref)
		if err != nil {
			return err
		}
		p := &f.Projects[idx]
		if p.Status == StatusCerrado {
			return fmt.Errorf("%w: el proyecto %q está cerrado (ábrelo para retomarlo)", ErrInvalid, p.Name)
		}
		if p.Status != StatusPausado {
			p.Status = StatusPausado
			p.UpdatedAt = s.now()
		}
		paused = *p
		return nil
	})
	return paused, err
}

// Current returns the active project; ok=false when none is active.
func (s *Store) Current() (Project, bool, error) {
	f, err := s.read()
	if err != nil {
		return Project{}, false, err
	}
	for _, p := range f.Projects {
		if p.Status == StatusActivo {
			return p, true, nil
		}
	}
	return Project{}, false, nil
}

// Get returns one project by reference (empty ref = active).
func (s *Store) Get(ref string) (Project, error) {
	f, err := s.read()
	if err != nil {
		return Project{}, err
	}
	idx, err := resolveIndex(f, ref)
	if err != nil {
		return Project{}, err
	}
	return f.Projects[idx], nil
}

// List returns every project, most recently updated first.
func (s *Store) List() ([]Project, error) {
	f, err := s.read()
	if err != nil {
		return nil, err
	}
	projects := append([]Project{}, f.Projects...)
	sort.Slice(projects, func(i, j int) bool {
		if !projects[i].UpdatedAt.Equal(projects[j].UpdatedAt) {
			return projects[i].UpdatedAt.After(projects[j].UpdatedAt)
		}
		return projects[i].Name < projects[j].Name
	})
	return projects, nil
}

// SetGoal replaces a project's goal (empty ref = active).
func (s *Store) SetGoal(ref, goal string) (Project, error) {
	goal, err := checkText("el objetivo del proyecto", goal, maxShortRunes, true)
	if err != nil {
		return Project{}, err
	}
	return s.updateProject(ref, func(p *Project) error {
		p.Goal = goal
		return nil
	})
}

// SetNextStep records the single next action (empty ref = active).
// An empty step clears it.
func (s *Store) SetNextStep(ref, step string) (Project, error) {
	step, err := checkText("el siguiente paso", step, maxShortRunes, false)
	if err != nil {
		return Project{}, err
	}
	return s.updateProject(ref, func(p *Project) error {
		p.NextStep = step
		return nil
	})
}

// AddFile attaches a file path/name to a project (empty ref =
// active). Duplicates (accent/case-insensitive) are ignored and the
// project is returned unchanged. Existence on disk is not required.
func (s *Store) AddFile(ref, path string) (Project, error) {
	path, err := checkText("la ruta del archivo", path, maxShortRunes, true)
	if err != nil {
		return Project{}, err
	}
	return s.updateProject(ref, func(p *Project) error {
		for _, existing := range p.Files {
			if Normalize(existing) == Normalize(path) {
				return nil
			}
		}
		if len(p.Files) >= maxFiles {
			return fmt.Errorf("%w: el proyecto ya tiene %d archivos (máx.)", ErrInvalid, maxFiles)
		}
		p.Files = append(p.Files, path)
		return nil
	})
}

// updateProject applies fn to the referenced project and bumps its
// UpdatedAt. Mutating a cerrado project is allowed (recording a late
// verification, fixing the goal) and does not reopen it.
func (s *Store) updateProject(ref string, fn func(p *Project) error) (Project, error) {
	var updated Project
	err := s.mutate(func(f *file) error {
		idx, err := resolveIndex(f, ref)
		if err != nil {
			return err
		}
		p := &f.Projects[idx]
		if err := fn(p); err != nil {
			return err
		}
		p.UpdatedAt = s.now()
		updated = *p
		return nil
	})
	return updated, err
}

// ---------------------------------------------------------------------
// Tasks and verifications
// ---------------------------------------------------------------------

// nextID returns the next sequential id with the given prefix
// ("t"/"v") not already taken, so ids are never reused even after
// hand edits.
func nextID(prefix string, taken map[string]bool) string {
	for i := 1; ; i++ {
		id := fmt.Sprintf("%s%d", prefix, i)
		if !taken[id] {
			return id
		}
	}
}

// AddTask adds a pendiente task to a project (empty ref = active).
func (s *Store) AddTask(ref, title string) (Task, error) {
	title, err := checkText("el título de la tarea", title, maxShortRunes, true)
	if err != nil {
		return Task{}, err
	}
	var task Task
	_, err = s.updateProject(ref, func(p *Project) error {
		if len(p.Tasks) >= maxTasks {
			return fmt.Errorf("%w: el proyecto ya tiene %d tareas (máx.)", ErrInvalid, maxTasks)
		}
		taken := map[string]bool{}
		for _, t := range p.Tasks {
			taken[t.ID] = true
		}
		now := s.now()
		task = Task{
			ID:        nextID("t", taken),
			Title:     title,
			Status:    TaskPendiente,
			CreatedAt: now,
			UpdatedAt: now,
		}
		p.Tasks = append(p.Tasks, task)
		return nil
	})
	return task, err
}

// SetTaskStatus moves a task (id or unique title fragment) to a new
// status in a project (empty ref = active). Hecha stamps DoneAt;
// leaving hecha clears it. An optional note replaces the task note
// when non-empty (e.g. why it is bloqueada).
func (s *Store) SetTaskStatus(ref, taskRef string, status TaskStatus, note string) (Task, error) {
	if !status.valid() {
		return Task{}, fmt.Errorf("%w: estado de tarea %q (usa pendiente, en_curso, hecha o bloqueada)", ErrInvalid, status)
	}
	note, err := checkText("la nota de la tarea", note, maxLongRunes, false)
	if err != nil {
		return Task{}, err
	}
	var task Task
	_, err = s.updateProject(ref, func(p *Project) error {
		idx, err := resolveTask(p, taskRef)
		if err != nil {
			return err
		}
		t := &p.Tasks[idx]
		now := s.now()
		t.Status = status
		t.UpdatedAt = now
		if status == TaskHecha {
			t.DoneAt = &now
		} else {
			t.DoneAt = nil
		}
		if note != "" {
			t.Note = note
		}
		task = *t
		return nil
	})
	return task, err
}

// CompleteTask marks a task hecha (empty ref = active project).
func (s *Store) CompleteTask(ref, taskRef string) (Task, error) {
	return s.SetTaskStatus(ref, taskRef, TaskHecha, "")
}

// AddVerification records a verification in a project (empty ref =
// active). Result "" means pendiente. Evidence is free text: the
// command that was run, its output, a file, a link.
func (s *Store) AddVerification(ref, description string, result VerificationResult, evidence string) (Verification, error) {
	description, err := checkText("la descripción de la verificación", description, maxShortRunes, true)
	if err != nil {
		return Verification{}, err
	}
	if result == "" {
		result = VerificationPendiente
	}
	if !result.valid() {
		return Verification{}, fmt.Errorf("%w: resultado de verificación %q (usa ok, fallo o pendiente)", ErrInvalid, result)
	}
	evidence, err = checkText("la evidencia", evidence, maxLongRunes, false)
	if err != nil {
		return Verification{}, err
	}
	var verification Verification
	_, err = s.updateProject(ref, func(p *Project) error {
		if len(p.Verifications) >= maxVerifications {
			return fmt.Errorf("%w: el proyecto ya tiene %d verificaciones (máx.)", ErrInvalid, maxVerifications)
		}
		taken := map[string]bool{}
		for _, v := range p.Verifications {
			taken[v.ID] = true
		}
		verification = Verification{
			ID:          nextID("v", taken),
			Description: description,
			Result:      result,
			Evidence:    evidence,
			CreatedAt:   s.now(),
		}
		p.Verifications = append(p.Verifications, verification)
		return nil
	})
	return verification, err
}

// ---------------------------------------------------------------------
// Summary
// ---------------------------------------------------------------------

// Summary returns the state-at-a-glance of a project (empty ref =
// active), including a Spanish Text the agent can relay verbatim.
func (s *Store) Summary(ref string) (Summary, error) {
	p, err := s.Get(ref)
	if err != nil {
		return Summary{}, err
	}
	return Summarize(p), nil
}

// Summarize computes a Summary from a Project value. Pure function.
func Summarize(p Project) Summary {
	sum := Summary{Project: p, TasksTotal: len(p.Tasks), VerificationsTotal: len(p.Verifications)}
	for _, t := range p.Tasks {
		switch t.Status {
		case TaskPendiente:
			sum.TasksPendientes++
		case TaskEnCurso:
			sum.TasksEnCurso++
		case TaskHecha:
			sum.TasksHechas++
		case TaskBloqueada:
			sum.TasksBloqueadas++
		}
	}
	for _, v := range p.Verifications {
		switch v.Result {
		case VerificationOK:
			sum.VerificationsOK++
		case VerificationFallo:
			sum.VerificationsFallo++
		case VerificationPendiente:
			sum.VerificationsPend++
		}
	}
	if sum.TasksTotal > 0 {
		sum.ProgressPercent = sum.TasksHechas * 100 / sum.TasksTotal
	}
	sum.Text = renderSummaryText(p, sum)
	return sum
}

func renderSummaryText(p Project, sum Summary) string {
	var b strings.Builder
	fmt.Fprintf(&b, "Proyecto «%s» (%s)\n", p.Name, p.Status)
	fmt.Fprintf(&b, "Objetivo: %s\n", p.Goal)
	if sum.TasksTotal == 0 {
		b.WriteString("Tareas: ninguna todavía\n")
	} else {
		fmt.Fprintf(&b, "Tareas: %d/%d hechas (%d%%) — %d en curso, %d pendientes, %d bloqueadas\n",
			sum.TasksHechas, sum.TasksTotal, sum.ProgressPercent,
			sum.TasksEnCurso, sum.TasksPendientes, sum.TasksBloqueadas)
	}
	if sum.VerificationsTotal == 0 {
		b.WriteString("Verificaciones: ninguna todavía\n")
	} else {
		fmt.Fprintf(&b, "Verificaciones: %d ok, %d con fallo, %d pendientes\n",
			sum.VerificationsOK, sum.VerificationsFallo, sum.VerificationsPend)
	}
	if len(p.Files) > 0 {
		fmt.Fprintf(&b, "Archivos: %s\n", strings.Join(p.Files, ", "))
	}
	if strings.TrimSpace(p.NextStep) != "" {
		fmt.Fprintf(&b, "Siguiente paso: %s\n", p.NextStep)
	}
	open := make([]Task, 0, len(p.Tasks))
	for _, t := range p.Tasks {
		if t.Status != TaskHecha {
			open = append(open, t)
		}
	}
	if len(open) > 0 {
		b.WriteString("Por hacer:\n")
		shown := open
		if len(shown) > 5 {
			shown = shown[:5]
		}
		for _, t := range shown {
			fmt.Fprintf(&b, "- %s %s (%s)\n", t.ID, t.Title, t.Status)
		}
		if len(open) > len(shown) {
			fmt.Fprintf(&b, "- … y %d más\n", len(open)-len(shown))
		}
	}
	return strings.TrimRight(b.String(), "\n")
}

// ---------------------------------------------------------------------
// Text normalization (Spanish-friendly, deterministic)
// ---------------------------------------------------------------------

var accentFold = map[rune]rune{
	'á': 'a', 'é': 'e', 'í': 'i', 'ó': 'o', 'ú': 'u', 'ü': 'u', 'ñ': 'n',
	'à': 'a', 'è': 'e', 'ì': 'i', 'ò': 'o', 'ù': 'u',
	'ä': 'a', 'ë': 'e', 'ï': 'i', 'ö': 'o',
	'â': 'a', 'ê': 'e', 'î': 'i', 'ô': 'o', 'û': 'u',
	'ç': 'c',
}

// Normalize folds a string for comparison: lowercase, accents
// stripped ("café" = "cafe"), punctuation turned into spaces,
// whitespace collapsed. Exported so the agent can apply the exact
// same comparison this package uses. Note "en_curso" normalizes to
// "en curso", which is why ParseTaskStatus accepts both spellings.
func Normalize(s string) string {
	var b strings.Builder
	space := false
	for _, r := range strings.TrimSpace(s) {
		r = unicode.ToLower(r)
		if folded, ok := accentFold[r]; ok {
			r = folded
		}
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
