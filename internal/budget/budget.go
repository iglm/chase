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

// Default is the open profile (M-320/M-328, Lucas: no artificial
// caps that make Chase dumb or cut answers short). The daily cap
// stays HARD and visible — it is the owner's money — but it is
// 5M/day by Lucas order 2026-12-17 (no poor-budget caps: never
// cap intelligence to save cents) and owner can set bounds by env:
// CHASE_BUDGET_INPUT, CHASE_BUDGET_OUTPUT, CHASE_BUDGET_DAY.
// Frequent work still costs 0 tokens locally.
func Default() Limits {
	l := Limits{MaxInputPerTurn: 16000, MaxOutputPerTurn: 4000, MaxPerDay: 5000000}
	if v := envPositive("CHASE_BUDGET_INPUT"); v > 0 {
		l.MaxInputPerTurn = v
	}
	if v := envPositive("CHASE_BUDGET_OUTPUT"); v > 0 {
		l.MaxOutputPerTurn = v
	}
	if v := envPositive("CHASE_BUDGET_DAY"); v > 0 {
		l.MaxPerDay = v
	}
	return l
}

func envPositive(name string) int {
	n := 0
	for _, c := range strings.TrimSpace(os.Getenv(name)) {
		if c < '0' || c > '9' {
			return 0
		}
		n = n*10 + int(c-'0')
	}
	return n
}

// Profiles are the named budget shapes Chase can run under.
func Profiles() map[string]Limits {
	day := Default().MaxPerDay
	return map[string]Limits{
		"frecuente": {MaxInputPerTurn: 4000, MaxOutputPerTurn: 1500, MaxPerDay: day},
		"abierto":   Default(),
		"profundo":  {MaxInputPerTurn: 32000, MaxOutputPerTurn: 8000, MaxPerDay: day},
	}
}

// Entry kinds. A "model" entry (the default, and every legacy line
// without the field) is one billed model call and carries the real
// token counts. A "turn" entry is one answered user turn and carries
// NO tokens (Input/Output must be 0): it exists so the denominator
// of the savings measurement — how many turns were answered at
// 0 tokens versus with a model — is measured, not guessed. Keeping
// the kinds separate means turn lines can never double-count spend.
const (
	KindModel = "model"
	KindTurn  = "turn"
	// KindReserve/KindRelease implement an atomic budget reservation
	// (C3): a reserve counts against today until released, so parallel
	// chats/processes and multi-call turns cannot all check against
	// the same stale total and overspend together. A crash between
	// reserve and release leaves the reserve counting: fail-closed,
	// never fail-open. Reserve/release lines are not model calls and
	// never enter spend reports (the real model entries do).
	KindReserve = "reserve"
	KindRelease = "release"
)

// Usage sources for model entries: where the token counts came from.
const (
	SourceProvider  = "provider"  // usage reported by the API response
	SourceEstimated = "estimated" // API reported no usage; local estimate
)

// Entry is one ledger line: every model call and every answered
// turn is accounted (see Kind).
type Entry struct {
	Time   string `json:"time"`
	Model  string `json:"model"`
	Input  int    `json:"input_tokens"`
	Output int    `json:"output_tokens"`
	Route  string `json:"route"`            // deterministic | cheap | strong | ...
	Kind   string `json:"kind,omitempty"`   // model (default) | turn
	Source string `json:"source,omitempty"` // provider | estimated (model only)
	// Chat and Workspace attribute the spend (which conversation /
	// cerebro paid) so totals can be broken down per chat. Optional:
	// old ledger lines without them stay valid and simply belong to
	// the empty chat. They are ids, never message text.
	Chat      string `json:"chat,omitempty"`
	Workspace string `json:"workspace,omitempty"`
	// CostUSD is the provider-reported money cost when the API
	// returned one (e.g. OpenRouter usage.cost); 0 = not reported.
	// Provider/Attempts attribute the call for honest breakdowns.
	CostUSD  float64 `json:"cost_usd,omitempty"`
	Provider string  `json:"provider,omitempty"`
	Attempts int     `json:"attempts,omitempty"`
	// Deliberately no question text: accounting must never
	// contaminate memory or logs with what the user asked.
}

// valid reports whether a decoded line can be trusted for accounting:
// parseable RFC3339 time and non-negative token counts. Anything else
// is a corrupt line (torn write, hand edit, future format) and must
// never inflate or deflate a total.
func (e Entry) valid() bool {
	if e.Input < 0 || e.Output < 0 || e.CostUSD < 0 || e.Attempts < 0 {
		return false
	}
	switch e.Kind {
	case "", KindModel:
		switch e.Source {
		case "", SourceProvider, SourceEstimated:
		default:
			return false
		}
	case KindTurn:
		// A turn line with tokens would double-count the model
		// entries of that same turn; refuse it as corrupt.
		if e.Input != 0 || e.Output != 0 || e.Source != "" || e.CostUSD != 0 {
			return false
		}
	case KindReserve, KindRelease:
		if e.Input <= 0 || e.Output != 0 || e.Source != "" || e.CostUSD != 0 {
			return false
		}
	default:
		return false
	}
	_, err := time.Parse(time.RFC3339, e.Time)
	return err == nil
}

// IsTurn reports whether the entry is an answered-turn marker.
func (e Entry) IsTurn() bool { return e.Kind == KindTurn }

// ModelTurnRoute reports whether a turn route involved a model call
// (cheap/strong tiers, web/pdf/longtext synthesis). Everything else
// — deterministic, tool, memory, schedule, voice echo, permission —
// was answered at 0 model tokens.
func ModelTurnRoute(route string) bool {
	switch route {
	case "cheap", "strong", "model":
		return true
	}
	return strings.HasSuffix(route, "+cheap") || strings.HasSuffix(route, "+strong")
}

// DelegatedTurnRoute reports whether a turn was handed to another
// agent (delegate inbox, GemBridge/Gemini). Delegated work is NOT
// 0-token work: the other agent spends its own tokens, which Chase
// cannot measure, so delegated turns are counted apart and never
// enter the zero-token share numerator or the avoidance estimate.
// "gembridge-fallback" is the local deterministic fallback and does
// not count as delegated.
func DelegatedTurnRoute(route string) bool {
	switch route {
	case "delegate", "gembridge":
		return true
	}
	return false
}

// Ledger appends usage to a JSONL file and totals the current day.
// Several Chase processes share one ledger file, so Record holds a
// cross-process file lock (statefile.WithFileLock) around the append:
// lines never interleave or get lost between telegram/whatsapp/CLI.
type Ledger struct {
	mu   sync.Mutex
	path string
	// Loc is the owner's timezone for day boundaries (daily budget
	// and the 14-day report). Nil = UTC, the historical behaviour.
	// Entry times stay stored in UTC either way.
	Loc *time.Location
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
	l.mu.Lock()
	defer l.mu.Unlock()
	return statefile.WithFileLock(l.path, l.lockTimeout, l.lockStale, func() error {
		return l.appendLocked(e)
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
	loc := l.location()
	today := time.Now().In(loc).Format("2006-01-02")
	total := 0
	for _, e := range entries {
		t, err := time.Parse(time.RFC3339, e.Time)
		if err == nil && t.In(loc).Format("2006-01-02") == today && match(e) {
			if e.Kind == KindRelease {
				total -= e.Input
			} else {
				total += e.Input + e.Output
			}
		}
	}
	return total, nil
}

func (l *Ledger) location() *time.Location {
	if l != nil && l.Loc != nil {
		return l.Loc
	}
	return time.UTC
}

// TodayTotal sums input+output tokens recorded today (owner
// timezone when Loc is set, else UTC), all chats. Turn entries
// carry no tokens, so they never inflate the total.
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
// Corrupt ledger lines fail CLOSED (A6): if part of the spend record
// is unreadable, today's total is unknown, not zero, so no new model
// spend is authorized until the owner looks at the ledger.
func (l *Ledger) Check(lim Limits, inputTokens int) error {
	if inputTokens > lim.MaxInputPerTurn {
		return fmt.Errorf("input %d tokens exceeds per-turn budget %d: shrink context first", inputTokens, lim.MaxInputPerTurn)
	}
	return l.CheckSpend(lim, inputTokens+lim.MaxOutputPerTurn)
}

// CheckSpend refuses a planned spend of `tokens` (already including
// output caps and every planned call) that would break the day
// budget. Multi-call work (long text map/reduce) checks its TOTAL
// here, not one call at a time.
func (l *Ledger) CheckSpend(lim Limits, tokens int) error {
	if tokens < 0 {
		return fmt.Errorf("budget: negative planned spend %d", tokens)
	}
	used, corrupt, err := l.todayNet()
	if err != nil {
		return err
	}
	if corrupt > 0 {
		return fmt.Errorf("daily budget unknown: %d corrupt ledger lines; refusing model spend until the ledger is checked", corrupt)
	}
	if used+tokens > lim.MaxPerDay {
		return fmt.Errorf("daily budget exhausted: used %d of %d tokens, planned %d more", used, lim.MaxPerDay, tokens)
	}
	return nil
}

// todayNet is today's net tokens (model + reserves - releases) and
// the corrupt-line count.
func (l *Ledger) todayNet() (int, int, error) {
	entries, corrupt, err := l.entries()
	if err != nil {
		return 0, corrupt, err
	}
	loc := l.location()
	today := time.Now().In(loc).Format("2006-01-02")
	total := 0
	for _, e := range entries {
		t, err := time.Parse(time.RFC3339, e.Time)
		if err != nil || t.In(loc).Format("2006-01-02") != today {
			continue
		}
		if e.Kind == KindRelease {
			total -= e.Input
		} else {
			total += e.Input + e.Output
		}
	}
	if total < 0 {
		total = 0
	}
	return total, corrupt, nil
}

// Reserve atomically checks and holds `tokens` of today's budget
// under the cross-process file lock (C3): the check and the hold are
// one step, so parallel processes cannot overspend together. The
// caller must Release the same amount when the work ends; the real
// model entries recorded meanwhile are the permanent spend.
func (l *Ledger) Reserve(lim Limits, tokens int, route string) error {
	if tokens <= 0 {
		return fmt.Errorf("budget: reserve must be positive, got %d", tokens)
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	return statefile.WithFileLock(l.path, l.lockTimeout, l.lockStale, func() error {
		used, corrupt, err := l.todayNet()
		if err != nil {
			return err
		}
		if corrupt > 0 {
			return fmt.Errorf("daily budget unknown: %d corrupt ledger lines; refusing model spend until the ledger is checked", corrupt)
		}
		if used+tokens > lim.MaxPerDay {
			return fmt.Errorf("daily budget exhausted: used %d of %d tokens, planned %d more", used, lim.MaxPerDay, tokens)
		}
		return l.appendLocked(Entry{Kind: KindReserve, Input: tokens, Route: route})
	})
}

// Release returns a previous Reserve. Its error is returned, never
// swallowed by the ledger itself (A6): a failed release leaves the
// reserve counting (fail-closed) and the caller must surface it.
func (l *Ledger) Release(tokens int, route string) error {
	if tokens <= 0 {
		return fmt.Errorf("budget: release must be positive, got %d", tokens)
	}
	return l.Record(Entry{Kind: KindRelease, Input: tokens, Route: route})
}

// appendLocked appends one entry; caller holds mu and the file lock.
func (l *Ledger) appendLocked(e Entry) error {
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
}
