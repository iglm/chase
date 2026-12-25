// Package premortem provides a small, deterministic core for the
// premortem skill: validate a plan, rank its failure stories, check
// that the biggest risks carry observable signals and owners, and
// render a report. It makes no network calls and needs no model, so
// hosts such as Chase can embed it and let the model do the writing.
package premortem

import (
	"fmt"
	"sort"
	"strings"
)

// Risk is one concrete story of how the plan failed.
type Risk struct {
	Title       string `json:"title"`
	Angle       string `json:"angle"` // demand, distribution, money, execution, technique, people, competition, self-deception
	Story       string `json:"story"`
	Probability int    `json:"probability"` // 1..5
	Impact      int    `json:"impact"`      // 1..5
	Assumption  string `json:"assumption"`
	EarlySignal string `json:"early_signal"`
	Prevention  string `json:"prevention"`
	Contingency string `json:"contingency"`
	Owner       string `json:"owner"`
}

// Score is probability times impact (1..25).
func (r Risk) Score() int { return r.Probability * r.Impact }

// SilentKiller reports a low-probability, high-impact risk that a
// polite review tends to skip.
func (r Risk) SilentKiller() bool { return r.Impact >= 4 && r.Probability <= 2 }

// Plan is the minimum context a premortem needs.
type Plan struct {
	Title            string   `json:"title"`
	Audience         string   `json:"audience"`
	Success          string   `json:"success"`
	HorizonMonths    int      `json:"horizon_months"` // defaults to 6
	HiddenAssumption string   `json:"hidden_assumption"`
	CheapTest        string   `json:"cheap_test"` // a test of at most 7 days
	KillCriteria     []string `json:"kill_criteria"`
	Risks            []Risk   `json:"risks"`
}

// Validate checks the plan is concrete enough to premortem and that
// every score is in range. It returns all problems at once.
func (p Plan) Validate() error {
	var problems []string
	if strings.TrimSpace(p.Title) == "" {
		problems = append(problems, "title is required")
	}
	if strings.TrimSpace(p.Audience) == "" {
		problems = append(problems, "audience is required: who is it for?")
	}
	if strings.TrimSpace(p.Success) == "" {
		problems = append(problems, "success is required: what does success look like?")
	}
	if p.HorizonMonths < 0 {
		problems = append(problems, "horizon_months must not be negative")
	}
	if len(p.Risks) < 5 || len(p.Risks) > 7 {
		problems = append(problems, fmt.Sprintf("risks: want 5 to 7 failure stories, got %d", len(p.Risks)))
	}
	seen := map[string]bool{}
	for i, r := range p.Risks {
		if strings.TrimSpace(r.Title) == "" {
			problems = append(problems, fmt.Sprintf("risk %d: title is required", i+1))
		}
		if r.Probability < 1 || r.Probability > 5 {
			problems = append(problems, fmt.Sprintf("risk %q: probability must be 1..5", r.Title))
		}
		if r.Impact < 1 || r.Impact > 5 {
			problems = append(problems, fmt.Sprintf("risk %q: impact must be 1..5", r.Title))
		}
		if a := strings.ToLower(strings.TrimSpace(r.Angle)); a != "" {
			if seen[a] {
				problems = append(problems, fmt.Sprintf("angle %q repeats: failure stories should come from distinct angles", a))
			}
			seen[a] = true
		}
	}
	if len(problems) > 0 {
		return fmt.Errorf("invalid plan:\n- %s", strings.Join(problems, "\n- "))
	}
	return nil
}

// Horizon returns the horizon in months, defaulting to 6.
func (p Plan) Horizon() int {
	if p.HorizonMonths == 0 {
		return 6
	}
	return p.HorizonMonths
}

// Ranked returns the risks sorted by score, then impact, then title.
// The plan itself is not modified.
func (p Plan) Ranked() []Risk {
	out := append([]Risk(nil), p.Risks...)
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].Score() != out[j].Score() {
			return out[i].Score() > out[j].Score()
		}
		if out[i].Impact != out[j].Impact {
			return out[i].Impact > out[j].Impact
		}
		return out[i].Title < out[j].Title
	})
	return out
}

// Gate checks the synthesis discipline: the top risks must each name
// an early signal, a prevention, a contingency and an owner, and the
// plan must name its hidden assumption, a cheap test and measurable
// kill criteria. It returns the gaps, empty when the gate passes.
func (p Plan) Gate(top int) []string {
	if top <= 0 {
		top = 5
	}
	ranked := p.Ranked()
	if top > len(ranked) {
		top = len(ranked)
	}
	var gaps []string
	for _, r := range ranked[:top] {
		for _, f := range []struct{ name, value string }{
			{"early_signal", r.EarlySignal}, {"prevention", r.Prevention},
			{"contingency", r.Contingency}, {"owner", r.Owner},
		} {
			if strings.TrimSpace(f.value) == "" {
				gaps = append(gaps, fmt.Sprintf("risk %q: missing %s", r.Title, f.name))
			}
		}
	}
	if strings.TrimSpace(p.HiddenAssumption) == "" {
		gaps = append(gaps, "hidden_assumption is missing")
	}
	if strings.TrimSpace(p.CheapTest) == "" {
		gaps = append(gaps, "cheap_test is missing: one test of at most 7 days")
	}
	if len(p.KillCriteria) < 2 || len(p.KillCriteria) > 4 {
		gaps = append(gaps, fmt.Sprintf("kill_criteria: want 2 to 4 measurable criteria, got %d", len(p.KillCriteria)))
	}
	return gaps
}

// Verdict is the honest close: proceed, proceed with changes, or kill.
func (p Plan) Verdict() string {
	if gaps := p.Gate(5); len(gaps) > 0 {
		return "proceed with changes"
	}
	for _, r := range p.Ranked() {
		if r.Score() >= 20 {
			return "proceed with changes"
		}
	}
	return "proceed"
}

// RenderMarkdown renders the ranked report. Facts come only from the
// plan; nothing is invented here.
func (p Plan) RenderMarkdown() string {
	var b strings.Builder
	fmt.Fprintf(&b, "# Premortem: %s\n\n", p.Title)
	fmt.Fprintf(&b, "It is %d months from now and this plan has failed. We do not debate whether it fails; we explain how it died.\n\n", p.Horizon())
	fmt.Fprintf(&b, "- Audience: %s\n- Success would have been: %s\n- Verdict: **%s**\n\n", p.Audience, p.Success, p.Verdict())
	b.WriteString("## Failure stories, ranked\n\n")
	for i, r := range p.Ranked() {
		mark := ""
		if r.SilentKiller() {
			mark = " — silent killer"
		}
		fmt.Fprintf(&b, "%d. **%s** (%s) — score %d (probability %d × impact %d)%s\n", i+1, r.Title, r.Angle, r.Score(), r.Probability, r.Impact, mark)
		if r.Story != "" {
			fmt.Fprintf(&b, "   - How it died: %s\n", r.Story)
		}
		if r.Assumption != "" {
			fmt.Fprintf(&b, "   - Assumption: %s\n", r.Assumption)
		}
		if r.EarlySignal != "" {
			fmt.Fprintf(&b, "   - Early signal: %s\n", r.EarlySignal)
		}
		if r.Prevention != "" {
			fmt.Fprintf(&b, "   - Prevention now: %s\n", r.Prevention)
		}
		if r.Contingency != "" {
			fmt.Fprintf(&b, "   - If it appears: %s\n", r.Contingency)
		}
		if r.Owner != "" {
			fmt.Fprintf(&b, "   - Owner: %s\n", r.Owner)
		}
	}
	if p.HiddenAssumption != "" {
		fmt.Fprintf(&b, "\n## Hidden assumption\n\n%s\n", p.HiddenAssumption)
	}
	if p.CheapTest != "" {
		fmt.Fprintf(&b, "\n## Cheap test (at most 7 days)\n\n%s\n", p.CheapTest)
	}
	if len(p.KillCriteria) > 0 {
		b.WriteString("\n## Kill criteria\n\n")
		for _, k := range p.KillCriteria {
			fmt.Fprintf(&b, "- %s\n", k)
		}
	}
	if gaps := p.Gate(5); len(gaps) > 0 {
		b.WriteString("\n## Gate gaps to close before starting\n\n")
		for _, g := range gaps {
			fmt.Fprintf(&b, "- %s\n", g)
		}
	}
	return b.String()
}
