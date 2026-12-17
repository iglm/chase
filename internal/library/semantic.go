package library

// Local semantic memory for heavy folders/books, on top of BM25.
//
// BM25 is exact-word: a question about "abonado" misses a chapter
// that only says "fertilización". SearchHybrid fuses the BM25
// ranking with a local concept-hashing ranking (internal/semsearch:
// ES/EN concept + stem features, deterministic, 0 tokens, no model
// download, nothing leaves the machine) by reciprocal-rank fusion —
// the hybrid measured in Lucas's turbovec companion, now actually
// wired into the library instead of living as an unused package.
//
// Heavy-folder rules:
//   - Vectors are int8-quantized at SemanticDim: 128 bytes/chunk,
//     so 50 000 chunks (a shelf of heavy books) cost ~6.4 MB, not
//     the ~77 MB float32 at dim 384 would.
//   - They persist in a sidecar next to the JSON index
//     (.chase-library-semantic.bin, 0600, atomic), keyed by a
//     SHA-256 fingerprint of every chunk text + embedder version.
//     A stale/corrupt/foreign sidecar is never trusted: it is
//     rebuilt. Reopening a heavy folder re-embeds nothing.
//   - Building is lazy (first hybrid search), capped at
//     MaxSemanticChunks; beyond the cap the extra chunks keep
//     their BM25 ranking and the truncation is declared in
//     SemanticStats, never silent.
//   - Secret-looking chunks (semsearch.LooksSecret) get a zero
//     vector: searchable by BM25 like today, never embedded into
//     the sidecar.
//   - Honest limit: concept hashing is not a neural embedding.
//     Synonyms outside the curated ES/EN table still rely on BM25.

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"

	"github.com/iglm/chase/internal/memory"
	"github.com/iglm/chase/internal/semsearch"
)

// SemanticDim is the hashing dimension for library chunks. 128 is
// enough for concept/stem features at personal-library scale and
// keeps the sidecar at 128 bytes per chunk.
const SemanticDim = 128

// MaxSemanticChunks caps embedded chunks (first ones, in document
// order). 75 000 x 128 B = 9.6 MB of sidecar/RAM worst case.
const MaxSemanticChunks = 75000

// DefaultSemanticName is the sidecar Ensure keeps inside the root,
// next to DefaultIndexName. Hidden, and the walker skips it by name
// even with IncludeHidden, so it never indexes itself.
const DefaultSemanticName = ".chase-library-semantic.bin"

const semanticMagic = "CHASESEM1\n"

// SemanticStats describes the semantic sidecar after EnsureSemantic
// or a hybrid search. Reused=true means the vectors came from the
// persisted sidecar (no re-embedding of a heavy folder).
type SemanticStats struct {
	Chunks        int // chunks in the library
	Indexed       int // chunks with a real vector
	SkippedSecret int // zero-vectored, never embedded
	Dim           int
	Bytes         int  // sidecar size on disk (0 if not persisted)
	Reused        bool // loaded from disk, fingerprint matched
	Truncated     bool // Chunks > MaxSemanticChunks
}

// SemanticIndexPath derives the sidecar path for a JSON index path:
// ".chase-library.json" -> ".chase-library-semantic.bin".
func SemanticIndexPath(indexPath string) string {
	base := strings.TrimSuffix(indexPath, ".json")
	return base + "-semantic.bin"
}

// semanticFingerprint binds vectors to exact chunk texts and to the
// embedder version: any edit, re-chunking or concept-table change
// invalidates the sidecar instead of silently serving stale hits.
func (lib *Library) semanticFingerprint() [sha256.Size]byte {
	h := sha256.New()
	fmt.Fprintf(h, "%s|dim=%d|v=1\n", semsearch.Hashing{Dimension: SemanticDim}.Name(), SemanticDim)
	for _, doc := range lib.Documents {
		if doc == nil {
			continue
		}
		fmt.Fprintf(h, "%s|%d\n", doc.SHA256, len(doc.Chunks))
		for _, ch := range doc.Chunks {
			// Title/unit words are embedded too, so they are
			// part of the fingerprint (M-28).
			fmt.Fprintf(h, "%s|%s|%d|%d|", doc.Title, ch.UnitTitle, ch.Unit, len(ch.Text))
			h.Write([]byte(ch.Text))
			h.Write([]byte{0})
		}
	}
	var out [sha256.Size]byte
	copy(out[:], h.Sum(nil))
	return out
}

// flatChunksLocked returns (doc, chunk) index pairs in the same
// order buildIndexLocked uses. Caller holds lib.mu and has indexed.
func (lib *Library) flatChunksLocked() []flatChunk {
	lib.ensureIndexLocked()
	return append([]flatChunk(nil), lib.flat...)
}

// EnsureSemantic builds or loads the quantized vectors once per
// Library value. Safe to call repeatedly; later calls are free.
func (lib *Library) EnsureSemantic() (SemanticStats, error) {
	if lib == nil {
		return SemanticStats{}, fmt.Errorf("library: no hay biblioteca")
	}
	lib.mu.Lock()
	defer lib.mu.Unlock()
	return lib.ensureSemanticLocked()
}

func (lib *Library) ensureSemanticLocked() (SemanticStats, error) {
	if lib.semVecs != nil {
		return lib.semStats, nil
	}
	flat := lib.flatChunksLocked()
	stats := SemanticStats{Chunks: len(flat), Dim: SemanticDim, Truncated: len(flat) > MaxSemanticChunks}
	fp := lib.semanticFingerprint()
	if lib.semanticPath != "" {
		if vecs, n, err := loadSemantic(lib.semanticPath, fp, len(flat)); err == nil {
			lib.semVecs = vecs
			stats.Bytes = n
			stats.Reused = true
			// Indexed/skipped are recomputable from zero rows.
			for i := range flat {
				if isZeroRow(vecs[i*SemanticDim : (i+1)*SemanticDim]) {
					stats.SkippedSecret++
				} else {
					stats.Indexed++
				}
			}
			if stats.Truncated {
				// Zero rows past the cap are truncation, not secrets.
				over := len(flat) - MaxSemanticChunks
				if stats.SkippedSecret > over {
					stats.SkippedSecret -= over
				} else {
					stats.SkippedSecret = 0
				}
			}
			lib.semStats = stats
			return stats, nil
		}
	}
	emb := semsearch.Hashing{Dimension: SemanticDim}
	vecs := make([]int8, len(flat)*SemanticDim)
	// Embed in batches so a heavy folder never holds every chunk
	// text plus every float vector at once.
	const batch = 512
	limit := len(flat)
	if limit > MaxSemanticChunks {
		limit = MaxSemanticChunks
	}
	for start := 0; start < limit; start += batch {
		end := start + batch
		if end > limit {
			end = limit
		}
		texts := make([]string, 0, end-start)
		rows := make([]int, 0, end-start)
		for i := start; i < end; i++ {
			fc := flat[i]
			doc := lib.Documents[fc.doc]
			ch := doc.Chunks[fc.chunk]
			if memory.LooksSecretText(ch.Text) {
				stats.SkippedSecret++
				continue // zero row: BM25-only, never embedded
			}
			// Title/unit words ride every chunk (BM25 only joins
			// them to a unit's first chunk), so a heavy book's
			// middle chapters still answer to its title.
			texts = append(texts, doc.Title+" "+ch.UnitTitle+" "+ch.Text)
			rows = append(rows, i)
		}
		if len(texts) == 0 {
			continue
		}
		embedded, err := emb.Embed(texts)
		if err != nil {
			return stats, err
		}
		for j, row := range rows {
			copy(vecs[row*SemanticDim:(row+1)*SemanticDim], semsearch.Quantize(embedded[j]))
			stats.Indexed++
		}
	}
	lib.semVecs = vecs
	if lib.semanticPath != "" {
		if n, err := saveSemantic(lib.semanticPath, fp, vecs); err == nil {
			stats.Bytes = n
		}
		// A save failure is not fatal: search works from RAM and
		// the next process rebuilds. Bytes=0 declares it.
	}
	lib.semStats = stats
	return stats, nil
}

func isZeroRow(row []int8) bool {
	for _, v := range row {
		if v != 0 {
			return false
		}
	}
	return true
}

// saveSemantic writes magic|dim|count|fingerprint|int8 rows,
// atomically at 0600 (derived from the owner's documents).
func saveSemantic(path string, fp [sha256.Size]byte, vecs []int8) (int, error) {
	var buf bytes.Buffer
	buf.WriteString(semanticMagic)
	_ = binary.Write(&buf, binary.LittleEndian, uint16(SemanticDim))
	_ = binary.Write(&buf, binary.LittleEndian, uint32(len(vecs)/SemanticDim))
	buf.Write(fp[:])
	for _, v := range vecs {
		buf.WriteByte(byte(v))
	}
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return 0, err
	}
	tmp, err := os.CreateTemp(dir, ".chase-semantic-*.tmp")
	if err != nil {
		return 0, err
	}
	tmpName := tmp.Name()
	defer os.Remove(tmpName)
	if err := tmp.Chmod(0o600); err != nil {
		tmp.Close()
		return 0, err
	}
	if _, err := tmp.Write(buf.Bytes()); err != nil {
		tmp.Close()
		return 0, err
	}
	if err := tmp.Sync(); err != nil {
		tmp.Close()
		return 0, err
	}
	if err := tmp.Close(); err != nil {
		return 0, err
	}
	if err := os.Rename(tmpName, path); err != nil {
		return 0, err
	}
	syncDir(dir)
	return buf.Len(), nil
}

// loadSemantic trusts the sidecar only when magic, dim, chunk count
// and the chunk-text fingerprint all match this library exactly.
func loadSemantic(path string, fp [sha256.Size]byte, wantChunks int) ([]int8, int, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, 0, err
	}
	header := len(semanticMagic) + 2 + 4 + sha256.Size
	if len(data) < header || string(data[:len(semanticMagic)]) != semanticMagic {
		return nil, 0, fmt.Errorf("library: sidecar semántico ilegible")
	}
	off := len(semanticMagic)
	dim := int(binary.LittleEndian.Uint16(data[off:]))
	count := int(binary.LittleEndian.Uint32(data[off+2:]))
	if dim != SemanticDim || count != wantChunks {
		return nil, 0, fmt.Errorf("library: sidecar semántico de otra biblioteca")
	}
	if !bytes.Equal(data[off+6:header], fp[:]) {
		return nil, 0, fmt.Errorf("library: sidecar semántico vencido (huella distinta)")
	}
	body := data[header:]
	if len(body) != count*SemanticDim {
		return nil, 0, fmt.Errorf("library: sidecar semántico truncado")
	}
	vecs := make([]int8, len(body))
	for i, b := range body {
		vecs[i] = int8(b)
	}
	return vecs, len(data), nil
}

// SearchHybrid fuses BM25 with the local semantic ranking (RRF).
// Synonym/concept questions find chapters BM25 alone misses; exact
// terms keep their BM25 strength. topK/maxPerDocument behave as in
// SearchDiverse. Score is the fused RRF score. With no semantic
// signal (empty query, no chunks) it degrades to plain BM25.
func (lib *Library) SearchHybrid(query string, topK, maxPerDocument int) []Hit {
	if lib == nil || strings.TrimSpace(query) == "" {
		return nil
	}
	if topK <= 0 {
		topK = 5
	}
	if topK > 50 {
		topK = 50
	}
	if maxPerDocument <= 0 {
		maxPerDocument = 2
	}
	pool := topK * 8
	if pool < 40 {
		pool = 40
	}
	bm25 := lib.search(query, pool, 0) // no per-doc cap inside the pool

	lib.mu.Lock()
	stats, err := lib.ensureSemanticLocked()
	flat := lib.flatChunksLocked()
	vecs := lib.semVecs
	lib.mu.Unlock()
	if err != nil || stats.Indexed == 0 || len(vecs) == 0 {
		return diverseCap(bm25, topK, maxPerDocument)
	}
	emb := semsearch.Hashing{Dimension: SemanticDim}
	q, err := emb.Embed([]string{query})
	if err != nil || len(q) != 1 {
		return diverseCap(bm25, topK, maxPerDocument)
	}
	type scored struct {
		flat  int
		score float64
	}
	var sem []scored
	for i := range flat {
		s := semsearch.DotQuantized(q[0], vecs[i*SemanticDim:(i+1)*SemanticDim])
		if s > 0.15 { // relevance gate: hashing noise is not a hit
			sem = append(sem, scored{i, s})
		}
	}
	if len(sem) == 0 {
		return diverseCap(bm25, topK, maxPerDocument)
	}
	sort.SliceStable(sem, func(i, j int) bool { return sem[i].score > sem[j].score })
	// Relative gate: hashing collisions far below the best match
	// are noise, not a second hit (abonado must not drag in an
	// unrelated banana chapter just because the library is small).
	if len(sem) > 0 {
		floor := sem[0].score * 0.45
		kept := sem[:0]
		for _, x := range sem {
			if x.score >= floor {
				kept = append(kept, x)
			}
		}
		sem = kept
	}
	if len(sem) > pool {
		sem = sem[:pool]
	}

	// Fuse by stable chunk id (doc SHA + chunk index), then rebuild
	// hits with citations from the library itself.
	idOf := func(docID string, chunk int) string { return docID + "|" + strconv.Itoa(chunk) }
	bmIDs := make([]string, 0, len(bm25))
	byID := map[string]Hit{}
	for _, h := range bm25 {
		id := idOf(h.DocumentID, h.ChunkIndex)
		bmIDs = append(bmIDs, id)
		byID[id] = h
	}
	semIDs := make([]string, 0, len(sem))
	terms := queryTerms(query)
	lib.mu.Lock()
	for _, s := range sem {
		fc := flat[s.flat]
		doc := lib.Documents[fc.doc]
		id := idOf(doc.ID, doc.Chunks[fc.chunk].Index)
		semIDs = append(semIDs, id)
		if _, ok := byID[id]; !ok {
			byID[id] = lib.makeHitLocked(fc, s.score, terms)
		}
	}
	lib.mu.Unlock()
	// Semantic side weighs slightly more: it is the one that can
	// surface a synonym chapter BM25 ranked nowhere.
	fused, err := semsearch.RRFFuse([][]string{bmIDs, semIDs}, []float64{1, 1.2}, 60)
	if err != nil {
		return diverseCap(bm25, topK, maxPerDocument)
	}
	// RRF score for display/order verification: recompute per id.
	rrf := map[string]float64{}
	for rank, id := range bmIDs {
		rrf[id] += 1.0 / float64(60+rank+1)
	}
	for rank, id := range semIDs {
		rrf[id] += 1.2 / float64(60+rank+1)
	}
	var hits []Hit
	perDoc := map[string]int{}
	for _, id := range fused {
		if len(hits) >= topK {
			break
		}
		h := byID[id]
		if perDoc[h.DocumentID] >= maxPerDocument {
			continue
		}
		perDoc[h.DocumentID]++
		h.Score = rrf[id]
		hits = append(hits, h)
	}
	return hits
}

func diverseCap(hits []Hit, topK, maxPerDocument int) []Hit {
	var out []Hit
	perDoc := map[string]int{}
	for _, h := range hits {
		if len(out) >= topK {
			break
		}
		if perDoc[h.DocumentID] >= maxPerDocument {
			continue
		}
		perDoc[h.DocumentID]++
		out = append(out, h)
	}
	return out
}
