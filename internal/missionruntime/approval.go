package missionruntime

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"sync"
	"time"
)

// CanonicalJSON normaliza un JSON para que el mismo contenido produzca los
// mismos bytes sin importar el orden de las claves ni los espacios.
func CanonicalJSON(raw json.RawMessage) ([]byte, error) {
	if len(bytes.TrimSpace(raw)) == 0 {
		raw = json.RawMessage("{}")
	}
	var value any
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()
	if err := dec.Decode(&value); err != nil {
		return nil, fmt.Errorf("missionruntime: argumentos no son JSON válido: %w", err)
	}
	normalized := normalizeJSONValue(value)
	return json.Marshal(normalized)
}

func normalizeJSONValue(v any) any {
	switch typed := v.(type) {
	case map[string]any:
		out := make(map[string]any, len(typed))
		for k, val := range typed {
			out[k] = normalizeJSONValue(val)
		}
		return out
	case []any:
		out := make([]any, len(typed))
		for i, val := range typed {
			out[i] = normalizeJSONValue(val)
		}
		return out
	case json.Number:
		if i, err := typed.Int64(); err == nil {
			return i
		}
		if f, err := typed.Float64(); err == nil {
			return f
		}
		return typed.String()
	default:
		return v
	}
}

// ArgsHash resume unos argumentos ya canonicalizados.
func ArgsHash(args json.RawMessage) (string, error) {
	canonical, err := CanonicalJSON(args)
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256(canonical)
	return hex.EncodeToString(sum[:]), nil
}

// ApprovalRequest describe exactamente lo que se pide aprobar. La aprobación
// queda atada por hash a herramienta, versión, argumentos, alcance y
// caducidad: cambiar cualquiera de esos campos la invalida.
type ApprovalRequest struct {
	ToolID      string          `json:"tool_id"`
	ToolVersion string          `json:"tool_version"`
	ToolHash    string          `json:"tool_hash,omitempty"`
	Args        json.RawMessage `json:"args"`
	Scope       string          `json:"scope"`
	ExpiresAt   time.Time       `json:"expires_at"`
}

// BindingHash calcula el hash de atadura de la solicitud.
func (r ApprovalRequest) BindingHash() (string, error) {
	argsHash, err := ArgsHash(r.Args)
	if err != nil {
		return "", err
	}
	payload := struct {
		ToolID      string    `json:"tool_id"`
		ToolVersion string    `json:"tool_version"`
		ToolHash    string    `json:"tool_hash,omitempty"`
		ArgsHash    string    `json:"args_hash"`
		Scope       string    `json:"scope"`
		ExpiresAt   time.Time `json:"expires_at"`
	}{r.ToolID, r.ToolVersion, r.ToolHash, argsHash, r.Scope, r.ExpiresAt.UTC()}
	data, err := json.Marshal(payload)
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:]), nil
}

// Approval es una aprobación emitida, reanudable y de un solo uso.
type Approval struct {
	ID       string          `json:"id"`
	Hash     string          `json:"hash"`
	Request  ApprovalRequest `json:"request"`
	IssuedAt time.Time       `json:"issued_at"`
	UsedAt   time.Time       `json:"used_at,omitempty"`
	used     bool
}

// Errores de aprobación, distinguibles por el llamador.
var (
	ErrApprovalNotFound    = errors.New("missionruntime: aprobación no encontrada")
	ErrApprovalMismatch    = errors.New("missionruntime: la aprobación no coincide con herramienta, versión, argumentos o alcance")
	ErrApprovalExpired     = errors.New("missionruntime: la aprobación caducó")
	ErrApprovalAlreadyUsed = errors.New("missionruntime: la aprobación ya se usó")
)

// ApprovalStore guarda aprobaciones pendientes de reanudar.
type ApprovalStore struct {
	mu        sync.Mutex
	approvals map[string]*Approval
	seq       int
	now       func() time.Time
}

// NewApprovalStore crea un almacén vacío.
func NewApprovalStore() *ApprovalStore {
	return &ApprovalStore{approvals: make(map[string]*Approval), now: time.Now}
}

// Issue emite una aprobación atada a la solicitud. Si la solicitud no trae
// caducidad, se aplica el TTL indicado; sin TTL ni caducidad, se rechaza,
// porque una aprobación eterna no es una aprobación segura.
func (s *ApprovalStore) Issue(req ApprovalRequest, ttl time.Duration) (Approval, error) {
	if req.ToolID == "" || req.ToolVersion == "" || req.Scope == "" {
		return Approval{}, fmt.Errorf("missionruntime: la aprobación exige herramienta, versión y alcance")
	}
	if req.ExpiresAt.IsZero() {
		if ttl <= 0 {
			return Approval{}, fmt.Errorf("missionruntime: la aprobación exige caducidad o TTL positivo")
		}
		req.ExpiresAt = s.now().Add(ttl)
	}
	hash, err := req.BindingHash()
	if err != nil {
		return Approval{}, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.seq++
	approval := &Approval{
		ID: fmt.Sprintf("apr-%d-%s", s.seq, hash[:12]), Hash: hash,
		Request: req, IssuedAt: s.now(),
	}
	s.approvals[approval.ID] = approval
	return *approval, nil
}

// Peek devuelve una aprobación sin consumirla, para mostrarla al usuario.
func (s *ApprovalStore) Peek(id string) (Approval, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	a, ok := s.approvals[id]
	if !ok {
		return Approval{}, false
	}
	return *a, true
}

// Consume verifica y gasta la aprobación en un solo acto. Cambiar un solo
// argumento, la versión, el alcance o la caducidad produce
// ErrApprovalMismatch; reutilizarla produce ErrApprovalAlreadyUsed.
func (s *ApprovalStore) Consume(id string, req ApprovalRequest, now time.Time) error {
	if now.IsZero() {
		now = s.now()
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	a, ok := s.approvals[id]
	if !ok {
		return ErrApprovalNotFound
	}
	if a.used {
		return ErrApprovalAlreadyUsed
	}
	if now.After(a.Request.ExpiresAt) {
		return ErrApprovalExpired
	}
	// La caducidad forma parte de la atadura: se compara con la emitida.
	req.ExpiresAt = a.Request.ExpiresAt
	hash, err := req.BindingHash()
	if err != nil {
		return err
	}
	if hash != a.Hash {
		return ErrApprovalMismatch
	}
	a.used = true
	a.UsedAt = now
	return nil
}

// LedgerEntry es el asiento de un efecto ya realizado.
type LedgerEntry struct {
	Key         string    `json:"key"`
	ToolID      string    `json:"tool_id"`
	ArgsHash    string    `json:"args_hash"`
	Result      string    `json:"result"`
	ResultHash  string    `json:"result_hash"`
	CompletedAt time.Time `json:"completed_at"`
}

// IdempotencyKey deriva la clave de herramienta, versión y argumentos.
func IdempotencyKey(toolID, version string, args json.RawMessage) (string, error) {
	argsHash, err := ArgsHash(args)
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256([]byte(toolID + "@" + version + ":" + argsHash))
	return hex.EncodeToString(sum[:]), nil
}

// Ledger impide repetir efectos: si la clave ya se completó, se devuelve el
// resultado guardado sin volver a ejecutar la función.
type Ledger struct {
	mu      sync.Mutex
	entries map[string]LedgerEntry
	pending map[string]bool
	now     func() time.Time
}

// NewLedger crea un ledger vacío.
func NewLedger() *Ledger {
	return &Ledger{entries: make(map[string]LedgerEntry), pending: make(map[string]bool), now: time.Now}
}

// Lookup devuelve el asiento completado de una clave, si existe.
func (l *Ledger) Lookup(key string) (LedgerEntry, bool) {
	l.mu.Lock()
	defer l.mu.Unlock()
	e, ok := l.entries[key]
	return e, ok
}

// ExecuteOnce ejecuta fn solo si la clave no se completó antes. Devuelve el
// resultado y si la función se ejecutó de verdad en esta llamada. Si fn
// falla, la reserva se libera para poder reintentar: el llamador debe usar
// fn solo para efectos que, al fallar, no dejan efecto parcial, o declarar
// la herramienta como no idempotente y no pasar por aquí.
func (l *Ledger) ExecuteOnce(key, toolID string, args json.RawMessage, fn func() (string, error)) (string, bool, error) {
	argsHash, err := ArgsHash(args)
	if err != nil {
		return "", false, err
	}
	l.mu.Lock()
	if entry, ok := l.entries[key]; ok {
		l.mu.Unlock()
		return entry.Result, false, nil
	}
	if l.pending[key] {
		l.mu.Unlock()
		return "", false, fmt.Errorf("missionruntime: la clave de idempotencia %s ya está en curso", key)
	}
	l.pending[key] = true
	l.mu.Unlock()

	result, err := fn()

	l.mu.Lock()
	defer l.mu.Unlock()
	delete(l.pending, key)
	if err != nil {
		return "", true, err
	}
	l.entries[key] = LedgerEntry{
		Key: key, ToolID: toolID, ArgsHash: argsHash, Result: result,
		ResultHash: HashText(result), CompletedAt: l.now(),
	}
	return result, true, nil
}

// ErrBudgetExceeded indica que la cuota por tarea llegó a su tope duro.
var ErrBudgetExceeded = errors.New("missionruntime: cuota de la tarea agotada; la misión se pausa")

// Budget es la cuota de una tarea con tope duro. Al llegar al tope no se
// sigue gastando «un poco más»: el cargo se rechaza y la misión se pausa.
type Budget struct {
	mu     sync.Mutex
	Limit  float64
	spent  float64
	paused bool
}

// NewBudget crea una cuota con el límite indicado. Un límite cero o negativo
// significa sin gasto permitido, no gasto infinito.
func NewBudget(limit float64) *Budget { return &Budget{Limit: limit} }

// Spent devuelve lo gastado.
func (b *Budget) Spent() float64 {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.spent
}

// Remaining devuelve lo que queda antes del tope.
func (b *Budget) Remaining() float64 {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.Limit-b.spent < 0 {
		return 0
	}
	return b.Limit - b.spent
}

// Paused indica si la cuota ya pausó la tarea.
func (b *Budget) Paused() bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.paused
}

// CanAfford indica si un cargo cabe en la cuota sin cargarlo todavía. Sirve
// para no consumir una aprobación de un solo uso en una llamada que la cuota
// va a pausar de todos modos.
func (b *Budget) CanAfford(amount float64) bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	return !b.paused && amount >= 0 && b.spent+amount <= b.Limit
}

// Charge intenta cargar un coste. Si el cargo supera el tope, no se carga
// nada, la cuota queda pausada y se devuelve ErrBudgetExceeded.
func (b *Budget) Charge(amount float64) error {
	if amount < 0 {
		return fmt.Errorf("missionruntime: cargo de cuota negativo")
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.paused || b.spent+amount > b.Limit {
		b.paused = true
		return ErrBudgetExceeded
	}
	b.spent += amount
	return nil
}

// TopUp amplía el límite con autorización expresa y levanta la pausa.
func (b *Budget) TopUp(extra float64) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if extra > 0 {
		b.Limit += extra
		b.paused = false
	}
}

// CostPerCompletedTask calcula el coste por tarea terminada. Sin tareas
// terminadas no hay cociente honesto y se devuelve ok en falso.
func CostPerCompletedTask(totalCost float64, completed int) (float64, bool) {
	if completed <= 0 {
		return 0, false
	}
	return totalCost / float64(completed), true
}
