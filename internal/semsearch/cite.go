package semsearch

import (
	"fmt"
	"strings"
)

// FormatCitations renders ranked StoreHit entries that meet or exceed minScore
// as numbered citation lines of the form:
//
//	[1] source (section) [start:end] sha=<content_hash>
//
// When a hit has no Section, the parenthesized section segment is omitted.
// When a hit has no ContentHash, the sha=... segment is omitted.
// If no hit meets minScore (including when hits is empty), FormatCitations
// returns ("", true) to signal abstention.
func FormatCitations(hits []StoreHit, minScore float64) (string, bool) {
	if len(hits) == 0 {
		return "", true
	}

	var b strings.Builder
	idx := 0
	for _, h := range hits {
		if !(h.Score >= minScore) {
			continue
		}
		idx++
		if idx > 1 {
			b.WriteByte('\n')
		}

		source := strings.TrimSpace(h.Chunk.Source)
		if source == "" {
			source = "unknown"
		}

		fmt.Fprintf(&b, "[%d] %s", idx, source)
		if section := strings.TrimSpace(h.Chunk.Section); section != "" {
			fmt.Fprintf(&b, " (%s)", section)
		}
		fmt.Fprintf(&b, " [%d:%d]", h.Chunk.StartOffset, h.Chunk.EndOffset)
		if sha := strings.TrimSpace(h.Chunk.ContentHash); sha != "" {
			fmt.Fprintf(&b, " sha=%s", sha)
		}
	}

	if idx == 0 {
		return "", true
	}
	return b.String(), false
}
