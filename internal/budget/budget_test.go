package budget

import (
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

func today() string { return time.Now().UTC().Format(time.RFC3339) }

func TestRecordChatWorkspaceAndTodayTotalFor(t *testing.T) {
	path := filepath.Join(t.TempDir(), "ledger.jsonl")
	l := NewLedger(path)
	// Old-style entry without attribution stays valid.
	if err := l.Record(Entry{Model: "cheap", Input: 100, Output: 50, Route: "cheap"}); err != nil {
		t.Fatal(err)
	}
	if err := l.Record(Entry{Model: "cheap", Input: 10, Output: 5, Route: "cheap", Chat: "telegram:1", Workspace: "finca"}); err != nil {
		t.Fatal(err)
	}
	if err := l.Record(Entry{Model: "strong", Input: 200, Output: 0, Route: "strong", Chat: "telegram:2", Workspace: "finca"}); err != nil {
		t.Fatal(err)
	}
	// Yesterday must not count today.
	yesterday := time.Now().UTC().Add(-24 * time.Hour).Format(time.RFC3339)
	if err := l.Record(Entry{Time: yesterday, Input: 9999, Chat: "telegram:1"}); err != nil {
		t.Fatal(err)
	}
	if total, err := l.TodayTotal(); err != nil || total != 365 {
		t.Fatalf("TodayTotal mal: %d err=%v", total, err)
	}
	if total, _ := l.TodayTotalFor("telegram:1"); total != 15 {
		t.Fatalf("TodayTotalFor telegram:1 mal: %d", total)
	}
	if total, _ := l.TodayTotalFor(""); total != 150 {
		t.Fatalf("TodayTotalFor sin chat mal: %d", total)
	}
	if total, _ := l.TodayTotalFor("telegram:99"); total != 0 {
		t.Fatalf("chat inexistente debió dar 0: %d", total)
	}
	// Optional fields are omitted when empty, present when set.
	data, _ := os.ReadFile(path)
	lines := strings.Split(strings.TrimSpace(string(data)), "\n")
	if strings.Contains(lines[0], `"chat"`) || strings.Contains(lines[0], `"workspace"`) {
		t.Fatalf("campos opcionales debieron omitirse: %s", lines[0])
	}
	if !strings.Contains(lines[1], `"chat":"telegram:1"`) || !strings.Contains(lines[1], `"workspace":"finca"`) {
		t.Fatalf("chat/workspace no persistidos: %s", lines[1])
	}
	if info, _ := os.Stat(path); info.Mode().Perm() != 0o600 {
		t.Fatalf("ledger no es 0600: %v", info.Mode())
	}
}

func TestCorruptLinesSkippedAndCounted(t *testing.T) {
	path := filepath.Join(t.TempDir(), "ledger.jsonl")
	good := `{"time":"` + today() + `","model":"cheap","input_tokens":40,"output_tokens":2,"route":"cheap","chat":"telegram:1"}`
	content := strings.Join([]string{
		good,
		`{"time":"` + today() + `","input_tokens":`, // torn JSON
		`no es json`, // garbage
		`{"time":"ayer","input_tokens":500,"output_tokens":500}`,            // bad time
		`{"time":"` + today() + `","input_tokens":-1000,"output_tokens":0}`, // negative must not deflate
		``, // blank: not corrupt
		`{"time":"` + today() + `","input_tokens":8,"output_tokens":0,"chat":"otro"}`, // good
	}, "\n") + "\n"
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	l := NewLedger(path)
	if total, err := l.TodayTotal(); err != nil || total != 50 {
		t.Fatalf("total con corruptas mal: %d err=%v", total, err)
	}
	if total, _ := l.TodayTotalFor("telegram:1"); total != 42 {
		t.Fatalf("total por chat con corruptas mal: %d", total)
	}
	if valid, corrupt, err := l.Validate(); err != nil || valid != 2 || corrupt != 4 {
		t.Fatalf("Validate mal: valid=%d corrupt=%d err=%v", valid, corrupt, err)
	}
	// Record refuses to write new corrupt lines.
	if err := l.Record(Entry{Input: -1}); err == nil {
		t.Fatal("Record debió rechazar tokens negativos")
	}
	if err := l.Record(Entry{Time: "ayer", Input: 1}); err == nil {
		t.Fatal("Record debió rechazar hora inválida")
	}
}

func TestRecordConcurrentLedgersLoseNothing(t *testing.T) {
	// Separate Ledger instances on one file stand in for separate
	// processes: the file lock must serialize their appends.
	path := filepath.Join(t.TempDir(), "ledger.jsonl")
	const writers, perWriter = 8, 25
	var wg sync.WaitGroup
	errs := make(chan error, writers*perWriter)
	for w := 0; w < writers; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			l := NewLedger(path)
			for i := 0; i < perWriter; i++ {
				errs <- l.Record(Entry{Model: "cheap", Input: 1, Output: 1, Route: "cheap", Chat: "telegram:1"})
			}
		}()
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		if err != nil {
			t.Fatal(err)
		}
	}
	l := NewLedger(path)
	if valid, corrupt, err := l.Validate(); err != nil || valid != writers*perWriter || corrupt != 0 {
		t.Fatalf("líneas perdidas o entrelazadas: valid=%d corrupt=%d err=%v", valid, corrupt, err)
	}
	if total, _ := l.TodayTotalFor("telegram:1"); total != writers*perWriter*2 {
		t.Fatalf("total concurrente mal: %d", total)
	}
}
