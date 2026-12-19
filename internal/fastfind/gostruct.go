package fastfind

import (
	"context"
	"fmt"
	"go/ast"
	"go/format"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"
	"unicode"
)

// GoHit is one structural finding in Go code: a declaration or a
// call, found by parsing the syntax tree, never by guessing with
// text search. This is the ast-grep idea reimplemented with the
// standard library's own Go parser: no tree-sitter grammars to
// ship inside a phone binary.
type GoHit struct {
	Rel  string
	Line int
	Kind string // "función", "método", "tipo", "llamada"
	Name string
	Text string
}

// GoSearchResult carries hits plus coverage honesty.
type GoSearchResult struct {
	Hits      []GoHit
	Files     int
	ParseErrs int
	Truncated bool
	Elapsed   time.Duration
	Workers   int
}

func goFiles(ctx context.Context, root string, opts Options) ([]Entry, WalkResult, error) {
	walk, err := Walk(ctx, root, opts)
	if err != nil {
		return nil, walk, err
	}
	var out []Entry
	for _, e := range walk.Files {
		if strings.HasSuffix(strings.ToLower(e.Rel), ".go") {
			out = append(out, e)
		}
	}
	return out, walk, nil
}

// SearchGo finds declarations of name (functions, methods, types)
// and calls to name across the Go files under root. An empty name
// lists every function declaration, capped honestly.
func SearchGo(ctx context.Context, root, name string, opts Options) (GoSearchResult, error) {
	start := time.Now()
	files, walk, err := goFiles(ctx, root, opts)
	if err != nil {
		return GoSearchResult{}, err
	}
	res := GoSearchResult{Files: len(files), Truncated: walk.Truncated, Workers: walk.Workers}
	type partial struct {
		hits     []GoHit
		parseErr bool
	}
	jobs := make(chan Entry, 64)
	out := make(chan partial, 64)
	var wg sync.WaitGroup
	for i := 0; i < walk.Workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for e := range jobs {
				if ctx.Err() != nil {
					return
				}
				fset := token.NewFileSet()
				file, err := parser.ParseFile(fset, e.Path, nil, parser.SkipObjectResolution)
				if err != nil {
					out <- partial{parseErr: true}
					continue
				}
				var hits []GoHit
				line := func(p token.Pos) int { return fset.Position(p).Line }
				for _, decl := range file.Decls {
					switch d := decl.(type) {
					case *ast.FuncDecl:
						if name == "" || d.Name.Name == name {
							kind := "función"
							if d.Recv != nil {
								kind = "método"
							}
							hits = append(hits, GoHit{Rel: e.Rel, Line: line(d.Pos()),
								Kind: kind, Name: d.Name.Name,
								Text: "func " + d.Name.Name})
						}
					case *ast.GenDecl:
						if d.Tok == token.TYPE {
							for _, spec := range d.Specs {
								if ts, ok := spec.(*ast.TypeSpec); ok &&
									(name == "" || ts.Name.Name == name) {
									hits = append(hits, GoHit{Rel: e.Rel, Line: line(ts.Pos()),
										Kind: "tipo", Name: ts.Name.Name,
										Text: "type " + ts.Name.Name})
								}
							}
						}
					}
				}
				if name != "" {
					ast.Inspect(file, func(n ast.Node) bool {
						call, ok := n.(*ast.CallExpr)
						if !ok {
							return true
						}
						switch fun := call.Fun.(type) {
						case *ast.Ident:
							if fun.Name == name {
								hits = append(hits, GoHit{Rel: e.Rel, Line: line(call.Pos()),
									Kind: "llamada", Name: name, Text: name + "(…)"})
							}
						case *ast.SelectorExpr:
							if fun.Sel.Name == name {
								hits = append(hits, GoHit{Rel: e.Rel, Line: line(call.Pos()),
									Kind: "llamada", Name: name,
									Text: exprName(fun.X) + "." + name + "(…)"})
							}
						}
						return true
					})
				}
				out <- partial{hits: hits}
			}
		}()
	}
	go func() {
		for _, e := range files {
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
	for p := range out {
		if p.parseErr {
			res.ParseErrs++
			continue
		}
		res.Hits = append(res.Hits, p.hits...)
	}
	sort.Slice(res.Hits, func(i, j int) bool {
		if res.Hits[i].Rel != res.Hits[j].Rel {
			return res.Hits[i].Rel < res.Hits[j].Rel
		}
		return res.Hits[i].Line < res.Hits[j].Line
	})
	if len(res.Hits) > 300 {
		res.Hits = res.Hits[:300]
		res.Truncated = true
	}
	res.Elapsed = time.Since(start)
	return res, ctx.Err()
}

func exprName(e ast.Expr) string {
	switch x := e.(type) {
	case *ast.Ident:
		return x.Name
	case *ast.SelectorExpr:
		return exprName(x.X) + "." + x.Sel.Name
	default:
		return "…"
	}
}

// RenamePlan is the dry-run of a mass rename: what would change,
// where, and how many times. Nothing is written from a plan.
type RenamePlan struct {
	Old, New string
	Files    []string
	Edits    int
	Decls    int
	Calls    int
}

func validGoIdent(s string) bool {
	if s == "" || token.Lookup(s).IsKeyword() {
		return false
	}
	for i, r := range s {
		if r == '_' || unicode.IsLetter(r) || (i > 0 && unicode.IsDigit(r)) {
			continue
		}
		return false
	}
	return true
}

type renameEdit struct {
	path       string
	start, end int
}

func planRename(ctx context.Context, root, oldName, newName string, opts Options) (RenamePlan, []renameEdit, error) {
	plan := RenamePlan{Old: oldName, New: newName}
	if !validGoIdent(oldName) || !validGoIdent(newName) {
		return plan, nil, fmt.Errorf("nombres no válidos para Go: %q → %q", oldName, newName)
	}
	if oldName == newName {
		return plan, nil, fmt.Errorf("el nombre nuevo es el mismo que el viejo")
	}
	files, _, err := goFiles(ctx, root, opts)
	if err != nil {
		return plan, nil, err
	}
	var edits []renameEdit
	fileSet := map[string]bool{}
	for _, e := range files {
		if err := ctx.Err(); err != nil {
			return plan, nil, err
		}
		src, err := os.ReadFile(e.Path)
		if err != nil || len(src) > 4<<20 {
			continue
		}
		fset := token.NewFileSet()
		file, err := parser.ParseFile(fset, e.Path, src, parser.SkipObjectResolution)
		if err != nil {
			continue
		}
		// Refuse when the new name is already declared at package
		// level in the same package: renaming into a collision
		// would break the build silently.
		for _, decl := range file.Decls {
			if fd, ok := decl.(*ast.FuncDecl); ok && fd.Recv == nil && fd.Name.Name == newName {
				return plan, nil, fmt.Errorf("ya existe una función %s en %s; no renombro encima", newName, e.Rel)
			}
		}
		add := func(id *ast.Ident, isDecl bool) {
			pos := fset.Position(id.Pos())
			edits = append(edits, renameEdit{path: e.Path,
				start: pos.Offset, end: pos.Offset + len(oldName)})
			fileSet[e.Rel] = true
			if isDecl {
				plan.Decls++
			} else {
				plan.Calls++
			}
		}
		for _, decl := range file.Decls {
			if fd, ok := decl.(*ast.FuncDecl); ok && fd.Recv == nil && fd.Name.Name == oldName {
				add(fd.Name, true)
			}
		}
		ast.Inspect(file, func(n ast.Node) bool {
			call, ok := n.(*ast.CallExpr)
			if !ok {
				return true
			}
			if id, ok := call.Fun.(*ast.Ident); ok && id.Name == oldName {
				add(id, false)
			}
			return true
		})
	}
	if plan.Decls == 0 {
		return plan, nil, fmt.Errorf("no encontré la declaración de la función %s en esa carpeta", oldName)
	}
	plan.Edits = len(edits)
	for f := range fileSet {
		plan.Files = append(plan.Files, f)
	}
	sort.Strings(plan.Files)
	return plan, edits, nil
}

// PlanRenameGo dry-runs renaming a package-level Go function and
// its plain call sites. Methods and selector calls are left
// alone on purpose: they may belong to other packages.
func PlanRenameGo(ctx context.Context, root, oldName, newName string, opts Options) (RenamePlan, error) {
	plan, _, err := planRename(ctx, root, oldName, newName, opts)
	return plan, err
}

// ApplyRenameGo executes a previously planned rename. The caller
// must have the owner's explicit confirmation. Every touched
// file is gofmt-checked before writing, writes are atomic per
// file, and any failure rolls every file back to its original
// bytes. It never runs a shell.
func ApplyRenameGo(ctx context.Context, root, oldName, newName string, opts Options) (RenamePlan, error) {
	plan, edits, err := planRename(ctx, root, oldName, newName, opts)
	if err != nil {
		return plan, err
	}
	byFile := map[string][]renameEdit{}
	for _, ed := range edits {
		byFile[ed.path] = append(byFile[ed.path], ed)
	}
	type pending struct {
		path string
		orig []byte
		next []byte
		mode os.FileMode
	}
	var pend []pending
	for path, eds := range byFile {
		orig, err := os.ReadFile(path)
		if err != nil {
			return plan, err
		}
		st, err := os.Stat(path)
		if err != nil {
			return plan, err
		}
		sort.Slice(eds, func(i, j int) bool { return eds[i].start > eds[j].start })
		next := append([]byte{}, orig...)
		for _, ed := range eds {
			if ed.end > len(next) || string(next[ed.start:ed.end]) != oldName {
				return plan, fmt.Errorf("el archivo %s cambió desde el plan; no toco nada", filepath.Base(path))
			}
			next = append(next[:ed.start], append([]byte(newName), next[ed.end:]...)...)
		}
		formatted, err := format.Source(next)
		if err != nil {
			return plan, fmt.Errorf("el resultado no compila como Go en %s: %w", filepath.Base(path), err)
		}
		pend = append(pend, pending{path: path, orig: orig, next: formatted, mode: st.Mode()})
	}
	rollback := func(upto int) {
		for i := 0; i < upto; i++ {
			_ = os.WriteFile(pend[i].path, pend[i].orig, pend[i].mode)
		}
	}
	for i, p := range pend {
		if err := ctx.Err(); err != nil {
			rollback(i)
			return plan, err
		}
		tmp := p.path + ".chase-tmp"
		if err := os.WriteFile(tmp, p.next, p.mode); err != nil {
			rollback(i)
			return plan, err
		}
		if err := os.Rename(tmp, p.path); err != nil {
			_ = os.Remove(tmp)
			rollback(i)
			return plan, err
		}
	}
	return plan, nil
}
