package statefile

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestWriteAtomicContentPermsAndNoLeftovers(t *testing.T) {
	path := filepath.Join(t.TempDir(), "sub", "state.json")
	if err := WriteAtomic(path, []byte(`{"a":1}`)); err != nil {
		t.Fatal(err)
	}
	if err := WriteAtomic(path, []byte(`{"a":2,"b":"ñ"}`)); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(path)
	if err != nil || string(data) != `{"a":2,"b":"ñ"}` {
		t.Fatalf("contenido mal: %q err=%v", data, err)
	}
	info, err := os.Stat(path)
	if err != nil || info.Mode().Perm() != 0o600 {
		t.Fatalf("permisos mal: %v err=%v", info.Mode(), err)
	}
	entries, _ := os.ReadDir(filepath.Dir(path))
	if len(entries) != 1 || entries[0].Name() != "state.json" {
		t.Fatalf("quedan temporales: %v", entries)
	}
}

func TestWithFileLockExcludesAndTimesOut(t *testing.T) {
	path := filepath.Join(t.TempDir(), "state.json")
	held := make(chan struct{})
	release := make(chan struct{})
	done := make(chan error, 1)
	go func() {
		done <- WithFileLock(path, time.Second, time.Minute, func() error {
			close(held)
			<-release
			return nil
		})
	}()
	<-held
	// A second holder (another process in real life) must time out,
	// not enter the critical section.
	entered := false
	err := WithFileLock(path, 120*time.Millisecond, time.Minute, func() error {
		entered = true
		return nil
	})
	if !errors.Is(err, ErrLockTimeout) || entered {
		t.Fatalf("debió dar timeout sin entrar: err=%v entered=%v", err, entered)
	}
	close(release)
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	// After release the lock is free and the lockfile is gone.
	if _, err := os.Stat(LockPath(path)); !os.IsNotExist(err) {
		t.Fatalf("lockfile no liberado: %v", err)
	}
	if err := WithFileLock(path, time.Second, time.Minute, func() error { return nil }); err != nil {
		t.Fatal(err)
	}
}

func TestWithFileLockStealsStaleButNotFresh(t *testing.T) {
	path := filepath.Join(t.TempDir(), "state.json")
	lock := LockPath(path)
	if err := os.WriteFile(lock, []byte("999999-crashed\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	// Fresh lock: not stolen even with a short timeout.
	if err := WithFileLock(path, 80*time.Millisecond, time.Minute, func() error { return nil }); !errors.Is(err, ErrLockTimeout) {
		t.Fatalf("lock fresco no debió robarse: %v", err)
	}
	// Age it past stale: now it is abandoned and must be taken over.
	old := time.Now().Add(-2 * time.Minute)
	if err := os.Chtimes(lock, old, old); err != nil {
		t.Fatal(err)
	}
	ran := false
	if err := WithFileLock(path, time.Second, time.Minute, func() error { ran = true; return nil }); err != nil || !ran {
		t.Fatalf("lock stale no se recuperó: err=%v ran=%v", err, ran)
	}
	if _, err := os.Stat(lock); !os.IsNotExist(err) {
		t.Fatalf("lockfile robado no liberado: %v", err)
	}
}

func TestSchemaVersionHelpers(t *testing.T) {
	if v, ok := PeekSchemaVersion([]byte(`{"schema_version":3,"x":1}`)); !ok || v != 3 {
		t.Fatalf("peek mal: %d %v", v, ok)
	}
	for _, legacy := range []string{`{"x":1}`, `[{"id":"a"}]`, `not json`} {
		if _, ok := PeekSchemaVersion([]byte(legacy)); ok {
			t.Fatalf("legacy %q no debió tener versión", legacy)
		}
	}
	// Legacy (object without version, bare list) migrates; future and
	// invalid fail closed.
	for _, okData := range []string{`{"x":1}`, `[]`, `{"schema_version":1}`} {
		if err := EnsureSupportedSchema([]byte(okData), 1); err != nil {
			t.Fatalf("%q debió ser soportado: %v", okData, err)
		}
	}
	if err := EnsureSupportedSchema([]byte(`{"schema_version":2}`), 1); !errors.Is(err, ErrSchemaTooNew) {
		t.Fatalf("versión futura debió fallar cerrada: %v", err)
	}
	if err := EnsureSupportedSchema([]byte(`{roto`), 1); err == nil {
		t.Fatal("JSON inválido debió fallar")
	}
	if err := EnsureSupportedSchema([]byte(`{"schema_version":-1}`), 1); err == nil {
		t.Fatal("versión negativa debió fallar")
	}
	// Marshal stamps and overwrites.
	out, err := MarshalWithSchemaVersion(1, map[string]any{"schema_version": 99, "sessions": []string{}})
	if err != nil || !strings.Contains(string(out), `"schema_version":1`) || strings.Contains(string(out), "99") {
		t.Fatalf("stamp mal: %s err=%v", out, err)
	}
	if _, err := MarshalWithSchemaVersion(1, []string{"no", "objeto"}); err == nil {
		t.Fatal("una lista no puede llevar schema_version")
	}
}
