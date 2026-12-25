// Package repomap builds a compact, token-budgeted architectural map
// of a repository using Go's stdlib AST parser (for .go files) and
// lightweight symbol extractors (for Python, JS/TS, Rust, Java, C/C++).
// Zero external dependencies, 0 LLM tokens, read-only.
package repomap

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

// FileSummary holds extracted symbols for a single source file.
type FileSummary struct {
	Path    string   `json:"path"`
	Lang    string   `json:"lang"`
	Lines   int      `json:"lines"`
	Symbols []string `json:"symbols"`
	Imports []string `json:"imports,omitempty"`
	Score   int      `json:"score"`
}

// Options configures repo map generation.
type Options struct {
	MaxTokens int // rough estimate (1 token ≈ 4 chars); default 1600
	MaxFiles  int // default 80
	MaxSyms   int // per-file cap; default 24
}

var skipDirs = map[string]bool{
	".git": true, "node_modules": true, "vendor": true, ".venv": true,
	"venv": true, "dist": true, "build": true, "target": true, ".chase": true,
}

var (
	rePySym = regexp.MustCompile(`(?m)^(?:class|async\s+def|def)\s+([A-Za-z_][A-Za-z0-9_]*)`)
	reJSSym = regexp.MustCompile(`(?m)^(?:export\s+)?(?:default\s+)?(?:class|interface|type|async\s+function|function)\s+([A-Za-z_$][A-Za-z0-9_$]*)`)
	reRsSym = regexp.MustCompile(`(?m)^(?:pub(?:\([^)]*\))?\s+)?(?:async\s+)?(?:fn|struct|enum|trait)\s+([A-Za-z_][A-Za-z0-9_]*)`)
	reJvSym = regexp.MustCompile(`(?m)^\s*(?:public|protected|private)?\s*(?:static\s+)?(?:final\s+)?(?:class|interface|enum|record)\s+([A-Za-z_][A-Za-z0-9_]*)`)
)

// Build walks root, extracts symbols, ranks files by centrality/symbol
// density, and returns summaries ordered by relevance.
func Build(root string, opts Options) ([]FileSummary, error) {
	if opts.MaxTokens <= 0 {
		opts.MaxTokens = 1600
	}
	if opts.MaxFiles <= 0 {
		opts.MaxFiles = 80
	}
	if opts.MaxSyms <= 0 {
		opts.MaxSyms = 24
	}
	absRoot, err := filepath.Abs(root)
	if err != nil {
		return nil, err
	}
	var out []FileSummary
	importCount := map[string]int{}

	err = filepath.WalkDir(absRoot, func(p string, d os.DirEntry, werr error) error {
		if werr != nil {
			return nil
		}
		if d.IsDir() {
			if skipDirs[d.Name()] {
				return filepath.SkipDir
			}
			return nil
		}
		name := d.Name()
		if strings.HasSuffix(name, "_test.go") {
			return nil
		}
		info, ierr := d.Info()
		if ierr != nil || info.Size() > 1<<20 {
			return nil
		}
		ext := strings.ToLower(filepath.Ext(name))
		lang := langForExt(ext)
		if lang == "" {
			return nil
		}
		data, rerr := os.ReadFile(p)
		if rerr != nil {
			return nil
		}
		rel, _ := filepath.Rel(absRoot, p)
		rel = filepath.ToSlash(rel)
		lines := strings.Count(string(data), "\n") + 1
		var syms, imps []string
		if lang == "go" {
			syms, imps = extractGo(data)
			for _, imp := range imps {
				importCount[imp]++
			}
		} else {
			syms = extractRegex(lang, string(data))
		}
		if len(syms) == 0 {
			return nil
		}
		if len(syms) > opts.MaxSyms {
			syms = syms[:opts.MaxSyms]
		}
		out = append(out, FileSummary{
			Path:    rel,
			Lang:    lang,
			Lines:   lines,
			Symbols: syms,
			Imports: imps,
			Score:   len(syms),
		})
		return nil
	})
	if err != nil {
		return nil, err
	}
	// Boost files whose directory/package name is imported frequently.
	for i := range out {
		if out[i].Lang == "go" {
			dir := filepath.ToSlash(filepath.Dir(out[i].Path))
			for imp, cnt := range importCount {
				if dir != "." && strings.HasSuffix(imp, "/"+dir) {
					out[i].Score += cnt * 3
				}
			}
		}
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Score != out[j].Score {
			return out[i].Score > out[j].Score
		}
		return out[i].Path < out[j].Path
	})
	if len(out) > opts.MaxFiles {
		out = out[:opts.MaxFiles]
	}
	return out, nil
}

// Render formats summaries under a hard approximate token budget.
func Render(summaries []FileSummary, maxTokens int) string {
	if maxTokens <= 0 {
		maxTokens = 1600
	}
	maxChars := maxTokens * 4
	var b strings.Builder
	b.WriteString("# RepoMap\n")
	for _, s := range summaries {
		line := s.Path + " (" + s.Lang + "): " + strings.Join(s.Symbols, ", ") + "\n"
		if b.Len()+len(line) > maxChars {
			b.WriteString("... (truncado por presupuesto de tokens)\n")
			break
		}
		b.WriteString(line)
	}
	return b.String()
}

func langForExt(ext string) string {
	switch ext {
	case ".go":
		return "go"
	case ".py":
		return "py"
	case ".js", ".mjs", ".cjs", ".ts", ".tsx", ".jsx":
		return "js"
	case ".rs":
		return "rs"
	case ".java":
		return "java"
	default:
		return ""
	}
}

func extractGo(src []byte) (syms []string, imports []string) {
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, "", src, 0)
	if err != nil {
		return nil, nil
	}
	for _, imp := range f.Imports {
		imports = append(imports, strings.Trim(imp.Path.Value, `"`))
	}
	for _, decl := range f.Decls {
		switch d := decl.(type) {
		case *ast.FuncDecl:
			if d.Name == nil {
				continue
			}
			if d.Recv != nil && len(d.Recv.List) > 0 {
				syms = append(syms, "func "+recvType(d.Recv.List[0].Type)+"."+d.Name.Name)
			} else {
				syms = append(syms, "func "+d.Name.Name)
			}
		case *ast.GenDecl:
			for _, sp := range d.Specs {
				if ts, ok := sp.(*ast.TypeSpec); ok && ts.Name != nil {
					syms = append(syms, "type "+ts.Name.Name)
				}
			}
		}
	}
	return syms, imports
}

func recvType(expr ast.Expr) string {
	switch t := expr.(type) {
	case *ast.StarExpr:
		return "*" + recvType(t.X)
	case *ast.Ident:
		return t.Name
	default:
		return ""
	}
}

func extractRegex(lang, text string) []string {
	var re *regexp.Regexp
	switch lang {
	case "py":
		re = rePySym
	case "js":
		re = reJSSym
	case "rs":
		re = reRsSym
	case "java":
		re = reJvSym
	default:
		return nil
	}
	matches := re.FindAllStringSubmatch(text, -1)
	seen := map[string]bool{}
	var out []string
	for _, m := range matches {
		if len(m) >= 2 && !seen[m[1]] {
			seen[m[1]] = true
			out = append(out, m[1])
		}
	}
	return out
}
