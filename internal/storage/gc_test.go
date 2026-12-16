package storage

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestGC(t *testing.T) {
	dir := t.TempDir()
	old := time.Now().Add(-2 * time.Hour)
	tmp := filepath.Join(dir, "a.tmp.123")
	_ = os.WriteFile(tmp, []byte("x"), 0600)
	_ = os.Chtimes(tmp, old, old)
	led := filepath.Join(dir, "ledger.jsonl")
	_ = os.WriteFile(led, []byte(strings.Repeat("x", 100)), 0600)
	keep := filepath.Join(dir, "nota.md")
	_ = os.WriteFile(keep, []byte("ok"), 0600)
	outside := filepath.Join(t.TempDir(), "secreto.tmp.1")
	_ = os.WriteFile(outside, []byte("s"), 0600)
	_ = os.Chtimes(outside, old, old)
	_ = os.Symlink(outside, filepath.Join(dir, "enlace.tmp.1"))
	rep, err := RunStorageGC(dir, GCPolicy{MaxLedgerBytes: 10})
	if err != nil {
		t.Fatal(err)
	}
	if rep.RemovedTempFiles != 1 || rep.RotatedLedgers != 1 {
		t.Fatalf("%+v", rep)
	}
	if _, err := os.Stat(keep); err != nil {
		t.Fatal("borró nota")
	}
	if _, err := os.Stat(outside); err != nil {
		t.Fatal("tocó fuera del perímetro")
	}
}
