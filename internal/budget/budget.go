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
	// Deliberately no question text: accounting must never
	// contaminate memory or logs with what the user asked.
}

// Ledger appends usage to a JSONL file and totals the current day.
type Ledger struct {
	mu   sync.Mutex
	path string
}

func NewLedger(path string) *Ledger { return &Ledger{path: path} }

func (l *Ledger) Record(e Entry) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	if e.Time == "" {
		e.Time = time.Now().UTC().Format(time.RFC3339)
	}
	if err := os.MkdirAll(filepath.Dir(l.path), 0o755); err != nil {
		return err
	}
	f, err := os.OpenFile(l.path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	defer f.Close()
	b, _ := json.Marshal(e)
	_, err = f.Write(append(b, '\n'))
	return err
}

// TodayTotal sums input+output tokens recorded today (UTC).
func (l *Ledger) TodayTotal() (int, error) {
	data, err := os.ReadFile(l.path)
	if os.IsNotExist(err) {
		return 0, nil
	}
	if err != nil {
		return 0, err
	}
	today := time.Now().UTC().Format("2006-01-02")
	total := 0
	for _, line := range strings.Split(string(data), "\n") {
		if line == "" {
			continue
		}
		var e Entry
		if json.Unmarshal([]byte(line), &e) == nil && strings.HasPrefix(e.Time, today) {
			total += e.Input + e.Output
		}
	}
	return total, nil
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
