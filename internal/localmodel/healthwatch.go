package localmodel

import (
	"context"
	"sync/atomic"
	"time"
)

// HealthSnapshot holds the latest non-blocking probe result of local engines.
type HealthSnapshot struct {
	CheckedAt time.Time
	Engines   []Engine
	Healthy   bool
	Failures  int
}

// HealthWatch runs ONE background goroutine with exponential backoff
// that keeps the latest local-engine probe snapshot in an atomic.Pointer
// so turn handlers read health in 0 ms without blocking on HTTP probes.
type HealthWatch struct {
	snap atomic.Pointer[HealthSnapshot]
}

// NewHealthWatch constructs a watcher and starts it under ctx.
func NewHealthWatch(ctx context.Context, baseInterval, maxInterval time.Duration) *HealthWatch {
	if baseInterval <= 0 {
		baseInterval = 15 * time.Second
	}
	if maxInterval < baseInterval {
		maxInterval = 2 * time.Minute
	}
	w := &HealthWatch{}
	go w.loop(ctx, baseInterval, maxInterval)
	return w
}

// Latest returns the most recent snapshot (or nil before the first probe).
func (w *HealthWatch) Latest() *HealthSnapshot {
	if w == nil {
		return nil
	}
	return w.snap.Load()
}

func (w *HealthWatch) loop(ctx context.Context, base, maxBackoff time.Duration) {
	defer func() { _ = recover() }()
	delay := base
	failures := 0
	for {
		pCtx, cancel := context.WithTimeout(ctx, 2*time.Second)
		engines := Probe(pCtx, nil)
		cancel()
		ok := len(engines) > 0
		if ok {
			failures = 0
			delay = base
		} else {
			failures++
			delay *= 2
			if delay > maxBackoff {
				delay = maxBackoff
			}
		}
		w.snap.Store(&HealthSnapshot{
			CheckedAt: time.Now().UTC(),
			Engines:   engines,
			Healthy:   ok,
			Failures:  failures,
		})
		t := time.NewTimer(delay)
		select {
		case <-ctx.Done():
			t.Stop()
			return
		case <-t.C:
		}
	}
}
