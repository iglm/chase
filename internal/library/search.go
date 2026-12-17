package library

import (
	"fmt"

	"github.com/iglm/chase/internal/memory"
	"math"
	"sort"
	"strings"
	"unicode"
)

// BM25 over the chunks of every document at once (k1=1.2, b=0.75,
// the same core bookread uses per book), accent-insensitive, so only
// the chunks relevant to a question ever need to reach a model.
// Title/author/unit-title tokens join the first chunk of each unit,
// so searching a document by its title finds it even when the title
// words never appear in the body. Every hit carries a ready-to-quote
// Citation naming the file and the page / chapter / sheet.

const (
	bm25K1 = 1.2
	bm25B  = 0.75
)

// Hit is one Search result. Only chunks with Score > 0 are returned.
// Page is set for PDF hits, Chapter for chapter hits, Sheet and
// RowStart/RowEnd for spreadsheet hits; Unit/UnitTitle/UnitKind are
// always set. Paths lists every copy of the document (dedupe
// aliases); Path is the primary one the Citation names.
type Hit struct {
	DocumentID string
	Title      string
	Author     string
	Format     string
	Path       string
	Paths      []string
	Unit       int
	UnitTitle  string
	UnitKind   string
	Page       int
	Chapter    int
	Sheet      string
	RowStart   int
	RowEnd     int
	ChunkIndex int // within the document
	Score      float64
	Snippet    string
	Text       string // the whole chunk, for handing to a model
	Citation   string // «Título» (carpeta/archivo.pdf), p. 12: "…"
}

// Reindex rebuilds the in-memory BM25 postings from the documents'
// chunks. Scan and Load already call it; call it again only after
// mutating Documents by hand.
func (lib *Library) Reindex() {
	if lib == nil {
		return
	}
	lib.mu.Lock()
	defer lib.mu.Unlock()
	lib.buildIndexLocked()
	lib.semVecs = nil // documents may have changed; rebuild lazily
	lib.semStats = SemanticStats{}
}

func (lib *Library) buildIndexLocked() {
	lib.flat = lib.flat[:0]
	lib.postings = map[string][]posting{}
	lib.lens = lib.lens[:0]
	total := 0
	for di, doc := range lib.Documents {
		if doc == nil {
			continue
		}
		for ci, chunk := range doc.Chunks {
			if memory.LooksSecretText(chunk.Text) {
				// Secret chunk: no postings, so BM25 can never
				// return it toward a model (M-03). The flat
				// entry stays for index alignment.
				lib.flat = append(lib.flat, flatChunk{doc: di, chunk: ci})
				lib.lens = append(lib.lens, 0)
				continue
			}
			tokens := tokenize(chunk.Text)
			if chunk.IndexInUnit == 0 {
				// Title/author/unit words are searchable through the
				// unit's first chunk, once per unit, not per chunk.
				tokens = append(tokens, tokenize(doc.Title)...)
				tokens = append(tokens, tokenize(doc.Author)...)
				tokens = append(tokens, tokenize(chunk.UnitTitle)...)
			}
			flatIdx := len(lib.flat)
			lib.flat = append(lib.flat, flatChunk{doc: di, chunk: ci})
			lib.lens = append(lib.lens, len(tokens))
			total += len(tokens)
			tf := map[string]int{}
			for _, t := range tokens {
				tf[t]++
			}
			for term, f := range tf {
				lib.postings[term] = append(lib.postings[term], posting{flat: flatIdx, tf: f})
			}
		}
	}
	if len(lib.flat) > 0 {
		lib.avgLen = float64(total) / float64(len(lib.flat))
	} else {
		lib.avgLen = 0
	}
}

// ensureIndexLocked lazily builds postings for a Library assembled
// by hand (Scan/Load build eagerly).
func (lib *Library) ensureIndexLocked() {
	if lib.postings == nil {
		lib.buildIndexLocked()
	}
}

// Search BM25-ranks every chunk in the library against query across
// all documents. topK <= 0 means 5, capped at 50. A query with no
// matching term returns nil, so the caller can honestly say "eso no
// está en tu biblioteca" with 0 tokens.
func (lib *Library) Search(query string, topK int) []Hit {
	return lib.search(query, topK, 0)
}

// SearchDiverse is Search with a per-document cap (maxPerDocument
// <= 0 means 2), so one long book cannot crowd out the rest of the
// library when the hits are going into a model's context.
func (lib *Library) SearchDiverse(query string, topK, maxPerDocument int) []Hit {
	if maxPerDocument <= 0 {
		maxPerDocument = 2
	}
	return lib.search(query, topK, maxPerDocument)
}

func (lib *Library) search(query string, topK, maxPerDocument int) []Hit {
	if lib == nil {
		return nil
	}
	terms := queryTerms(query)
	if len(terms) == 0 {
		return nil
	}
	if topK <= 0 {
		topK = 5
	}
	if topK > 50 {
		topK = 50
	}
	lib.mu.Lock()
	defer lib.mu.Unlock()
	lib.ensureIndexLocked()
	if len(lib.flat) == 0 || lib.avgLen == 0 {
		return nil
	}
	scores := map[int]float64{}
	for _, term := range terms {
		postings := lib.postings[term]
		for _, p := range postings {
			scores[p.flat] += bm25Term(p.tf, len(postings), len(lib.flat), lib.lens[p.flat], lib.avgLen)
		}
	}
	type scored struct {
		flat  int
		score float64
	}
	ranked := make([]scored, 0, len(scores))
	for flatIdx, score := range scores {
		if score > 0 {
			ranked = append(ranked, scored{flatIdx, score})
		}
	}
	sort.SliceStable(ranked, func(i, j int) bool {
		if ranked[i].score != ranked[j].score {
			return ranked[i].score > ranked[j].score
		}
		a, b := lib.flat[ranked[i].flat], lib.flat[ranked[j].flat]
		da, db := lib.Documents[a.doc], lib.Documents[b.doc]
		if da.PrimaryPath() != db.PrimaryPath() {
			return da.PrimaryPath() < db.PrimaryPath()
		}
		ca, cb := da.Chunks[a.chunk], db.Chunks[b.chunk]
		if ca.Unit != cb.Unit {
			return ca.Unit < cb.Unit
		}
		return ca.Index < cb.Index
	})
	var hits []Hit
	perDoc := map[int]int{}
	for _, r := range ranked {
		if len(hits) >= topK {
			break
		}
		fc := lib.flat[r.flat]
		if maxPerDocument > 0 && perDoc[fc.doc] >= maxPerDocument {
			continue
		}
		perDoc[fc.doc]++
		hits = append(hits, lib.makeHitLocked(fc, r.score, terms))
	}
	return hits
}

func (lib *Library) makeHitLocked(fc flatChunk, score float64, terms []string) Hit {
	doc := lib.Documents[fc.doc]
	chunk := doc.Chunks[fc.chunk]
	hit := Hit{
		DocumentID: doc.ID,
		Title:      doc.Title,
		Author:     doc.Author,
		Format:     doc.Format,
		Path:       doc.PrimaryPath(),
		Paths:      doc.PathStrings(),
		Unit:       chunk.Unit,
		UnitTitle:  chunk.UnitTitle,
		UnitKind:   chunk.UnitKind,
		RowStart:   chunk.RowStart,
		RowEnd:     chunk.RowEnd,
		ChunkIndex: chunk.Index,
		Score:      score,
		Snippet:    snippet(chunk.Text, terms, 220),
		Text:       chunk.Text,
	}
	switch chunk.UnitKind {
	case UnitPage:
		hit.Page = chunk.Unit
	case UnitChapter:
		hit.Chapter = chunk.Unit
	case UnitSheet:
		hit.Sheet = chunk.UnitTitle
	}
	title := doc.Title
	if title == "" {
		title = "sin título"
	}
	hit.Citation = fmt.Sprintf("«%s» (%s), %s: %q",
		title, hit.Path,
		where(chunk.UnitKind, chunk.Unit, chunk.UnitTitle, chunk.RowStart, chunk.RowEnd),
		hit.Snippet)
	return hit
}

// FormatHits renders hits as a citable block for a model prompt or a
// chat answer: citation line, then the chunk text, per hit.
func FormatHits(hits []Hit) string {
	var sb strings.Builder
	kept := 0
	for _, h := range hits {
		if memory.LooksSecretText(h.Text) {
			continue // last defense: secrets never render to a prompt
		}
		i := kept
		kept++
		if i > 0 {
			sb.WriteString("\n\n")
		}
		sb.WriteString(h.Citation)
		sb.WriteString("\n")
		sb.WriteString(h.Text)
	}
	return sb.String()
}

func bm25Term(tf, df, nDocs, docLen int, avgLen float64) float64 {
	n := float64(nDocs)
	d := float64(df)
	idf := math.Log(1 + (n-d+0.5)/(d+0.5))
	f := float64(tf)
	denom := f + bm25K1*(1-bm25B+bm25B*float64(docLen)/avgLen)
	return idf * f * (bm25K1 + 1) / denom
}

// idf is the BM25 inverse document frequency over chunks, reused by
// the extractive summarizer. Caller holds lib.mu and has indexed.
func (lib *Library) idfLocked(term string) float64 {
	df := len(lib.postings[term])
	n := float64(len(lib.flat))
	if n == 0 {
		return 0
	}
	return math.Log(1 + (n-float64(df)+0.5)/(float64(df)+0.5))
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
	"sin": true, "sobre": true, "tambien": true, "entre": true,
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

// contentTerms is tokenize minus stopwords, for summarizer scoring.
func contentTerms(s string) []string {
	var out []string
	for _, t := range tokenize(s) {
		if !stopwords[t] && len([]rune(t)) > 2 {
			out = append(out, t)
		}
	}
	return out
}
