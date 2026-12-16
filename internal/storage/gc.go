// Package storage keeps Chase state from growing without bound:
// orphan temp files, oversized JSONL ledgers and stale locks are
// cleaned at 0 tokens, strictly inside the state directory.
package storage

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// GCPolicy bounds one maintenance pass; zero values get defaults.
type GCPolicy struct {
	OrphanTmpMaxAge time.Duration // default 1h
	MaxLedgerBytes  int64         // default 5 MiB
	StaleLockAge    time.Duration // default 15s
	Now             func() time.Time
}

// GCReport is the auditable outcome of a pass.
type GCReport struct {
	RemovedTempFiles int
	RemovedLocks     int
	RotatedLedgers   int
	BytesFreed       int64
	BytesScanned     int64
}

func (r GCReport) Summary() string {
	return fmt.Sprintf("GC completado: %d temporales eliminados, %d locks vencidos, %d ledgers rotados (%d bytes liberados de %d revisados).",
		r.RemovedTempFiles, r.RemovedLocks, r.RotatedLedgers, r.BytesFreed, r.BytesScanned)
}

// RunStorageGC walks stateDir only. Symlinks are never followed or
// deleted through: an entry whose resolved path escapes the state
// root is skipped, so a planted link cannot make GC touch secrets
// or files outside Chase state.
func RunStorageGC(stateDir string, policy GCPolicy) (GCReport, error) {
	var rep GCReport
	if policy.OrphanTmpMaxAge <= 0 {
		policy.OrphanTmpMaxAge = time.Hour
	}
	if policy.MaxLedgerBytes <= 0 {
		policy.MaxLedgerBytes = 5 * 1024 * 1024
	}
	if policy.StaleLockAge <= 0 {
		policy.StaleLockAge = 15 * time.Second
	}
	now := time.Now
	if policy.Now != nil {
		now = policy.Now
	}
	root, err := filepath.EvalSymlinks(stateDir)
	if err != nil {
		return rep, err
	}
	err = filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return nil
		}
		if d.Type()&os.ModeSymlink != 0 {
			return nil // never follow or delete through a link
		}
		resolved, rerr := filepath.EvalSymlinks(path)
		if rerr != nil || (resolved != root && !strings.HasPrefix(resolved, root+string(os.PathSeparator))) {
			return nil
		}
		info, ierr := d.Info()
		if ierr != nil {
			return nil
		}
		rep.BytesScanned += info.Size()
		name := d.Name()
		age := now().Sub(info.ModTime())
		switch {
		case strings.Contains(name, ".tmp.") && age > policy.OrphanTmpMaxAge:
			if os.Remove(path) == nil {
				rep.RemovedTempFiles++
				rep.BytesFreed += info.Size()
			}
		case strings.HasSuffix(name, ".lock") && age > policy.StaleLockAge:
			if os.Remove(path) == nil {
				rep.RemovedLocks++
				rep.BytesFreed += info.Size()
			}
		case strings.HasSuffix(name, ".jsonl") && info.Size() > policy.MaxLedgerBytes:
			rotated := path + "." + now().UTC().Format("20060102-150405") + ".bak"
			if os.Rename(path, rotated) == nil {
				rep.RotatedLedgers++
			}
		}
		return nil
	})
	return rep, err
}
