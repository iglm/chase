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
	"unicode"
)

const (
	umbralFalloRecurrente      = 3
	umbralCorreccionRecurrente = 2
	umbralAtajoFrecuente       = 5
	umbralPromocionLLM         = 2
	maxEntriesUso              = 64
	maxErrorLen                = 160
	maxQuerySampleLen          = 120
	maxSignatureLen            = 120
)

// ToolUsage acumula éxitos y fallos reales por herramienta/ruta.
type ToolUsage struct {
	OK        int       `json:"ok"`
	Fail      int       `json:"fail"`
	LastError string    `json:"last_error,omitempty"`
	LastAt    time.Time `json:"last_at"`
}

// Total devuelve el número total de ejecuciones registradas (éxitos + fallos).
func (t ToolUsage) Total() int {
	return t.OK + t.Fail
}

// SuccessRate devuelve la tasa de éxito en [0, 1]. Si no hay ejecuciones, devuelve 0.
func (t ToolUsage) SuccessRate() float64 {
	total := t.Total()
	if total == 0 {
		return 0
	}
	return float64(t.OK) / float64(total)
}

// RouteRate resume éxitos, fallos y tasa de éxito de una ruta/herramienta o intención.
type RouteRate struct {
	Route       string  `json:"route"`
	OK          int     `json:"ok"`
	Fail        int     `json:"fail"`
	Total       int     `json:"total"`
	SuccessRate float64 `json:"success_rate"`
	LastError   string  `json:"last_error,omitempty"`
}

// QuerySignature guarda una firma normalizada de consulta enrutada por LLM.
type QuerySignature struct {
	Signature string    `json:"signature"`
	Sample    string    `json:"sample,omitempty"`
	Route     string    `json:"route,omitempty"`
	Count     int       `json:"count"`
	OK        int       `json:"ok"`
	Fail      int       `json:"fail"`
	LastAt    time.Time `json:"last_at"`
}

// Suggestion representa una candidata de promoción determinista (0 tokens) derivada del uso.
type Suggestion struct {
	Kind      string `json:"kind"`
	Key       string `json:"key"`
	Signature string `json:"signature,omitempty"`
	Sample    string `json:"sample,omitempty"`
	Route     string `json:"route,omitempty"`
	Count     int    `json:"count"`
	Reason    string `json:"reason"`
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
	LLMQueries   map[string]*QuerySignature  `json:"llm_queries,omitempty"`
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
	if u.profile.LLMQueries == nil {
		u.profile.LLMQueries = map[string]*QuerySignature{}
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
	if err := os.Chmod(tmp, 0o600); err != nil {
		_ = os.Remove(tmp)
		return err
	}
	if err := os.Rename(tmp, u.path()); err != nil {
		_ = os.Remove(tmp)
		return err
	}
	return nil
}

func (u *UsageTracker) observeTurnLocked(route string, ok bool, errMsg string) bool {
	key := slugUso(route)
	if key == "" {
		return false
	}
	u.profile.TotalTurns++
	if len(u.profile.CommandHits) < maxEntriesUso || u.profile.CommandHits[key] > 0 {
		u.profile.CommandHits[key]++
	}
	st, exists := u.profile.ToolStats[key]
	if !exists && len(u.profile.ToolStats) >= maxEntriesUso {
		return true
	}
	if !exists {
		st = &ToolUsage{}
		u.profile.ToolStats[key] = st
	}
	if ok {
		st.OK++
	} else {
		st.Fail++
		if s := truncarTexto(strings.TrimSpace(Redact(errMsg)), maxErrorLen); s != "" {
			st.LastError = s
		}
	}
	st.LastAt = time.Now().UTC()
	return true
}

// ObserveTurn registra una ruta o herramienta usada por el usuario (redactada y acotada).
func (u *UsageTracker) ObserveTurn(route string, ok bool, errMsg string) error {
	u.mu.Lock()
	defer u.mu.Unlock()
	u.ensureMaps()
	if !u.observeTurnLocked(route, ok, errMsg) {
		return nil
	}
	return u.saveLocked()
}

// ObserveLLMRoute registra una consulta enrutada por LLM junto con el resultado de su ruta.
// Mantiene firmas normalizadas (redactadas y acotadas) para detectar repeticiones promovibles a 0 tokens.
func (u *UsageTracker) ObserveLLMRoute(query, route string, ok bool, errMsg string) error {
	sig := querySignature(query)
	routeKey := slugUso(route)
	if sig == "" && routeKey == "" {
		return nil
	}
	u.mu.Lock()
	defer u.mu.Unlock()
	u.ensureMaps()

	changed := u.observeTurnLocked(route, ok, errMsg)
	if sig != "" {
		key := hashCorto(sig)
		qs, exists := u.profile.LLMQueries[key]
		if !exists {
			if len(u.profile.LLMQueries) >= maxEntriesUso {
				u.evictLLMQueryLocked()
			}
			sample := truncarTexto(strings.TrimSpace(Redact(query)), maxQuerySampleLen)
			qs = &QuerySignature{
				Signature: sig,
				Sample:    sample,
				Route:     routeKey,
			}
			u.profile.LLMQueries[key] = qs
		} else if routeKey != "" {
			qs.Route = routeKey
		}
		qs.Count++
		if ok {
			qs.OK++
		} else {
			qs.Fail++
		}
		qs.LastAt = time.Now().UTC()
		changed = true
	}
	if !changed {
		return nil
	}
	return u.saveLocked()
}

func (u *UsageTracker) evictLLMQueryLocked() {
	var victimKey string
	var victim *QuerySignature
	for k, v := range u.profile.LLMQueries {
		if victim == nil || v.Count < victim.Count || (v.Count == victim.Count && v.LastAt.Before(victim.LastAt)) {
			victimKey = k
			victim = v
		}
	}
	if victimKey != "" {
		delete(u.profile.LLMQueries, victimKey)
	}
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
	// 4. Consultas enrutadas por LLM repetidas (>= 2) -> candidatas a regla determinista (0 tokens)
	for hashKey, qs := range u.profile.LLMQueries {
		pk := "llm:" + hashKey
		if qs.Count >= umbralPromocionLLM && !u.profile.ProposedKeys[pk] {
			name := "promover-0-tokens-" + hashKey
			caso := fmt.Sprintf("Consulta LLM repetida %d veces (ruta=%s, firma=%s)", qs.Count, qs.Route, qs.Signature)
			test := "validar que la regla determinista resuelve la firma en <10 ms y 0 tokens"
			body := fmt.Sprintf("Promover firma %q hacia la ruta %q con enrutamiento determinista sin LLM.", qs.Signature, qs.Route)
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

// SuccessRate devuelve la tasa de éxito [0, 1] y el total de ejecuciones para una ruta o intención.
func (u *UsageTracker) SuccessRate(route string) (rate float64, total int) {
	key := slugUso(route)
	if key == "" {
		return 0, 0
	}
	u.mu.Lock()
	defer u.mu.Unlock()
	u.ensureMaps()
	st := u.profile.ToolStats[key]
	if st == nil {
		return 0, 0
	}
	return st.SuccessRate(), st.Total()
}

// RouteRates devuelve estadísticas de éxito/fallo de todas las rutas registradas,
// ordenadas por total de ejecuciones descendente y nombre ascendente.
func (u *UsageTracker) RouteRates() []RouteRate {
	u.mu.Lock()
	defer u.mu.Unlock()
	u.ensureMaps()
	out := make([]RouteRate, 0, len(u.profile.ToolStats))
	for route, st := range u.profile.ToolStats {
		if st == nil {
			continue
		}
		out = append(out, RouteRate{
			Route:       route,
			OK:          st.OK,
			Fail:        st.Fail,
			Total:       st.Total(),
			SuccessRate: st.SuccessRate(),
			LastError:   st.LastError,
		})
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Total == out[j].Total {
			return out[i].Route < out[j].Route
		}
		return out[i].Total > out[j].Total
	})
	return out
}

// Suggestions devuelve candidatas deterministas de promoción a 0 tokens para firmas
// enrutadas por LLM que se repiten >= 2 veces, ordenadas por frecuencia descendente.
func (u *UsageTracker) Suggestions() []Suggestion {
	u.mu.Lock()
	defer u.mu.Unlock()
	u.ensureMaps()
	return u.suggestionsLocked()
}

func (u *UsageTracker) suggestionsLocked() []Suggestion {
	var out []Suggestion
	for key, qs := range u.profile.LLMQueries {
		if qs == nil || qs.Count < umbralPromocionLLM {
			continue
		}
		reason := fmt.Sprintf("consulta enrutada por LLM %d veces; candidata a regla determinista (0 tokens)", qs.Count)
		if qs.Route != "" {
			reason = fmt.Sprintf("consulta enrutada por LLM %d veces a %q; candidata a regla determinista (0 tokens)", qs.Count, qs.Route)
		}
		out = append(out, Suggestion{
			Kind:      "zero_token_promotion",
			Key:       key,
			Signature: qs.Signature,
			Sample:    qs.Sample,
			Route:     qs.Route,
			Count:     qs.Count,
			Reason:    reason,
		})
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Count == out[j].Count {
			return out[i].Key < out[j].Key
		}
		return out[i].Count > out[j].Count
	})
	return out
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
				fmt.Fprintf(&b, "- %s: %d usos (%d ok, %d fallos, %.0f%% éxito)\n", it.k, it.v, st.OK, st.Fail, st.SuccessRate()*100)
			} else {
				fmt.Fprintf(&b, "- %s: %d usos\n", it.k, it.v)
			}
		}
	}
	if suggs := u.suggestionsLocked(); len(suggs) > 0 {
		limit := len(suggs)
		if limit > 5 {
			limit = 5
		}
		b.WriteString("Candidatas a 0 tokens:\n")
		for _, s := range suggs[:limit] {
			fmt.Fprintf(&b, "- %s (%d veces): %s\n", s.Signature, s.Count, s.Reason)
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

// querySignature normaliza una consulta (redactada) en una firma estable y acotada
// para agrupar peticiones equivalentes enrutadas por LLM.
func querySignature(s string) string {
	s = strings.ToLower(strings.TrimSpace(Redact(s)))
	if s == "" {
		return ""
	}
	var b strings.Builder
	prevSpace := false
	for _, r := range s {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			b.WriteRune(r)
			prevSpace = false
		} else if !prevSpace && b.Len() > 0 {
			b.WriteByte(' ')
			prevSpace = true
		}
		if b.Len() >= maxSignatureLen {
			break
		}
	}
	return strings.TrimSpace(b.String())
}

func truncarTexto(s string, maxBytes int) string {
	if maxBytes <= 0 || len(s) <= maxBytes {
		return s
	}
	// Evitar cortar una runa UTF-8 por la mitad.
	out := s[:maxBytes]
	for len(out) > 0 && (out[len(out)-1]&0xC0) == 0x80 {
		out = out[:len(out)-1]
	}
	if len(out) > 0 && (out[len(out)-1]&0x80) != 0 {
		out = out[:len(out)-1]
	}
	return out
}

func hashCorto(s string) string {
	h := sha256.Sum256([]byte(s))
	return hex.EncodeToString(h[:])[:8]
}
