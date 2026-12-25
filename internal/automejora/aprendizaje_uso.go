package automejora

import (
	"crypto/sha256"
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
)

const (
	umbralFalloRecurrente      = 3
	umbralCorreccionRecurrente = 2
	umbralAtajoFrecuente       = 5
	maxEntriesUso              = 64
)

// ToolUsage acumula éxitos y fallos reales por herramienta/ruta.
type ToolUsage struct {
	OK        int       `json:"ok"`
	Fail      int       `json:"fail"`
	LastError string    `json:"last_error,omitempty"`
	LastAt    time.Time `json:"last_at"`
}

// CorrectionEntry guarda una corrección redactada del usuario y sus repeticiones.
type CorrectionEntry struct {
	Text   string    `json:"text"`
	Count  int       `json:"count"`
	LastAt time.Time `json:"last_at"`
}

// UsageProfile persiste en <dir>/uso.json hábitos reales de uso (0 tokens, sin secretos).
type UsageProfile struct {
	UpdatedAt    time.Time                   `json:"updated_at"`
	TotalTurns   int                         `json:"total_turns"`
	CommandHits  map[string]int              `json:"command_hits"`
	ToolStats    map[string]*ToolUsage       `json:"tool_stats"`
	Corrections  map[string]*CorrectionEntry `json:"corrections"`
	Preferences  map[string]string           `json:"preferences"`
	ProposedKeys map[string]bool             `json:"proposed_keys"`
}

// UsageTracker gestiona de forma segura la lectura/escritura atómica de uso.json.
type UsageTracker struct {
	dir     string
	mu      sync.Mutex
	profile UsageProfile
}

// OpenUsage carga o inicializa el perfil de uso en <dir>/uso.json.
func OpenUsage(dir string) (*UsageTracker, error) {
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil, err
	}
	u := &UsageTracker{dir: dir}
	if err := u.load(); err != nil && !errors.Is(err, os.ErrNotExist) {
		return nil, err
	}
	u.ensureMaps()
	return u, nil
}

func (u *UsageTracker) path() string { return filepath.Join(u.dir, "uso.json") }

func (u *UsageTracker) ensureMaps() {
	if u.profile.CommandHits == nil {
		u.profile.CommandHits = map[string]int{}
	}
	if u.profile.ToolStats == nil {
		u.profile.ToolStats = map[string]*ToolUsage{}
	}
	if u.profile.Corrections == nil {
		u.profile.Corrections = map[string]*CorrectionEntry{}
	}
	if u.profile.Preferences == nil {
		u.profile.Preferences = map[string]string{}
	}
	if u.profile.ProposedKeys == nil {
		u.profile.ProposedKeys = map[string]bool{}
	}
}

func (u *UsageTracker) load() error {
	b, err := os.ReadFile(u.path())
	if err != nil {
		return err
	}
	var p UsageProfile
	if err := json.Unmarshal(b, &p); err != nil {
		return fmt.Errorf("uso.json corrupto: %w", err)
	}
	u.profile = p
	return nil
}

func (u *UsageTracker) saveLocked() error {
	u.profile.UpdatedAt = time.Now().UTC()
	b, err := json.MarshalIndent(u.profile, "", "  ")
	if err != nil {
		return err
	}
	tmp := u.path() + ".tmp"
	if err := os.WriteFile(tmp, b, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, u.path())
}

// ObserveTurn registra una ruta o herramienta usada por el usuario (redactada y acotada).
func (u *UsageTracker) ObserveTurn(route string, ok bool, errMsg string) error {
	key := slugUso(route)
	if key == "" {
		return nil
	}
	u.mu.Lock()
	defer u.mu.Unlock()
	u.ensureMaps()
	u.profile.TotalTurns++
	if len(u.profile.CommandHits) < maxEntriesUso || u.profile.CommandHits[key] > 0 {
		u.profile.CommandHits[key]++
	}
	st, exists := u.profile.ToolStats[key]
	if !exists && len(u.profile.ToolStats) >= maxEntriesUso {
		return u.saveLocked()
	}
	if !exists {
		st = &ToolUsage{}
		u.profile.ToolStats[key] = st
	}
	if ok {
		st.OK++
	} else {
		st.Fail++
		if s := strings.TrimSpace(Redact(errMsg)); s != "" {
			if len(s) > 160 {
				s = s[:160]
			}
			st.LastError = s
		}
	}
	st.LastAt = time.Now().UTC()
	return u.saveLocked()
}

// RecordCorrection almacena una corrección explícita del usuario (sin secretos).
func (u *UsageTracker) RecordCorrection(texto string) (int, error) {
	clean := strings.TrimSpace(Redact(texto))
	if clean == "" {
		return 0, errors.New("corrección vacía")
	}
	if Forbidden(clean) {
		return 0, errors.New("corrección bloqueada por política de seguridad")
	}
	key := hashCorto(strings.ToLower(clean))
	u.mu.Lock()
	defer u.mu.Unlock()
	u.ensureMaps()
	e, exists := u.profile.Corrections[key]
	if !exists {
		if len(u.profile.Corrections) >= maxEntriesUso {
			return 0, errors.New("límite de correcciones activas alcanzado")
		}
		e = &CorrectionEntry{Text: clean}
		u.profile.Corrections[key] = e
	}
	e.Count++
	e.LastAt = time.Now().UTC()
	if err := u.saveLocked(); err != nil {
		return e.Count, err
	}
	return e.Count, nil
}

// SetPreference guarda una preferencia explícita confirmada por el dueño.
func (u *UsageTracker) SetPreference(clave, valor string) error {
	k := slugUso(clave)
	v := strings.TrimSpace(Redact(valor))
	if k == "" || v == "" {
		return errors.New("preferencia incompleta")
	}
	if Forbidden(k + " " + v) {
		return errors.New("preferencia bloqueada por política de seguridad")
	}
	u.mu.Lock()
	defer u.mu.Unlock()
	u.ensureMaps()
	if len(u.profile.Preferences) >= maxEntriesUso {
		if _, ok := u.profile.Preferences[k]; !ok {
			return errors.New("límite de preferencias alcanzado")
		}
	}
	u.profile.Preferences[k] = v
	return u.saveLocked()
}

// GenerateProposals evalúa los umbrales de uso y registra propuestas reales
// en Registry. Jamás aplica cambios en silencio: todas quedan para revisión
// y aprobación explícita del dueño.
func (u *UsageTracker) GenerateProposals(reg *Registry) ([]Proposal, error) {
	if reg == nil {
		return nil, errors.New("registro de automejora ausente")
	}
	u.mu.Lock()
	defer u.mu.Unlock()
	u.ensureMaps()
	var created []Proposal
	changed := false

	// 1. Fallos recurrentes de herramienta (>= 3)
	for tool, st := range u.profile.ToolStats {
		pk := "fallo:" + tool
		if st.Fail >= umbralFalloRecurrente && !u.profile.ProposedKeys[pk] {
			name := "diagnostico-" + tool
			caso := fmt.Sprintf("Herramienta %s falló %d veces (último: %s)", tool, st.Fail, st.LastError)
			test := fmt.Sprintf("verificar que %s degrada con mensaje claro y código de salida controlado", tool)
			body := fmt.Sprintf("Añadir chequeo previo y guía de recuperación cuando %s falla en entorno local.", tool)
			p := NewProposal(name, caso, test, body)
			if saved, err := reg.Propose(p); err == nil {
				created = append(created, saved)
				u.profile.ProposedKeys[pk] = true
				changed = true
			}
		}
	}
	// 2. Correcciones repetidas (>= 2)
	for hashKey, c := range u.profile.Corrections {
		pk := "correccion:" + hashKey
		if c.Count >= umbralCorreccionRecurrente && !u.profile.ProposedKeys[pk] {
			name := "regla-usuario-" + hashKey
			caso := fmt.Sprintf("Corrección repetida %d veces: %s", c.Count, c.Text)
			test := "validar que el router/prompt respeta la corrección sin secuestrar conversación abierta"
			body := "Incorporar preferencia aprendida del dueño: " + c.Text
			p := NewProposal(name, caso, test, body)
			if saved, err := reg.Propose(p); err == nil {
				created = append(created, saved)
				u.profile.ProposedKeys[pk] = true
				changed = true
			}
		}
	}
	// 3. Comandos/rutas frecuentes (>= 5)
	for cmd, n := range u.profile.CommandHits {
		pk := "atajo:" + cmd
		if n >= umbralAtajoFrecuente && !u.profile.ProposedKeys[pk] {
			name := "atajo-" + cmd
			caso := fmt.Sprintf("Ruta/comando %s usado %d veces", cmd, n)
			test := fmt.Sprintf("confirmar que el atajo para %s responde en <100 ms y 0 tokens", cmd)
			body := fmt.Sprintf("Promover %s a atajo rápido sugerido en el menú y ayuda local.", cmd)
			p := NewProposal(name, caso, test, body)
			if saved, err := reg.Propose(p); err == nil {
				created = append(created, saved)
				u.profile.ProposedKeys[pk] = true
				changed = true
			}
		}
	}
	if changed {
		if err := u.saveLocked(); err != nil {
			return created, err
		}
	}
	return created, nil
}

// Summary devuelve un informe legible a 0 tokens del aprendizaje por uso.
func (u *UsageTracker) Summary() string {
	u.mu.Lock()
	defer u.mu.Unlock()
	u.ensureMaps()
	var b strings.Builder
	fmt.Fprintf(&b, "Automejora por uso: %d turnos observados, %d preferencias, %d correcciones, %d propuestas emitidas.\n",
		u.profile.TotalTurns, len(u.profile.Preferences), len(u.profile.Corrections), len(u.profile.ProposedKeys))
	if len(u.profile.CommandHits) > 0 {
		type kv struct {
			k string
			v int
		}
		var top []kv
		for k, v := range u.profile.CommandHits {
			top = append(top, kv{k, v})
		}
		sort.Slice(top, func(i, j int) bool {
			if top[i].v == top[j].v {
				return top[i].k < top[j].k
			}
			return top[i].v > top[j].v
		})
		limit := len(top)
		if limit > 5 {
			limit = 5
		}
		b.WriteString("Rutas más usadas:\n")
		for _, it := range top[:limit] {
			st := u.profile.ToolStats[it.k]
			if st != nil && st.Fail > 0 {
				fmt.Fprintf(&b, "- %s: %d usos (%d ok, %d fallos)\n", it.k, it.v, st.OK, st.Fail)
			} else {
				fmt.Fprintf(&b, "- %s: %d usos\n", it.k, it.v)
			}
		}
	}
	if len(u.profile.Preferences) > 0 {
		keys := make([]string, 0, len(u.profile.Preferences))
		for k := range u.profile.Preferences {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		b.WriteString("Preferencias activas:\n")
		for _, k := range keys {
			fmt.Fprintf(&b, "- %s: %s\n", k, u.profile.Preferences[k])
		}
	}
	b.WriteString("Freno activo: ninguna propuesta se aplica sola; todas esperan tu aprobación y son reversibles por hash.")
	return b.String()
}

func slugUso(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	var b strings.Builder
	prevDash := false
	for _, r := range s {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			b.WriteRune(r)
			prevDash = false
		} else if !prevDash && b.Len() > 0 {
			b.WriteByte('-')
			prevDash = true
		}
		if b.Len() >= 32 {
			break
		}
	}
	return strings.Trim(b.String(), "-")
}

func hashCorto(s string) string {
	h := sha256.Sum256([]byte(s))
	return hex.EncodeToString(h[:])[:8]
}
