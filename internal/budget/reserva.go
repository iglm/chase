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

// satAdd suma saturando en MaxInt64: un costo gigante (o un commit
// real enorme) nunca envuelve a negativo y se salta el tope.
func satAdd(a, b int64) int64 {
	if a > 0 && b > 0 && a > (1<<63-1)-b {
		return 1<<63 - 1
	}
	return a + b
}

func (c ReservaCost) add(o ReservaCost) ReservaCost {
	return ReservaCost{satAdd(c.Tokens, o.Tokens), satAdd(c.MoneyCents, o.MoneyCents),
		satAdd(c.Calls, o.Calls), time.Duration(satAdd(int64(c.Time), int64(o.Time)))}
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
	// Por dimensión, sin sumar a ciegas: extra cabe si no supera lo
	// que queda. Un extra 0 (trabajo local, 0 tokens) siempre cabe,
	// incluso con el tope ya agotado: lo local no se bloquea.
	fits := func(limit, spent, reserved, extra int64) bool {
		if limit <= 0 || extra == 0 {
			return true
		}
		used := satAdd(spent, reserved)
		return used <= limit && extra <= limit-used
	}
	return fits(l.limits.Tokens, l.spent.Tokens, l.reserved.Tokens, extra.Tokens) &&
		fits(l.limits.MoneyCents, l.spent.MoneyCents, l.reserved.MoneyCents, extra.MoneyCents) &&
		fits(l.limits.Calls, l.spent.Calls, l.reserved.Calls, extra.Calls) &&
		fits(int64(l.limits.Time), int64(l.spent.Time), int64(l.reserved.Time), int64(extra.Time))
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
		if actual != e.actual {
			// No se cobra dos veces, pero un segundo costo distinto
			// es una discrepancia que se declara, no se traga.
			return fmt.Errorf("budget: id %q ya liquidado con otro costo; no se cobra dos veces", id)
		}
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

// Run reserva, ejecuta y liquida. Si fn devuelve error (cancelación
// incluida) libera la reserva sin cobrar; si fn tuvo éxito se liquida
// el costo real aunque el contexto se haya cancelado después, porque
// ese gasto ya ocurrió. Un panic de fn libera la reserva y se
// re-lanza: nunca queda una reserva colgada. El id liberado queda
// registrado contra dobles cobros: reintentar exige un id nuevo.
func (l *ReservaLedger) Run(ctx context.Context, id string, estimate ReservaCost, fn func(context.Context) (ReservaCost, error)) (err error) {
	if err := l.Reserve(id, estimate); err != nil {
		return err
	}
	defer func() {
		if p := recover(); p != nil {
			l.Release(id)
			panic(p)
		}
	}()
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
