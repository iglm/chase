// Package patchedit provides safe multi-file search-and-replace editing
// with dry-run unified diff previews, os.OpenRoot (Go 1.24+) symlink
// safety, atomic writes, and one-step rollback snapshots.
package patchedit

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

// Edit describes a single exact replacement within a relative file path.
type Edit struct {
	Path       string `json:"path"`
	Old        string `json:"old"`
	New        string `json:"new"`
	ReplaceAll bool   `json:"replace_all,omitempty"`
}

// Plan holds pre-validated edits and computed before/after contents.
type Plan struct {
	Root    string
	Files   map[string]pair
	Preview string
}

type pair struct {
	before string
	after  string
}

// Snapshot records original file contents for clean rollback.
type Snapshot struct {
	Root     string            `json:"root"`
	Original map[string]string `json:"original"`
}

// Prepare validates every edit fail-closed inside root (using os.OpenRoot)
// and generates a compact unified-style preview without modifying disk.
func Prepare(root string, edits []Edit) (*Plan, error) {
	if len(edits) == 0 {
		return nil, errors.New("sin cambios que aplicar")
	}
	absRoot, err := filepath.Abs(root)
	if err != nil {
		return nil, err
	}
	rt, err := os.OpenRoot(absRoot)
	if err != nil {
		return nil, err
	}
	defer rt.Close()

	files := make(map[string]pair)
	for i, e := range edits {
		rel := filepath.ToSlash(filepath.Clean(strings.TrimSpace(e.Path)))
		if rel == "" || rel == "." || strings.HasPrefix(rel, "/") || rel == ".." || strings.HasPrefix(rel, "../") {
			return nil, fmt.Errorf("edición %d: ruta fuera de alcance (%q)", i+1, e.Path)
		}
		if e.Old == "" {
			return nil, fmt.Errorf("edición %d: 'old' vacío", i+1)
		}
		cur, ok := files[rel]
		if !ok {
			f, oerr := rt.Open(rel)
			if oerr != nil {
				return nil, fmt.Errorf("edición %d: no pude leer %s: %w", i+1, rel, oerr)
			}
			data, rerr := io.ReadAll(io.LimitReader(f, 8<<20+1))
			_ = f.Close()
			if rerr != nil {
				return nil, fmt.Errorf("edición %d: error leyendo %s: %w", i+1, rel, rerr)
			}
			if len(data) > 8<<20 {
				return nil, fmt.Errorf("edición %d: %s supera 8 MiB", i+1, rel)
			}
			cur = pair{before: string(data), after: string(data)}
		}
		count := strings.Count(cur.after, e.Old)
		if count == 0 {
			return nil, fmt.Errorf("edición %d: fragmento no encontrado en %s", i+1, rel)
		}
		if count > 1 && !e.ReplaceAll {
			return nil, fmt.Errorf("edición %d: fragmento ambiguo (%d coincidencias) en %s; usa replace_all=true o más contexto", i+1, count, rel)
		}
		if e.ReplaceAll {
			cur.after = strings.ReplaceAll(cur.after, e.Old, e.New)
		} else {
			cur.after = strings.Replace(cur.after, e.Old, e.New, 1)
		}
		files[rel] = cur
	}

	var diff strings.Builder
	for rel, p := range files {
		fmt.Fprintf(&diff, "--- a/%s\n+++ b/%s\n", rel, rel)
		if p.before == p.after {
			diff.WriteString("(sin cambios efectivos)\n")
			continue
		}
		diff.WriteString(simpleDiff(p.before, p.after))
	}
	return &Plan{Root: absRoot, Files: files, Preview: diff.String()}, nil
}

// Apply writes all planned files atomically via os.OpenRoot and returns
// a Snapshot that can restore the original state via Rollback().
func (p *Plan) Apply() (*Snapshot, error) {
	if p == nil || len(p.Files) == 0 {
		return nil, errors.New("plan vacío")
	}
	rt, err := os.OpenRoot(p.Root)
	if err != nil {
		return nil, err
	}
	defer rt.Close()

	snap := &Snapshot{Root: p.Root, Original: make(map[string]string, len(p.Files))}
	var applied []string
	for rel, fp := range p.Files {
		snap.Original[rel] = fp.before
		if err := writeAtomicInRoot(rt, rel, []byte(fp.after)); err != nil {
			// Best-effort rollback of files already written in this plan.
			for _, prev := range applied {
				_ = writeAtomicInRoot(rt, prev, []byte(snap.Original[prev]))
			}
			return nil, fmt.Errorf("falló escritura en %s (revertidos %d): %w", rel, len(applied), err)
		}
		applied = append(applied, rel)
	}
	return snap, nil
}

// Rollback restores all files recorded in the Snapshot.
func (s *Snapshot) Rollback() error {
	if s == nil || len(s.Original) == 0 {
		return nil
	}
	rt, err := os.OpenRoot(s.Root)
	if err != nil {
		return err
	}
	defer rt.Close()
	for rel, content := range s.Original {
		if err := writeAtomicInRoot(rt, rel, []byte(content)); err != nil {
			return fmt.Errorf("error revirtiendo %s: %w", rel, err)
		}
	}
	return nil
}

// RollbackFromFile loads a saved Snapshot JSON file and restores its files.
func RollbackFromFile(snapshotPath string) error {
	raw, err := os.ReadFile(snapshotPath)
	if err != nil {
		return err
	}
	var snap Snapshot
	if err := json.Unmarshal(raw, &snap); err != nil {
		return fmt.Errorf("snapshot inválido: %w", err)
	}
	return snap.Rollback()
}

func writeAtomicInRoot(rt *os.Root, rel string, data []byte) error {
	tmp := rel + ".chase-patch-tmp"
	f, err := rt.OpenFile(tmp, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	if _, err := f.Write(data); err != nil {
		_ = f.Close()
		_ = rt.Remove(tmp)
		return err
	}
	if err := f.Sync(); err != nil {
		_ = f.Close()
		_ = rt.Remove(tmp)
		return err
	}
	if err := f.Close(); err != nil {
		_ = rt.Remove(tmp)
		return err
	}
	if err := rt.Rename(tmp, rel); err != nil {
		_ = rt.Remove(tmp)
		return err
	}
	return nil
}

func simpleDiff(before, after string) string {
	bLines := strings.Split(before, "\n")
	aLines := strings.Split(after, "\n")
	start := 0
	for start < len(bLines) && start < len(aLines) && bLines[start] == aLines[start] {
		start++
	}
	bEnd, aEnd := len(bLines), len(aLines)
	for bEnd > start && aEnd > start && bLines[bEnd-1] == aLines[aEnd-1] {
		bEnd--
		aEnd--
	}
	var out strings.Builder
	fmt.Fprintf(&out, "@@ -%d,%d +%d,%d @@\n", start+1, bEnd-start, start+1, aEnd-start)
	for i := start; i < bEnd; i++ {
		out.WriteString("-" + bLines[i] + "\n")
	}
	for i := start; i < aEnd; i++ {
		out.WriteString("+" + aLines[i] + "\n")
	}
	return out.String()
}
