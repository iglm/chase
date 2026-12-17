package budget

import (
	"sort"
	"time"
)

// ModelUsage is the measured spend of one model in a window.
type ModelUsage struct {
	Model  string
	Calls  int
	Input  int
	Output int
}

// Total is input+output for the model.
func (m ModelUsage) Total() int { return m.Input + m.Output }

// Detail is the deterministic, 0-token usage breakdown behind
// `status`: today, the last 7 days and everything recorded, split
// by model, with turn counts split into 0-token vs model turns.
// Everything here is measured from the ledger; nothing is guessed.
type Detail struct {
	// Today (owner timezone).
	TodayInput, TodayOutput, TodayCalls                              int
	TodayProviderIn, TodayProviderOut                                int
	TodayEstimatedIn, TodayEstimatedOut                              int
	TodayTurns, TodayZeroTurns, TodayModelTurns, TodayDelegatedTurns int
	TodayByModel                                                     []ModelUsage
	// Rolling windows including today.
	WeekInput, WeekOutput, WeekCalls int // last 7 calendar days
	AllInput, AllOutput, AllCalls    int // whole ledger
	AllByModel                       []ModelUsage
	CorruptLines                     int
	LastModel                        string
	LastCallAt                       string // RFC3339 of newest model entry
}

// TodayTotalTokens is today's measured input+output.
func (d Detail) TodayTotalTokens() int { return d.TodayInput + d.TodayOutput }

// Detail aggregates the ledger at `now` (owner timezone day
// boundaries, same as TodayTotal and Report).
func (l *Ledger) Detail(now time.Time) (Detail, error) {
	entries, corrupt, err := l.entries()
	if err != nil {
		return Detail{}, err
	}
	loc := l.location()
	today := now.In(loc).Format("2006-01-02")
	weekFrom := now.In(loc).AddDate(0, 0, -6).Format("2006-01-02")
	d := Detail{CorruptLines: corrupt}
	todayModels := map[string]*ModelUsage{}
	allModels := map[string]*ModelUsage{}
	add := func(m map[string]*ModelUsage, e Entry) {
		name := e.Model
		if name == "" {
			name = "(sin modelo registrado)"
		}
		u := m[name]
		if u == nil {
			u = &ModelUsage{Model: name}
			m[name] = u
		}
		u.Calls++
		u.Input += e.Input
		u.Output += e.Output
	}
	for _, e := range entries {
		t, err := time.Parse(time.RFC3339, e.Time)
		if err != nil {
			continue // entries() already filtered; defensive
		}
		date := t.In(loc).Format("2006-01-02")
		if e.IsTurn() {
			if date == today {
				d.TodayTurns++
				switch {
				case ModelTurnRoute(e.Route):
					d.TodayModelTurns++
				case DelegatedTurnRoute(e.Route):
					d.TodayDelegatedTurns++
				default:
					d.TodayZeroTurns++
				}
			}
			continue
		}
		if e.Kind == KindReserve || e.Kind == KindRelease {
			continue // budget holds, not spend (C3)
		}
		d.AllCalls++
		d.AllInput += e.Input
		d.AllOutput += e.Output
		add(allModels, e)
		if date >= weekFrom && date <= today {
			d.WeekCalls++
			d.WeekInput += e.Input
			d.WeekOutput += e.Output
		}
		if date == today {
			d.TodayCalls++
			d.TodayInput += e.Input
			d.TodayOutput += e.Output
			if e.Source == SourceEstimated {
				d.TodayEstimatedIn += e.Input
				d.TodayEstimatedOut += e.Output
			} else {
				d.TodayProviderIn += e.Input
				d.TodayProviderOut += e.Output
			}
			add(todayModels, e)
		}
		if d.LastCallAt == "" || e.Time > d.LastCallAt {
			d.LastCallAt = e.Time
			d.LastModel = e.Model
		}
	}
	d.TodayByModel = sortedModels(todayModels)
	d.AllByModel = sortedModels(allModels)
	return d, nil
}

func sortedModels(m map[string]*ModelUsage) []ModelUsage {
	out := make([]ModelUsage, 0, len(m))
	for _, u := range m {
		out = append(out, *u)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Total() != out[j].Total() {
			return out[i].Total() > out[j].Total()
		}
		return out[i].Model < out[j].Model
	})
	return out
}
