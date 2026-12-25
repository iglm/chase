// Package turnlog records bounded, local-only per-turn timing and
// cost traces in memory (ring buffer) and optionally appends them to
// a 0600 JSONL file. Zero network, zero external dependencies.
package turnlog

import (
	"bufio"
	"encoding/json"
	"os"
	"path/filepath"
	"sort"
	"sync"
	"time"
)

const maxLogBytes = 1 << 20 // 1 MiB rotativo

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

// Summary aggregates recent latency/cache stats.
type Summary struct {
	Count     int   `json:"count"`
	P50Ms     int64 `json:"p50_ms"`
	P95Ms     int64 `json:"p95_ms"`
	CacheHits int   `json:"cache_hits"`
	Errors    int   `json:"errors"`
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

// NewRing creates a ring buffer keeping up to max traces (default 200)
// and reloads existing records if logPath already exists on disk.
func NewRing(max int, logPath string) *Ring {
	if max <= 0 {
		max = 200
	}
	r := &Ring{buf: make([]Trace, max), max: max, logPath: logPath}
	if logPath != "" {
		r.LoadFile(logPath)
	}
	return r
}

// LoadFile imports persisted JSONL traces into the ring without re-writing them.
func (r *Ring) LoadFile(path string) {
	f, err := os.Open(path)
	if err != nil {
		return
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 16*1024), 256*1024)
	r.mu.Lock()
	defer r.mu.Unlock()
	for sc.Scan() {
		var t Trace
		if json.Unmarshal(sc.Bytes(), &t) == nil {
			r.buf[r.next] = t
			r.next = (r.next + 1) % r.max
			if r.next == 0 {
				r.full = true
			}
		}
	}
}

// Record stores a trace in the ring buffer and, if logPath is set,
// appends it as a single JSON line with 0600 permissions (rotating at 1 MiB).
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
		if info, err := os.Stat(path); err == nil && info.Size() >= maxLogBytes {
			_ = os.Rename(path, path+".1")
		}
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

// Stats returns p50/p95 latency, cache hits, and error counts over the ring.
func (r *Ring) Stats() Summary {
	items := r.List(0)
	if len(items) == 0 {
		return Summary{}
	}
	lats := make([]int64, len(items))
	var s Summary
	s.Count = len(items)
	for i, t := range items {
		lats[i] = t.TotalMs
		if t.CacheHit {
			s.CacheHits++
		}
		if t.Error != "" {
			s.Errors++
		}
	}
	sort.Slice(lats, func(i, j int) bool { return lats[i] < lats[j] })
	s.P50Ms = lats[(len(lats)-1)*50/100]
	s.P95Ms = lats[(len(lats)-1)*95/100]
	return s
}
