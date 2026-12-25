package memory

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"math"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"
	"unicode"
)

// BM25Doc stores pre-tokenized stats for one indexed file so incremental
// updates only re-read files whose mtime or SHA-256 changed.
type BM25Doc struct {
	Path    string         `json:"path"`
	ModTime int64          `json:"mod_time"`
	Hash    string         `json:"hash"`
	Length  int            `json:"length"`
	TF      map[string]int `json:"tf"`
	Trigrams map[string]bool `json:"trigrams,omitempty"`
}

// BM25Index is a zero-dependency incremental inverted index combining
// BM25 term scoring with character trigram overlap for Spanish typo tolerance.
type BM25Index struct {
	Docs   map[string]BM25Doc `json:"docs"`
	AvgLen float64            `json:"avg_len"`
	DF     map[string]int     `json:"df"`
}

// BM25Hit is a ranked document result.
type BM25Hit struct {
	Path  string  `json:"path"`
	Score float64 `json:"score"`
}

// NewBM25Index creates an empty incremental index.
func NewBM25Index() *BM25Index {
	return &BM25Index{Docs: map[string]BM25Doc{}, DF: map[string]int{}}
}

// LoadBM25Index loads a persisted index from disk, returning an empty one if missing.
func LoadBM25Index(path string) *BM25Index {
	data, err := os.ReadFile(path)
	if err != nil {
		return NewBM25Index()
	}
	var idx BM25Index
	if err := json.Unmarshal(data, &idx); err != nil || idx.Docs == nil {
		return NewBM25Index()
	}
	if idx.DF == nil {
		idx.recompute()
	}
	return &idx
}

// Save atomically persists the index with 0600 permissions.
func (idx *BM25Index) Save(path string) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	b, err := json.Marshal(idx)
	if err != nil {
		return err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, b, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

// Upsert indexes a document only when modTime or content hash changed.
func (idx *BM25Index) Upsert(docPath string, modTime int64, content []byte) bool {
	if existing, ok := idx.Docs[docPath]; ok && existing.ModTime == modTime && modTime > 0 {
		return false
	}
	sum := sha256.Sum256(content)
	hash := hex.EncodeToString(sum[:])
	if existing, ok := idx.Docs[docPath]; ok && existing.Hash == hash {
		existing.ModTime = modTime
		idx.Docs[docPath] = existing
		return false
	}
	toks := tokenizeBM25(string(content))
	tf := make(map[string]int, len(toks))
	tris := make(map[string]bool)
	for _, tok := range toks {
		tf[tok]++
		for _, g := range trigrams(tok) {
			tris[g] = true
		}
	}
	idx.Docs[docPath] = BM25Doc{
		Path:     docPath,
		ModTime:  modTime,
		Hash:     hash,
		Length:   len(toks),
		TF:       tf,
		Trigrams: tris,
	}
	idx.recompute()
	return true
}

// Remove deletes a path from the index.
func (idx *BM25Index) Remove(docPath string) {
	if _, ok := idx.Docs[docPath]; ok {
		delete(idx.Docs, docPath)
		idx.recompute()
	}
}

func (idx *BM25Index) recompute() {
	df := make(map[string]int)
	totalLen := 0
	for _, d := range idx.Docs {
		totalLen += d.Length
		for term := range d.TF {
			df[term]++
		}
	}
	idx.DF = df
	if len(idx.Docs) > 0 {
		idx.AvgLen = float64(totalLen) / float64(len(idx.Docs))
	} else {
		idx.AvgLen = 0
	}
}

// Search returns topK documents ranked by BM25 + trigram fuzzy bonus.
func (idx *BM25Index) Search(query string, topK int) []BM25Hit {
	if idx == nil || len(idx.Docs) == 0 {
		return nil
	}
	if topK <= 0 {
		topK = 5
	}
	qToks := tokenizeBM25(query)
	if len(qToks) == 0 {
		return nil
	}
	qTris := map[string]bool{}
	for _, tok := range qToks {
		for _, g := range trigrams(tok) {
			qTris[g] = true
		}
	}
	const k1 = 1.5
	const b = 0.75
	n := float64(len(idx.Docs))
	avg := idx.AvgLen
	if avg <= 0 {
		avg = 1
	}

	var hits []BM25Hit
	for _, d := range idx.Docs {
		var score float64
		dl := float64(d.Length)
		for _, qt := range qToks {
			tf := float64(d.TF[qt])
			if tf <= 0 {
				continue
			}
			df := float64(idx.DF[qt])
			idf := math.Log(1 + (n-df+0.5)/(df+0.5))
			score += idf * (tf * (k1 + 1)) / (tf + k1*(1-b+b*dl/avg))
		}
		if len(qTris) > 0 && len(d.Trigrams) > 0 {
			overlap := 0
			for g := range qTris {
				if d.Trigrams[g] {
					overlap++
				}
			}
			if overlap > 0 {
				score += 0.35 * (float64(overlap) / float64(len(qTris)))
			}
		}
		if score > 0 {
			hits = append(hits, BM25Hit{Path: d.Path, Score: score})
		}
	}
	sort.Slice(hits, func(i, j int) bool {
		if hits[i].Score != hits[j].Score {
			return hits[i].Score > hits[j].Score
		}
		return hits[i].Path < hits[j].Path
	})
	if len(hits) > topK {
		hits = hits[:topK]
	}
	return hits
}

func tokenizeBM25(s string) []string {
	var out []string
	var cur strings.Builder
	flush := func() {
		if cur.Len() > 0 {
			tok := cur.String()
			if len([]rune(tok)) >= 2 {
				out = append(out, tok)
			}
			cur.Reset()
		}
	}
	for _, r := range strings.ToLower(s) {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			cur.WriteRune(stripAccent(r))
		} else {
			flush()
		}
	}
	flush()
	return out
}

func stripAccent(r rune) rune {
	switch r {
	case 'á', 'à', 'ä', 'â':
		return 'a'
	case 'é', 'è', 'ë', 'ê':
		return 'e'
	case 'í', 'ì', 'ï', 'î':
		return 'i'
	case 'ó', 'ò', 'ö', 'ô':
		return 'o'
	case 'ú', 'ù', 'ü', 'û':
		return 'u'
	case 'ñ':
		return 'n'
	default:
		return r
	}
}

func trigrams(tok string) []string {
	rs := []rune(tok)
	if len(rs) < 3 {
		return nil
	}
	out := make([]string, 0, len(rs)-2)
	for i := 0; i <= len(rs)-3; i++ {
		out = append(out, string(rs[i:i+3]))
	}
	return out
}

// SearchBM25 incrementally indexes markdown notes in s.dir into
// <dir>/.chase/bm25-index.json and returns the topK BM25+trigram hits.
func (s *Store) SearchBM25(query string, topK int) []BM25Hit {
	if s == nil || s.dir == "" {
		return nil
	}
	idxPath := filepath.Join(s.dir, ".chase", "bm25-index.json")
	idx := LoadBM25Index(idxPath)
	seen := make(map[string]bool)
	dirty := false
	_ = filepath.WalkDir(s.dir, func(p string, d os.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if d.IsDir() {
			if d.Name() == ".chase" || d.Name() == ".git" {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(strings.ToLower(d.Name()), ".md") {
			return nil
		}
		info, ierr := d.Info()
		if ierr != nil || info.Size() > 2<<20 {
			return nil
		}
		rel, rerr := filepath.Rel(s.dir, p)
		if rerr != nil {
			return nil
		}
		rel = filepath.ToSlash(rel)
		seen[rel] = true
		if ex, ok := idx.Docs[rel]; ok && ex.ModTime == info.ModTime().UnixNano() {
			return nil
		}
		data, rerr := os.ReadFile(p)
		if rerr != nil {
			return nil
		}
		if idx.Upsert(rel, info.ModTime().UnixNano(), data) {
			dirty = true
		}
		return nil
	})
	for rel := range idx.Docs {
		if !seen[rel] {
			idx.Remove(rel)
			dirty = true
		}
	}
	if dirty {
		_ = idx.Save(idxPath)
	}
	return idx.Search(query, topK)
}

// SearchHybrid runs Store.Search and Store.SearchBM25 in parallel (2 bounded
// goroutines with panic recovery) and fuses both rankings via Reciprocal Rank
// Fusion (RRF, k=60). Zero LLM tokens.
func (s *Store) SearchHybrid(query string, maxBytes, topK int) []BM25Hit {
	if s == nil {
		return nil
	}
	if topK <= 0 {
		topK = 8
	}
	var lex []Snippet
	var bm []BM25Hit
	var wg sync.WaitGroup
	wg.Add(2)
	go func() {
		defer wg.Done()
		defer func() { _ = recover() }()
		lex = s.Search(query, maxBytes)
	}()
	go func() {
		defer wg.Done()
		defer func() { _ = recover() }()
		bm = s.SearchBM25(query, topK*2)
	}()
	wg.Wait()

	const rrfK = 60.0
	scores := make(map[string]float64)
	for i, sn := range lex {
		p := filepath.ToSlash(sn.Path)
		scores[p] += 1.0 / (rrfK + float64(i+1))
	}
	for i, h := range bm {
		p := filepath.ToSlash(h.Path)
		scores[p] += 1.0 / (rrfK + float64(i+1))
	}
	out := make([]BM25Hit, 0, len(scores))
	for p, sc := range scores {
		out = append(out, BM25Hit{Path: p, Score: sc})
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Score != out[j].Score {
			return out[i].Score > out[j].Score
		}
		return out[i].Path < out[j].Path
	})
	if len(out) > topK {
		out = out[:topK]
	}
	return out
}

// StartBM25Indexer runs ONE background goroutine that refreshes the BM25
// index on disk periodically until ctx is cancelled.
func (s *Store) StartBM25Indexer(ctx context.Context, interval time.Duration) {
	if s == nil || s.dir == "" {
		return
	}
	if interval <= 0 {
		interval = 10 * time.Second
	}
	go func() {
		defer func() { _ = recover() }()
		t := time.NewTicker(interval)
		defer t.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-t.C:
				// Incremental sync only re-reads changed files.
				_ = s.SearchBM25("", 1)
			}
		}
	}()
}
