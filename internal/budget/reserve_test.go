package budget

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestReserveReleaseAndCeiling(t *testing.T) {
	l := NewLedger(filepath.Join(t.TempDir(), "ledger.jsonl"))
	lim := Limits{MaxInputPerTurn: 16000, MaxOutputPerTurn: 4000, MaxPerDay: 10000}
	if err := l.Reserve(lim, 8000, "longtext"); err != nil {
		t.Fatal(err)
	}
	// Second parallel hold sees the first: 8000+3000 > 10000.
	if err := l.Reserve(lim, 3000, "longtext"); err == nil {
		t.Fatal("second reserve should exceed the day")
	}
	if total, _ := l.TodayTotal(); total != 8000 {
		t.Fatalf("reserve must count today, got %d", total)
	}
	if err := l.Release(8000, "longtext"); err != nil {
		t.Fatal(err)
	}
	if total, _ := l.TodayTotal(); total != 0 {
		t.Fatalf("release must free the hold, got %d", total)
	}
	// Report/detail must not count holds as spend.
	rep, err := l.Report(1, time.Now(), 0)
	if err != nil || rep.ModelCalls != 0 || rep.Total() != 0 {
		t.Fatalf("report counted holds: %+v err=%v", rep, err)
	}
}

func TestCheckFailsClosedOnCorruptLedger(t *testing.T) {
	path := filepath.Join(t.TempDir(), "ledger.jsonl")
	if err := os.WriteFile(path, []byte("no es json\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	l := NewLedger(path)
	lim := Limits{MaxInputPerTurn: 16000, MaxOutputPerTurn: 4000, MaxPerDay: 200000}
	if err := l.Check(lim, 10); err == nil {
		t.Fatal("corrupt ledger must fail closed, not assume zero spend")
	}
	if err := l.Reserve(lim, 10, "x"); err == nil {
		t.Fatal("reserve on corrupt ledger must fail closed")
	}
}

func TestReportedCostUsedInReport(t *testing.T) {
	l := NewLedger(filepath.Join(t.TempDir(), "ledger.jsonl"))
	if err := l.Record(Entry{Model: "m", Input: 1000, Output: 500, Route: "cheap", Source: SourceProvider, CostUSD: 0.0123, Provider: "openrouter", Attempts: 2}); err != nil {
		t.Fatal(err)
	}
	rep, err := l.Report(1, time.Now(), 0)
	if err != nil || !rep.CostKnown || rep.CostUSD != 0.0123 {
		t.Fatalf("reported cost not used: %+v err=%v", rep, err)
	}
	if err := l.Record(Entry{Model: "m", Input: 1, CostUSD: -1}); err == nil {
		t.Fatal("negative cost must be refused")
	}
}
