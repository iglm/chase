// Package documents is Chase's local document drawer ("cajón de
// documentos"): plain Markdown (.md) and text (.txt) files living in
// one dedicated folder, created, edited, listed and searched
// deterministically at 0 tokens. internal/agent maps Spanish natural
// language ("crea una carta para la alcaldía", "busca el informe del
// café") onto this API and formats the answers; this package never
// calls a model and never touches the network.
//
// Safety is the point of the package. Every name a caller passes is
// validated before it reaches the filesystem: no absolute paths, no
// separators, no "..", no hidden files, only .md/.txt extensions, and
// the resolved real path (symlinks included) must stay inside the
// documents folder, so a document reference can never read or write
// outside it. Writes are atomic (temp file + rename, 0600, via
// internal/statefile) under a cross-process lock, so telegram,
// whatsapp, scheduler and CLI sharing the folder cannot tear or lose
// each other's documents. The folder itself is created 0700.
//
// Templates (carta, informe, acta), export to HTML/TXT/MD/DOCX, an
// extractive 0-token summary and word counts live in templates.go,
// export.go, export_docx.go and summary.go of this same package.
package documents

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/iglm/chase/internal/statefile"
)

// Sentinel errors; wrap-check with errors.Is. Messages are in Spanish
// because the agent can relay them to the owner almost verbatim.
var (
	// ErrNotFound: no document matches the reference.
	ErrNotFound = errors.New("documents: documento no encontrado")
	// ErrAmbiguous: a reference matches several documents; the error
	// message lists the candidates so the agent can ask which one.
	ErrAmbiguous = errors.New("documents: referencia ambigua")
	// ErrExists: an explicit name is already taken and Overwrite was
	// not set.
	ErrExists = errors.New("documents: el documento ya existe")
	// ErrInvalid: validation failed (bad name, path traversal attempt,
	// unsupported extension/format/template, size cap exceeded...).
	ErrInvalid = errors.New("documents: dato inválido")
)

// Size caps keep the drawer a drawer: a runaway caller fails loud
// instead of filling the disk or making every search crawl.
const (
	maxDocBytes   = 2 << 20 // 2 MiB per document
	maxNameRunes  = 120
	maxTitleRunes = 200
	maxListFiles  = 5000 // files scanned by List/Search
	exportsDir    = "exportaciones"
	lockBase      = ".chase-documents" // lockfile is lockBase + ".lock"
)

// Format is a document's on-disk format, by extension.
type Format string

const (
	FormatMarkdown Format = "md"
	FormatText     Format = "txt"
)

// ParseFormat maps owner/agent words ("markdown", "texto", ".md"...)
// onto a Format. Empty means "default" and returns "".
func ParseFormat(s string) (Format, error) {
	switch strings.ToLower(strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(s), "."))) {
	case "":
		return "", nil
	case "md", "markdown":
		return FormatMarkdown, nil
	case "txt", "texto", "text", "plano":
		return FormatText, nil
	}
	return "", fmt.Errorf("%w: formato %q (usa md o txt)", ErrInvalid, s)
}

// Extension returns the file extension for the format (".md"/".txt").
func (f Format) Extension() string {
	if f == FormatText {
		return ".txt"
	}
	return ".md"
}

func formatOf(name string) (Format, bool) {
	switch strings.ToLower(filepath.Ext(name)) {
	case ".md":
		return FormatMarkdown, true
	case ".txt":
		return FormatText, true
	}
	return "", false
}

// Document is one file in the drawer. Content is filled by Create,
// Get, Update, Append and Replace; List and Search return metadata
// only (Content empty) so listing a big drawer stays cheap. Words is
// always filled. Name is the file name inside the folder
// ("carta-alcaldia.md"); Title is the first "# heading" when present,
// otherwise a prettified file name.
type Document struct {
	Name       string    `json:"nombre"`
	Title      string    `json:"titulo"`
	Format     Format    `json:"formato"`
	Size       int64     `json:"bytes"`
	Words      int       `json:"palabras"`
	ModifiedAt time.Time `json:"modificado"`
	Content    string    `json:"contenido,omitempty"`
}

// CreateInput is what Create needs. Title is required unless Name is
// given; the file name is derived from the title as an accent-folded
// slug ("Carta a la Alcaldía" -> "carta-a-la-alcaldia.md") and made
// unique with a -2, -3... suffix instead of failing. An explicit Name
// is validated strictly and fails with ErrExists when taken, unless
// Overwrite is set.
//
// With a Template (carta/informe/acta) the content is rendered from
// the template fields and Content becomes its body section; without a
// template, Content is stored as-is (an empty Content stores just a
// "# Title" heading for Markdown). Date zero means Store.Now.
type CreateInput struct {
	Title     string
	Name      string
	Format    Format // "" means Markdown
	Template  Template
	Content   string
	Author    string
	Recipient string   // carta: destinatario
	Subject   string   // carta: asunto
	Place     string   // carta/acta: lugar
	Attendees []string // acta: asistentes
	Date      time.Time
	Overwrite bool
}

// SearchHit is one Search result: metadata, a relevance score (term
// occurrences, title matches weigh 5x) and a snippet around the first
// match in the body (empty when only the title/name matched).
type SearchHit struct {
	Document Document
	Score    float64
	Snippet  string
}

// Store is the drawer handle. Dir is the documents folder (created
// 0700 on first use); Now is injectable for tests (nil means
// time.Now). Safe for concurrent use, including from several Chase
// processes sharing the folder.
type Store struct {
	Dir string
	Now func() time.Time

	mu sync.Mutex // serializes this process; statefile lock does the rest
}

// New returns a Store rooted at dir (created on first write).
func New(dir string) *Store { return &Store{Dir: dir} }

// FromEnv mirrors notes.FromEnv: CHASE_DOCUMENTS_DIR wins, otherwise
// a "documentos" folder next to the given state file (e.g. the
// ledger).
func FromEnv(statePath string) *Store {
	d := os.Getenv("CHASE_DOCUMENTS_DIR")
	if d == "" {
		d = filepath.Join(filepath.Dir(statePath), "documentos")
	}
	return New(d)
}

func (s *Store) now() time.Time {
	if s.Now != nil {
		return s.Now()
	}
	return time.Now()
}

// ensureDir creates the folder 0700 if missing. An existing folder
// keeps its permissions: the coordinator may point Dir at a folder
// the owner already uses, and silently chmod-ing it would be a
// surprise. Files inside are always written 0600 regardless.
func (s *Store) ensureDir() error {
	if strings.TrimSpace(s.Dir) == "" {
		return fmt.Errorf("%w: Store sin Dir", ErrInvalid)
	}
	if info, err := os.Stat(s.Dir); err == nil {
		if !info.IsDir() {
			return fmt.Errorf("%w: %s no es una carpeta", ErrInvalid, s.Dir)
		}
		return nil
	} else if !os.IsNotExist(err) {
		return err
	}
	return os.MkdirAll(s.Dir, 0o700)
}

// realDir is Dir with symlinks resolved, for containment checks.
func (s *Store) realDir() (string, error) {
	if err := s.ensureDir(); err != nil {
		return "", err
	}
	abs, err := filepath.Abs(s.Dir)
	if err != nil {
		return "", err
	}
	if real, err := filepath.EvalSymlinks(abs); err == nil {
		return real, nil
	}
	return abs, nil
}

// validateName checks an explicit file name. This is the first
// anti-traversal wall: a document name is a single file name, never a
// path. Letters (accents included), digits, spaces, '-', '_' and the
// extension dot are allowed; everything else is rejected.
func validateName(name string) error {
	if name == "" {
		return fmt.Errorf("%w: nombre vacío", ErrInvalid)
	}
	if utf8.RuneCountInString(name) > maxNameRunes {
		return fmt.Errorf("%w: nombre demasiado largo (máx. %d caracteres)", ErrInvalid, maxNameRunes)
	}
	if strings.ContainsRune(name, 0) || strings.ContainsAny(name, `/\`) {
		return fmt.Errorf("%w: nombre %q no puede contener rutas", ErrInvalid, name)
	}
	if strings.HasPrefix(name, ".") || strings.Contains(name, "..") {
		return fmt.Errorf("%w: nombre %q no permitido", ErrInvalid, name)
	}
	if filepath.IsAbs(name) || filepath.Base(name) != name {
		return fmt.Errorf("%w: nombre %q no puede ser una ruta", ErrInvalid, name)
	}
	if _, ok := formatOf(name); !ok {
		return fmt.Errorf("%w: nombre %q debe terminar en .md o .txt", ErrInvalid, name)
	}
	base := strings.TrimSuffix(name, filepath.Ext(name))
	if strings.TrimSpace(base) == "" {
		return fmt.Errorf("%w: nombre %q sin título", ErrInvalid, name)
	}
	for _, r := range base {
		if unicode.IsLetter(r) || unicode.IsNumber(r) || r == ' ' || r == '-' || r == '_' {
			continue
		}
		return fmt.Errorf("%w: nombre %q contiene el carácter no permitido %q", ErrInvalid, name, r)
	}
	return nil
}

// pathFor validates name and returns its absolute path inside Dir,
// verifying containment twice: lexically (Join+Rel) and, when the
// file already exists, through symlinks, so a symlink planted in the
// folder cannot smuggle reads/writes outside it.
func (s *Store) pathFor(name string) (string, error) {
	if err := validateName(name); err != nil {
		return "", err
	}
	dir, err := s.realDir()
	if err != nil {
		return "", err
	}
	path := filepath.Join(dir, name)
	rel, err := filepath.Rel(dir, path)
	if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return "", fmt.Errorf("%w: nombre %q fuera de la carpeta de documentos", ErrInvalid, name)
	}
	if real, err := filepath.EvalSymlinks(path); err == nil {
		rel, err := filepath.Rel(dir, real)
		if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
			return "", fmt.Errorf("%w: %q apunta fuera de la carpeta de documentos", ErrInvalid, name)
		}
		return real, nil
	}
	return path, nil
}

// mutate runs fn under the in-process mutex and the cross-process
// file lock, so check-then-write sequences (create-if-absent,
// append, replace) cannot race another Chase process.
func (s *Store) mutate(fn func() error) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := s.ensureDir(); err != nil {
		return err
	}
	return statefile.WithFileLock(filepath.Join(s.Dir, lockBase), 0, 0, fn)
}

// writeDoc atomically writes content to name (0600). Callers hold the
// lock (see mutate). Content is normalized to end with one newline.
func (s *Store) writeDoc(name, content string) (Document, error) {
	if len(content) > maxDocBytes {
		return Document{}, fmt.Errorf("%w: documento demasiado grande (máx. %d bytes)", ErrInvalid, maxDocBytes)
	}
	path, err := s.pathFor(name)
	if err != nil {
		return Document{}, err
	}
	if !strings.HasSuffix(content, "\n") {
		content += "\n"
	}
	if err := statefile.WriteAtomic(path, []byte(content)); err != nil {
		return Document{}, err
	}
	return s.readDoc(name, path)
}

// readDoc loads one document by validated name+path, with content.
func (s *Store) readDoc(name, path string) (Document, error) {
	info, err := os.Stat(path)
	if err != nil {
		if os.IsNotExist(err) {
			return Document{}, fmt.Errorf("%w: %q", ErrNotFound, name)
		}
		return Document{}, err
	}
	if !info.Mode().IsRegular() {
		return Document{}, fmt.Errorf("%w: %q no es un archivo regular", ErrInvalid, name)
	}
	if info.Size() > maxDocBytes {
		return Document{}, fmt.Errorf("%w: %q demasiado grande (máx. %d bytes)", ErrInvalid, name, maxDocBytes)
	}
	b, err := os.ReadFile(path)
	if err != nil {
		return Document{}, err
	}
	format, _ := formatOf(name)
	content := string(b)
	return Document{
		Name:       name,
		Title:      titleOf(name, content),
		Format:     format,
		Size:       info.Size(),
		Words:      WordCount(content),
		ModifiedAt: info.ModTime(),
		Content:    content,
	}, nil
}

// titleOf extracts the first "# heading"; without one it prettifies
// the file name ("carta-alcaldia.md" -> "carta alcaldia").
func titleOf(name, content string) string {
	for _, line := range strings.Split(content, "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "# ") {
			if t := strings.TrimSpace(strings.TrimPrefix(line, "# ")); t != "" {
				return t
			}
		}
		if line != "" {
			break // only a heading at the very top counts as title
		}
	}
	base := strings.TrimSuffix(name, filepath.Ext(name))
	return strings.TrimSpace(strings.ReplaceAll(strings.ReplaceAll(base, "-", " "), "_", " "))
}

// Create writes a new document and returns it with its content. See
// CreateInput for naming, template and overwrite semantics.
func (s *Store) Create(in CreateInput) (Document, error) {
	title := strings.TrimSpace(in.Title)
	if utf8.RuneCountInString(title) > maxTitleRunes {
		return Document{}, fmt.Errorf("%w: título demasiado largo (máx. %d caracteres)", ErrInvalid, maxTitleRunes)
	}
	format := in.Format
	if format == "" {
		// An explicit name dictates the format ("nota.txt" is text
		// even when the caller did not repeat Format).
		if f, ok := formatOf(strings.TrimSpace(in.Name)); ok {
			format = f
		} else {
			format = FormatMarkdown
		}
	}
	if format != FormatMarkdown && format != FormatText {
		return Document{}, fmt.Errorf("%w: formato %q (usa md o txt)", ErrInvalid, in.Format)
	}
	date := in.Date
	if date.IsZero() {
		date = s.now()
	}

	var content string
	if in.Template != "" {
		rendered, err := RenderTemplate(in.Template, TemplateData{
			Title:     title,
			Author:    in.Author,
			Recipient: in.Recipient,
			Subject:   in.Subject,
			Place:     in.Place,
			Attendees: in.Attendees,
			Body:      in.Content,
			Date:      date,
		})
		if err != nil {
			return Document{}, err
		}
		content = rendered
		if format == FormatText {
			content = stripMarkdown(content)
		}
	} else {
		content = in.Content
		if strings.TrimSpace(content) == "" {
			if title == "" && in.Name == "" {
				return Document{}, fmt.Errorf("%w: falta el título o el contenido", ErrInvalid)
			}
			if format == FormatMarkdown && title != "" {
				content = "# " + title + "\n"
			}
		}
	}

	explicit := strings.TrimSpace(in.Name)
	if explicit != "" {
		if err := validateName(explicit); err != nil {
			return Document{}, err
		}
		if f, _ := formatOf(explicit); f != format && in.Format != "" {
			return Document{}, fmt.Errorf("%w: el nombre %q no coincide con el formato %q", ErrInvalid, explicit, format)
		}
	} else {
		if title == "" {
			return Document{}, fmt.Errorf("%w: falta el título del documento", ErrInvalid)
		}
	}

	var doc Document
	err := s.mutate(func() error {
		name := explicit
		if name == "" {
			name = s.uniqueName(slugify(title), format)
		} else if !in.Overwrite {
			path, err := s.pathFor(name)
			if err != nil {
				return err
			}
			if _, err := os.Stat(path); err == nil {
				return fmt.Errorf("%w: %q (usa Overwrite para reemplazarlo)", ErrExists, name)
			}
		}
		var err error
		doc, err = s.writeDoc(name, content)
		return err
	})
	return doc, err
}

// uniqueName returns slug+ext, or slug-2+ext, slug-3+ext... when
// taken. Callers hold the lock.
func (s *Store) uniqueName(slug string, format Format) string {
	name := slug + format.Extension()
	for i := 2; ; i++ {
		path, err := s.pathFor(name)
		if err != nil {
			return name
		}
		if _, err := os.Stat(path); os.IsNotExist(err) {
			return name
		}
		name = fmt.Sprintf("%s-%d%s", slug, i, format.Extension())
	}
}

// resolve maps a caller reference onto an existing file name: exact
// name, name without extension, or a unique accent/case-insensitive
// fragment of the name or title ("la carta de la alcaldía" style
// references arrive here already trimmed by the agent). Several
// fragment matches are ErrAmbiguous with the candidates listed.
func (s *Store) resolve(ref string) (string, error) {
	ref = strings.TrimSpace(ref)
	if ref == "" {
		return "", fmt.Errorf("%w: referencia vacía", ErrInvalid)
	}
	// A reference is never a path: reject traversal shapes outright
	// instead of letting them fall through to "not found".
	if strings.ContainsAny(ref, `/\`) || strings.Contains(ref, "..") || strings.ContainsRune(ref, 0) {
		return "", fmt.Errorf("%w: referencia %q no puede contener rutas", ErrInvalid, ref)
	}
	docs, err := s.list()
	if err != nil {
		return "", err
	}
	for _, d := range docs {
		if d.Name == ref {
			return d.Name, nil
		}
	}
	foldedRef := Normalize(ref)
	if foldedRef == "" {
		return "", fmt.Errorf("%w: referencia %q", ErrInvalid, ref)
	}
	var exact, partial []string
	for _, d := range docs {
		base := strings.TrimSuffix(d.Name, filepath.Ext(d.Name))
		if Normalize(base) == foldedRef || Normalize(d.Title) == foldedRef {
			exact = append(exact, d.Name)
		} else if strings.Contains(Normalize(base), foldedRef) || strings.Contains(Normalize(d.Title), foldedRef) {
			partial = append(partial, d.Name)
		}
	}
	switch {
	case len(exact) == 1:
		return exact[0], nil
	case len(exact) > 1:
		return "", ambiguous(ref, exact)
	case len(partial) == 1:
		return partial[0], nil
	case len(partial) > 1:
		return "", ambiguous(ref, partial)
	}
	return "", fmt.Errorf("%w: %q", ErrNotFound, ref)
}

func ambiguous(ref string, candidates []string) error {
	sort.Strings(candidates)
	return fmt.Errorf("%w: %q coincide con %s", ErrAmbiguous, ref, strings.Join(candidates, ", "))
}

// Get returns the document matching ref, with content.
func (s *Store) Get(ref string) (Document, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	name, err := s.resolve(ref)
	if err != nil {
		return Document{}, err
	}
	path, err := s.pathFor(name)
	if err != nil {
		return Document{}, err
	}
	return s.readDoc(name, path)
}

// Update replaces the whole content of the document matching ref.
// The file name and format do not change.
func (s *Store) Update(ref, content string) (Document, error) {
	if strings.TrimSpace(content) == "" {
		return Document{}, fmt.Errorf("%w: contenido vacío (para vaciarlo, escribe algo o crea otro documento)", ErrInvalid)
	}
	var doc Document
	err := s.mutate(func() error {
		name, err := s.resolve(ref)
		if err != nil {
			return err
		}
		doc, err = s.writeDoc(name, content)
		return err
	})
	return doc, err
}

// Append adds text at the end of the document matching ref,
// separated by a blank line, and returns the updated document.
func (s *Store) Append(ref, text string) (Document, error) {
	if strings.TrimSpace(text) == "" {
		return Document{}, fmt.Errorf("%w: texto vacío para agregar", ErrInvalid)
	}
	var doc Document
	err := s.mutate(func() error {
		name, err := s.resolve(ref)
		if err != nil {
			return err
		}
		path, err := s.pathFor(name)
		if err != nil {
			return err
		}
		current, err := s.readDoc(name, path)
		if err != nil {
			return err
		}
		joined := strings.TrimRight(current.Content, "\n") + "\n\n" + strings.TrimSpace(text) + "\n"
		doc, err = s.writeDoc(name, joined)
		return err
	})
	return doc, err
}

// Replace substitutes oldText with newText in the document matching
// ref (every occurrence when all is true, otherwise the first) and
// reports how many replacements were made. oldText not present is
// ErrNotFound and nothing is written.
func (s *Store) Replace(ref, oldText, newText string, all bool) (Document, int, error) {
	if oldText == "" {
		return Document{}, 0, fmt.Errorf("%w: texto a reemplazar vacío", ErrInvalid)
	}
	var doc Document
	count := 0
	err := s.mutate(func() error {
		name, err := s.resolve(ref)
		if err != nil {
			return err
		}
		path, err := s.pathFor(name)
		if err != nil {
			return err
		}
		current, err := s.readDoc(name, path)
		if err != nil {
			return err
		}
		if !strings.Contains(current.Content, oldText) {
			return fmt.Errorf("%w: el texto %q no está en %q", ErrNotFound, oldText, name)
		}
		if all {
			count = strings.Count(current.Content, oldText)
			doc, err = s.writeDoc(name, strings.ReplaceAll(current.Content, oldText, newText))
		} else {
			count = 1
			doc, err = s.writeDoc(name, strings.Replace(current.Content, oldText, newText, 1))
		}
		return err
	})
	return doc, count, err
}

// List returns every document's metadata (no content), most recently
// modified first. Only regular .md/.txt files directly in Dir count:
// subfolders (including exportaciones/), hidden files and symlinks
// escaping the folder are ignored, never followed.
func (s *Store) List() ([]Document, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.list()
}

func (s *Store) list() ([]Document, error) {
	dir, err := s.realDir()
	if err != nil {
		return nil, err
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	docs := []Document{}
	for _, e := range entries {
		if len(docs) >= maxListFiles {
			break
		}
		name := e.Name()
		if strings.HasPrefix(name, ".") {
			continue
		}
		if _, ok := formatOf(name); !ok {
			continue
		}
		// pathFor enforces containment (symlinks included); a file
		// that fails it is skipped, not an error: List must keep
		// working even if someone planted a stray symlink.
		path, err := s.pathFor(name)
		if err != nil {
			continue
		}
		doc, err := s.readDoc(name, path)
		if err != nil {
			continue // vanished mid-scan or oversized: skip
		}
		doc.Content = ""
		docs = append(docs, doc)
	}
	sort.Slice(docs, func(i, j int) bool {
		if !docs[i].ModifiedAt.Equal(docs[j].ModifiedAt) {
			return docs[i].ModifiedAt.After(docs[j].ModifiedAt)
		}
		return docs[i].Name < docs[j].Name
	})
	return docs, nil
}

// Search finds documents containing the query terms (accent- and
// case-insensitive, "cafe" matches "café"), ranked by occurrences
// with title/name matches weighing 5x. limit <= 0 means 10, capped
// at 50. An empty query is ErrInvalid; use List for "show me all".
func (s *Store) Search(query string, limit int) ([]SearchHit, error) {
	terms := strings.Fields(Normalize(query))
	if len(terms) == 0 {
		return nil, fmt.Errorf("%w: búsqueda vacía", ErrInvalid)
	}
	if limit <= 0 {
		limit = 10
	}
	if limit > 50 {
		limit = 50
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	metas, err := s.list()
	if err != nil {
		return nil, err
	}
	hits := []SearchHit{}
	for _, meta := range metas {
		path, err := s.pathFor(meta.Name)
		if err != nil {
			continue
		}
		doc, err := s.readDoc(meta.Name, path)
		if err != nil {
			continue
		}
		foldedBody := foldText(doc.Content)
		foldedTitle := foldText(doc.Title + " " + doc.Name)
		score := 0.0
		for _, term := range terms {
			score += float64(strings.Count(foldedBody, term))
			score += 5 * float64(strings.Count(foldedTitle, term))
		}
		if score == 0 {
			continue
		}
		meta.Words = doc.Words
		hits = append(hits, SearchHit{
			Document: meta,
			Score:    score,
			Snippet:  snippet(doc.Content, terms),
		})
	}
	sort.Slice(hits, func(i, j int) bool {
		if hits[i].Score != hits[j].Score {
			return hits[i].Score > hits[j].Score
		}
		return hits[i].Document.ModifiedAt.After(hits[j].Document.ModifiedAt)
	})
	if len(hits) > limit {
		hits = hits[:limit]
	}
	return hits, nil
}

// snippet returns a short excerpt of content around the first query
// term found, in the original spelling. foldText preserves rune
// count, so an index found in the folded text maps back rune-for-rune.
func snippet(content string, terms []string) string {
	folded := []rune(foldText(content))
	original := []rune(content)
	best := -1
	for _, term := range terms {
		if i := strings.Index(string(folded), term); i >= 0 {
			if r := utf8.RuneCountInString(string(folded)[:i]); best < 0 || r < best {
				best = r
			}
		}
	}
	if best < 0 {
		return ""
	}
	start := best - 60
	if start < 0 {
		start = 0
	}
	end := best + 100
	if end > len(original) {
		end = len(original)
	}
	text := strings.Join(strings.Fields(string(original[start:end])), " ")
	if start > 0 {
		text = "…" + text
	}
	if end < len(original) {
		text += "…"
	}
	return text
}

// ---------------------------------------------------------------------
// Text normalization (Spanish-friendly, deterministic)
// ---------------------------------------------------------------------

var accentFold = map[rune]rune{
	'á': 'a', 'é': 'e', 'í': 'i', 'ó': 'o', 'ú': 'u', 'ü': 'u', 'ñ': 'n',
	'à': 'a', 'è': 'e', 'ì': 'i', 'ò': 'o', 'ù': 'u',
	'ä': 'a', 'ë': 'e', 'ï': 'i', 'ö': 'o',
	'â': 'a', 'ê': 'e', 'î': 'i', 'ô': 'o', 'û': 'u',
	'ç': 'c',
}

// foldText lowercases and strips accents rune by rune, preserving
// rune count and punctuation. Used where positions must map back to
// the original text (snippets).
func foldText(s string) string {
	var b strings.Builder
	b.Grow(len(s))
	for _, r := range s {
		r = unicode.ToLower(r)
		if folded, ok := accentFold[r]; ok {
			r = folded
		}
		b.WriteRune(r)
	}
	return b.String()
}

// Normalize folds a string for comparison: lowercase, accents
// stripped ("café" = "cafe"), punctuation turned into spaces,
// whitespace collapsed. Exported so the agent can apply the exact
// same comparison the drawer uses.
func Normalize(s string) string {
	var b strings.Builder
	space := false
	for _, r := range foldText(strings.TrimSpace(s)) {
		if unicode.IsLetter(r) || unicode.IsNumber(r) {
			b.WriteRune(r)
			space = false
		} else if !space && b.Len() > 0 {
			b.WriteByte(' ')
			space = true
		}
	}
	return strings.TrimSpace(b.String())
}

// slugify turns a title into a file-name slug: accent-folded,
// lowercase, words joined with '-'. Never empty.
func slugify(title string) string {
	slug := strings.ReplaceAll(Normalize(title), " ", "-")
	if slug == "" {
		return "documento"
	}
	if r := []rune(slug); len(r) > 60 {
		slug = strings.TrimRight(string(r[:60]), "-")
	}
	return slug
}
