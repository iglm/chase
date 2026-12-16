package memory

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"time"
)

func writeMD(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestScanIncrementalLifecycle(t *testing.T) {
	dir := t.TempDir()
	writeMD(t, filepath.Join(dir, "index.md"), "# Índice sintético\n")
	writeMD(t, filepath.Join(dir, "topics", "cafe.md"), "nota de café sintética\n")
	writeMD(t, filepath.Join(dir, "ignorado.txt"), "no es markdown\n")

	// First scan against the zero manifest: everything is new,
	// the .txt file is ignored.
	next, changed, removed, err := ScanIncremental(dir, Manifest{})
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{"index.md", "topics/cafe.md"}; !reflect.DeepEqual(changed, want) {
		t.Fatalf("first changed = %v, want %v", changed, want)
	}
	if len(removed) != 0 {
		t.Fatalf("first removed = %v, want none", removed)
	}
	for rel, stamp := range next.Files {
		if stamp.Rel != rel || stamp.SHA256 == "" || stamp.Size == 0 || stamp.ModUnixNano == 0 {
			t.Fatalf("incomplete stamp for %s: %+v", rel, stamp)
		}
	}

	// Second scan, nothing touched: fast path, no changes, and
	// stamps carried over identically.
	again, changed, removed, err := ScanIncremental(dir, next)
	if err != nil {
		t.Fatal(err)
	}
	if len(changed) != 0 || len(removed) != 0 {
		t.Fatalf("unchanged scan changed=%v removed=%v, want both empty", changed, removed)
	}
	if !reflect.DeepEqual(again.Files, next.Files) {
		t.Fatal("unchanged scan must carry stamps over identically")
	}

	// Touch (mtime moves, content identical): hash confirms no
	// real change, stamp updates, nothing reported changed.
	cafe := filepath.Join(dir, "topics", "cafe.md")
	future := time.Now().Add(time.Hour)
	if err := os.Chtimes(cafe, future, future); err != nil {
		t.Fatal(err)
	}
	touched, changed, _, err := ScanIncremental(dir, again)
	if err != nil {
		t.Fatal(err)
	}
	if len(changed) != 0 {
		t.Fatalf("bare touch reported changed=%v, want empty", changed)
	}
	if touched.Files["topics/cafe.md"].ModUnixNano == again.Files["topics/cafe.md"].ModUnixNano {
		t.Fatal("touch must update the recorded mtime")
	}
	if touched.Files["topics/cafe.md"].SHA256 != again.Files["topics/cafe.md"].SHA256 {
		t.Fatal("touch must keep the same hash")
	}

	// Real content change plus a deletion plus a new file.
	writeMD(t, cafe, "nota de café sintética, versión dos con más texto\n")
	if err := os.Remove(filepath.Join(dir, "index.md")); err != nil {
		t.Fatal(err)
	}
	writeMD(t, filepath.Join(dir, "nuevo.md"), "archivo nuevo sintético\n")
	third, changed, removed, err := ScanIncremental(dir, touched)
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{"nuevo.md", "topics/cafe.md"}; !reflect.DeepEqual(changed, want) {
		t.Fatalf("third changed = %v, want %v", changed, want)
	}
	if want := []string{"index.md"}; !reflect.DeepEqual(removed, want) {
		t.Fatalf("third removed = %v, want %v", removed, want)
	}
	if _, ok := third.Files["index.md"]; ok {
		t.Fatal("removed file must leave the manifest")
	}
}

func TestScanIncrementalFastPathDoesNotRead(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "nota.md")
	writeMD(t, path, "contenido original\n")
	next, _, _, err := ScanIncremental(dir, Manifest{})
	if err != nil {
		t.Fatal(err)
	}
	stamp := next.Files["nota.md"]

	// Rewrite with different content of the exact same size and
	// restore the exact mtime: the fast path must trust the
	// stamp and not read the file (documented trade-off), which
	// also proves no hashing happened.
	writeMD(t, path, "contenido cambiado\n") // same length
	mtime := time.Unix(0, stamp.ModUnixNano)
	if err := os.Chtimes(path, mtime, mtime); err != nil {
		t.Fatal(err)
	}
	again, changed, _, err := ScanIncremental(dir, next)
	if err != nil {
		t.Fatal(err)
	}
	if len(changed) != 0 {
		t.Fatalf("fast path reported changed=%v, want empty", changed)
	}
	if again.Files["nota.md"].SHA256 != stamp.SHA256 {
		t.Fatal("fast path must carry the recorded hash over unread")
	}
}

func TestScanIncrementalSymlinks(t *testing.T) {
	dir := t.TempDir()
	outside := t.TempDir()
	writeMD(t, filepath.Join(dir, "real.md"), "dentro sintético\n")
	writeMD(t, filepath.Join(outside, "fuera.md"), "fuera sintético\n")
	if err := os.Symlink(filepath.Join(outside, "fuera.md"), filepath.Join(dir, "escape.md")); err != nil {
		t.Skipf("symlinks unavailable: %v", err)
	}
	if err := os.Symlink(filepath.Join(dir, "real.md"), filepath.Join(dir, "alias.md")); err != nil {
		t.Skipf("symlinks unavailable: %v", err)
	}
	if err := os.Symlink(outside, filepath.Join(dir, "dirlink")); err != nil {
		t.Skipf("symlinks unavailable: %v", err)
	}

	next, changed, _, err := ScanIncremental(dir, Manifest{})
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := next.Files["escape.md"]; ok {
		t.Fatal("symlink escaping dir must be skipped")
	}
	if _, ok := next.Files["dirlink/fuera.md"]; ok {
		t.Fatal("symlinked directory must not be descended")
	}
	if _, ok := next.Files["alias.md"]; !ok {
		t.Fatal("symlink to a file inside dir must be stamped")
	}
	if want := []string{"alias.md", "real.md"}; !reflect.DeepEqual(changed, want) {
		t.Fatalf("changed = %v, want %v", changed, want)
	}
}

func TestScanIncrementalMissingDirIsError(t *testing.T) {
	if _, _, _, err := ScanIncremental(filepath.Join(t.TempDir(), "no-existe"), Manifest{}); err == nil {
		t.Fatal("missing dir must be an error")
	}
}

func TestManifestSaveLoadRoundTrip0600(t *testing.T) {
	dir := t.TempDir()
	writeMD(t, filepath.Join(dir, "nota.md"), "nota sintética\n")
	next, _, _, err := ScanIncremental(dir, Manifest{})
	if err != nil {
		t.Fatal(err)
	}

	path := filepath.Join(dir, "state", "manifest.json")
	if err := SaveManifest(path, next); err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if perm := info.Mode().Perm(); perm != 0o600 {
		t.Fatalf("manifest perm = %o, want 600", perm)
	}
	loaded, err := LoadManifest(path)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(loaded.Files, next.Files) {
		t.Fatalf("round trip files = %+v, want %+v", loaded.Files, next.Files)
	}
	// The loaded manifest is a valid prev: rescan is a no-op.
	_, changed, removed, err := ScanIncremental(dir, loaded)
	if err != nil {
		t.Fatal(err)
	}
	if len(changed) != 0 || len(removed) != 0 {
		t.Fatalf("rescan after load changed=%v removed=%v, want empty", changed, removed)
	}
}

func TestLoadManifestMissingIsEmptyAndCorruptIsError(t *testing.T) {
	dir := t.TempDir()
	m, err := LoadManifest(filepath.Join(dir, "no-existe.json"))
	if err != nil {
		t.Fatal(err)
	}
	if m.Files == nil || len(m.Files) != 0 {
		t.Fatalf("missing manifest = %+v, want empty with non-nil Files", m)
	}

	corrupt := filepath.Join(dir, "corrupt.json")
	if err := os.WriteFile(corrupt, []byte("{no es json"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadManifest(corrupt); err == nil {
		t.Fatal("corrupt manifest must be an error")
	}

	poisoned := filepath.Join(dir, "poisoned.json")
	body := `{"version":1,"files":{"../fuera.md":{"rel":"../fuera.md","size":1,"mod_unix_nano":1,"sha256":"x"}}}`
	if err := os.WriteFile(poisoned, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadManifest(poisoned); err == nil {
		t.Fatal("manifest key escaping the directory must be an error")
	}
}
