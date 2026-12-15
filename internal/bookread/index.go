package bookread

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"time"
)

// Persistent index: a book is parsed once, then searched from a JSON
// file holding chapter metadata, the BM25 chunks and an inverted
// index (term -> postings with term frequencies). The index is keyed
// by the SHA-256 of the source bytes: EnsureIndex reuses it only
// when the book file still hashes to the same digest, and rebuilds
// otherwise, so a replaced book never serves stale citations.

// IndexVersion is the on-disk schema version. LoadIndex rejects
// anything else; EnsureIndex treats a rejected index as stale and
// rebuilds it.
const IndexVersion = 1

// maxIndexBytes bounds LoadIndex so a corrupt/huge file cannot blow
// up memory. A full 8 MiB-text book indexes well under this.
const maxIndexBytes = 256 << 20

// ChapterMeta is chapter metadata without the body text (the text
// lives in Chunks, which is what search and citations need).
type ChapterMeta struct {
	Index int    `json:"index"`
	Title string `json:"title"`
	Href  string `json:"href,omitempty"`
	Words int    `json:"words"`
}

// Posting is one inverted-index entry: chunk number + term frequency.
type Posting struct {
	Chunk int `json:"chunk"`
	TF    int `json:"tf"`
}

// Index is the persistent, JSON-serialisable search index of a Book.
type Index struct {
	Version     int                  `json:"version"`
	SHA256      string               `json:"sha256"` // of the source book bytes
	Title       string               `json:"title"`
	Author      string               `json:"author,omitempty"`
	Format      string               `json:"format"`
	SourceName  string               `json:"source_name"`
	SizeBytes   int64                `json:"size_bytes"`
	IndexedAt   time.Time            `json:"indexed_at"`
	Chapters    []ChapterMeta        `json:"chapters"`
	TOC         []TOCEntry           `json:"toc,omitempty"`
	Quality     Quality              `json:"quality"`
	Chunks      []Chunk              `json:"chunks"`
	ChunkLens   []int                `json:"chunk_lens"` // tokens per chunk
	AvgChunkLen float64              `json:"avg_chunk_len"`
	Postings    map[string][]Posting `json:"postings"`
}

// BuildIndex builds the in-memory index for an extracted book.
func BuildIndex(b *Book) *Index {
	chunks := b.Chunks()
	ix := &Index{
		Version:    IndexVersion,
		SHA256:     b.SHA256,
		Title:      b.Title,
		Author:     b.Author,
		Format:     b.Format,
		SourceName: b.SourceName,
		SizeBytes:  b.SizeBytes,
		IndexedAt:  time.Now().UTC(),
		TOC:        b.TOC,
		Quality:    b.Quality,
		Chunks:     chunks,
		Postings:   map[string][]Posting{},
	}
	for _, c := range b.Chapters {
		ix.Chapters = append(ix.Chapters, ChapterMeta{
			Index: c.Index, Title: c.Title, Href: c.Href, Words: c.Words,
		})
	}
	totalLen := 0
	for i, chunk := range chunks {
		tokens := tokenize(chunk.Text)
		ix.ChunkLens = append(ix.ChunkLens, len(tokens))
		totalLen += len(tokens)
		tf := map[string]int{}
		for _, t := range tokens {
			tf[t]++
		}
		for term, f := range tf {
			ix.Postings[term] = append(ix.Postings[term], Posting{Chunk: i, TF: f})
		}
	}
	if len(chunks) > 0 {
		ix.AvgChunkLen = float64(totalLen) / float64(len(chunks))
	}
	return ix
}

// Search BM25-ranks the indexed chunks against query using only the
// postings of the query terms — the book file is never re-parsed.
// Same contract as Book.Search: nil when nothing matches.
func (ix *Index) Search(query string, topK int) []Hit {
	terms := queryTerms(query)
	if len(ix.Chunks) == 0 || len(terms) == 0 || ix.AvgChunkLen == 0 {
		return nil
	}
	scores := map[int]float64{}
	for _, term := range terms {
		postings := ix.Postings[term]
		for _, p := range postings {
			if p.Chunk < 0 || p.Chunk >= len(ix.Chunks) {
				continue
			}
			docLen := 0
			if p.Chunk < len(ix.ChunkLens) {
				docLen = ix.ChunkLens[p.Chunk]
			}
			scores[p.Chunk] += bm25Term(p.TF, len(postings), len(ix.Chunks), docLen, ix.AvgChunkLen)
		}
	}
	return rankHits(ix.Chunks, scores, terms, topK, ix.Title, ix.Format)
}

// Matches reports whether data is exactly the book this index was
// built from (SHA-256 equality).
func (ix *Index) Matches(data []byte) bool {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:]) == ix.SHA256
}

// MatchesFile is Matches over a file, hashed by streaming so the
// book is not loaded into memory just to check staleness.
func (ix *Index) MatchesFile(path string) (bool, error) {
	digest, err := hashFile(path)
	if err != nil {
		return false, err
	}
	return digest == ix.SHA256, nil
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

// Save writes the index as JSON atomically (temp file in the same
// directory + rename, mode 0600): a crash mid-write never leaves a
// half index behind. Parent directories are created.
func (ix *Index) Save(path string) error {
	data, err := json.Marshal(ix)
	if err != nil {
		return err
	}
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dir, ".bookread-index-*.tmp")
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
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmpName, path)
}

// LoadIndex reads and validates a saved index.
func LoadIndex(path string) (*Index, error) {
	data, err := readFileBounded(path, maxIndexBytes)
	if err != nil {
		return nil, err
	}
	var ix Index
	if err := json.Unmarshal(data, &ix); err != nil {
		return nil, fmt.Errorf("%w: índice JSON ilegible (%v)", ErrCorrupt, err)
	}
	if ix.Version != IndexVersion {
		return nil, fmt.Errorf("%w: índice versión %d, este lector usa la %d", ErrCorrupt, ix.Version, IndexVersion)
	}
	if len(ix.SHA256) != sha256.Size*2 {
		return nil, fmt.Errorf("%w: índice sin SHA-256 válido", ErrCorrupt)
	}
	if _, err := hex.DecodeString(ix.SHA256); err != nil {
		return nil, fmt.Errorf("%w: índice sin SHA-256 válido", ErrCorrupt)
	}
	return &ix, nil
}

// EnsureIndex returns a fresh index for bookPath, reusing the JSON
// index at indexPath when it exists and the book still hashes to the
// indexed SHA-256. rebuilt reports whether the book had to be parsed
// again (missing, corrupt or stale index). When saving fails, the
// built index is still returned with rebuilt=true and the save error,
// so the caller can search now and worry about persistence later.
func EnsureIndex(bookPath, indexPath string, opts ...Option) (ix *Index, rebuilt bool, err error) {
	if existing, loadErr := LoadIndex(indexPath); loadErr == nil {
		if match, hashErr := existing.MatchesFile(bookPath); hashErr == nil && match {
			return existing, false, nil
		} else if hashErr != nil {
			return nil, false, hashErr
		}
	}
	book, err := Open(bookPath, opts...)
	if err != nil {
		return nil, false, err
	}
	ix = BuildIndex(book)
	if saveErr := ix.Save(indexPath); saveErr != nil {
		return ix, true, fmt.Errorf("bookread: índice construido pero no se pudo guardar: %w", saveErr)
	}
	return ix, true, nil
}
