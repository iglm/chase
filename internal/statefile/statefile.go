// Package statefile is the tiny shared foundation for Chase's on-disk
// state (sessions, ledger, schedules...): atomic writes, a cross-process
// file lock and schema_version helpers. Stdlib only, no server, no
// daemon: several Chase processes (telegram, whatsapp, scheduler, CLI)
// can share the same state files on one machine without corrupting or
// silently overwriting each other, and every operation costs 0 tokens.
package statefile

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"
)

// WriteAtomic replaces path with data atomically: it writes a temp file
// in the same directory (0600, fsynced) and renames it over path, so a
// concurrent reader — or a crash mid-write — only ever sees the old
// complete file or the new complete file, never a torn one. The final
// file is always 0600 and the parent directory is created 0700: state
// files hold conversation and accounting data, not public material.
func WriteAtomic(path string, data []byte) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dir, "."+filepath.Base(path)+".tmp-*")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	defer os.Remove(tmpName) // no-op once renamed away
	if err := tmp.Chmod(0o600); err != nil {
		tmp.Close()
		return err
	}
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Sync(); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := os.Rename(tmpName, path); err != nil {
		return err
	}
	// Rename preserves the temp file's 0600; enforce it anyway in case
	// the filesystem or umask did something unexpected.
	_ = os.Chmod(path, 0o600)
	// Best-effort directory fsync so the rename itself survives a crash.
	if d, err := os.Open(dir); err == nil {
		_ = d.Sync()
		_ = d.Close()
	}
	return nil
}

// Lock defaults: generous for tiny critical sections (append a line,
// rewrite a small JSON file), short enough to fail loud instead of
// hanging a chat turn forever.
const (
	DefaultLockTimeout = 5 * time.Second
	DefaultStaleAfter  = 30 * time.Second
)

// ErrLockTimeout is returned when the lock could not be acquired in time.
var ErrLockTimeout = errors.New("statefile: lock timeout")

// LockPath is the lockfile that guards path.
func LockPath(path string) string { return path + ".lock" }

// WithFileLock runs fn while holding an exclusive cross-process lock on
// path (via the O_EXCL lockfile path+".lock"), then releases it. It
// polls until timeout (<= 0 means DefaultLockTimeout) and returns
// ErrLockTimeout if another process still holds it. A lockfile older
// than stale (<= 0 means DefaultStaleAfter) is treated as abandoned by
// a crashed process and removed so state never wedges forever; stale
// must comfortably exceed the critical section, which for Chase state
// files is milliseconds. The lock is advisory: it only coordinates
// processes that take it, which is every Chase writer of these files.
func WithFileLock(path string, timeout, stale time.Duration, fn func() error) error {
	if fn == nil {
		return errors.New("statefile: WithFileLock needs a function")
	}
	if timeout <= 0 {
		timeout = DefaultLockTimeout
	}
	if stale <= 0 {
		stale = DefaultStaleAfter
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	lockPath := LockPath(path)
	token := fmt.Sprintf("%d-%d\n", os.Getpid(), time.Now().UnixNano())
	deadline := time.Now().Add(timeout)
	for {
		f, err := os.OpenFile(lockPath, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
		if err == nil {
			if _, werr := f.WriteString(token); werr != nil {
				f.Close()
				os.Remove(lockPath)
				return werr
			}
			_ = f.Sync()
			defer releaseLock(f, lockPath, token)
			return fn()
		}
		if !os.IsExist(err) {
			return err
		}
		// Someone holds it. Steal it only if it is provably stale:
		// re-stat right before removing and require the same file
		// (same mtime and size) we judged stale, so we never delete
		// a fresh lock that replaced the stale one in between.
		if info, serr := os.Stat(lockPath); serr == nil && time.Since(info.ModTime()) > stale {
			if again, serr := os.Stat(lockPath); serr == nil &&
				again.ModTime().Equal(info.ModTime()) && again.Size() == info.Size() {
				_ = os.Remove(lockPath)
				continue
			}
		}
		if time.Now().After(deadline) {
			return fmt.Errorf("%w: %s held by another process for over %s", ErrLockTimeout, lockPath, timeout)
		}
		time.Sleep(10 * time.Millisecond)
	}
}

// releaseLock removes the lockfile only if it still carries our token:
// if our lock was judged stale and stolen, the file now belongs to
// another process and must not be deleted from under it.
func releaseLock(f *os.File, lockPath, token string) {
	f.Close()
	if data, err := os.ReadFile(lockPath); err == nil && string(data) == token {
		_ = os.Remove(lockPath)
	}
}

// --- schema_version helpers ---------------------------------------------
//
// Every versioned state file is a JSON object carrying
// "schema_version": N. Files written before versioning existed have no
// such field (or are not objects at all, e.g. a bare list); those are
// legacy version 0 and each package migrates them on load. A version
// newer than the running binary understands must never be loaded and
// re-saved — that would silently destroy fields this binary does not
// know about — so EnsureSupportedSchema fails closed on it.

// ErrSchemaTooNew marks a state file written by a newer Chase.
var ErrSchemaTooNew = errors.New("statefile: schema_version newer than this binary supports")

// PeekSchemaVersion extracts schema_version from a JSON object.
// ok=false means the data is not a JSON object carrying the field
// (legacy file, bare list, or invalid JSON).
func PeekSchemaVersion(data []byte) (version int, ok bool) {
	var probe struct {
		SchemaVersion *int `json:"schema_version"`
	}
	if json.Unmarshal(data, &probe) != nil || probe.SchemaVersion == nil {
		return 0, false
	}
	return *probe.SchemaVersion, true
}

// EnsureSupportedSchema reports whether data may be loaded by code that
// understands up to current. Legacy data (valid JSON without a
// schema_version, including a bare list) is supported and migrates on
// load; invalid JSON and future or negative versions are errors.
func EnsureSupportedSchema(data []byte, current int) error {
	if !json.Valid(bytes.TrimSpace(data)) {
		return errors.New("statefile: state file is not valid JSON")
	}
	version, ok := PeekSchemaVersion(data)
	if !ok {
		return nil // legacy, unversioned: caller migrates
	}
	if version < 0 {
		return fmt.Errorf("statefile: negative schema_version %d", version)
	}
	if version > current {
		return fmt.Errorf("%w: file has %d, this binary supports up to %d", ErrSchemaTooNew, version, current)
	}
	return nil
}

// MarshalWithSchemaVersion marshals v (which must encode as a JSON
// object) and stamps schema_version into it, overwriting any value v
// already carried, so the version on disk always matches the writer.
func MarshalWithSchemaVersion(version int, v any) ([]byte, error) {
	raw, err := json.Marshal(v)
	if err != nil {
		return nil, err
	}
	var obj map[string]json.RawMessage
	if err := json.Unmarshal(raw, &obj); err != nil || obj == nil {
		return nil, fmt.Errorf("statefile: value does not marshal to a JSON object: %s", raw)
	}
	stamp, _ := json.Marshal(version)
	obj["schema_version"] = stamp
	return json.Marshal(obj)
}
