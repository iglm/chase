package documents

import (
	"sort"
	"strings"
	"unicode"
	"unicode/utf8"
)

// WordCount counts words in text: runs of letters/digits separated
// by anything else, so Markdown markers ("#", "**", "-") never count
// as words. Pure function, 0 tokens.
func WordCount(text string) int {
	count := 0
	inWord := false
	for _, r := range text {
		if unicode.IsLetter(r) || unicode.IsNumber(r) {
			if !inWord {
				count++
				inWord = true
			}
		} else {
			inWord = false
		}
	}
	return count
}

// TextStats is a quick size profile of a text or document.
type TextStats struct {
	Words          int `json:"palabras"`
	Characters     int `json:"caracteres"` // runes, whitespace included
	Lines          int `json:"lineas"`
	Sentences      int `json:"frases"`
	ReadingMinutes int `json:"minutos_lectura"` // at ~200 words/minute, min 1 when non-empty
}

// StatsFor computes TextStats for any text. Pure function.
func StatsFor(text string) TextStats {
	words := WordCount(text)
	stats := TextStats{
		Words:      words,
		Characters: utf8.RuneCountInString(text),
		Sentences:  len(splitSentences(text)),
	}
	if strings.TrimSpace(text) != "" {
		stats.Lines = strings.Count(strings.TrimRight(text, "\n"), "\n") + 1
		stats.ReadingMinutes = (words + 199) / 200
		if stats.ReadingMinutes < 1 {
			stats.ReadingMinutes = 1
		}
	}
	return stats
}

// Stats returns TextStats for the document matching ref.
func (s *Store) Stats(ref string) (TextStats, error) {
	doc, err := s.Get(ref)
	if err != nil {
		return TextStats{}, err
	}
	return StatsFor(doc.Content), nil
}

// Summary is an extractive summary: the document's own most
// representative sentences, in original order. Nothing is rewritten
// or invented, which is exactly why it costs 0 tokens and can be
// trusted verbatim.
type Summary struct {
	Name      string   `json:"nombre"`
	Title     string   `json:"titulo"`
	Sentences []string `json:"frases"`
	Text      string   `json:"texto"` // Sentences joined with spaces
	Words     int      `json:"palabras_original"`
}

// Summarize returns an extractive summary of the document matching
// ref with at most maxSentences sentences (<= 0 means 3, capped at
// 10). A document with fewer sentences returns all of them.
func (s *Store) Summarize(ref string, maxSentences int) (Summary, error) {
	doc, err := s.Get(ref)
	if err != nil {
		return Summary{}, err
	}
	sentences := SummarizeText(doc.Content, maxSentences)
	return Summary{
		Name:      doc.Name,
		Title:     doc.Title,
		Sentences: sentences,
		Text:      strings.Join(sentences, " "),
		Words:     doc.Words,
	}, nil
}

// stopwords carry no topic; they are excluded from summary scoring
// (but never from the sentences themselves).
var stopwords = map[string]bool{
	"a": true, "al": true, "algo": true, "como": true, "con": true,
	"cual": true, "cuales": true, "cuando": true, "de": true, "del": true,
	"donde": true, "el": true, "en": true, "es": true, "esta": true,
	"este": true, "esto": true, "hay": true, "la": true, "las": true,
	"le": true, "lo": true, "los": true, "me": true, "mi": true,
	"para": true, "por": true, "que": true, "quien": true, "se": true,
	"si": true, "sin": true, "sobre": true, "su": true, "sus": true,
	"te": true, "tu": true, "un": true, "una": true, "unas": true,
	"unos": true, "y": true, "ya": true, "yo": true, "o": true,
	"an": true, "and": true, "are": true, "for": true, "in": true,
	"is": true, "it": true, "of": true, "on": true, "the": true,
	"to": true, "with": true,
}

// SummarizeText picks the most representative sentences of any text:
// each sentence scores by the average document frequency of its
// content words (stopwords excluded), with a small bonus for early
// sentences, where Spanish expository writing puts its thesis.
// Headings, list markers and table rows are not sentences. Pure
// function, 0 tokens; the agent may reuse it on text that is not a
// stored document.
func SummarizeText(text string, maxSentences int) []string {
	if maxSentences <= 0 {
		maxSentences = 3
	}
	if maxSentences > 10 {
		maxSentences = 10
	}
	sentences := splitSentences(text)
	if len(sentences) <= maxSentences {
		return sentences
	}
	freq := map[string]int{}
	sentenceTerms := make([][]string, len(sentences))
	for i, sentence := range sentences {
		for _, term := range strings.Fields(Normalize(sentence)) {
			if stopwords[term] || utf8.RuneCountInString(term) < 3 {
				continue
			}
			sentenceTerms[i] = append(sentenceTerms[i], term)
			freq[term]++
		}
	}
	type scored struct {
		index int
		score float64
	}
	ranked := make([]scored, len(sentences))
	for i, terms := range sentenceTerms {
		score := 0.0
		if len(terms) > 0 {
			total := 0
			for _, term := range terms {
				total += freq[term]
			}
			score = float64(total) / float64(len(terms))
		}
		// Early-position bonus, decaying over the first sentences.
		score += 1.0 / float64(i+1)
		// Very short fragments rarely carry the point.
		if WordCount(sentences[i]) < 4 {
			score *= 0.5
		}
		ranked[i] = scored{index: i, score: score}
	}
	sort.Slice(ranked, func(a, b int) bool {
		if ranked[a].score != ranked[b].score {
			return ranked[a].score > ranked[b].score
		}
		return ranked[a].index < ranked[b].index
	})
	picked := ranked[:maxSentences]
	sort.Slice(picked, func(a, b int) bool { return picked[a].index < picked[b].index })
	out := make([]string, len(picked))
	for i, p := range picked {
		out[i] = sentences[p.index]
	}
	return out
}

// splitSentences extracts prose sentences from Markdown-ish text:
// headings, table rows, rules and list markers are dropped, emphasis
// markers stripped, and the rest split on ., !, ? and line breaks.
// A trailing fragment without punctuation still counts if it has at
// least 3 words.
func splitSentences(text string) []string {
	var prose []string
	for _, line := range strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n") {
		trimmed := strings.TrimSpace(line)
		switch {
		case trimmed == "", strings.HasPrefix(trimmed, "#"),
			isTableRow(trimmed), trimmed == "---", trimmed == "***":
			continue
		case strings.HasPrefix(trimmed, "- "), strings.HasPrefix(trimmed, "* "),
			strings.HasPrefix(trimmed, "> "):
			trimmed = strings.TrimSpace(trimmed[2:])
		default:
			if m := reOLItem.FindStringSubmatch(trimmed); m != nil {
				trimmed = strings.TrimSpace(m[1])
			}
		}
		trimmed = reLink.ReplaceAllString(trimmed, "$1")
		trimmed = reBold.ReplaceAllString(trimmed, "$1")
		trimmed = reItalic.ReplaceAllString(trimmed, "$1")
		trimmed = reCode.ReplaceAllString(trimmed, "$1")
		if trimmed != "" {
			prose = append(prose, trimmed)
		}
	}
	joined := strings.Join(prose, " ")
	var sentences []string
	var current strings.Builder
	runes := []rune(joined)
	for i, r := range runes {
		current.WriteRune(r)
		if r == '.' || r == '!' || r == '?' {
			// "3.5" or "p. ej." mid-token is not a boundary: require
			// end-of-text or whitespace next.
			if i+1 < len(runes) && !unicode.IsSpace(runes[i+1]) {
				continue
			}
			if s := strings.TrimSpace(current.String()); WordCount(s) >= 2 {
				sentences = append(sentences, s)
			}
			current.Reset()
		}
	}
	if s := strings.TrimSpace(current.String()); WordCount(s) >= 3 {
		sentences = append(sentences, s)
	}
	if sentences == nil {
		return []string{}
	}
	return sentences
}
