package semsearch

import (
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestFileManifestSaveLoadRoundTrip(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "nested", "manifest.json")

	orig := &FileManifest{
		Entries: map[string]FileStamp{
			"docs/b.md": {SHA256: "bbb", ModTime: 200, Size: 20},
			"docs/a.md": {SHA256: "aaa", ModTime: 100, Size: 10},
		},
	}

	if err := SaveManifest(path, orig); err != nil {
		t.Fatalf("SaveManifest: %v", err)
	}

	info, err := os.Stat(path)
	if err != nil {
		t.Fatalf("Stat(%s): %v", path, err)
	}
	if perm := info.Mode().Perm(); perm != 0o600 {
		t.Fatalf("expected mode 0600, got %04o", perm)
	}

	// Ensure no temporary files remain in the target directory.
	dirEntries, err := os.ReadDir(filepath.Dir(path))
	if err != nil {
		t.Fatalf("ReadDir: %v", err)
	}
	if len(dirEntries) != 1 || dirEntries[0].Name() != "manifest.json" {
		t.Fatalf("unexpected files in directory: %v", dirEntries)
	}

	loaded, err := LoadManifest(path)
	if err != nil {
		t.Fatalf("LoadManifest: %v", err)
	}
	if !reflect.DeepEqual(loaded, orig) {
		t.Fatalf("round-trip mismatch:\ngot:  %+v\nwant: %+v", loaded, orig)
	}

	// Overwrite with updated entries and verify atomic replacement.
	updated := &FileManifest{
		Entries: map[string]FileStamp{
			"docs/c.md": {SHA256: "ccc", ModTime: 300, Size: 30},
		},
	}
	if err := SaveManifest(path, updated); err != nil {
		t.Fatalf("SaveManifest overwrite: %v", err)
	}
	reloaded, err := LoadManifest(path)
	if err != nil {
		t.Fatalf("LoadManifest after overwrite: %v", err)
	}
	if !reflect.DeepEqual(reloaded, updated) {
		t.Fatalf("overwrite mismatch:\ngot:  %+v\nwant: %+v", reloaded, updated)
	}
}

func TestFileManifestLoadSaveErrorsAndNil(t *testing.T) {
	if _, err := LoadManifest("   "); err == nil {
		t.Fatal("expected error for empty LoadManifest path")
	}
	if err := SaveManifest("", NewFileManifest()); err == nil {
		t.Fatal("expected error for empty SaveManifest path")
	}

	dir := t.TempDir()
	missing := filepath.Join(dir, "missing.json")
	if _, err := LoadManifest(missing); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("expected os.ErrNotExist, got %v", err)
	}

	corrupt := filepath.Join(dir, "corrupt.json")
	if err := os.WriteFile(corrupt, []byte("{bad json"), 0o600); err != nil {
		t.Fatalf("WriteFile corrupt: %v", err)
	}
	if _, err := LoadManifest(corrupt); err == nil {
		t.Fatal("expected error for corrupt JSON manifest")
	}

	nilPath := filepath.Join(dir, "nil.json")
	if err := SaveManifest(nilPath, nil); err != nil {
		t.Fatalf("SaveManifest(nil): %v", err)
	}
	loaded, err := LoadManifest(nilPath)
	if err != nil {
		t.Fatalf("LoadManifest(nil.json): %v", err)
	}
	if loaded.Entries == nil || len(loaded.Entries) != 0 {
		t.Fatalf("expected empty non-nil Entries, got %#v", loaded.Entries)
	}
}

func TestFileManifestDiff(t *testing.T) {
	t.Run("mixed changes sorted", func(t *testing.T) {
		oldM := &FileManifest{
			Entries: map[string]FileStamp{
				"same.txt":         {SHA256: "s1", ModTime: 10, Size: 5},
				"changed_sha.txt":  {SHA256: "old", ModTime: 10, Size: 5},
				"changed_time.txt": {SHA256: "s2", ModTime: 10, Size: 5},
				"changed_size.txt": {SHA256: "s3", ModTime: 10, Size: 5},
				"removed_b.txt":    {SHA256: "r2", ModTime: 10, Size: 5},
				"removed_a.txt":    {SHA256: "r1", ModTime: 10, Size: 5},
			},
		}
		curM := &FileManifest{
			Entries: map[string]FileStamp{
				"same.txt":         {SHA256: "s1", ModTime: 10, Size: 5},
				"changed_sha.txt":  {SHA256: "new", ModTime: 10, Size: 5},
				"changed_time.txt": {SHA256: "s2", ModTime: 20, Size: 5},
				"changed_size.txt": {SHA256: "s3", ModTime: 10, Size: 9},
				"added_b.txt":      {SHA256: "a2", ModTime: 10, Size: 5},
				"added_a.txt":      {SHA256: "a1", ModTime: 10, Size: 5},
			},
		}

		added, changed, removed := DiffManifest(oldM, curM)
		wantAdded := []string{"added_a.txt", "added_b.txt"}
		wantChanged := []string{"changed_sha.txt", "changed_size.txt", "changed_time.txt"}
		wantRemoved := []string{"removed_a.txt", "removed_b.txt"}

		if !reflect.DeepEqual(added, wantAdded) {
			t.Fatalf("added: got %v, want %v", added, wantAdded)
		}
		if !reflect.DeepEqual(changed, wantChanged) {
			t.Fatalf("changed: got %v, want %v", changed, wantChanged)
		}
		if !reflect.DeepEqual(removed, wantRemoved) {
			t.Fatalf("removed: got %v, want %v", removed, wantRemoved)
		}
	})

	t.Run("nil old", func(t *testing.T) {
		curM := &FileManifest{Entries: map[string]FileStamp{"b": {SHA256: "1"}, "a": {SHA256: "2"}}}
		added, changed, removed := DiffManifest(nil, curM)
		if !reflect.DeepEqual(added, []string{"a", "b"}) || len(changed) != 0 || len(removed) != 0 {
			t.Fatalf("unexpected diff for nil old: added=%v changed=%v removed=%v", added, changed, removed)
		}
	})

	t.Run("nil cur", func(t *testing.T) {
		oldM := &FileManifest{Entries: map[string]FileStamp{"b": {SHA256: "1"}, "a": {SHA256: "2"}}}
		added, changed, removed := DiffManifest(oldM, nil)
		if len(added) != 0 || len(changed) != 0 || !reflect.DeepEqual(removed, []string{"a", "b"}) {
			t.Fatalf("unexpected diff for nil cur: added=%v changed=%v removed=%v", added, changed, removed)
		}
	})

	t.Run("both nil", func(t *testing.T) {
		added, changed, removed := DiffManifest(nil, nil)
		if len(added) != 0 || len(changed) != 0 || len(removed) != 0 {
			t.Fatalf("unexpected diff for both nil: added=%v changed=%v removed=%v", added, changed, removed)
		}
	})

	t.Run("identical", func(t *testing.T) {
		m := &FileManifest{Entries: map[string]FileStamp{"a": {SHA256: "x", ModTime: 1, Size: 2}}}
		added, changed, removed := DiffManifest(m, m)
		if len(added) != 0 || len(changed) != 0 || len(removed) != 0 {
			t.Fatalf("unexpected diff for identical: added=%v changed=%v removed=%v", added, changed, removed)
		}
	})
}
