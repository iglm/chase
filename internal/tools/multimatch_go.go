package tools

import (
	"sort"
	"strings"
	"unicode"
	"unicode/utf8"
)

// KeywordHit represents a single keyword occurrence inside a scanned text.
type KeywordHit struct {
	Keyword   string `json:"keyword"`
	Match     string `json:"match"`
	Start     int    `json:"start"`      // byte offset (inclusive)
	End       int    `json:"end"`        // byte offset (exclusive)
	StartRune int    `json:"start_rune"` // rune index (inclusive)
	EndRune   int    `json:"end_rune"`   // rune index (exclusive)
}

type acNode struct {
	next map[rune]int
	fail int
	out  []int // indices into KeywordMatcher.keywords
}

type acKeyword struct {
	raw        string
	runeLen    int
	startsWord bool
	endsWord   bool
}

// KeywordMatcher is a pure-Go Aho-Corasick / FlashText-style multi-keyword
// matcher using only the Go standard library. It is safe for concurrent read
// access once constructed.
type KeywordMatcher struct {
	nodes           []acNode
	keywords        []acKeyword
	caseInsensitive bool
}

// NewKeywordMatcher builds an Aho-Corasick automaton for the given keywords.
// Empty keywords and duplicate normalized keywords are ignored (the first
// occurrence wins as the canonical Keyword string).
func NewKeywordMatcher(keywords []string, caseInsensitive bool) *KeywordMatcher {
	m := &KeywordMatcher{
		nodes:           []acNode{{next: make(map[rune]int)}},
		caseInsensitive: caseInsensitive,
	}

	seen := make(map[string]struct{}, len(keywords))
	for _, raw := range keywords {
		if raw == "" {
			continue
		}
		normRunes := normalizeRunes(raw, caseInsensitive)
		normKey := string(normRunes)
		if _, dup := seen[normKey]; dup {
			continue
		}
		seen[normKey] = struct{}{}

		kwIdx := len(m.keywords)
		m.keywords = append(m.keywords, acKeyword{
			raw:        raw,
			runeLen:    len(normRunes),
			startsWord: isWordRune(normRunes[0]),
			endsWord:   isWordRune(normRunes[len(normRunes)-1]),
		})

		cur := 0
		for _, r := range normRunes {
			nxt, ok := m.nodes[cur].next[r]
			if !ok {
				nxt = len(m.nodes)
				m.nodes[cur].next[r] = nxt
				m.nodes = append(m.nodes, acNode{next: make(map[rune]int)})
			}
			cur = nxt
		}
		m.nodes[cur].out = append(m.nodes[cur].out, kwIdx)
	}

	// Build BFS failure links and merge suffix outputs so overlapping matches
	// ending at the same rune are all reported.
	queue := make([]int, 0, len(m.nodes))
	for _, nxt := range m.nodes[0].next {
		m.nodes[nxt].fail = 0
		queue = append(queue, nxt)
	}

	for head := 0; head < len(queue); head++ {
		u := queue[head]
		for r, v := range m.nodes[u].next {
			f := m.nodes[u].fail
			for f != 0 {
				if _, ok := m.nodes[f].next[r]; ok {
					break
				}
				f = m.nodes[f].fail
			}
			if target, ok := m.nodes[f].next[r]; ok && target != v {
				m.nodes[v].fail = target
			} else {
				m.nodes[v].fail = 0
			}
			if fOut := m.nodes[m.nodes[v].fail].out; len(fOut) > 0 {
				m.nodes[v].out = append(m.nodes[v].out, fOut...)
			}
			queue = append(queue, v)
		}
	}

	return m
}

// FindAll returns all word-boundary-safe keyword matches in text, including
// overlapping matches. Returned hits are sorted by StartRune ascending and
// EndRune descending (longest match first at the same starting position).
func (m *KeywordMatcher) FindAll(text string) []KeywordHit {
	if m == nil || len(m.keywords) == 0 || text == "" {
		return nil
	}

	runeCount := utf8.RuneCountInString(text)
	runes := make([]rune, 0, runeCount)
	byteOffsets := make([]int, 0, runeCount+1)
	for byteIdx, r := range text {
		byteOffsets = append(byteOffsets, byteIdx)
		runes = append(runes, r)
	}
	byteOffsets = append(byteOffsets, len(text))

	var hits []KeywordHit
	state := 0

	for i, r := range runes {
		scanRune := r
		if m.caseInsensitive {
			scanRune = unicode.ToLower(r)
		}

		for state != 0 {
			if _, ok := m.nodes[state].next[scanRune]; ok {
				break
			}
			state = m.nodes[state].fail
		}
		if nxt, ok := m.nodes[state].next[scanRune]; ok {
			state = nxt
		}

		out := m.nodes[state].out
		if len(out) == 0 {
			continue
		}

		endRune := i + 1
		for _, kwIdx := range out {
			kw := m.keywords[kwIdx]
			startRune := endRune - kw.runeLen
			if startRune < 0 {
				continue
			}
			if !hasWordBoundaries(runes, startRune, endRune, kw.startsWord, kw.endsWord) {
				continue
			}
			startByte := byteOffsets[startRune]
			endByte := byteOffsets[endRune]
			hits = append(hits, KeywordHit{
				Keyword:   kw.raw,
				Match:     text[startByte:endByte],
				Start:     startByte,
				End:       endByte,
				StartRune: startRune,
				EndRune:   endRune,
			})
		}
	}

	if len(hits) > 1 {
		sort.Slice(hits, func(i, j int) bool {
			if hits[i].StartRune != hits[j].StartRune {
				return hits[i].StartRune < hits[j].StartRune
			}
			if hits[i].EndRune != hits[j].EndRune {
				return hits[i].EndRune > hits[j].EndRune
			}
			return hits[i].Keyword < hits[j].Keyword
		})
	}

	return hits
}

// ReplaceAll replaces matched keywords in text according to repl using a
// single-pass greedy longest-match-first non-overlapping strategy.
// Keywords without an entry in repl are left untouched. When the matcher is
// case-insensitive, repl keys are also matched case-insensitively.
func (m *KeywordMatcher) ReplaceAll(text string, repl map[string]string) string {
	if m == nil || len(m.keywords) == 0 || text == "" || len(repl) == 0 {
		return text
	}

	hits := m.FindAll(text)
	if len(hits) == 0 {
		return text
	}

	var lowerRepl map[string]string
	if m.caseInsensitive {
		lowerRepl = make(map[string]string, len(repl))
		for k, v := range repl {
			lowerRepl[string(normalizeRunes(k, true))] = v
		}
	}

	var b strings.Builder
	b.Grow(len(text))

	cursor := 0
	lastEndRune := 0
	replaced := false

	for _, hit := range hits {
		if hit.StartRune < lastEndRune {
			continue
		}
		rep, ok := repl[hit.Keyword]
		if !ok && lowerRepl != nil {
			rep, ok = lowerRepl[string(normalizeRunes(hit.Keyword, true))]
		}
		if !ok {
			continue
		}

		b.WriteString(text[cursor:hit.Start])
		b.WriteString(rep)
		cursor = hit.End
		lastEndRune = hit.EndRune
		replaced = true
	}

	if !replaced {
		return text
	}

	b.WriteString(text[cursor:])
	return b.String()
}

func normalizeRunes(s string, caseInsensitive bool) []rune {
	out := make([]rune, 0, utf8.RuneCountInString(s))
	for _, r := range s {
		if caseInsensitive {
			r = unicode.ToLower(r)
		}
		out = append(out, r)
	}
	return out
}

func isWordRune(r rune) bool {
	return unicode.IsLetter(r) || unicode.IsDigit(r) || r == '_'
}

func hasWordBoundaries(runes []rune, startRune, endRune int, startsWord, endsWord bool) bool {
	if startsWord && startRune > 0 && isWordRune(runes[startRune-1]) {
		return false
	}
	if endsWord && endRune < len(runes) && isWordRune(runes[endRune]) {
		return false
	}
	return true
}
