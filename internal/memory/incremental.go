package memory

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// Incremental manifest for the cerebro directory: re-indexing
// must not re-read every .md file on every start. ScanIncremental
// compares each file against the previous manifest and only
// reads (hashes) files whose size or mtime moved; files whose
// stamp is unchanged take the fast path and are never opened.
// The manifest itself is a small JSON file persisted atomically
// with 0600 permissions. Load() is untouched: this only decides
// WHAT changed, so a caller can re-index just those files.

// FileStamp is the recorded state of one .md file. Rel is the
// slash-separated path relative to the scanned directory.
type FileStamp struct {
	Rel         string `json:"rel"`
	Size        int64  `json:"size"`
	ModUnixNano int64  `json:"mod_unix_nano"`
	SHA256      string `json:"sha256"`
}

// Manifest is the persistent set of file stamps from one scan,
// keyed by Rel.
type Manifest struct {
	Version int                  `json:"version"`
	Files   map[string]FileStamp `json:"files"`
}

// emptyManifest is the zero state: a first scan against it
// reports every .md file as changed.
func emptyManifest() Manifest {
	return Manifest{Version: 1, Files: map[string]FileStamp{}}
}

// ScanIncremental walks dir for .md files (case-insensitive
// extension, recursive) and diffs them against prev.
//
//   - Fast path: a file whose size and mtime match its previous
//     stamp (and that stamp has a hash) is not read at all; its
//     hash is carried over and it is not reported changed. The
//     trade-off is the classic one: content rewritten with the
//     exact same size and mtime restored is invisible until the
//     stamp moves.
//   - A file whose stamp moved is hashed (SHA-256, streamed).
//     It is reported in changed only when it is new or its hash
//     actually differs, so a bare touch updates the stamp in
//     next without triggering a re-index.
//   - removed lists previous files no longer present.
//   - Symlinks are never followed out of dir: a symlinked .md
//     whose resolved target escapes dir is skipped (and counts
//     as removed when it was previously recorded); a symlink to
//     a file inside dir is stamped under the link's own Rel.
//     Symlinked directories are not descended into.
//
// changed and removed are sorted. next is always a fresh
// manifest (prev is never mutated), usable as the next prev and
// with SaveManifest. A missing/unreadable dir or an unreadable
// changed file is an error, never a silently partial manifest.
func ScanIncremental(dir string, prev Manifest) (next Manifest, changed, removed []string, err error) {
	root, err := filepath.EvalSymlinks(dir)
	if err != nil {
		return emptyManifest(), nil, nil, err
	}
	info, err := os.Stat(root)
	if err != nil {
		return emptyManifest(), nil, nil, err
	}
	if !info.IsDir() {
		return emptyManifest(), nil, nil, fmt.Errorf("memory: %s is not a directory", dir)
	}

	next = emptyManifest()
	walkErr := filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if path == root {
			return nil
		}
		rel, relErr := filepath.Rel(root, path)
		if relErr != nil {
			return relErr
		}
		rel = filepath.ToSlash(rel)

		if d.Type()&os.ModeSymlink != 0 {
			target, evalErr := filepath.EvalSymlinks(path)
			if evalErr != nil {
				return nil // dangling link: not a memory file
			}
			if !withinDir(root, target) {
				return nil // escapes dir: never follow it out
			}
			targetInfo, statErr := os.Stat(target)
			if statErr != nil || targetInfo.IsDir() {
				return nil // link to a directory: not descended
			}
			if !isMarkdown(rel) {
				return nil
			}
			return stampFile(&next, &changed, prev, rel, target, targetInfo)
		}
		if d.IsDir() {
			if skipDirName(d.Name()) {
				return filepath.SkipDir
			}
			return nil
		}
		if !d.Type().IsRegular() || !isMarkdown(rel) {
			return nil
		}
		fileInfo, infoErr := d.Info()
		if infoErr != nil {
			return infoErr
		}
		return stampFile(&next, &changed, prev, rel, path, fileInfo)
	})
	if walkErr != nil {
		return emptyManifest(), nil, nil, walkErr
	}

	for rel := range prev.Files {
		if _, ok := next.Files[rel]; !ok {
			removed = append(removed, rel)
		}
	}
	sort.Strings(changed)
	sort.Strings(removed)
	return next, changed, removed, nil
}

// stampFile records one file in next, hashing it only when the
// fast path does not apply, and appends to changed when the
// content is new or different.
func stampFile(next *Manifest, changed *[]string, prev Manifest, rel, path string, info os.FileInfo) error {
	stamp := FileStamp{
		Rel:         rel,
		Size:        info.Size(),
		ModUnixNano: info.ModTime().UnixNano(),
	}
	old, existed := prev.Files[rel]
	if existed && old.SHA256 != "" && old.Size == stamp.Size && old.ModUnixNano == stamp.ModUnixNano {
		stamp.SHA256 = old.SHA256 // fast path: file never opened
		next.Files[rel] = stamp
		return nil
	}
	hash, err := hashFile(path)
	if err != nil {
		return err
	}
	stamp.SHA256 = hash
	next.Files[rel] = stamp
	if !existed || old.SHA256 != hash {
		*changed = append(*changed, rel)
	}
	return nil
}

func isMarkdown(rel string) bool {
	return strings.HasSuffix(strings.ToLower(rel), ".md")
}

// withinDir reports whether target is root itself or inside it,
// comparing resolved absolute paths segment-wise so a sibling
// like /data/memory-evil never passes for /data/memory.
func withinDir(root, target string) bool {
	rel, err := filepath.Rel(root, target)
	if err != nil {
		return false
	}
	return rel == "." || (rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator)))
}

func hashFile(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

// SaveManifest persists m as JSON at path, atomically (temp file
// in the same directory + rename) with 0600 permissions. The
// parent directory is created 0700 when missing.
func SaveManifest(path string, m Manifest) error {
	if m.Version == 0 {
		m.Version = 1
	}
	if m.Files == nil {
		m.Files = map[string]FileStamp{}
	}
	raw, err := json.Marshal(m)
	if err != nil {
		return err
	}
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dir, ".manifest-*.tmp")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	defer os.Remove(tmpName) // no-op after a successful rename
	if err := tmp.Chmod(0o600); err != nil {
		tmp.Close()
		return err
	}
	if _, err := tmp.Write(raw); err != nil {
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
	return os.Chmod(path, 0o600)
}

// LoadManifest reads a manifest saved by SaveManifest. A missing
// file is not an error: it returns an empty manifest, so the
// first scan reports everything as changed. A corrupt file, or
// one whose keys escape the scanned directory (absolute or
// ".." paths), is an error rather than a poisoned baseline.
func LoadManifest(path string) (Manifest, error) {
	raw, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return emptyManifest(), nil
	}
	if err != nil {
		return emptyManifest(), err
	}
	var m Manifest
	if err := json.Unmarshal(raw, &m); err != nil {
		return emptyManifest(), err
	}
	if m.Version == 0 {
		m.Version = 1
	}
	if m.Files == nil {
		m.Files = map[string]FileStamp{}
	}
	for rel, stamp := range m.Files {
		if rel == "" || filepath.IsAbs(rel) || rel == ".." ||
			strings.HasPrefix(rel, "../") || strings.Contains(rel, "/../") {
			return emptyManifest(), fmt.Errorf("memory: manifest key %q escapes the directory", rel)
		}
		stamp.Rel = rel // the key is the source of truth
		m.Files[rel] = stamp
	}
	return m, nil
}
