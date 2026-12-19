package library

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/iglm/chase/internal/statefile"
)

// Scanning: walk the root recursively (lexical order, depth- and
// file-count-bounded, hidden/symlinks skipped unless opted in),
// collect the supported files, then process them in sorted relative
// path order so the primary alias of a duplicated document is
// deterministic. Each file independently reuses (size+mtime), reuses
// by hash, parses, duplicates an alias, or lands in Errors — one bad
// file never aborts the rest. Only root-level problems (missing root,
// root not a directory, context cancelled) return an error.

// globalTruncationNote marks documents whose chunks were cut by the
// library-wide caps; they are re-parsed if those caps change.
const globalTruncationNote = "fragmentos recortados por el límite global de la biblioteca"

type candidate struct {
	abs     string
	rel     string // slash-separated, relative to root
	format  string
	size    int64
	modTime time.Time
}

// Scan indexes root from scratch, in memory. Nothing is persisted;
// use EnsureIndex for the persistent JSON index with incremental
// reuse. Per-file failures land in Library.Errors and Report counts.
func Scan(root string, opts ...Option) (*Library, *Report, error) {
	return ScanContext(context.Background(), root, opts...)
}

// ScanContext is Scan with cancellation. A cancelled context returns
// ctx.Err() and no library; files already processed are discarded
// rather than presenting a partial index as complete.
func ScanContext(ctx context.Context, root string, opts ...Option) (*Library, *Report, error) {
	return scan(ctx, root, nil, resolveOptions(opts), nil)
}

// Ensure indexes root reusing and updating the default index file
// (root/.chase-library.json). Equivalent to EnsureIndex with
// DefaultIndexPath(root).
func Ensure(root string, opts ...Option) (*Library, *Report, error) {
	return EnsureIndex(root, DefaultIndexPath(root), opts...)
}

// DefaultIndexPath is where Ensure keeps the index for root.
func DefaultIndexPath(root string) string {
	return filepath.Join(root, DefaultIndexName)
}

// EnsureIndex indexes root reusing the persistent JSON index at
// indexPath: unchanged files (size+mtime) are not read, changed or
// moved files are hashed and reused by SHA-256 when known, only new
// content is parsed, and vanished files drop out. A missing or
// corrupt index is rebuilt (Report.RebuiltIndex, with the reason in
// Report.IndexLoadError); an index built for a different root still
// contributes its extractions by hash, with paths re-derived. The
// index file itself is always
// excluded from the scan, wherever it lives. When saving fails, the
// built library and report are still returned with the save error,
// so the caller can search now and worry about persistence later.
func EnsureIndex(root, indexPath string, opts ...Option) (*Library, *Report, error) {
	return EnsureIndexContext(context.Background(), root, indexPath, opts...)
}

// EnsureIndexContext is EnsureIndex with cancellation.
//
// Read-only folders (a server cerebro under ProtectSystem=strict, a
// mounted book shelf, a shared drive) must not fail the whole read:
// when the index cannot be saved inside the folder, it falls back
// to a writable state/cache directory keyed by the folder path
// (CHASE_LIBRARY_INDEX_DIR, then /var/lib/chase/library-index when
// present, then the user cache, then the temp dir), and later runs
// load it from there. Report.IndexFallback/IndexPath declare where
// it lives; the folder itself is never written in that case.
func EnsureIndexContext(ctx context.Context, root, indexPath string, opts ...Option) (*Library, *Report, error) {
	// Serialize index builds across processes (M-14): two Chases
	// scanning the same shelf must not interleave Save calls and
	// leave index/sidecar from different runs. A read-only folder
	// cannot take the lockfile; then we proceed unlocked rather
	// than failing the read (the fallback index still applies).
	absIndex, err := filepath.Abs(indexPath)
	if err != nil {
		return ensureIndexContext(ctx, root, indexPath, opts...)
	}
	var lib *Library
	var report *Report
	ran := false
	lockErr := statefile.WithFileLock(absIndex, 2*time.Minute, 10*time.Minute, func() error {
		ran = true
		var err error
		lib, report, err = ensureIndexContext(ctx, root, indexPath, opts...)
		return err
	})
	if !ran && lockErr != nil && !errors.Is(lockErr, statefile.ErrLockTimeout) {
		return ensureIndexContext(ctx, root, indexPath, opts...)
	}
	return lib, report, lockErr
}

func ensureIndexContext(ctx context.Context, root, indexPath string, opts ...Option) (*Library, *Report, error) {
	o := resolveOptions(opts)
	absIndex, err := filepath.Abs(indexPath)
	if err != nil {
		return nil, nil, err
	}
	if resolvedDir, err := filepath.EvalSymlinks(filepath.Dir(absIndex)); err == nil {
		absIndex = filepath.Join(resolvedDir, filepath.Base(absIndex))
	}
	absRoot, _ := filepath.Abs(root)
	if resolved, err := filepath.EvalSymlinks(absRoot); err == nil {
		absRoot = resolved
	}
	fallbacks := fallbackIndexPaths(absRoot, absIndex)
	candidates := append([]string{absIndex}, fallbacks...)
	var prev *Library
	var loadNote, prevPath string
	for _, cand := range candidates {
		existing, loadErr := Load(cand, WithLimits(o.Limits))
		if loadErr == nil {
			// Newest valid index wins (M-14): a fossil fallback
			// must not resurrect over a fresher primary.
			if prev == nil || existing.IndexedAt.After(prev.IndexedAt) {
				prev, prevPath = existing, cand
			}
			continue
		}
		if !errors.Is(loadErr, os.ErrNotExist) && loadNote == "" {
			loadNote = loadErr.Error()
		}
	}
	exclude := map[string]bool{}
	for _, cand := range candidates {
		exclude[cand] = true
		exclude[SemanticIndexPath(cand)] = true
	}
	lib, report, err := scan(ctx, root, prev, o, exclude)
	if err != nil {
		return nil, report, err
	}
	if prev == nil {
		report.RebuiltIndex = true
		report.IndexLoadError = loadNote
	}
	if prev != nil && prev.Root == lib.Root && sameIndexContent(prev, lib) {
		lib.IndexedAt = prev.IndexedAt
		lib.semanticPath = SemanticIndexPath(prevPath)
		report.SavedIndex = false
		report.IndexPath = prevPath
		report.IndexFallback = prevPath != absIndex
		return lib, report, nil
	}
	var saveErrs []string
	for i, cand := range candidates {
		if saveErr := lib.Save(cand); saveErr == nil {
			lib.semanticPath = SemanticIndexPath(cand)
			report.SavedIndex = true
			report.IndexPath = cand
			report.IndexFallback = i > 0
			return lib, report, nil
		} else {
			saveErrs = append(saveErrs, cand+": "+saveErr.Error())
		}
	}
	lib.semanticPath = SemanticIndexPath(absIndex)
	return lib, report, fmt.Errorf("library: índice construido pero no se pudo guardar (%s)", strings.Join(saveErrs, "; "))
}

// fallbackIndexPaths lists writable homes for the index of a
// read-only folder, keyed by a hash of the folder's absolute path so
// two shelves never collide. The primary index path is excluded.
func fallbackIndexPaths(absRoot, absIndex string) []string {
	sum := sha256.Sum256([]byte(absRoot))
	name := "library-" + hex.EncodeToString(sum[:8]) + ".json"
	var dirs []string
	if d := strings.TrimSpace(os.Getenv("CHASE_LIBRARY_INDEX_DIR")); d != "" {
		dirs = append(dirs, d)
	}
	if st, err := os.Stat("/var/lib/chase"); err == nil && st.IsDir() {
		dirs = append(dirs, "/var/lib/chase/library-index")
	}
	if d, err := os.UserCacheDir(); err == nil && d != "" {
		dirs = append(dirs, filepath.Join(d, "chase", "library-index"))
	}
	dirs = append(dirs, filepath.Join(os.TempDir(), "chase-library-index"))
	seen := map[string]bool{absIndex: true}
	var out []string
	for _, d := range dirs {
		p := filepath.Join(d, name)
		if !seen[p] {
			seen[p] = true
			out = append(out, p)
		}
	}
	return out
}

func scan(ctx context.Context, root string, prev *Library, o Options, excludeAbs map[string]bool) (*Library, *Report, error) {
	lim := o.Limits
	absRoot, err := filepath.Abs(root)
	if err != nil {
		return nil, nil, err
	}
	if resolved, err := filepath.EvalSymlinks(absRoot); err == nil {
		absRoot = resolved
	}
	info, err := os.Stat(absRoot)
	if err != nil {
		return nil, nil, err
	}
	if !info.IsDir() {
		return nil, nil, fmt.Errorf("library: %s no es una carpeta", root)
	}
	for _, p := range o.ExcludePaths {
		if filepath.IsAbs(p) {
			excludeAbs[filepath.Clean(p)] = true
		} else {
			excludeAbs[filepath.Join(absRoot, p)] = true
		}
	}

	report := &Report{Root: absRoot}
	w := &walker{root: absRoot, opts: o, exclude: excludeAbs, report: report, visited: map[string]bool{}}
	if err := w.walk(ctx, absRoot, "", 0); err != nil {
		return nil, report, err
	}
	sort.Slice(w.candidates, func(i, j int) bool { return w.candidates[i].rel < w.candidates[j].rel })
	sort.Slice(w.errors, func(i, j int) bool { return w.errors[i].Path < w.errors[j].Path })
	report.ScannedFiles = len(w.candidates)

	lib := &Library{
		Version:   IndexVersion,
		Root:      absRoot,
		IndexedAt: time.Now().UTC(),
		Limits:    lim,
		Errors:    w.errors,
	}
	if report.Truncated { // walker hit MaxFiles / MaxDepth
		lib.Truncated = true
		lib.LimitNotes = append(lib.LimitNotes, report.LimitNotes...)
	}

	// Previous index reuse tables. Path/mtime reuse is only valid
	// for the same root (relative paths) and the same extraction
	// limits; by-hash reuse only needs the same extraction limits.
	sameExtraction := prev != nil && prev.Limits.extractionKey() == lim.extractionKey()
	sameGlobalCaps := prev != nil && prev.Limits.globalKey() == lim.globalKey()
	// A document cut by the global caps is only reusable while those
	// caps stand; raising them must re-parse to recover the chunks.
	docReusable := func(d *Document) bool {
		if sameGlobalCaps {
			return true
		}
		for _, n := range d.Notes {
			if n == globalTruncationNote {
				return false
			}
		}
		return true
	}
	prevByPath := map[string]prevFile{}
	prevDocs := map[string]*Document{}
	prevErrByHash := map[string]FileError{}
	prevPaths := map[string]bool{}
	if prev != nil {
		for _, d := range prev.Documents {
			prevDocs[d.SHA256] = d
			for _, p := range d.Paths {
				prevPaths[p.Path] = true
				if prev.Root == absRoot {
					prevByPath[p.Path] = prevFile{ref: p, doc: d}
				}
			}
		}
		for _, e := range prev.Errors {
			if e.Stage == "lectura" {
				continue // walk errors are re-derived every scan
			}
			prevPaths[e.Path] = true
			if prev.Root == absRoot {
				prevByPath[e.Path] = prevFile{err: &FileError{
					Path: e.Path, Format: e.Format, Stage: e.Stage,
					SizeBytes: e.SizeBytes, ModTime: e.ModTime, SHA256: e.SHA256, Error: e.Error,
				}}
			}
			if e.SHA256 != "" {
				prevErrByHash[e.SHA256+"|"+e.Format] = e
			}
		}
	}

	current := map[string]*Document{} // sha -> document in lib
	seenPaths := map[string]bool{}
	var uniqueBytes int64
	totalChunks, totalText := 0, 0

	// insert adds a fresh/reused document skeleton under the global
	// caps, truncating its chunks if it crosses the chunk/text caps.
	// It returns false (with a per-file limit error recorded) when
	// there is no room at all.
	insert := func(cand candidate, doc *Document) bool {
		if len(lib.Documents) >= lim.MaxDocuments {
			lib.addLimitError(cand, report, fmt.Sprintf("límite de %d documentos únicos alcanzado; no se indexó", lim.MaxDocuments))
			return false
		}
		if uniqueBytes+doc.SizeBytes > lim.MaxTotalBytes {
			lib.addLimitError(cand, report, fmt.Sprintf("límite total de %s en fuentes únicas alcanzado; no se indexó", humanSize(lim.MaxTotalBytes)))
			return false
		}
		roomChunks := lim.MaxChunks - totalChunks
		roomText := lim.MaxTextBytes - totalText
		if len(doc.Chunks) > 0 && (roomChunks <= 0 || roomText <= 0) {
			lib.addLimitError(cand, report, "límite de fragmentos/texto de la biblioteca alcanzado; no se indexó")
			return false
		}
		kept := doc.Chunks[:0:0]
		keptText := 0
		truncated := false
		for _, ch := range doc.Chunks {
			if len(kept) >= roomChunks {
				truncated = true
				break
			}
			if keptText+len(ch.Text) > roomText {
				room := roomText - keptText
				if room < 200 { // not worth a stub chunk
					truncated = true
					break
				}
				ch.Text = truncateUTF8(ch.Text, room)
				kept = append(kept, ch)
				keptText += len(ch.Text)
				truncated = true
				break
			}
			kept = append(kept, ch)
			keptText += len(ch.Text)
		}
		if truncated {
			doc.Chunks = kept
			doc.Truncated = true
			doc.Notes = append(doc.Notes, globalTruncationNote)
			lib.markTruncated(report, "límite global de fragmentos/texto alcanzado: algún documento quedó recortado")
		}
		doc.Paths = []FileRef{{Path: cand.rel, SizeBytes: cand.size, ModTime: cand.modTime}}
		lib.Documents = append(lib.Documents, doc)
		current[doc.SHA256] = doc
		uniqueBytes += doc.SizeBytes
		totalChunks += len(doc.Chunks)
		totalText += keptText
		return true
	}

	// Ventana deslizante ordenada (auditoría de goroutines
	// 2026-12-19): una cuadrilla acotada lee, hashea y extrae por
	// adelantado solo unos pocos candidatos, mientras la
	// consolidación de abajo sigue estrictamente en orden, para
	// que duplicados, alias y topes globales queden idénticos a
	// la fila. La ventana se acota por trabajadores y por bytes
	// en vuelo, para no disparar la RAM de un celular humilde
	// parseando archivos grandes por adelantado.
	type prepared struct {
		sha        string
		readErr    error
		doc        *Document
		extractErr error
		done       chan struct{}
	}
	needsWork := func(cand candidate) bool {
		if cand.size > lim.MaxFileBytes {
			return false
		}
		if sameExtraction && !o.ForceRehash {
			if pf, ok := prevByPath[cand.rel]; ok && pf.matches(cand) {
				if pf.doc != nil && docReusable(pf.doc) {
					return false
				}
				if pf.err != nil && (pf.err.Stage == "extraccion" ||
					(pf.err.Stage == "limite" && sameGlobalCaps)) {
					return false
				}
			}
		}
		return true
	}
	workers := runtime.NumCPU()
	if workers > 4 {
		workers = 4
	}
	if workers < 1 {
		workers = 1
	}
	const windowBytes = 32 << 20
	prepCtx, prepCancel := context.WithCancel(ctx)
	defer prepCancel()
	preps := map[int]*prepared{}
	nextLaunch := 0
	inFlight, inFlightBytes := 0, int64(0)
	var prepWG sync.WaitGroup
	launchAhead := func(from int) {
		for nextLaunch < len(w.candidates) && inFlight < workers {
			cand := w.candidates[nextLaunch]
			idx := nextLaunch
			nextLaunch++
			if idx < from || !needsWork(cand) {
				continue
			}
			if inFlight > 0 && inFlightBytes+cand.size > windowBytes {
				nextLaunch-- // se reintenta cuando la ventana avance
				break
			}
			pr := &prepared{done: make(chan struct{})}
			preps[idx] = pr
			inFlight++
			inFlightBytes += cand.size
			prepWG.Add(1)
			go func(cand candidate, pr *prepared) {
				defer prepWG.Done()
				defer close(pr.done)
				if prepCtx.Err() != nil {
					pr.readErr = prepCtx.Err()
					return
				}
				data, sha, err := readAndHash(cand, lim.MaxFileBytes)
				pr.sha, pr.readErr = sha, err
				if err != nil {
					return
				}
				// Extracción especulativa: si al consolidar en
				// orden resulta duplicado o reutilizable por
				// huella, el documento se descarta y manda la
				// consolidación, nunca el adelanto.
				pr.doc, pr.extractErr = extractDocument(filepath.Base(cand.rel), cand.format, data, lim)
			}(cand, pr)
		}
	}
	currentPrep := -1
	preparedFor := func(cand candidate) *prepared {
		pr := preps[currentPrep]
		if pr == nil {
			// Sin adelanto (ventana llena por bytes): se hace
			// aquí mismo, en orden, como antes.
			pr = &prepared{done: make(chan struct{})}
			data, sha, err := readAndHash(cand, lim.MaxFileBytes)
			pr.sha, pr.readErr = sha, err
			if err == nil {
				pr.doc, pr.extractErr = extractDocument(filepath.Base(cand.rel), cand.format, data, lim)
			}
			close(pr.done)
			return pr
		}
		<-pr.done
		return pr
	}
	processOne := func(cand candidate) {
		seenPaths[cand.rel] = true

		// 1) size+mtime shortcut: trust the previous verdict. Only
		// content-determined verdicts qualify: a limit rejection or
		// a globally-truncated document is retried when caps change.
		if sameExtraction && !o.ForceRehash {
			if pf, ok := prevByPath[cand.rel]; ok && pf.matches(cand) {
				if pf.doc != nil && docReusable(pf.doc) {
					if existing, dup := current[pf.doc.SHA256]; dup {
						existing.Paths = append(existing.Paths, FileRef{Path: cand.rel, SizeBytes: cand.size, ModTime: cand.modTime})
					} else {
						insert(cand, pf.doc.clone())
					}
					report.ReusedFiles++
					return
				}
				if pf.err != nil && (pf.err.Stage == "extraccion" ||
					(pf.err.Stage == "limite" && sameGlobalCaps)) {
					lib.Errors = append(lib.Errors, *pf.err)
					report.ReusedErrors++
					return
				}
			}
		}

		// 2) oversized: declared, never read.
		if cand.size > lim.MaxFileBytes {
			lib.Errors = append(lib.Errors, FileError{
				Path: cand.rel, Format: cand.format, Stage: "limite",
				SizeBytes: cand.size, ModTime: cand.modTime,
				Error: fmt.Sprintf("pesa %s y el límite por archivo es %s; no se indexó", humanSize(cand.size), humanSize(lim.MaxFileBytes)),
			})
			return
		}

		// 3) read once, hash, verify it did not change under us.
		// La lectura y extracción ya vienen adelantadas por la ventana.
		prep := preparedFor(cand)
		sha, err := prep.sha, prep.readErr
		if err != nil {
			lib.Errors = append(lib.Errors, FileError{
				Path: cand.rel, Format: cand.format, Stage: "lectura",
				SizeBytes: cand.size, ModTime: cand.modTime, Error: err.Error(),
			})
			return
		}

		// 4) exact duplicate of something already indexed this run.
		if existing, dup := current[sha]; dup {
			existing.Paths = append(existing.Paths, FileRef{Path: cand.rel, SizeBytes: cand.size, ModTime: cand.modTime})
			return
		}

		// 5) known content from the previous index (moved/copied/
		// touched file): reuse the extraction, no re-parse.
		if sameExtraction {
			if prevDoc, ok := prevDocs[sha]; ok && prevDoc.Format == cand.format && docReusable(prevDoc) {
				report.ReusedByHash++
				insert(cand, prevDoc.clone())
				return
			}
			if prevErr, ok := prevErrByHash[sha+"|"+cand.format]; ok {
				prevErr.Path = cand.rel
				prevErr.SizeBytes = cand.size
				prevErr.ModTime = cand.modTime
				lib.Errors = append(lib.Errors, prevErr)
				report.ReusedErrors++
				return
			}
		}

		// 6) genuinely new content: parse it. Failure is per file.
		doc, err := prep.doc, prep.extractErr
		if err != nil {
			lib.Errors = append(lib.Errors, FileError{
				Path: cand.rel, Format: cand.format, Stage: "extraccion",
				SizeBytes: cand.size, ModTime: cand.modTime, SHA256: sha,
				Error: err.Error(),
			})
			return
		}
		doc.ID = sha
		doc.SHA256 = sha
		report.ParsedFiles++
		insert(cand, doc)
	}
	for i, cand := range w.candidates {
		if err := ctx.Err(); err != nil {
			prepCancel()
			prepWG.Wait()
			return nil, report, err
		}
		launchAhead(i)
		currentPrep = i
		processOne(cand)
		if pr, ok := preps[i]; ok {
			<-pr.done
			delete(preps, i)
			inFlight--
			inFlightBytes -= cand.size
		}
		launchAhead(i + 1)
	}
	prepWG.Wait()

	if prev != nil && prev.Root == absRoot {
		for p := range prevPaths {
			if !seenPaths[p] {
				report.RemovedFiles++
			}
		}
	}
	sort.Slice(lib.Errors, func(i, j int) bool {
		if lib.Errors[i].Path != lib.Errors[j].Path {
			return lib.Errors[i].Path < lib.Errors[j].Path
		}
		return lib.Errors[i].Stage < lib.Errors[j].Stage
	})
	// Documents stay in first-path order (candidates were sorted);
	// aliases were appended in sorted order too. Make it explicit.
	for _, d := range lib.Documents {
		sort.Slice(d.Paths, func(i, j int) bool { return d.Paths[i].Path < d.Paths[j].Path })
	}
	sort.Slice(lib.Documents, func(i, j int) bool {
		return lib.Documents[i].PrimaryPath() < lib.Documents[j].PrimaryPath()
	})

	report.UniqueDocuments = len(lib.Documents)
	for _, d := range lib.Documents {
		report.IndexedFiles += len(d.Paths)
	}
	report.Duplicates = report.IndexedFiles - report.UniqueDocuments
	report.ErrorFiles = len(lib.Errors)
	report.Truncated = lib.Truncated
	report.LimitNotes = lib.LimitNotes
	lib.Reindex()
	return lib, report, nil
}

type prevFile struct {
	ref FileRef
	doc *Document  // set when the file indexed fine
	err *FileError // set when it failed
}

func (pf prevFile) matches(cand candidate) bool {
	if pf.doc != nil {
		return pf.ref.SizeBytes == cand.size && pf.ref.ModTime.UnixNano() == cand.modTime.UnixNano()
	}
	return pf.err != nil && pf.err.SizeBytes == cand.size && pf.err.ModTime.UnixNano() == cand.modTime.UnixNano()
}

func (lib *Library) addLimitError(cand candidate, report *Report, msg string) {
	lib.Errors = append(lib.Errors, FileError{
		Path: cand.rel, Format: cand.format, Stage: "limite",
		SizeBytes: cand.size, ModTime: cand.modTime, Error: msg,
	})
	report.SkippedByLimit++
	lib.markTruncated(report, msg)
}

func (lib *Library) markTruncated(report *Report, note string) {
	lib.Truncated = true
	for _, n := range lib.LimitNotes {
		if n == note {
			return
		}
	}
	lib.LimitNotes = append(lib.LimitNotes, note)
}

// readAndHash reads a candidate bounded by maxBytes and returns its
// bytes and SHA-256. A file that changes size/mtime while being read
// is an error, not a silently half-old index entry.
func readAndHash(cand candidate, maxBytes int64) ([]byte, string, error) {
	f, err := os.Open(cand.abs)
	if err != nil {
		return nil, "", err
	}
	defer f.Close()
	data, err := io.ReadAll(io.LimitReader(f, maxBytes+1))
	if err != nil {
		return nil, "", err
	}
	if int64(len(data)) > maxBytes {
		return nil, "", fmt.Errorf("pesa más de %s; no se indexó", humanSize(maxBytes))
	}
	if st, err := f.Stat(); err == nil {
		if st.Size() != cand.size || st.ModTime().UnixNano() != cand.modTime.UnixNano() {
			return nil, "", fmt.Errorf("el archivo cambió mientras se leía; se reintentará en el próximo escaneo")
		}
	}
	sum := sha256.Sum256(data)
	return data, hex.EncodeToString(sum[:]), nil
}

// walker collects candidates depth-first in lexical order. It never
// follows symlinks unless asked (then real directory paths are
// remembered so cycles terminate), skips hidden entries unless
// asked, and records unreadable folders as per-path errors instead
// of aborting.
type walker struct {
	root       string
	opts       Options
	exclude    map[string]bool
	report     *Report
	candidates []candidate
	errors     []FileError
	visited    map[string]bool // real dir paths, FollowSymlinks only
	stopped    bool            // MaxFiles reached
}

func (w *walker) walk(ctx context.Context, dir, rel string, depth int) error {
	if w.stopped {
		return nil
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	if w.opts.FollowSymlinks {
		real := dir
		if resolved, err := filepath.EvalSymlinks(dir); err == nil {
			real = resolved
		}
		if w.visited[real] {
			return nil // symlink cycle
		}
		w.visited[real] = true
	}
	entries, err := os.ReadDir(dir) // sorted by name
	if err != nil {
		if rel == "" {
			return err // the root itself is unreadable: fatal
		}
		w.errors = append(w.errors, FileError{
			Path: rel, Stage: "lectura",
			Error: fmt.Sprintf("carpeta ilegible: %v", err),
		})
		return nil
	}
	for _, entry := range entries {
		if w.stopped {
			return nil
		}
		name := entry.Name()
		childRel := name
		if rel != "" {
			childRel = rel + "/" + name
		}
		childAbs := filepath.Join(dir, name)
		if w.exclude[childAbs] {
			continue
		}
		if rel == "" && (name == DefaultIndexName || name == DefaultSemanticName) {
			continue // our own index, even when hidden files are included
		}
		if !w.opts.IncludeHidden && strings.HasPrefix(name, ".") {
			w.report.SkippedHidden++
			continue
		}
		isSymlink := entry.Type()&os.ModeSymlink != 0
		if isSymlink && !w.opts.FollowSymlinks {
			w.report.SkippedSymlinks++
			continue
		}
		// DirEntry.Info describes the link itself; when following
		// symlinks we need the target's type, size and mtime.
		var info os.FileInfo
		var err error
		if isSymlink {
			info, err = os.Stat(childAbs)
		} else {
			info, err = entry.Info()
		}
		if err != nil {
			w.errors = append(w.errors, FileError{
				Path: childRel, Stage: "lectura", Error: err.Error(),
			})
			continue
		}
		if info.IsDir() {
			if depth+1 > w.opts.Limits.MaxDepth {
				w.report.SkippedByDepth++
				if !w.report.Truncated {
					w.report.Truncated = true
					w.report.LimitNotes = append(w.report.LimitNotes,
						fmt.Sprintf("límite de profundidad %d alcanzado; alguna subcarpeta no se escaneó", w.opts.Limits.MaxDepth))
				}
				continue
			}
			if err := w.walk(ctx, childAbs, childRel, depth+1); err != nil {
				return err
			}
			continue
		}
		if !info.Mode().IsRegular() {
			w.report.SkippedUnsupported++
			continue
		}
		format := formatOf(name)
		if format == "" {
			w.report.SkippedUnsupported++
			continue
		}
		if len(w.candidates) >= w.opts.Limits.MaxFiles {
			w.stopped = true
			w.report.SkippedByLimit++
			// Truncation is declared on the library via a limit
			// note added by the caller-visible report path below.
			w.report.Truncated = true
			w.report.LimitNotes = append(w.report.LimitNotes,
				fmt.Sprintf("límite de %d archivos alcanzado; el escaneo se detuvo y puede faltar contenido", w.opts.Limits.MaxFiles))
			return nil
		}
		w.candidates = append(w.candidates, candidate{
			abs: childAbs, rel: childRel, format: format,
			size: info.Size(), modTime: info.ModTime(),
		})
	}
	return nil
}

// sameIndexContent reports whether two indexes describe exactly the
// same library (documents, alias paths with size+mtime, chunk
// counts, errors, truncation, limits that shape content). It is the
// gate for skipping the JSON rewrite on an unchanged heavy folder;
// IndexedAt alone never forces a save.
func sameIndexContent(a, b *Library) bool {
	if a == nil || b == nil || a.Truncated != b.Truncated ||
		len(a.Documents) != len(b.Documents) || len(a.Errors) != len(b.Errors) ||
		a.Limits.extractionKey() != b.Limits.extractionKey() ||
		a.Limits.globalKey() != b.Limits.globalKey() ||
		strings.Join(a.LimitNotes, "\x00") != strings.Join(b.LimitNotes, "\x00") {
		return false
	}
	for i := range a.Documents {
		da, db := a.Documents[i], b.Documents[i]
		if da.SHA256 != db.SHA256 || len(da.Chunks) != len(db.Chunks) ||
			len(da.Paths) != len(db.Paths) || da.Truncated != db.Truncated {
			return false
		}
		for j := range da.Paths {
			pa, pb := da.Paths[j], db.Paths[j]
			if pa.Path != pb.Path || pa.SizeBytes != pb.SizeBytes ||
				pa.ModTime.UnixNano() != pb.ModTime.UnixNano() {
				return false
			}
		}
	}
	for i := range a.Errors {
		ea, eb := a.Errors[i], b.Errors[i]
		if ea.Path != eb.Path || ea.Stage != eb.Stage || ea.Error != eb.Error ||
			ea.SizeBytes != eb.SizeBytes || ea.ModTime.UnixNano() != eb.ModTime.UnixNano() {
			return false
		}
	}
	return true
}
