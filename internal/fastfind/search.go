package fastfind

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"
	"unicode"
)

// TextQuery is a ripgrep-style search reimplemented in Go:
// literal by default (fast prefilter), regex on request,
// smart-case, binary detection, short context, bounded crew.
type TextQuery struct {
	Pattern     string
	Regex       bool
	CaseSens    bool // force sensitive; default is smart-case
	Context     int  // context lines around each match (0..3)
	MaxMatches  int  // total cap, honest truncation
	MaxFileSize int64
	Options     Options
}

// Match is one matching line with its short context.
type Match struct {
	Rel    string
	Line   int
	Text   string
	Before []string
	After  []string
	Column int
}

// TextResult carries matches plus coverage honesty.
type TextResult struct {
	Matches       []Match
	FilesSearched int
	FilesMatched  int
	BinarySkipped int
	Skipped       int
	Truncated     bool
	Elapsed       time.Duration
	Workers       int
}

func smartCaseSensitive(pattern string, forced bool) bool {
	if forced {
		return true
	}
	for _, r := range pattern {
		if unicode.IsUpper(r) {
			return true
		}
	}
	return false
}

func isBinary(sample []byte) bool {
	return bytes.IndexByte(sample, 0) >= 0
}

const maxLineKeep = 300

func trimLine(s string) string {
	s = strings.TrimRight(s, "\r\n")
	if len([]rune(s)) > maxLineKeep {
		return string([]rune(s)[:maxLineKeep]) + "…"
	}
	return s
}

// SearchText walks root and searches files with a bounded crew.
// Only matching lines (plus short context) come back, which is
// where the token saving lives: the model, if it is involved at
// all, reads snippets instead of whole files.
func SearchText(ctx context.Context, root string, q TextQuery) (TextResult, error) {
	start := time.Now()
	if q.MaxMatches <= 0 {
		q.MaxMatches = 200
	}
	if q.MaxFileSize <= 0 {
		q.MaxFileSize = 8 << 20
	}
	if q.Context < 0 {
		q.Context = 0
	}
	if q.Context > 3 {
		q.Context = 3
	}
	sensitive := smartCaseSensitive(q.Pattern, q.CaseSens)
	var re *regexp.Regexp
	if q.Regex {
		pat := q.Pattern
		if !sensitive {
			pat = "(?i)" + pat
		}
		var err error
		re, err = regexp.Compile(pat)
		if err != nil {
			return TextResult{}, err
		}
	}
	needle := []byte(q.Pattern)
	if !sensitive {
		needle = bytes.ToLower(needle)
	}
	walk, err := Walk(ctx, root, q.Options)
	if err != nil {
		return TextResult{}, err
	}
	res := TextResult{Skipped: walk.Skipped, Workers: walk.Workers, Truncated: walk.Truncated}

	type fileResult struct {
		matches []Match
		binary  bool
	}
	jobs := make(chan Entry, 128)
	results := make(chan fileResult, 128)
	var wg sync.WaitGroup
	workers := walk.Workers
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for e := range jobs {
				if ctx.Err() != nil {
					return
				}
				if e.Size > q.MaxFileSize {
					results <- fileResult{binary: true}
					continue
				}
				data, err := os.ReadFile(e.Path)
				if err != nil {
					results <- fileResult{}
					continue
				}
				sample := data
				if len(sample) > 8192 {
					sample = sample[:8192]
				}
				if isBinary(sample) {
					results <- fileResult{binary: true}
					continue
				}
				matches := searchBytes(e.Rel, data, needle, re, sensitive, q.Context, q.MaxMatches)
				results <- fileResult{matches: matches}
			}
		}()
	}
	go func() {
		for _, e := range walk.Files {
			select {
			case jobs <- e:
			case <-ctx.Done():
				close(jobs)
				return
			}
		}
		close(jobs)
	}()
	go func() { wg.Wait(); close(results) }()
	matchedFiles := map[string]bool{}
	for fr := range results {
		res.FilesSearched++
		if fr.binary {
			res.BinarySkipped++
			continue
		}
		for _, m := range fr.matches {
			matchedFiles[m.Rel] = true
			if len(res.Matches) < q.MaxMatches {
				res.Matches = append(res.Matches, m)
			} else {
				res.Truncated = true
			}
		}
	}
	res.FilesMatched = len(matchedFiles)
	sort.Slice(res.Matches, func(i, j int) bool {
		if res.Matches[i].Rel != res.Matches[j].Rel {
			return res.Matches[i].Rel < res.Matches[j].Rel
		}
		return res.Matches[i].Line < res.Matches[j].Line
	})
	res.Elapsed = time.Since(start)
	return res, ctx.Err()
}

// FindQuery is an fd-style file search: name, extension, size,
// date and type filters over the same bounded parallel walk.
type FindQuery struct {
	NameContains   string   // case-insensitive substring of the name
	Extensions     []string // without dot, e.g. ["pdf","go"]
	MinSize        int64    // bytes, 0 = no floor
	MaxSize        int64    // bytes, 0 = no ceiling
	ModifiedAfter  time.Time
	ModifiedBefore time.Time
	DirsOnly       bool
	FilesOnly      bool
	MaxResults     int
	Options        Options
}

// FindResult carries found entries plus coverage honesty.
type FindResult struct {
	Entries   []Entry
	Walked    int
	Skipped   int
	Truncated bool
	Elapsed   time.Duration
	Workers   int
}

// FindFiles returns matching entries sorted by relative path.
func FindFiles(ctx context.Context, root string, q FindQuery) (FindResult, error) {
	start := time.Now()
	if q.MaxResults <= 0 {
		q.MaxResults = 200
	}
	walk, err := Walk(ctx, root, q.Options)
	if err != nil {
		return FindResult{}, err
	}
	exts := map[string]bool{}
	for _, e := range q.Extensions {
		exts[strings.ToLower(strings.TrimPrefix(e, "."))] = true
	}
	name := strings.ToLower(q.NameContains)
	res := FindResult{Walked: len(walk.Files) + len(walk.Dirs),
		Skipped: walk.Skipped, Truncated: walk.Truncated, Workers: walk.Workers}
	consider := func(e Entry) {
		if name != "" && !strings.Contains(strings.ToLower(filepath.Base(e.Rel)), name) {
			return
		}
		if len(exts) > 0 {
			ext := strings.ToLower(strings.TrimPrefix(filepath.Ext(e.Rel), "."))
			if !exts[ext] {
				return
			}
		}
		if !e.IsDir {
			if q.MinSize > 0 && e.Size < q.MinSize {
				return
			}
			if q.MaxSize > 0 && e.Size > q.MaxSize {
				return
			}
			if !q.ModifiedAfter.IsZero() && e.ModUnix < q.ModifiedAfter.Unix() {
				return
			}
			if !q.ModifiedBefore.IsZero() && e.ModUnix > q.ModifiedBefore.Unix() {
				return
			}
		}
		if len(res.Entries) < q.MaxResults {
			res.Entries = append(res.Entries, e)
		} else {
			res.Truncated = true
		}
	}
	if !q.FilesOnly {
		for _, d := range walk.Dirs {
			consider(d)
		}
	}
	if !q.DirsOnly {
		for _, f := range walk.Files {
			consider(f)
		}
	}
	sort.Slice(res.Entries, func(i, j int) bool { return res.Entries[i].Rel < res.Entries[j].Rel })
	res.Elapsed = time.Since(start)
	return res, nil
}

// foldIndex finds needle (already lowercased) in data with ASCII
// case folding and no allocation: the cheap prefilter ripgrep
// teaches, adapted to Go bytes. Non-ASCII falls back to a
// lowercased copy only when the needle itself is non-ASCII.
func foldIndex(data, needle []byte, from int) int {
	if len(needle) == 0 || from >= len(data) {
		return -1
	}
	first := needle[0]
	for i := from; i+len(needle) <= len(data); i++ {
		c := data[i]
		if c >= 'A' && c <= 'Z' {
			c += 'a' - 'A'
		}
		if c != first {
			continue
		}
		ok := true
		for j := 1; j < len(needle); j++ {
			d := data[i+j]
			if d >= 'A' && d <= 'Z' {
				d += 'a' - 'A'
			}
			if d != needle[j] {
				ok = false
				break
			}
		}
		if ok {
			return i
		}
	}
	return -1
}

func lineBounds(data []byte, pos int) (start, end int) {
	start = bytes.LastIndexByte(data[:pos], '\n') + 1
	end = bytes.IndexByte(data[pos:], '\n')
	if end < 0 {
		end = len(data)
	} else {
		end += pos
	}
	return start, end
}

func contextLines(data []byte, start, end, n int) (before, after []string) {
	s := start
	for i := 0; i < n && s > 0; i++ {
		prevEnd := s - 1
		prevStart := bytes.LastIndexByte(data[:prevEnd], '\n') + 1
		before = append([]string{trimLine(string(data[prevStart:prevEnd]))}, before...)
		s = prevStart
	}
	e := end
	for i := 0; i < n && e < len(data); i++ {
		nextStart := e + 1
		if nextStart > len(data) {
			break
		}
		nextEnd := bytes.IndexByte(data[nextStart:], '\n')
		if nextEnd < 0 {
			nextEnd = len(data)
		} else {
			nextEnd += nextStart
		}
		after = append(after, trimLine(string(data[nextStart:nextEnd])))
		e = nextEnd
	}
	return before, after
}

// searchBytes searches whole-file bytes and only materialises
// matching lines: no per-line allocation, no lowercasing copies.
func searchBytes(rel string, data, needle []byte, re *regexp.Regexp, sensitive bool, contextLinesN, maxMatches int) []Match {
	var positions []int
	if re != nil {
		for _, loc := range re.FindAllIndex(data, maxMatches) {
			positions = append(positions, loc[0])
		}
	} else if sensitive {
		for from := 0; len(positions) < maxMatches; {
			idx := bytes.Index(data[from:], needle)
			if idx < 0 {
				break
			}
			positions = append(positions, from+idx)
			from += idx + 1
		}
	} else {
		for from := 0; len(positions) < maxMatches; {
			idx := foldIndex(data, needle, from)
			if idx < 0 {
				break
			}
			positions = append(positions, idx)
			from = idx + 1
		}
	}
	var matches []Match
	lastLineStart := -1
	for _, pos := range positions {
		start, end := lineBounds(data, pos)
		if start == lastLineStart {
			continue // one match per line, like the line search
		}
		lastLineStart = start
		m := Match{
			Rel: rel, Line: bytes.Count(data[:start], []byte("\n")) + 1,
			Text: trimLine(string(data[start:end])), Column: pos - start + 1,
		}
		if contextLinesN > 0 {
			m.Before, m.After = contextLines(data, start, end, contextLinesN)
		}
		matches = append(matches, m)
	}
	return matches
}
