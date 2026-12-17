// Package taskstate: estado de tarea tipado, versionado y persistente
// en JSONL append-only con fsync y permisos 0600. Un numero sin unidad
// no entra. Solo el usuario crea hechos. Solo stdlib.
package taskstate

import (
	"bufio"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"os"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
)

type Value struct {
	Kind   string // numero|texto|bool
	Number float64
	Text   string
	Bool   bool
	Unit   string
}

func Num(v float64, unit string) Value { return Value{Kind: "numero", Number: v, Unit: unit} }

func (v Value) hash() string {
	b, _ := json.Marshal(v)
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:])
}

type event struct {
	Schema     int               `json:"schema"`
	Seq        int64             `json:"seq"`
	TaskID     string            `json:"task_id"`
	Type       string            `json:"type"` // fact|derived|node|node_state
	Key        string            `json:"key"`
	Value      *Value            `json:"value,omitempty"`
	Source     string            `json:"source,omitempty"`
	Formula    string            `json:"formula,omitempty"`
	InputHash  map[string]string `json:"input_hash,omitempty"`
	Deps       []string          `json:"deps,omitempty"`
	State      string            `json:"state,omitempty"`
	Checkpoint string            `json:"checkpoint,omitempty"`
}

type fact struct {
	Value   Value
	Version int
	Source  string
	Hash    string
}

type derived struct {
	Value     Value
	Formula   string
	InputHash map[string]string
}

type node struct {
	Deps       []string
	State      string // pending|running|done|failed
	Checkpoint string
}

type Store struct {
	mu      sync.Mutex
	f       *os.File
	path    string
	seq     int64
	facts   map[string]map[string]*fact
	derived map[string]map[string]*derived
	nodes   map[string]map[string]*node
}

func Open(path string) (*Store, error) {
	s := &Store{path: path, facts: map[string]map[string]*fact{},
		derived: map[string]map[string]*derived{}, nodes: map[string]map[string]*node{}}
	if data, err := os.ReadFile(path); err == nil && len(data) > 0 {
		lines := strings.Split(strings.TrimRight(string(data), "\n"), "\n")
		for i, ln := range lines {
			var ev event
			if err := json.Unmarshal([]byte(ln), &ev); err != nil {
				if i == len(lines)-1 {
					break // ultima linea truncada por crash: se ignora
				}
				return nil, fmt.Errorf("corrupcion en linea %d: %w", i+1, err)
			}
			if ev.Schema > 1 {
				return nil, fmt.Errorf("schema %d mas nuevo que el soportado (1)", ev.Schema)
			}
			s.seq = ev.Seq
			s.apply(ev)
		}
	}
	// nodo running tras reinicio vuelve a pending con su checkpoint
	for _, ns := range s.nodes {
		for _, n := range ns {
			if n.State == "running" {
				n.State = "pending"
			}
		}
	}
	f, err := os.OpenFile(path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0600)
	if err != nil {
		return nil, err
	}
	s.f = f
	return s, nil
}

func (s *Store) Close() error { return s.f.Close() }

func (s *Store) apply(ev event) {
	switch ev.Type {
	case "fact":
		m := s.facts[ev.TaskID]
		if m == nil {
			m = map[string]*fact{}
			s.facts[ev.TaskID] = m
		}
		ver := 1
		if prev, ok := m[ev.Key]; ok {
			ver = prev.Version + 1
		}
		m[ev.Key] = &fact{Value: *ev.Value, Version: ver, Source: ev.Source, Hash: ev.Value.hash()}
	case "derived":
		m := s.derived[ev.TaskID]
		if m == nil {
			m = map[string]*derived{}
			s.derived[ev.TaskID] = m
		}
		m[ev.Key] = &derived{Value: *ev.Value, Formula: ev.Formula, InputHash: ev.InputHash}
	case "node":
		m := s.nodes[ev.TaskID]
		if m == nil {
			m = map[string]*node{}
			s.nodes[ev.TaskID] = m
		}
		m[ev.Key] = &node{Deps: ev.Deps, State: "pending"}
	case "node_state":
		if n, ok := s.nodes[ev.TaskID][ev.Key]; ok {
			n.State = ev.State
			if ev.Checkpoint != "" {
				n.Checkpoint = ev.Checkpoint
			}
		}
	}
}

func (s *Store) append(ev event) error {
	s.seq++
	ev.Schema, ev.Seq = 1, s.seq
	b, _ := json.Marshal(ev)
	w := bufio.NewWriter(s.f)
	if _, err := w.Write(append(b, '\n')); err != nil {
		return err
	}
	if err := w.Flush(); err != nil {
		return err
	}
	if err := s.f.Sync(); err != nil {
		return err
	}
	s.apply(ev)
	return nil
}

func (s *Store) SetFact(task, key string, v Value, source string) error {
	if v.Kind == "numero" && v.Unit == "" {
		return errors.New("un numero sin unidad no entra al estado")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if prev, ok := s.facts[task][key]; ok && prev.Hash == v.hash() {
		return nil // mismo valor: sin evento
	}
	return s.append(event{TaskID: task, Type: "fact", Key: key, Value: &v, Source: source})
}

func (s *Store) GetFact(task, key string) (Value, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	f, ok := s.facts[task][key]
	if !ok {
		return Value{}, false
	}
	return f.Value, true
}

func (s *Store) SetDerived(task, key, formula string, inputs []string, v Value) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	ih := map[string]string{}
	for _, in := range inputs {
		f, ok := s.facts[task][in]
		if !ok {
			if d, ok2 := s.derived[task][in]; ok2 {
				ih[in] = d.Value.hash()
				continue
			}
			return fmt.Errorf("entrada desconocida: %s", in)
		}
		ih[in] = f.Hash
	}
	return s.append(event{TaskID: task, Type: "derived", Key: key, Value: &v, Formula: formula, InputHash: ih})
}

// IsStale: un derivado esta obsoleto si alguna entrada cambio de hash,
// transitivamente a traves de otros derivados.
func (s *Store) IsStale(task, key string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.stale(task, key, map[string]bool{})
}

func (s *Store) stale(task, key string, visiting map[string]bool) bool {
	d, ok := s.derived[task][key]
	if !ok || visiting[key] {
		return false
	}
	visiting[key] = true
	for in, h := range d.InputHash {
		if f, ok := s.facts[task][in]; ok {
			if f.Hash != h {
				return true
			}
			continue
		}
		if dd, ok := s.derived[task][in]; ok {
			if dd.Value.hash() != h || s.stale(task, in, visiting) {
				return true
			}
		}
	}
	return false
}

// --- DAG con checkpoint ---

func (s *Store) AddNode(task, id string, deps []string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, d := range deps {
		if _, ok := s.nodes[task][d]; !ok {
			return fmt.Errorf("dependencia desconocida (ciclos imposibles): %s", d)
		}
	}
	return s.append(event{TaskID: task, Type: "node", Key: id, Deps: deps})
}

func (s *Store) SetNodeState(task, id, state, checkpoint string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.nodes[task][id]; !ok {
		return fmt.Errorf("nodo desconocido: %s", id)
	}
	return s.append(event{TaskID: task, Type: "node_state", Key: id, State: state, Checkpoint: checkpoint})
}

func (s *Store) Ready(task string) []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	var out []string
	for id, n := range s.nodes[task] {
		if n.State != "pending" {
			continue
		}
		ok := true
		for _, d := range n.Deps {
			if s.nodes[task][d].State != "done" {
				ok = false
			}
		}
		if ok {
			out = append(out, id)
		}
	}
	sort.Strings(out)
	return out
}

func (s *Store) NodeCheckpoint(task, id string) string {
	s.mu.Lock()
	defer s.mu.Unlock()
	if n, ok := s.nodes[task][id]; ok {
		return n.Checkpoint
	}
	return ""
}

// --- Reconstruccion desde mensajes (solo usuario crea hechos) ---

type Message struct {
	Role string
	Text string
}

var (
	reArea   = regexp.MustCompile(`([\d.,]+)\s*(?:hectareas|ha)\b`)
	reDosis  = regexp.MustCompile(`([\d.,]+)\s*kg/ha`)
	reSaco   = regexp.MustCompile(`sacos? de ([\d.,]+)\s*kg`)
	rePrecio = regexp.MustCompile(`([\d.,]+)\s*(?:pesos|COP)(?: por saco)?`)
	reKV     = regexp.MustCompile(`(\w+)=([\d.,]+)`)
)

func parseES(s string) float64 {
	if strings.Contains(s, ",") {
		s = strings.ReplaceAll(strings.ReplaceAll(s, ".", ""), ",", ".")
	} else if strings.Count(s, ".") >= 1 {
		parts := strings.Split(s, ".")
		if len(parts[len(parts)-1]) == 3 {
			s = strings.ReplaceAll(s, ".", "")
		}
	}
	n, _ := strconv.ParseFloat(s, 64)
	return n
}

func (s *Store) Reconstruct(task string, msgs []Message) error {
	for i, m := range msgs {
		if m.Role != "user" {
			continue // lo que dijo el asistente nunca se promueve a estado
		}
		t := strings.NewReplacer("á", "a", "é", "e", "í", "i", "ó", "o", "ú", "u").Replace(strings.ToLower(m.Text))
		src := fmt.Sprintf("msg-%d", i)
		if mm := reArea.FindStringSubmatch(t); mm != nil {
			if err := s.SetFact(task, "area", Num(parseES(mm[1]), "ha"), src); err != nil {
				return err
			}
		}
		if mm := reDosis.FindStringSubmatch(t); mm != nil {
			_ = s.SetFact(task, "dosis", Num(parseES(mm[1]), "kg/ha"), src)
		}
		if mm := reSaco.FindStringSubmatch(t); mm != nil {
			_ = s.SetFact(task, "saco", Num(parseES(mm[1]), "kg"), src)
		}
		if mm := rePrecio.FindStringSubmatch(t); mm != nil {
			_ = s.SetFact(task, "precio_saco", Num(parseES(mm[1]), "COP"), src)
		}
		for _, mm := range reKV.FindAllStringSubmatch(t, -1) {
			_ = s.SetFact(task, mm[1], Num(parseES(mm[2]), "unidad"), src)
		}
	}
	return nil
}

// PlanSacos: kilos, sacos (techo) y total desde el estado.
func PlanSacos(areaHa, dosisKgHa, sacoKg, precioCOP float64) (kilos float64, sacos int, total float64) {
	kilos = areaHa * dosisKgHa
	sacos = int(math.Ceil(kilos / sacoKg))
	total = float64(sacos) * precioCOP
	return
}
