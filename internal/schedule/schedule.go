// Package schedule is Chase's own safe cron: scheduled jobs without
// a shell. A job can only run an allowlisted Chase action (ask Chase
// a message, web search, fetch a page, status, big-task delegation);
// arbitrary commands are impossible by construction, so a prompt
// injection in a chat can never become code execution on a timer.
//
// Safety rails:
//   - Actions are an allowlist; anything else is rejected at create.
//   - Minimum interval 5 minutes, max 50 jobs, one run at a time
//     (file lock + in-process guard), missed runs are skipped, never
//     replayed in a burst after downtime.
//   - Model spend goes through the same hard token budget + ledger
//     as chat; a job that would break the budget fails closed.
//   - Every run is logged JSONL (id, times, route, tokens, error);
//     job text is stored in the jobs file (0600), logs keep only a
//     short preview.
//   - Schedules: "cada 2h" / "every 30m", "diario 07:00" /
//     "daily 07:00", or a 5-field cron expression (min hour dom mon
//     dow, with *, lists, ranges and steps).
package schedule

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode"

	"github.com/iglm/chase/internal/statefile"
)

// Action types: the complete allowlist. No shell, ever.
const (
	ActionMessage   = "message"   // ask Chase (router/memory/model under budget)
	ActionWeb       = "web"       // web search, 0 model tokens
	ActionFetch     = "fetch"     // read a public page, 0 model tokens
	ActionStatus    = "status"    // real status line, 0 tokens
	ActionDelegate  = "delegate"  // leave a big task for Gemini (lease)
	ActionHeartbeat = "heartbeat" // deterministic checklist check, 0 tokens
	// ActionAprendizaje: aprendizaje autónomo programado (Lucas,
	// 2026-12-22). Payload cerrado: solo «ciclo» o «informe»
	// (ValidatePayload lo exige); corre por Answer como frase
	// cerrada del dueño, con el mismo presupuesto.
	ActionAprendizaje = "aprendizaje"
)

var allowedActions = map[string]bool{
	ActionMessage: true, ActionWeb: true, ActionFetch: true,
	ActionStatus: true, ActionDelegate: true, ActionHeartbeat: true,
	ActionAprendizaje: true,
}

// Job is one scheduled allowlisted action.
type Job struct {
	ID      string `json:"id"`
	Name    string `json:"name,omitempty"`
	Spec    string `json:"spec"` // canonical: every:<dur> | daily:<HH:MM> | cron:<expr>
	Action  string `json:"action"`
	Payload string `json:"payload"`
	Enabled bool   `json:"enabled"`
	// Zona propia del trabajo (IANA, p. ej. la del aprendizaje
	// autónomo): su NextRun se calcula en esa zona sin pisar la
	// zona general del programador ni la de los demás trabajos.
	// Vacía = zona general del programador (CHASE_TZ).
	Zona     string    `json:"zona,omitempty"`
	Created  time.Time `json:"created"`
	LastRun  time.Time `json:"last_run,omitempty"`
	NextRun  time.Time `json:"next_run"`
	LastNote string    `json:"last_note,omitempty"`
	// Lease del reclamo en curso (P1): quien reclama un job
	// vencido lo marca atómicamente bajo el lock de archivo;
	// otro proceso Chase no lo ejecuta duplicado mientras el
	// lease viva. Si el dueño muere, el lease vence y el job
	// vuelve a ser reclamable (nunca se pierde).
	LeaseToken string    `json:"lease_token,omitempty"`
	LeaseUntil time.Time `json:"lease_until,omitempty"`
}

// Store persists jobs as JSON (0600) next to the ledger.
type Store struct {
	Path    string
	LogPath string
	Loc     *time.Location
	locMu   sync.RWMutex // SetLoc (zona del aprendizaje) vs Next
}

// SetLoc cambia la zona GENERAL del programador (la del dueño,
// CHASE_TZ). El aprendizaje autónomo ya no la pisa: sus trabajos
// llevan zona propia (Job.Zona) y los demás conservan esta.
func (s *Store) SetLoc(loc *time.Location) {
	if loc == nil {
		return
	}
	s.locMu.Lock()
	s.Loc = loc
	s.locMu.Unlock()
}

// LocActual devuelve la zona vigente del programador.
func (s *Store) LocActual() *time.Location {
	s.locMu.RLock()
	defer s.locMu.RUnlock()
	if s.Loc != nil {
		return s.Loc
	}
	return time.Local
}

const (
	maxJobs       = 50
	minInterval   = 5 * time.Minute
	maxPayloadLen = 2000
)

// FromEnv: CHASE_SCHEDULE_PATH / CHASE_SCHEDULE_LOG, else next to ledger.
func FromEnv(ledgerPath string) *Store {
	dir := filepath.Dir(ledgerPath)
	p := os.Getenv("CHASE_SCHEDULE_PATH")
	if p == "" {
		p = filepath.Join(dir, "schedule.json")
	}
	l := os.Getenv("CHASE_SCHEDULE_LOG")
	if l == "" {
		l = filepath.Join(dir, "schedule.log.jsonl")
	}
	tz := os.Getenv("CHASE_TZ")
	if tz == "" {
		tz = "America/Bogota"
	}
	loc, err := time.LoadLocation(tz)
	if err != nil {
		loc = time.Local
	}
	return &Store{Path: p, LogPath: l, Loc: loc}
}

const schemaVersion = 1

type fileEnvelope struct {
	Jobs []Job `json:"jobs"`
}

// load reads the versioned envelope and migrates the legacy bare
// list in memory; the next save rewrites it versioned. A file from
// a newer Chase fails closed instead of being silently downgraded.
func (s *Store) load() ([]Job, error) {
	b, err := os.ReadFile(s.Path)
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if err := statefile.EnsureSupportedSchema(b, schemaVersion); err != nil {
		return nil, fmt.Errorf("schedule.json: %w", err)
	}
	if _, versioned := statefile.PeekSchemaVersion(b); versioned {
		var env fileEnvelope
		if err := json.Unmarshal(b, &env); err != nil {
			return nil, fmt.Errorf("schedule.json corrupto: %w", err)
		}
		return env.Jobs, nil
	}
	var jobs []Job
	if err := json.Unmarshal(b, &jobs); err != nil {
		return nil, fmt.Errorf("schedule.json corrupto: %w", err)
	}
	return jobs, nil
}

// save writes atomically (temp + rename, 0600) via statefile: a
// crash or a concurrent reader never sees a torn jobs file, and
// two processes never share one fixed ".tmp" name.
func (s *Store) save(jobs []Job) error {
	if jobs == nil {
		jobs = []Job{}
	}
	b, err := statefile.MarshalWithSchemaVersion(schemaVersion, fileEnvelope{Jobs: jobs})
	if err != nil {
		return err
	}
	return statefile.WriteAtomic(s.Path, append(b, '\n'))
}

// mutate runs a read-modify-write cycle under the cross-process
// file lock, so telegram/whatsapp/scheduler/CLI adding, removing
// or marking jobs at the same time cannot lose each other's writes.
func (s *Store) mutate(fn func(jobs []Job) ([]Job, error)) error {
	return statefile.WithFileLock(s.Path, 0, 0, func() error {
		jobs, err := s.load()
		if err != nil {
			return err
		}
		jobs, err = fn(jobs)
		if err != nil {
			return err
		}
		return s.save(jobs)
	})
}

// List returns jobs sorted by next run.
func (s *Store) List() ([]Job, error) {
	jobs, err := s.load()
	sort.Slice(jobs, func(i, j int) bool { return jobs[i].NextRun.Before(jobs[j].NextRun) })
	return jobs, err
}

// ParseSpec turns owner words into a canonical spec:
// "cada 2h" | "every 30m" | "diario 07:00" | "daily 07:00" | cron expr.
func ParseSpec(words string) (string, error) {
	w := strings.Join(strings.Fields(strings.ToLower(strings.TrimSpace(words))), " ")
	for _, p := range []string{"cada ", "every "} {
		if strings.HasPrefix(w, p) {
			d, err := time.ParseDuration(strings.TrimSpace(w[len(p):]))
			if err != nil {
				return "", fmt.Errorf("intervalo inválido (ej. cada 30m, cada 2h)")
			}
			if d < minInterval {
				return "", fmt.Errorf("intervalo mínimo %s (protección anti-quema)", minInterval)
			}
			return "every:" + d.String(), nil
		}
	}
	for _, p := range []string{"diario ", "diaria ", "daily ", "todos los dias ", "every day "} {
		if strings.HasPrefix(w, p) {
			hm := strings.TrimSpace(w[len(p):])
			if _, err := time.Parse("15:04", hm); err != nil {
				return "", fmt.Errorf("hora inválida (ej. diario 07:00)")
			}
			return "daily:" + hm, nil
		}
	}
	if strings.HasPrefix(w, "once ") {
		when := strings.TrimSpace(w[len("once "):])
		if _, err := time.Parse("2006-01-02 15:04", when); err != nil {
			return "", fmt.Errorf("fecha inválida (ej. once 2026-12-16 07:00)")
		}
		return "once:" + when, nil
	}
	if strings.HasPrefix(w, "cron ") {
		expr := strings.TrimSpace(w[len("cron "):])
		if _, err := parseCron(expr); err != nil {
			return "", err
		}
		return "cron:" + expr, nil
	}
	// Bare 5-field cron expression.
	if len(strings.Fields(w)) == 5 {
		if _, err := parseCron(w); err == nil {
			return "cron:" + w, nil
		}
	}
	return "", fmt.Errorf("horario no entendido: usa «cada 2h», «diario 07:00» o «cron 0 7 * * 1-5»")
}

// Next computes the next run strictly after `after`, in store timezone.
func (s *Store) Next(spec string, after time.Time) (time.Time, error) {
	return s.NextEn(spec, after, s.LocActual())
}

// NextEn es Next en una zona dada (la propia del trabajo cuando
// la trae; nil = zona general del programador).
func (s *Store) NextEn(spec string, after time.Time, loc *time.Location) (time.Time, error) {
	if loc == nil {
		loc = s.LocActual()
	}
	after = after.In(loc)
	switch {
	case strings.HasPrefix(spec, "every:"):
		d, err := time.ParseDuration(spec[len("every:"):])
		if err != nil {
			return time.Time{}, err
		}
		return after.Add(d), nil
	case strings.HasPrefix(spec, "daily:"):
		hm, err := time.Parse("15:04", spec[len("daily:"):])
		if err != nil {
			return time.Time{}, err
		}
		next := time.Date(after.Year(), after.Month(), after.Day(),
			hm.Hour(), hm.Minute(), 0, 0, loc)
		if !next.After(after) {
			next = next.AddDate(0, 0, 1)
		}
		return next, nil
	case strings.HasPrefix(spec, "once:"):
		when, err := time.ParseInLocation("2006-01-02 15:04", spec[len("once:"):], loc)
		if err != nil {
			return time.Time{}, err
		}
		return when, nil
	case strings.HasPrefix(spec, "cron:"):
		c, err := parseCron(spec[len("cron:"):])
		if err != nil {
			return time.Time{}, err
		}
		return c.next(after), nil
	}
	return time.Time{}, fmt.Errorf("spec desconocida %q", spec)
}

// Add validates and stores a job. Action must be allowlisted.
func (s *Store) Add(specWords, action, payload string, now time.Time) (Job, error) {
	action = strings.ToLower(strings.TrimSpace(action))
	if !allowedActions[action] {
		return Job{}, fmt.Errorf("acción no permitida %q: solo message, web, fetch, status, delegate, heartbeat, aprendizaje (sin shell, nunca)", action)
	}
	payload = strings.TrimSpace(payload)
	if payload == "" && action != ActionStatus {
		return Job{}, fmt.Errorf("falta el texto/consulta del trabajo")
	}
	if len(payload) > maxPayloadLen {
		return Job{}, fmt.Errorf("texto demasiado largo (máx %d)", maxPayloadLen)
	}
	if err := ValidatePayload(action, payload); err != nil {
		return Job{}, err
	}
	spec, err := ParseSpec(specWords)
	if err != nil {
		return Job{}, err
	}
	next, err := s.Next(spec, now)
	if err != nil {
		return Job{}, err
	}
	var job Job
	err = s.mutate(func(jobs []Job) ([]Job, error) {
		if len(jobs) >= maxJobs {
			return nil, fmt.Errorf("tope de %d trabajos alcanzado; cancela alguno con «cancela cron <ID>»", maxJobs)
		}
		// ID unique against the freshest on-disk state, under lock.
		for {
			var raw [3]byte
			if _, err := rand.Read(raw[:]); err != nil {
				return nil, err
			}
			job = Job{
				ID:   "CRON-" + strings.ToUpper(hex.EncodeToString(raw[:])),
				Spec: spec, Action: action, Payload: payload, Enabled: true,
				Created: now, NextRun: next,
			}
			dupe := false
			for _, j := range jobs {
				if j.ID == job.ID {
					dupe = true
				}
			}
			if !dupe {
				break
			}
		}
		return append(jobs, job), nil
	})
	if err != nil {
		return Job{}, err
	}
	return job, nil
}

// Remove deletes a job by ID (case-insensitive).
func (s *Store) Remove(id string) (bool, error) {
	found := false
	err := s.mutate(func(jobs []Job) ([]Job, error) {
		var kept []Job
		for _, j := range jobs {
			if strings.EqualFold(j.ID, strings.TrimSpace(id)) {
				found = true
				continue
			}
			kept = append(kept, j)
		}
		return kept, nil
	})
	return found, err
}

// DesiredJob es un trabajo deseado de una acción para
// ReplaceActionJobs: spec canónica (daily:HH:MM) + payload cerrado.
type DesiredJob struct {
	Spec    string
	Payload string
	Enabled bool
	// Zona propia deseada (IANA); vacía = zona general.
	Zona string
}

// locDeZona carga una zona IANA; vacía o inválida = zona general.
func (s *Store) locDeZona(zona string) *time.Location {
	if strings.TrimSpace(zona) != "" {
		if loc, err := time.LoadLocation(zona); err == nil {
			return loc
		}
	}
	return s.LocActual()
}

// ReplaceActionJobs reconcilia en UNA mutación atómica todos los
// trabajos de una acción con el conjunto deseado: conserva el job
// vigente que ya coincide (reactiva el deshabilitado en vez de
// duplicar), retira duplicados y horarios viejos, y agrega los que
// faltan actualizando la foto en el mismo movimiento. Si algo
// falla, el archivo queda como estaba (sin estado parcial).
func (s *Store) ReplaceActionJobs(action string, desired []DesiredJob, now time.Time) ([]Job, error) {
	action = strings.ToLower(strings.TrimSpace(action))
	if !allowedActions[action] {
		return nil, fmt.Errorf("acción no permitida %q", action)
	}
	// Deduplicar el deseo (misma spec+payload una sola vez).
	seen := map[string]bool{}
	var want []DesiredJob
	for _, d := range desired {
		d.Payload = strings.TrimSpace(d.Payload)
		if err := ValidatePayload(action, d.Payload); err != nil {
			return nil, err
		}
		if _, err := s.NextEn(d.Spec, now, s.locDeZona(d.Zona)); err != nil {
			return nil, err
		}
		key := d.Spec + "\x00" + d.Payload + "\x00" + d.Zona
		if seen[key] {
			continue
		}
		seen[key] = true
		want = append(want, d)
	}
	var out []Job
	err := s.mutate(func(jobs []Job) ([]Job, error) {
		otros := 0
		for _, j := range jobs {
			if j.Action != action {
				otros++
			}
		}
		if otros+len(want) > maxJobs {
			return nil, fmt.Errorf("tope de %d trabajos alcanzado; cancela alguno con «cancela cron <ID>»", maxJobs)
		}
		kept := make([]Job, 0, otros+len(want))
		for _, j := range jobs {
			if j.Action != action {
				kept = append(kept, j)
			}
		}
		usados := map[string]bool{}
		for _, d := range want {
			var elegido *Job
			for i := range jobs {
				j := &jobs[i]
				if j.Action != action || j.Spec != d.Spec || j.Payload != d.Payload || usados[j.ID] {
					continue
				}
				if elegido == nil || (j.Enabled && !elegido.Enabled) {
					elegido = j
				}
			}
			next, err := s.NextEn(d.Spec, now, s.locDeZona(d.Zona))
			if err != nil {
				return nil, err
			}
			if elegido != nil {
				usados[elegido.ID] = true
				j := *elegido
				j.Enabled = d.Enabled
				j.LeaseToken, j.LeaseUntil = "", time.Time{}
				if j.Zona != d.Zona {
					// La zona propia cambió: el próximo se
					// recalcula en la nueva, sin tocar la
					// zona general ni los demás trabajos.
					j.Zona = d.Zona
					if d.Enabled {
						j.NextRun = next
					}
				} else if d.Enabled && !j.NextRun.After(now) {
					j.NextRun = next // vencido no se reproduce en ráfaga
				}
				kept = append(kept, j)
				out = append(out, j)
				continue
			}
			var job Job
			for {
				var raw [3]byte
				if _, err := rand.Read(raw[:]); err != nil {
					return nil, err
				}
				job = Job{ID: "CRON-" + strings.ToUpper(hex.EncodeToString(raw[:])),
					Spec: d.Spec, Action: action, Payload: d.Payload,
					Enabled: d.Enabled, Zona: d.Zona, Created: now, NextRun: next}
				dupe := false
				for _, j := range kept {
					if j.ID == job.ID {
						dupe = true
					}
				}
				if !dupe {
					break
				}
			}
			kept = append(kept, job)
			out = append(out, job)
		}
		return kept, nil
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}

// RemoveActionJobs retira en una mutación atómica todos los
// trabajos de una acción. Devuelve cuántos retiró.
func (s *Store) RemoveActionJobs(action string) (int, error) {
	n := 0
	err := s.mutate(func(jobs []Job) ([]Job, error) {
		var kept []Job
		for _, j := range jobs {
			if j.Action == action {
				n++
				continue
			}
			kept = append(kept, j)
		}
		return kept, nil
	})
	return n, err
}

// Due returns enabled jobs whose time has come.
// Due lista los vencidos SIN reclamar: solo lectura (listados,
// estado). Para ejecutar se usa ClaimDue, que reclama atómico.
func (s *Store) Due(now time.Time) ([]Job, error) {
	jobs, err := s.load()
	if err != nil {
		return nil, err
	}
	var due []Job
	for _, j := range jobs {
		if j.Enabled && !j.NextRun.After(now) {
			due = append(due, j)
		}
	}
	return due, nil
}

// ClaimDue reclama atómicamente los jobs vencidos sin lease
// vivo: bajo el mismo lock de archivo de mutate, marca cada uno
// con token y vencimiento y devuelve solo los reclamados por
// este llamador. Dos procesos a la vez: uno reclama, el otro
// recibe lista vacía — sin duplicados. lease<=0 usa 30 minutos;
// el ejecutor renueva con RenewLease mientras corre.
func (s *Store) ClaimDue(now time.Time, lease time.Duration) ([]Job, error) {
	if lease <= 0 {
		lease = 30 * time.Minute
	}
	var claimed []Job
	err := s.mutate(func(jobs []Job) ([]Job, error) {
		for i := range jobs {
			j := &jobs[i]
			if !j.Enabled || j.NextRun.After(now) {
				continue
			}
			if j.LeaseToken != "" && j.LeaseUntil.After(now) {
				continue // otro proceso lo está ejecutando
			}
			token, err := newLeaseToken()
			if err != nil {
				return nil, err
			}
			j.LeaseToken = token
			j.LeaseUntil = now.Add(lease)
			claimed = append(claimed, *j)
		}
		return jobs, nil
	})
	return claimed, err
}

func newLeaseToken() (string, error) {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

// RenewLease extiende el lease si el token sigue siendo el
// dueño. false = el lease se perdió (venció y otro reclamó):
// el ejecutor debe saberlo, no seguir creyéndose dueño.
func (s *Store) RenewLease(id, token string, until time.Time) (bool, error) {
	ok := false
	err := s.mutate(func(jobs []Job) ([]Job, error) {
		for i := range jobs {
			if jobs[i].ID == id && token != "" && jobs[i].LeaseToken == token {
				jobs[i].LeaseUntil = until
				ok = true
			}
		}
		return jobs, nil
	})
	return ok, err
}

// ReleaseLease suelta el reclamo sin marcar corrida (el job
// vuelve a ser reclamable de inmediato).
func (s *Store) ReleaseLease(id, token string) error {
	return s.mutate(func(jobs []Job) ([]Job, error) {
		for i := range jobs {
			if jobs[i].ID == id && token != "" && jobs[i].LeaseToken == token {
				jobs[i].LeaseToken = ""
				jobs[i].LeaseUntil = time.Time{}
			}
		}
		return jobs, nil
	})
}

// MarkRun records a run, advances NextRun from NOW (missed runs are
// skipped, never burst-replayed) and appends the JSONL log.
func (s *Store) MarkRun(id string, ranAt time.Time, route string, inTok, outTok int, note string) error {
	return s.markRun(id, "", ranAt, route, inTok, outTok, note)
}

// MarkRunClaimed es MarkRun solo si el token sigue siendo dueño
// del lease: un ejecutor cuyo lease venció y fue reclamado por
// otro no pisa el estado del nuevo dueño (su corrida queda en
// el log igual, declarada). Devuelve si aplicó.
func (s *Store) MarkRunClaimed(id, token string, ranAt time.Time, route string, inTok, outTok int, note string) (bool, error) {
	applied := false
	err := s.markRunToken(id, token, ranAt, route, inTok, outTok, note, &applied)
	return applied, err
}

func (s *Store) markRun(id, token string, ranAt time.Time, route string, inTok, outTok int, note string) error {
	applied := false
	return s.markRunToken(id, token, ranAt, route, inTok, outTok, note, &applied)
}

func (s *Store) markRunToken(id, token string, ranAt time.Time, route string, inTok, outTok int, note string, applied *bool) error {
	err := s.mutate(func(jobs []Job) ([]Job, error) {
		for i := range jobs {
			if jobs[i].ID == id && (token == "" || jobs[i].LeaseToken == token) {
				*applied = true
				jobs[i].LeaseToken = ""
				jobs[i].LeaseUntil = time.Time{}
				jobs[i].LastRun = ranAt
				jobs[i].LastNote = note
				if strings.HasPrefix(jobs[i].Spec, "once:") {
					jobs[i].Enabled = false // one-shot reminder: done
				} else if next, err := s.NextEn(jobs[i].Spec, ranAt, s.locDeZona(jobs[i].Zona)); err != nil {
					jobs[i].Enabled = false
				} else {
					jobs[i].NextRun = next
				}
			}
		}
		return jobs, nil
	})
	if err != nil {
		return err
	}
	preview := note
	if len(preview) > 200 {
		preview = preview[:200] + "…"
	}
	entry := map[string]any{
		"id": id, "ran_at": ranAt.Format(time.RFC3339), "route": route,
		"input_tokens": inTok, "output_tokens": outTok, "note": preview,
	}
	b, _ := json.Marshal(entry)
	// Append under the log's own cross-process lock so concurrent
	// scheduler processes never interleave half a JSONL line.
	return statefile.WithFileLock(s.LogPath, 0, 0, func() error {
		if err := os.MkdirAll(filepath.Dir(s.LogPath), 0o700); err != nil {
			return err
		}
		f, err := os.OpenFile(s.LogPath, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600)
		if err != nil {
			return err
		}
		defer f.Close()
		_, err = f.Write(append(b, '\n'))
		return err
	})
}

// Describe renders one job for chat, no secrets.
func Describe(j Job) string {
	payload := j.Payload
	if len(payload) > 80 {
		payload = payload[:80] + "…"
	}
	zona := ""
	if j.Zona != "" {
		zona = " (" + j.Zona + ")"
	}
	return fmt.Sprintf("%s · %s · %s: %s · próximo %s%s",
		j.ID, j.Spec, j.Action, payload, j.NextRun.Format("2006-01-02 15:04"), zona)
}

// --- 5-field cron (min hour dom month dow) ---------------------------

type cronExpr struct{ min, hour, dom, mon, dow map[int]bool }

func parseField(f string, lo, hi int) (map[int]bool, error) {
	out := map[int]bool{}
	for _, part := range strings.Split(f, ",") {
		step := 1
		if i := strings.Index(part, "/"); i >= 0 {
			n, err := strconv.Atoi(part[i+1:])
			if err != nil || n < 1 {
				return nil, fmt.Errorf("paso inválido en %q", f)
			}
			step, part = n, part[:i]
		}
		start, end := lo, hi
		if part != "*" {
			if i := strings.Index(part, "-"); i >= 0 {
				a, err1 := strconv.Atoi(part[:i])
				b, err2 := strconv.Atoi(part[i+1:])
				if err1 != nil || err2 != nil {
					return nil, fmt.Errorf("rango inválido %q", f)
				}
				start, end = a, b
			} else {
				n, err := strconv.Atoi(part)
				if err != nil {
					return nil, fmt.Errorf("valor inválido %q", f)
				}
				start, end = n, n
			}
		}
		if start < lo || end > hi || start > end {
			return nil, fmt.Errorf("fuera de rango %q (%d-%d)", f, lo, hi)
		}
		for v := start; v <= end; v += step {
			out[v] = true
		}
	}
	return out, nil
}

func parseCron(expr string) (cronExpr, error) {
	f := strings.Fields(expr)
	if len(f) != 5 {
		return cronExpr{}, fmt.Errorf("cron necesita 5 campos: min hora día mes semana")
	}
	var c cronExpr
	var err error
	if c.min, err = parseField(f[0], 0, 59); err != nil {
		return c, err
	}
	if c.hour, err = parseField(f[1], 0, 23); err != nil {
		return c, err
	}
	if c.dom, err = parseField(f[2], 1, 31); err != nil {
		return c, err
	}
	if c.mon, err = parseField(f[3], 1, 12); err != nil {
		return c, err
	}
	if c.dow, err = parseField(f[4], 0, 7); err != nil {
		return c, err
	}
	if c.dow[7] { // 7 = Sunday, like 0
		c.dow[0] = true
	}
	return c, nil
}

func (c cronExpr) next(after time.Time) time.Time {
	t := after.Truncate(time.Minute).Add(time.Minute)
	// Bounded scan: at most ~1 year of minutes.
	for i := 0; i < 366*24*60; i++ {
		if c.min[t.Minute()] && c.hour[t.Hour()] && c.dom[t.Day()] &&
			c.mon[int(t.Month())] && c.dow[int(t.Weekday())] {
			return t
		}
		t = t.Add(time.Minute)
	}
	return after.Add(24 * time.Hour)
}

// ValidatePayload closes the parameter holes in allowlisted cron
// actions (second-opinion hardening): a job can never schedule
// another job (no self-reprogramming loops), walk paths, or fetch
// private/local URLs (SSRF). No shell was never the whole story.
// EsFraseAprendizaje reconoce las frases cerradas del aprendizaje
// autónomo (activa/pausa/ciclo/informe/temas/estado): son solo del
// dueño en el chat y jamás pueden viajar como payload de un trabajo
// programado a mano, porque al sonar correrían como frase del dueño
// y saltarían esa compuerta. La vía programada legítima es la
// acción cerrada ActionAprendizaje, que solo crea «activa
// aprendizaje» del dueño.
// normalizaFraseAprendizaje deja el texto comparable con las
// frases cerradas tal como las acepta el clasificador del chat
// (internal/agent): minúsculas, sin acentos, espacios múltiples
// o tabulaciones colapsados, sin espacio antes de los dos puntos
// («aprendizaje temas : …» es la misma frase que «aprendizaje
// temas: …») y sin signos de apertura/cierre en los bordes. Sin
// esto, una variante que el clasificador sí acepta escapaba del
// detector y un no-dueño podía programarla para que al sonar
// corriera como frase del dueño.
func normalizaFraseAprendizaje(s string) string {
	low := strings.ToLower(s)
	low = strings.NewReplacer("á", "a", "é", "e", "í", "i", "ó", "o", "ú", "u", "ü", "u", "ñ", "n").Replace(low)
	low = strings.Join(strings.Fields(low), " ")
	low = strings.ReplaceAll(low, " :", ":")
	return strings.Trim(low, "¿?¡!., ")
}

// frasesAprendizajeCerradas: todas las formas cerradas que el
// clasificador del chat acepta (sin la de temas, que lleva
// contenido, ni el «aprendizaje» pelado, que dentro de un texto
// mayor es conversación abierta).
var frasesAprendizajeCerradas = []string{
	"aprendizaje estado", "estado de aprendizaje",
	"/aprendizaje", "/aprendizaje estado",
	"activa aprendizaje", "activa el aprendizaje",
	"activa el aprendizaje autonomo", "activar aprendizaje",
	"/aprendizaje activar",
	"pausa aprendizaje", "pausa el aprendizaje",
	"pausa el aprendizaje autonomo", "/aprendizaje pausar",
	"ejecuta ciclo de aprendizaje", "aprendizaje ciclo",
	"ciclo de aprendizaje", "/aprendizaje ciclo",
	"informe de aprendizaje", "aprendizaje informe",
	"/aprendizaje informe",
}

func EsFraseAprendizaje(payload string) bool {
	low := normalizaFraseAprendizaje(payload)
	if strings.HasPrefix(low, "aprendizaje temas:") ||
		strings.HasPrefix(low, "/aprendizaje temas") {
		return true
	}
	if low == "aprendizaje" {
		return true
	}
	for _, frase := range frasesAprendizajeCerradas {
		if low == frase {
			return true
		}
	}
	return false
}

// contieneFraseConBorde busca la frase con borde de palabra: el
// carácter anterior y el siguiente no pueden ser letra ni dígito
// («desactiva aprendizaje» o «aprendizaje ciclos» no cuentan; «¿…?»,
// «:: frase» y «frase.» sí).
func contieneFraseConBorde(low, frase string) bool {
	for desde := 0; desde < len(low); {
		i := strings.Index(low[desde:], frase)
		if i < 0 {
			return false
		}
		i += desde
		antesOK := i == 0 || !esLetraODigito(runeAnterior(low, i))
		despues := i + len(frase)
		despuesOK := despues >= len(low) || !esLetraODigito(runeEn(low, despues))
		if antesOK && despuesOK {
			return true
		}
		desde = i + 1
	}
	return false
}

func esLetraODigito(r rune) bool { return unicode.IsLetter(r) || unicode.IsDigit(r) }

func runeAnterior(s string, i int) rune {
	r := []rune(s[:i])
	if len(r) == 0 {
		return 0
	}
	return r[len(r)-1]
}

func runeEn(s string, i int) rune {
	for _, r := range s[i:] {
		return r
	}
	return 0
}

// ContieneFraseAprendizaje detecta una frase cerrada de
// aprendizaje dentro de un texto mayor (p. ej. la consulta que el
// modelo pasa a programar_recordatorio: «cada día a las 8
// aprendizaje ciclo»), con la misma normalización que
// EsFraseAprendizaje: mayúsculas, acentos, espacios múltiples,
// «¿» inicial y «temas :» con espacio antes de los dos puntos
// no la esconden.
func ContieneFraseAprendizaje(texto string) bool {
	if EsFraseAprendizaje(texto) {
		return true
	}
	if _, despues, ok := strings.Cut(texto, "::"); ok && EsFraseAprendizaje(despues) {
		return true
	}
	low := normalizaFraseAprendizaje(texto)
	if contieneFraseConBorde(low, "aprendizaje temas:") ||
		contieneFraseConBorde(low, "/aprendizaje temas") {
		return true
	}
	for _, frase := range frasesAprendizajeCerradas {
		if contieneFraseConBorde(low, frase) {
			return true
		}
	}
	return false
}

func ValidatePayload(action, payload string) error {
	low := strings.ToLower(strings.TrimSpace(payload))
	if action == ActionAprendizaje && low != "ciclo" && low != "informe" {
		return fmt.Errorf("aprendizaje solo acepta payload «ciclo» o «informe»")
	}
	if (action == ActionMessage || action == ActionDelegate) && EsFraseAprendizaje(payload) {
		return fmt.Errorf("una frase de aprendizaje no se programa a mano: lo programa el dueño con «activa aprendizaje»")
	}
	for _, bad := range []string{"programa:", "schedule:", "recuérdame ", "recuerdame ", "cada día a las", "cada dia a las", "avísame cada", "avisame cada"} {
		if strings.Contains(low, bad) {
			return fmt.Errorf("un trabajo programado no puede programar otro trabajo")
		}
	}
	if strings.Contains(payload, "../") || strings.Contains(payload, "..\\") {
		return fmt.Errorf("rutas con ../ no permitidas en trabajos programados")
	}
	if action == ActionFetch {
		u := low
		if !strings.HasPrefix(u, "http://") && !strings.HasPrefix(u, "https://") {
			return fmt.Errorf("fetch solo acepta URLs http/https públicas")
		}
		for _, priv := range []string{"://localhost", "://127.", "://10.", "://192.168.", "://172.16.", "://172.17.", "://172.18.", "://172.19.", "://172.2", "://172.30.", "://172.31.", "://[::1]", "://169.254."} {
			if strings.Contains(u, priv) {
				return fmt.Errorf("URL privada/local no permitida en trabajos programados")
			}
		}
	}
	return nil
}
