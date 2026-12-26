package tools

import (
	"bytes"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestResilienceGoCircuitBreakerTransitions(t *testing.T) {
	now := time.Date(2026, 12, 26, 12, 0, 0, 0, time.UTC)
	cb := NewCircuitBreaker(3, 10*time.Second)
	cb.now = func() time.Time { return now }

	if got := cb.State(); got != CircuitClosed || got.String() != "closed" {
		t.Fatalf("expected initial state closed, got %q", got)
	}
	if !cb.Allow() {
		t.Fatal("expected Allow() == true in closed state")
	}

	// Failures below threshold keep the circuit closed; success resets counter.
	cb.RecordFailure()
	cb.RecordFailure()
	if cb.State() != CircuitClosed {
		t.Fatalf("expected closed after 2 failures, got %q", cb.State())
	}
	cb.RecordSuccess()
	cb.RecordFailure()
	cb.RecordFailure()
	if cb.State() != CircuitClosed {
		t.Fatalf("expected closed after reset + 2 failures, got %q", cb.State())
	}

	// Reaching threshold opens the circuit.
	cb.RecordFailure()
	if got := cb.State(); got != CircuitOpen || got.String() != "open" {
		t.Fatalf("expected open after 3 consecutive failures, got %q", got)
	}
	if cb.Allow() {
		t.Fatal("expected Allow() == false while open")
	}

	// Before timeout elapses, stays open.
	now = now.Add(9 * time.Second)
	if cb.Allow() || cb.State() != CircuitOpen {
		t.Fatalf("expected still open before timeout, got %q", cb.State())
	}

	// At timeout, transitions to half-open and allows exactly one probe.
	now = now.Add(1 * time.Second)
	if got := cb.State(); got != CircuitHalfOpen || got.String() != "half-open" {
		t.Fatalf("expected half-open after timeout, got %q", got)
	}
	if !cb.Allow() {
		t.Fatal("expected first probe Allow() == true in half-open state")
	}
	if cb.Allow() {
		t.Fatal("expected second concurrent probe Allow() == false in half-open state")
	}

	// Probe failure re-opens the circuit and resets the open timeout.
	cb.RecordFailure()
	if cb.State() != CircuitOpen {
		t.Fatalf("expected open after half-open failure, got %q", cb.State())
	}
	if cb.Allow() {
		t.Fatal("expected Allow() == false immediately after re-opening")
	}

	// Wait again, allow probe, succeed -> closed.
	now = now.Add(10 * time.Second)
	if !cb.Allow() {
		t.Fatal("expected probe Allow() == true after second timeout")
	}
	cb.RecordSuccess()
	if cb.State() != CircuitClosed {
		t.Fatalf("expected closed after half-open success, got %q", cb.State())
	}
	if !cb.Allow() {
		t.Fatal("expected Allow() == true after returning to closed")
	}
}

func TestResilienceGoCircuitBreakerDefaults(t *testing.T) {
	cb := NewCircuitBreaker(0, -5*time.Second)
	if cb.failureThreshold != defaultCircuitFailureThreshold {
		t.Fatalf("expected default threshold %d, got %d", defaultCircuitFailureThreshold, cb.failureThreshold)
	}
	if cb.openTimeout != defaultCircuitOpenTimeout {
		t.Fatalf("expected default timeout %v, got %v", defaultCircuitOpenTimeout, cb.openTimeout)
	}
}

func TestResilienceGoCircuitBreakerConcurrency(t *testing.T) {
	var clockMu sync.Mutex
	now := time.Date(2026, 12, 26, 12, 0, 0, 0, time.UTC)

	cb := NewCircuitBreaker(5, 5*time.Second)
	cb.now = func() time.Time {
		clockMu.Lock()
		defer clockMu.Unlock()
		return now
	}

	const goroutines = 16
	const iters = 200
	var wg sync.WaitGroup
	var allowed atomic.Int64

	for g := 0; g < goroutines; g++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			for i := 0; i < iters; i++ {
				if i%50 == 0 {
					clockMu.Lock()
					now = now.Add(6 * time.Second)
					clockMu.Unlock()
				}
				if cb.Allow() {
					allowed.Add(1)
					if (id+i)%3 == 0 {
						cb.RecordFailure()
					} else {
						cb.RecordSuccess()
					}
				}
				_ = cb.State()
			}
		}(g)
	}
	wg.Wait()

	if allowed.Load() == 0 {
		t.Fatal("expected at least some calls to be allowed during concurrent run")
	}
}

func TestResilienceGoBufferPool(t *testing.T) {
	// ReleaseBuf(nil) must be a safe no-op.
	ReleaseBuf(nil)

	b := AcquireBuf()
	if b == nil || b.Len() != 0 {
		t.Fatalf("expected non-nil empty buffer, got %v", b)
	}
	b.WriteString("hello resilience")
	ReleaseBuf(b)

	// Re-acquired buffers must always be reset.
	b2 := AcquireBuf()
	if b2.Len() != 0 {
		t.Fatalf("expected reset buffer with len 0, got %d", b2.Len())
	}
	ReleaseBuf(b2)

	// Oversized buffers must not be retained in the pool.
	big := bytes.NewBuffer(make([]byte, 0, DefaultMaxRetainedBufCap+1024))
	ReleaseBuf(big)

	for i := 0; i < 64; i++ {
		got := AcquireBuf()
		if got.Cap() > DefaultMaxRetainedBufCap {
			t.Fatalf("oversized buffer retained in pool: cap=%d > max=%d", got.Cap(), DefaultMaxRetainedBufCap)
		}
		ReleaseBuf(got)
	}
}

func TestResilienceGoBufferPoolConcurrency(t *testing.T) {
	const goroutines = 16
	const iters = 200
	var wg sync.WaitGroup

	for g := 0; g < goroutines; g++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			for i := 0; i < iters; i++ {
				b := AcquireBuf()
				if b.Len() != 0 {
					t.Errorf("expected empty buffer, got len=%d", b.Len())
				}
				if (id+i)%10 == 0 {
					b.Grow(DefaultMaxRetainedBufCap + 512)
				} else {
					b.WriteString("payload")
				}
				ReleaseBuf(b)
			}
		}(g)
	}
	wg.Wait()
}
