package pdfread

import (
	"math"
	"sort"
	"strings"
	"unicode"
)

// Chunk is one piece of page text, small enough to hand to a model.
// Page is 1-based so answers can cite "página N"; Index is the global
// chunk order in the document.
type Chunk struct {
	Page  int
	Index int
	Text  string
}

// Hit is one SearchChunks result. Only chunks with Score > 0 are
// returned: irrelevant chunks never reach the model.
type Hit struct {
	Chunk Chunk
	Score float64
}

// DefaultChunkRunes is the chunk size Document.Search uses.
const DefaultChunkRunes = 1200

// Chunks splits every page into chunks of at most maxRunes runes
// (DefaultChunkRunes when maxRunes <= 0), preferring paragraph and
// sentence boundaries. Empty (e.g. scanned) pages produce no chunks.
func (d *Document) Chunks(maxRunes int) []Chunk {
	if maxRunes <= 0 {
		maxRunes = DefaultChunkRunes
	}
	var out []Chunk
	for p, page := range cleanRepeatedLines(d.pages) {
		for _, piece := range splitPage(page, maxRunes) {
			out = append(out, Chunk{Page: p + 1, Index: len(out), Text: piece})
		}
	}
	return out
}

func splitPage(page string, maxRunes int) []string {
	page = strings.TrimSpace(page)
	if page == "" {
		return nil
	}
	var out []string
	var cur strings.Builder
	curRunes := 0
	flush := func() {
		if s := strings.TrimSpace(cur.String()); s != "" {
			out = append(out, s)
		}
		cur.Reset()
		curRunes = 0
	}
	for _, para := range strings.Split(page, "\n") {
		para = strings.TrimSpace(para)
		if para == "" {
			continue
		}
		for _, piece := range splitLong(para, maxRunes) {
			n := len([]rune(piece))
			if curRunes > 0 && curRunes+1+n > maxRunes {
				flush()
			}
			if curRunes > 0 {
				cur.WriteByte('\n')
				curRunes++
			}
			cur.WriteString(piece)
			curRunes += n
		}
	}
	flush()
	return out
}

// splitLong breaks one paragraph into pieces of at most maxRunes,
// preferring the last sentence/space boundary past 60% of the budget.
func splitLong(s string, maxRunes int) []string {
	var out []string
	for len([]rune(s)) > maxRunes {
		r := []rune(s)
		cut := maxRunes
		floor := maxRunes * 3 / 5
		for k := maxRunes - 1; k >= floor; k-- {
			if r[k] == '.' || r[k] == ';' || r[k] == ' ' {
				cut = k + 1
				break
			}
		}
		out = append(out, strings.TrimSpace(string(r[:cut])))
		s = strings.TrimSpace(string(r[cut:]))
	}
	if s != "" {
		out = append(out, s)
	}
	return out
}

// Search is the one-call path: chunk the document at the default size
// and BM25-rank the chunks against query. topK <= 0 means 5.
func (d *Document) Search(query string, topK int) []Hit {
	return SearchChunks(d.Chunks(0), query, topK)
}

// SearchChunks ranks chunks against query with plain BM25
// (k1=1.2, b=0.75), accent-insensitively, and returns only the
// relevant ones (score > 0), best first, at most topK (default 5,
// capped at 50). A query with no matching term returns nil, so the
// caller can honestly say "eso no está en el PDF" with 0 tokens.
func SearchChunks(chunks []Chunk, query string, topK int) []Hit {
	if topK <= 0 {
		topK = 5
	}
	if topK > 50 {
		topK = 50
	}
	terms := queryTerms(query)
	if len(chunks) == 0 || len(terms) == 0 {
		return nil
	}
	docs := make([][]string, len(chunks))
	df := map[string]int{}
	totalLen := 0
	for i, c := range chunks {
		docs[i] = tokenize(c.Text)
		totalLen += len(docs[i])
		seen := map[string]bool{}
		for _, t := range docs[i] {
			if !seen[t] {
				seen[t] = true
				df[t]++
			}
		}
	}
	avgLen := float64(totalLen) / float64(len(chunks))
	if avgLen == 0 {
		return nil
	}
	const k1, b = 1.2, 0.75
	n := float64(len(chunks))
	var hits []Hit
	for i, doc := range docs {
		if len(doc) == 0 {
			continue
		}
		tf := map[string]int{}
		for _, t := range doc {
			tf[t]++
		}
		score := 0.0
		for _, term := range terms {
			f := float64(tf[term])
			if f == 0 {
				continue
			}
			d := float64(df[term])
			idf := math.Log(1 + (n-d+0.5)/(d+0.5))
			denom := f + k1*(1-b+b*float64(len(doc))/avgLen)
			score += idf * f * (k1 + 1) / denom
		}
		if score > 0 {
			hits = append(hits, Hit{Chunk: chunks[i], Score: score})
		}
	}
	sort.SliceStable(hits, func(i, j int) bool {
		if hits[i].Score != hits[j].Score {
			return hits[i].Score > hits[j].Score
		}
		if hits[i].Chunk.Page != hits[j].Chunk.Page {
			return hits[i].Chunk.Page < hits[j].Chunk.Page
		}
		return hits[i].Chunk.Index < hits[j].Chunk.Index
	})
	if len(hits) > topK {
		hits = hits[:topK]
	}
	return hits
}

var accentFold = strings.NewReplacer(
	"á", "a", "é", "e", "í", "i", "ó", "o", "ú", "u",
	"ü", "u", "ñ", "n", "à", "a", "è", "e", "ì", "i",
	"ò", "o", "ù", "u", "â", "a", "ê", "e", "î", "i",
	"ô", "o", "û", "u", "ä", "a", "ë", "e", "ï", "i", "ö", "o",
)

func tokenize(s string) []string {
	s = accentFold.Replace(strings.ToLower(s))
	return strings.FieldsFunc(s, func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsDigit(r)
	})
}

var stopwords = map[string]bool{
	// Spanish
	"de": true, "la": true, "el": true, "en": true, "y": true, "a": true,
	"los": true, "del": true, "las": true, "un": true, "una": true,
	"con": true, "por": true, "para": true, "que": true, "es": true,
	"se": true, "su": true, "al": true, "lo": true, "como": true,
	"mas": true, "o": true, "pero": true, "sus": true, "le": true,
	"ya": true, "este": true, "esta": true, "esto": true, "son": true,
	// English
	"the": true, "of": true, "and": true, "to": true, "in": true,
	"is": true, "for": true, "on": true, "with": true, "as": true,
	"by": true, "an": true, "be": true, "are": true, "or": true,
}

func queryTerms(query string) []string {
	all := tokenize(query)
	var kept []string
	seen := map[string]bool{}
	for _, t := range all {
		if stopwords[t] || seen[t] {
			continue
		}
		seen[t] = true
		kept = append(kept, t)
	}
	if len(kept) == 0 { // query was all stopwords: search them anyway
		for _, t := range all {
			if !seen[t] {
				seen[t] = true
				kept = append(kept, t)
			}
		}
	}
	return kept
}
