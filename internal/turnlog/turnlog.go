// Package turnlog records bounded, local-only per-turn timing and
// cost traces in memory (ring buffer) and optionally appends them to
// a 0600 JSONL file. Zero network, zero external dependencies.
package turnlog

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sync"
	"time"
)

// Span records the duration of a single named pipeline stage.
type Span struct {
	Stage string `json:"stage"`
	Ms    int64  `json:"ms"`
}

// Trace captures one completed agent turn.
type Trace struct {
	Timestamp time.Time `json:"timestamp"`
	ChatID    string    `json:"chat_id,omitempty"`
	Route     string    `json:"route"`
	TotalMs   int64     `json:"total_ms"`
	TokensIn  int       `json:"tokens_in"`
	TokensOut int       `json:"tokens_out"`
	CacheHit  bool      `json:"cache_hit,omitempty"`
	Error     string    `json:"error,omitempty"`
	Spans     []Span    `json:"spans,omitempty"`
}

// Ring stores the most recent N traces in memory safely across goroutines.
type Ring struct {
	mu      sync.Mutex
	buf     []Trace
	max     int
	next    int
	full    bool
	logPath string
}

// NewRing creates a ring buffer keeping up to max traces (default 200).
func NewRing(max int, logPath string) *Ring {
	if max <= 0 {
		max = 200
	}
	return &Ring{buf: make([]Trace, max), max: max, logPath: logPath}
}

// Record stores a trace in the ring buffer and, if logPath is set,
// appends it as a single JSON line with 0600 permissions.
func (r *Ring) Record(t Trace) {
	if r == nil {
		return
	}
	if t.Timestamp.IsZero() {
		t.Timestamp = time.Now().UTC()
	}
	r.mu.Lock()
	r.buf[r.next] = t
	r.next = (r.next + 1) % r.max
	if r.next == 0 {
		r.full = true
	}
	path := r.logPath
	r.mu.Unlock()

	if path != "" {
		_ = os.MkdirAll(filepath.Dir(path), 0o700)
		if b, err := json.Marshal(t); err == nil {
			if f, ferr := os.OpenFile(path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600); ferr == nil {
				_, _ = f.Write(append(b, '\n'))
				_ = f.Close()
			}
		}
	}
}

// List returns traces newest-first, capped at limit (0 = all).
func (r *Ring) List(limit int) []Trace {
	if r == nil {
		return nil
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	count := r.next
	if r.full {
		count = r.max
	}
	if limit > 0 && limit < count {
		count = limit
	}
	out := make([]Trace, 0, count)
	for i := 0; i < count; i++ {
		idx := (r.next - 1 - i + r.max) % r.max
		out = append(out, r.buf[idx])
	}
	return out
}
