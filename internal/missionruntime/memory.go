package missionruntime

import (
	"fmt"
	"sort"
	"strings"
	"sync"
	"time"
)

// MemoryLayer es la capa de un recuerdo. Cada capa tiene una vida distinta y
// ninguna debe fingir ser otra.
type MemoryLayer string

const (
	LayerWorking  MemoryLayer = "trabajo"   // solo el turno o la misión
	LayerSession  MemoryLayer = "sesion"    // la conversación
	LayerProject  MemoryLayer = "proyecto"  // el proyecto o la finca
	LayerUser     MemoryLayer = "usuario"   // preferencias duraderas
	LayerEvidence MemoryLayer = "evidencia" // hechos con fuente citable
)

// Authority es la procedencia de un dato. El orden de autoridad para resolver
// contradicciones es usuario, luego herramienta o archivo, luego web, luego
// sistema, luego compactación y por último el modelo, que es quien menos
// puede afirmar un hecho sobre el mundo.
type Authority string

const (
	AuthorityUser       Authority = "usuario"
	AuthorityTool       Authority = "herramienta"
	AuthorityFile       Authority = "archivo"
	AuthorityWeb        Authority = "web"
	AuthoritySystem     Authority = "sistema"
	AuthorityCompaction Authority = "compactacion"
	AuthorityModel      Authority = "modelo"
)

// Rank devuelve el rango de autoridad; mayor gana en una contradicción.
func (a Authority) Rank() int {
	switch a {
	case AuthorityUser:
		return 6
	case AuthorityTool, AuthorityFile:
		return 5
	case AuthorityWeb:
		return 4
	case AuthoritySystem:
		return 3
	case AuthorityCompaction:
		return 2
	case AuthorityModel:
		return 1
	default:
		return 0
	}
}

// MemoryRecord es un recuerdo con procedencia declarada.
type MemoryRecord struct {
	ID         string      `json:"id"`
	Key        string      `json:"key"`
	Value      string      `json:"value,omitempty"`
	Layer      MemoryLayer `json:"layer"`
	Authority  Authority   `json:"authority"`
	Provenance string      `json:"provenance"`
	CreatedAt  time.Time   `json:"created_at"`
	// Tombstone marca un borrado real: el valor ya no existe y solo queda
	// la lápida con el hash de lo borrado, para auditar sin resucitarlo.
	Tombstone    bool      `json:"tombstone,omitempty"`
	DeletedHash  string    `json:"deleted_hash,omitempty"`
	DeletedAt    time.Time `json:"deleted_at,omitempty"`
	DeleteReason string    `json:"delete_reason,omitempty"`
}

// MemoryStore guarda recuerdos por capas con procedencia.
type MemoryStore struct {
	mu      sync.Mutex
	records map[string]*MemoryRecord
	seq     int
	now     func() time.Time
}

// NewMemoryStore crea un almacén vacío.
func NewMemoryStore() *MemoryStore {
	return &MemoryStore{records: make(map[string]*MemoryRecord), now: time.Now}
}

// Put guarda un recuerdo. La procedencia es obligatoria: un dato sin origen
// declarado no entra, porque después nadie podría resolver su contradicción.
func (s *MemoryStore) Put(key, value string, layer MemoryLayer, authority Authority, provenance string) (MemoryRecord, error) {
	if strings.TrimSpace(key) == "" || strings.TrimSpace(value) == "" {
		return MemoryRecord{}, fmt.Errorf("missionruntime: la memoria exige clave y valor")
	}
	if strings.TrimSpace(provenance) == "" {
		return MemoryRecord{}, fmt.Errorf("missionruntime: la memoria exige procedencia para %q", key)
	}
	if authority.Rank() == 0 {
		return MemoryRecord{}, fmt.Errorf("missionruntime: autoridad desconocida %q", authority)
	}
	switch layer {
	case LayerWorking, LayerSession, LayerProject, LayerUser, LayerEvidence:
	default:
		return MemoryRecord{}, fmt.Errorf("missionruntime: capa de memoria desconocida %q", layer)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.seq++
	rec := &MemoryRecord{
		ID: fmt.Sprintf("mem-%d", s.seq), Key: key, Value: value, Layer: layer,
		Authority: authority, Provenance: provenance, CreatedAt: s.now(),
	}
	s.records[rec.ID] = rec
	return *rec, nil
}

// Get devuelve un recuerdo vivo por id. Una lápida no se devuelve como dato.
func (s *MemoryStore) Get(id string) (MemoryRecord, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	rec, ok := s.records[id]
	if !ok || rec.Tombstone {
		return MemoryRecord{}, false
	}
	return *rec, true
}

func (s *MemoryStore) liveByKeyLocked(key string) []MemoryRecord {
	var out []MemoryRecord
	for _, rec := range s.records {
		if rec.Key == key && !rec.Tombstone {
			out = append(out, *rec)
		}
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Authority.Rank() != out[j].Authority.Rank() {
			return out[i].Authority.Rank() > out[j].Authority.Rank()
		}
		return out[i].CreatedAt.After(out[j].CreatedAt)
	})
	return out
}

// Resolve devuelve el recuerdo que manda para una clave: mayor autoridad y,
// en empate, el más reciente.
func (s *MemoryStore) Resolve(key string) (MemoryRecord, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	live := s.liveByKeyLocked(key)
	if len(live) == 0 {
		return MemoryRecord{}, false
	}
	return live[0], true
}

// Contradictions devuelve los recuerdos vivos de una clave que discrepan en
// el valor, ordenados por autoridad descendente. Si todos coinciden, no hay
// contradicción y se devuelve vacío.
func (s *MemoryStore) Contradictions(key string) []MemoryRecord {
	s.mu.Lock()
	defer s.mu.Unlock()
	live := s.liveByKeyLocked(key)
	values := make(map[string]bool)
	for _, rec := range live {
		values[rec.Value] = true
	}
	if len(values) <= 1 {
		return nil
	}
	return live
}

// Delete borra de verdad: el valor y la procedencia desaparecen y solo queda
// una lápida con el hash de lo borrado, el instante y el motivo.
func (s *MemoryStore) Delete(id, reason string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	rec, ok := s.records[id]
	if !ok {
		return fmt.Errorf("missionruntime: recuerdo %q no encontrado", id)
	}
	if rec.Tombstone {
		return fmt.Errorf("missionruntime: el recuerdo %q ya estaba borrado", id)
	}
	rec.DeletedHash = HashText(rec.Value)
	rec.Value = ""
	rec.Provenance = ""
	rec.Tombstone = true
	rec.DeletedAt = s.now()
	rec.DeleteReason = reason
	return nil
}

// Tombstones devuelve las lápidas de borrado, sin valores.
func (s *MemoryStore) Tombstones() []MemoryRecord {
	s.mu.Lock()
	defer s.mu.Unlock()
	var out []MemoryRecord
	for _, rec := range s.records {
		if rec.Tombstone {
			out = append(out, *rec)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].DeletedAt.Before(out[j].DeletedAt) })
	return out
}

// ContextAllocation es el reparto del presupuesto de contexto. El contexto
// construido nunca supera el 20 % de la ventana total, y dentro de ese tope
// se reparte 30/25/20/15/10 entre instrucciones, memoria del usuario,
// contexto del proyecto, evidencia e historial.
type ContextAllocation struct {
	TotalWindow    int
	Cap            int // 20 % de la ventana
	Instructions   int // 30 % del tope
	UserMemory     int // 25 % del tope
	ProjectContext int // 20 % del tope
	Evidence       int // 15 % del tope
	History        int // 10 % del tope
}

// AllocateContext calcula el tope del 20 % y su reparto 30/25/20/15/10. El
// resto por redondeo se suma a instrucciones para que la suma sea el tope.
func AllocateContext(totalWindow int) ContextAllocation {
	if totalWindow < 0 {
		totalWindow = 0
	}
	capTokens := totalWindow * 20 / 100
	alloc := ContextAllocation{
		TotalWindow:    totalWindow,
		Cap:            capTokens,
		Instructions:   capTokens * 30 / 100,
		UserMemory:     capTokens * 25 / 100,
		ProjectContext: capTokens * 20 / 100,
		Evidence:       capTokens * 15 / 100,
		History:        capTokens * 10 / 100,
	}
	alloc.Instructions += capTokens - (alloc.Instructions + alloc.UserMemory +
		alloc.ProjectContext + alloc.Evidence + alloc.History)
	return alloc
}

// Sum devuelve la suma del reparto, que debe ser exactamente el tope.
func (a ContextAllocation) Sum() int {
	return a.Instructions + a.UserMemory + a.ProjectContext + a.Evidence + a.History
}

// EstimateTokens estima tokens como un cuarto de los caracteres, suficiente
// para presupuestar sin depender de un tokenizador concreto.
func EstimateTokens(s string) int {
	return (len([]rune(s)) + 3) / 4
}

// SelectForContext elige recuerdos vivos por autoridad descendente hasta
// agotar el presupuesto de tokens indicado, sin pasarse nunca.
func (s *MemoryStore) SelectForContext(tokenBudget int) []MemoryRecord {
	s.mu.Lock()
	var live []MemoryRecord
	for _, rec := range s.records {
		if !rec.Tombstone {
			live = append(live, *rec)
		}
	}
	s.mu.Unlock()
	sort.Slice(live, func(i, j int) bool {
		if live[i].Authority.Rank() != live[j].Authority.Rank() {
			return live[i].Authority.Rank() > live[j].Authority.Rank()
		}
		return live[i].CreatedAt.After(live[j].CreatedAt)
	})
	var out []MemoryRecord
	used := 0
	for _, rec := range live {
		cost := EstimateTokens(rec.Key + ": " + rec.Value)
		if used+cost > tokenBudget {
			continue
		}
		used += cost
		out = append(out, rec)
	}
	return out
}
