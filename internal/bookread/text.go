package bookread

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/iglm/chase/internal/office"
	"github.com/iglm/chase/internal/pdfread"
)

// Basic non-EPUB formats. Markdown splits on #/## headings; TXT,
// DOCX and ODT split on explicit chapter lines ("Capítulo 3 …",
// "Chapter IV", "Parte 2"); DOCX/ODT text itself comes from
// internal/office (heading styles are not recovered there, hence the
// heuristic split — declared in Notes). PDF delegates to
// internal/pdfread, one chapter per page, and its scanned/encrypted
// detection becomes the Quality verdict.

var (
	mdHeadingRe   = regexp.MustCompile(`^(#{1,6})\s+(.*?)\s*#*\s*$`)
	mdImageRe     = regexp.MustCompile(`!\[([^\]]*)\]\([^)]*\)`)
	mdLinkRe      = regexp.MustCompile(`\[([^\]]*)\]\([^)]*\)`)
	mdRefLinkRe   = regexp.MustCompile(`\[([^\]]*)\]\[[^\]]*\]`)
	chapterLineRe = regexp.MustCompile(`(?i)^(cap[ií]tulo|chapter|parte|secci[oó]n|libro)\s+([0-9]+|[ivxlcdm]+)\b[\s.:—-]*(.*)$`)
	frontTitleRe  = regexp.MustCompile(`(?im)^title:\s*["']?(.+?)["']?\s*$`)
)

func (b *Book) parseMarkdown(data []byte, lim Limits) {
	text := decodeText(data)
	lines := strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n")

	// YAML frontmatter: harvest title/author, drop the block.
	if len(lines) > 1 && strings.TrimSpace(lines[0]) == "---" {
		for i := 1; i < len(lines) && i < 50; i++ {
			if strings.TrimSpace(lines[i]) == "---" {
				front := strings.Join(lines[1:i], "\n")
				if m := frontTitleRe.FindStringSubmatch(front); m != nil {
					b.Title = strings.TrimSpace(m[1])
				}
				if m := regexp.MustCompile(`(?im)^author:\s*["']?(.+?)["']?\s*$`).FindStringSubmatch(front); m != nil {
					b.Author = strings.TrimSpace(m[1])
				}
				lines = lines[i+1:]
				break
			}
		}
	}

	var cur *Chapter
	flush := func() {
		if cur != nil {
			b.Chapters = append(b.Chapters, *cur)
			cur = nil
		}
	}
	inFence := false
	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "```") || strings.HasPrefix(trimmed, "~~~") {
			inFence = !inFence
			continue
		}
		if !inFence {
			if m := mdHeadingRe.FindStringSubmatch(line); m != nil && len(m[1]) <= 2 {
				heading := stripMarkdownInline(m[2])
				if len(m[1]) == 1 && b.Title == "" && len(b.Chapters) == 0 && cur == nil {
					b.Title = heading // the book title, not a chapter
					continue
				}
				flush()
				cur = &Chapter{Title: heading}
				b.TOC = append(b.TOC, TOCEntry{
					Title:   heading,
					Depth:   len(m[1]) - 1,
					Chapter: len(b.Chapters) + 1, // pre-finalize index
				})
				continue
			}
		}
		if cur == nil {
			cur = &Chapter{Title: "Inicio"}
		}
		cur.Text += stripMarkdownLine(line, inFence) + "\n"
	}
	flush()
	if len(b.Chapters) == 1 && b.Chapters[0].Title == "Inicio" {
		b.Chapters[0].Title = "" // finalize names it Capítulo 1
		b.TOC = nil
	}
}

// stripMarkdownLine removes the common inline/block Markdown syntax
// while keeping the words (code-fence content passes through raw).
func stripMarkdownLine(line string, raw bool) string {
	if raw {
		return line
	}
	s := strings.TrimSpace(line)
	if s == "---" || s == "***" || s == "___" {
		return ""
	}
	if m := mdHeadingRe.FindStringSubmatch(s); m != nil {
		s = m[2] // h3-h6 stay as text lines inside the chapter
	}
	s = strings.TrimPrefix(s, "> ")
	s = regexp.MustCompile(`^[-*+]\s+`).ReplaceAllString(s, "")
	s = regexp.MustCompile(`^\d+[.)]\s+`).ReplaceAllString(s, "")
	return stripMarkdownInline(s)
}

func stripMarkdownInline(s string) string {
	s = mdImageRe.ReplaceAllString(s, "$1")
	s = mdLinkRe.ReplaceAllString(s, "$1")
	s = mdRefLinkRe.ReplaceAllString(s, "$1")
	s = strings.NewReplacer("**", "", "__", "", "*", "", "`", "").Replace(s)
	return strings.TrimSpace(s)
}

func (b *Book) parsePlainText(data []byte, lim Limits) {
	b.splitChapterLines(decodeText(data))
}

// parseOffice extracts DOCX/ODT via internal/office, then applies
// the same chapter-line split as TXT.
func (b *Book) parseOffice(name string, data []byte, lim Limits) error {
	doc, err := office.NewReader(office.Limits{
		MaxFileBytes:         lim.MaxFileBytes,
		MaxTextBytes:         lim.MaxTextBytes,
		MaxZipEntries:        lim.MaxZipEntries,
		MaxUncompressedBytes: lim.MaxUncompressedBytes,
	}).ExtractBytes(name, data)
	if err != nil {
		return err
	}
	if doc.Info.Truncated {
		b.Truncated = true
	}
	b.Notes = append(b.Notes, "capítulos detectados por líneas «Capítulo N»; los estilos de título del documento no se recuperan")
	b.splitChapterLines(doc.Text)
	return nil
}

// splitChapterLines splits plain text into chapters on explicit
// chapter lines. The heading line becomes the chapter title and is
// not repeated in the body. Text before the first heading becomes
// an "Inicio" chapter when it has substance.
func (b *Book) splitChapterLines(text string) {
	text = strings.ReplaceAll(text, "\r\n", "\n")
	var cur *Chapter
	flush := func() {
		if cur != nil {
			b.Chapters = append(b.Chapters, *cur)
			cur = nil
		}
	}
	for _, line := range strings.Split(text, "\n") {
		trimmed := strings.TrimSpace(line)
		if m := chapterLineRe.FindStringSubmatch(trimmed); m != nil && len([]rune(trimmed)) <= 120 {
			flush()
			title := trimmed
			cur = &Chapter{Title: title}
			b.TOC = append(b.TOC, TOCEntry{Title: title, Chapter: len(b.Chapters) + 1})
			continue
		}
		if cur == nil {
			cur = &Chapter{Title: "Inicio"}
		}
		cur.Text += line + "\n"
	}
	flush()
	if len(b.Chapters) == 1 && b.Chapters[0].Title == "Inicio" {
		b.Chapters[0].Title = ""
		b.TOC = nil
	}
}

// parsePDF delegates to internal/pdfread: one chapter per page so
// citations cite real page numbers, and its scanned/encrypted
// detection becomes the Quality verdict (NeedsOCR for scanned).
func (b *Book) parsePDF(data []byte, lim Limits) error {
	doc, err := pdfread.OpenBytes(data, pdfread.WithLimits(pdfread.Limits{
		MaxFileBytes: lim.MaxFileBytes,
		MaxPages:     lim.MaxChapters,
		MaxTextBytes: lim.MaxTextBytes,
	}))
	if err != nil {
		return err
	}
	info := doc.Info()
	b.Title = info.Title
	b.Truncated = info.Truncated
	switch {
	case info.Encrypted:
		b.Quality.Level = QualityLocked
		b.Quality.Warnings = append(b.Quality.Warnings, "PDF cifrado: este lector no descifra")
	case info.LooksScanned || !info.HasText:
		b.Quality.Level = QualityScanned
		b.Quality.NeedsOCR = true
		b.Quality.Warnings = append(b.Quality.Warnings, "sin capa de texto extraíble: parece escaneado y hace falta OCR")
	}
	for p := 1; p <= doc.PageCount(); p++ {
		text := ""
		if info.HasText && !info.Encrypted {
			// Per-page extraction: an empty (scanned) page inside a
			// text PDF yields "" with no error, keeping numbering.
			text, _ = doc.PageText(p)
		}
		b.Chapters = append(b.Chapters, Chapter{
			Title: fmt.Sprintf("Página %d", p),
			Text:  text,
		})
	}
	if info.Pages > doc.PageCount() {
		b.Notes = append(b.Notes, fmt.Sprintf("el PDF declara ~%d páginas y se mapearon %d con texto localizable", info.Pages, doc.PageCount()))
	}
	return nil
}
