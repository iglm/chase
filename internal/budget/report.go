package budget

// Real savings measurement over a rolling window (14 days by
// default). Three layers, kept strictly apart so nothing invented
// is ever presented as measured:
//
//  1. Measured spend: input/output tokens from model entries,
//     split by source — provider-reported usage versus the local
//     estimate recorded when an API reported no usage. Failed and
//     truncated attempts are included: they were billed too.
//  2. Measured denominator: answered turns from turn entries,
//     split into 0-token turns and model turns. Legacy ledgers
//     (before turn entries existed) have spend but no denominator;
//     the report says so instead of inventing a zero-token share.
//  3. Estimated avoidance: 0-token turns × a declared baseline.
//     The default baseline is the observed average tokens per
//     model turn in the same window (same user, same days), so it
//     needs no external hypothesis; an owner-supplied baseline
//     (e.g. measured on another agent) overrides it and is labeled
//     as supplied. Avoidance is always labeled an estimate, and
//     when there are no model turns to average it is unknown,
//     never zero-claimed.
//
// Money is only reported when the owner configured prices
// (CHASE_PRICE_IN_PER_MTOK / CHASE_PRICE_OUT_PER_MTOK, USD per
// million tokens). Without prices the report speaks in tokens.

import (
	"os"
	"sort"
	"strconv"
	"time"
)

// DayUsage is one calendar day (owner timezone) of the window.
type DayUsage struct {
	Date           string `json:"date"`
	Turns          int    `json:"turns"`
	ZeroTurns      int    `json:"zero_turns"`
	ModelTurns     int    `json:"model_turns"`
	DelegatedTurns int    `json:"delegated_turns"`
	ModelCalls     int    `json:"model_calls"`
	Input          int    `json:"input_tokens"`
	Output         int    `json:"output_tokens"`
	ProviderIn     int    `json:"provider_input_tokens"`
	ProviderOut    int    `json:"provider_output_tokens"`
	EstimatedIn    int    `json:"estimated_input_tokens"`
	EstimatedOut   int    `json:"estimated_output_tokens"`
	LegacyCalls    int    `json:"legacy_model_calls"` // model calls with no turn denominator that day
}

// Total is the day's measured tokens (provider + estimated).
func (d DayUsage) Total() int { return d.Input + d.Output }

// Report is the windowed savings measurement.
type Report struct {
	Days     int        `json:"days"`
	From     string     `json:"from"` // first date of window, owner tz
	To       string     `json:"to"`   // last date (today), owner tz
	Timezone string     `json:"timezone"`
	Rows     []DayUsage `json:"rows"`

	Turns          int `json:"turns"`
	ZeroTurns      int `json:"zero_turns"`
	ModelTurns     int `json:"model_turns"`
	DelegatedTurns int `json:"delegated_turns"`
	ModelCalls     int `json:"model_calls"`
	Input          int `json:"input_tokens"`
	Output         int `json:"output_tokens"`
	ProviderIn     int `json:"provider_input_tokens"`
	ProviderOut    int `json:"provider_output_tokens"`
	EstimatedIn    int `json:"estimated_input_tokens"`
	EstimatedOut   int `json:"estimated_output_tokens"`

	// Coverage: how much of the window actually has data. A report
	// over 3 days of use must never read as a 14-day measurement.
	DaysWithTurns int    `json:"days_with_turns"`
	DaysWithSpend int    `json:"days_with_spend"`
	FirstDataDate string `json:"first_data_date,omitempty"`
	Complete      bool   `json:"complete"` // turn data on every day of the window
	CorruptLines  int    `json:"corrupt_lines"`
	// LegacyCalls counts model calls in the window from before
	// turn entries existed (or on days without turn data): spend
	// is real, but no zero-token share can be derived from them.
	LegacyCalls int `json:"legacy_model_calls"`

	ZeroShare       float64 `json:"zero_share"` // 0..1, valid when Turns > 0
	AvgPerModelTurn int     `json:"avg_tokens_per_model_turn,omitempty"`
	BaselinePerTurn int     `json:"baseline_tokens_per_turn,omitempty"`
	BaselineSource  string  `json:"baseline_source,omitempty"` // observed | supplied
	AvoidedEstimate int     `json:"avoided_tokens_estimate,omitempty"`
	AvoidedKnown    bool    `json:"avoided_known"`
	AvoidedShare    float64 `json:"avoided_share,omitempty"` // avoided / (actual + avoided)

	PriceInPerMTok  float64 `json:"price_in_per_mtok,omitempty"`
	PriceOutPerMTok float64 `json:"price_out_per_mtok,omitempty"`
	CostKnown       bool    `json:"cost_known"`
	CostUSD         float64 `json:"cost_usd,omitempty"`
	AvoidedCostUSD  float64 `json:"avoided_cost_usd_estimate,omitempty"`

	Routes map[string]int `json:"routes,omitempty"` // turns per route
}

// Total is the window's measured tokens.
func (r Report) Total() int { return r.Input + r.Output }

// PricesFromEnv reads the optional owner prices. Both must be
// present and positive for money to be reported.
func PricesFromEnv() (in, out float64, ok bool) {
	in, err1 := strconv.ParseFloat(os.Getenv("CHASE_PRICE_IN_PER_MTOK"), 64)
	out, err2 := strconv.ParseFloat(os.Getenv("CHASE_PRICE_OUT_PER_MTOK"), 64)
	if err1 != nil || err2 != nil || in <= 0 || out <= 0 {
		return 0, 0, false
	}
	return in, out, true
}

// BaselineFromEnv reads the optional owner-supplied baseline
// (tokens a comparable agent spends per turn, measured by the
// owner). Zero/unset = use the observed average.
func BaselineFromEnv() int {
	n, err := strconv.Atoi(os.Getenv("CHASE_BASELINE_TOKENS_PER_TURN"))
	if err != nil || n <= 0 {
		return 0
	}
	return n
}

// Report14 is the standard 14-day measurement ending today.
func (l *Ledger) Report14(now time.Time) (Report, error) {
	return l.Report(14, now, BaselineFromEnv())
}

// Report builds the measurement for the last `days` calendar days
// ending on now's date in the ledger timezone. baselinePerTurn > 0
// is an owner-supplied counterfactual; 0 uses the observed average
// tokens per model turn in the window.
func (l *Ledger) Report(days int, now time.Time, baselinePerTurn int) (Report, error) {
	if days <= 0 {
		days = 14
	}
	if days > 366 {
		days = 366
	}
	loc := l.location()
	today := time.Date(now.In(loc).Year(), now.In(loc).Month(), now.In(loc).Day(), 0, 0, 0, 0, loc)
	from := today.AddDate(0, 0, -(days - 1))

	entries, corrupt, err := l.entries()
	if err != nil {
		return Report{}, err
	}
	rep := Report{
		Days: days, From: from.Format("2006-01-02"), To: today.Format("2006-01-02"),
		Timezone: loc.String(), CorruptLines: corrupt, Routes: map[string]int{},
	}
	reportedCost := 0.0
	uncostedIn, uncostedOut := 0, 0
	byDate := map[string]*DayUsage{}
	for i := 0; i < days; i++ {
		d := from.AddDate(0, 0, i).Format("2006-01-02")
		row := DayUsage{Date: d}
		rep.Rows = append(rep.Rows, row)
	}
	for i := range rep.Rows {
		byDate[rep.Rows[i].Date] = &rep.Rows[i]
	}
	for _, e := range entries {
		t, err := time.Parse(time.RFC3339, e.Time)
		if err != nil {
			continue // entries() already filtered; defensive
		}
		date := t.In(loc).Format("2006-01-02")
		row, inWindow := byDate[date]
		if !inWindow {
			continue
		}
		if rep.FirstDataDate == "" || date < rep.FirstDataDate {
			rep.FirstDataDate = date
		}
		if e.IsTurn() {
			row.Turns++
			rep.Turns++
			rep.Routes[e.Route]++
			if ModelTurnRoute(e.Route) {
				row.ModelTurns++
				rep.ModelTurns++
			} else if DelegatedTurnRoute(e.Route) {
				// Delegated to another agent: its spend is real
				// but unmeasured here; never a 0-token turn.
				row.DelegatedTurns++
				rep.DelegatedTurns++
			} else {
				row.ZeroTurns++
				rep.ZeroTurns++
			}
			continue
		}
		if e.Kind == KindReserve || e.Kind == KindRelease {
			continue // budget holds, not spend (C3)
		}
		if e.CostUSD > 0 {
			reportedCost += e.CostUSD
		} else {
			uncostedIn += e.Input
			uncostedOut += e.Output
		}
		row.ModelCalls++
		row.Input += e.Input
		row.Output += e.Output
		rep.ModelCalls++
		rep.Input += e.Input
		rep.Output += e.Output
		if e.Source == SourceEstimated {
			row.EstimatedIn += e.Input
			row.EstimatedOut += e.Output
			rep.EstimatedIn += e.Input
			rep.EstimatedOut += e.Output
		} else {
			// Legacy lines have no source: they were recorded from
			// provider usage by construction, so count them there.
			row.ProviderIn += e.Input
			row.ProviderOut += e.Output
			rep.ProviderIn += e.Input
			rep.ProviderOut += e.Output
		}
	}
	for i := range rep.Rows {
		row := &rep.Rows[i]
		if row.Turns > 0 {
			rep.DaysWithTurns++
		}
		if row.ModelCalls > 0 {
			rep.DaysWithSpend++
		}
		if row.Turns == 0 && row.ModelCalls > 0 {
			row.LegacyCalls = row.ModelCalls
			rep.LegacyCalls += row.ModelCalls
		}
	}
	rep.Complete = rep.DaysWithTurns == days
	if rep.Turns > 0 {
		rep.ZeroShare = float64(rep.ZeroTurns) / float64(rep.Turns)
	}
	// Baseline / avoidance estimate.
	if rep.ModelTurns > 0 && rep.Total() > 0 {
		rep.AvgPerModelTurn = rep.Total() / rep.ModelTurns
	}
	switch {
	case baselinePerTurn > 0:
		rep.BaselinePerTurn = baselinePerTurn
		rep.BaselineSource = "supplied"
	case rep.AvgPerModelTurn > 0:
		rep.BaselinePerTurn = rep.AvgPerModelTurn
		rep.BaselineSource = "observed"
	}
	if rep.BaselinePerTurn > 0 && rep.ZeroTurns > 0 {
		rep.AvoidedEstimate = rep.ZeroTurns * rep.BaselinePerTurn
		rep.AvoidedKnown = true
		if denom := rep.Total() + rep.AvoidedEstimate; denom > 0 {
			rep.AvoidedShare = float64(rep.AvoidedEstimate) / float64(denom)
		}
	} else if rep.ZeroTurns == 0 && rep.Turns > 0 {
		// No zero-token turns: avoidance is genuinely zero, known.
		rep.AvoidedKnown = true
	}
	if in, out, ok := PricesFromEnv(); ok {
		rep.PriceInPerMTok, rep.PriceOutPerMTok, rep.CostKnown = in, out, true
		// Provider-reported cost (A5) is money actually billed: use
		// it as-is and price only the entries that reported none.
		rep.CostUSD = reportedCost + float64(uncostedIn)/1e6*in + float64(uncostedOut)/1e6*out
		if rep.AvoidedKnown && rep.BaselinePerTurn > 0 {
			// Avoided turns would have split input/output roughly
			// like the observed model turns; without observed turns
			// fall back to pricing the whole baseline as input
			// (cheaper, so the estimate stays conservative).
			avoidedIn, avoidedOut := rep.AvoidedEstimate, 0
			if rep.Total() > 0 {
				avoidedIn = rep.AvoidedEstimate * rep.Input / rep.Total()
				avoidedOut = rep.AvoidedEstimate - avoidedIn
			}
			rep.AvoidedCostUSD = float64(avoidedIn)/1e6*in + float64(avoidedOut)/1e6*out
		}
	}
	if reportedCost > 0 && !rep.CostKnown {
		rep.CostKnown = true
		rep.CostUSD = reportedCost
	}
	if len(rep.Routes) == 0 {
		rep.Routes = nil
	}
	return rep, nil
}

// SortedRoutes returns route names by turn count, descending.
func (r Report) SortedRoutes() []string {
	names := make([]string, 0, len(r.Routes))
	for n := range r.Routes {
		names = append(names, n)
	}
	sort.Slice(names, func(i, j int) bool {
		if r.Routes[names[i]] != r.Routes[names[j]] {
			return r.Routes[names[i]] > r.Routes[names[j]]
		}
		return names[i] < names[j]
	})
	return names
}
