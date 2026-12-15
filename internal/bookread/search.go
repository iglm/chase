package bookread

import (
	"fmt"
	"math"
	"sort"
	"strings"
	"unicode"
)

// BM25 search over chapter chunks, accent-insensitive, so only the
// chunks relevant to a question ever need to reach a model. Every
// hit carries a ready-to-quote Citation (book, chapter/page and a
// snippet centred on the first matching term).

// Chunk is one piece of chapter text, small enough to hand to a
// model. Chapter is 1-based (PDF: the page number).
type Chunk struct {
	Chapter      int    `json:"chapter"`
	ChapterTitle string `json:"chapter_title"`
	Index        int    `json:"index"` // global chunk order in the book
	Text         string `json:"text"`
}

// Hit is one Search result. Only chunks with Score > 0 are returned.
type Hit struct {
	Chunk     Chunk
	Score     float64
	BookTitle string
	Citation  string // «Título», cap. 3 «Nombre»: "…snippet…"
}

// Chunks splits every chapter into chunks of at most the configured
// size (Limits.ChunkRunes, default 1200), preferring paragraph and
// sentence boundaries. Empty chapters produce no chunks.
func (b *Book) Chunks() []Chunk {
	maxRunes := b.chunkRunes
	if maxRunes <= 0 {
		maxRunes = DefaultLimits().ChunkRunes
	}
	var out []Chunk
	for _, c := range b.Chapters {
		for _, piece := range splitChapterText(c.Text, maxRunes) {
			out = append(out, Chunk{
				Chapter:      c.Index,
				ChapterTitle: c.Title,
				Index:        len(out),
				Text:         piece,
			})
		}
	}
	return out
}

func splitChapterText(text string, maxRunes int) []string {
	text = strings.TrimSpace(text)
	if text == "" {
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
	for _, para := range strings.Split(text, "\n") {
		para = strings.TrimSpace(para)
		if para == "" {
			continue
		}
		for _, piece := range splitLongText(para, maxRunes) {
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

// splitLongText breaks one paragraph into pieces of at most
// maxRunes, preferring the last sentence/space boundary past 60% of
// the budget.
func splitLongText(s string, maxRunes int) []string {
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

// Search BM25-ranks the book's chunks against query. topK <= 0 means
// 5, capped at 50. A query with no matching term returns nil, so the
// caller can honestly say "eso no está en el libro" with 0 tokens.
func (b *Book) Search(query string, topK int) []Hit {
	return searchChunks(b.Chunks(), query, topK, b.Title, b.Format)
}

// searchChunks is the shared BM25 core (k1=1.2, b=0.75).
func searchChunks(chunks []Chunk, query string, topK int, bookTitle, format string) []Hit {
	terms := queryTerms(query)
	if len(chunks) == 0 || len(terms) == 0 {
		return nil
	}
	docs := make([]map[string]int, len(chunks))
	docLens := make([]int, len(chunks))
	df := map[string]int{}
	totalLen := 0
	for i, c := range chunks {
		tokens := tokenize(c.Text)
		docLens[i] = len(tokens)
		totalLen += len(tokens)
		tf := map[string]int{}
		for _, t := range tokens {
			tf[t]++
		}
		docs[i] = tf
		for t := range tf {
			df[t]++
		}
	}
	if totalLen == 0 {
		return nil
	}
	avgLen := float64(totalLen) / float64(len(chunks))
	scores := map[int]float64{}
	for i, tf := range docs {
		for _, term := range terms {
			f := tf[term]
			if f == 0 {
				continue
			}
			scores[i] += bm25Term(f, df[term], len(chunks), docLens[i], avgLen)
		}
	}
	return rankHits(chunks, scores, terms, topK, bookTitle, format)
}

func bm25Term(tf, df, nDocs, docLen int, avgLen float64) float64 {
	const k1, b = 1.2, 0.75
	n := float64(nDocs)
	d := float64(df)
	idf := math.Log(1 + (n-d+0.5)/(d+0.5))
	f := float64(tf)
	denom := f + k1*(1-b+b*float64(docLen)/avgLen)
	return idf * f * (k1 + 1) / denom
}

func rankHits(chunks []Chunk, scores map[int]float64, terms []string, topK int, bookTitle, format string) []Hit {
	if topK <= 0 {
		topK = 5
	}
	if topK > 50 {
		topK = 50
	}
	var hits []Hit
	for i, score := range scores {
		if score <= 0 || i < 0 || i >= len(chunks) {
			continue
		}
		hits = append(hits, Hit{Chunk: chunks[i], Score: score, BookTitle: bookTitle})
	}
	sort.SliceStable(hits, func(i, j int) bool {
		if hits[i].Score != hits[j].Score {
			return hits[i].Score > hits[j].Score
		}
		if hits[i].Chunk.Chapter != hits[j].Chunk.Chapter {
			return hits[i].Chunk.Chapter < hits[j].Chunk.Chapter
		}
		return hits[i].Chunk.Index < hits[j].Chunk.Index
	})
	if len(hits) > topK {
		hits = hits[:topK]
	}
	for i := range hits {
		hits[i].Citation = citation(bookTitle, format, hits[i].Chunk, terms)
	}
	return hits
}

// citation renders «Libro», cap. 3 «Título del capítulo»: "…snippet…"
// (PDF: «Libro», p. 12: "…"). The snippet is centred on the first
// matching term when it can be located, else the chunk opening.
func citation(bookTitle, format string, chunk Chunk, terms []string) string {
	if bookTitle == "" {
		bookTitle = "sin título"
	}
	var where string
	if format == "pdf" {
		where = fmt.Sprintf("p. %d", chunk.Chapter)
	} else if chunk.ChapterTitle != "" {
		where = fmt.Sprintf("cap. %d «%s»", chunk.Chapter, chunk.ChapterTitle)
	} else {
		where = fmt.Sprintf("cap. %d", chunk.Chapter)
	}
	return fmt.Sprintf("«%s», %s: %q", bookTitle, where, snippet(chunk.Text, terms, 200))
}

func snippet(text string, terms []string, maxRunes int) string {
	flat := strings.Join(strings.Fields(text), " ")
	runes := []rune(flat)
	if len(runes) <= maxRunes {
		return flat
	}
	folded := []rune(foldText(flat))
	start := 0
	for _, term := range terms {
		if idx := indexRunes(folded, []rune(term)); idx >= 0 {
			start = idx - maxRunes/3
			break
		}
	}
	if start < 0 {
		start = 0
	}
	if start+maxRunes > len(runes) {
		start = len(runes) - maxRunes
	}
	out := string(runes[start : start+maxRunes])
	if start > 0 {
		out = "…" + out
	}
	if start+maxRunes < len(runes) {
		out += "…"
	}
	return out
}

func indexRunes(haystack, needle []rune) int {
	if len(needle) == 0 || len(needle) > len(haystack) {
		return -1
	}
	for i := 0; i+len(needle) <= len(haystack); i++ {
		match := true
		for j := range needle {
			if haystack[i+j] != needle[j] {
				match = false
				break
			}
		}
		if match {
			return i
		}
	}
	return -1
}

// foldText lowercases and strips accents rune-for-rune (á->a, ñ->n),
// preserving rune count so offsets stay valid for snippets.
// Combining marks are dropped by tokenize, not here.
func foldText(s string) string {
	var b strings.Builder
	b.Grow(len(s))
	for _, r := range strings.ToLower(s) {
		b.WriteRune(foldRune(r))
	}
	return b.String()
}

func foldRune(r rune) rune {
	switch r {
	case 'á', 'à', 'ä', 'â', 'ã', 'å':
		return 'a'
	case 'é', 'è', 'ë', 'ê':
		return 'e'
	case 'í', 'ì', 'ï', 'î':
		return 'i'
	case 'ó', 'ò', 'ö', 'ô', 'õ':
		return 'o'
	case 'ú', 'ù', 'ü', 'û':
		return 'u'
	case 'ñ':
		return 'n'
	case 'ç':
		return 'c'
	case 'ý', 'ÿ':
		return 'y'
	default:
		return r
	}
}

func tokenize(s string) []string {
	folded := foldText(s)
	return strings.FieldsFunc(folded, func(r rune) bool {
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
