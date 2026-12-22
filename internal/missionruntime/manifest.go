package missionruntime

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"
)

// ToolOrigin declara de dónde viene una herramienta.
type ToolOrigin string

const (
	OriginBuiltin ToolOrigin = "builtin"
	OriginPlugin  ToolOrigin = "plugin"
	OriginMCP     ToolOrigin = "mcp"
	OriginUser    ToolOrigin = "usuario"
)

// Permission declara qué permiso exige ejecutar la herramienta.
type Permission string

const (
	PermissionNone     Permission = "ninguno"
	PermissionApproval Permission = "aprobacion"
	PermissionAdmin    Permission = "administrador"
)

// IdempotencyKind declara si repetir la llamada repite el efecto.
type IdempotencyKind string

const (
	IdempotencySafe   IdempotencyKind = "segura"
	IdempotencyKeyed  IdempotencyKind = "con_clave"
	IdempotencyUnsafe IdempotencyKind = "no_idempotente"
)

// ParallelismKind declara si la herramienta puede correr en paralelo.
type ParallelismKind string

const (
	ParallelismSafe   ParallelismKind = "paralela"
	ParallelismSerial ParallelismKind = "serial"
)

// CacheKind clasifica el resultado para fijar su TTL de caché por tipo.
type CacheKind string

const (
	CacheNone      CacheKind = "sin_cache"
	CacheStatic    CacheKind = "estatico"
	CacheSemi      CacheKind = "semiestatico"
	CacheDynamic   CacheKind = "dinamico"
	CacheVolatile  CacheKind = "volatil"
	CacheSensitive CacheKind = "sensible"
)

// DefaultCacheTTL devuelve el TTL por tipo de caché. Lo sensible y lo que no
// se cachea tienen TTL cero: nunca se sirven desde caché.
func DefaultCacheTTL(kind CacheKind) time.Duration {
	switch kind {
	case CacheStatic:
		return 24 * time.Hour
	case CacheSemi:
		return time.Hour
	case CacheDynamic:
		return 5 * time.Minute
	case CacheVolatile:
		return 30 * time.Second
	default:
		return 0
	}
}

// CachePolicy es la política de caché declarada en el manifiesto.
type CachePolicy struct {
	Kind CacheKind     `json:"kind"`
	TTL  time.Duration `json:"ttl_ns"`
}

// EffectiveTTL devuelve el TTL declarado o, si es cero y el tipo admite
// caché, el TTL por defecto del tipo.
func (c CachePolicy) EffectiveTTL() time.Duration {
	if c.Kind == CacheNone || c.Kind == CacheSensitive {
		return 0
	}
	if c.TTL > 0 {
		return c.TTL
	}
	return DefaultCacheTTL(c.Kind)
}

// CostEstimate estima el coste de una llamada en unidades de cuota y tokens.
type CostEstimate struct {
	QuotaUnits float64 `json:"quota_units"`
	Tokens     int     `json:"tokens"`
}

// ValidationSpec declara cómo se validan argumentos y resultado.
type ValidationSpec struct {
	ArgsSchema   string `json:"args_schema,omitempty"`
	ResultSchema string `json:"result_schema,omitempty"`
	Strict       bool   `json:"strict"`
}

// ToolManifest es el manifiesto único de una herramienta. Es la única fuente
// de verdad que ven el catálogo, la aprobación y la cuota: no hay descripciones
// paralelas que puedan divergir.
type ToolManifest struct {
	ID           string          `json:"id"` // dominio.accion
	Version      string          `json:"version"`
	Origin       ToolOrigin      `json:"origin"`
	Summary      string          `json:"summary"` // una línea
	Purpose      string          `json:"purpose"`
	WhenToUse    string          `json:"when_to_use"`
	WhenNotToUse string          `json:"when_not_to_use"`
	Risk         int             `json:"risk"` // 0 a 4
	Permission   Permission      `json:"permission"`
	Cost         CostEstimate    `json:"cost"`
	Timeout      time.Duration   `json:"timeout_ns"`
	Idempotency  IdempotencyKind `json:"idempotency"`
	Parallelism  ParallelismKind `json:"parallelism"`
	Cache        CachePolicy     `json:"cache"`
	Validation   ValidationSpec  `json:"validation"`
	// Ficha de efecto externo (Frente B): si la herramienta
	// produce un efecto fuera de la máquina, ExecuteTool lo
	// registra en internal/efectos antes de despachar. Sin
	// declarar, se presume que no sale nada (lectura/cálculo).
	EfectoExterno bool `json:"efecto_externo,omitempty"`
	// ClaveNativa: el destino deduplica por clave de idempotencia.
	ClaveNativa bool `json:"clave_nativa,omitempty"`
	// TieneSonda: hay sonda de solo lectura registrada para el
	// destino (Runtime.Sondas); sin sonda, lo irreversible exige
	// aprobación del dueño y lo incierto va a cuarentena manual.
	TieneSonda   bool `json:"tiene_sonda,omitempty"`
	Irreversible bool `json:"irreversible,omitempty"`
}

var (
	toolIDPattern  = regexp.MustCompile(`^[a-z][a-z0-9_]*\.[a-z][a-z0-9_]*$`)
	versionPattern = regexp.MustCompile(`^\d+\.\d+\.\d+$`)
)

// Validate comprueba el manifiesto completo. Un manifiesto inválido no entra
// en el registro: es preferible fallar al arrancar que descubrirlo en vuelo.
func (m ToolManifest) Validate() error {
	if !toolIDPattern.MatchString(m.ID) {
		return fmt.Errorf("missionruntime: id de herramienta %q no tiene forma dominio.accion", m.ID)
	}
	if !versionPattern.MatchString(m.Version) {
		return fmt.Errorf("missionruntime: versión %q de %s no es x.y.z", m.Version, m.ID)
	}
	switch m.Origin {
	case OriginBuiltin, OriginPlugin, OriginMCP, OriginUser:
	default:
		return fmt.Errorf("missionruntime: origen desconocido %q en %s", m.Origin, m.ID)
	}
	if strings.TrimSpace(m.Summary) == "" || strings.Contains(m.Summary, "\n") {
		return fmt.Errorf("missionruntime: el resumen de %s debe ser una línea no vacía", m.ID)
	}
	if strings.TrimSpace(m.Purpose) == "" || strings.TrimSpace(m.WhenToUse) == "" || strings.TrimSpace(m.WhenNotToUse) == "" {
		return fmt.Errorf("missionruntime: %s debe declarar propósito, cuándo usar y cuándo no usar", m.ID)
	}
	if m.Risk < 0 || m.Risk > 4 {
		return fmt.Errorf("missionruntime: riesgo %d de %s fuera de 0-4", m.Risk, m.ID)
	}
	switch m.Permission {
	case PermissionNone, PermissionApproval, PermissionAdmin:
	default:
		return fmt.Errorf("missionruntime: permiso desconocido %q en %s", m.Permission, m.ID)
	}
	if m.Risk >= 3 && m.Permission == PermissionNone {
		return fmt.Errorf("missionruntime: %s tiene riesgo %d y exige permiso", m.ID, m.Risk)
	}
	if m.Cost.QuotaUnits < 0 || m.Cost.Tokens < 0 {
		return fmt.Errorf("missionruntime: coste negativo en %s", m.ID)
	}
	if m.Timeout <= 0 {
		return fmt.Errorf("missionruntime: %s debe declarar un timeout positivo", m.ID)
	}
	switch m.Idempotency {
	case IdempotencySafe, IdempotencyKeyed, IdempotencyUnsafe:
	default:
		return fmt.Errorf("missionruntime: idempotencia desconocida %q en %s", m.Idempotency, m.ID)
	}
	switch m.Parallelism {
	case ParallelismSafe, ParallelismSerial:
	default:
		return fmt.Errorf("missionruntime: paralelismo desconocido %q en %s", m.Parallelism, m.ID)
	}
	switch m.Cache.Kind {
	case CacheNone, CacheStatic, CacheSemi, CacheDynamic, CacheVolatile, CacheSensitive:
	default:
		return fmt.Errorf("missionruntime: tipo de caché desconocido %q en %s", m.Cache.Kind, m.ID)
	}
	if (m.Cache.Kind == CacheNone || m.Cache.Kind == CacheSensitive) && m.Cache.TTL != 0 {
		return fmt.Errorf("missionruntime: %s no admite TTL con caché %s", m.ID, m.Cache.Kind)
	}
	if m.Cache.TTL < 0 {
		return fmt.Errorf("missionruntime: TTL negativo en %s", m.ID)
	}
	if m.Irreversible && !m.EfectoExterno {
		return fmt.Errorf("missionruntime: %s se declara irreversible sin efecto externo; la ficha es incoherente", m.ID)
	}
	if m.EfectoExterno && m.Irreversible && !m.TieneSonda && m.Permission == PermissionNone {
		// Irreversible sin sonda no corre en automático: la ficha
		// debe exigir aprobación del dueño para poder registrarse.
		return fmt.Errorf("missionruntime: %s es irreversible sin sonda y sin aprobación: no puede correr en automático", m.ID)
	}
	return nil
}

// Hash resume todo el manifiesto, incluida la descripción. Si cambia una
// sola palabra del resumen, el propósito o cuándo usarla, el hash cambia y
// cualquier aprobación atada a la versión anterior deja de servir.
func (m ToolManifest) Hash() string {
	data, _ := json.Marshal(m)
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

// CandidateLine es la representación de una candidata para el modelo:
// exactamente una línea, para que el catálogo no infle el contexto.
type CandidateLine struct {
	ID      string `json:"id"`
	Version string `json:"version"`
	Risk    int    `json:"risk"`
	Line    string `json:"line"`
}

// MaxCandidates es el máximo de candidatas que se presentan por turno.
const MaxCandidates = 12

// Registry guarda los manifiestos validados.
type Registry struct {
	mu    sync.RWMutex
	tools map[string]ToolManifest
}

// NewRegistry crea un registro vacío.
func NewRegistry() *Registry { return &Registry{tools: make(map[string]ToolManifest)} }

// Register valida e incorpora un manifiesto. Registrar el mismo id con otra
// versión sustituye la anterior, y su hash nuevo invalida aprobaciones viejas.
func (r *Registry) Register(m ToolManifest) error {
	if err := m.Validate(); err != nil {
		return err
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	r.tools[m.ID] = m
	return nil
}

// Get devuelve el manifiesto de una herramienta.
func (r *Registry) Get(id string) (ToolManifest, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	m, ok := r.tools[id]
	return m, ok
}

// List devuelve todos los manifiestos ordenados por id.
func (r *Registry) List() []ToolManifest {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := make([]ToolManifest, 0, len(r.tools))
	for _, m := range r.tools {
		out = append(out, m)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out
}

func tokenize(s string) []string {
	fields := strings.FieldsFunc(strings.ToLower(s), func(r rune) bool {
		return !(r >= 'a' && r <= 'z' || r >= '0' && r <= '9' || r == '.' || r == '_' || r > 127)
	})
	out := fields[:0]
	for _, f := range fields {
		if len(f) >= 3 {
			out = append(out, f)
		}
	}
	return out
}

func candidateScore(m ToolManifest, queryTokens []string) int {
	haystack := strings.ToLower(m.ID + " " + m.Summary + " " + m.Purpose + " " + m.WhenToUse)
	score := 0
	for _, tok := range queryTokens {
		if strings.Contains(haystack, tok) {
			score++
		}
		if strings.HasPrefix(strings.ToLower(m.ID), tok) {
			score += 2
		}
	}
	return score
}

// Candidates selecciona como máximo MaxCandidates herramientas para la
// consulta, cada una en una sola línea. El orden es determinista: puntuación
// descendente y, en empate, id ascendente.
func (r *Registry) Candidates(query string, limit int) []CandidateLine {
	if limit <= 0 || limit > MaxCandidates {
		limit = MaxCandidates
	}
	tokens := tokenize(query)
	type scored struct {
		m     ToolManifest
		score int
	}
	var all []scored
	for _, m := range r.List() {
		all = append(all, scored{m, candidateScore(m, tokens)})
	}
	sort.Slice(all, func(i, j int) bool {
		if all[i].score != all[j].score {
			return all[i].score > all[j].score
		}
		return all[i].m.ID < all[j].m.ID
	})
	if len(all) > limit {
		all = all[:limit]
	}
	out := make([]CandidateLine, 0, len(all))
	for _, s := range all {
		line := fmt.Sprintf("%s v%s riesgo %d: %s", s.m.ID, s.m.Version, s.m.Risk, normalizeSpace(s.m.Summary))
		out = append(out, CandidateLine{ID: s.m.ID, Version: s.m.Version, Risk: s.m.Risk, Line: line})
	}
	return out
}

// DiscoveryResult es el resultado de descubrir herramientas para una tarea.
type DiscoveryResult struct {
	Candidates    []CandidateLine
	TotalTools    int
	Truncated     bool
	DiscoveryTool ToolManifest
}

// DiscoveryManifest describe la herramienta de descubrimiento: cuando el
// catálogo recortado no basta, el modelo pide descubrir en vez de adivinar.
func DiscoveryManifest() ToolManifest {
	return ToolManifest{
		ID: "herramientas.descubrir", Version: "1.0.0", Origin: OriginBuiltin,
		Summary:      "Busca herramientas del registro que no entraron en el catálogo del turno.",
		Purpose:      "Ampliar el catálogo de candidatas con una consulta nueva.",
		WhenToUse:    "Cuando ninguna candidata del turno sirve para la tarea.",
		WhenNotToUse: "Cuando una candidata ya resuelve la tarea.",
		Risk:         0, Permission: PermissionNone,
		Cost: CostEstimate{QuotaUnits: 0, Tokens: 0}, Timeout: 2 * time.Second,
		Idempotency: IdempotencySafe, Parallelism: ParallelismSafe,
		Cache:      CachePolicy{Kind: CacheSemi},
		Validation: ValidationSpec{Strict: true},
	}
}

// Discover devuelve las candidatas y declara si el catálogo quedó truncado.
func (r *Registry) Discover(query string) DiscoveryResult {
	total := len(r.List())
	candidates := r.Candidates(query, MaxCandidates)
	return DiscoveryResult{
		Candidates:    candidates,
		TotalTools:    total,
		Truncated:     total > len(candidates),
		DiscoveryTool: DiscoveryManifest(),
	}
}
