package budget

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func bogota(t *testing.T) *time.Location {
	t.Helper()
	loc, err := time.LoadLocation("America/Bogota")
	if err != nil {
		t.Skip("sin tzdata")
	}
	return loc
}

// seed14 writes a synthetic but structurally real ledger: 14 days,
// each with 7 zero-token turns and 3 model turns (1 call each,
// 1000+200 provider tokens), ending 2026-12-15 in Bogotá.
func seed14(t *testing.T) (*Ledger, time.Time) {
	t.Helper()
	loc := bogota(t)
	l := NewLedger(filepath.Join(t.TempDir(), "ledger.jsonl"))
	l.Loc = loc
	end := time.Date(2026, 12, 15, 12, 0, 0, 0, loc)
	for d := 13; d >= 0; d-- {
		day := end.AddDate(0, 0, -d)
		for i := 0; i < 7; i++ {
			at := day.Add(time.Duration(i) * time.Hour).UTC().Format(time.RFC3339)
			if err := l.Record(Entry{Time: at, Kind: KindTurn, Route: "deterministic", Chat: "telegram:1"}); err != nil {
				t.Fatal(err)
			}
		}
		for i := 0; i < 3; i++ {
			at := day.Add(time.Duration(8+i) * time.Hour).UTC().Format(time.RFC3339)
			if err := l.Record(Entry{Time: at, Kind: KindTurn, Route: "cheap", Chat: "telegram:1"}); err != nil {
				t.Fatal(err)
			}
			if err := l.Record(Entry{Time: at, Model: "m", Input: 1000, Output: 200, Route: "cheap", Source: SourceProvider}); err != nil {
				t.Fatal(err)
			}
		}
	}
	return l, end
}

func TestReport14CompleteWindow(t *testing.T) {
	l, end := seed14(t)
	rep, err := l.Report14(end)
	if err != nil {
		t.Fatal(err)
	}
	if !rep.Complete || rep.DaysWithTurns != 14 || rep.From != "2026-12-02" || rep.To != "2026-12-15" {
		t.Fatalf("ventana mal: %+v", rep)
	}
	if rep.Turns != 140 || rep.ZeroTurns != 98 || rep.ModelTurns != 42 || rep.ModelCalls != 42 {
		t.Fatalf("turnos mal: %+v", rep)
	}
	if rep.Total() != 42*1200 || rep.ProviderIn != 42000 || rep.EstimatedIn != 0 {
		t.Fatalf("gasto mal: %+v", rep)
	}
	if rep.ZeroShare < 0.699 || rep.ZeroShare > 0.701 {
		t.Fatalf("zero share mal: %f", rep.ZeroShare)
	}
	// Observed baseline = 1200/model turn; avoided = 98*1200.
	if rep.BaselineSource != "observed" || rep.BaselinePerTurn != 1200 ||
		!rep.AvoidedKnown || rep.AvoidedEstimate != 98*1200 {
		t.Fatalf("ahorro mal: %+v", rep)
	}
	if rep.AvoidedShare < 0.699 || rep.AvoidedShare > 0.701 {
		t.Fatalf("avoided share mal: %f", rep.AvoidedShare)
	}
	if rep.CostKnown {
		t.Fatal("sin precios no debe reportar dinero")
	}
	if len(rep.Rows) != 14 || rep.Rows[13].Turns != 10 || rep.Rows[13].Total() != 3600 {
		t.Fatalf("filas mal: %+v", rep.Rows[13])
	}
}

func TestReportPartialWindowAndLegacy(t *testing.T) {
	loc := bogota(t)
	l := NewLedger(filepath.Join(t.TempDir(), "ledger.jsonl"))
	l.Loc = loc
	end := time.Date(2026, 12, 15, 12, 0, 0, 0, loc)
	// Legacy spend 10 days ago (no turn entries existed then).
	legacyAt := end.AddDate(0, 0, -10).UTC().Format(time.RFC3339)
	if err := l.Record(Entry{Time: legacyAt, Model: "cheap", Input: 500, Output: 100, Route: "cheap"}); err != nil {
		t.Fatal(err)
	}
	// Only today has turns: 2 zero, 1 model with estimated usage.
	now := end.UTC().Format(time.RFC3339)
	for _, r := range []string{"tool", "memory", "web+cheap"} {
		if err := l.Record(Entry{Time: now, Kind: KindTurn, Route: r}); err != nil {
			t.Fatal(err)
		}
	}
	if err := l.Record(Entry{Time: now, Model: "m", Input: 800, Output: 100, Route: "web+cheap", Source: SourceEstimated}); err != nil {
		t.Fatal(err)
	}
	rep, err := l.Report14(end)
	if err != nil {
		t.Fatal(err)
	}
	if rep.Complete || rep.DaysWithTurns != 1 || rep.LegacyCalls != 1 {
		t.Fatalf("parcial/legacy mal: %+v", rep)
	}
	if rep.Total() != 1500 || rep.ProviderIn != 500 || rep.EstimatedIn != 800 {
		t.Fatalf("fuentes mal: %+v", rep)
	}
	// Avg per model turn mixes legacy spend: (1500)/1. Declared as
	// observed; the legacy caveat travels in the report.
	if rep.AvgPerModelTurn != 1500 || rep.AvoidedEstimate != 2*1500 {
		t.Fatalf("promedio mal: %+v", rep)
	}
}

func TestReportSuppliedBaselineAndPrices(t *testing.T) {
	l, end := seed14(t)
	t.Setenv("CHASE_PRICE_IN_PER_MTOK", "0.30")
	t.Setenv("CHASE_PRICE_OUT_PER_MTOK", "1.20")
	rep, err := l.Report(14, end, 20000) // owner-measured other agent
	if err != nil {
		t.Fatal(err)
	}
	if rep.BaselineSource != "supplied" || rep.AvoidedEstimate != 98*20000 {
		t.Fatalf("baseline del dueño mal: %+v", rep)
	}
	// Cost: 42000 in *0.30/M + 8400 out *1.20/M = 0.0126+0.01008.
	if !rep.CostKnown || rep.CostUSD < 0.0226 || rep.CostUSD > 0.0228 {
		t.Fatalf("costo mal: %f", rep.CostUSD)
	}
	if rep.AvoidedCostUSD <= 0 {
		t.Fatal("costo evitado debió calcularse")
	}
}

func TestReportTimezoneBucketing(t *testing.T) {
	loc := bogota(t)
	l := NewLedger(filepath.Join(t.TempDir(), "ledger.jsonl"))
	l.Loc = loc
	// 2026-12-15 02:00 UTC = 2026-12-14 21:00 Bogotá: belongs to
	// the 14th in the owner's calendar, not the 15th.
	if err := l.Record(Entry{Time: "2026-12-15T02:00:00Z", Kind: KindTurn, Route: "tool"}); err != nil {
		t.Fatal(err)
	}
	end := time.Date(2026, 12, 15, 12, 0, 0, 0, loc)
	rep, err := l.Report14(end)
	if err != nil {
		t.Fatal(err)
	}
	last := rep.Rows[len(rep.Rows)-1]
	prev := rep.Rows[len(rep.Rows)-2]
	if last.Date != "2026-12-15" || last.Turns != 0 || prev.Date != "2026-12-14" || prev.Turns != 1 {
		t.Fatalf("bucket tz mal: last=%+v prev=%+v", last, prev)
	}
}

func TestTurnEntriesNeverDoubleCount(t *testing.T) {
	l := NewLedger(filepath.Join(t.TempDir(), "ledger.jsonl"))
	// A turn line carrying tokens is corrupt by construction.
	if err := l.Record(Entry{Kind: KindTurn, Route: "cheap", Input: 100}); err == nil {
		t.Fatal("turno con tokens debió rechazarse")
	}
	if err := l.Record(Entry{Kind: "inventado", Route: "cheap"}); err == nil {
		t.Fatal("kind inventado debió rechazarse")
	}
	if err := l.Record(Entry{Kind: KindTurn, Route: "deterministic"}); err != nil {
		t.Fatal(err)
	}
	if err := l.Record(Entry{Model: "m", Input: 10, Output: 5, Route: "cheap", Source: SourceProvider}); err != nil {
		t.Fatal(err)
	}
	if total, _ := l.TodayTotal(); total != 15 {
		t.Fatalf("TodayTotal con turnos mal: %d", total)
	}
	// Hand-corrupted turn line in the file: skipped and counted.
	f, _ := os.OpenFile(l.path, os.O_APPEND|os.O_WRONLY, 0o600)
	_, _ = f.WriteString(`{"time":"` + time.Now().UTC().Format(time.RFC3339) + `","kind":"turn","route":"cheap","input_tokens":9999,"output_tokens":0}` + "\n")
	_ = f.Close()
	if valid, corrupt, _ := l.Validate(); valid != 2 || corrupt != 1 {
		t.Fatalf("Validate mal: valid=%d corrupt=%d", valid, corrupt)
	}
	if total, _ := l.TodayTotal(); total != 15 {
		t.Fatalf("línea corrupta infló el total: %d", total)
	}
}

func TestReportEmptyAndNoModelTurns(t *testing.T) {
	loc := bogota(t)
	l := NewLedger(filepath.Join(t.TempDir(), "ledger.jsonl"))
	l.Loc = loc
	end := time.Date(2026, 12, 15, 12, 0, 0, 0, loc)
	rep, err := l.Report14(end)
	if err != nil {
		t.Fatal(err)
	}
	if rep.Turns != 0 || rep.AvoidedKnown || rep.Complete {
		t.Fatalf("vacío mal: %+v", rep)
	}
	// Zero-token turns only: avoidance unknown without baseline,
	// known with a supplied one.
	now := end.UTC().Format(time.RFC3339)
	for i := 0; i < 5; i++ {
		_ = l.Record(Entry{Time: now, Kind: KindTurn, Route: "tool"})
	}
	rep, _ = l.Report14(end)
	if rep.AvoidedKnown {
		t.Fatal("sin turnos modelo ni baseline, el ahorro no es estimable")
	}
	rep, _ = l.Report(14, end, 1000)
	if !rep.AvoidedKnown || rep.AvoidedEstimate != 5000 || rep.AvoidedShare != 1 {
		t.Fatalf("con baseline debió estimar: %+v", rep)
	}
}

// Delegated turns (delegate/GemBridge) spend another agent's
// tokens: counted apart, never as 0-token turns or avoidance.
func TestReportDelegatedTurnsNotZero(t *testing.T) {
	loc := bogota(t)
	l := NewLedger(filepath.Join(t.TempDir(), "ledger.jsonl"))
	l.Loc = loc
	end := time.Date(2026, 12, 15, 12, 0, 0, 0, loc)
	at := end.UTC().Format(time.RFC3339)
	for _, route := range []string{"deterministic", "delegate", "gembridge", "gembridge-fallback", "cheap"} {
		if err := l.Record(Entry{Time: at, Kind: KindTurn, Route: route}); err != nil {
			t.Fatal(err)
		}
	}
	if err := l.Record(Entry{Time: at, Model: "m", Input: 1000, Output: 200, Route: "cheap", Source: SourceProvider}); err != nil {
		t.Fatal(err)
	}
	rep, err := l.Report14(end)
	if err != nil {
		t.Fatal(err)
	}
	if rep.Turns != 5 || rep.ZeroTurns != 2 || rep.DelegatedTurns != 2 || rep.ModelTurns != 1 {
		t.Fatalf("delegados mal contados: %+v", rep)
	}
	if rep.AvoidedEstimate != 2*1200 {
		t.Fatalf("el ahorro solo debe contar turnos a 0 tokens, no delegados: %+v", rep)
	}
}
