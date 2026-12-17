// Package library is Chase's local NotebookLM: a whole folder of
// documents scanned recursively, indexed once into a persistent JSON
// file, and then searched across every document with BM25 and
// ready-to-quote citations (file + page / chapter / sheet), all with
// the Go standard library and zero model tokens until the caller
// decides a hit is worth sending to a model.
//
// Formats (by extension, routed to the existing readers):
//
//   - internal/bookread: PDF (one unit per page, so citations cite
//     honest page numbers; a scanned PDF is kept as a document whose
//     Quality declares it needs OCR), EPUB (spine chapters + TOC
//     metadata), Markdown, TXT, DOCX and ODT (chapters split on
//     headings / "Capítulo N" lines).
//   - internal/office: CSV, TSV, XLSX and ODS (one unit per sheet,
//     chunks carry sheet name and row range), plus JSON, HTML and
//     LOG as flattened text.
//
// Indexing rules that keep it honest and cheap:
//
//   - Dedupe by SHA-256: byte-identical files become one Document
//     with several Paths (aliases); search returns the document once
//     and the citation names the primary path, the hit lists them
//     all. The first path in sorted order decides the format/title.
//   - Incremental by size+mtime, verified by SHA-256: EnsureIndex
//     reuses the previous JSON index; a file whose size and mtime are
//     unchanged is not even read, a changed file is hashed and its
//     extraction is reused when the hash is already known (moved or
//     copied file), and only genuinely new content is parsed. The
//     known trade-off of any mtime shortcut — content rewritten with
//     the same size and the mtime restored — is what WithForceRehash
//     exists for: it reads and hashes every file but still reuses
//     extractions by hash.
//   - Errors are per file, never fatal: a corrupt EPUB, an oversized
//     XLSX or an unreadable subfolder lands in Library.Errors with
//     its path and reason, and the scan continues with the rest.
//   - Everything is bounded by Limits (files, depth, bytes,
//     documents, chunks, extracted text). Hitting a limit truncates
//     or skips with a recorded note instead of growing without bound.
//   - Hidden files/folders and symlinks are skipped by default (the
//     default index file, .chase-library.json inside the root, is
//     hidden for exactly this reason, and EnsureIndex also excludes
//     an explicit index path wherever it lives, so the index never
//     indexes itself).
//
// On top of the index: Search / SearchDiverse (BM25 over the chunks
// of every document, accent-insensitive), Ficha (deterministic
// Spanish summary of the library or of one document) and Summarize /
// SummarizeAll (extractive summary: real sentences lifted from the
// documents, each with its citation, never invented text).
//
// Honest limits: no OCR, no DRM removal, no neural embeddings
// (SearchHybrid adds local concept hashing over BM25: curated
// ES/EN synonyms match, uncurated ones still will not),
// tables flatten to "cell | cell" lines, and the persistent index
// stores the extracted chunk text, so it can be as large as the
// text it indexes — treat it with the same care as the documents.
package library

import (
	"errors"
	"fmt"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"
	"unicode/utf8"
)

// Errors returned by this package. Wrap-check with errors.Is.
var (
	ErrCorrupt   = errors.New("library: el índice parece corrupto")
	ErrNotFound  = errors.New("library: documento no encontrado en la biblioteca")
	ErrAmbiguous = errors.New("library: la referencia coincide con varios documentos")
)

// IndexVersion is the on-disk JSON schema version. Load rejects
// anything else; EnsureIndex treats a rejected index as stale and
// rebuilds it from the folder. Bumped to 2 when the PDF extractor
// learned ToUnicode: indexes built before that hold corrupted
// citations and must be rebuilt, not reused.
const IndexVersion = 2

// DefaultIndexName is the index file Ensure drops inside the root.
// It is hidden so a plain Scan of the same folder skips it too.
const DefaultIndexName = ".chase-library.json"

// Unit kinds (Unit.Kind, Chunk.UnitKind, Hit.UnitKind). Spanish
// because they are shown to the user in citations as-is.
const (
	UnitPage    = "pagina"   // PDF page: cite "p. N"
	UnitChapter = "capitulo" // EPUB/MD/TXT/DOCX/ODT chapter
	UnitSheet   = "hoja"     // CSV/TSV/XLSX/ODS sheet: cite rows
	UnitText    = "texto"    // JSON/HTML/LOG flattened text
)

// Limits bounds every stage. Zero fields take the defaults, so a
// partial Limits{MaxFiles: 100} is fine.
type Limits struct {
	MaxFiles        int   // supported files considered per scan
	MaxDepth        int   // directory levels below the root (root files = 0)
	MaxFileBytes    int64 // single file size; bigger is a per-file error
	MaxTotalBytes   int64 // sum of unique (deduped) source bytes indexed
	MaxDocuments    int   // unique documents kept
	MaxChunks       int   // chunks kept across the whole library
	MaxTextBytes    int   // chunk text kept across the whole library
	MaxDocTextBytes int   // extracted text kept per document
	MaxUnitsPerDoc  int   // chapters/pages/sheets kept per document
	ChunkRunes      int   // BM25 chunk size in runes (minimum 200)
	MaxIndexBytes   int64 // persistent JSON size accepted by Load
}

// DefaultLimits are generous for a personal library, stingy for abuse.
func DefaultLimits() Limits {
	return Limits{
		MaxFiles:        2000,
		MaxDepth:        32,
		MaxFileBytes:    64 << 20,  // 64 MiB, matches bookread
		MaxTotalBytes:   512 << 20, // 512 MiB of unique sources
		MaxDocuments:    1000,
		MaxChunks:       200000,
		MaxTextBytes:    64 << 20, // 64 MiB of chunk text
		MaxDocTextBytes: 8 << 20,  // 8 MiB per document, matches bookread
		MaxUnitsPerDoc:  2000,
		ChunkRunes:      1200,
		MaxIndexBytes:   256 << 20,
	}
}

func (l Limits) normalized() Limits {
	d := DefaultLimits()
	if l.MaxFiles <= 0 {
		l.MaxFiles = d.MaxFiles
	}
	if l.MaxDepth <= 0 {
		l.MaxDepth = d.MaxDepth
	}
	if l.MaxDepth > 128 {
		l.MaxDepth = 128 // recursion guard, not a policy choice
	}
	if l.MaxFileBytes <= 0 {
		l.MaxFileBytes = d.MaxFileBytes
	}
	if l.MaxTotalBytes <= 0 {
		l.MaxTotalBytes = d.MaxTotalBytes
	}
	if l.MaxDocuments <= 0 {
		l.MaxDocuments = d.MaxDocuments
	}
	if l.MaxChunks <= 0 {
		l.MaxChunks = d.MaxChunks
	}
	if l.MaxTextBytes <= 0 {
		l.MaxTextBytes = d.MaxTextBytes
	}
	if l.MaxDocTextBytes <= 0 {
		l.MaxDocTextBytes = d.MaxDocTextBytes
	}
	if l.MaxUnitsPerDoc <= 0 {
		l.MaxUnitsPerDoc = d.MaxUnitsPerDoc
	}
	if l.ChunkRunes <= 0 {
		l.ChunkRunes = d.ChunkRunes
	} else if l.ChunkRunes < 200 {
		l.ChunkRunes = 200 // floor: tinier chunks explode the index
	}
	if l.MaxIndexBytes <= 0 {
		l.MaxIndexBytes = d.MaxIndexBytes
	}
	return l
}

// extractionKey is the part of Limits that changes what extraction
// produces. A previous index is only reused (mtime shortcut or
// by-hash) when this matches; global caps may change freely.
func (l Limits) extractionKey() string {
	l = l.normalized()
	return fmt.Sprintf("v%d|%d|%d|%d|%d", IndexVersion, l.MaxFileBytes, l.MaxDocTextBytes, l.MaxUnitsPerDoc, l.ChunkRunes)
}

// globalKey is the part of Limits that caps the library as a whole.
// Documents truncated by these caps, and files rejected by them, are
// only reused when this matches too — raising a cap must take effect
// on the next scan, not be masked by the mtime shortcut.
func (l Limits) globalKey() string {
	l = l.normalized()
	return fmt.Sprintf("%d|%d|%d|%d", l.MaxTotalBytes, l.MaxDocuments, l.MaxChunks, l.MaxTextBytes)
}

// Options customises Scan / EnsureIndex / Load.
type Options struct {
	Limits         Limits
	IncludeHidden  bool     // index dot-files and dot-folders too
	FollowSymlinks bool     // follow symlinked files and folders (cycle-safe)
	ForceRehash    bool     // read+hash every file; reuse extraction by hash
	ExcludePaths   []string // absolute or root-relative paths never indexed
}

// Option customises a call; see WithLimits and friends.
type Option func(*Options)

// WithLimits overrides the default limits (zero fields keep defaults).
func WithLimits(l Limits) Option { return func(o *Options) { o.Limits = l } }

// WithIncludeHidden also indexes hidden files and folders.
func WithIncludeHidden(v bool) Option { return func(o *Options) { o.IncludeHidden = v } }

// WithFollowSymlinks follows symlinks (default: skip them, so a link
// cannot smuggle the scan outside the chosen folder or into a cycle).
func WithFollowSymlinks(v bool) Option { return func(o *Options) { o.FollowSymlinks = v } }

// WithForceRehash reads and hashes every file instead of trusting
// size+mtime, while still reusing known extractions by SHA-256.
func WithForceRehash(v bool) Option { return func(o *Options) { o.ForceRehash = v } }

// WithExcludePaths adds paths (absolute, or relative to the root)
// that are never indexed. EnsureIndex always excludes its own index.
func WithExcludePaths(paths ...string) Option {
	return func(o *Options) { o.ExcludePaths = append(o.ExcludePaths, paths...) }
}

func resolveOptions(opts []Option) Options {
	var o Options
	for _, fn := range opts {
		if fn != nil {
			fn(&o)
		}
	}
	o.Limits = o.Limits.normalized()
	return o
}

// SupportedFormats lists the canonical formats the scanner indexes.
func SupportedFormats() []string {
	return []string{"csv", "docx", "epub", "html", "json", "md", "ods", "odt", "pdf", "tsv", "txt", "xlsx"}
}

// formatOf maps a file name to its canonical format, "" if the
// scanner does not index it. Aliases fold: markdown->md, text/log->txt,
// htm->html.
func formatOf(name string) string {
	switch strings.ToLower(strings.TrimPrefix(filepath.Ext(name), ".")) {
	case "pdf":
		return "pdf"
	case "epub":
		return "epub"
	case "md", "markdown":
		return "md"
	case "txt", "text", "log":
		return "txt"
	case "docx":
		return "docx"
	case "odt":
		return "odt"
	case "csv":
		return "csv"
	case "tsv":
		return "tsv"
	case "xlsx":
		return "xlsx"
	case "ods":
		return "ods"
	case "json":
		return "json"
	case "html", "htm":
		return "html"
	default:
		return ""
	}
}

// bookFormats go through bookread (chapters/pages); the rest through
// office (sheets / flattened text). DOCX/ODT/MD/TXT are books here
// because chapter citations beat line numbers.
func isBookFormat(format string) bool {
	switch format {
	case "pdf", "epub", "md", "txt", "docx", "odt":
		return true
	default:
		return false
	}
}

// FileRef is one on-disk copy of a document: path relative to the
// library root (slash-separated), size and mtime as last scanned.
// Size+mtime are the incremental shortcut; the document's SHA-256 is
// the identity.
type FileRef struct {
	Path      string    `json:"path"`
	SizeBytes int64     `json:"size_bytes"`
	ModTime   time.Time `json:"mod_time"`
}

// Unit is one citable division of a document: a PDF page, a chapter,
// a sheet, or the single text unit of a JSON/HTML/LOG file.
type Unit struct {
	Index int    `json:"index"` // 1-based within the document
	Title string `json:"title"`
	Kind  string `json:"kind"` // UnitPage / UnitChapter / UnitSheet / UnitText
	Words int    `json:"words"`
	Rows  int    `json:"rows,omitempty"` // sheets only
}

// Chunk is one BM25-searchable piece of a unit, small enough to hand
// to a model. Index is global within the document; IndexInUnit is
// 0-based within its unit. RowStart/RowEnd are 1-based sheet rows
// (0 for non-sheets).
type Chunk struct {
	Index       int    `json:"index"`
	Unit        int    `json:"unit"`
	UnitTitle   string `json:"unit_title"`
	UnitKind    string `json:"unit_kind"`
	IndexInUnit int    `json:"index_in_unit"`
	RowStart    int    `json:"row_start,omitempty"`
	RowEnd      int    `json:"row_end,omitempty"`
	Text        string `json:"text"`
}

// Document is one unique content (one SHA-256) in the library, with
// every path that holds a copy. Chunks carry the extracted text, so
// search and summaries work from the index alone.
type Document struct {
	ID          string    `json:"id"` // == SHA256
	SHA256      string    `json:"sha256"`
	Title       string    `json:"title"`
	Author      string    `json:"author,omitempty"`
	Language    string    `json:"language,omitempty"`
	Format      string    `json:"format"`
	SizeBytes   int64     `json:"size_bytes"` // of one copy
	Paths       []FileRef `json:"paths"`
	Units       []Unit    `json:"units,omitempty"`
	Chunks      []Chunk   `json:"chunks,omitempty"`
	Words       int       `json:"words"`
	Quality     string    `json:"quality,omitempty"` // bookread level or buena/parcial/sin texto
	Truncated   bool      `json:"truncated,omitempty"`
	Notes       []string  `json:"notes,omitempty"`
	SourceFicha string    `json:"source_ficha,omitempty"` // reader's own ficha, verbatim
}

// PrimaryPath is the path citations name: the first alias in sorted
// order. "" for a document with no paths (should not happen).
func (d *Document) PrimaryPath() string {
	if d == nil || len(d.Paths) == 0 {
		return ""
	}
	return d.Paths[0].Path
}

// PathStrings returns every alias path, sorted.
func (d *Document) PathStrings() []string {
	if d == nil {
		return nil
	}
	out := make([]string, len(d.Paths))
	for i, p := range d.Paths {
		out[i] = p.Path
	}
	return out
}

func (d *Document) clone() *Document {
	if d == nil {
		return nil
	}
	c := *d
	c.Paths = append([]FileRef(nil), d.Paths...)
	c.Units = append([]Unit(nil), d.Units...)
	c.Chunks = append([]Chunk(nil), d.Chunks...)
	c.Notes = append([]string(nil), d.Notes...)
	return &c
}

// FileError is one file (or folder) that could not be indexed. The
// scan never aborts on these; they persist in the index so the ficha
// can declare them, and an unchanged failing file is not retried
// until its size or mtime changes (or ForceRehash is set).
type FileError struct {
	Path      string    `json:"path"` // relative to root, slash-separated
	Format    string    `json:"format,omitempty"`
	Stage     string    `json:"stage"` // lectura | extraccion | limite
	SizeBytes int64     `json:"size_bytes,omitempty"`
	ModTime   time.Time `json:"mod_time,omitempty"`
	SHA256    string    `json:"sha256,omitempty"` // when the bytes were read
	Error     string    `json:"error"`
}

// Library is the persistent index of one root folder: documents with
// their chunks, per-file errors, and the limits it was built under.
// The BM25 postings are derived from the chunks in memory (Reindex)
// and are not stored, so the JSON can never disagree with itself.
type Library struct {
	Version    int         `json:"version"`
	Root       string      `json:"root"` // absolute path as scanned
	IndexedAt  time.Time   `json:"indexed_at"`
	Limits     Limits      `json:"limits"`
	Documents  []*Document `json:"documents"`
	Errors     []FileError `json:"errors,omitempty"`
	Truncated  bool        `json:"truncated,omitempty"`
	LimitNotes []string    `json:"limit_notes,omitempty"`

	mu       sync.Mutex
	flat     []flatChunk
	postings map[string][]posting
	lens     []int
	avgLen   float64
	// Semantic sidecar (semantic.go): lazy int8 vectors + where
	// they persist. Never marshalled into the JSON index.
	semanticPath string
	semVecs      []int8
	semStats     SemanticStats
}

type flatChunk struct {
	doc   int // index into Library.Documents
	chunk int // index into Document.Chunks
}

type posting struct {
	flat int
	tf   int
}

// Report describes one Scan / EnsureIndex run: what was reused, what
// was parsed, what was skipped and why. It is not persisted.
type Report struct {
	Root               string
	ScannedFiles       int // supported files considered
	IndexedFiles       int // files that map to a document (aliases included)
	UniqueDocuments    int
	Duplicates         int // IndexedFiles - UniqueDocuments
	ParsedFiles        int // files actually extracted this run
	ReusedFiles        int // files trusted by size+mtime, not read
	ReusedByHash       int // changed/moved files whose hash was already known
	ReusedErrors       int // unchanged failing files not retried
	ErrorFiles         int
	RemovedFiles       int // previously indexed paths no longer present
	SkippedUnsupported int
	SkippedHidden      int
	SkippedSymlinks    int
	SkippedByDepth     int
	SkippedByLimit     int
	Truncated          bool
	LimitNotes         []string
	RebuiltIndex       bool   // EnsureIndex: previous index missing/corrupt/stale-root
	SavedIndex         bool   // EnsureIndex actually rewrote the JSON (false = unchanged heavy index left untouched)
	IndexPath          string // where the index was loaded from / saved to
	IndexFallback      bool   // index lives outside the folder (folder was read-only)
	IndexLoadError     string // why the previous index was not reused, if any
}

// DocumentCount, ChunkCount, WordCount and FileCount are cheap totals.
func (lib *Library) DocumentCount() int {
	if lib == nil {
		return 0
	}
	return len(lib.Documents)
}

func (lib *Library) ChunkCount() int {
	n := 0
	if lib != nil {
		for _, d := range lib.Documents {
			n += len(d.Chunks)
		}
	}
	return n
}

func (lib *Library) WordCount() int {
	n := 0
	if lib != nil {
		for _, d := range lib.Documents {
			n += d.Words
		}
	}
	return n
}

// FileCount counts indexed files (aliases included) plus error files.
func (lib *Library) FileCount() int {
	n := 0
	if lib != nil {
		for _, d := range lib.Documents {
			n += len(d.Paths)
		}
		n += len(lib.Errors)
	}
	return n
}

// FindDocument resolves a user reference to one document: exact
// relative path (any alias), exact ID/SHA-256 or unique ID prefix of
// at least 8 hex chars, exact title (accent-insensitive), or a unique
// accent-insensitive substring of title or primary path. Ambiguity is
// ErrAmbiguous with the candidates named; absence is ErrNotFound.
func (lib *Library) FindDocument(ref string) (*Document, error) {
	if lib == nil || strings.TrimSpace(ref) == "" {
		return nil, fmt.Errorf("%w: referencia vacía", ErrNotFound)
	}
	ref = strings.TrimSpace(ref)
	slashRef := filepath.ToSlash(ref)
	for _, d := range lib.Documents {
		for _, p := range d.Paths {
			if p.Path == slashRef {
				return d, nil
			}
		}
		if d.ID == ref || d.SHA256 == ref {
			return d, nil
		}
	}
	if len(ref) >= 8 && isHex(ref) {
		var found *Document
		for _, d := range lib.Documents {
			if strings.HasPrefix(d.SHA256, strings.ToLower(ref)) {
				if found != nil {
					return nil, fmt.Errorf("%w: el prefijo %q coincide con varios documentos", ErrAmbiguous, ref)
				}
				found = d
			}
		}
		if found != nil {
			return found, nil
		}
	}
	folded := foldText(ref)
	for _, d := range lib.Documents {
		if foldText(d.Title) == folded {
			return d, nil
		}
	}
	var matches []*Document
	for _, d := range lib.Documents {
		if strings.Contains(foldText(d.Title), folded) || strings.Contains(foldText(d.PrimaryPath()), folded) {
			matches = append(matches, d)
		}
	}
	switch len(matches) {
	case 1:
		return matches[0], nil
	case 0:
		return nil, fmt.Errorf("%w: %q", ErrNotFound, ref)
	default:
		names := make([]string, 0, len(matches))
		for i, d := range matches {
			if i == 5 {
				names = append(names, "…")
				break
			}
			names = append(names, fmt.Sprintf("«%s» (%s)", d.Title, d.PrimaryPath()))
		}
		return nil, fmt.Errorf("%w: %q coincide con %s", ErrAmbiguous, ref, strings.Join(names, ", "))
	}
}

func isHex(s string) bool {
	for _, r := range s {
		if !(r >= '0' && r <= '9' || r >= 'a' && r <= 'f' || r >= 'A' && r <= 'F') {
			return false
		}
	}
	return len(s) > 0
}

// Ficha renders a deterministic Spanish summary of the whole library
// with 0 model tokens: totals, formats, duplicates, errors declared
// by name, and one line per document (capped, with the remainder
// counted). It never invents content; per-document detail is
// DocumentFicha.
func (lib *Library) Ficha() string {
	if lib == nil {
		return "Biblioteca vacía (sin índice)."
	}
	files := 0
	formats := map[string]int{}
	var totalSize int64
	for _, d := range lib.Documents {
		files += len(d.Paths)
		formats[d.Format]++
		totalSize += d.SizeBytes
	}
	dupes := files - len(lib.Documents)
	var sb strings.Builder
	fmt.Fprintf(&sb, "Biblioteca en %s: %d documentos únicos (%d archivos", lib.Root, len(lib.Documents), files)
	if dupes > 0 {
		fmt.Fprintf(&sb, ", %d duplicados por contenido", dupes)
	}
	fmt.Fprintf(&sb, "), %s en fuentes únicas, %d palabras y %d fragmentos buscables.",
		humanSize(totalSize), lib.WordCount(), lib.ChunkCount())
	if len(formats) > 0 {
		keys := make([]string, 0, len(formats))
		for k := range formats {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		parts := make([]string, len(keys))
		for i, k := range keys {
			parts[i] = fmt.Sprintf("%s×%d", strings.ToUpper(k), formats[k])
		}
		fmt.Fprintf(&sb, " Formatos: %s.", strings.Join(parts, ", "))
	}
	if !lib.IndexedAt.IsZero() {
		fmt.Fprintf(&sb, " Índice del %s.", lib.IndexedAt.Format("2006-01-02 15:04 UTC"))
	}
	if lib.Truncated {
		sb.WriteString(" Ojo: el escaneo quedó truncado por límites; puede faltar contenido.")
		for _, n := range lib.LimitNotes {
			sb.WriteString(" " + n)
		}
	}
	if len(lib.Errors) > 0 {
		fmt.Fprintf(&sb, "\nArchivos con error (%d, el resto sí se indexó):", len(lib.Errors))
		for i, e := range lib.Errors {
			if i == 10 {
				fmt.Fprintf(&sb, "\n- … y %d más", len(lib.Errors)-10)
				break
			}
			fmt.Fprintf(&sb, "\n- %s: %s", e.Path, e.Error)
		}
	}
	if len(lib.Documents) > 0 {
		sb.WriteString("\nDocumentos:")
		for i, d := range lib.Documents {
			if i == 20 {
				fmt.Fprintf(&sb, "\n- … y %d más", len(lib.Documents)-20)
				break
			}
			sb.WriteString("\n- " + d.fichaLine())
		}
	}
	return sb.String()
}

func (d *Document) fichaLine() string {
	title := d.Title
	if title == "" {
		title = "sin título"
	}
	unitWord := "capítulos"
	switch {
	case d.Format == "pdf":
		unitWord = "páginas"
	case len(d.Units) > 0 && d.Units[0].Kind == UnitSheet:
		unitWord = "hojas"
	case len(d.Units) > 0 && d.Units[0].Kind == UnitText:
		unitWord = "secciones"
	}
	line := fmt.Sprintf("«%s» (%s, %s): %d %s, %d palabras", title, strings.ToUpper(d.Format), d.PrimaryPath(), len(d.Units), unitWord, d.Words)
	if len(d.Paths) > 1 {
		line += fmt.Sprintf(", %d copias", len(d.Paths))
	}
	if d.Quality != "" && d.Quality != "buena" {
		line += ", calidad " + d.Quality
	}
	if d.Truncated {
		line += ", truncado por límites"
	}
	return line
}

// Ficha renders one document's deterministic summary: metadata,
// copies, units, quality verdict in plain words and notes. It does
// not include a content summary; that is Library.Summarize, whose
// sentences carry citations.
func (d *Document) Ficha() string {
	if d == nil {
		return "Documento vacío."
	}
	var sb strings.Builder
	title := d.Title
	if title == "" {
		title = "sin título"
	}
	fmt.Fprintf(&sb, "«%s»", title)
	if d.Author != "" {
		fmt.Fprintf(&sb, " de %s", d.Author)
	}
	fmt.Fprintf(&sb, " (%s, %s).", strings.ToUpper(d.Format), humanSize(d.SizeBytes))
	fmt.Fprintf(&sb, " Archivo: %s", d.PrimaryPath())
	if len(d.Paths) > 1 {
		others := d.PathStrings()[1:]
		fmt.Fprintf(&sb, " (copias idénticas en: %s)", strings.Join(others, ", "))
	}
	sb.WriteString(".")
	fmt.Fprintf(&sb, " %d unidades, %d palabras, %d fragmentos buscables.", len(d.Units), d.Words, len(d.Chunks))
	switch d.Quality {
	case "escaneado":
		sb.WriteString(" Parece escaneado: no tiene capa de texto y este lector no hace OCR; hace falta OCR o una versión con texto.")
	case "cifrado":
		sb.WriteString(" Está cifrado o con DRM: se declara, no se descifra.")
	case "sin texto":
		sb.WriteString(" No se extrajo texto: puede estar vacío, ser solo imágenes o venir dañado.")
	case "parcial":
		sb.WriteString(" Calidad de extracción parcial: parte del contenido no trajo texto.")
	case "buena":
		sb.WriteString(" Calidad de extracción buena.")
	}
	if d.Truncated {
		sb.WriteString(" Ojo: la extracción quedó truncada por límites; no está todo el contenido.")
	}
	for _, n := range d.Notes {
		sb.WriteString(" Nota: " + n + ".")
	}
	if d.SourceFicha != "" {
		sb.WriteString("\nFicha del lector: " + d.SourceFicha)
	}
	return sb.String()
}

// DocumentFicha is Ficha plus the extractive summary with citations,
// for one document resolved by FindDocument reference.
func (lib *Library) DocumentFicha(ref string) (string, error) {
	doc, err := lib.FindDocument(ref)
	if err != nil {
		return "", err
	}
	out := doc.Ficha()
	if summary, err := lib.Summarize(doc.ID, 5); err == nil && len(summary) > 0 {
		out += "\nResumen extractivo (frases reales del documento):"
		for _, s := range summary {
			out += fmt.Sprintf("\n- %s [%s]", s.Text, s.Citation)
		}
	}
	return out, nil
}

func humanSize(n int64) string {
	switch {
	case n < 1024:
		return fmt.Sprintf("%d B", n)
	case n < 1024*1024:
		return fmt.Sprintf("%.1f KB", float64(n)/1024)
	default:
		return fmt.Sprintf("%.1f MB", float64(n)/(1024*1024))
	}
}

func titleFromFilename(name string) string {
	base := filepath.Base(name)
	base = strings.TrimSuffix(base, filepath.Ext(base))
	base = strings.NewReplacer("-", " ", "_", " ").Replace(base)
	return strings.Join(strings.Fields(base), " ")
}

func truncateUTF8(s string, max int) string {
	if len(s) <= max {
		return s
	}
	if max <= 0 {
		return ""
	}
	s = s[:max]
	for len(s) > 0 && !utf8.ValidString(s) {
		s = s[:len(s)-1]
	}
	return strings.TrimSpace(s)
}
