package documents

import (
	"strings"

	"github.com/iglm/chase/internal/documentos/pdf"
)

// ExportPDF converts a simple Markdown document (headings #, ##, ###,
// bullet items starting with "- ", and paragraphs) into A4 PDF bytes
// using internal/documentos/pdf.
func ExportPDF(title, markdown string) ([]byte, error) {
	doc := pdf.NuevoDocumento(strings.TrimSpace(title), "")

	var paragraph []string
	flushParagraph := func() {
		if len(paragraph) == 0 {
			return
		}
		doc.Parrafo(strings.Join(paragraph, " "))
		paragraph = paragraph[:0]
	}

	normalized := strings.ReplaceAll(markdown, "\r\n", "\n")
	for _, rawLine := range strings.Split(normalized, "\n") {
		line := strings.TrimSpace(rawLine)
		switch {
		case line == "":
			flushParagraph()
		case strings.HasPrefix(line, "### "):
			flushParagraph()
			doc.Encabezado(3, strings.TrimSpace(line[4:]))
		case strings.HasPrefix(line, "## "):
			flushParagraph()
			doc.Encabezado(2, strings.TrimSpace(line[3:]))
		case strings.HasPrefix(line, "# "):
			flushParagraph()
			doc.Encabezado(1, strings.TrimSpace(line[2:]))
		case strings.HasPrefix(line, "- "):
			flushParagraph()
			doc.Vineta(strings.TrimSpace(line[2:]))
		default:
			paragraph = append(paragraph, line)
		}
	}
	flushParagraph()

	return doc.Render()
}
