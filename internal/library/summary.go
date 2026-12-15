package library

import (
	"fmt"
	"math"
	"sort"
	"strings"
	"unicode"
)

// Extractive summary: real sentences lifted from the documents,
// scored by how distinctive their words are in the whole library
// (BM25 idf), with a small bonus for early position and for title
// words, deduplicated, then restored to reading order. Nothing is
// paraphrased or invented, and every sentence carries its citation,
// so a summary can be trusted or checked in one look. Spreadsheet
// rows rarely form sentences and naturally contribute little; that
// is declared by their absence, not papered over.

// SummarySentence is one lifted sentence with its source.
type SummarySentence struct {
	Text       string
	Citation   string // «Título» (ruta), p. 12 — without the quote; Text is the quote
	DocumentID string
	Title      string
	Path       string
	Unit       int
	UnitTitle  string
	UnitKind   string
	Page       int
	Chapter    int
	Sheet      string
	Score      float64
}

// Summarize returns up to maxSentences extractive sentences from one
// document (resolved by FindDocument reference), in reading order.
// maxSentences <= 0 means 5, capped at 20. A document with no
// sentence-like text (scanned PDF, pure spreadsheet) returns nil.
func (lib *Library) Summarize(ref string, maxSentences int) ([]SummarySentence, error) {
	doc, err := lib.FindDocument(ref)
	if err != nil {
		return nil, err
	}
	return lib.summarize(map[string]bool{doc.ID: true}, maxSentences, 0), nil
}

// SummarizeAll returns up to maxSentences extractive sentences across
// the whole library, at most maxPerDocument from any one document
// (<= 0 means 2), grouped by document in reading order. This is the
// "what is in my library about everything" overview; for a question,
// Search is the right tool.
func (lib *Library) SummarizeAll(maxSentences, maxPerDocument int) []SummarySentence {
	if maxPerDocument <= 0 {
		maxPerDocument = 2
	}
	return lib.summarize(nil, maxSentences, maxPerDocument)
}

// SummaryText renders Summarize as a citable block.
func (lib *Library) SummaryText(ref string, maxSentences int) (string, error) {
	sentences, err := lib.Summarize(ref, maxSentences)
	if err != nil {
		return "", err
	}
	return formatSummary(sentences), nil
}

func formatSummary(sentences []SummarySentence) string {
	var sb strings.Builder
	for i, s := range sentences {
		if i > 0 {
			sb.WriteString("\n")
		}
		fmt.Fprintf(&sb, "- %s [%s]", s.Text, s.Citation)
	}
	return sb.String()
}

type sentenceCandidate struct {
	sentence SummarySentence
	docPath  string
	order    int // global reading order: document, chunk, sentence
}

func (lib *Library) summarize(only map[string]bool, maxSentences, maxPerDocument int) []SummarySentence {
	if lib == nil {
		return nil
	}
	if maxSentences <= 0 {
		maxSentences = 5
	}
	if maxSentences > 20 {
		maxSentences = 20
	}
	lib.mu.Lock()
	defer lib.mu.Unlock()
	lib.ensureIndexLocked()

	var candidates []sentenceCandidate
	seen := map[string]bool{}
	order := 0
	for _, doc := range lib.Documents {
		if doc == nil || (only != nil && !only[doc.ID]) {
			continue
		}
		titleTerms := map[string]bool{}
		for _, t := range contentTerms(doc.Title) {
			titleTerms[t] = true
		}
		for _, chunk := range doc.Chunks {
			for _, text := range splitSentences(chunk.Text) {
				order++
				key := foldText(text)
				if seen[key] {
					continue
				}
				seen[key] = true
				terms := contentTerms(text)
				if len(terms) < 4 {
					continue
				}
				unique := map[string]bool{}
				score := 0.0
				for _, t := range terms {
					if unique[t] {
						continue
					}
					unique[t] = true
					score += lib.idfLocked(t)
					if titleTerms[t] {
						score += 0.5
					}
				}
				score /= math.Sqrt(float64(len(terms)))
				// Early material (abstracts, introductions) tends to
				// summarize; the bonus decays and never dominates.
				score *= 1 + 0.3/(1+float64(chunk.Index)*0.2)
				s := SummarySentence{
					Text:       text,
					DocumentID: doc.ID,
					Title:      doc.Title,
					Path:       doc.PrimaryPath(),
					Unit:       chunk.Unit,
					UnitTitle:  chunk.UnitTitle,
					UnitKind:   chunk.UnitKind,
					Score:      score,
				}
				switch chunk.UnitKind {
				case UnitPage:
					s.Page = chunk.Unit
				case UnitChapter:
					s.Chapter = chunk.Unit
				case UnitSheet:
					s.Sheet = chunk.UnitTitle
				}
				title := doc.Title
				if title == "" {
					title = "sin título"
				}
				s.Citation = fmt.Sprintf("«%s» (%s), %s", title, s.Path,
					where(chunk.UnitKind, chunk.Unit, chunk.UnitTitle, chunk.RowStart, chunk.RowEnd))
				candidates = append(candidates, sentenceCandidate{sentence: s, docPath: doc.PrimaryPath(), order: order})
			}
		}
	}
	sort.SliceStable(candidates, func(i, j int) bool {
		if candidates[i].sentence.Score != candidates[j].sentence.Score {
			return candidates[i].sentence.Score > candidates[j].sentence.Score
		}
		return candidates[i].order < candidates[j].order
	})
	var picked []sentenceCandidate
	perDoc := map[string]int{}
	for _, c := range candidates {
		if len(picked) >= maxSentences {
			break
		}
		if maxPerDocument > 0 && perDoc[c.sentence.DocumentID] >= maxPerDocument {
			continue
		}
		perDoc[c.sentence.DocumentID]++
		picked = append(picked, c)
	}
	// Restore reading order: by document path, then position.
	sort.SliceStable(picked, func(i, j int) bool {
		if picked[i].docPath != picked[j].docPath {
			return picked[i].docPath < picked[j].docPath
		}
		return picked[i].order < picked[j].order
	})
	out := make([]SummarySentence, len(picked))
	for i, c := range picked {
		out[i] = c.sentence
	}
	return out
}

// splitSentences lifts sentence-like spans from chunk text. A span
// must look like prose: 40–320 runes, at least 6 words, mostly
// letters — which filters table rows, headings, page numbers and
// reference-list fragments. Boundaries are ., !, ? or … followed by
// space+uppercase/digit/quote or end of text; a decimal point
// between digits is not a boundary.
func splitSentences(text string) []string {
	flat := strings.Join(strings.Fields(text), " ")
	runes := []rune(flat)
	var spans []string
	start := 0
	flush := func(end int) {
		s := strings.TrimSpace(string(runes[start:end]))
		if isSentenceLike(s) {
			spans = append(spans, s)
		}
	}
	for i, r := range runes {
		if r != '.' && r != '!' && r != '?' && r != '…' {
			continue
		}
		if r == '.' && i > 0 && i+1 < len(runes) && unicode.IsDigit(runes[i-1]) && unicode.IsDigit(runes[i+1]) {
			continue // decimal / thousands separator
		}
		// Boundary only at end, or before space + sentence opener.
		j := i + 1
		if j < len(runes) && (runes[j] == '"' || runes[j] == '»' || runes[j] == ')') {
			j++
		}
		if j >= len(runes) {
			flush(len(runes))
			start = len(runes)
			break
		}
		if runes[j] != ' ' {
			continue
		}
		k := j + 1
		if k < len(runes) && (unicode.IsUpper(runes[k]) || unicode.IsDigit(runes[k]) ||
			runes[k] == '«' || runes[k] == '"' || runes[k] == '¿' || runes[k] == '¡') {
			flush(j)
			start = k
		}
	}
	if start < len(runes) {
		flush(len(runes))
	}
	return spans
}

func isSentenceLike(s string) bool {
	n := len([]rune(s))
	if n < 40 || n > 320 {
		return false
	}
	words := strings.Fields(s)
	if len(words) < 6 {
		return false
	}
	letters, digits, pipes := 0, 0, 0
	for _, r := range s {
		switch {
		case unicode.IsLetter(r):
			letters++
		case unicode.IsDigit(r):
			digits++
		case r == '|':
			pipes++
		}
	}
	if pipes > 1 {
		return false // spreadsheet row, not prose
	}
	if letters == 0 || float64(digits) > float64(letters)*0.5 {
		return false
	}
	return true
}
