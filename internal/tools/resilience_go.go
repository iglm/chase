package tools

import (
	"bytes"
	"sync"
	"time"
)

// CircuitState represents the current state of a CircuitBreaker.
type CircuitState string

const (
	// CircuitClosed allows all operations through normally.
	CircuitClosed CircuitState = "closed"
	// CircuitOpen rejects operations until the open timeout elapses.
	CircuitOpen CircuitState = "open"
	// CircuitHalfOpen permits a single probe operation to test recovery.
	CircuitHalfOpen CircuitState = "half-open"

	// DefaultMaxRetainedBufCap is the maximum *bytes.Buffer capacity retained in
	// the shared buffer pool by ReleaseBuf (64 KiB).
	DefaultMaxRetainedBufCap = 64 * 1024

	defaultCircuitFailureThreshold = 3
	defaultCircuitOpenTimeout      = 30 * time.Second
)

// String returns the canonical lowercase state name ("closed", "open", "half-open").
func (s CircuitState) String() string {
	return string(s)
}

// CircuitBreaker is a pure-Go, thread-safe circuit breaker with closed, open,
// and half-open states.
type CircuitBreaker struct {
	mu               sync.Mutex
	state            CircuitState
	failures         int
	failureThreshold int
	openTimeout      time.Duration
	openedAt         time.Time
	probeInFlight    bool
	now              func() time.Time
}

// NewCircuitBreaker creates a CircuitBreaker starting in the closed state.
// Non-positive failureThreshold or openTimeout values fall back to safe defaults
// (3 failures and 30s timeout).
func NewCircuitBreaker(failureThreshold int, openTimeout time.Duration) *CircuitBreaker {
	if failureThreshold <= 0 {
		failureThreshold = defaultCircuitFailureThreshold
	}
	if openTimeout <= 0 {
		openTimeout = defaultCircuitOpenTimeout
	}
	return &CircuitBreaker{
		state:            CircuitClosed,
		failureThreshold: failureThreshold,
		openTimeout:      openTimeout,
		now:              time.Now,
	}
}

func (cb *CircuitBreaker) currentTime() time.Time {
	if cb.now != nil {
		return cb.now()
	}
	return time.Now()
}

// advanceStateLocked transitions from open to half-open once openTimeout has elapsed.
func (cb *CircuitBreaker) advanceStateLocked() {
	if cb.state == CircuitOpen && cb.currentTime().Sub(cb.openedAt) >= cb.openTimeout {
		cb.state = CircuitHalfOpen
		cb.probeInFlight = false
	}
}

// Allow reports whether a request is permitted right now.
// When the breaker is half-open, only a single probe request is allowed until
// RecordSuccess or RecordFailure is called.
func (cb *CircuitBreaker) Allow() bool {
	cb.mu.Lock()
	defer cb.mu.Unlock()

	cb.advanceStateLocked()
	switch cb.state {
	case CircuitClosed:
		return true
	case CircuitHalfOpen:
		if cb.probeInFlight {
			return false
		}
		cb.probeInFlight = true
		return true
	default:
		return false
	}
}

// RecordSuccess marks a successful operation, resetting failures and closing
// the circuit.
func (cb *CircuitBreaker) RecordSuccess() {
	cb.mu.Lock()
	defer cb.mu.Unlock()

	cb.failures = 0
	cb.probeInFlight = false
	cb.state = CircuitClosed
}

// RecordFailure marks a failed operation. In the closed state it opens the
// circuit once consecutive failures reach the threshold. In the half-open state
// it immediately re-opens the circuit.
func (cb *CircuitBreaker) RecordFailure() {
	cb.mu.Lock()
	defer cb.mu.Unlock()

	switch cb.state {
	case CircuitHalfOpen:
		cb.state = CircuitOpen
		cb.openedAt = cb.currentTime()
		cb.probeInFlight = false
	case CircuitOpen:
		cb.openedAt = cb.currentTime()
		cb.probeInFlight = false
	default:
		cb.failures++
		if cb.failures >= cb.failureThreshold {
			cb.state = CircuitOpen
			cb.openedAt = cb.currentTime()
			cb.probeInFlight = false
		}
	}
}

// State returns the current state of the circuit breaker, advancing from open
// to half-open if the cooldown period has elapsed.
func (cb *CircuitBreaker) State() CircuitState {
	cb.mu.Lock()
	defer cb.mu.Unlock()

	cb.advanceStateLocked()
	return cb.state
}

var bufPool = sync.Pool{
	New: func() any {
		return new(bytes.Buffer)
	},
}

// AcquireBuf retrieves an empty *bytes.Buffer from the shared sync.Pool.
func AcquireBuf() *bytes.Buffer {
	buf := bufPool.Get().(*bytes.Buffer)
	buf.Reset()
	return buf
}

// ReleaseBuf resets and returns buf to the shared sync.Pool unless it is nil
// or its capacity exceeds DefaultMaxRetainedBufCap, in which case it is dropped
// so the GC can reclaim oversized allocations.
func ReleaseBuf(buf *bytes.Buffer) {
	if buf == nil || buf.Cap() > DefaultMaxRetainedBufCap {
		return
	}
	buf.Reset()
	bufPool.Put(buf)
}
