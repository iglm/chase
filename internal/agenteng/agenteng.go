// Package agenteng is Chase's agent-engineering layer, harvested
// from Anthropic's published method and reimplemented in native Go:
// route between a fixed local flow at zero tokens and a free agent
// only when reasoning is needed; treat context as a finite budget
// and keep the smallest high-signal set; load tools and skills
// progressively from a short index; design few, clear,
// token-efficient tools; filter data in code before the model;
// keep structured memory outside the context with notes and
// compaction; run long work with checkpoints and resume; evaluate
// with real cases and typos measuring accuracy, tokens, time and
// memory; contain with permissions and limits, without moral
// sermons; and use multi-agent only where work truly partitions,
// with an owner who synthesizes and verifies. No expensive swarm
// by default, no dependence on someone else's cloud.
package agenteng

import (
	"encoding/json"
	"fmt"
	"os"
	"runtime"
	"sort"
	"strings"
	"time"
	"unicode/utf8"
)

// EstimateTokens is the honest rough ruler: ~4 chars per token for
// Spanish/English prose. Declared as estimate wherever reported.
func EstimateTokens(s string) int {
	n := utf8.RuneCountInString(s)
	if n == 0 {
		return 0
	}
	return (n + 3) / 4
}

// ContextItem is one candidate piece of context with a signal
// score assigned by code, not by the model.
type ContextItem struct {
	ID     string
	Text   string
	Signal float64 // 0..1 relevance assigned deterministically
	Pinned bool    // always kept (owner instruction, safety boundary)
}

// ContextPlan is the smallest high-signal set that fits the budget.
type ContextPlan struct {
	Kept       []ContextItem
	Dropped    []string // ids, reported honestly
	TokensUsed int
	Budget     int
}

// PlanContext packs pinned items first, then highest signal per
// token, until the finite budget is full. Everything dropped is
// named: silent truncation is how agents lie to themselves.
func PlanContext(items []ContextItem, budget int) ContextPlan {
	plan := ContextPlan{Budget: budget}
	var rest []ContextItem
	for _, it := range items {
		if it.Pinned {
			plan.Kept = append(plan.Kept, it)
			plan.TokensUsed += EstimateTokens(it.Text)
		} else {
			rest = append(rest, it)
		}
	}
	sort.Slice(rest, func(i, j int) bool {
		di := rest[i].Signal / float64(max(1, EstimateTokens(rest[i].Text)))
		dj := rest[j].Signal / float64(max(1, EstimateTokens(rest[j].Text)))
		return di > dj
	})
	for _, it := range rest {
		t := EstimateTokens(it.Text)
		if plan.TokensUsed+t <= budget {
			plan.Kept = append(plan.Kept, it)
			plan.TokensUsed += t
		} else {
			plan.Dropped = append(plan.Dropped, it.ID)
		}
	}
	return plan
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}

// FilterBeforeModel keeps only rows matching the query terms, in
// code, so the model never pays tokens to read noise. Returns the
// kept rows and how many were filtered out.
func FilterBeforeModel(rows []string, terms []string, limit int) ([]string, int) {
	var low []string
	for _, t := range terms {
		low = append(low, strings.ToLower(t))
	}
	type scored struct {
		row   string
		score int
	}
	var hits []scored
	for _, r := range rows {
		lr := strings.ToLower(r)
		s := 0
		for _, t := range low {
			if t != "" && strings.Contains(lr, t) {
				s++
			}
		}
		if s > 0 {
			hits = append(hits, scored{r, s})
		}
	}
	sort.SliceStable(hits, func(i, j int) bool { return hits[i].score > hits[j].score })
	if limit > 0 && len(hits) > limit {
		hits = hits[:limit]
	}
	out := make([]string, len(hits))
	for i, h := range hits {
		out[i] = h.row
	}
	return out, len(rows) - len(out)
}

// ToolCard is the progressive-disclosure index entry: short enough
// to ride in context, opened on demand for the full contract.
type ToolCard struct {
	Name    string
	Summary string // one line
	Full    string // opened only when chosen
}

// ToolIndex renders the short index; Open returns one full card.
// Context pays for summaries, not for every manual.
func ToolIndex(cards []ToolCard) string {
	var b strings.Builder
	for _, c := range cards {
		fmt.Fprintf(&b, "- %s: %s\n", c.Name, c.Summary)
	}
	return b.String()
}

func OpenTool(cards []ToolCard, name string) (string, bool) {
	for _, c := range cards {
		if c.Name == name {
			return c.Full, true
		}
	}
	return "", false
}

// LintTools checks the few-and-clear rule: too many tools, vague
// summaries, or bloated full contracts are named as problems.
func LintTools(cards []ToolCard) []string {
	var problems []string
	if len(cards) > 20 {
		problems = append(problems, fmt.Sprintf("%d herramientas: demasiadas para elegir bien; agrupa o carga por índice", len(cards)))
	}
	for _, c := range cards {
		if len([]rune(c.Summary)) < 12 {
			problems = append(problems, c.Name+": resumen demasiado vago")
		}
		if EstimateTokens(c.Full) > 400 {
			problems = append(problems, fmt.Sprintf("%s: contrato de ~%d tokens, caro de cargar", c.Name, EstimateTokens(c.Full)))
		}
	}
	return problems
}

// Note is structured memory outside the context window.
type Note struct {
	Key     string    `json:"key"`
	Value   string    `json:"value"`
	Updated time.Time `json:"updated"`
}

// Memory is a small JSON notebook: facts live on disk, only the
// needed notes enter context, compaction keeps one line per key.
type Memory struct {
	Path  string
	Notes map[string]Note `json:"notes"`
}

func LoadMemory(path string) (*Memory, error) {
	m := &Memory{Path: path, Notes: map[string]Note{}}
	b, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return m, nil
	}
	if err != nil {
		return nil, err
	}
	return m, json.Unmarshal(b, m)
}

func (m *Memory) Set(key, value string) error {
	m.Notes[key] = Note{Key: key, Value: value, Updated: time.Now()}
	b, err := json.MarshalIndent(m, "", " ")
	if err != nil {
		return err
	}
	return os.WriteFile(m.Path, b, 0600)
}

// Compact renders one line per note, newest first, capped: the
// summary that re-enters context instead of the whole history.
func (m *Memory) Compact(limit int) string {
	var notes []Note
	for _, n := range m.Notes {
		notes = append(notes, n)
	}
	sort.Slice(notes, func(i, j int) bool { return notes[i].Updated.After(notes[j].Updated) })
	if limit > 0 && len(notes) > limit {
		notes = notes[:limit]
	}
	var lines []string
	for _, n := range notes {
		lines = append(lines, "- "+n.Key+": "+n.Value)
	}
	return strings.Join(lines, "\n")
}

// Checkpoint is the long-work harness state: done steps, next
// step, and the evidence each step left. Resume reads it back.
type Checkpoint struct {
	Goal    string            `json:"goal"`
	Done    []string          `json:"done"`
	Next    string            `json:"next"`
	Proof   map[string]string `json:"proof"`
	Updated time.Time         `json:"updated"`
}

func SaveCheckpoint(path string, cp Checkpoint) error {
	cp.Updated = time.Now()
	b, err := json.MarshalIndent(cp, "", " ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, b, 0600)
}

func LoadCheckpoint(path string) (Checkpoint, error) {
	var cp Checkpoint
	b, err := os.ReadFile(path)
	if err != nil {
		return cp, err
	}
	return cp, json.Unmarshal(b, &cp)
}

// Containment is permission by limits, stated plainly: what may
// run, how much it may spend, and where it may write.
type Containment struct {
	AllowedTools []string
	TokenBudget  int
	WriteDirs    []string
}

func (c Containment) Allows(tool string, tokensSpent int, writePath string) (bool, string) {
	ok := false
	for _, t := range c.AllowedTools {
		if t == tool {
			ok = true
		}
	}
	if !ok {
		return false, "herramienta fuera de la lista permitida"
	}
	if c.TokenBudget > 0 && tokensSpent > c.TokenBudget {
		return false, "presupuesto de tokens agotado"
	}
	if writePath != "" {
		inside := false
		for _, d := range c.WriteDirs {
			if strings.HasPrefix(writePath, d) {
				inside = true
			}
		}
		if !inside {
			return false, "escritura fuera de las carpetas permitidas"
		}
	}
	return true, ""
}

// Partition decides whether multi-agent is honest here: only when
// the work splits into independent pieces. The owner synthesizes
// and a different verifier checks; producer never approves itself.
type Partition struct {
	Pieces    []string
	Owner     string
	Verifier  string
	WorthIt   bool
	Rationale string
}

func PlanPartition(pieces []string, owner, verifier string) Partition {
	p := Partition{Pieces: pieces, Owner: owner, Verifier: verifier}
	switch {
	case len(pieces) < 2:
		p.Rationale = "una sola pieza: un agente, sin enjambre caro"
	case owner == verifier:
		p.Rationale = "quien produce no se aprueba: falta verificador distinto"
	default:
		p.WorthIt = true
		p.Rationale = "trabajo partido de verdad, con responsable que sintetiza y verificador distinto"
	}
	return p
}

// EvalCase is one real phrase with its expected route, typos and
// all. EvalReport measures accuracy, tokens, time and memory.
type EvalCase struct {
	Phrase string
	Expect string
}

type EvalReport struct {
	Total      int
	Correct    int
	Accuracy   float64
	WebFired   int // routes that would have cost a web search
	TokensEst  int // context tokens the phrases themselves cost
	DurationMS int64
	MemKB      uint64
	Misses     []string
}

// Evaluate runs a classifier over real cases and measures it.
// classify returns a route name; webRoute names the expensive one.
func Evaluate(cases []EvalCase, classify func(string) string, webRoute string) EvalReport {
	var before runtime.MemStats
	runtime.ReadMemStats(&before)
	start := time.Now()
	rep := EvalReport{Total: len(cases)}
	for _, c := range cases {
		got := classify(c.Phrase)
		rep.TokensEst += EstimateTokens(c.Phrase)
		if got == webRoute {
			rep.WebFired++
		}
		if got == c.Expect {
			rep.Correct++
		} else {
			rep.Misses = append(rep.Misses, fmt.Sprintf("%q: esperaba %s, salió %s", c.Phrase, c.Expect, got))
		}
	}
	rep.DurationMS = time.Since(start).Milliseconds()
	var after runtime.MemStats
	runtime.ReadMemStats(&after)
	if after.Alloc > before.Alloc {
		rep.MemKB = (after.Alloc - before.Alloc) / 1024
	}
	if rep.Total > 0 {
		rep.Accuracy = float64(rep.Correct) / float64(rep.Total)
	}
	return rep
}
