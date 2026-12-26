package semsearch

import (
	"crypto/sha256"
	"encoding/hex"
	"strings"
	"unicode"
	"unicode/utf8"
)

const defaultMaxChunkRunes = 1000

// ChunkRecord is a single text chunk emitted by ChunkStructured together
// with its SHA-256 content digest and citation metadata for local RAG.
// StartOffset and EndOffset are half-open byte offsets [StartOffset, EndOffset)
// into the original input text.
type ChunkRecord struct {
	Source      string `json:"source"`
	Title       string `json:"title,omitempty"`
	Section     string `json:"section,omitempty"`
	Text        string `json:"text"`
	ContentHash string `json:"content_hash"`
	StartOffset int    `json:"start_offset"`
	EndOffset   int    `json:"end_offset"`
}

type textSpan struct {
	start int
	end   int
}

type docSection struct {
	title string
	spans []textSpan
}

// ChunkStructured splits text into overlapping chunks for local RAG while
// respecting ATX Markdown headings (#..###), paragraph boundaries, and
// sentence boundaries. It falls back to word/rune-safe splitting when a
// single sentence exceeds maxRunes.
//
// Each returned ChunkRecord preserves citation metadata (Source, Title,
// Section, StartOffset, EndOffset) and records the lowercase hex SHA-256
// digest of Text in ContentHash.
func ChunkStructured(source, title, text string, maxRunes, overlapRunes int) []ChunkRecord {
	if strings.TrimSpace(text) == "" {
		return nil
	}
	if maxRunes <= 0 {
		maxRunes = defaultMaxChunkRunes
	}
	if overlapRunes < 0 {
		overlapRunes = 0
	}
	if overlapRunes >= maxRunes {
		overlapRunes = maxRunes - 1
	}

	sections := parseSections(text)
	var out []ChunkRecord
	for _, sec := range sections {
		out = append(out, chunkSectionSpans(source, title, sec.title, text, sec.spans, maxRunes, overlapRunes)...)
	}
	return out
}

// DeduplicateChunks returns a slice containing the first occurrence of each
// chunk keyed by ContentHash, preserving original order. If a chunk has an
// empty ContentHash, the SHA-256 digest of its Text is used as the key.
func DeduplicateChunks(chunks []ChunkRecord) []ChunkRecord {
	if len(chunks) == 0 {
		return nil
	}
	seen := make(map[string]struct{}, len(chunks))
	out := make([]ChunkRecord, 0, len(chunks))
	for _, c := range chunks {
		key := c.ContentHash
		if key == "" {
			key = sha256Hex(c.Text)
		}
		if _, dup := seen[key]; dup {
			continue
		}
		seen[key] = struct{}{}
		out = append(out, c)
	}
	return out
}

func sha256Hex(s string) string {
	sum := sha256.Sum256([]byte(s))
	return hex.EncodeToString(sum[:])
}

func makeChunk(source, title, section, fullText string, start, end int) (ChunkRecord, bool) {
	s, e := trimSpan(fullText, start, end)
	if s >= e {
		return ChunkRecord{}, false
	}
	chunkText := fullText[s:e]
	return ChunkRecord{
		Source:      source,
		Title:       title,
		Section:     section,
		Text:        chunkText,
		ContentHash: sha256Hex(chunkText),
		StartOffset: s,
		EndOffset:   e,
	}, true
}

func parseSections(text string) []docSection {
	var sections []docSection
	curSection := docSection{}

	paraStart := -1
	paraEnd := -1

	flushParagraph := func() {
		if paraStart >= 0 && paraEnd > paraStart {
			if s, e := trimSpan(text, paraStart, paraEnd); s < e {
				curSection.spans = append(curSection.spans, textSpan{start: s, end: e})
			}
		}
		paraStart = -1
		paraEnd = -1
	}

	flushSection := func() {
		flushParagraph()
		if len(curSection.spans) > 0 {
			sections = append(sections, curSection)
		}
	}

	lineStart := 0
	for lineStart <= len(text) {
		nl := strings.IndexByte(text[lineStart:], '\n')
		var lineEnd, nextStart int
		if nl < 0 {
			lineEnd = len(text)
			nextStart = len(text) + 1
		} else {
			lineEnd = lineStart + nl
			nextStart = lineEnd + 1
		}
		contentEnd := lineEnd
		if contentEnd > lineStart && text[contentEnd-1] == '\r' {
			contentEnd--
		}
		line := text[lineStart:contentEnd]

		if strings.TrimSpace(line) == "" {
			flushParagraph()
		} else if heading, ok := parseHeading(line); ok {
			flushSection()
			s, e := trimSpan(text, lineStart, contentEnd)
			curSection = docSection{
				title: heading,
				spans: []textSpan{{start: s, end: e}},
			}
		} else {
			if paraStart < 0 {
				paraStart = lineStart
			}
			paraEnd = contentEnd
		}

		lineStart = nextStart
	}
	flushSection()
	return sections
}

// parseHeading recognizes ATX Markdown headings of levels 1 through 3 (#..###).
func parseHeading(line string) (string, bool) {
	trimmed := strings.TrimLeft(line, " \t")
	hashes := 0
	for hashes < len(trimmed) && trimmed[hashes] == '#' {
		hashes++
	}
	if hashes < 1 || hashes > 3 || hashes >= len(trimmed) {
		return "", false
	}
	if trimmed[hashes] != ' ' && trimmed[hashes] != '\t' {
		return "", false
	}
	heading := strings.TrimSpace(trimmed[hashes:])
	heading = strings.TrimRight(heading, "#")
	heading = strings.TrimSpace(heading)
	if heading == "" {
		return "", false
	}
	return heading, true
}

func chunkSectionSpans(source, title, section, fullText string, spans []textSpan, maxRunes, overlapRunes int) []ChunkRecord {
	// Expand any paragraph span that exceeds maxRunes into sentence spans.
	var units []textSpan
	for _, sp := range spans {
		if utf8.RuneCountInString(fullText[sp.start:sp.end]) <= maxRunes {
			units = append(units, sp)
			continue
		}
		units = append(units, splitSentences(fullText, sp.start, sp.end)...)
	}

	var out []ChunkRecord
	curStart := -1
	curEnd := -1

	flush := func() {
		if curStart >= 0 && curEnd > curStart {
			if c, ok := makeChunk(source, title, section, fullText, curStart, curEnd); ok {
				out = append(out, c)
			}
		}
		curStart = -1
		curEnd = -1
	}

	for _, u := range units {
		uRunes := utf8.RuneCountInString(fullText[u.start:u.end])
		if uRunes == 0 {
			continue
		}

		if curStart >= 0 {
			if utf8.RuneCountInString(fullText[curStart:u.end]) <= maxRunes {
				curEnd = u.end
				continue
			}

			// Flush current chunk and try carrying overlap into the next chunk.
			prevStart, prevEnd := curStart, curEnd
			flush()

			if uRunes <= maxRunes {
				if overlapRunes > 0 {
					ov := overlapStartOffset(fullText, prevStart, prevEnd, overlapRunes)
					if ov < prevEnd && utf8.RuneCountInString(fullText[ov:u.end]) <= maxRunes {
						curStart = ov
						curEnd = u.end
						continue
					}
				}
				curStart = u.start
				curEnd = u.end
				continue
			}
		}

		if uRunes <= maxRunes {
			curStart = u.start
			curEnd = u.end
			continue
		}

		// Single sentence exceeds maxRunes: split on word/rune boundaries.
		pieces := splitLongSpan(fullText, u.start, u.end, maxRunes, overlapRunes)
		for _, p := range pieces {
			if c, ok := makeChunk(source, title, section, fullText, p.start, p.end); ok {
				out = append(out, c)
			}
		}
	}
	flush()
	return out
}

func splitSentences(text string, start, end int) []textSpan {
	var out []textSpan
	sentStart := start
	i := start
	for i < end {
		r, sz := utf8.DecodeRuneInString(text[i:])
		if r == '.' || r == '!' || r == '?' || r == '…' {
			// Consume consecutive closing sentence punctuation / quotes / parens.
			j := i + sz
			for j < end {
				nr, nsz := utf8.DecodeRuneInString(text[j:])
				if nr == '.' || nr == '!' || nr == '?' || nr == '…' || nr == '"' || nr == '\'' || nr == ')' || nr == ']' || nr == '»' || nr == '”' {
					j += nsz
					continue
				}
				break
			}
			// Split only at end of span or when followed by whitespace.
			if j >= end {
				if s, e := trimSpan(text, sentStart, j); s < e {
					out = append(out, textSpan{start: s, end: e})
				}
				sentStart = end
				break
			}
			nr, _ := utf8.DecodeRuneInString(text[j:])
			if unicode.IsSpace(nr) {
				if s, e := trimSpan(text, sentStart, j); s < e {
					out = append(out, textSpan{start: s, end: e})
				}
				// Advance past whitespace to start the next sentence.
				for j < end {
					wr, wsz := utf8.DecodeRuneInString(text[j:])
					if !unicode.IsSpace(wr) {
						break
					}
					j += wsz
				}
				sentStart = j
				i = j
				continue
			}
			i = j
			continue
		}
		i += sz
	}
	if sentStart < end {
		if s, e := trimSpan(text, sentStart, end); s < e {
			out = append(out, textSpan{start: s, end: e})
		}
	}
	return out
}

func splitLongSpan(text string, start, end, maxRunes, overlapRunes int) []textSpan {
	var out []textSpan
	pos := start
	for pos < end {
		// Advance up to maxRunes runes from pos.
		limit := pos
		count := 0
		for limit < end && count < maxRunes {
			_, sz := utf8.DecodeRuneInString(text[limit:])
			limit += sz
			count++
		}

		chunkEnd := limit
		if chunkEnd < end {
			// Prefer breaking on whitespace so words are not split mid-token.
			lastSpace := -1
			for i := pos; i < limit; {
				r, sz := utf8.DecodeRuneInString(text[i:])
				if unicode.IsSpace(r) {
					lastSpace = i
				}
				i += sz
			}
			if lastSpace > pos {
				chunkEnd = lastSpace
			}
		}

		s, e := trimSpan(text, pos, chunkEnd)
		if s < e {
			out = append(out, textSpan{start: s, end: e})
		}
		if chunkEnd >= end {
			break
		}

		if overlapRunes > 0 {
			next := overlapStartOffset(text, pos, chunkEnd, overlapRunes)
			if next <= pos || next >= chunkEnd {
				next = chunkEnd
			}
			pos = next
		} else {
			pos = chunkEnd
		}
		for pos < end {
			r, sz := utf8.DecodeRuneInString(text[pos:])
			if !unicode.IsSpace(r) {
				break
			}
			pos += sz
		}
	}
	return out
}

func overlapStartOffset(text string, curStart, curEnd, overlapRunes int) int {
	if overlapRunes <= 0 || curEnd <= curStart {
		return curEnd
	}
	total := utf8.RuneCountInString(text[curStart:curEnd])
	if total <= overlapRunes {
		return curStart
	}

	idx := curEnd
	count := 0
	for idx > curStart && count < overlapRunes {
		_, sz := utf8.DecodeLastRuneInString(text[:idx])
		idx -= sz
		count++
	}

	// Avoid starting overlap mid-word when whitespace is available before curEnd.
	if idx > curStart {
		prev, _ := utf8.DecodeLastRuneInString(text[:idx])
		if !unicode.IsSpace(prev) {
			next := idx
			for next < curEnd {
				rn, sz := utf8.DecodeRuneInString(text[next:])
				if unicode.IsSpace(rn) {
					next += sz
					break
				}
				next += sz
			}
			for next < curEnd {
				rn, sz := utf8.DecodeRuneInString(text[next:])
				if !unicode.IsSpace(rn) {
					break
				}
				next += sz
			}
			if next < curEnd {
				idx = next
			}
		}
	}

	if idx <= curStart {
		_, sz := utf8.DecodeRuneInString(text[curStart:])
		idx = curStart + sz
	}
	return idx
}

func trimSpan(text string, start, end int) (int, int) {
	if start < 0 {
		start = 0
	}
	if end > len(text) {
		end = len(text)
	}
	for start < end {
		r, sz := utf8.DecodeRuneInString(text[start:end])
		if !unicode.IsSpace(r) {
			break
		}
		start += sz
	}
	for end > start {
		r, sz := utf8.DecodeLastRuneInString(text[start:end])
		if !unicode.IsSpace(r) {
			break
		}
		end -= sz
	}
	return start, end
}
