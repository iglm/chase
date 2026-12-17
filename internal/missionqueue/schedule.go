package missionqueue

// Cola inteligente (Lucas, 2026-12-16): organizar primero, ejecutar
// despues. La regla no es solo "de lo mas pequeno a lo mas grande":
// una tarea grande que desbloquea varias pequenas va antes que una
// facil suelta, porque sin ella las demas no pueden hacerse; pero si
// solo desbloquea una, la facil va primero y se gana el avance.
// Entre las listas para ejecutar manda, en este orden:
//   1. urgente primero;
//   2. pausada lista se reanuda antes de abrir trabajo nuevo;
//   3. quien desbloquea 2 o mas tareas va antes;
//   4. tamano S -> M -> L (lo facil primero);
//   5. quien desbloquea mas, primero;
//   6. FIFO (Seq) en empate.
// Una tarea nunca se reclama si sus dependencias no estan
// completadas. Dependencias faltantes, bloqueadas o en ciclo no se
// esconden: quedan en Waiting con el motivo, y el resto del plan
// sigue avanzando sin quedarse bloqueado por ellas.

import (
	"fmt"
	"sort"
	"strings"
)

// PlanStep is one mission in the organized execution order.
type PlanStep struct {
	Mission  Mission
	Reason   string // por que va en este puesto, en espanol claro
	Unlocks  int    // tareas que libera al completarse
	ReadyNow bool   // dependencias ya completadas de verdad
}

// Waiting is a mission that cannot be planned yet, with its blocker.
type Waiting struct {
	Mission   Mission
	WaitingOn []string
	Reason    string
}

// PlanResult is the organized queue: execution order plus what waits.
type PlanResult struct {
	Steps   []PlanStep
	Waiting []Waiting
	Cycles  [][]string
}

func dependentsOf(st *diskState) map[string][]string {
	dep := map[string][]string{}
	for _, m := range st.Missions {
		if m.State != Pendiente && m.State != Pausada {
			continue
		}
		for _, d := range m.DependsOn {
			dep[d] = append(dep[d], m.ID)
		}
	}
	return dep
}

// findCycles returns dependency cycles among pendiente/pausada work.
func findCycles(st *diskState) [][]string {
	byID := map[string]Mission{}
	for _, m := range st.Missions {
		byID[m.ID] = m
	}
	const (
		white = 0
		grey  = 1
		black = 2
	)
	color := map[string]int{}
	var stack []string
	seen := map[string]bool{}
	var cycles [][]string
	var visit func(id string)
	visit = func(id string) {
		color[id] = grey
		stack = append(stack, id)
		for _, d := range byID[id].DependsOn {
			dm, ok := byID[d]
			if !ok || (dm.State != Pendiente && dm.State != Pausada) {
				continue
			}
			switch color[d] {
			case grey:
				i := 0
				for stack[i] != d {
					i++
				}
				cyc := append(append([]string{}, stack[i:]...), d)
				key := strings.Join(cyc, ">")
				if !seen[key] {
					seen[key] = true
					cycles = append(cycles, cyc)
				}
			case white:
				visit(d)
			}
		}
		stack = stack[:len(stack)-1]
		color[id] = black
	}
	for _, m := range st.Missions {
		if (m.State == Pendiente || m.State == Pausada) && color[m.ID] == white {
			visit(m.ID)
		}
	}
	return cycles
}

// ValidateDeps checks a dependency list for mission id against st:
// every dependency must exist, not be itself, and not close a cycle.
func validateDeps(st *diskState, id string, deps []string) error {
	byID := map[string]Mission{}
	for _, m := range st.Missions {
		byID[m.ID] = m
	}
	for _, d := range deps {
		if d == id {
			return fmt.Errorf("missionqueue: %s no puede depender de si misma", id)
		}
		if _, ok := byID[d]; !ok {
			return fmt.Errorf("missionqueue: dependencia %s no existe en la cola", d)
		}
	}
	// Cycle check with the proposed edges applied.
	probe := &diskState{Missions: append([]Mission{}, st.Missions...)}
	found := false
	for i := range probe.Missions {
		if probe.Missions[i].ID == id {
			probe.Missions[i].DependsOn = deps
			found = true
		}
	}
	if !found {
		probe.Missions = append(probe.Missions, Mission{
			ID: id, State: Pendiente, Size: S, DependsOn: deps})
	}
	if cyc := findCycles(probe); len(cyc) > 0 {
		return fmt.Errorf("missionqueue: dependencia circular %s",
			strings.Join(cyc[0], " -> "))
	}
	return nil
}

func cleanDeps(deps []string) []string {
	seen := map[string]bool{}
	var out []string
	for _, d := range deps {
		d = strings.TrimSpace(d)
		if d != "" && !seen[d] {
			seen[d] = true
			out = append(out, d)
		}
	}
	return out
}

// EnqueuePlanned registers a mission with dependencies and urgency.
// Dependencies must already exist in the queue: register the big
// unlocking task first, then the small ones that wait on it.
func (q *Queue) EnqueuePlanned(title string, size Size, deps []string, urgent bool) (Mission, error) {
	title = strings.TrimSpace(title)
	if title == "" {
		return Mission{}, fmt.Errorf("missionqueue: title is required")
	}
	if !size.Valid() {
		return Mission{}, fmt.Errorf("missionqueue: invalid size %q (want S, M or L)", size)
	}
	deps = cleanDeps(deps)
	now := q.now()
	var out Mission
	err := q.mutate(func(st *diskState) error {
		id := fmt.Sprintf("M-%03d", st.NextSeq)
		if err := validateDeps(st, id, deps); err != nil {
			return err
		}
		prio := DetectPriority(title)
		if urgent {
			prio = Urgente
		}
		out = Mission{
			ID: id, Title: title, Size: size, State: Pendiente,
			Seq: st.NextSeq, DependsOn: deps, Urgent: prio == Urgente, Priority: prio,
			CreatedAt: now, UpdatedAt: now,
			History: []Transition{{From: "", To: Pendiente, At: now, Reason: "registrada"}},
		}
		st.NextSeq++
		st.Missions = append(st.Missions, out)
		return nil
	})
	if err != nil {
		return Mission{}, err
	}
	if _, ok, err := q.Get(out.ID); err != nil || !ok {
		return Mission{}, fmt.Errorf("missionqueue: %s not verifiable on disk (ok=%v err=%v)",
			out.ID, ok, err)
	}
	return out, nil
}

// SetPlan adjusts dependencies/urgency of pendiente or pausada work.
func (q *Queue) SetPlan(id string, deps []string, urgent bool) (Mission, error) {
	deps = cleanDeps(deps)
	now := q.now()
	var out Mission
	err := q.mutate(func(st *diskState) error {
		m := find(st, id)
		if m == nil {
			return ErrNotFound
		}
		if m.State != Pendiente && m.State != Pausada {
			return fmt.Errorf("%w: plan de %s en estado %s", ErrBadTransition, id, m.State)
		}
		if err := validateDeps(st, id, deps); err != nil {
			return err
		}
		m.DependsOn = deps
		m.Urgent = urgent
		if urgent {
			m.Priority = Urgente
		} else if m.Priority == Urgente {
			m.Priority = Normal
		}
		m.UpdatedAt = now
		out = *m
		return nil
	})
	return out, err
}

func stepReason(m Mission, unlocks int) string {
	var parts []string
	switch m.EffectivePriority() {
	case Urgente:
		parts = append(parts, "urgente")
	case Baja:
		parts = append(parts, "prioridad baja, sin prisa")
	}
	if m.State == Pausada {
		parts = append(parts, "se reanuda lo pausado")
	}
	if unlocks >= 2 {
		parts = append(parts, fmt.Sprintf("desbloquea %d tareas", unlocks))
	}
	switch m.Size {
	case S:
		parts = append(parts, "facil (S)")
	case M:
		parts = append(parts, "mediana (M)")
	default:
		parts = append(parts, "grande (L)")
	}
	if unlocks == 1 {
		parts = append(parts, "desbloquea 1 tarea")
	}
	return strings.Join(parts, ", ")
}

// better orders two ready missions by the smart-queue rule.
func better(a, b Mission, unlocks map[string]int) bool {
	if pa, pb := a.EffectivePriority().Rank(), b.EffectivePriority().Rank(); pa != pb {
		return pa < pb
	}
	if (a.State == Pausada) != (b.State == Pausada) {
		return a.State == Pausada
	}
	ba, bb := unlocks[a.ID] >= 2, unlocks[b.ID] >= 2
	if ba != bb {
		return ba
	}
	if a.Size != b.Size {
		return a.Size.rank() < b.Size.rank()
	}
	if unlocks[a.ID] != unlocks[b.ID] {
		return unlocks[a.ID] > unlocks[b.ID]
	}
	return a.Seq < b.Seq
}

func planOf(st *diskState) PlanResult {
	byID := map[string]Mission{}
	for _, m := range st.Missions {
		byID[m.ID] = m
	}
	dependents := dependentsOf(st)
	// done: completada de verdad. virtual: completada, en curso
	// (se asume que termina) o ya puesta antes en el plan.
	done := map[string]bool{}
	virtual := map[string]bool{}
	for _, m := range st.Missions {
		if m.State == Completada {
			done[m.ID] = true
			virtual[m.ID] = true
		}
		if m.State == EnProgreso {
			virtual[m.ID] = true
		}
	}
	var pending []Mission
	for _, m := range st.Missions {
		if m.State == Pendiente || m.State == Pausada {
			pending = append(pending, m)
		}
	}
	res := PlanResult{Cycles: findCycles(st)}
	planned := map[string]bool{}
	for len(planned) < len(pending) {
		unlocks := map[string]int{}
		for id, ds := range dependents {
			n := 0
			for _, d := range ds {
				if !planned[d] {
					n++
				}
			}
			unlocks[id] = n
		}
		var ready []Mission
		for _, m := range pending {
			if planned[m.ID] {
				continue
			}
			ok := true
			for _, d := range m.DependsOn {
				if !virtual[d] {
					ok = false
					break
				}
			}
			if ok {
				ready = append(ready, m)
			}
		}
		if len(ready) == 0 {
			break
		}
		sort.SliceStable(ready, func(i, j int) bool {
			return better(ready[i], ready[j], unlocks)
		})
		m := ready[0]
		readyNow := true
		for _, d := range m.DependsOn {
			if !done[d] {
				readyNow = false
			}
		}
		res.Steps = append(res.Steps, PlanStep{
			Mission: m, Unlocks: unlocks[m.ID], ReadyNow: readyNow,
			Reason: stepReason(m, unlocks[m.ID]),
		})
		planned[m.ID] = true
		virtual[m.ID] = true
	}
	for _, m := range pending {
		if planned[m.ID] {
			continue
		}
		var on []string
		var notes []string
		for _, d := range m.DependsOn {
			if virtual[d] {
				continue
			}
			on = append(on, d)
			dm, ok := byID[d]
			switch {
			case !ok:
				notes = append(notes, d+" no existe en la cola")
			case dm.State == Bloqueada:
				notes = append(notes, d+" esta bloqueada")
			default:
				notes = append(notes, "espera a "+d)
			}
		}
		res.Waiting = append(res.Waiting, Waiting{
			Mission: m, WaitingOn: on,
			Reason: strings.Join(notes, "; "),
		})
	}
	sort.SliceStable(res.Waiting, func(i, j int) bool {
		return res.Waiting[i].Mission.Seq < res.Waiting[j].Mission.Seq
	})
	return res
}

// Plan organizes the whole queue without changing any state.
func (q *Queue) Plan() (PlanResult, error) {
	st, err := q.load()
	if err != nil {
		return PlanResult{}, err
	}
	return planOf(st), nil
}

// NextSmart peeks at the best mission that can run right now.
func (q *Queue) NextSmart() (PlanStep, bool, error) {
	plan, err := q.Plan()
	if err != nil {
		return PlanStep{}, false, err
	}
	for _, s := range plan.Steps {
		if s.ReadyNow {
			return s, true, nil
		}
	}
	return PlanStep{}, false, nil
}

// ClaimNextSmart claims the best ready-now mission for owner,
// respecting MaxInProgress and never claiming blocked work.
func (q *Queue) ClaimNextSmart(owner string) (PlanStep, bool, error) {
	now := q.now()
	var out PlanStep
	found := false
	err := q.mutate(func(st *diskState) error {
		if inProgress(st) >= q.maxInProgress() {
			return ErrBusy
		}
		plan := planOf(st)
		for _, s := range plan.Steps {
			if !s.ReadyNow {
				continue
			}
			m := find(st, s.Mission.ID)
			m.History = append(m.History, Transition{From: m.State,
				To: EnProgreso, Actor: owner, At: now,
				Reason: "reclamada (cola inteligente: " + s.Reason + ")"})
			m.State = EnProgreso
			m.Owner = owner
			m.UpdatedAt = now
			out = s
			out.Mission = *m
			found = true
			return nil
		}
		return nil
	})
	return out, found, err
}

// Explain renders the plan in clear Spanish, ready for chat.
func (r PlanResult) Explain() string {
	var b strings.Builder
	b.WriteString("🧭 Cola inteligente (organizar primero, ejecutar despues; 0 tokens):\n")
	if len(r.Steps) == 0 && len(r.Waiting) == 0 {
		b.WriteString("No hay misiones pendientes ni pausadas.\n")
	}
	for i, s := range r.Steps {
		mark := ""
		if !s.ReadyNow {
			mark = " (cuando termine lo que va antes)"
		}
		fmt.Fprintf(&b, "%d. %s [%s] %s — %s%s\n",
			i+1, s.Mission.ID, s.Mission.Size, s.Mission.Title, s.Reason, mark)
	}
	for _, w := range r.Waiting {
		fmt.Fprintf(&b, "⏸ %s [%s] %s — no puede avanzar: %s\n",
			w.Mission.ID, w.Mission.Size, w.Mission.Title, w.Reason)
	}
	for _, c := range r.Cycles {
		fmt.Fprintf(&b, "⚠ Dependencia circular: %s. Hay que romperla quitando una dependencia.\n",
			strings.Join(c, " -> "))
	}
	b.WriteString("Regla: urgente primero; pausada lista se reanuda; quien desbloquea 2 o mas va antes; despues lo facil (S, M, L) y FIFO. Lo bloqueado no frena lo demas.")
	return b.String()
}
