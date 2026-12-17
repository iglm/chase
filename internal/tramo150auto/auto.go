// Package tramo150auto implements deterministic, 0-token cores of
// ideas 41-50: anti-starvation budgeted queue (41), resumable DAG with
// checkpoints (42), evidence arbiter for swarms (43), event triggers
// with once-semantics (44), field scheduler for bad connectivity (45),
// declarative connector permissions + dry-run (46), specialist packs
// (47), signed task handoff (48), cold auditor before consequential
// actions (49) and repeated-routine detection (50). No network, no model.
package tramo150auto

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"sort"
	"strings"
	"time"
)

// ---- Idea 41: queue with budget and anti-starvation ----

type Task struct {
	ID         string
	Urgency    int // 0..10
	CostTokens int
	DependsOn  []string
	EnqueuedAt time.Time
	DueAt      time.Time
	Done       bool
}

// OrderQueue: dependency-ready first; score = urgency + waiting bonus
// (anti-starvation: small old tasks rise) - cost pressure. Overdue
// tasks are flagged, never buried.
func OrderQueue(tasks []Task, now time.Time, budgetTokens int) (ordered []Task, overdue []string, overBudget bool) {
	done := map[string]bool{}
	for _, t := range tasks {
		if t.Done {
			done[t.ID] = true
		}
	}
	var ready []Task
	totalCost := 0
	for _, t := range tasks {
		if t.Done {
			continue
		}
		totalCost += t.CostTokens
		if !t.DueAt.IsZero() && now.After(t.DueAt) {
			overdue = append(overdue, t.ID)
		}
		blocked := false
		for _, d := range t.DependsOn {
			if !done[d] {
				blocked = true
			}
		}
		if !blocked {
			ready = append(ready, t)
		}
	}
	score := func(t Task) float64 {
		waitH := now.Sub(t.EnqueuedAt).Hours()
		if waitH < 0 {
			waitH = 0
		}
		return float64(t.Urgency)*10 + waitH*0.5 - float64(t.CostTokens)/1000
	}
	sort.Slice(ready, func(i, j int) bool {
		if score(ready[i]) != score(ready[j]) {
			return score(ready[i]) > score(ready[j])
		}
		return ready[i].EnqueuedAt.Before(ready[j].EnqueuedAt)
	})
	return ready, overdue, budgetTokens > 0 && totalCost > budgetTokens
}

// ---- Idea 42: resumable DAG with checkpoints ----

type Step struct {
	ID        string
	DependsOn []string
	Done      bool
	Result    string
}

// NextSteps returns steps whose dependencies are all done. A resumed
// plan never repeats a Done step: checkpoints are the state itself.
func NextSteps(steps []Step) []Step {
	done := map[string]bool{}
	for _, s := range steps {
		if s.Done {
			done[s.ID] = true
		}
	}
	var out []Step
	for _, s := range steps {
		if s.Done {
			continue
		}
		ok := true
		for _, d := range s.DependsOn {
			if !done[d] {
				ok = false
			}
		}
		if ok {
			out = append(out, s)
		}
	}
	return out
}

// ValidateDAG detects cycles and dangling dependencies before running.
func ValidateDAG(steps []Step) error {
	ids := map[string]bool{}
	for _, s := range steps {
		if ids[s.ID] {
			return fmt.Errorf("paso duplicado: %s", s.ID)
		}
		ids[s.ID] = true
	}
	for _, s := range steps {
		for _, d := range s.DependsOn {
			if !ids[d] {
				return fmt.Errorf("paso %s depende de %s inexistente", s.ID, d)
			}
		}
	}
	done := map[string]bool{}
	for len(done) < len(steps) {
		progress := false
		for _, s := range steps {
			if done[s.ID] {
				continue
			}
			ready := true
			for _, d := range s.DependsOn {
				if !done[d] {
					ready = false
				}
			}
			if ready {
				done[s.ID] = true
				progress = true
			}
		}
		if !progress {
			return fmt.Errorf("ciclo en el DAG")
		}
	}
	return nil
}

// ---- Idea 43: evidence arbiter ----

type WorkerResult struct {
	Role     string // investigador, ejecutor, verificador, auditor
	Claim    string
	Evidence []string // sources, files or tests; empty = rejected
	OK       bool
}

// Arbitrate accepts only results carrying evidence; duplicates by
// normalized claim are dropped, failures are declared.
func Arbitrate(results []WorkerResult) (accepted []WorkerResult, rejected []string) {
	seen := map[string]bool{}
	for _, r := range results {
		key := strings.ToLower(strings.Join(strings.Fields(r.Claim), " "))
		switch {
		case !r.OK:
			rejected = append(rejected, r.Role+": falló")
		case len(r.Evidence) == 0:
			rejected = append(rejected, r.Role+": sin evidencia")
		case seen[key]:
			rejected = append(rejected, r.Role+": duplicado")
		default:
			seen[key] = true
			accepted = append(accepted, r)
		}
	}
	return accepted, rejected
}

// ---- Idea 44: event triggers, once per event instance ----

type Trigger struct {
	ID     string
	Event  string // usb, archivo, red, bateria, arranque, carpeta
	Action string
}

type TriggerEngine struct {
	triggers []Trigger
	fired    map[string]bool // triggerID + instanceID
	Log      []string
}

func NewTriggerEngine(ts []Trigger) *TriggerEngine {
	return &TriggerEngine{triggers: ts, fired: map[string]bool{}}
}

// Fire runs matching triggers once per instance ID (debounce/dedupe).
func (e *TriggerEngine) Fire(event, instanceID string) []string {
	var ran []string
	for _, t := range e.triggers {
		if t.Event != event {
			continue
		}
		key := t.ID + "|" + instanceID
		if e.fired[key] {
			continue
		}
		e.fired[key] = true
		ran = append(ran, t.Action)
		e.Log = append(e.Log, event+":"+instanceID+"->"+t.Action)
	}
	return ran
}

// ---- Idea 45: field scheduler (connectivity + battery + catch-up cap) ----

type ScheduledJob struct {
	ID         string
	NeedsNet   bool
	Heavy      bool
	DueAt      time.Time
	LastRunDay string // YYYY-MM-DD, dedupe
}

type Conditions struct {
	Online     bool
	BatteryPct int
	Now        time.Time
	MaxCatchUp int // missed routines recovered per wake, not all at once
}

// PlanRun decides what runs now; the rest waits with a reason.
func PlanRun(jobs []ScheduledJob, c Conditions) (run []string, wait map[string]string) {
	wait = map[string]string{}
	today := c.Now.Format("2006-01-02")
	var due []ScheduledJob
	for _, j := range jobs {
		if j.LastRunDay == today {
			wait[j.ID] = "ya corrió hoy"
			continue
		}
		if j.DueAt.After(c.Now) {
			wait[j.ID] = "aún no vence"
			continue
		}
		due = append(due, j)
	}
	sort.Slice(due, func(i, j int) bool { return due[i].DueAt.Before(due[j].DueAt) })
	for _, j := range due {
		switch {
		case j.NeedsNet && !c.Online:
			wait[j.ID] = "espera señal"
		case j.Heavy && c.BatteryPct < 30:
			wait[j.ID] = "batería baja: pospuesto"
		case c.MaxCatchUp > 0 && len(run) >= c.MaxCatchUp:
			wait[j.ID] = "recuperación escalonada"
		default:
			run = append(run, j.ID)
		}
	}
	return run, wait
}

// ---- Idea 46: declarative connector permissions + dry-run ----

type ConnectorSpec struct {
	Name     string
	CanRead  []string
	CanWrite []string
	CanSpend bool
	CanSend  bool
	MaxSpend float64
}

type ConnectorAction struct {
	Kind   string // read, write, spend, send
	Target string
	Amount float64
	DryRun bool
}

// CheckConnector blocks out-of-permission actions and, in dry-run,
// describes the change without executing it.
func CheckConnector(spec ConnectorSpec, a ConnectorAction) (allowed bool, preview string) {
	contains := func(list []string, s string) bool {
		for _, x := range list {
			if x == s || x == "*" {
				return true
			}
		}
		return false
	}
	switch a.Kind {
	case "read":
		allowed = contains(spec.CanRead, a.Target)
	case "write":
		allowed = contains(spec.CanWrite, a.Target)
	case "spend":
		allowed = spec.CanSpend && a.Amount <= spec.MaxSpend
	case "send":
		allowed = spec.CanSend
	}
	if !allowed {
		return false, fmt.Sprintf("bloqueado: %s no puede %s %s", spec.Name, a.Kind, a.Target)
	}
	if a.DryRun {
		return true, fmt.Sprintf("simulación: %s haría %s en %s (sin efecto real)", spec.Name, a.Kind, a.Target)
	}
	return true, fmt.Sprintf("%s: %s en %s permitido", spec.Name, a.Kind, a.Target)
}

// ---- Idea 47: specialist packs ----

type SpecialistPack struct {
	Name       string
	Trade      string // finca, oficina, codigo, ventas
	Tools      []string
	Vocabulary []string
	Brakes     []string // actions this specialist may never do
}

func (p SpecialistPack) Validate() error {
	if p.Name == "" || p.Trade == "" || len(p.Tools) == 0 {
		return fmt.Errorf("paquete especialista incompleto")
	}
	if len(p.Brakes) == 0 {
		return fmt.Errorf("especialista sin frenos declarados: %s", p.Name)
	}
	return nil
}

func (p SpecialistPack) Allows(action string) bool {
	for _, b := range p.Brakes {
		if strings.EqualFold(b, action) {
			return false
		}
	}
	return true
}

// ---- Idea 48: signed task handoff between machines ----

type Handoff struct {
	TaskID  string    `json:"task_id"`
	State   string    `json:"state"`
	Version int       `json:"version"`
	At      time.Time `json:"at"`
	Sig     string    `json:"sig"`
}

func signHandoff(h Handoff, key []byte) string {
	mac := hmac.New(sha256.New, key)
	fmt.Fprintf(mac, "%s|%s|%d|%d", h.TaskID, h.State, h.Version, h.At.Unix())
	return hex.EncodeToString(mac.Sum(nil))
}

func SealHandoff(h Handoff, key []byte) Handoff {
	h.Sig = signHandoff(h, key)
	return h
}

// VerifyHandoff fails closed on tampering; version conflicts surface
// to the caller instead of overwriting.
func VerifyHandoff(h Handoff, key []byte, localVersion int) error {
	if !hmac.Equal([]byte(h.Sig), []byte(signHandoff(h, key))) {
		return fmt.Errorf("firma de relevo inválida")
	}
	if h.Version < localVersion {
		return fmt.Errorf("conflicto: relevo v%d más viejo que local v%d", h.Version, localVersion)
	}
	return nil
}

// ---- Idea 49: cold auditor before send/spend/delete ----

type ConsequentialAction struct {
	Kind        string // enviar, gastar, borrar
	Recipient   string
	Amount      float64
	OnlyCopy    bool
	Sensitive   bool
	ConfirmedBy string
}

func ColdAudit(a ConsequentialAction) (blocked bool, reasons []string) {
	if a.Kind == "borrar" && a.OnlyCopy {
		reasons = append(reasons, "borra la única copia")
	}
	if a.Kind == "gastar" && a.Amount > 0 && a.ConfirmedBy == "" {
		reasons = append(reasons, "gasto sin confirmación ligada a la acción")
	}
	if a.Kind == "enviar" && a.Recipient == "" {
		reasons = append(reasons, "envío sin destinatario")
	}
	if a.Sensitive && a.ConfirmedBy == "" {
		reasons = append(reasons, "datos sensibles sin confirmación")
	}
	return len(reasons) > 0, reasons
}

// ---- Idea 50: repeated-routine detector ----

type UsageEvent struct {
	Action string
	At     time.Time
}

type RoutineProposal struct {
	Action     string
	Count      int
	PerWeek    float64
	Suggestion string
}

// DetectRoutines proposes automating actions repeated >= minCount in
// the window, with estimated frequency. Proposal only: never installs.
func DetectRoutines(events []UsageEvent, windowDays, minCount int) []RoutineProposal {
	counts := map[string]int{}
	for _, e := range events {
		counts[strings.ToLower(strings.TrimSpace(e.Action))]++
	}
	var out []RoutineProposal
	for action, n := range counts {
		if n >= minCount && windowDays > 0 {
			perWeek := float64(n) * 7 / float64(windowDays)
			out = append(out, RoutineProposal{action, n, perWeek,
				fmt.Sprintf("automatizar %q (%.1f veces/semana) con horario y permisos", action, perWeek)})
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Count > out[j].Count })
	return out
}

var _ = json.Marshal // payloads stay JSON-friendly for handoff files
