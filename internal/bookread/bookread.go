// Package bookread is Chase's dependency-free book reader: only the
// Go standard library, zero model tokens until the caller decides a
// chunk is worth sending.
//
// Formats: EPUB (spine chapters, nav/NCX table of contents, Dublin
// Core metadata), PDF (delegated to internal/pdfread: one chapter per
// page so citations keep honest page numbers, and its scanned /
// encrypted detection feeds Quality), and basic Markdown, TXT, DOCX
// and ODT (the last two delegated to internal/office; chapters are
// split on headings / "Capítulo N" lines).
//
// On top of extraction it provides BM25 search over chapter chunks
// with ready-to-quote citations (Book.Search), a deterministic
// Spanish Ficha, an honest extraction-quality report (Quality: a
// scanned PDF is declared NeedsOCR instead of returning empty text
// that looks like success), and a persistent JSON index keyed by the
// book's SHA-256 (BuildIndex / Index.Save / EnsureIndex) so a book
// is parsed once and searched many times.
//
// Honest limits: no OCR, no DRM removal (an encrypted EPUB is
// declared, not decrypted), no layout fidelity (tables flatten to
// text lines), DOCX/ODT heading styles are not recovered so their
// chapter split is heuristic. Everything is bounded by Limits so a
// hostile or huge file (zip bombs included) cannot blow up memory.
package bookread

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"unicode/utf8"
)

// Errors returned by this package. Wrap-check with errors.Is.
var (
	ErrUnsupported = errors.New("bookread: formato no soportado (soportados: epub, pdf, md, txt, docx, odt)")
	ErrTooLarge    = errors.New("bookread: el archivo supera el límite de tamaño")
	ErrCorrupt     = errors.New("bookread: el archivo parece corrupto o no es lo que dice su extensión")
	ErrNoText      = errors.New("bookread: no se extrajo texto del libro")
)

// Quality levels (Quality.Level), in Spanish because they are shown
// to the user as-is in the Ficha.
const (
	QualityGood    = "buena"     // text extracted from (almost) every unit
	QualityPartial = "parcial"   // some units empty or garbled
	QualityScanned = "escaneado" // PDF page images, no text layer: needs OCR
	QualityNoText  = "sin texto" // nothing extractable at all
	QualityLocked  = "cifrado"   // encrypted / DRM: declared, not decrypted
)

// Limits bounds every stage. Zero fields take the defaults, so a
// partial Limits{MaxChapters: 50} is fine.
type Limits struct {
	MaxFileBytes         int64 // whole book file size
	MaxChapters          int   // chapters (PDF: pages) kept
	MaxTextBytes         int   // total extracted text kept in memory
	MaxZipEntries        int   // entries allowed in an EPUB/DOCX/ODT zip
	MaxUncompressedBytes int64 // total decompressed bytes read from a zip
	ChunkRunes           int   // BM25 chunk size in runes
}

// DefaultLimits are generous for books, stingy for abuse.
func DefaultLimits() Limits {
	return Limits{
		MaxFileBytes:         256 << 20, // 256 MiB
		MaxChapters:          2000,      //
		MaxTextBytes:         8 << 20,   // 8 MiB of text
		MaxZipEntries:        8192,      //
		MaxUncompressedBytes: 512 << 20, // 512 MiB decompressed
		ChunkRunes:           1200,      //
	}
}

func (l Limits) normalized() Limits {
	d := DefaultLimits()
	if l.MaxFileBytes <= 0 {
		l.MaxFileBytes = d.MaxFileBytes
	}
	if l.MaxChapters <= 0 {
		l.MaxChapters = d.MaxChapters
	}
	if l.MaxTextBytes <= 0 {
		l.MaxTextBytes = d.MaxTextBytes
	}
	if l.MaxZipEntries <= 0 {
		l.MaxZipEntries = d.MaxZipEntries
	}
	if l.MaxUncompressedBytes <= 0 {
		l.MaxUncompressedBytes = d.MaxUncompressedBytes
	}
	if l.ChunkRunes <= 0 {
		l.ChunkRunes = d.ChunkRunes
	}
	return l
}

// Option customises Open/OpenBytes/EnsureIndex.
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

// Chapter is one reading unit: an EPUB spine document, a PDF page
// (Title "Página N", so citations cite pages), or a heading-delimited
// section of a text/office book. Index is 1-based.
type Chapter struct {
	Index int    `json:"index"`
	Title string `json:"title"`
	Href  string `json:"href,omitempty"` // EPUB spine href, "" otherwise
	Text  string `json:"text"`
	Words int    `json:"words"`
}

// TOCEntry is one table-of-contents line. Chapter is the 1-based
// chapter it points at, or 0 when the target is not a kept chapter.
type TOCEntry struct {
	Title   string `json:"title"`
	Href    string `json:"href,omitempty"`
	Depth   int    `json:"depth"` // 0 = top level
	Chapter int    `json:"chapter"`
}

// Quality is the honest extraction report. Units are chapters (PDF:
// pages). Score is 0–100, a rough deterministic blend of coverage
// and text density, penalised by garbled glyphs; Level and
// NeedsOCR are the fields to act on.
type Quality struct {
	Level         string   `json:"level"`
	Score         int      `json:"score"`
	Units         int      `json:"units"`
	UnitsWithText int      `json:"units_with_text"`
	EmptyUnits    int      `json:"empty_units"`
	CharsPerUnit  float64  `json:"chars_per_unit"`
	NeedsOCR      bool     `json:"needs_ocr"`
	Warnings      []string `json:"warnings,omitempty"`
}

// Book is a fully extracted book, bounded by Limits.
type Book struct {
	Title      string
	Author     string
	Language   string
	Format     string // epub, pdf, md, txt, docx, odt
	SourceName string // file name the bytes came from
	SHA256     string // hex digest of the source bytes (index key)
	SizeBytes  int64
	Chapters   []Chapter
	TOC        []TOCEntry
	Quality    Quality
	Truncated  bool // text/chapters hit a limit; not everything is here
	Notes      []string

	chunkRunes int
}

// Words returns the total extracted word count.
func (b *Book) Words() int {
	n := 0
	for _, c := range b.Chapters {
		n += c.Words
	}
	return n
}

// Text returns the whole extracted text, chapters headed by their
// titles. Prefer Search: sending a whole book to a model is exactly
// what this package exists to avoid.
func (b *Book) Text() string {
	var sb strings.Builder
	for _, c := range b.Chapters {
		if strings.TrimSpace(c.Text) == "" {
			continue
		}
		if sb.Len() > 0 {
			sb.WriteString("\n\n")
		}
		if c.Title != "" {
			sb.WriteString(c.Title)
			sb.WriteString("\n\n")
		}
		sb.WriteString(c.Text)
	}
	return sb.String()
}

// ChapterText returns one chapter's text (1-based).
func (b *Book) ChapterText(n int) (string, error) {
	if n < 1 || n > len(b.Chapters) {
		return "", fmt.Errorf("bookread: capítulo %d fuera del libro (tiene %d)", n, len(b.Chapters))
	}
	return b.Chapters[n-1].Text, nil
}

// Ficha renders a deterministic Spanish summary with 0 model tokens:
// title, author, format, chapters, words, table of contents size and
// the quality verdict (scanned/encrypted declared in plain words).
func (b *Book) Ficha() string {
	var sb strings.Builder
	title := b.Title
	if title == "" {
		title = "sin título"
	}
	fmt.Fprintf(&sb, "Libro «%s»", title)
	if b.Author != "" {
		fmt.Fprintf(&sb, " de %s", b.Author)
	}
	fmt.Fprintf(&sb, " (%s, %s).", strings.ToUpper(b.Format), humanSize(b.SizeBytes))
	unit := "capítulos"
	if b.Format == "pdf" {
		unit = "páginas"
	}
	fmt.Fprintf(&sb, " %d %s, %d palabras extraídas.", len(b.Chapters), unit, b.Words())
	if len(b.TOC) > 0 {
		fmt.Fprintf(&sb, " Tabla de contenido con %d entradas.", len(b.TOC))
	}
	q := b.Quality
	switch q.Level {
	case QualityScanned:
		sb.WriteString(" Parece escaneado: no tiene capa de texto y este lector no hace OCR; hace falta OCR o una versión con texto.")
	case QualityLocked:
		sb.WriteString(" Está cifrado o con DRM: este lector lo declara, no lo descifra.")
	case QualityNoText:
		sb.WriteString(" No se extrajo texto: puede estar vacío, ser solo imágenes o venir dañado.")
	case QualityPartial:
		fmt.Fprintf(&sb, " Calidad de extracción parcial (%d/100): %d de %d %s sin texto.", q.Score, q.EmptyUnits, q.Units, unit)
		if q.NeedsOCR {
			sb.WriteString(" Parte parece escaneada; esa parte necesitaría OCR.")
		}
	default:
		fmt.Fprintf(&sb, " Calidad de extracción buena (%d/100).", q.Score)
	}
	if b.Truncated {
		sb.WriteString(" Ojo: la extracción quedó truncada por límites; no está todo el contenido.")
	}
	for _, n := range b.Notes {
		sb.WriteString(" Nota: " + n + ".")
	}
	return sb.String()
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

// Open reads and extracts a book file from disk.
func Open(path string, opts ...Option) (*Book, error) {
	lim := resolveLimits(opts)
	data, err := readFileBounded(path, lim.MaxFileBytes)
	if err != nil {
		return nil, err
	}
	return OpenBytes(filepath.Base(path), data, opts...)
}

// OpenBytes extracts a book from memory; name supplies the extension
// that selects the parser. When the extension is missing or unknown
// the format is sniffed (%PDF- header, or zip entries for
// EPUB/DOCX/ODT). A scanned or encrypted book still returns a Book
// whose Quality declares the situation; only unsupported, oversized
// or corrupt input returns an error with no book.
func OpenBytes(name string, data []byte, opts ...Option) (*Book, error) {
	lim := resolveLimits(opts)
	if int64(len(data)) > lim.MaxFileBytes {
		return nil, fmt.Errorf("%w: %s pesa %d bytes y el límite es %d", ErrTooLarge, name, len(data), lim.MaxFileBytes)
	}
	format := formatOf(name)
	if format == "" {
		format = sniffFormat(data)
	}
	if format == "" {
		return nil, fmt.Errorf("%w: %q", ErrUnsupported, name)
	}
	sum := sha256.Sum256(data)
	b := &Book{
		Format:     format,
		SourceName: name,
		SHA256:     hex.EncodeToString(sum[:]),
		SizeBytes:  int64(len(data)),
		chunkRunes: lim.ChunkRunes,
	}
	var err error
	switch format {
	case "epub":
		err = b.parseEPUB(data, lim)
	case "pdf":
		err = b.parsePDF(data, lim)
	case "md":
		b.parseMarkdown(data, lim)
	case "txt":
		b.parsePlainText(data, lim)
	case "docx", "odt":
		err = b.parseOffice(name, data, lim)
	}
	if err != nil {
		return nil, err
	}
	b.finalize(lim)
	return b, nil
}

func formatOf(name string) string {
	switch strings.ToLower(strings.TrimPrefix(filepath.Ext(name), ".")) {
	case "epub":
		return "epub"
	case "pdf":
		return "pdf"
	case "md", "markdown":
		return "md"
	case "txt", "text":
		return "txt"
	case "docx":
		return "docx"
	case "odt":
		return "odt"
	default:
		return ""
	}
}

// sniffFormat recognises a book by content when the name does not.
func sniffFormat(data []byte) string {
	head := data
	if len(head) > 1024 {
		head = head[:1024]
	}
	if bytes.Contains(head, []byte("%PDF-")) {
		return "pdf"
	}
	zr, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return ""
	}
	names := map[string]bool{}
	for _, f := range zr.File {
		names[strings.TrimPrefix(f.Name, "/")] = true
	}
	switch {
	case names["META-INF/container.xml"]:
		return "epub"
	case names["word/document.xml"]:
		return "docx"
	case names["content.xml"] && names["mimetype"]:
		return "odt"
	}
	return ""
}

func readFileBounded(path string, maxBytes int64) ([]byte, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	if st, err := f.Stat(); err == nil && st.Size() > maxBytes {
		return nil, fmt.Errorf("%w: %s pesa %d bytes y el límite es %d", ErrTooLarge, filepath.Base(path), st.Size(), maxBytes)
	}
	data, err := io.ReadAll(io.LimitReader(f, maxBytes+1))
	if err != nil {
		return nil, err
	}
	if int64(len(data)) > maxBytes {
		return nil, fmt.Errorf("%w: %s supera el límite de %d bytes", ErrTooLarge, filepath.Base(path), maxBytes)
	}
	return data, nil
}

// finalize normalises chapters after parsing: trims text, drops
// empty chapters (except PDF pages, whose numbers must stay honest
// for citations), renumbers, remaps TOC chapter pointers, enforces
// chapter/text caps and computes Words + Quality. Parsers that
// already know a special quality verdict (scanned/encrypted PDF,
// DRM EPUB) set b.Quality.Level before calling; finalize fills the
// numbers around it.
func (b *Book) finalize(lim Limits) {
	keepEmpty := b.Format == "pdf"
	remap := map[int]int{} // old 1-based index -> new 1-based index
	var kept []Chapter
	totalText := 0
	for i, c := range b.Chapters {
		c.Text = normalizeBlockText(c.Text)
		if c.Text == "" && !keepEmpty {
			continue
		}
		if len(kept) >= lim.MaxChapters {
			b.Truncated = true
			break
		}
		if totalText+len(c.Text) > lim.MaxTextBytes {
			room := lim.MaxTextBytes - totalText
			if room < 0 {
				room = 0
			}
			c.Text = truncateUTF8(c.Text, room)
			b.Truncated = true
		}
		totalText += len(c.Text)
		c.Words = len(strings.Fields(c.Text))
		kept = append(kept, c)
		remap[i+1] = len(kept)
	}
	b.Chapters = kept
	for i := range b.Chapters {
		b.Chapters[i].Index = i + 1
		if b.Chapters[i].Title == "" {
			if b.Format == "pdf" {
				b.Chapters[i].Title = fmt.Sprintf("Página %d", i+1)
			} else {
				b.Chapters[i].Title = fmt.Sprintf("Capítulo %d", i+1)
			}
		}
	}
	for i := range b.TOC {
		b.TOC[i].Chapter = remap[b.TOC[i].Chapter] // 0 when dropped/unknown
	}
	if b.Title == "" {
		b.Title = titleFromFilename(b.SourceName)
	}
	b.computeQuality()
}

// computeQuality fills Quality from the kept chapters, preserving a
// preset Level (scanned/encrypted) from the parser.
func (b *Book) computeQuality() {
	preset := b.Quality.Level
	presetOCR := b.Quality.NeedsOCR
	warnings := b.Quality.Warnings

	q := Quality{Units: len(b.Chapters), Warnings: warnings}
	totalChars, garbled, totalRunes := 0, 0, 0
	for _, c := range b.Chapters {
		chars := utf8.RuneCountInString(c.Text)
		totalChars += chars
		if c.Words >= 3 {
			q.UnitsWithText++
		} else {
			q.EmptyUnits++
		}
		for _, r := range c.Text {
			totalRunes++
			if r == '�' || (r < 0x20 && r != '\n' && r != '\t') {
				garbled++
			}
		}
	}
	if q.Units > 0 {
		q.CharsPerUnit = float64(totalChars) / float64(q.Units)
	}
	coverage := 0.0
	if q.Units > 0 {
		coverage = float64(q.UnitsWithText) / float64(q.Units)
	}
	density := q.CharsPerUnit / 500
	if density > 1 {
		density = 1
	}
	score := coverage*70 + density*30
	garbleRatio := 0.0
	if totalRunes > 0 {
		garbleRatio = float64(garbled) / float64(totalRunes)
	}
	if garbleRatio > 0.02 {
		score -= 30
		q.Warnings = append(q.Warnings, "parte del texto salió con caracteres ilegibles (fuente sin mapa Unicode o codificación rara)")
	}
	if score < 0 {
		score = 0
	}
	q.Score = int(score + 0.5)

	switch {
	case preset != "":
		q.Level = preset
		q.NeedsOCR = presetOCR
		if preset == QualityScanned || preset == QualityLocked || preset == QualityNoText {
			q.Score = 0
		}
	case q.UnitsWithText == 0:
		q.Level = QualityNoText
		q.Score = 0
	case coverage >= 0.9 && garbleRatio <= 0.02:
		q.Level = QualityGood
	default:
		q.Level = QualityPartial
		if b.Format == "pdf" && coverage < 0.5 {
			q.NeedsOCR = true
			q.Warnings = append(q.Warnings, "más de la mitad de las páginas no tienen texto: probablemente son imágenes escaneadas")
		}
	}
	b.Quality = q
}

// normalizeBlockText tidies extracted chapter text: CRLF -> LF,
// trailing spaces off, 3+ blank lines collapse to one blank line.
func normalizeBlockText(s string) string {
	s = strings.ReplaceAll(s, "\r\n", "\n")
	s = strings.ReplaceAll(s, "\r", "\n")
	lines := strings.Split(s, "\n")
	out := lines[:0]
	blanks := 0
	for _, line := range lines {
		line = strings.TrimRight(line, " \t")
		if strings.TrimSpace(line) == "" {
			blanks++
			if blanks > 1 {
				continue
			}
			out = append(out, "")
			continue
		}
		blanks = 0
		out = append(out, line)
	}
	return strings.TrimSpace(strings.Join(out, "\n"))
}

func truncateUTF8(s string, max int) string {
	if len(s) <= max {
		return s
	}
	s = s[:max]
	for len(s) > 0 && !utf8.ValidString(s) {
		s = s[:len(s)-1]
	}
	return strings.TrimSpace(s)
}

// decodeText turns bytes into a string: strips a UTF-8 BOM and falls
// back to Latin-1 mapping when the bytes are not valid UTF-8 (old
// Spanish Windows files), instead of producing replacement glyphs.
func decodeText(data []byte) string {
	data = bytes.TrimPrefix(data, []byte{0xEF, 0xBB, 0xBF})
	if utf8.Valid(data) {
		return string(data)
	}
	runes := make([]rune, len(data))
	for i, byt := range data {
		runes[i] = rune(byt)
	}
	return string(runes)
}

// titleFromFilename is the last-resort title: "mi-libro.epub" ->
// "mi libro". Better than showing an empty title in citations.
func titleFromFilename(name string) string {
	base := filepath.Base(name)
	base = strings.TrimSuffix(base, filepath.Ext(base))
	base = strings.NewReplacer("-", " ", "_", " ").Replace(base)
	return strings.Join(strings.Fields(base), " ")
}
