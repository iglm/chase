package semsearch

import (
	"bufio"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync"
)

// StoreHit is a single ranked result returned by LocalStore.SearchHybrid
// together with its ChunkRecord citation metadata and component scores.
type StoreHit struct {
	Chunk      ChunkRecord `json:"chunk"`
	Score      float64     `json:"score"`
	VectorSim  float64     `json:"vector_sim"`
	BM25Score  float64     `json:"bm25_score"`
	ExactBonus float64     `json:"exact_bonus"`
	Rank       int         `json:"rank"`
}

// LocalStore is a pure-Go, persistent, incremental local RAG store keyed by
// ChunkRecord.ContentHash. Safe for concurrent use.
type LocalStore struct {
	mu     sync.RWMutex
	chunks []ChunkRecord
	index  map[string]int // ContentHash -> index in chunks
}

// NewLocalStore returns an empty LocalStore.
func NewLocalStore() *LocalStore {
	return &LocalStore{
		index: make(map[string]int),
	}
}

// Len returns the number of unique chunks currently stored.
func (s *LocalStore) Len() int {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return len(s.chunks)
}

// Upsert inserts chunks into the store, deduplicating by ContentHash.
// If a chunk has an empty ContentHash, the SHA-256 hex digest of its Text
// is computed and assigned. Existing entries with the same ContentHash are
// updated in place without creating duplicates.
//
// Returns the number of newly inserted chunks.
func (s *LocalStore) Upsert(chunks []ChunkRecord) int {
	if len(chunks) == 0 {
		return 0
	}
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.index == nil {
		s.index = make(map[string]int, len(chunks))
	}

	inserted := 0
	for _, c := range chunks {
		if c.ContentHash == "" {
			c.ContentHash = sha256Hex(c.Text)
		}
		if idx, exists := s.index[c.ContentHash]; exists {
			s.chunks[idx] = c
			continue
		}
		s.index[c.ContentHash] = len(s.chunks)
		s.chunks = append(s.chunks, c)
		inserted++
	}
	return inserted
}

// DeleteBySource removes all chunks whose Source equals source and rebuilds
// the ContentHash index. Returns the number of deleted chunks.
func (s *LocalStore) DeleteBySource(source string) int {
	s.mu.Lock()
	defer s.mu.Unlock()

	if len(s.chunks) == 0 {
		return 0
	}

	kept := s.chunks[:0]
	deleted := 0
	for _, c := range s.chunks {
		if c.Source == source {
			deleted++
			continue
		}
		kept = append(kept, c)
	}
	if deleted == 0 {
		return 0
	}

	// Clear trailing references so GC can reclaim removed strings.
	for i := len(kept); i < len(s.chunks); i++ {
		s.chunks[i] = ChunkRecord{}
	}
	s.chunks = kept
	s.rebuildIndexLocked()
	return deleted
}

func (s *LocalStore) rebuildIndexLocked() {
	s.index = make(map[string]int, len(s.chunks))
	for i, c := range s.chunks {
		s.index[c.ContentHash] = i
	}
}

// Save atomically persists the store as JSONL (one ChunkRecord JSON object per
// line) to path with file mode 0600.
func (s *LocalStore) Save(path string) error {
	if strings.TrimSpace(path) == "" {
		return errors.New("semsearch: store path must not be empty")
	}

	s.mu.RLock()
	snapshot := make([]ChunkRecord, len(s.chunks))
	copy(snapshot, s.chunks)
	s.mu.RUnlock()

	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}

	tmp, err := os.CreateTemp(dir, ".semsearch-store-*.tmp")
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

	bw := bufio.NewWriter(tmp)
	enc := json.NewEncoder(bw)
	for _, c := range snapshot {
		if err := enc.Encode(c); err != nil {
			cleanup()
			return err
		}
	}
	if err := bw.Flush(); err != nil {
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

// LoadStore reads a JSONL store written by Save from path and returns a
// populated LocalStore deduplicated by ContentHash.
func LoadStore(path string) (*LocalStore, error) {
	if strings.TrimSpace(path) == "" {
		return nil, errors.New("semsearch: store path must not be empty")
	}
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	dec := json.NewDecoder(bufio.NewReader(f))
	var records []ChunkRecord
	for {
		var rec ChunkRecord
		if err := dec.Decode(&rec); err != nil {
			if errors.Is(err, io.EOF) {
				break
			}
			return nil, err
		}
		records = append(records, rec)
	}

	store := NewLocalStore()
	store.Upsert(records)
	return store, nil
}

// SearchHybrid retrieves up to topK chunks matching query using local Hashing
// embeddings, BM25, exact phrase/term coverage, RRF fusion, and MMR diversity
// via RerankHybridMMR. If sourceFilter is non-empty, only chunks with matching
// Source are considered.
func (s *LocalStore) SearchHybrid(query string, topK int, sourceFilter string) []StoreHit {
	if topK <= 0 {
		return nil
	}

	s.mu.RLock()
	candidates := make([]ChunkRecord, 0, len(s.chunks))
	for _, c := range s.chunks {
		if sourceFilter != "" && c.Source != sourceFilter {
			continue
		}
		candidates = append(candidates, c)
	}
	s.mu.RUnlock()

	if len(candidates) == 0 {
		return nil
	}

	docs := make([]string, len(candidates))
	for i, c := range candidates {
		docs[i] = strings.TrimSpace(c.Title + " " + c.Section + " " + c.Text)
	}

	ranked := RerankHybridMMR(query, docs, topK, 0.72)
	if len(ranked) == 0 {
		return nil
	}

	hits := make([]StoreHit, 0, len(ranked))
	for i, r := range ranked {
		hits = append(hits, StoreHit{
			Chunk:      candidates[r.Index],
			Score:      r.Score,
			VectorSim:  r.VectorSim,
			BM25Score:  r.BM25Score,
			ExactBonus: r.ExactBonus,
			Rank:       i + 1,
		})
	}
	return hits
}
