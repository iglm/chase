package main

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestDiffSets(t *testing.T) {
	unreach := map[string]bool{"internal/a": true, "internal/new": true}
	allow := map[string]bool{"internal/a": true, "internal/old": true}
	newOrphans, stale := diffSets(unreach, allow)
	if !reflect.DeepEqual(newOrphans, []string{"internal/new"}) {
		t.Fatalf("newOrphans=%v", newOrphans)
	}
	if !reflect.DeepEqual(stale, []string{"internal/old"}) {
		t.Fatalf("stale=%v", stale)
	}
}

func TestLoadAllowlistIgnoresCommentsAndBlanks(t *testing.T) {
	p := filepath.Join(t.TempDir(), "allow.txt")
	content := "# comment\n\ninternal/foo # inline\n  internal/bar  \n"
	if err := os.WriteFile(p, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	got, err := loadAllowlist(p)
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]bool{"internal/foo": true, "internal/bar": true}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got=%v want=%v", got, want)
	}
}
