// Package budget implementa presupuesto duro multidimensional para Chase:
// tokens, dinero, tiempo y llamadas, con reserva previa, ledger idempotente
// ante cancelación/timeout, fallo cerrado y caché por hash+versión.
// Solo biblioteca estándar. Una dimensión con límite 0 significa "sin tope
// en esa dimensión" y debe declararse así en la configuración del usuario.
package budget

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"sync"
	"time"
)

// ReservaCost es un consumo o una estimación en las cuatro dimensiones.
type ReservaCost struct {
	Tokens     int64
	MoneyCents int64 // centavos de la moneda configurada; nunca float
	Calls      int64
	Time       time.Duration
}

func (c ReservaCost) validate() error {
	if c.Tokens < 0 || c.MoneyCents < 0 || c.Calls < 0 || c.Time < 0 {
		return errors.New("budget: costo negativo")
	}
	return nil
}

func (c ReservaCost) add(o ReservaCost) ReservaCost {
	return ReservaCost{c.Tokens + o.Tokens, c.MoneyCents + o.MoneyCents, c.Calls + o.Calls, c.Time + o.Time}
}

// ErrReservaExceeded se devuelve cuando una reserva no cabe: fallo cerrado,
// nunca se ejecuta "a ver si alcanza".
var ErrReservaExceeded = errors.New("budget: presupuesto insuficiente")

type reservaState int

const (
	reserved reservaState = iota
	committed
	released
)

type reservaEntry struct {
	estimate ReservaCost
	actual   ReservaCost
	st       reservaState
}

// Ledger es seguro para uso concurrente (cola/enjambre).
type ReservaLedger struct {
	mu       sync.Mutex
	limits   ReservaCost
	spent    ReservaCost
	reserved ReservaCost
	entries  map[string]*reservaEntry
}

func NewReserva(limits ReservaCost) (*ReservaLedger, error) {
	if err := limits.validate(); err != nil {
		return nil, err
	}
	return &ReservaLedger{limits: limits, entries: map[string]*reservaEntry{}}, nil
}

func (l *ReservaLedger) fitsLocked(extra ReservaCost) bool {
	total := l.spent.add(l.reserved).add(extra)
	if l.limits.Tokens > 0 && total.Tokens > l.limits.Tokens {
		return false
	}
	if l.limits.MoneyCents > 0 && total.MoneyCents > l.limits.MoneyCents {
		return false
	}
	if l.limits.Calls > 0 && total.Calls > l.limits.Calls {
		return false
	}
	if l.limits.Time > 0 && total.Time > l.limits.Time {
		return false
	}
	return true
}

// Reserve aparta la estimación antes de gastar. Es idempotente por id:
// repetir la misma reserva no aparta dos veces. Si no cabe, ErrReservaExceeded
// y no se aparta nada.
func (l *ReservaLedger) Reserve(id string, estimate ReservaCost) error {
	if id == "" {
		return errors.New("budget: id vacío")
	}
	if err := estimate.validate(); err != nil {
		return err
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	if e, ok := l.entries[id]; ok {
		if e.st == reserved && e.estimate == estimate {
			return nil
		}
		return fmt.Errorf("budget: id %q ya usado en otro estado", id)
	}
	if !l.fitsLocked(estimate) {
		return ErrReservaExceeded
	}
	l.entries[id] = &reservaEntry{estimate: estimate, st: reserved}
	l.reserved = l.reserved.add(estimate)
	return nil
}

// Commit liquida con el costo real. Idempotente: un segundo Commit del
// mismo id (reintento tras timeout de red, por ejemplo) no cobra dos veces.
func (l *ReservaLedger) Commit(id string, actual ReservaCost) error {
	if err := actual.validate(); err != nil {
		return err
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	e, ok := l.entries[id]
	if !ok {
		return fmt.Errorf("budget: id %q sin reserva", id)
	}
	if e.st == committed {
		return nil
	}
	if e.st == released {
		return fmt.Errorf("budget: id %q ya liberado", id)
	}
	// El real puede superar la estimación: se registra igual (ya se gastó)
	// pero el siguiente Reserve fallará cerrado si se pasó del tope.
	l.reserved = ReservaCost{l.reserved.Tokens - e.estimate.Tokens, l.reserved.MoneyCents - e.estimate.MoneyCents,
		l.reserved.Calls - e.estimate.Calls, l.reserved.Time - e.estimate.Time}
	l.spent = l.spent.add(actual)
	e.actual, e.st = actual, committed
	return nil
}

// Release libera la reserva sin cobrar (cancelación antes de gastar).
// Idempotente y segura tras timeout: si ya se liquidó, no deshace el cobro.
func (l *ReservaLedger) Release(id string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	e, ok := l.entries[id]
	if !ok || e.st != reserved {
		return
	}
	l.reserved = ReservaCost{l.reserved.Tokens - e.estimate.Tokens, l.reserved.MoneyCents - e.estimate.MoneyCents,
		l.reserved.Calls - e.estimate.Calls, l.reserved.Time - e.estimate.Time}
	e.st = released
}

// Run reserva, ejecuta y liquida. Si el contexto se cancela o vence,
// libera la reserva (no cobra) y devuelve el error del contexto; el
// llamador puede reintentar con el mismo id solo si crea uno nuevo,
// porque el id liberado queda registrado contra dobles cobros.
func (l *ReservaLedger) Run(ctx context.Context, id string, estimate ReservaCost, fn func(context.Context) (ReservaCost, error)) error {
	if err := l.Reserve(id, estimate); err != nil {
		return err
	}
	start := time.Now()
	actual, err := fn(ctx)
	if err != nil {
		l.Release(id)
		return err
	}
	if actual.Time == 0 {
		actual.Time = time.Since(start)
	}
	return l.Commit(id, actual)
}

// Snapshot devuelve gastado, reservado y restante por dimensión
// (restante -1 en dimensiones sin tope).
func (l *ReservaLedger) Snapshot() (spent, reserved, remaining ReservaCost) {
	l.mu.Lock()
	defer l.mu.Unlock()
	rem := func(limit, used int64) int64 {
		if limit == 0 {
			return -1
		}
		return limit - used
	}
	used := l.spent.add(l.reserved)
	remaining = ReservaCost{rem(l.limits.Tokens, used.Tokens), rem(l.limits.MoneyCents, used.MoneyCents),
		rem(l.limits.Calls, used.Calls), 0}
	if l.limits.Time > 0 {
		remaining.Time = l.limits.Time - used.Time
	} else {
		remaining.Time = -1
	}
	return l.spent, l.reserved, remaining
}

// Cache guarda resultados por hash de la entrada + versión de la
// herramienta. Si cambia la versión, la entrada vieja no se sirve.
type ReservaCache struct {
	mu      sync.Mutex
	entries map[string][]byte
}

func NewReservaCache() *ReservaCache { return &ReservaCache{entries: map[string][]byte{}} }

func cacheKey(input []byte, version string) string {
	h := sha256.Sum256(input)
	return version + ":" + hex.EncodeToString(h[:])
}

func (c *ReservaCache) Get(input []byte, version string) ([]byte, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	v, ok := c.entries[cacheKey(input, version)]
	if !ok {
		return nil, false
	}
	return append([]byte(nil), v...), true
}

func (c *ReservaCache) Put(input []byte, version string, value []byte) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.entries[cacheKey(input, version)] = append([]byte(nil), value...)
}

// InvalidateVersion borra todo lo de una versión (p. ej. al actualizar
// la herramienta o cambiar la fuente).
func (c *ReservaCache) InvalidateVersion(version string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	prefix := version + ":"
	for k := range c.entries {
		if len(k) >= len(prefix) && k[:len(prefix)] == prefix {
			delete(c.entries, k)
		}
	}
}
