// Package fastfind gives Chase five local file capabilities in
// native Go, harvested as ideas (never copied code) after studying
// ripgrep, fd, ast-grep, tokei and hyperfine in their own sources:
//
//   - fast text search with a bounded worker crew and short context
//   - file finding by name, extension, size and date
//   - project/folder statistics counted in parallel
//   - a before/after measurer with repetitions and variation
//   - structural search for Go code with go/parser and go/ast
//
// Everything runs inside the owner's authorised folders, at
// 0 model tokens, with no external binaries to install: the same
// code ships in the Windows, Linux, macOS, Termux and APK builds.
package fastfind

import (
	"context"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"sync"
)

// Options controls every walk. The zero value is the safe,
// token-saving default: hidden files skipped, ignore files
// respected, symlinks not followed, bounded crew.
type Options struct {
	Workers       int  // 0 = bounded by CPU, capped for phones
	MaxFiles      int  // 0 = default cap; stops the walk honestly
	MaxDepth      int  // 0 = unlimited
	IncludeHidden bool // search dotfiles too
	NoIgnore      bool // ignore .gitignore/.ignore/.chaseignore
	FollowSymlink bool // follow symlinked dirs (cycle-guarded)
}

// Entry is one file or directory found by the walk.
type Entry struct {
	Path    string // absolute
	Rel     string // relative to root, slash-separated
	Size    int64
	ModUnix int64
	IsDir   bool
}

func (o Options) workers() int {
	if o.Workers > 0 {
		if o.Workers > 16 {
			return 16
		}
		return o.Workers
	}
	n := runtime.GOMAXPROCS(0)
	if n > 8 {
		n = 8
	}
	if n < 1 {
		n = 1
	}
	return n
}

func (o Options) maxFiles() int {
	if o.MaxFiles > 0 {
		return o.MaxFiles
	}
	return 200000
}

var vcsDirs = map[string]bool{".git": true, ".hg": true, ".svn": true, ".bzr": true, ".jj": true}

// WalkResult reports what the walk saw, including what it skipped,
// so answers can be honest about coverage.
type WalkResult struct {
	Root      string
	Files     []Entry
	Dirs      []Entry
	Skipped   int  // ignored, hidden, vcs or unreadable entries
	Truncated bool // MaxFiles reached
	Workers   int
}

// ignoreSet is a stack of gitignore-style rules from nested
// .gitignore/.ignore/.chaseignore files, evaluated last-match-wins
// with negation, like ripgrep and fd do through the ignore crate.
type ignoreRule struct {
	base     string // slash rel dir the rule file lives in ("" = root)
	pattern  string
	negate   bool
	dirOnly  bool
	anchored bool
}

type ignoreSet struct{ rules []ignoreRule }

func parseIgnoreFile(base, path string) []ignoreRule {
	data, err := os.ReadFile(path)
	if err != nil || len(data) > 1<<20 {
		return nil
	}
	var out []ignoreRule
	for _, line := range strings.Split(string(data), "\n") {
		line = strings.TrimRight(line, "\r")
		if strings.HasPrefix(line, "#") {
			continue
		}
		line = strings.TrimRight(line, " ")
		if line == "" {
			continue
		}
		r := ignoreRule{base: base}
		if strings.HasPrefix(line, "!") {
			r.negate = true
			line = line[1:]
		} else if strings.HasPrefix(line, `\!`) || strings.HasPrefix(line, `\#`) {
			line = line[1:]
		}
		if strings.HasSuffix(line, "/") {
			r.dirOnly = true
			line = strings.TrimSuffix(line, "/")
		}
		if strings.HasPrefix(line, "/") {
			r.anchored = true
			line = strings.TrimPrefix(line, "/")
		} else if strings.Contains(strings.TrimSuffix(line, "/"), "/") {
			r.anchored = true
		}
		r.pattern = line
		if r.pattern != "" {
			out = append(out, r)
		}
	}
	return out
}

// matchGlob matches a gitignore pattern against a slash path,
// supporting **, * and ? per segment.
func matchGlob(pattern, path string) bool {
	pp := strings.Split(pattern, "/")
	sp := strings.Split(path, "/")
	return matchSegs(pp, sp)
}

func matchSegs(pp, sp []string) bool {
	for len(pp) > 0 {
		if pp[0] == "**" {
			if len(pp) == 1 {
				return true
			}
			for i := 0; i <= len(sp); i++ {
				if matchSegs(pp[1:], sp[i:]) {
					return true
				}
			}
			return false
		}
		if len(sp) == 0 {
			return false
		}
		ok, err := filepath.Match(pp[0], sp[0])
		if err != nil || !ok {
			return false
		}
		pp, sp = pp[1:], sp[1:]
	}
	return len(sp) == 0
}

func (s *ignoreSet) ignored(rel string, isDir bool) bool {
	ignored := false
	for _, r := range s.rules {
		if r.dirOnly && !isDir {
			// A dir-only rule also ignores everything under it;
			// the walk prunes the dir itself, so files under it
			// are never seen. Files are not matched directly.
			continue
		}
		sub := rel
		if r.base != "" {
			if !strings.HasPrefix(rel, r.base+"/") {
				continue
			}
			sub = strings.TrimPrefix(rel, r.base+"/")
		}
		matched := false
		if r.anchored {
			matched = matchGlob(r.pattern, sub) || matchGlob(r.pattern+"/**", sub)
		} else {
			// Unanchored: matches any trailing segment run.
			segs := strings.Split(sub, "/")
			for i := 0; i < len(segs); i++ {
				if matchGlob(r.pattern, strings.Join(segs[i:], "/")) {
					matched = true
					break
				}
			}
		}
		if matched {
			ignored = !r.negate
		}
	}
	return ignored
}

func (s *ignoreSet) extend(base, dir string) *ignoreSet {
	rules := append([]ignoreRule{}, s.rules...)
	for _, name := range []string{".gitignore", ".ignore", ".chaseignore"} {
		rules = append(rules, parseIgnoreFile(base, filepath.Join(dir, name))...)
	}
	return &ignoreSet{rules: rules}
}

// Walk traverses root with a bounded crew of directory workers
// (fd's parallel walk, reimplemented): directories are jobs,
// results are collected and sorted so output is deterministic
// regardless of which worker finished first.
func Walk(ctx context.Context, root string, opts Options) (WalkResult, error) {
	abs, err := filepath.Abs(root)
	if err != nil {
		return WalkResult{}, err
	}
	info, err := os.Stat(abs)
	if err != nil {
		return WalkResult{}, err
	}
	res := WalkResult{Root: abs, Workers: opts.workers()}
	if !info.IsDir() {
		res.Files = append(res.Files, Entry{Path: abs, Rel: filepath.Base(abs),
			Size: info.Size(), ModUnix: info.ModTime().Unix()})
		return res, nil
	}

	type job struct {
		dir   string
		rel   string
		depth int
		ig    *ignoreSet
	}
	jobs := make(chan job, 256)
	var mu sync.Mutex
	var wg sync.WaitGroup
	seenReal := map[string]bool{}
	stop := func() bool {
		mu.Lock()
		defer mu.Unlock()
		return res.Truncated
	}
	// Enqueue acotado con backpressure (P1): antes cada
	// directorio lanzaba una goroutine que esperaba cupo en el
	// canal — un árbol grande acumulaba miles de goroutines
	// esperando. Ahora, si la cola está llena, el propio worker
	// procesa el subdirectorio en línea (recursión acotada por
	// la profundidad del árbol): cero goroutines extra y la
	// presión la absorbe quien produce, sin deadlock porque
	// procesar en línea siempre avanza.
	var processJob func(j job)
	enqueue := func(j job) {
		if ctx.Err() != nil {
			return
		}
		wg.Add(1)
		select {
		case jobs <- j:
		default:
			processJob(j)
		}
	}

	rootIgnore := &ignoreSet{}
	if !opts.NoIgnore {
		rootIgnore = rootIgnore.extend("", abs)
	}

	processJob = func(j job) {
		func() {
			defer wg.Done()
			if ctx.Err() != nil || stop() {
				return
			}
			entries, err := os.ReadDir(j.dir)
			if err != nil {
				mu.Lock()
				res.Skipped++
				mu.Unlock()
				return
			}
			ig := j.ig
			if !opts.NoIgnore && j.rel != "" {
				// Only pay for ignore files that exist:
				// the directory listing already told us.
				for _, e := range entries {
					if e.Name() == ".gitignore" || e.Name() == ".ignore" || e.Name() == ".chaseignore" {
						ig = ig.extend(j.rel, j.dir)
						break
					}
				}
			}
			for _, e := range entries {
				name := e.Name()
				rel := name
				if j.rel != "" {
					rel = j.rel + "/" + name
				}
				isDir := e.IsDir()
				if e.Type()&os.ModeSymlink != 0 {
					if !opts.FollowSymlink {
						// Symlinked files are listed (search
						// reads through them once); symlinked
						// dirs are not descended by default,
						// like ripgrep and fd.
						if st, err := os.Stat(filepath.Join(j.dir, name)); err == nil && !st.IsDir() {
							isDir = false
						} else {
							mu.Lock()
							res.Skipped++
							mu.Unlock()
							continue
						}
					} else if st, err := os.Stat(filepath.Join(j.dir, name)); err == nil {
						isDir = st.IsDir()
					}
				}
				if vcsDirs[name] && isDir {
					mu.Lock()
					res.Skipped++
					mu.Unlock()
					continue
				}
				if !opts.IncludeHidden && strings.HasPrefix(name, ".") && name != "." {
					mu.Lock()
					res.Skipped++
					mu.Unlock()
					continue
				}
				if !opts.NoIgnore && ig.ignored(rel, isDir) {
					mu.Lock()
					res.Skipped++
					mu.Unlock()
					continue
				}
				full := filepath.Join(j.dir, name)
				if isDir {
					mu.Lock()
					res.Dirs = append(res.Dirs, Entry{Path: full, Rel: rel, IsDir: true})
					mu.Unlock()
					if opts.MaxDepth > 0 && j.depth+1 >= opts.MaxDepth {
						continue
					}
					if opts.FollowSymlink {
						if real, err := filepath.EvalSymlinks(full); err == nil {
							mu.Lock()
							if seenReal[real] {
								res.Skipped++
								mu.Unlock()
								continue
							}
							seenReal[real] = true
							mu.Unlock()
						}
					}
					enqueue(job{dir: full, rel: rel, depth: j.depth + 1, ig: ig})
					continue
				}
				fi, err := e.Info()
				if err != nil {
					mu.Lock()
					res.Skipped++
					mu.Unlock()
					continue
				}
				mu.Lock()
				if len(res.Files) >= opts.maxFiles() {
					res.Truncated = true
					mu.Unlock()
					continue
				}
				res.Files = append(res.Files, Entry{
					Path: full, Rel: rel, Size: fi.Size(),
					ModUnix: fi.ModTime().Unix(),
				})
				mu.Unlock()
			}
		}()
	}
	for i := 0; i < res.Workers; i++ {
		go func() {
			for j := range jobs {
				processJob(j)
			}
		}()
	}
	enqueue(job{dir: abs, rel: "", depth: 0, ig: rootIgnore})
	wg.Wait()
	close(jobs)
	if err := ctx.Err(); err != nil {
		return res, err
	}
	sort.Slice(res.Files, func(i, j int) bool { return res.Files[i].Rel < res.Files[j].Rel })
	sort.Slice(res.Dirs, func(i, j int) bool { return res.Dirs[i].Rel < res.Dirs[j].Rel })
	return res, nil
}
