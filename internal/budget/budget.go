// Package budget enforces hard token budgets. The agent fails closed:
// when the budget is exhausted it answers deterministically or refuses,
// it never silently burns more tokens.
package budget

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/iglm/chase/internal/statefile"
)

// EstimateTokens approximates tokens without a tokenizer dependency.
// Spanish/English prose averages ~4 chars/token; code ~3. We use 3.5
// and round up, so the estimate errs on the safe (higher) side.
func EstimateTokens(s string) int {
	n := utf8.RuneCountInString(s)
	if n == 0 {
		return 0
	}
	return (n*2 + 6) / 7 // ceil(n / 3.5)
}

// Limits caps one turn and one day.
type Limits struct {
	MaxInputPerTurn  int `json:"max_input_per_turn"`
	MaxOutputPerTurn int `json:"max_output_per_turn"`
	MaxPerDay        int `json:"max_per_day"`
}

// Default is deliberately small: a normal turn should fit in ~2.5k tokens,
// versus the tens of thousands a history-stuffing agent sends.
func Default() Limits {
	return Limits{MaxInputPerTurn: 2000, MaxOutputPerTurn: 500, MaxPerDay: 50000}
}

// Entry is one ledger line: every model call is accounted.
type Entry struct {
	Time   string `json:"time"`
	Model  string `json:"model"`
	Input  int    `json:"input_tokens"`
	Output int    `json:"output_tokens"`
	Route  string `json:"route"` // deterministic | cheap | strong
	// Chat and Workspace attribute the spend (which conversation /
	// cerebro paid) so totals can be broken down per chat. Optional:
	// old ledger lines without them stay valid and simply belong to
	// the empty chat. They are ids, never message text.
	Chat      string `json:"chat,omitempty"`
	Workspace string `json:"workspace,omitempty"`
	// Deliberately no question text: accounting must never
	// contaminate memory or logs with what the user asked.
}

// valid reports whether a decoded line can be trusted for accounting:
// parseable RFC3339 time and non-negative token counts. Anything else
// is a corrupt line (torn write, hand edit, future format) and must
// never inflate or deflate a total.
func (e Entry) valid() bool {
	if e.Input < 0 || e.Output < 0 {
		return false
	}
	_, err := time.Parse(time.RFC3339, e.Time)
	return err == nil
}

// Ledger appends usage to a JSONL file and totals the current day.
// Several Chase processes share one ledger file, so Record holds a
// cross-process file lock (statefile.WithFileLock) around the append:
// lines never interleave or get lost between telegram/whatsapp/CLI.
type Ledger struct {
	mu   sync.Mutex
	path string
	// Lock tuning, fields so tests can shrink them; zero = defaults.
	lockTimeout time.Duration
	lockStale   time.Duration
}

func NewLedger(path string) *Ledger { return &Ledger{path: path} }

// Record validates and appends one entry under the file lock.
func (l *Ledger) Record(e Entry) error {
	e.Chat = strings.TrimSpace(e.Chat)
	e.Workspace = strings.TrimSpace(e.Workspace)
	if e.Time == "" {
		e.Time = time.Now().UTC().Format(time.RFC3339)
	}
	if !e.valid() {
		return fmt.Errorf("budget: refusing invalid entry (time %q, input %d, output %d)", e.Time, e.Input, e.Output)
	}
	b, err := json.Marshal(e)
	if err != nil {
		return err
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	return statefile.WithFileLock(l.path, l.lockTimeout, l.lockStale, func() error {
		if err := os.MkdirAll(filepath.Dir(l.path), 0o700); err != nil {
			return err
		}
		f, err := os.OpenFile(l.path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600)
		if err != nil {
			return err
		}
		if _, err := f.Write(append(b, '\n')); err != nil {
			f.Close()
			return err
		}
		if err := f.Sync(); err != nil {
			f.Close()
			return err
		}
		return f.Close()
	})
}

// entries reads the ledger, returning the valid entries and how many
// non-empty lines were corrupt (bad JSON, bad time, negative counts).
// Corrupt lines are counted and skipped, never trusted and never fatal:
// one torn line must not blind the whole budget.
func (l *Ledger) entries() (valid []Entry, corrupt int, err error) {
	data, err := os.ReadFile(l.path)
	if os.IsNotExist(err) {
		return nil, 0, nil
	}
	if err != nil {
		return nil, 0, err
	}
	for _, line := range strings.Split(string(data), "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		var e Entry
		if json.Unmarshal([]byte(line), &e) != nil || !e.valid() {
			corrupt++
			continue
		}
		valid = append(valid, e)
	}
	return valid, corrupt, nil
}

// Validate audits the ledger file: how many lines are usable and how
// many are corrupt. Deterministic, 0 tokens, safe to surface in status.
func (l *Ledger) Validate() (valid, corrupt int, err error) {
	entries, corrupt, err := l.entries()
	return len(entries), corrupt, err
}

func (l *Ledger) todayTotal(match func(Entry) bool) (int, error) {
	entries, _, err := l.entries()
	if err != nil {
		return 0, err
	}
	today := time.Now().UTC().Format("2006-01-02")
	total := 0
	for _, e := range entries {
		if strings.HasPrefix(e.Time, today) && match(e) {
			total += e.Input + e.Output
		}
	}
	return total, nil
}

// TodayTotal sums input+output tokens recorded today (UTC), all chats.
func (l *Ledger) TodayTotal() (int, error) {
	return l.todayTotal(func(Entry) bool { return true })
}

// TodayTotalFor sums today's tokens for one chat only (exact id match;
// "" totals the unattributed entries, including pre-Chat ledger lines).
func (l *Ledger) TodayTotalFor(chat string) (int, error) {
	chat = strings.TrimSpace(chat)
	return l.todayTotal(func(e Entry) bool { return e.Chat == chat })
}

// Check refuses a call that would break the turn or day budget.
func (l *Ledger) Check(lim Limits, inputTokens int) error {
	if inputTokens > lim.MaxInputPerTurn {
		return fmt.Errorf("input %d tokens exceeds per-turn budget %d: shrink context first", inputTokens, lim.MaxInputPerTurn)
	}
	used, err := l.TodayTotal()
	if err != nil {
		return err
	}
	if used+inputTokens+lim.MaxOutputPerTurn > lim.MaxPerDay {
		return fmt.Errorf("daily budget exhausted: used %d of %d tokens", used, lim.MaxPerDay)
	}
	return nil
}
