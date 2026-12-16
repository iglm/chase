package research

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"
)

// RetractionStatus is the editorial state of a DOI.
type RetractionStatus string

const (
	StatusUnknown   RetractionStatus = "desconocido"  // never checked / no cache / offline
	StatusClean     RetractionStatus = "limpio"       // checked, no notice found
	StatusCorrected RetractionStatus = "corregido"    // correction / erratum
	StatusConcern   RetractionStatus = "preocupacion" // expression of concern
	StatusRetracted RetractionStatus = "retractado"
	StatusNotFound  RetractionStatus = "no_localizado" // DOI does not resolve in the index
)

// BlocksCitation reports whether the status forbids citing the work
// as support. Unknown does not block by itself here; the gate decides
// (it blocks load-bearing claims, warns on the rest).
func (s RetractionStatus) BlocksCitation() bool {
	return s == StatusRetracted || s == StatusNotFound
}

// RetractionEntry is one cached verdict for a DOI.
type RetractionEntry struct {
	DOI       string           `json:"doi"`
	Status    RetractionStatus `json:"status"`
	NoticeDOI string           `json:"notice_doi,omitempty"` // DOI of the retraction/correction notice
	Reason    string           `json:"reason,omitempty"`
	Source    string           `json:"source,omitempty"` // e.g. "crossref"
	CheckedAt time.Time        `json:"checked_at"`
}

// CheckResult is a cache-aware answer: where it came from and
// whether it is stale, so callers never mistake an old verdict for a
// fresh one.
type CheckResult struct {
	Entry     RetractionEntry `json:"entry"`
	FromCache bool            `json:"from_cache"`
	Stale     bool            `json:"stale,omitempty"`
	Warning   string          `json:"warning,omitempty"`
}

// Fetcher retrieves a fresh verdict for a DOI. Implementations are
// the ONLY network path in this package and are injected explicitly;
// a nil Fetcher means fully offline (cache or honest unknown).
type Fetcher interface {
	Fetch(ctx context.Context, doi string) (RetractionEntry, error)
}

// DefaultCacheTTL: retraction state is re-checked monthly.
const DefaultCacheTTL = 30 * 24 * time.Hour

type cacheFile struct {
	SchemaVersion int                        `json:"schema_version"`
	Entries       map[string]RetractionEntry `json:"entries"`
}

// Cache is a local JSON cache of DOI verdicts (0600, atomic writes).
// It holds DOIs and verdicts only — no questions, no private data.
type Cache struct {
	Path string
	TTL  time.Duration
	Now  func() time.Time // injectable for tests; nil = time.Now

	mu      sync.Mutex
	entries map[string]RetractionEntry
	loaded  bool
}

func NewCache(path string) *Cache {
	return &Cache{Path: path, TTL: DefaultCacheTTL, entries: map[string]RetractionEntry{}}
}

func (c *Cache) now() time.Time {
	if c.Now != nil {
		return c.Now()
	}
	return time.Now()
}

func (c *Cache) ttl() time.Duration {
	if c.TTL > 0 {
		return c.TTL
	}
	return DefaultCacheTTL
}

func (c *Cache) loadLocked() error {
	if c.loaded {
		return nil
	}
	c.loaded = true
	data, err := os.ReadFile(c.Path)
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		return err
	}
	var f cacheFile
	if err := json.Unmarshal(data, &f); err != nil {
		// A corrupt cache must fail loud, never silently pretend
		// every DOI is unchecked-but-fine.
		return fmt.Errorf("caché de retractaciones corrupta en %s: %w", c.Path, err)
	}
	if f.Entries != nil {
		c.entries = f.Entries
	}
	return nil
}

func (c *Cache) saveLocked() error {
	data, err := json.MarshalIndent(cacheFile{SchemaVersion: 1, Entries: c.entries}, "", "  ")
	if err != nil {
		return err
	}
	return writeAtomic0600(c.Path, append(data, '\n'))
}

// Get returns the cached entry (fresh or stale) without any network.
func (c *Cache) Get(rawDOI string) (RetractionEntry, bool, error) {
	doi, err := NormalizeDOI(rawDOI)
	if err != nil {
		return RetractionEntry{}, false, err
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if err := c.loadLocked(); err != nil {
		return RetractionEntry{}, false, err
	}
	e, ok := c.entries[doi]
	return e, ok, nil
}

// Put stores a verdict and persists the cache.
func (c *Cache) Put(e RetractionEntry) error {
	doi, err := NormalizeDOI(e.DOI)
	if err != nil {
		return err
	}
	e.DOI = doi
	if e.CheckedAt.IsZero() {
		e.CheckedAt = c.now()
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if err := c.loadLocked(); err != nil {
		return err
	}
	c.entries[doi] = e
	return c.saveLocked()
}

// Fresh reports whether an entry is within TTL at `now`.
func (c *Cache) Fresh(e RetractionEntry) bool {
	return !e.CheckedAt.IsZero() && c.now().Sub(e.CheckedAt) < c.ttl()
}

// Check answers from cache when fresh (0 network, 0 tokens). When
// missing/stale it uses fetcher if provided and caches the result;
// with no fetcher it returns the stale entry (flagged) or an honest
// StatusUnknown — never a fabricated "clean". A fetch error with a
// stale entry returns the stale entry plus a warning; with no entry
// the error is returned.
func (c *Cache) Check(ctx context.Context, rawDOI string, fetcher Fetcher) (CheckResult, error) {
	doi, err := NormalizeDOI(rawDOI)
	if err != nil {
		return CheckResult{}, err
	}
	cached, found, err := c.Get(doi)
	if err != nil {
		return CheckResult{}, err
	}
	if found && c.Fresh(cached) {
		return CheckResult{Entry: cached, FromCache: true}, nil
	}
	if fetcher == nil {
		if found {
			return CheckResult{Entry: cached, FromCache: true, Stale: true,
				Warning: "veredicto en caché vencido y sin red: re-verificar antes de citar como sostén"}, nil
		}
		return CheckResult{Entry: RetractionEntry{DOI: doi, Status: StatusUnknown},
			Warning: "DOI nunca verificado y sin red: estado desconocido, no limpio"}, nil
	}
	fresh, err := fetcher.Fetch(ctx, doi)
	if err != nil {
		if found {
			return CheckResult{Entry: cached, FromCache: true, Stale: true,
				Warning: fmt.Sprintf("falló la re-verificación (%v); se usa el veredicto vencido", err)}, nil
		}
		return CheckResult{}, err
	}
	fresh.DOI = doi
	if fresh.CheckedAt.IsZero() {
		fresh.CheckedAt = c.now()
	}
	if err := c.Put(fresh); err != nil {
		return CheckResult{}, err
	}
	return CheckResult{Entry: fresh}, nil
}

// Prune drops entries older than maxAge and persists. Returns how
// many were removed. Caches are born with a cap and an expiry.
func (c *Cache) Prune(maxAge time.Duration) (int, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if err := c.loadLocked(); err != nil {
		return 0, err
	}
	removed := 0
	for doi, e := range c.entries {
		if c.now().Sub(e.CheckedAt) > maxAge {
			delete(c.entries, doi)
			removed++
		}
	}
	if removed > 0 {
		if err := c.saveLocked(); err != nil {
			return removed, err
		}
	}
	return removed, nil
}

// DOIs lists cached DOIs, sorted (audits / monthly re-check queue).
func (c *Cache) DOIs() ([]string, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if err := c.loadLocked(); err != nil {
		return nil, err
	}
	out := make([]string, 0, len(c.entries))
	for doi := range c.entries {
		out = append(out, doi)
	}
	sort.Strings(out)
	return out, nil
}

// CrossrefFetcher checks a DOI against the Crossref REST API
// (update-to notices: retractions, corrections, concerns). It is
// constructed explicitly by the caller; nothing here runs by
// default. BaseURL/Client are injectable for tests (httptest).
type CrossrefFetcher struct {
	BaseURL   string // default https://api.crossref.org
	Client    *http.Client
	UserAgent string
}

type crossrefWork struct {
	Message struct {
		DOI      string `json:"DOI"`
		UpdateTo []struct {
			DOI    string `json:"DOI"`
			Type   string `json:"type"`
			Label  string `json:"label"`
			Source string `json:"source"`
		} `json:"update-to"`
		Relation map[string][]struct {
			IDType string `json:"id-type"`
			ID     string `json:"id"`
		} `json:"relation"`
	} `json:"message"`
}

// statusRank picks the most severe notice when several exist.
func statusRank(s RetractionStatus) int {
	switch s {
	case StatusRetracted:
		return 4
	case StatusConcern:
		return 3
	case StatusCorrected:
		return 2
	case StatusClean:
		return 1
	}
	return 0
}

func noticeStatus(noticeType string) (RetractionStatus, bool) {
	switch strings.ToLower(strings.TrimSpace(noticeType)) {
	case "retraction", "withdrawal", "removal":
		return StatusRetracted, true
	case "expression_of_concern", "expression-of-concern":
		return StatusConcern, true
	case "correction", "erratum", "corrigendum", "addendum":
		return StatusCorrected, true
	}
	return StatusUnknown, false
}

func (f CrossrefFetcher) Fetch(ctx context.Context, rawDOI string) (RetractionEntry, error) {
	doi, err := NormalizeDOI(rawDOI)
	if err != nil {
		return RetractionEntry{}, err
	}
	base := strings.TrimSuffix(f.BaseURL, "/")
	if base == "" {
		base = "https://api.crossref.org"
	}
	client := f.Client
	if client == nil {
		client = &http.Client{Timeout: 20 * time.Second}
	}
	// DOI goes in the path escaped exactly once, from the raw DOI.
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, base+"/works/"+url.PathEscape(doi), nil)
	if err != nil {
		return RetractionEntry{}, err
	}
	ua := f.UserAgent
	if ua == "" {
		ua = "chase-research (local; retraction check)"
	}
	req.Header.Set("User-Agent", ua)
	req.Header.Set("Accept", "application/json")
	resp, err := client.Do(req)
	if err != nil {
		return RetractionEntry{}, fmt.Errorf("crossref %s: %w", doi, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusNotFound {
		return RetractionEntry{DOI: doi, Status: StatusNotFound, Source: "crossref",
			Reason: "sin registro en Crossref"}, nil
	}
	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
		return RetractionEntry{}, fmt.Errorf("crossref %s: HTTP %d: %s", doi, resp.StatusCode, strings.TrimSpace(string(body)))
	}
	var work crossrefWork
	if err := json.NewDecoder(io.LimitReader(resp.Body, 4<<20)).Decode(&work); err != nil {
		return RetractionEntry{}, fmt.Errorf("crossref %s: respuesta ilegible: %w", doi, err)
	}
	entry := RetractionEntry{DOI: doi, Status: StatusClean, Source: "crossref"}
	for _, notice := range work.Message.UpdateTo {
		status, ok := noticeStatus(notice.Type)
		if ok && statusRank(status) > statusRank(entry.Status) {
			entry.Status = status
			entry.NoticeDOI = notice.DOI
			entry.Reason = notice.Label
			if entry.Reason == "" {
				entry.Reason = notice.Type
			}
		}
	}
	// Relation fallback: some publishers register is-retracted-by
	// without an update-to notice.
	for rel, targets := range work.Message.Relation {
		status, ok := noticeStatus(strings.TrimPrefix(strings.TrimSuffix(rel, "-by"), "is-"))
		if !ok {
			switch rel {
			case "is-retracted-by":
				status, ok = StatusRetracted, true
			case "is-corrected-by":
				status, ok = StatusCorrected, true
			}
		}
		if ok && statusRank(status) > statusRank(entry.Status) {
			entry.Status = status
			entry.Reason = rel
			if len(targets) > 0 {
				entry.NoticeDOI = targets[0].ID
			}
		}
	}
	return entry, nil
}

// writeAtomic0600 writes via a temp file + rename, 0600, parent 0700.
// Local copy (stdlib only): this package depends on no other Chase
// package, so it can be lifted or tested in isolation.
func writeAtomic0600(path string, data []byte) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dir, "."+filepath.Base(path)+".tmp-*")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	defer os.Remove(tmpName)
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
	_ = os.Chmod(path, 0o600)
	if d, err := os.Open(dir); err == nil {
		_ = d.Sync()
		_ = d.Close()
	}
	return nil
}
