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

func tokenize(s string) []string {
	return strings.FieldsFunc(strings.ToLower(s), func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsNumber(r)
	})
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
	terms := tokenize(query)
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
