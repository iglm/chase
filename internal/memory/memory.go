// Package memory implements the cerebro model: memory lives in plain
// Markdown files (an index under 10 KB, topic files, daily notes, a
// handoff and a letter), never in the prompt. Retrieval returns only
// the few snippets that match the question, ranked with BM25, capped
// by a byte budget. The whole history is never sent to the model.
package memory

import (
	"math"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"unicode"
)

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

// Store indexes a cerebro directory.
type Store struct {
	docs []Doc
	df   map[string]int // document frequency per term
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
func Load(dir string) (*Store, error) {
	s := &Store{df: map[string]int{}}
	err := filepath.WalkDir(dir, func(path string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(strings.ToLower(path), ".md") {
			return err
		}
		b, err := os.ReadFile(path)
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
	return s, err
}

// Search returns the best snippets for query within maxBytes total.
// BM25 with k1=1.2, b=0.75 over paragraphs.
func (s *Store) Search(query string, maxBytes int) []Snippet {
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

	var out []Snippet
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
			out = append(out, Snippet{Path: d.Path, Text: d.Text, Score: score})
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Score > out[j].Score })
	// Relevance gate: weak matches are contamination, not context.
	// Keep only snippets scoring at least 35% of the best and above
	// an absolute floor, so an unrelated question gets no memory.
	if len(out) > 0 {
		floor := out[0].Score * 0.35
		if floor < 0.5 {
			floor = 0.5
		}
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
