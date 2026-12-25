package patchedit

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestPrepareApplyRollback(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "app.go")
	if err := os.WriteFile(p, []byte("package main\nvar v = 1\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	// Reject path escape.
	if _, err := Prepare(dir, []Edit{{Path: "../evil", Old: "a", New: "b"}}); err == nil {
		t.Fatal("should reject traversal")
	}
	// Preview -> Apply -> Verify -> Rollback.
	plan, err := Prepare(dir, []Edit{{Path: "app.go", Old: "var v = 1", New: "var v = 2"}})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(plan.Preview, "-var v = 1") || !strings.Contains(plan.Preview, "+var v = 2") {
		t.Fatalf("bad preview: %s", plan.Preview)
	}
	snap, err := plan.Apply()
	if err != nil {
		t.Fatal(err)
	}
	got, _ := os.ReadFile(p)
	if !strings.Contains(string(got), "var v = 2") {
		t.Fatalf("apply failed: %q", got)
	}
	if err := snap.Rollback(); err != nil {
		t.Fatal(err)
	}
	restored, _ := os.ReadFile(p)
	if !strings.Contains(string(restored), "var v = 1") {
		t.Fatalf("rollback failed: %q", restored)
	}
}

func TestRollbackFromFile(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "a.txt")
	if err := os.WriteFile(p, []byte("antes"), 0o600); err != nil {
		t.Fatal(err)
	}
	plan, err := Prepare(dir, []Edit{{Path: "a.txt", Old: "antes", New: "despues"}})
	if err != nil {
		t.Fatal(err)
	}
	snap, err := plan.Apply()
	if err != nil {
		t.Fatal(err)
	}
	snapPath := filepath.Join(dir, "snap.json")
	b, _ := json.Marshal(snap)
	if err := os.WriteFile(snapPath, b, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := RollbackFromFile(snapPath); err != nil {
		t.Fatal(err)
	}
	got, _ := os.ReadFile(p)
	if string(got) != "antes" {
		t.Fatalf("got %q want antes", got)
	}
}
