package pdfread

import "strings"

// cleanRepeatedLines removes running headers/footers before chunking:
// a short line repeated on more than half the pages (and in at least
// three pages) is furniture, not content, and would otherwise pollute
// every BM25 chunk and waste model tokens. Page-number-only lines go
// too. Documents under four pages are left untouched: repetition
// there may be real content.
func cleanRepeatedLines(pages []string) []string {
	if len(pages) < 4 {
		return pages
	}
	count := map[string]int{}
	for _, page := range pages {
		seen := map[string]bool{}
		for _, line := range strings.Split(page, "\n") {
			line = strings.TrimSpace(line)
			if line == "" || seen[line] || len([]rune(line)) > 120 {
				continue
			}
			seen[line] = true
			count[line]++
		}
	}
	noise := map[string]bool{}
	for line, n := range count {
		if n >= 3 && n*2 > len(pages) {
			noise[line] = true
		}
	}
	out := make([]string, len(pages))
	for i, page := range pages {
		var kept []string
		for _, line := range strings.Split(page, "\n") {
			t := strings.TrimSpace(line)
			if t == "" || noise[t] || isPageNumberLine(t) {
				continue
			}
			kept = append(kept, line)
		}
		out[i] = strings.Join(kept, "\n")
	}
	return out
}

func isPageNumberLine(s string) bool {
	s = strings.Trim(s, "-–—· ")
	if s == "" || len(s) > 12 {
		return false
	}
	for _, r := range s {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}
