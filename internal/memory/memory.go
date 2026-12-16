// Package memory implements the cerebro model: memory lives in plain
// Markdown files (an index under 10 KB, topic files, daily notes, a
// handoff and a letter), never in the prompt. Retrieval returns only
// the few snippets that match the question, capped by a byte budget.
// The whole history is never sent to the model.
//
// Ranking is hybrid, integrating Lucas Mateo Tabares Franco's own
// turbovec-companion design (see internal/semsearch/turbovec.go):
// BM25 (exact words, entity names) fused by reciprocal-rank fusion
// with a local concept-hashing ranking served from a 4-bit packed
// TurboIndex (oversample x4 + exact rerank), 0 tokens, nothing
// leaves the machine. Neither side replaces the other — that is
// the companion's measured result (RRF P@10 0.5043 vs 0.38/0.36
// alone). A question about "abonado" now finds the paragraph that
// only says "fertilizacion", which BM25 alone missed. Secret-
// looking paragraphs are never embedded (BM25 only), and a
// semantic-only hit must clear a cosine floor, so an unrelated
// question still gets no memory instead of contamination.
package memory

import (
	"fmt"
	"io"
	"math"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
	"unicode"

	"github.com/iglm/chase/internal/semsearch"
)

// MaxFileBytes caps how much of one .md file Load reads. The index
// is small by design; a runaway backup or export must not balloon
// the index (and every Search) — the head of the file still loads.
const MaxFileBytes = 256 << 10

// Doc is one memory file split into paragraphs.
type Doc struct {
	Path string
	Text string
}

// Snippet is a ranked paragraph with its source.
type Snippet struct {
	Path  string
	Text  string
	Score float64
}

// SemanticDim is the hashing dimension for cerebro paragraphs:
// 384 like the companion catalog index, 192 packed bytes/paragraph
// at 4-bit instead of 1536 as float32.
const SemanticDim = 384

// SemanticFloor is the cosine a semantic-only hit (no BM25 match)
// must clear to enter memory context.
const SemanticFloor = 0.25

// Store indexes a cerebro directory.
type Store struct {
	docs []Doc
	df   map[string]int // document frequency per term
	now  func() time.Time
	// turbo is the packed 4-bit index over paragraph embeddings;
	// nil when the cerebro is empty. semRejected counts secret-
	// looking paragraphs kept out of the index (BM25 only).
	turbo       *semsearch.TurboIndex
	semRejected int
}

func (s *Store) clock() time.Time {
	if s.now != nil {
		return s.now()
	}
	return time.Now()
}

// dailyDate parses the date of a daily note from its file name
// (YYYY-MM-DD.md, optionally followed by -suffix). The name is the
// source of truth: file mtimes lie after copies and syncs.
func dailyDate(rel string) (time.Time, bool) {
	name := strings.TrimSuffix(filepath.Base(rel), ".md")
	if len(name) > 10 {
		if name[10] != '-' && name[10] != '_' {
			return time.Time{}, false
		}
		name = name[:10]
	}
	t, err := time.Parse("2006-01-02", name)
	return t, err == nil
}

// weightFor ranks by kind and freshness on top of BM25: the index
// (MEMORY.md/INDEX.md) and curated topic files outrank daily notes,
// and dailies decay with age, so an old diary entry never beats the
// consolidated memory on equal textual relevance. Weights stay
// within ~2.5x so a strongly matching old note can still surface.
func weightFor(rel string, now time.Time) float64 {
	base := strings.ToLower(filepath.Base(rel))
	switch base {
	case "memory.md", "index.md":
		return 1.5
	case "letter_to_future.md":
		return 1.3
	}
	if strings.HasPrefix(base, "handoff") {
		return 1.3
	}
	for _, seg := range strings.Split(filepath.ToSlash(rel), "/") {
		if seg == "topics" || seg == "temas" {
			return 1.35
		}
	}
	if date, ok := dailyDate(rel); ok {
		age := now.Sub(date).Hours() / 24
		switch {
		case age <= 7:
			return 1.15
		case age <= 30:
			return 1.0
		case age <= 90:
			return 0.85
		case age <= 365:
			return 0.7
		default:
			return 0.6
		}
	}
	return 1.0
}

var accentFold = strings.NewReplacer("á", "a", "é", "e", "í", "i", "ó", "o", "ú", "u", "ü", "u", "ñ", "n")

func tokenize(s string) []string {
	return strings.FieldsFunc(accentFold.Replace(strings.ToLower(s)), func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsNumber(r)
	})
}

// stopwords carry no topic: a question made only of these ("hola,
// ¿cómo estás?") must return no memory at all instead of dragging
// irrelevant snippets into the prompt — that contamination was a
// real bad-experience bug.
var stopwords = map[string]bool{
	"a": true, "al": true, "algo": true, "como": true, "con": true,
	"cual": true, "cuales": true, "cuando": true, "de": true, "del": true,
	"donde": true, "el": true, "en": true, "eres": true, "es": true,
	"esta": true, "estas": true, "esto": true, "gracias": true,
	"hola": true, "la": true, "las": true, "lo": true, "los": true,
	"me": true, "mi": true, "para": true, "por": true, "que": true,
	"quien": true, "se": true, "si": true, "sin": true, "su": true,
	"te": true, "tu": true, "un": true, "una": true, "y": true,
	"ya": true, "yo": true,
	"am": true, "an": true, "and": true, "are": true, "do": true,
	"for": true, "hello": true, "hi": true, "how": true, "i": true,
	"in": true, "is": true, "it": true, "my": true,
	"of": true, "on": true, "the": true, "to": true, "what": true,
	"when": true, "where": true, "which": true, "who": true,
	"with": true, "you": true, "your": true,
}

// queryTerms dedupes and drops stopwords/short tokens.
func queryTerms(query string) []string {
	seen := map[string]bool{}
	var out []string
	for _, t := range tokenize(query) {
		if len(t) < 3 || stopwords[t] || seen[t] {
			continue
		}
		seen[t] = true
		out = append(out, t)
	}
	return out
}

// Load walks dir for .md files. Index files (MEMORY.md, INDEX.md) are
// loaded too: they are small by design and point to the detail.
// Each file contributes at most MaxFileBytes.
func Load(dir string) (*Store, error) {
	s := &Store{df: map[string]int{}}
	err := filepath.WalkDir(dir, func(path string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(strings.ToLower(path), ".md") {
			return err
		}
		b, err := readCapped(path)
		if err != nil {
			return nil // unreadable file: skip, never crash the agent
		}
		rel, _ := filepath.Rel(dir, path)
		for _, para := range strings.Split(string(b), "\n\n") {
			para = strings.TrimSpace(para)
			if len(para) < 20 {
				continue
			}
			s.docs = append(s.docs, Doc{Path: rel, Text: para})
			seen := map[string]bool{}
			for _, t := range tokenize(para) {
				if !seen[t] {
					s.df[t]++
					seen[t] = true
				}
			}
		}
		return nil
	})
	if err != nil {
		return s, err
	}
	s.buildTurbo()
	return s, nil
}

// buildTurbo embeds paragraphs with the local concept hashing and
// packs them into the TurboIndex. Failure degrades to BM25-only,
// never to a broken agent.
func (s *Store) buildTurbo() {
	if len(s.docs) == 0 {
		return
	}
	emb := semsearch.Hashing{Dimension: SemanticDim}
	var ids []string
	var texts []string
	for i, d := range s.docs {
		if semsearch.LooksSecret(d.Text) {
			s.semRejected++
			continue
		}
		ids = append(ids, fmt.Sprint(i))
		texts = append(texts, d.Text)
	}
	if len(ids) == 0 {
		return
	}
	vecs, err := emb.Embed(texts)
	if err != nil {
		return
	}
	idx, err := semsearch.NewTurboIndex(SemanticDim, 4)
	if err != nil || idx.Add(ids, vecs) != nil {
		return
	}
	s.turbo = idx
}

func readCapped(path string) ([]byte, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	return io.ReadAll(io.LimitReader(f, MaxFileBytes))
}

// Search returns the best snippets for query within maxBytes total.
// Hybrid turbovec-companion ranking: BM25 (k1=1.2, b=0.75) and the
// packed TurboIndex semantic ranking, fused by weighted RRF
// (1 / 1.2, as in the library), then multiplied by the
// kind/freshness weight of each file (weightFor).
func (s *Store) Search(query string, maxBytes int) []Snippet {
	if s == nil {
		return nil // nil store must never panic an open question
	}
	terms := queryTerms(query)
	if len(terms) == 0 || len(s.docs) == 0 {
		return nil
	}
	avgLen := 0.0
	lens := make([]int, len(s.docs))
	for i, d := range s.docs {
		lens[i] = len(tokenize(d.Text))
		avgLen += float64(lens[i])
	}
	avgLen /= float64(len(s.docs))

	bm := map[int]float64{}
	for i, d := range s.docs {
		tf := map[string]int{}
		for _, t := range tokenize(d.Text) {
			tf[t]++
		}
		score := 0.0
		for _, term := range terms {
			f := float64(tf[term])
			if f == 0 {
				continue
			}
			idf := math.Log(1 + (float64(len(s.docs))-float64(s.df[term])+0.5)/(float64(s.df[term])+0.5))
			score += idf * f * 2.2 / (f + 1.2*(0.25+0.75*float64(lens[i])/avgLen))
		}
		if score > 0 {
			bm[i] = score
		}
	}

	// Semantic side: concept hashing through the packed index.
	// Only hits clearing SemanticFloor may enter on semantics
	// alone; BM25 hits keep their place regardless.
	sem := map[int]float64{}
	if s.turbo != nil {
		emb := semsearch.Hashing{Dimension: SemanticDim}
		if q, err := emb.Embed([]string{query}); err == nil && len(q) == 1 {
			pool := 50
			if pool > len(s.docs) {
				pool = len(s.docs)
			}
			if hits, err := s.turbo.Search(q[0], pool, nil); err == nil {
				for _, h := range hits {
					var i int
					if _, err := fmt.Sscan(h.ID, &i); err == nil && h.Score >= SemanticFloor {
						sem[i] = h.Score
					}
				}
			}
		}
	}
	if len(bm) == 0 && len(sem) == 0 {
		return nil
	}

	rankIDs := func(scores map[int]float64) []string {
		idx := make([]int, 0, len(scores))
		for i := range scores {
			idx = append(idx, i)
		}
		sort.Slice(idx, func(a, b int) bool {
			if scores[idx[a]] != scores[idx[b]] {
				return scores[idx[a]] > scores[idx[b]]
			}
			return idx[a] < idx[b]
		})
		if len(idx) > 50 {
			idx = idx[:50]
		}
		out := make([]string, len(idx))
		for j, i := range idx {
			out[j] = fmt.Sprint(i)
		}
		return out
	}
	fused, err := semsearch.RRFFuse([][]string{rankIDs(bm), rankIDs(sem)}, []float64{1, 1.2}, 60)
	if err != nil {
		return nil
	}
	// Fused score per doc, recomputed for the weight multiplier.
	fusedScore := map[int]float64{}
	for rank, id := range fused {
		var i int
		if _, err := fmt.Sscan(id, &i); err == nil {
			fusedScore[i] = 1.0 / float64(61+rank)
		}
	}
	var out []Snippet
	for _, id := range fused {
		var i int
		if _, err := fmt.Sscan(id, &i); err != nil {
			continue
		}
		d := s.docs[i]
		out = append(out, Snippet{Path: d.Path, Text: d.Text,
			Score: fusedScore[i] * weightFor(d.Path, s.clock()) * 100})
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Score != out[j].Score {
			return out[i].Score > out[j].Score
		}
		return out[i].Path < out[j].Path // deterministic ties
	})
	// Relevance gate: weak matches are contamination, not context.
	if len(out) > 0 {
		floor := out[0].Score * 0.35
		kept := out[:0]
		for _, sn := range out {
			if sn.Score >= floor {
				kept = append(kept, sn)
			}
		}
		out = kept
	}

	// Cap by bytes: relevance first, budget always.
	var capped []Snippet
	used := 0
	for _, sn := range out {
		if used+len(sn.Text) > maxBytes {
			continue
		}
		used += len(sn.Text)
		capped = append(capped, sn)
		if len(capped) >= 6 {
			break
		}
	}
	return capped
}

// Stats reports index size for the status command.
func (s *Store) Stats() (paragraphs int, terms int) {
	return len(s.docs), len(s.df)
}

// HybridStats reports the turbovec-companion index behind Search:
// paragraphs packed at 4-bit, secret-looking ones kept out, and
// packed vs float32 bytes — the size win, as a number for status.
func (s *Store) HybridStats() (indexed, rejectedSecret, packedBytes, float32Bytes int) {
	if s == nil || s.turbo == nil {
		return 0, 0, 0, 0
	}
	return s.turbo.Len(), s.semRejected, s.turbo.Bytes(), s.turbo.Float32Bytes()
}
