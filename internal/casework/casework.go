// Package casework provides generic, local, deterministic skills for
// complex projects/cases: folder index, document cross-checks, timelines,
// deadlines, evidence linking and continuity summaries. Pure stdlib,
// 0 tokens. It works on any folder the user points it at and ships only
// with synthetic examples; no private data is embedded.
package casework

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
)

// Doc is one indexed document.
type Doc struct {
	Path  string // relative to root
	Bytes int
	SHA   string
	Lines []string
}

// Index is a scanned project folder.
type Index struct {
	Root string
	Docs []Doc
}

var textExt = map[string]bool{".md": true, ".txt": true, ".csv": true, ".tsv": true, ".json": true}

// Scan indexes text documents under root (bounded, symlinks not followed
// outside root).
func Scan(root string) (*Index, error) {
	clean, err := filepath.EvalSymlinks(filepath.Clean(root))
	if err != nil {
		return nil, err
	}
	idx := &Index{Root: clean}
	err = filepath.WalkDir(clean, func(p string, d os.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if d.IsDir() {
			if strings.HasPrefix(d.Name(), ".") && p != clean {
				return filepath.SkipDir
			}
			return nil
		}
		if !textExt[strings.ToLower(filepath.Ext(p))] || len(idx.Docs) >= 2000 {
			return nil
		}
		if d.Type()&os.ModeSymlink != 0 {
			real, e := filepath.EvalSymlinks(p)
			if e != nil || !strings.HasPrefix(real, clean+string(os.PathSeparator)) {
				return nil // never escape the authorized root
			}
		}
		b, e := os.ReadFile(p)
		if e != nil || len(b) > 4<<20 {
			return nil
		}
		rel, _ := filepath.Rel(clean, p)
		sum := sha256.Sum256(b)
		idx.Docs = append(idx.Docs, Doc{Path: rel, Bytes: len(b),
			SHA: hex.EncodeToString(sum[:8]), Lines: strings.Split(string(b), "\n")})
		return nil
	})
	sort.Slice(idx.Docs, func(i, j int) bool { return idx.Docs[i].Path < idx.Docs[j].Path })
	return idx, err
}

// Evidence links a claim/fact to its exact source line.
type Evidence struct {
	Doc  string
	Line int // 1-based
	Text string
}

var (
	dateRe   = regexp.MustCompile(`\b(20\d{2})[-/](0[1-9]|1[0-2])[-/](0[1-9]|[12]\d|3[01])\b`)
	amountRe = regexp.MustCompile(`(?i)(?:\$|COP|USD)\s?([0-9][0-9.,]*)`)
	kvRe     = regexp.MustCompile(`^\s*[-*]?\s*([^:#]{2,60}):\s*(.+?)\s*$`)
)

// Find returns evidence lines containing all terms (case-insensitive).
func (idx *Index) Find(terms ...string) []Evidence {
	var out []Evidence
	for _, d := range idx.Docs {
		for i, ln := range d.Lines {
			low := strings.ToLower(ln)
			ok := true
			for _, t := range terms {
				if !strings.Contains(low, strings.ToLower(t)) {
					ok = false
					break
				}
			}
			if ok && strings.TrimSpace(ln) != "" {
				out = append(out, Evidence{d.Path, i + 1, strings.TrimSpace(ln)})
			}
		}
	}
	return out
}

// Event is one dated line on the timeline.
type Event struct {
	Date time.Time
	Evidence
}

// Timeline extracts every dated line, sorted, each with its source.
func (idx *Index) Timeline() []Event {
	var out []Event
	for _, d := range idx.Docs {
		for i, ln := range d.Lines {
			for _, m := range dateRe.FindAllStringSubmatch(ln, -1) {
				t, e := time.Parse("2006-01-02", m[1]+"-"+m[2]+"-"+m[3])
				if e == nil {
					out = append(out, Event{t, Evidence{d.Path, i + 1, strings.TrimSpace(ln)}})
				}
			}
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Date.Before(out[j].Date) })
	return out
}

// Deadline is a future dated line mentioning a due keyword.
type Deadline struct {
	Date     time.Time
	DaysLeft int
	Evidence
}

var dueWords = []string{"vence", "vencimiento", "plazo", "deadline", "due", "entregar", "radicar"}

// Deadlines returns upcoming due dates relative to now.
func (idx *Index) Deadlines(now time.Time) []Deadline {
	var out []Deadline
	for _, ev := range idx.Timeline() {
		low := strings.ToLower(ev.Text)
		for _, w := range dueWords {
			if strings.Contains(low, w) && !ev.Date.Before(now.Truncate(24*time.Hour)) {
				out = append(out, Deadline{ev.Date, int(ev.Date.Sub(now.Truncate(24*time.Hour)).Hours() / 24), ev.Evidence})
				break
			}
		}
	}
	return out
}

// Conflict is the same key stated with different values across documents.
type Conflict struct {
	Key    string
	Values map[string][]Evidence
}

// Conflicts cross-checks "key: value" facts across documents and reports
// contradictions instead of silently picking one.
func (idx *Index) Conflicts() []Conflict {
	byKey := map[string]map[string][]Evidence{}
	for _, d := range idx.Docs {
		for i, ln := range d.Lines {
			m := kvRe.FindStringSubmatch(ln)
			if m == nil || strings.Contains(m[2], "http") {
				continue
			}
			key := strings.ToLower(strings.TrimSpace(m[1]))
			val := strings.ToLower(strings.TrimSpace(m[2]))
			if byKey[key] == nil {
				byKey[key] = map[string][]Evidence{}
			}
			byKey[key][val] = append(byKey[key][val], Evidence{d.Path, i + 1, strings.TrimSpace(ln)})
		}
	}
	var out []Conflict
	for k, vals := range byKey {
		if len(vals) > 1 {
			out = append(out, Conflict{k, vals})
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Key < out[j].Key })
	return out
}

// Amounts extracts money amounts with evidence, for cross-checking totals.
func (idx *Index) Amounts() map[float64][]Evidence {
	out := map[float64][]Evidence{}
	for _, d := range idx.Docs {
		for i, ln := range d.Lines {
			for _, m := range amountRe.FindAllStringSubmatch(ln, -1) {
				s := strings.ReplaceAll(strings.ReplaceAll(m[1], ".", ""), ",", ".")
				if v, e := strconv.ParseFloat(s, 64); e == nil {
					out[v] = append(out[v], Evidence{d.Path, i + 1, strings.TrimSpace(ln)})
				}
			}
		}
	}
	return out
}

// Summary is a continuity brief: state, next deadlines, conflicts, gaps.
func (idx *Index) Summary(now time.Time) string {
	var b strings.Builder
	fmt.Fprintf(&b, "Proyecto: %d documentos indexados en %s\n", len(idx.Docs), idx.Root)
	for _, d := range idx.Docs {
		fmt.Fprintf(&b, "- %s (%d bytes, sha %s)\n", d.Path, d.Bytes, d.SHA)
	}
	if dl := idx.Deadlines(now); len(dl) > 0 {
		b.WriteString("Próximos vencimientos:\n")
		for _, d := range dl {
			fmt.Fprintf(&b, "- %s (en %d días) %s:%d %s\n", d.Date.Format("2006-01-02"), d.DaysLeft, d.Doc, d.Line, d.Text)
		}
	}
	if cf := idx.Conflicts(); len(cf) > 0 {
		b.WriteString("Contradicciones por resolver (no se escoge una en silencio):\n")
		for _, c := range cf {
			fmt.Fprintf(&b, "- %s: %d valores distintos\n", c.Key, len(c.Values))
		}
	}
	// Gaps: documents never referenced by name from another document.
	for _, d := range idx.Docs {
		base := filepath.Base(d.Path)
		refs := 0
		for _, o := range idx.Docs {
			if o.Path != d.Path && len(idx.Find(base)) > 0 {
				refs++
				break
			}
		}
		if refs == 0 && len(idx.Docs) > 1 {
			fmt.Fprintf(&b, "Sin referencias desde otros documentos: %s\n", d.Path)
		}
	}
	return b.String()
}
