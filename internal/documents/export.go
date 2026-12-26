package documents

import (
	"fmt"
	"html"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/iglm/chase/internal/statefile"
)

// ExportFormat is a delivery format for a document. HTML is a
// standalone page (inline CSS, no external assets) the owner can
// open in any browser or attach; TXT strips Markdown markup; MD is
// the document itself (a .txt source gains a "# Title" heading);
// Word is a real .docx package (binary, delivered in
// ExportResult.Bytes, never in Content).
type ExportFormat string

const (
	ExportHTML     ExportFormat = "html"
	ExportText     ExportFormat = "txt"
	ExportMarkdown ExportFormat = "md"
	ExportWord     ExportFormat = "docx"
)

// ParseExportFormat maps owner/agent words ("html", "texto",
// "markdown"...) onto an ExportFormat. Empty is an error here: an
// export without a target format is a caller bug, not a default.
func ParseExportFormat(s string) (ExportFormat, error) {
	switch strings.ToLower(strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(s), "."))) {
	case "html", "htm", "web", "pagina":
		return ExportHTML, nil
	case "txt", "texto", "text", "plano":
		return ExportText, nil
	case "md", "markdown":
		return ExportMarkdown, nil
	case "docx", "word":
		return ExportWord, nil
	}
	return "", fmt.Errorf("%w: formato de exportación %q (usa html, txt, md o docx)", ErrInvalid, s)
}

func (f ExportFormat) extension() string {
	switch f {
	case ExportHTML:
		return ".html"
	case ExportText:
		return ".txt"
	case ExportWord:
		return ".docx"
	default:
		return ".md"
	}
}

// ExportResult is a rendered export. Export only renders (Content +
// suggested file Name) and writes nothing, so the agent decides how
// to deliver it; WriteExport additionally saves it under
// Dir/exportaciones/ and fills Path.
type ExportResult struct {
	Name   string       `json:"nombre"` // suggested file name, e.g. "carta-alcaldia.html"
	Format ExportFormat `json:"formato"`
	// Content carries the text formats (html/txt/md). A binary
	// format (docx) leaves it empty and fills Bytes instead, so a
	// JSON rendering of the result never carries a mangled ZIP.
	Content string `json:"contenido,omitempty"`
	Bytes   []byte `json:"-"`
	Path    string `json:"ruta,omitempty"` // set only by WriteExport
}

// payload is the exact byte stream WriteExport persists: Bytes for
// binary formats, Content otherwise.
func (r ExportResult) payload() []byte {
	if r.Bytes != nil {
		return r.Bytes
	}
	return []byte(r.Content)
}

// Export renders the document matching ref in the target format.
func (s *Store) Export(ref string, format ExportFormat) (ExportResult, error) {
	doc, err := s.Get(ref)
	if err != nil {
		return ExportResult{}, err
	}
	return renderExport(doc, format)
}

// WriteExport renders like Export and also saves the result to
// Dir/exportaciones/<base>.<ext> atomically (0600, folder 0700),
// returning the full path in the result. The exportaciones folder is
// a fixed subfolder of Dir, never caller-controlled, so it cannot
// escape the drawer; List/Search ignore it.
func (s *Store) WriteExport(ref string, format ExportFormat) (ExportResult, error) {
	var result ExportResult
	err := s.mutate(func() error {
		name, err := s.resolve(ref)
		if err != nil {
			return err
		}
		path, err := s.pathFor(name)
		if err != nil {
			return err
		}
		doc, err := s.readDoc(name, path)
		if err != nil {
			return err
		}
		result, err = renderExport(doc, format)
		if err != nil {
			return err
		}
		dir, err := s.realDir()
		if err != nil {
			return err
		}
		outDir := filepath.Join(dir, exportsDir)
		if err := os.MkdirAll(outDir, 0o700); err != nil {
			return err
		}
		// result.Name derives from the validated document name with
		// only the extension swapped; re-validate its shape anyway
		// before joining, defense in depth.
		if filepath.Base(result.Name) != result.Name || strings.Contains(result.Name, "..") {
			return fmt.Errorf("%w: nombre de exportación %q", ErrInvalid, result.Name)
		}
		outPath := filepath.Join(outDir, result.Name)
		if err := statefile.WriteAtomic(outPath, result.payload()); err != nil {
			return err
		}
		result.Path = outPath
		return nil
	})
	return result, err
}

func renderExport(doc Document, format ExportFormat) (ExportResult, error) {
	base := strings.TrimSuffix(doc.Name, filepath.Ext(doc.Name))
	result := ExportResult{Format: format, Name: base + format.extension()}
	switch format {
	case ExportHTML:
		result.Content = markdownToHTML(doc.Title, doc.Content)
	case ExportText:
		result.Content = stripMarkdown(doc.Content)
	case ExportMarkdown:
		if doc.Format == FormatMarkdown {
			result.Content = doc.Content
		} else {
			result.Content = "# " + doc.Title + "\n\n" + strings.TrimSpace(doc.Content) + "\n"
		}
	case ExportWord:
		data, err := ExportDOCX(doc.Title, doc.Content)
		if err != nil {
			return ExportResult{}, err
		}
		result.Bytes = data
	default:
		return ExportResult{}, fmt.Errorf("%w: formato de exportación %q (usa html, txt, md o docx)", ErrInvalid, format)
	}
	// Solo los formatos de texto ganan el salto de línea final: a un
	// paquete ZIP (.docx) no se le añade ni un byte.
	if result.Bytes == nil && !strings.HasSuffix(result.Content, "\n") {
		result.Content += "\n"
	}
	return result, nil
}

// ---------------------------------------------------------------------
// Minimal Markdown rendering (stdlib only, escape-first)
// ---------------------------------------------------------------------
//
// This is deliberately a small, safe subset — headings, paragraphs,
// bold/italic/code, links (http/https/mailto only), bullet and
// numbered lists, blockquotes, horizontal rules and simple pipe
// tables — not a full CommonMark engine. All source text is
// HTML-escaped before any markup is generated, so a document can
// never inject script into its own export.

var (
	reBold   = regexp.MustCompile(`\*\*([^*]+)\*\*`)
	reItalic = regexp.MustCompile(`\*([^*]+)\*`)
	reCode   = regexp.MustCompile("`([^`]+)`")
	reLink   = regexp.MustCompile(`\[([^\]]+)\]\(([^)\s]+)\)`)
	reOLItem = regexp.MustCompile(`^\d+[.)]\s+(.*)$`)
)

// inlineHTML renders inline markup on already-escaped text.
func inlineHTML(escaped string) string {
	escaped = reCode.ReplaceAllString(escaped, "<code>$1</code>")
	escaped = reBold.ReplaceAllString(escaped, "<strong>$1</strong>")
	escaped = reItalic.ReplaceAllString(escaped, "<em>$1</em>")
	escaped = reLink.ReplaceAllStringFunc(escaped, func(m string) string {
		parts := reLink.FindStringSubmatch(m)
		url := parts[2]
		lower := strings.ToLower(url)
		if strings.HasPrefix(lower, "http://") || strings.HasPrefix(lower, "https://") ||
			strings.HasPrefix(lower, "mailto:") {
			return `<a href="` + url + `">` + parts[1] + `</a>`
		}
		return parts[1] // unsafe scheme: keep the text, drop the link
	})
	return escaped
}

func markdownToHTML(title, content string) string {
	var body strings.Builder
	lines := strings.Split(strings.ReplaceAll(content, "\r\n", "\n"), "\n")
	inList := "" // "", "ul" or "ol"
	closeList := func() {
		if inList != "" {
			fmt.Fprintf(&body, "</%s>\n", inList)
			inList = ""
		}
	}
	for i := 0; i < len(lines); i++ {
		line := strings.TrimRight(lines[i], " \t")
		trimmed := strings.TrimSpace(line)
		switch {
		case trimmed == "":
			closeList()
		case isTableRow(trimmed) && i+1 < len(lines) && isTableSeparator(strings.TrimSpace(lines[i+1])):
			closeList()
			i = renderTable(&body, lines, i)
		case strings.HasPrefix(trimmed, "### "):
			closeList()
			fmt.Fprintf(&body, "<h3>%s</h3>\n", inlineHTML(html.EscapeString(strings.TrimSpace(trimmed[4:]))))
		case strings.HasPrefix(trimmed, "## "):
			closeList()
			fmt.Fprintf(&body, "<h2>%s</h2>\n", inlineHTML(html.EscapeString(strings.TrimSpace(trimmed[3:]))))
		case strings.HasPrefix(trimmed, "# "):
			closeList()
			fmt.Fprintf(&body, "<h1>%s</h1>\n", inlineHTML(html.EscapeString(strings.TrimSpace(trimmed[2:]))))
		case trimmed == "---" || trimmed == "***" || trimmed == "___":
			closeList()
			body.WriteString("<hr>\n")
		case strings.HasPrefix(trimmed, "> "):
			closeList()
			fmt.Fprintf(&body, "<blockquote>%s</blockquote>\n", inlineHTML(html.EscapeString(strings.TrimSpace(trimmed[2:]))))
		case strings.HasPrefix(trimmed, "- ") || strings.HasPrefix(trimmed, "* "):
			if inList != "ul" {
				closeList()
				body.WriteString("<ul>\n")
				inList = "ul"
			}
			fmt.Fprintf(&body, "<li>%s</li>\n", inlineHTML(html.EscapeString(strings.TrimSpace(trimmed[2:]))))
		case reOLItem.MatchString(trimmed):
			if inList != "ol" {
				closeList()
				body.WriteString("<ol>\n")
				inList = "ol"
			}
			item := reOLItem.FindStringSubmatch(trimmed)[1]
			fmt.Fprintf(&body, "<li>%s</li>\n", inlineHTML(html.EscapeString(strings.TrimSpace(item))))
		default:
			closeList()
			// A trailing double space is a Markdown line break.
			br := ""
			if strings.HasSuffix(line, "  ") {
				br = "<br>"
			}
			fmt.Fprintf(&body, "<p>%s%s</p>\n", inlineHTML(html.EscapeString(trimmed)), br)
		}
	}
	closeList()

	var page strings.Builder
	page.WriteString("<!DOCTYPE html>\n<html lang=\"es\">\n<head>\n<meta charset=\"utf-8\">\n")
	page.WriteString("<meta name=\"viewport\" content=\"width=device-width, initial-scale=1\">\n")
	fmt.Fprintf(&page, "<title>%s</title>\n", html.EscapeString(title))
	page.WriteString("<style>body{font-family:Georgia,serif;max-width:44rem;margin:2rem auto;padding:0 1rem;line-height:1.6;color:#1a1a1a}h1,h2,h3{font-family:Helvetica,Arial,sans-serif;line-height:1.25}table{border-collapse:collapse}th,td{border:1px solid #999;padding:.35rem .6rem;text-align:left}blockquote{border-left:3px solid #999;margin-left:0;padding-left:1rem;color:#444}code{background:#f0f0f0;padding:.1rem .3rem;border-radius:3px}</style>\n")
	page.WriteString("</head>\n<body>\n")
	page.WriteString(body.String())
	page.WriteString("</body>\n</html>\n")
	return page.String()
}

func isTableRow(s string) bool {
	return strings.HasPrefix(s, "|") && strings.HasSuffix(s, "|") && strings.Count(s, "|") >= 3
}

func isTableSeparator(s string) bool {
	if !isTableRow(s) {
		return false
	}
	for _, cell := range tableCells(s) {
		cell = strings.Trim(cell, " :-")
		if cell != "" {
			return false
		}
	}
	return true
}

func tableCells(s string) []string {
	parts := strings.Split(strings.Trim(s, "|"), "|")
	for i := range parts {
		parts[i] = strings.TrimSpace(parts[i])
	}
	return parts
}

// renderTable renders the pipe table starting at lines[start]
// (header, separator, rows...) and returns the index of its last row.
func renderTable(body *strings.Builder, lines []string, start int) int {
	body.WriteString("<table>\n<thead><tr>")
	for _, cell := range tableCells(strings.TrimSpace(lines[start])) {
		fmt.Fprintf(body, "<th>%s</th>", inlineHTML(html.EscapeString(cell)))
	}
	body.WriteString("</tr></thead>\n<tbody>\n")
	i := start + 2
	for ; i < len(lines); i++ {
		row := strings.TrimSpace(lines[i])
		if !isTableRow(row) {
			break
		}
		body.WriteString("<tr>")
		for _, cell := range tableCells(row) {
			fmt.Fprintf(body, "<td>%s</td>", inlineHTML(html.EscapeString(cell)))
		}
		body.WriteString("</tr>\n")
	}
	body.WriteString("</tbody>\n</table>\n")
	return i - 1
}

// stripMarkdown removes Markdown markup keeping the readable text:
// headings keep their words, links keep "text (url)", emphasis and
// code markers vanish, list bullets stay as "- ".
func stripMarkdown(content string) string {
	var out []string
	for _, line := range strings.Split(strings.ReplaceAll(content, "\r\n", "\n"), "\n") {
		trimmed := strings.TrimSpace(line)
		switch {
		case strings.HasPrefix(trimmed, "### "):
			trimmed = strings.TrimSpace(trimmed[4:])
		case strings.HasPrefix(trimmed, "## "):
			trimmed = strings.TrimSpace(trimmed[3:])
		case strings.HasPrefix(trimmed, "# "):
			trimmed = strings.TrimSpace(trimmed[2:])
		case strings.HasPrefix(trimmed, "> "):
			trimmed = strings.TrimSpace(trimmed[2:])
		case trimmed == "---" || trimmed == "***" || trimmed == "___":
			trimmed = ""
		case isTableSeparator(trimmed):
			continue
		case isTableRow(trimmed):
			trimmed = strings.Join(tableCells(trimmed), " | ")
		}
		trimmed = reLink.ReplaceAllString(trimmed, "$1 ($2)")
		trimmed = reBold.ReplaceAllString(trimmed, "$1")
		trimmed = reItalic.ReplaceAllString(trimmed, "$1")
		trimmed = reCode.ReplaceAllString(trimmed, "$1")
		out = append(out, trimmed)
	}
	// Collapse 3+ blank lines into one blank line.
	var collapsed []string
	blank := 0
	for _, line := range out {
		if line == "" {
			blank++
			if blank > 1 {
				continue
			}
		} else {
			blank = 0
		}
		collapsed = append(collapsed, line)
	}
	return strings.TrimSpace(strings.Join(collapsed, "\n")) + "\n"
}
