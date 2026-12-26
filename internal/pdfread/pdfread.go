// Package pdfread is a staged, dependency-free PDF text reader built
// only on the Go standard library, in Chase's near-zero-token spirit:
//
//  1. Inspect / InspectBytes: cheap metadata (estimated pages, size,
//     title, whether extractable text was found in a bounded probe,
//     whether it looks scanned) plus a short preview. Info.Ficha
//     renders that as a deterministic Spanish summary with 0 model
//     tokens, so the agent can decide whether the PDF is worth more.
//  2. Open / OpenBytes + ExtractText: full text, whole document or a
//     1-based page range, from uncompressed and FlateDecode content
//     streams (Tj/TJ/'/" operators, escaped literal strings and hex
//     strings). Pages follow the /Pages Kids tree when present.
//  3. Document.Chunks + SearchChunks (BM25): only the chunks relevant
//     to a query need to reach the model, never the whole PDF.
//
// This package is Chase's single PDF reading engine: object
// parsing, ObjStm expansion and filter/predictor decoding live here
// (engine.go) and internal/documentos/pdf delegates to it instead
// of duplicating a second parser. Words carry (x0,y0,x1,y1) boxes
// and reading order detects two-column pages (words.go).
//
// Honest limits: there is no OCR. A scanned PDF (page images, no text
// operators) is declared as such (Info.LooksScanned, ErrScanned, and
// the Ficha says so in plain Spanish) instead of returning empty text
// that looks like success. Encrypted PDFs are detected, not decrypted.
// ToUnicode CMaps are interpreted per font (Tf-tracked), so
// subsetted Type0 books extract real text; glyphs with no map are
// dropped and garbled lines filtered, never cited as prose. Text
// inside Form XObjects reached
// via Do is not followed; filters other than FlateDecode are skipped.
// Page counts are estimates (see Info.Pages). Everything is bounded by
// Limits so a hostile or huge file cannot blow up memory or context.
package pdfread

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"regexp"
	"strconv"
	"strings"
)

// Errors returned by this package. Wrap-check with errors.Is.
var (
	ErrNotPDF         = errors.New("pdfread: no parece un PDF (falta la cabecera %PDF-)")
	ErrTooLarge       = errors.New("pdfread: el archivo supera el límite de tamaño")
	ErrTooManyPages   = errors.New("pdfread: el PDF supera el límite de páginas")
	ErrTextTooLarge   = errors.New("pdfread: el texto extraído supera el límite y quedó truncado")
	ErrScanned        = errors.New("pdfread: sin texto extraíble; parece un PDF escaneado y este lector no hace OCR")
	ErrEncrypted      = errors.New("pdfread: PDF cifrado; este lector no descifra")
	ErrPageRange      = errors.New("pdfread: rango de páginas fuera del documento")
	ErrStreamTooLarge = errors.New("pdfread: un flujo supera el límite de descompresión")
	ErrTooManyObjects = errors.New("pdfread: el PDF supera el límite de objetos")
)

// Limits bounds every stage. Zero fields take the defaults, so a
// partial Limits{MaxPages: 50} is fine.
type Limits struct {
	MaxFileBytes   int64 // whole PDF size
	MaxPages       int   // estimated pages
	MaxTextBytes   int   // total extracted text kept in memory
	MaxStreamBytes int   // one decompressed stream (zip-bomb guard)
	MaxObjects     int   // indirect objects, ObjStm-expanded included
	MaxWords       int   // words with coordinates kept in memory
	// MaxTotalDecodedBytes bounds the sum of decoded content
	// streams across the document (many medium streams are also a
	// decompression bomb in aggregate).
	MaxTotalDecodedBytes int64
}

// DefaultLimits are generous for books and papers, stingy for abuse.
func DefaultLimits() Limits {
	return Limits{
		MaxFileBytes:         32 << 20, // 32 MiB
		MaxPages:             2000,
		MaxTextBytes:         4 << 20,  // 4 MiB of text
		MaxStreamBytes:       16 << 20, // 16 MiB per stream
		MaxObjects:           200000,
		MaxWords:             250000,
		MaxTotalDecodedBytes: 128 << 20,
	}
}

func (l Limits) normalized() Limits {
	d := DefaultLimits()
	if l.MaxFileBytes <= 0 {
		l.MaxFileBytes = d.MaxFileBytes
	}
	if l.MaxPages <= 0 {
		l.MaxPages = d.MaxPages
	}
	if l.MaxTextBytes <= 0 {
		l.MaxTextBytes = d.MaxTextBytes
	}
	if l.MaxStreamBytes <= 0 {
		l.MaxStreamBytes = d.MaxStreamBytes
	}
	if l.MaxObjects <= 0 {
		l.MaxObjects = d.MaxObjects
	}
	if l.MaxWords <= 0 {
		l.MaxWords = d.MaxWords
	}
	if l.MaxTotalDecodedBytes <= 0 {
		l.MaxTotalDecodedBytes = d.MaxTotalDecodedBytes
	}
	return l
}

// Option customises Inspect/Open.
type Option func(*Limits)

// WithLimits overrides the default limits (zero fields keep defaults).
func WithLimits(l Limits) Option {
	return func(dst *Limits) { *dst = l }
}

func resolveLimits(opts []Option) Limits {
	l := DefaultLimits()
	for _, o := range opts {
		if o != nil {
			o(&l)
		}
	}
	return l.normalized()
}

// Info is the cheap metadata stage. Pages is an estimate: counted from
// /Type /Page markers (including inside object streams) and corrected
// by the /Pages tree when it can be walked. HasText and LooksScanned
// from Inspect come from a bounded probe of the first pages; from Open
// they cover the whole document (within Limits).
type Info struct {
	Title        string // /Title from the Info dictionary, "" if absent
	Pages        int    // estimated page count
	SizeBytes    int64
	HasText      bool   // extractable text was found (tieneTexto)
	LooksScanned bool   // no text found: probably scanned (pareceEscaneado)
	Encrypted    bool   // /Encrypt present; text cannot be read
	Truncated    bool   // extracted text hit MaxTextBytes (Open only)
	TextBytes    int    // bytes of text kept (probe sample for Inspect)
	Preview      string // first meaningful lines, for the Ficha tema
}

// Document is an opened PDF with its page texts kept in memory,
// bounded by Limits. Page numbers in this API are 1-based.
type Document struct {
	info      Info
	pages     []string
	words     [][]Word
	truncPage int // 1-based page where truncation began, 0 = none
}

func errPageRange(page, total int) error {
	return fmt.Errorf("%w: página %d, el documento tiene %d", ErrPageRange, page, total)
}

// Info returns the document metadata.
func (d *Document) Info() Info { return d.info }

// PageCount returns the number of pages with a text slot (which may be
// empty for scanned or unmapped pages). Info.Pages is the estimate.
func (d *Document) PageCount() int { return len(d.pages) }

// PageText returns the extracted text of one 1-based page.
func (d *Document) PageText(page int) (string, error) {
	return d.ExtractText(page, page)
}

// ExtractText returns the text of pages from..to inclusive (1-based).
// to <= 0 means "to the last page"; to beyond the document is clamped.
// Pages are joined with a blank line. A document with no extractable
// text returns ErrScanned (or ErrEncrypted) instead of a silent "".
func (d *Document) ExtractText(from, to int) (string, error) {
	if d.info.Encrypted {
		return "", ErrEncrypted
	}
	if !d.info.HasText {
		return "", ErrScanned
	}
	if from < 1 || from > len(d.pages) {
		return "", fmt.Errorf("%w: página %d, el documento tiene %d", ErrPageRange, from, len(d.pages))
	}
	if to <= 0 || to > len(d.pages) {
		to = len(d.pages)
	}
	if to < from {
		return "", fmt.Errorf("%w: desde %d hasta %d", ErrPageRange, from, to)
	}
	parts := make([]string, 0, to-from+1)
	for p := from; p <= to; p++ {
		if t := d.pages[p-1]; t != "" {
			parts = append(parts, t)
		}
	}
	text := strings.Join(parts, "\n\n")
	if d.truncPage > 0 && to >= d.truncPage {
		return text, ErrTextTooLarge
	}
	return text, nil
}

// Ficha renders the document summary with 0 model tokens.
func (d *Document) Ficha() string { return d.info.Ficha() }

// Ficha is a deterministic Spanish summary: title, estimated pages,
// size, tema from the first lines, and an honest declaration when the
// PDF looks scanned (no OCR here) or encrypted.
func (i Info) Ficha() string {
	var b strings.Builder
	if i.Title != "" {
		fmt.Fprintf(&b, "PDF «%s»", i.Title)
	} else {
		b.WriteString("PDF sin título")
	}
	fmt.Fprintf(&b, " · %d páginas (estimadas) · %s.", i.Pages, humanSize(i.SizeBytes))
	switch {
	case i.Encrypted:
		b.WriteString(" Está cifrado: este lector no lo puede descifrar ni extraer su texto.")
	case i.LooksScanned || !i.HasText:
		b.WriteString(" Parece escaneado: no se extrajo texto y este lector no hace OCR; hace falta OCR o una versión del PDF con texto.")
	default:
		b.WriteString(" Tiene texto extraíble.")
		if i.Preview != "" {
			fmt.Fprintf(&b, " Tema (primeras líneas): %s", i.Preview)
		}
	}
	if i.Truncated {
		b.WriteString(" Ojo: el texto es tan largo que quedó truncado al límite configurado.")
	}
	return b.String()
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

// Inspect reads only metadata plus a bounded text probe from a file.
// On a limit error the returned Info is still populated, so the caller
// can show a Ficha and explain instead of failing blind.
func Inspect(path string, opts ...Option) (Info, error) {
	data, info, err := readFileBounded(path, resolveLimits(opts))
	if err != nil {
		return info, err
	}
	return InspectBytes(data, opts...)
}

// InspectBytes is Inspect over in-memory bytes.
func InspectBytes(data []byte, opts ...Option) (Info, error) {
	p, err := parse(data, resolveLimits(opts), true)
	if p == nil {
		return Info{SizeBytes: int64(len(data))}, err
	}
	return p.info, err
}

// Open reads a file and extracts every page's text within Limits.
func Open(path string, opts ...Option) (*Document, error) {
	data, _, err := readFileBounded(path, resolveLimits(opts))
	if err != nil {
		return nil, err
	}
	return OpenBytes(data, opts...)
}

// OpenBytes is Open over in-memory bytes. Limit violations
// (ErrTooLarge, ErrTooManyPages) return no document; a scanned or
// encrypted PDF returns a document whose Info declares the situation
// and whose ExtractText fails honestly.
func OpenBytes(data []byte, opts ...Option) (*Document, error) {
	p, err := parse(data, resolveLimits(opts), false)
	if err != nil {
		return nil, err
	}
	return &Document{info: p.info, pages: p.pages, words: p.words, truncPage: p.truncPage}, nil
}

func readFileBounded(path string, lim Limits) ([]byte, Info, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, Info{}, err
	}
	defer f.Close()
	if st, err := f.Stat(); err == nil && st.Size() > lim.MaxFileBytes {
		return nil, Info{SizeBytes: st.Size()}, fmt.Errorf("%w: %d bytes, límite %d", ErrTooLarge, st.Size(), lim.MaxFileBytes)
	}
	data, err := io.ReadAll(io.LimitReader(f, lim.MaxFileBytes+1))
	if err != nil {
		return nil, Info{}, err
	}
	if int64(len(data)) > lim.MaxFileBytes {
		return nil, Info{SizeBytes: int64(len(data))}, fmt.Errorf("%w: límite %d bytes", ErrTooLarge, lim.MaxFileBytes)
	}
	return data, Info{SizeBytes: int64(len(data))}, nil
}

// --- parsing ------------------------------------------------------------

type object struct {
	num      int
	offset   int
	dict     []byte // bytes between "obj" and "stream"/"endobj"
	stream   []byte
	hasStrm  bool
	expanded bool // vino de un ObjStm
	decoded  []byte
	decErr   error
	decDone  bool
}

type parsed struct {
	info      Info
	pages     []string
	words     [][]Word
	truncPage int
}

var (
	objRe    = regexp.MustCompile(`(\d+)[ \t\r\n]+(\d+)[ \t\r\n]+obj\b`)
	streamRe = regexp.MustCompile(`(?m)^stream\r?\n`)
	lengthRe = regexp.MustCompile(`/Length[ \t\r\n]+(\d+)([ \t\r\n]+\d+[ \t\r\n]+R)?`)
	infoRe   = regexp.MustCompile(`/Info[ \t\r\n]+(\d+)[ \t\r\n]+\d+[ \t\r\n]+R`)
	refRe    = regexp.MustCompile(`(\d+)[ \t\r\n]+\d+[ \t\r\n]+R\b`)
	countRe  = regexp.MustCompile(`/Count[ \t\r\n]+(\d+)`)
)

func parse(data []byte, lim Limits, probe bool) (*parsed, error) {
	info := Info{SizeBytes: int64(len(data))}
	if int64(len(data)) > lim.MaxFileBytes {
		return &parsed{info: info}, fmt.Errorf("%w: %d bytes, límite %d", ErrTooLarge, len(data), lim.MaxFileBytes)
	}
	head := data
	if len(head) > 1024 {
		head = head[:1024]
	}
	if !bytes.Contains(head, []byte("%PDF-")) {
		return &parsed{info: info}, ErrNotPDF
	}
	objs, err := parseObjects(data, lim)
	if err != nil {
		return &parsed{info: info}, err
	}
	byNum := make(map[int]*object, len(objs))
	for _, o := range objs {
		byNum[o.num] = o // incremental updates: the later object wins
	}
	uniq := sortedObjects(byNum)
	info.Encrypted = detectEncrypted(data, uniq)

	// Object streams hide page/font/info dictionaries from raw
	// scanning: expand them into the object graph once, so every
	// later stage (pages, fonts, title, manipulation) sees them.
	objStmText, err := expandObjectStreams(uniq, byNum, lim)
	if err != nil {
		return &parsed{info: info}, err
	}
	uniq = sortedObjects(byNum)

	info.Title = findTitle(data, byNum, objStmText)
	estimate := countPageMarkers(data)
	for _, dec := range objStmText {
		estimate += countPageMarkers(dec)
	}
	if estimate == 0 {
		estimate = pagesTreeCount(uniq)
	}
	info.Pages = estimate
	if estimate > lim.MaxPages {
		return &parsed{info: info}, fmt.Errorf("%w: ~%d páginas, límite %d", ErrTooManyPages, estimate, lim.MaxPages)
	}

	fr := &fontResolver{byNum: byNum, lim: lim, cache: map[int]*fontInfo{}}
	plan := pagePlan(uniq, byNum, fr) // contents + fonts per page, in order
	if len(plan) > info.Pages {
		info.Pages = len(plan)
	}
	if info.Pages == 0 {
		info.Pages = len(plan)
	}
	if info.Pages > lim.MaxPages {
		return &parsed{info: info}, fmt.Errorf("%w: ~%d páginas, límite %d", ErrTooManyPages, info.Pages, lim.MaxPages)
	}
	// Pad unmapped pages with empty slots so page numbers stay honest.
	for len(plan) < info.Pages {
		plan = append(plan, pagePlanEntry{})
	}

	p := &parsed{info: info}
	if info.Encrypted {
		p.pages = make([]string, info.Pages)
		p.words = make([][]Word, info.Pages)
		return p, nil
	}

	maxPagesScan := len(plan)
	textCap := lim.MaxTextBytes
	wordCap := lim.MaxWords
	decodedBudget := lim.MaxTotalDecodedBytes
	if probe {
		maxPagesScan = 50
		if textCap > 8192 {
			textCap = 8192
		}
		if wordCap > 4096 {
			wordCap = 4096
		}
		if decodedBudget > 16<<20 {
			decodedBudget = 16 << 20
		}
	}
	var decodedTotal int64
	wordsTotal := 0
	for i, pg := range plan {
		if i >= maxPagesScan {
			break
		}
		var contents [][]byte
		for _, o := range pg.contents {
			dec, err := o.decode(lim)
			if err != nil {
				continue
			}
			decodedTotal += int64(len(dec))
			contents = append(contents, dec)
			if decodedTotal > decodedBudget {
				break
			}
		}
		text, words, capped := layoutPage(contents, pg.fonts, i+1, wordCap-wordsTotal)
		wordsTotal += len(words)
		if capped && !probe && p.truncPage == 0 {
			p.truncPage = i + 1
			p.info.Truncated = true
		}
		if p.info.TextBytes+len(text) > textCap {
			keep := textCap - p.info.TextBytes
			if keep < 0 {
				keep = 0
			}
			text = truncateRunes(text, keep)
			if !probe && p.truncPage == 0 {
				p.truncPage = i + 1
				p.info.Truncated = true
			}
		}
		p.info.TextBytes += len(text)
		if strings.TrimSpace(text) != "" {
			p.info.HasText = true
		}
		p.pages = append(p.pages, text)
		p.words = append(p.words, words)
		if probe && p.info.TextBytes >= 4096 {
			break
		}
		if decodedTotal > decodedBudget {
			if !probe && p.truncPage == 0 && i+1 < len(plan) {
				p.truncPage = i + 2
				p.info.Truncated = true
			}
			break
		}
	}
	if !probe {
		for len(p.pages) < len(plan) {
			p.pages = append(p.pages, "")
			p.words = append(p.words, nil)
		}
	}
	p.info.LooksScanned = !p.info.HasText && p.info.Pages > 0 && !p.info.Encrypted
	p.info.Preview = preview(p.pages, 240)
	return p, nil
}

func parseObjects(data []byte, lim Limits) ([]*object, error) {
	matches := objRe.FindAllSubmatchIndex(data, -1)
	if len(matches) > lim.MaxObjects {
		return nil, fmt.Errorf("%w: %d objetos, límite %d", ErrTooManyObjects, len(matches), lim.MaxObjects)
	}
	var out []*object
	for _, m := range matches {
		num, _ := strconv.Atoi(string(data[m[2]:m[3]]))
		rest := data[m[1]:]
		o := &object{num: num, offset: m[0]}
		endObj := bytes.Index(rest, []byte("endobj"))
		search := rest
		if endObj >= 0 {
			search = rest[:endObj]
		}
		if sm := streamRe.FindIndex(search); sm != nil {
			o.dict = search[:sm[0]]
			o.hasStrm = true
			start := sm[1]
			o.stream = streamBytes(rest, start, o.dict)
		} else if endObj >= 0 {
			o.dict = rest[:endObj]
		} else {
			o.dict = rest
		}
		out = append(out, o)
	}
	return out, nil
}

// streamBytes slices one stream, preferring a direct /Length when the
// bytes right after it really are "endstream" (binary streams may
// contain the word endstream by chance).
func streamBytes(rest []byte, start int, dict []byte) []byte {
	if m := lengthRe.FindSubmatch(dict); m != nil && m[2] == nil {
		if n, err := strconv.Atoi(string(m[1])); err == nil && n >= 0 && start+n <= len(rest) {
			after := rest[start+n:]
			after = bytes.TrimPrefix(after, []byte("\r\n"))
			after = bytes.TrimPrefix(after, []byte("\n"))
			after = bytes.TrimPrefix(after, []byte("\r"))
			if bytes.HasPrefix(after, []byte("endstream")) {
				return rest[start : start+n]
			}
		}
	}
	end := bytes.Index(rest[start:], []byte("endstream"))
	if end < 0 {
		return rest[start:]
	}
	s := rest[start : start+end]
	s = bytes.TrimSuffix(s, []byte("\r\n"))
	s = bytes.TrimSuffix(s, []byte("\n"))
	s = bytes.TrimSuffix(s, []byte("\r"))
	return s
}

// pagePlan returns, per page in reading order, its content streams.
// It walks the catalog /Pages Kids tree when possible, falls back to
// /Type /Page objects in file order, and finally to treating each
// content-like stream as a pseudo-page (page dicts hidden in object
// streams). Scanned pages yield empty plans, never invented text.
type pagePlanEntry struct {
	contents []*object
	fonts    map[string]*fontInfo
}

func pagePlan(uniq []*object, byNum map[int]*object, fr *fontResolver) []pagePlanEntry {
	contents := func(o *object) []*object {
		var out []*object
		for _, n := range contentsRefs(o.dict) {
			if c, ok := byNum[n]; ok && c.hasStrm {
				out = append(out, c)
			}
		}
		return out
	}
	if root := pagesRoot(uniq); root != nil {
		var leaves []*object
		var walk func(o *object, depth int, seen map[int]bool)
		walk = func(o *object, depth int, seen map[int]bool) {
			if o == nil || depth > 32 || seen[o.num] {
				return
			}
			seen[o.num] = true
			kids := kidsRefs(o.dict)
			if len(kids) == 0 {
				leaves = append(leaves, o)
				return
			}
			for _, n := range kids {
				walk(byNum[n], depth+1, seen)
			}
		}
		walk(root, 0, map[int]bool{})
		// The root itself is a leaf only if the tree is degenerate.
		if len(leaves) > 0 && !(len(leaves) == 1 && leaves[0] == root && hasType(root.dict, "Pages")) {
			plan := make([]pagePlanEntry, len(leaves))
			for i, leaf := range leaves {
				plan[i] = pagePlanEntry{contents: contents(leaf), fonts: fr.pageFonts(leaf)}
			}
			return plan
		}
	}
	var plan []pagePlanEntry
	for _, o := range uniq {
		if hasType(o.dict, "Page") {
			plan = append(plan, pagePlanEntry{contents: contents(o), fonts: fr.pageFonts(o)})
		}
	}
	if len(plan) > 0 {
		return plan
	}
	global := fr.globalFonts(uniq)
	for _, o := range uniq {
		if o.hasStrm && isContentLike(o) {
			plan = append(plan, pagePlanEntry{contents: []*object{o}, fonts: global})
		}
	}
	return plan
}

func pagesRoot(uniq []*object) *object {
	byNum := map[int]*object{}
	for _, o := range uniq {
		byNum[o.num] = o
	}
	for _, o := range uniq {
		if hasType(o.dict, "Catalog") {
			if n, ok := refAfter(o.dict, "/Pages"); ok {
				if root, ok := byNum[n]; ok {
					return root
				}
			}
		}
	}
	var best *object
	bestCount := -1
	for _, o := range uniq {
		if hasType(o.dict, "Pages") {
			c := 0
			if m := countRe.FindSubmatch(o.dict); m != nil {
				c, _ = strconv.Atoi(string(m[1]))
			}
			if c > bestCount {
				best, bestCount = o, c
			}
		}
	}
	return best
}

func pagesTreeCount(uniq []*object) int {
	best := 0
	for _, o := range uniq {
		if hasType(o.dict, "Pages") {
			if m := countRe.FindSubmatch(o.dict); m != nil {
				if c, _ := strconv.Atoi(string(m[1])); c > best {
					best = c
				}
			}
		}
	}
	return best
}

func isContentLike(o *object) bool {
	if hasType(o.dict, "ObjStm") || hasType(o.dict, "Metadata") || hasType(o.dict, "XRef") {
		return false
	}
	if subtypeIs(o.dict, "Image") || bytes.Contains(o.dict, []byte("/Length1")) {
		return false
	}
	return true
}

// hasType reports whether dict contains /Type /Name (name not followed
// by a letter, so /Page does not match /Pages).
func hasType(dict []byte, name string) bool {
	return nameAfter(dict, "/Type", name)
}

func subtypeIs(dict []byte, name string) bool {
	return nameAfter(dict, "/Subtype", name)
}

func nameAfter(dict []byte, key, name string) bool {
	for i := 0; ; {
		j := bytes.Index(dict[i:], []byte(key))
		if j < 0 {
			return false
		}
		p := i + j + len(key)
		for p < len(dict) && isWS(dict[p]) {
			p++
		}
		if p < len(dict) && dict[p] == '/' && bytes.HasPrefix(dict[p+1:], []byte(name)) {
			end := p + 1 + len(name)
			if end >= len(dict) || !isNameChar(dict[end]) {
				return true
			}
		}
		i = i + j + len(key)
	}
}

func countPageMarkers(data []byte) int {
	n := 0
	for i := 0; ; {
		j := bytes.Index(data[i:], []byte("/Type"))
		if j < 0 {
			return n
		}
		p := i + j + len("/Type")
		q := p
		for q < len(data) && isWS(data[q]) {
			q++
		}
		if q < len(data) && data[q] == '/' && bytes.HasPrefix(data[q+1:], []byte("Page")) {
			end := q + 1 + len("Page")
			if end >= len(data) || !isNameChar(data[end]) {
				n++
			}
		}
		i = p
	}
}

func refAfter(dict []byte, key string) (int, bool) {
	j := bytes.Index(dict, []byte(key))
	if j < 0 {
		return 0, false
	}
	m := refRe.FindSubmatch(dict[j+len(key):])
	if m == nil {
		return 0, false
	}
	n, err := strconv.Atoi(string(m[1]))
	return n, err == nil
}

func kidsRefs(dict []byte) []int {
	j := bytes.Index(dict, []byte("/Kids"))
	if j < 0 {
		return nil
	}
	rest := dict[j+len("/Kids"):]
	open := bytes.IndexByte(rest, '[')
	if open < 0 {
		return nil
	}
	close := bytes.IndexByte(rest[open:], ']')
	if close < 0 {
		return nil
	}
	var out []int
	for _, m := range refRe.FindAllSubmatch(rest[open:open+close], -1) {
		if n, err := strconv.Atoi(string(m[1])); err == nil {
			out = append(out, n)
		}
	}
	return out
}

func contentsRefs(dict []byte) []int {
	j := bytes.Index(dict, []byte("/Contents"))
	if j < 0 {
		return nil
	}
	rest := dict[j+len("/Contents"):]
	p := 0
	for p < len(rest) && isWS(rest[p]) {
		p++
	}
	if p < len(rest) && rest[p] == '[' {
		close := bytes.IndexByte(rest[p:], ']')
		if close < 0 {
			return nil
		}
		var out []int
		for _, m := range refRe.FindAllSubmatch(rest[p:p+close], -1) {
			if n, err := strconv.Atoi(string(m[1])); err == nil {
				out = append(out, n)
			}
		}
		return out
	}
	if m := refRe.FindSubmatch(rest[p:]); m != nil {
		if n, err := strconv.Atoi(string(m[1])); err == nil {
			return []int{n}
		}
	}
	return nil
}

func findTitle(data []byte, byNum map[int]*object, objStmText [][]byte) string {
	// Prefer the trailer /Info object: outline entries also carry
	// /Title and would otherwise win by appearing first.
	if ms := infoRe.FindAllSubmatch(data, -1); len(ms) > 0 {
		if n, err := strconv.Atoi(string(ms[len(ms)-1][1])); err == nil {
			if o, ok := byNum[n]; ok {
				if t := titleIn(o.dict); t != "" {
					return t
				}
			}
		}
	}
	if t := titleIn(data); t != "" {
		return t
	}
	for _, dec := range objStmText {
		if t := titleIn(dec); t != "" {
			return t
		}
	}
	return ""
}

func titleIn(data []byte) string {
	for i := 0; ; {
		j := bytes.Index(data[i:], []byte("/Title"))
		if j < 0 {
			return ""
		}
		p := i + j + len("/Title")
		for p < len(data) && isWS(data[p]) {
			p++
		}
		if p < len(data) && data[p] == '(' {
			if s, _, ok := parseLiteralString(data, p); ok && strings.TrimSpace(s) != "" {
				return strings.TrimSpace(s)
			}
		}
		if p < len(data) && data[p] == '<' && p+1 < len(data) && data[p+1] != '<' {
			if s, _, ok := parseHexString(data, p); ok && strings.TrimSpace(s) != "" {
				return strings.TrimSpace(s)
			}
		}
		i = p
	}
}

// preview joins the first meaningful lines up to maxRunes.
func preview(pages []string, maxRunes int) string {
	var lines []string
	total := 0
	for _, page := range pages {
		for _, line := range strings.Split(page, "\n") {
			line = strings.TrimSpace(line)
			if len(strings.Fields(line)) < 2 {
				continue
			}
			lines = append(lines, line)
			total += len([]rune(line)) + 1
			if total >= maxRunes {
				return truncateRunes(strings.Join(lines, " "), maxRunes)
			}
		}
		if len(lines) > 0 && total > maxRunes/2 {
			break
		}
	}
	return truncateRunes(strings.Join(lines, " "), maxRunes)
}

func truncateRunes(s string, maxBytes int) string {
	if len(s) <= maxBytes {
		return s
	}
	r := []rune(s)
	for len(r) > 0 && len(string(r)) > maxBytes {
		r = r[:len(r)-1]
	}
	out := strings.TrimSpace(string(r))
	if out != "" {
		out += "…"
	}
	return out
}

func isWS(c byte) bool {
	return c == ' ' || c == '\t' || c == '\r' || c == '\n' || c == '\f' || c == 0
}

func isNameChar(c byte) bool {
	return c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9'
}
