package missionqueue

// Prioridades de la filita inteligente (Fase 2): urgente, normal y
// baja, detectadas en lenguaje natural sin prefijo que aprender.
// Dentro de cada prioridad el orden es estable (FIFO por Seq; en la
// cola de misiones el tamaño S→M→L desempata antes que Seq, regla
// de la casa ya vigente). La poda automática retira misiones
// completadas cada 50 cierres para que la cola no cargue basura.

import (
	"sort"
	"strings"
)

// Priority is the filita priority of a mission or request.
type Priority string

const (
	Urgente Priority = "urgente"
	Normal  Priority = "normal"
	Baja    Priority = "baja"
)

func (p Priority) Valid() bool { return p == Urgente || p == Normal || p == Baja }

// Rank orders priorities: urgente first, baja last. Unknown or empty
// (registros viejos) counts as normal, never as urgente.
func (p Priority) Rank() int {
	switch p {
	case Urgente:
		return 0
	case Baja:
		return 2
	default:
		return 1
	}
}

// EffectivePriority resolves the stored priority, honouring the
// legacy Urgent flag from records written before priorities existed.
func (m Mission) EffectivePriority() Priority {
	if m.Priority.Valid() {
		return m.Priority
	}
	if m.Urgent {
		return Urgente
	}
	return Normal
}

var (
	// La negación y el «sin prisa» mandan sobre la palabra urgente:
	// «no es urgente, cuando puedas» es baja, no urgente.
	bajaPhrases = []string{
		"sin prisa", "sin urgencia", "no es urgente", "no urgente",
		"cuando puedas", "cuando tengas tiempo", "cuando haya tiempo",
		"para luego", "para despues", "para mañana", "para manana",
		"no hay afan", "sin afan", "con calma", "prioridad baja",
		"es baja prioridad", "baja prioridad", "puede esperar",
		"no corre prisa", "sin apuro", "cuando quieras",
	}
	urgentePhrases = []string{
		"urgente", "urgentisimo", "urgentísimo", "de inmediato",
		"ya mismo", "cuanto antes", "lo antes posible", "para ya",
		"es para hoy", "para hoy mismo", "prioridad alta",
		"alta prioridad", "maxima prioridad", "máxima prioridad",
		"no puede esperar", "corre prisa", "hay afan", "con afan",
		"apurate", "apúrate", "de una vez por favor urgente",
	}
)

// DetectPriority reads the priority from natural language, accents
// or not. No prefix to learn: «esto es urgente», «sin prisa» and a
// plain request (normal) are the whole interface.
func DetectPriority(text string) Priority {
	low := foldAccents(strings.ToLower(strings.TrimSpace(text)))
	if low == "" {
		return Normal
	}
	for _, p := range bajaPhrases {
		if strings.Contains(low, foldAccents(p)) {
			return Baja
		}
	}
	for _, p := range urgentePhrases {
		if strings.Contains(low, foldAccents(p)) {
			return Urgente
		}
	}
	return Normal
}

func foldAccents(s string) string {
	r := strings.NewReplacer(
		"á", "a", "é", "e", "í", "i", "ó", "o", "ú", "u", "ü", "u",
		"à", "a", "è", "e", "ì", "i", "ò", "o", "ù", "u",
	)
	return r.Replace(s)
}

// PruneEvery: cada 50 misiones completadas se podan las viejas.
// PruneKeep: cuántas completadas recientes quedan para auditoría.
const (
	PruneEvery = 50
	PruneKeep  = 10
)

// pruneCompletedLocked removes the oldest completada missions beyond
// PruneKeep, never one that unfinished work still depends on (its
// dependents would wait forever on a missing ID). Returns how many
// were pruned. Caller holds the queue lock via mutate.
func pruneCompletedLocked(st *diskState) int {
	needed := map[string]bool{}
	for _, m := range st.Missions {
		if m.State != Completada {
			for _, d := range m.DependsOn {
				needed[d] = true
			}
		}
	}
	var completed []Mission
	for _, m := range st.Missions {
		if m.State == Completada {
			completed = append(completed, m)
		}
	}
	if len(completed) <= PruneKeep {
		return 0
	}
	sort.SliceStable(completed, func(i, j int) bool {
		return completed[i].Seq < completed[j].Seq
	})
	remove := map[string]bool{}
	for _, m := range completed[:len(completed)-PruneKeep] {
		if !needed[m.ID] {
			remove[m.ID] = true
		}
	}
	if len(remove) == 0 {
		return 0
	}
	kept := st.Missions[:0]
	for _, m := range st.Missions {
		if !remove[m.ID] {
			kept = append(kept, m)
		}
	}
	st.Missions = kept
	st.PrunedCompleted += len(remove)
	return len(remove)
}

// PruneCompleted runs the pruning now and reports how many completed
// missions were removed. Automatic pruning also fires inside
// Transition every PruneEvery completions.
func (q *Queue) PruneCompleted() (int, error) {
	n := 0
	err := q.mutate(func(st *diskState) error {
		n = pruneCompletedLocked(st)
		return nil
	})
	return n, err
}
