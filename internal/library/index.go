package library

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path"
	"path/filepath"
	"strings"
)

// Persistent index: one JSON file with the documents (chunk text
// included), per-file errors and the limits used. BM25 postings are
// derived on Load/Reindex, never stored, so the file cannot disagree
// with itself. Save is atomic (temp file + rename, mode 0600: the
// index contains the extracted text of the whole library).

// Save writes the index as JSON atomically, creating parent folders.
func (lib *Library) Save(indexPath string) error {
	if lib == nil {
		return fmt.Errorf("library: no hay biblioteca que guardar")
	}
	lib.mu.Lock()
	data, err := json.Marshal(lib)
	lib.mu.Unlock()
	if err != nil {
		return err
	}
	dir := filepath.Dir(indexPath)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dir, ".chase-library-*.tmp")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	defer os.Remove(tmpName) // no-op after a successful rename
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
	if err := os.Rename(tmpName, indexPath); err != nil {
		return err
	}
	syncDir(dir)
	return nil
}

// syncDir fsyncs a directory so a rename survives a power cut;
// best-effort on filesystems that refuse it.
func syncDir(dir string) {
	if d, err := os.Open(dir); err == nil {
		_ = d.Sync()
		_ = d.Close()
	}
}

// Load reads and validates a saved index, then rebuilds the BM25
// postings from the stored chunks. The source folder is not touched:
// search, fichas and summaries work from the index alone. A missing
// file wraps os.ErrNotExist; anything malformed wraps ErrCorrupt.
func Load(indexPath string, opts ...Option) (*Library, error) {
	o := resolveOptions(opts)
	f, err := os.Open(indexPath)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	if st, err := f.Stat(); err == nil && st.Size() > o.Limits.MaxIndexBytes {
		return nil, fmt.Errorf("%w: el índice pesa %s y el límite es %s", ErrCorrupt, humanSize(st.Size()), humanSize(o.Limits.MaxIndexBytes))
	}
	data, err := io.ReadAll(io.LimitReader(f, o.Limits.MaxIndexBytes+1))
	if err != nil {
		return nil, err
	}
	if int64(len(data)) > o.Limits.MaxIndexBytes {
		return nil, fmt.Errorf("%w: el índice supera el límite de %s", ErrCorrupt, humanSize(o.Limits.MaxIndexBytes))
	}
	var lib Library
	if err := json.Unmarshal(data, &lib); err != nil {
		return nil, fmt.Errorf("%w: índice JSON ilegible (%v)", ErrCorrupt, err)
	}
	if err := lib.validate(); err != nil {
		return nil, err
	}
	lib.Limits = lib.Limits.normalized()
	lib.Reindex()
	lib.semanticPath = SemanticIndexPath(indexPath)
	return &lib, nil
}

// validate checks the invariants the rest of the package relies on:
// schema version, unique SHA-256 document identities, relative clean
// paths claimed by at most one document/error, and chunks pointing
// at real units. It rejects rather than repairs: EnsureIndex rebuilds
// a rejected index from the folder.
func (lib *Library) validate() error {
	if lib.Version != IndexVersion {
		return fmt.Errorf("%w: índice versión %d, esta biblioteca usa la %d", ErrCorrupt, lib.Version, IndexVersion)
	}
	seenSHA := map[string]bool{}
	seenPath := map[string]bool{}
	for _, d := range lib.Documents {
		if d == nil {
			return fmt.Errorf("%w: documento nulo en el índice", ErrCorrupt)
		}
		if len(d.SHA256) != sha256.Size*2 {
			return fmt.Errorf("%w: documento sin SHA-256 válido", ErrCorrupt)
		}
		if _, err := hex.DecodeString(d.SHA256); err != nil {
			return fmt.Errorf("%w: documento sin SHA-256 válido", ErrCorrupt)
		}
		if d.ID == "" {
			d.ID = d.SHA256
		}
		if seenSHA[d.SHA256] {
			return fmt.Errorf("%w: SHA-256 duplicado %s", ErrCorrupt, d.SHA256[:12])
		}
		seenSHA[d.SHA256] = true
		if len(d.Paths) == 0 {
			return fmt.Errorf("%w: documento «%s» sin rutas", ErrCorrupt, d.Title)
		}
		units := map[int]bool{}
		for _, u := range d.Units {
			units[u.Index] = true
		}
		for _, p := range d.Paths {
			if err := checkRelPath(p.Path); err != nil {
				return err
			}
			if seenPath[p.Path] {
				return fmt.Errorf("%w: ruta repetida %q", ErrCorrupt, p.Path)
			}
			seenPath[p.Path] = true
		}
		for i, ch := range d.Chunks {
			if ch.Index != i {
				return fmt.Errorf("%w: fragmentos desordenados en «%s»", ErrCorrupt, d.Title)
			}
			if len(units) > 0 && !units[ch.Unit] {
				return fmt.Errorf("%w: fragmento apunta a la unidad %d inexistente en «%s»", ErrCorrupt, ch.Unit, d.Title)
			}
		}
	}
	for _, e := range lib.Errors {
		if err := checkRelPath(e.Path); err != nil {
			return err
		}
		// A walk error names a folder; a file error must not also be
		// an indexed path.
		if e.Stage != "lectura" && seenPath[e.Path] {
			return fmt.Errorf("%w: ruta indexada y con error a la vez %q", ErrCorrupt, e.Path)
		}
	}
	return nil
}

func checkRelPath(p string) error {
	if p == "" || path.IsAbs(p) || filepath.IsAbs(p) {
		return fmt.Errorf("%w: ruta no relativa %q", ErrCorrupt, p)
	}
	clean := path.Clean(p)
	if clean != p || clean == ".." || strings.HasPrefix(clean, "../") {
		return fmt.Errorf("%w: ruta sospechosa %q", ErrCorrupt, p)
	}
	return nil
}
