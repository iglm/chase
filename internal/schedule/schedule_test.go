package schedule

import (
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func testStore(t *testing.T) *Store {
	t.Helper()
	dir := t.TempDir()
	loc, _ := time.LoadLocation("America/Bogota")
	return &Store{Path: filepath.Join(dir, "schedule.json"),
		LogPath: filepath.Join(dir, "schedule.log.jsonl"), Loc: loc}
}

func TestParseSpecAndNext(t *testing.T) {
	s := testStore(t)
	now := time.Date(2026, 12, 15, 6, 0, 0, 0, s.Loc)
	for words, want := range map[string]string{
		"cada 2h": "every:2h0m0s", "every 30m": "every:30m0s",
		"diario 07:00": "daily:07:00", "cron 0 7 * * 1-5": "cron:0 7 * * 1-5",
	} {
		spec, err := ParseSpec(words)
		if err != nil || spec != want {
			t.Fatalf("%q -> %q %v", words, spec, err)
		}
	}
	if _, err := ParseSpec("cada 1m"); err == nil {
		t.Fatal("intervalo <5m debió rechazarse")
	}
	next, _ := s.Next("daily:07:00", now)
	if next.Hour() != 7 || next.Day() != 15 {
		t.Fatalf("daily next=%v", next)
	}
	// 2026-12-15 is Tuesday; weekdays cron at 07:00 -> same day.
	next, _ = s.Next("cron:0 7 * * 1-5", now)
	if next.Day() != 15 || next.Hour() != 7 {
		t.Fatalf("cron next=%v", next)
	}
	// Sunday-only cron from Tuesday -> 2026-12-20.
	next, _ = s.Next("cron:30 8 * * 0", now)
	if next.Day() != 20 || next.Hour() != 8 || next.Minute() != 30 {
		t.Fatalf("cron sunday=%v", next)
	}
}

func TestAllowlistAndLifecycle(t *testing.T) {
	s := testStore(t)
	now := time.Date(2026, 12, 15, 6, 0, 0, 0, s.Loc)
	if _, err := s.Add("cada 1h", "shell", "rm -rf /", now); err == nil ||
		!strings.Contains(err.Error(), "sin shell") {
		t.Fatalf("shell debió rechazarse: %v", err)
	}
	job, err := s.Add("diario 07:00", ActionWeb, "precio café pergamino", now)
	if err != nil || !strings.HasPrefix(job.ID, "CRON-") {
		t.Fatalf("job=%+v err=%v", job, err)
	}
	due, _ := s.Due(now.Add(2 * time.Hour))
	if len(due) != 1 {
		t.Fatalf("due=%v", due)
	}
	if err := s.MarkRun(job.ID, now.Add(2*time.Hour), "web", 0, 0, "ok"); err != nil {
		t.Fatal(err)
	}
	jobs, _ := s.List()
	if len(jobs) != 1 || jobs[0].NextRun.Day() != 16 {
		t.Fatalf("tras correr, próximo debió saltar al 16: %+v", jobs)
	}
	ok, _ := s.Remove(strings.ToLower(job.ID))
	if !ok {
		t.Fatal("remove falló")
	}
}
