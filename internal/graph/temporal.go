package graph

// Temporal facts, harvested as an idea from Graphiti
// (getzep/graphiti, Apache-2.0): facts carry a validity window,
// superseded facts are invalidated rather than deleted, and every
// fact traces back to its source episode. This is an original,
// deterministic Go implementation for Chase: no Python, no graph
// database server, no LLM call, 0 tokens. Facts are declared in
// cerebro Markdown, one per line:
//
//	hecho: Finca La Esperanza | estado | renovada | desde 2026-01-15
//	hecho: Finca La Esperanza | estado | en producción | desde 2026-06-01 | fuente: visita.md
//
// A later fact with the same subject+relation and a different
// object invalidates the earlier one (its window closes when the
// new one opens); history stays queryable.

import (
	"crypto/sha256"
	"encoding/hex"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"
)

// Fact is one temporal triplet with provenance.
type Fact struct {
	Subject    string    `json:"subject"`
	Relation   string    `json:"relation"`
	Object     string    `json:"object"`
	ValidFrom  time.Time `json:"valid_from,omitempty"`  // world time: became true
	ValidTo    time.Time `json:"valid_to,omitempty"`    // world time: superseded/ended
	RecordedAt time.Time `json:"recorded_at,omitempty"` // system time: learned it
	Source     string    `json:"source,omitempty"`      // episode: cerebro file
	Line       int       `json:"line,omitempty"`
	EpisodeID  string    `json:"episode_id,omitempty"` // hash of raw source line
	Invalid    bool      `json:"invalid,omitempty"`
}

func parseDate(s string) (time.Time, bool) {
	s = strings.TrimSpace(s)
	for _, layout := range []string{"2006-01-02", "2006-01-02 15:04", time.RFC3339} {
		if t, err := time.ParseInLocation(layout, s, time.UTC); err == nil {
			return t, true
		}
	}
	return time.Time{}, false
}

func parseFactLine(rel string, lineNo int, raw string) (Fact, bool) {
	trimmed := strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(raw), "- "))
	low := fold(trimmed)
	if !strings.HasPrefix(low, "hecho:") && !strings.HasPrefix(low, "fact:") {
		return Fact{}, false
	}
	body := strings.TrimSpace(trimmed[strings.Index(trimmed, ":")+1:])
	parts := strings.Split(body, "|")
	if len(parts) < 3 {
		return Fact{}, false
	}
	f := Fact{
		Subject:  strings.TrimSpace(parts[0]),
		Relation: strings.TrimSpace(parts[1]),
		Object:   strings.TrimSpace(parts[2]),
		Source:   rel,
		Line:     lineNo,
	}
	if f.Subject == "" || f.Relation == "" || f.Object == "" {
		return Fact{}, false
	}
	sum := sha256.Sum256([]byte(rel + ":" + strconv.Itoa(lineNo) + ":" + raw))
	f.EpisodeID = hex.EncodeToString(sum[:8])
	for _, extra := range parts[3:] {
		extra = strings.TrimSpace(extra)
		el := fold(extra)
		switch {
		case strings.HasPrefix(el, "desde "):
			f.ValidFrom, _ = parseDate(extra[len("desde "):])
		case strings.HasPrefix(el, "hasta "):
			f.ValidTo, _ = parseDate(extra[len("hasta "):])
		case strings.HasPrefix(el, "registrado "):
			f.RecordedAt, _ = parseDate(extra[len("registrado "):])
		case strings.HasPrefix(el, "fuente:"):
			if src := strings.TrimSpace(extra[len("fuente:"):]); src != "" {
				f.Source = src
			}
		}
	}
	return f, true
}

// BuildFacts scans cerebro Markdown for declared temporal facts
// and applies invalidation: within subject+relation, a newer
// fact closes the window of the previous different object.
func BuildFacts(dir string) ([]Fact, error) {
	var facts []Fact
	err := filepath.WalkDir(dir, func(path string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(strings.ToLower(path), ".md") {
			return err
		}
		fh, e := os.Open(path)
		if e != nil {
			return nil
		}
		b, _ := io.ReadAll(io.LimitReader(fh, MaxFileBytes))
		fh.Close()
		rel, _ := filepath.Rel(dir, path)
		rel = filepath.ToSlash(rel)
		var mtime time.Time
		if info, e := d.Info(); e == nil {
			mtime = info.ModTime().UTC()
		}
		for i, line := range strings.Split(string(b), "\n") {
			if fact, ok := parseFactLine(rel, i+1, line); ok {
				if fact.RecordedAt.IsZero() {
					fact.RecordedAt = mtime
				}
				facts = append(facts, fact)
			}
		}
		return nil
	})
	if err != nil {
		return facts, err
	}
	sort.Slice(facts, func(i, j int) bool {
		if !facts[i].ValidFrom.Equal(facts[j].ValidFrom) {
			return facts[i].ValidFrom.Before(facts[j].ValidFrom)
		}
		return facts[i].EpisodeID < facts[j].EpisodeID
	})
	// Invalidate, never delete: same subject+relation, later
	// different object closes the earlier window.
	for i := range facts {
		for j := range facts {
			if i == j {
				continue
			}
			a, b := facts[i], facts[j]
			if fold(a.Subject) == fold(b.Subject) && fold(a.Relation) == fold(b.Relation) &&
				fold(a.Object) != fold(b.Object) && b.ValidFrom.After(a.ValidFrom) {
				if facts[i].ValidTo.IsZero() || b.ValidFrom.Before(facts[i].ValidTo) {
					facts[i].ValidTo = b.ValidFrom
				}
				facts[i].Invalid = true
			}
		}
	}
	return facts, nil
}

// ValidAt reports whether the fact was true at t (zero bounds open).
func (f Fact) ValidAt(t time.Time) bool {
	if !f.ValidFrom.IsZero() && t.Before(f.ValidFrom) {
		return false
	}
	if !f.ValidTo.IsZero() && !t.Before(f.ValidTo) {
		return false
	}
	return true
}

// FactsAt returns facts true at t, optionally filtered by a
// folded substring over subject/relation/object.
func FactsAt(facts []Fact, t time.Time, query string) []Fact {
	q := fold(query)
	var out []Fact
	for _, f := range facts {
		if !f.ValidAt(t) {
			continue
		}
		if q != "" && !strings.Contains(fold(f.Subject+" "+f.Relation+" "+f.Object), q) {
			continue
		}
		out = append(out, f)
	}
	return out
}

// FactHistory returns every version of facts matching query,
// oldest first, including invalidated ones with provenance.
func FactHistory(facts []Fact, query string) []Fact {
	q := fold(query)
	var out []Fact
	for _, f := range facts {
		if q == "" || strings.Contains(fold(f.Subject+" "+f.Relation+" "+f.Object), q) {
			out = append(out, f)
		}
	}
	return out
}
