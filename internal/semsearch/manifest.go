package semsearch

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// FileStamp captures the fingerprint of an indexed file for incremental updates.
type FileStamp struct {
	SHA256  string `json:"sha256"`
	ModTime int64  `json:"mod_time"`
	Size    int64  `json:"size"`
}

// FileManifest tracks file fingerprints across indexing runs.
type FileManifest struct {
	Entries map[string]FileStamp `json:"entries"`
}

// NewFileManifest returns an empty FileManifest with an initialized Entries map.
func NewFileManifest() *FileManifest {
	return &FileManifest{
		Entries: make(map[string]FileStamp),
	}
}

// LoadManifest reads a JSON FileManifest from path.
func LoadManifest(path string) (*FileManifest, error) {
	if strings.TrimSpace(path) == "" {
		return nil, errors.New("semsearch: manifest path must not be empty")
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var m FileManifest
	if err := json.Unmarshal(data, &m); err != nil {
		return nil, err
	}
	if m.Entries == nil {
		m.Entries = make(map[string]FileStamp)
	}
	return &m, nil
}

// SaveManifest atomically writes m as JSON to path with file mode 0600.
func SaveManifest(path string, m *FileManifest) error {
	if strings.TrimSpace(path) == "" {
		return errors.New("semsearch: manifest path must not be empty")
	}

	payload := FileManifest{Entries: make(map[string]FileStamp)}
	if m != nil && m.Entries != nil {
		payload.Entries = m.Entries
	}

	data, err := json.MarshalIndent(payload, "", "  ")
	if err != nil {
		return err
	}

	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}

	tmp, err := os.CreateTemp(dir, ".semsearch-manifest-*.tmp")
	if err != nil {
		return err
	}
	tmpPath := tmp.Name()
	cleanup := func() {
		_ = tmp.Close()
		_ = os.Remove(tmpPath)
	}

	if err := tmp.Chmod(0o600); err != nil {
		cleanup()
		return err
	}
	if _, err := tmp.Write(data); err != nil {
		cleanup()
		return err
	}
	if err := tmp.Sync(); err != nil {
		cleanup()
		return err
	}
	if err := tmp.Close(); err != nil {
		_ = os.Remove(tmpPath)
		return err
	}
	if err := os.Rename(tmpPath, path); err != nil {
		_ = os.Remove(tmpPath)
		return err
	}
	return nil
}

// DiffManifest compares old and cur manifests and returns sorted slices of
// added, changed, and removed file paths. Nil manifests are treated as empty.
func DiffManifest(old, cur *FileManifest) (added, changed, removed []string) {
	var oldEntries, curEntries map[string]FileStamp
	if old != nil {
		oldEntries = old.Entries
	}
	if cur != nil {
		curEntries = cur.Entries
	}

	for path, curStamp := range curEntries {
		oldStamp, ok := oldEntries[path]
		if !ok {
			added = append(added, path)
			continue
		}
		if oldStamp != curStamp {
			changed = append(changed, path)
		}
	}
	for path := range oldEntries {
		if _, ok := curEntries[path]; !ok {
			removed = append(removed, path)
		}
	}

	sort.Strings(added)
	sort.Strings(changed)
	sort.Strings(removed)
	return added, changed, removed
}
