package fastfind

import (
	"context"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"
)

// LangStat is one language row, tokei-style.
type LangStat struct {
	Language string
	Files    int
	Code     int
	Comments int
	Blanks   int
	Bytes    int64
}

// StatsResult is the whole folder map.
type StatsResult struct {
	Languages []LangStat
	Files     int
	Code      int
	Comments  int
	Blanks    int
	Bytes     int64
	Binary    int
	Generated int
	Minified  int
	Unknown   int
	Skipped   int
	Truncated bool
	Elapsed   time.Duration
	Workers   int
}

type langDef struct {
	name       string
	line       []string
	blockStart string
	blockEnd   string
	nested     bool
}

var langByExt = map[string]langDef{
	"go":     {"Go", []string{"//"}, "/*", "*/", false},
	"rs":     {"Rust", []string{"//"}, "/*", "*/", true},
	"py":     {"Python", []string{"#"}, `"""`, `"""`, false},
	"js":     {"JavaScript", []string{"//"}, "/*", "*/", false},
	"ts":     {"TypeScript", []string{"//"}, "/*", "*/", false},
	"jsx":    {"JavaScript", []string{"//"}, "/*", "*/", false},
	"tsx":    {"TypeScript", []string{"//"}, "/*", "*/", false},
	"java":   {"Java", []string{"//"}, "/*", "*/", false},
	"kt":     {"Kotlin", []string{"//"}, "/*", "*/", true},
	"swift":  {"Swift", []string{"//"}, "/*", "*/", true},
	"c":      {"C", []string{"//"}, "/*", "*/", false},
	"h":      {"C", []string{"//"}, "/*", "*/", false},
	"cpp":    {"C++", []string{"//"}, "/*", "*/", false},
	"cc":     {"C++", []string{"//"}, "/*", "*/", false},
	"hpp":    {"C++", []string{"//"}, "/*", "*/", false},
	"cs":     {"C#", []string{"//"}, "/*", "*/", false},
	"rb":     {"Ruby", []string{"#"}, "=begin", "=end", false},
	"php":    {"PHP", []string{"//", "#"}, "/*", "*/", false},
	"sh":     {"Shell", []string{"#"}, "", "", false},
	"bash":   {"Shell", []string{"#"}, "", "", false},
	"zsh":    {"Shell", []string{"#"}, "", "", false},
	"ps1":    {"PowerShell", []string{"#"}, "<#", "#>", false},
	"html":   {"HTML", nil, "<!--", "-->", false},
	"htm":    {"HTML", nil, "<!--", "-->", false},
	"css":    {"CSS", nil, "/*", "*/", false},
	"scss":   {"CSS", []string{"//"}, "/*", "*/", false},
	"sql":    {"SQL", []string{"--"}, "/*", "*/", false},
	"lua":    {"Lua", []string{"--"}, "--[[", "]]", false},
	"hs":     {"Haskell", []string{"--"}, "{-", "-}", true},
	"scala":  {"Scala", []string{"//"}, "/*", "*/", true},
	"md":     {"Markdown", nil, "<!--", "-->", false},
	"txt":    {"Texto", nil, "", "", false},
	"json":   {"JSON", nil, "", "", false},
	"yaml":   {"YAML", []string{"#"}, "", "", false},
	"yml":    {"YAML", []string{"#"}, "", "", false},
	"toml":   {"TOML", []string{"#"}, "", "", false},
	"xml":    {"XML", nil, "<!--", "-->", false},
	"csv":    {"CSV", nil, "", "", false},
	"r":      {"R", []string{"#"}, "", "", false},
	"jl":     {"Julia", []string{"#"}, "#=", "=#", true},
	"ex":     {"Elixir", []string{"#"}, "", "", false},
	"erl":    {"Erlang", []string{"%"}, "", "", false},
	"pl":     {"Perl", []string{"#"}, "", "", false},
	"dart":   {"Dart", []string{"//"}, "/*", "*/", false},
	"vue":    {"Vue", nil, "<!--", "-->", false},
	"svelte": {"Svelte", nil, "<!--", "-->", false},
}

var langByName = map[string]langDef{
	"dockerfile": {"Dockerfile", []string{"#"}, "", "", false},
	"makefile":   {"Makefile", []string{"#"}, "", "", false},
	"go.mod":     {"Go module", []string{"//"}, "", "", false},
	".gitignore": {"Gitignore", []string{"#"}, "", "", false},
}

func detectLang(e Entry) (langDef, bool) {
	base := strings.ToLower(filepath.Base(e.Rel))
	if d, ok := langByName[base]; ok {
		return d, true
	}
	ext := strings.ToLower(strings.TrimPrefix(filepath.Ext(base), "."))
	if d, ok := langByExt[ext]; ok {
		return d, true
	}
	// Shebang detection for extensionless scripts, like tokei.
	if ext == "" && e.Size > 0 && e.Size < 1<<20 {
		if f, err := os.Open(e.Path); err == nil {
			buf := make([]byte, 128)
			n, _ := f.Read(buf)
			f.Close()
			head := string(buf[:n])
			if strings.HasPrefix(head, "#!") {
				switch {
				case strings.Contains(head, "python"):
					return langByExt["py"], true
				case strings.Contains(head, "node"):
					return langByExt["js"], true
				case strings.Contains(head, "ruby"):
					return langByExt["rb"], true
				case strings.Contains(head, "sh"):
					return langByExt["sh"], true
				}
			}
		}
	}
	return langDef{}, false
}

func countFile(e Entry, d langDef) (code, comments, blanks int, binary, generated, minified bool) {
	data, err := os.ReadFile(e.Path)
	if err != nil {
		return 0, 0, 0, true, false, false
	}
	sample := data
	if len(sample) > 8192 {
		sample = sample[:8192]
	}
	if isBinary(sample) {
		return 0, 0, 0, true, false, false
	}
	depth := 0
	lines := 0
	for len(data) > 0 {
		var raw []byte
		if idx := indexByte(data, '\n'); idx >= 0 {
			raw, data = data[:idx], data[idx+1:]
		} else {
			raw, data = data, nil
		}
		lines++
		if lines <= 5 {
			head := string(raw)
			if strings.Contains(head, "Code generated") && strings.Contains(head, "DO NOT EDIT") ||
				strings.Contains(head, "@generated") {
				generated = true
			}
		}
		line := trimSpaceBytes(raw)
		if len(line) == 0 {
			if depth > 0 {
				comments++
			} else {
				blanks++
			}
			continue
		}
		if depth > 0 {
			comments++
			if d.nested && d.blockStart != "" {
				depth += countSub(line, d.blockStart)
			}
			if d.blockEnd != "" && containsSub(line, d.blockEnd) {
				depth -= countSub(line, d.blockEnd)
				if depth < 0 {
					depth = 0
				}
				if idx := lastIndexSub(line, d.blockEnd); idx >= 0 {
					if rest := trimSpaceBytes(line[idx+len(d.blockEnd):]); len(rest) > 0 && depth == 0 {
						code++
					}
				}
			}
			continue
		}
		isLineComment := false
		for _, p := range d.line {
			if hasPrefixStr(line, p) {
				isLineComment = true
				break
			}
		}
		if isLineComment {
			comments++
			continue
		}
		if d.blockStart != "" && hasPrefixStr(line, d.blockStart) {
			comments++
			rest := line[len(d.blockStart):]
			if d.blockEnd == "" || !containsSub(rest, d.blockEnd) {
				depth = 1
			}
			continue
		}
		code++
		if d.blockStart != "" && d.blockEnd != "" {
			if idx := indexSub(line, d.blockStart); idx >= 0 &&
				!containsSub(line[idx+len(d.blockStart):], d.blockEnd) {
				depth = 1
			}
		}
	}
	if lines > 0 && e.Size/int64(lines) > 300 {
		minified = true
	}
	return code, comments, blanks, false, generated, minified
}

func indexByte(b []byte, c byte) int {
	for i, x := range b {
		if x == c {
			return i
		}
	}
	return -1
}

func trimSpaceBytes(b []byte) []byte {
	for len(b) > 0 && (b[0] == ' ' || b[0] == '\t' || b[0] == '\r') {
		b = b[1:]
	}
	for len(b) > 0 && (b[len(b)-1] == ' ' || b[len(b)-1] == '\t' || b[len(b)-1] == '\r') {
		b = b[:len(b)-1]
	}
	return b
}

func hasPrefixStr(b []byte, prefix string) bool {
	return len(b) >= len(prefix) && string(b[:len(prefix)]) == prefix
}

func indexSub(b []byte, sub string) int {
	if len(sub) == 0 || len(b) < len(sub) {
		return -1
	}
	for i := 0; i+len(sub) <= len(b); i++ {
		if string(b[i:i+len(sub)]) == sub {
			return i
		}
	}
	return -1
}

func lastIndexSub(b []byte, sub string) int {
	for i := len(b) - len(sub); i >= 0; i-- {
		if string(b[i:i+len(sub)]) == sub {
			return i
		}
	}
	return -1
}

func containsSub(b []byte, sub string) bool { return indexSub(b, sub) >= 0 }

func countSub(b []byte, sub string) int {
	n := 0
	for {
		idx := indexSub(b, sub)
		if idx < 0 {
			return n
		}
		n++
		b = b[idx+len(sub):]
	}
}

// Stats counts files, code, comments and blanks per language
// with a bounded crew, tokei-style, over the same walk.
func Stats(ctx context.Context, root string, opts Options) (StatsResult, error) {
	start := time.Now()
	walk, err := Walk(ctx, root, opts)
	if err != nil {
		return StatsResult{}, err
	}
	res := StatsResult{Skipped: walk.Skipped, Truncated: walk.Truncated, Workers: walk.Workers}
	type partial struct {
		lang                   string
		code, comments, blanks int
		bytes                  int64
		binary                 bool
		generated              bool
		minified               bool
		known                  bool
	}
	jobs := make(chan Entry, 128)
	out := make(chan partial, 128)
	var wg sync.WaitGroup
	for i := 0; i < walk.Workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for e := range jobs {
				if ctx.Err() != nil {
					return
				}
				d, known := detectLang(e)
				if !known {
					out <- partial{bytes: e.Size}
					continue
				}
				code, comments, blanks, binary, generated, minified := countFile(e, d)
				out <- partial{lang: d.name, code: code, comments: comments,
					blanks: blanks, bytes: e.Size, binary: binary, generated: generated, minified: minified, known: true}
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
	go func() { wg.Wait(); close(out) }()
	byLang := map[string]*LangStat{}
	for p := range out {
		res.Files++
		res.Bytes += p.bytes
		if p.binary {
			res.Binary++
			continue
		}
		if p.generated {
			res.Generated++
		}
		if p.minified {
			res.Minified++
		}
		if !p.known {
			res.Unknown++
			continue
		}
		ls := byLang[p.lang]
		if ls == nil {
			ls = &LangStat{Language: p.lang}
			byLang[p.lang] = ls
		}
		ls.Files++
		ls.Code += p.code
		ls.Comments += p.comments
		ls.Blanks += p.blanks
		ls.Bytes += p.bytes
		res.Code += p.code
		res.Comments += p.comments
		res.Blanks += p.blanks
	}
	for _, ls := range byLang {
		res.Languages = append(res.Languages, *ls)
	}
	sort.Slice(res.Languages, func(i, j int) bool {
		if res.Languages[i].Code != res.Languages[j].Code {
			return res.Languages[i].Code > res.Languages[j].Code
		}
		return res.Languages[i].Language < res.Languages[j].Language
	})
	res.Elapsed = time.Since(start)
	return res, ctx.Err()
}
