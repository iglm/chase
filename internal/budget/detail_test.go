package budget

import (
	"path/filepath"
	"testing"
	"time"
)

func TestDetailByModelTodayWeekAll(t *testing.T) {
	l := NewLedger(filepath.Join(t.TempDir(), "ledger.jsonl"))
	now := time.Now().UTC()
	rec := func(e Entry) {
		t.Helper()
		if err := l.Record(e); err != nil {
			t.Fatal(err)
		}
	}
	today := now.Format(time.RFC3339)
	old := now.AddDate(0, 0, -10).Format(time.RFC3339)
	rec(Entry{Time: today, Model: "glm-5.3-flash", Input: 100, Output: 50, Route: "cheap", Source: SourceProvider})
	rec(Entry{Time: today, Model: "glm-5.3-flash", Input: 10, Output: 5, Route: "cheap", Source: SourceEstimated})
	rec(Entry{Time: today, Model: "gpt-6.3-astra", Input: 1000, Output: 200, Route: "strong", Source: SourceProvider})
	rec(Entry{Time: old, Model: "glm-5.3-flash", Input: 7, Output: 3, Route: "cheap", Source: SourceProvider})
	rec(Entry{Time: today, Route: "deterministic", Kind: KindTurn})
	rec(Entry{Time: today, Route: "cheap", Kind: KindTurn})
	rec(Entry{Time: today, Route: "delegate", Kind: KindTurn})

	d, err := l.Detail(now)
	if err != nil {
		t.Fatal(err)
	}
	if d.TodayTotalTokens() != 1365 || d.TodayCalls != 3 || d.TodayInput != 1110 || d.TodayOutput != 255 {
		t.Fatalf("today: %+v", d)
	}
	if len(d.TodayByModel) != 2 || d.TodayByModel[0].Model != "gpt-6.3-astra" || d.TodayByModel[0].Total() != 1200 {
		t.Fatalf("by model: %+v", d.TodayByModel)
	}
	if d.WeekInput+d.WeekOutput != 1365 || d.AllInput+d.AllOutput != 1375 || d.AllCalls != 4 {
		t.Fatalf("week/all: %+v", d)
	}
	if d.TodayTurns != 3 || d.TodayZeroTurns != 1 || d.TodayModelTurns != 1 || d.TodayDelegatedTurns != 1 {
		t.Fatalf("turns: %+v", d)
	}
	if d.TodayEstimatedIn+d.TodayEstimatedOut != 15 {
		t.Fatalf("estimated split: %+v", d)
	}
}
