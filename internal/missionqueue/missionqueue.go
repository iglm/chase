// Package missionqueue is Chase's S/M/L mission queue: missions are
// registered before they run, ordered S then M then L with FIFO inside
// each size (paused work resumes first), move through the five house
// states, and can only complete with evidence attached. Stdlib only,
// one JSON file written atomically under a cross-process lock; every
// write is verified by re-reading before it is reported done.
package missionqueue

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

var (
	ErrNotFound       = errors.New("missionqueue: mission not found")
	ErrBusy           = errors.New("missionqueue: another mission is already en_progreso")
	ErrBadTransition  = errors.New("missionqueue: transition not allowed")
	ErrEvidenceNeeded = errors.New("missionqueue: completada requires evidence")
	ErrReasonNeeded   = errors.New("missionqueue: bloqueada requires a reason")
	ErrLockTimeout    = errors.New("missionqueue: lock timeout")
)

// DefaultStaleAfter: an en_progreso mission untouched this long is
// frozen and gets bloqueada por timeout (house heartbeat rule).
const DefaultStaleAfter = 25 * time.Minute

const (
	defaultLockTimeout = 5 * time.Second
	lockStaleAfter     = 30 * time.Second
)

// Size is the S/M/L estimate that drives queue order.
type Size string

const (
	S Size = "S"
	M Size = "M"
	L Size = "L"
)

func (s Size) Valid() bool { return s == S || s == M || s == L }

// rank orders sizes: S first, then M, then L.
func (s Size) rank() int {
	switch s {
	case S:
		return 0
	case M:
		return 1
	default:
		return 2
	}
}

// State is one of the five house states; no other value is ever stored.
type State string

const (
	Pendiente  State = "pendiente"
	EnProgreso State = "en_progreso"
	Pausada    State = "pausada"
	Completada State = "completada"
	Bloqueada  State = "bloqueada"
)

func (s State) Valid() bool {
	switch s {
	case Pendiente, EnProgreso, Pausada, Completada, Bloqueada:
		return true
	}
	return false
}

// allowed is the state machine. Completada is terminal; bloqueada can
// be re-queued once the blocker clears; pausada resumes or re-queues.
var allowed = map[State][]State{
	Pendiente:  {EnProgreso, Pausada, Bloqueada},
	EnProgreso: {Pausada, Completada, Bloqueada, Pendiente},
	Pausada:    {EnProgreso, Pendiente, Bloqueada},
	Bloqueada:  {Pendiente, Pausada},
	Completada: {},
}

func canTransition(from, to State) bool {
	for _, s := range allowed[from] {
		if s == to {
			return true
		}
	}
	return false
}

// Evidence proves a step happened: a reference (path, URL, commit,
// message id) and, for files, the SHA-256 at attach time.
type Evidence struct {
	Kind   string    `json:"kind"` // e.g. file, commit, link, progress, test
	Ref    string    `json:"ref"`
	SHA256 string    `json:"sha256,omitempty"`
	Note   string    `json:"note,omitempty"`
	At     time.Time `json:"at"`
}

// Transition is one audited state change.
type Transition struct {
	From   State     `json:"from"`
	To     State     `json:"to"`
	Actor  string    `json:"actor,omitempty"`
	Reason string    `json:"reason,omitempty"`
	At     time.Time `json:"at"`
}

// Mission is one queued unit of work.
type Mission struct {
	ID        string       `json:"id"`
	Title     string       `json:"title"`
	Size      Size         `json:"size"`
	State     State        `json:"state"`
	Seq       int          `json:"seq"` // FIFO order, never reused
	Owner     string       `json:"owner,omitempty"`
	DependsOn []string     `json:"depends_on,omitempty"` // cola inteligente: IDs que deben completarse antes
	Urgent    bool         `json:"urgent,omitempty"`     // legado: equivale a Priority urgente
	Priority  Priority     `json:"priority,omitempty"`   // urgente|normal|baja, detectada en lenguaje natural
	CreatedAt time.Time    `json:"created_at"`
	UpdatedAt time.Time    `json:"updated_at"`
	Evidence  []Evidence   `json:"evidence,omitempty"`
	History   []Transition `json:"history,omitempty"`
}

type diskState struct {
	SchemaVersion   int       `json:"schema_version"`
	NextSeq         int       `json:"next_seq"`
	Missions        []Mission `json:"missions"`
	CompletedTotal  int       `json:"completed_total,omitempty"`  // cierres acumulados: dispara la poda cada 50
	PrunedCompleted int       `json:"pruned_completed,omitempty"` // completadas podadas en total
}

// Queue is a file-backed mission queue. Now is injectable for tests.
// MaxInProgress defaults to 1: one dominant task at a time.
type Queue struct {
	Path          string
	Now           func() time.Time
	MaxInProgress int
}

func (q *Queue) now() time.Time {
	if q.Now != nil {
		return q.Now()
	}
	return time.Now()
}

func (q *Queue) maxInProgress() int {
	if q.MaxInProgress > 0 {
		return q.MaxInProgress
	}
	return 1
}

func (q *Queue) load() (*diskState, error) {
	data, err := os.ReadFile(q.Path)
	if errors.Is(err, os.ErrNotExist) {
		return &diskState{SchemaVersion: 1, NextSeq: 1}, nil
	}
	if err != nil {
		return nil, err
	}
	var st diskState
	if err := json.Unmarshal(data, &st); err != nil {
		return nil, fmt.Errorf("missionqueue: corrupt queue %s: %w", q.Path, err)
	}
	if st.NextSeq < 1 {
		st.NextSeq = len(st.Missions) + 1
	}
	for _, m := range st.Missions {
		if !m.State.Valid() || !m.Size.Valid() {
			return nil, fmt.Errorf("missionqueue: mission %s has invalid state/size %q/%q",
				m.ID, m.State, m.Size)
		}
	}
	return &st, nil
}

func (q *Queue) save(st *diskState) error {
	data, err := json.MarshalIndent(st, "", "  ")
	if err != nil {
		return err
	}
	return writeAtomic(q.Path, append(data, '\n'))
}

// mutate persists fn's change, then re-reads the file: a mission is
// only ever reported registered/completed once it verifiably is.
func (q *Queue) mutate(fn func(*diskState) error) error {
	return withLock(q.Path, defaultLockTimeout, func() error {
		st, err := q.load()
		if err != nil {
			return err
		}
		if err := fn(st); err != nil {
			return err
		}
		if err := q.save(st); err != nil {
			return err
		}
		_, err = q.load()
		return err
	})
}

func find(st *diskState, id string) *Mission {
	for i := range st.Missions {
		if st.Missions[i].ID == id {
			return &st.Missions[i]
		}
	}
	return nil
}

// Enqueue registers a mission as pendiente and returns it with its
// exact ID (M-001, M-002, ...), verified present on disk after write.
func (q *Queue) Enqueue(title string, size Size) (Mission, error) {
	title = strings.TrimSpace(title)
	if title == "" {
		return Mission{}, errors.New("missionqueue: title is required")
	}
	if !size.Valid() {
		return Mission{}, fmt.Errorf("missionqueue: invalid size %q (want S, M or L)", size)
	}
	now := q.now()
	var out Mission
	err := q.mutate(func(st *diskState) error {
		prio := DetectPriority(title)
		out = Mission{
			ID: fmt.Sprintf("M-%03d", st.NextSeq), Title: title, Size: size,
			State: Pendiente, Seq: st.NextSeq, CreatedAt: now, UpdatedAt: now,
			Priority: prio, Urgent: prio == Urgente,
			History: []Transition{{From: "", To: Pendiente, At: now, Reason: "registrada"}},
		}
		st.NextSeq++
		st.Missions = append(st.Missions, out)
		return nil
	})
	if err != nil {
		return Mission{}, err
	}
	// Anti false-registration: confirm the ID is really in the file.
	if _, ok, err := q.Get(out.ID); err != nil || !ok {
		return Mission{}, fmt.Errorf("missionqueue: %s not verifiable on disk (ok=%v err=%v)",
			out.ID, ok, err)
	}
	return out, nil
}

// Get returns one mission by ID.
func (q *Queue) Get(id string) (Mission, bool, error) {
	st, err := q.load()
	if err != nil {
		return Mission{}, false, err
	}
	if m := find(st, id); m != nil {
		return *m, true, nil
	}
	return Mission{}, false, nil
}

// List returns missions in queue order (see order), optionally
// filtered to one state ("" means all).
func (q *Queue) List(state State) ([]Mission, error) {
	st, err := q.load()
	if err != nil {
		return nil, err
	}
	var out []Mission
	for _, m := range st.Missions {
		if state == "" || m.State == state {
			out = append(out, m)
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return order(out[i], out[j]) })
	return out, nil
}

// order is the house order: pausada first (resume before starting new
// work), then pendiente by S→M→L, FIFO (Seq) inside each group.
// en_progreso/bloqueada/completada sort after, by Seq.
func order(a, b Mission) bool {
	ga, gb := group(a.State), group(b.State)
	// Entre lo listo (pausada/pendiente) manda la prioridad; dentro
	// de cada prioridad, pausada se reanuda, luego S→M→L y FIFO
	// estable por Seq.
	if ga <= 1 && gb <= 1 {
		if pa, pb := a.EffectivePriority().Rank(), b.EffectivePriority().Rank(); pa != pb {
			return pa < pb
		}
		if ga != gb {
			return ga < gb
		}
		if a.Size != b.Size {
			return a.Size.rank() < b.Size.rank()
		}
		return a.Seq < b.Seq
	}
	if ga != gb {
		return ga < gb
	}
	return a.Seq < b.Seq
}

func group(s State) int {
	switch s {
	case Pausada:
		return 0
	case Pendiente:
		return 1
	case EnProgreso:
		return 2
	case Bloqueada:
		return 3
	default:
		return 4
	}
}

// Next peeks at the mission that should run next (pausada first, then
// S→M→L FIFO) without changing any state.
func (q *Queue) Next() (Mission, bool, error) {
	st, err := q.load()
	if err != nil {
		return Mission{}, false, err
	}
	return nextOf(st)
}

func nextOf(st *diskState) (Mission, bool, error) {
	var cands []Mission
	for _, m := range st.Missions {
		if m.State == Pausada || m.State == Pendiente {
			cands = append(cands, m)
		}
	}
	if len(cands) == 0 {
		return Mission{}, false, nil
	}
	sort.SliceStable(cands, func(i, j int) bool { return order(cands[i], cands[j]) })
	return cands[0], true, nil
}

func inProgress(st *diskState) int {
	n := 0
	for _, m := range st.Missions {
		if m.State == EnProgreso {
			n++
		}
	}
	return n
}

// ClaimNext atomically takes the next mission into en_progreso for
// owner. It refuses with ErrBusy while MaxInProgress missions already
// run, so work never silently piles up in parallel.
func (q *Queue) ClaimNext(owner string) (Mission, bool, error) {
	now := q.now()
	var out Mission
	found := false
	err := q.mutate(func(st *diskState) error {
		if inProgress(st) >= q.maxInProgress() {
			return ErrBusy
		}
		next, ok, err := nextOf(st)
		if err != nil || !ok {
			return err
		}
		m := find(st, next.ID)
		m.History = append(m.History, Transition{From: m.State, To: EnProgreso,
			Actor: owner, At: now, Reason: "reclamada"})
		m.State = EnProgreso
		m.Owner = owner
		m.UpdatedAt = now
		out, found = *m, true
		return nil
	})
	return out, found, err
}

// Transition moves a mission through the state machine, recording
// actor/reason/evidence. Completada demands evidence (already attached
// or supplied here); bloqueada demands a reason. Entering en_progreso
// respects MaxInProgress.
func (q *Queue) Transition(id string, to State, actor, reason string, evidence ...Evidence) (Mission, error) {
	if !to.Valid() {
		return Mission{}, fmt.Errorf("missionqueue: invalid state %q", to)
	}
	now := q.now()
	var out Mission
	err := q.mutate(func(st *diskState) error {
		m := find(st, id)
		if m == nil {
			return ErrNotFound
		}
		if !canTransition(m.State, to) {
			return fmt.Errorf("%w: %s %s -> %s", ErrBadTransition, id, m.State, to)
		}
		if to == Bloqueada && strings.TrimSpace(reason) == "" {
			return ErrReasonNeeded
		}
		if to == Completada && len(m.Evidence)+len(evidence) == 0 {
			return ErrEvidenceNeeded
		}
		if to == EnProgreso && m.State != EnProgreso &&
			inProgress(st) >= q.maxInProgress() {
			return ErrBusy
		}
		for _, ev := range evidence {
			if ev.At.IsZero() {
				ev.At = now
			}
			m.Evidence = append(m.Evidence, ev)
		}
		m.History = append(m.History, Transition{From: m.State, To: to,
			Actor: actor, Reason: reason, At: now})
		m.State = to
		if actor != "" {
			m.Owner = actor
		}
		m.UpdatedAt = now
		out = *m
		if to == Completada {
			st.CompletedTotal++
			if st.CompletedTotal%PruneEvery == 0 {
				pruneCompletedLocked(st)
			}
		}
		return nil
	})
	return out, err
}

// AddEvidence attaches evidence without changing state.
func (q *Queue) AddEvidence(id string, ev Evidence) (Mission, error) {
	if strings.TrimSpace(ev.Ref) == "" {
		return Mission{}, errors.New("missionqueue: evidence requires a ref")
	}
	now := q.now()
	var out Mission
	err := q.mutate(func(st *diskState) error {
		m := find(st, id)
		if m == nil {
			return ErrNotFound
		}
		if ev.At.IsZero() {
			ev.At = now
		}
		m.Evidence = append(m.Evidence, ev)
		m.UpdatedAt = now
		out = *m
		return nil
	})
	return out, err
}

// ReportProgress stamps real progress on an en_progreso mission as
// evidence, refreshing UpdatedAt so the stale sweep leaves it alone.
func (q *Queue) ReportProgress(id, note string) (Mission, error) {
	if strings.TrimSpace(note) == "" {
		return Mission{}, errors.New("missionqueue: progress requires a note")
	}
	now := q.now()
	var out Mission
	err := q.mutate(func(st *diskState) error {
		m := find(st, id)
		if m == nil {
			return ErrNotFound
		}
		if m.State != EnProgreso {
			return fmt.Errorf("%w: progress on %s in state %s", ErrBadTransition, id, m.State)
		}
		m.Evidence = append(m.Evidence, Evidence{Kind: "progress", Ref: note, At: now})
		m.UpdatedAt = now
		out = *m
		return nil
	})
	return out, err
}

// ExpireStale bloquea en_progreso missions untouched for staleAfter
// (timeout), returning their IDs. Fresh or paused work is untouched.
func (q *Queue) ExpireStale(now time.Time, staleAfter time.Duration) ([]string, error) {
	if staleAfter <= 0 {
		staleAfter = DefaultStaleAfter
	}
	var expired []string
	err := q.mutate(func(st *diskState) error {
		for i := range st.Missions {
			m := &st.Missions[i]
			if m.State == EnProgreso && now.Sub(m.UpdatedAt) >= staleAfter {
				reason := fmt.Sprintf("timeout: sin progreso por %s", now.Sub(m.UpdatedAt).Round(time.Second))
				m.History = append(m.History, Transition{From: EnProgreso,
					To: Bloqueada, Actor: "watchdog", Reason: reason, At: now})
				m.State = Bloqueada
				m.UpdatedAt = now
				expired = append(expired, m.ID)
			}
		}
		sort.Strings(expired)
		return nil
	})
	return expired, err
}

// Counts tallies missions per state, for status reports.
func (q *Queue) Counts() (map[State]int, error) {
	st, err := q.load()
	if err != nil {
		return nil, err
	}
	counts := map[State]int{Pendiente: 0, EnProgreso: 0, Pausada: 0, Completada: 0, Bloqueada: 0}
	for _, m := range st.Missions {
		counts[m.State]++
	}
	return counts, nil
}

// --- small stdlib file helpers (duplicated per package by design) ---

func writeAtomic(path string, data []byte) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dir, "."+filepath.Base(path)+".tmp-*")
	if err != nil {
		return err
	}
	name := tmp.Name()
	defer os.Remove(name)
	if err := tmp.Chmod(0o600); err != nil {
		tmp.Close()
		return err
	}
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Sync(); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := os.Rename(name, path); err != nil {
		return err
	}
	_ = os.Chmod(path, 0o600)
	if d, err := os.Open(dir); err == nil {
		_ = d.Sync()
		_ = d.Close()
	}
	return nil
}

func withLock(path string, timeout time.Duration, fn func() error) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	lockPath := path + ".lock"
	deadline := time.Now().Add(timeout)
	for {
		f, err := os.OpenFile(lockPath, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
		if err == nil {
			fmt.Fprintf(f, "%d %s\n", os.Getpid(), time.Now().Format(time.RFC3339Nano))
			f.Close()
			defer os.Remove(lockPath)
			return fn()
		}
		if !errors.Is(err, os.ErrExist) {
			return err
		}
		if info, serr := os.Stat(lockPath); serr == nil &&
			time.Since(info.ModTime()) > lockStaleAfter {
			_ = os.Remove(lockPath)
			continue
		}
		if time.Now().After(deadline) {
			return fmt.Errorf("%w: %s", ErrLockTimeout, lockPath)
		}
		time.Sleep(10 * time.Millisecond)
	}
}
