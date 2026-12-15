package convert

import (
	"bytes"
	"encoding/xml"
	"errors"
	"fmt"
	"html"
	"io"
	"net/url"
	"path"
	"strconv"
	"strings"

	"github.com/iglm/chase/internal/office"
)

func (c *converter) convertDocument(name string, data []byte, source, target Format) ([]byte, error) {
	switch source {
	case FormatDOCX, FormatODT:
		return c.convertOffice(name, data, source, target)
	case FormatEPUB:
		return c.convertEPUB(name, data, target)
	}
	return nil, fmt.Errorf("%w: %s -> %s", ErrUnsupported, source, target)
}

// convertOffice delegates DOCX/ODT extraction to internal/office
// (its exported Reader.ExtractBytes), after our own hostile-archive
// pre-scan: office bounds what it reads, but the declared-size /
// ratio / traversal / XXE checks belong in front of any parser.
func (c *converter) convertOffice(name string, data []byte, source, target Format) ([]byte, error) {
	z, err := c.scanZip(data)
	if err != nil {
		return nil, err
	}
	mainPart := "word/document.xml"
	if source == FormatODT {
		mainPart = "content.xml"
	}
	mainXML, ok, err := z.read(mainPart)
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, fmt.Errorf("%w: falta %s, no parece un %s", ErrCorrupt, mainPart, strings.ToUpper(string(source)))
	}
	if err := c.checkXXE(mainPart, mainXML); err != nil {
		return nil, err
	}
	c.noteOfficeParts(z, source)

	reader := office.NewReader(office.Limits{
		MaxFileBytes:         c.lim.MaxInputBytes,
		MaxRows:              c.lim.MaxRows,
		MaxColumns:           c.lim.MaxColumns,
		MaxSheets:            c.lim.MaxSheets,
		MaxTextBytes:         int(c.lim.MaxOutputBytes),
		MaxZipEntries:        c.lim.MaxZipEntries,
		MaxUncompressedBytes: c.lim.MaxUncompressedBytes,
	})
	doc, err := reader.ExtractBytes(name, data)
	if err != nil {
		// Map office errors onto ours without losing the chain.
		switch {
		case isOfficeErr(err, office.ErrTooLarge):
			return nil, fmt.Errorf("%w: %v", ErrTooLarge, err)
		case isOfficeErr(err, office.ErrUnsupported):
			return nil, fmt.Errorf("%w: %v", ErrUnsupported, err)
		default:
			return nil, fmt.Errorf("%w: %v", ErrCorrupt, err)
		}
	}
	for _, note := range doc.Info.Notes {
		c.warn("office: %s", note)
	}
	c.report.Rows = doc.Info.Rows
	c.report.Columns = doc.Info.Columns
	c.report.Sheets = len(doc.Sheets)
	c.loss(LossLayout, "fuentes, tamaños, colores, márgenes, saltos de página y diseño no se conservan en "+strings.ToUpper(string(target)))
	c.loss(LossStructure, "títulos, negritas, cursivas, listas y enlaces quedan como texto plano en orden de lectura")

	var out []byte
	if target == FormatMD {
		out = []byte(c.officeTextToMarkdown(doc))
	} else {
		out = []byte(ensureFinalNewline(doc.Text))
	}
	if doc.Info.Truncated {
		c.loss(LossTruncated, "la extracción se truncó por límites: la salida NO contiene todo el documento")
		return out, fmt.Errorf("%w: %s", ErrTruncated, name)
	}
	return out, nil
}

func isOfficeErr(err, target error) bool {
	// office wraps its sentinels with %w, so errors.Is works; kept
	// as a helper to make the mapping explicit at the call site.
	return errors.Is(err, target)
}

// renderAssumedHeaderTable renders rows as a Markdown table taking
// the first row as header (the acta records the assumption).
func (c *converter) renderAssumedHeaderTable(rows [][]string) []byte {
	if len(rows) == 0 {
		return nil
	}
	return c.renderMarkdownTable(&table{header: rows[0], rows: rows[1:]})
}

// noteOfficeParts inventories the parts office does not extract, so
// the acta can name them instead of silently dropping them.
func (c *converter) noteOfficeParts(z *zipArchive, source Format) {
	if source == FormatDOCX {
		if n := z.countPrefix("word/media/"); n > 0 {
			c.lossN(LossImages, "imágenes del documento omitidas", n)
		}
		if z.has("word/vbaProject.bin") {
			c.loss(LossMacros, "macros VBA presentes: no se ejecutan ni se conservan")
		}
		if n := z.countPrefix("word/embeddings/") + z.countPrefix("word/activeX/"); n > 0 {
			c.lossN(LossEmbedded, "objetos incrustados/ActiveX omitidos", n)
		}
		extra := 0
		for _, p := range []string{"word/footnotes.xml", "word/endnotes.xml", "word/comments.xml"} {
			if z.has(p) {
				extra++
			}
		}
		extra += z.countPrefix("word/header") + z.countPrefix("word/footer")
		if extra > 0 {
			c.lossN(LossHeadersFooters, "encabezados, pies, notas al pie/final o comentarios no incluidos", extra)
		}
		return
	}
	// ODT
	if n := z.countPrefix("Pictures/"); n > 0 {
		c.lossN(LossImages, "imágenes del documento omitidas", n)
	}
	if n := z.countPrefix("Basic/") + z.countPrefix("Scripts/"); n > 0 {
		c.lossN(LossMacros, "macros/scripts presentes: no se ejecutan ni se conservan", n)
	}
	if n := z.countPrefix("Object "); n > 0 {
		c.lossN(LossEmbedded, "objetos incrustados omitidos", n)
	}
}

// officeTextToMarkdown renders office's plain text as Markdown:
// tab-joined lines (table rows, in reading order) become pipe
// tables; other lines become paragraphs with literal Markdown
// metacharacters escaped so the text stays text.
func (c *converter) officeTextToMarkdown(doc office.Document) string {
	if strings.TrimSpace(doc.Text) == "" && len(doc.Sheets) > 0 {
		// Text was empty (e.g. only tables past the text cap):
		// render the sheets directly.
		var b strings.Builder
		for _, sheet := range doc.Sheets {
			if len(doc.Sheets) > 1 {
				b.WriteString("## " + escapeMDText(sheet.Name) + "\n\n")
			}
			b.Write(c.renderAssumedHeaderTable(sheet.Rows))
			b.WriteByte('\n')
		}
		c.loss(LossTablesAssumedHdr, "en cada tabla se tomó la primera fila como encabezado Markdown")
		return b.String()
	}
	lines := strings.Split(doc.Text, "\n")
	var b strings.Builder
	for i := 0; i < len(lines); {
		line := lines[i]
		if strings.Contains(line, "\t") {
			// A run of tab lines is one table.
			j := i
			var rows [][]string
			for j < len(lines) && strings.Contains(lines[j], "\t") {
				rows = append(rows, strings.Split(lines[j], "\t"))
				j++
			}
			if len(rows) >= 2 {
				b.Write(c.renderAssumedHeaderTable(rows))
				c.loss(LossTablesAssumedHdr, "en cada tabla se tomó la primera fila como encabezado Markdown")
			} else {
				b.WriteString(escapeMDText(strings.ReplaceAll(line, "\t", " | ")))
				b.WriteString("\n\n")
			}
			b.WriteByte('\n')
			i = j
			continue
		}
		if strings.TrimSpace(line) != "" {
			b.WriteString(escapeMDText(strings.TrimSpace(line)))
			b.WriteString("\n\n")
		}
		i++
	}
	return ensureFinalNewline(strings.TrimRight(b.String(), "\n"))
}

// escapeMDText escapes inline Markdown metacharacters in plain
// text so rendering the output shows the original characters.
func escapeMDText(s string) string {
	r := strings.NewReplacer(
		`\`, `\\`, "`", "\\`", "*", `\*`, "_", `\_`,
		"[", `\[`, "]", `\]`, "<", `\<`, ">", `\>`,
	)
	s = r.Replace(s)
	// Leading block markers would turn a paragraph into a heading,
	// quote or list item.
	if s != "" {
		switch s[0] {
		case '#', '-', '+':
			s = `\` + s
		}
	}
	return s
}

func ensureFinalNewline(s string) string {
	if s == "" {
		return "\n"
	}
	if !strings.HasSuffix(s, "\n") {
		return s + "\n"
	}
	return s
}

// --- EPUB ---

type epubBook struct {
	title    string
	creator  string
	language string
	chapters []string // zip paths, spine order
}

// convertEPUB reads an EPUB in spine order: META-INF/container.xml
// names the OPF, the OPF manifest+spine name the chapters, and each
// XHTML chapter is rendered to Markdown/TXT. CSS, fonts, images and
// layout are inventoried in the acta, never rendered.
func (c *converter) convertEPUB(name string, data []byte, target Format) ([]byte, error) {
	z, err := c.scanZip(data)
	if err != nil {
		return nil, err
	}
	if z.has("META-INF/encryption.xml") {
		return nil, fmt.Errorf("%w: EPUB con cifrado/DRM (META-INF/encryption.xml)", ErrUnsupported)
	}
	if mime, ok, err := z.read("mimetype"); err != nil {
		return nil, err
	} else if ok && strings.TrimSpace(string(mime)) != "application/epub+zip" {
		c.warn("la entrada mimetype dice %q, no application/epub+zip", strings.TrimSpace(string(mime)))
	}
	containerXML, ok, err := z.read("META-INF/container.xml")
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, fmt.Errorf("%w: falta META-INF/container.xml, no parece un EPUB", ErrCorrupt)
	}
	if err := c.checkXXE("META-INF/container.xml", containerXML); err != nil {
		return nil, err
	}
	opfPath := parseContainer(containerXML)
	if opfPath == "" {
		return nil, fmt.Errorf("%w: container.xml no declara el archivo OPF", ErrCorrupt)
	}
	if err := checkInternalPath(opfPath); err != nil {
		return nil, err
	}
	opfXML, ok, err := z.read(opfPath)
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, fmt.Errorf("%w: el OPF declarado %q no está en el EPUB", ErrCorrupt, opfPath)
	}
	if err := c.checkXXE(opfPath, opfXML); err != nil {
		return nil, err
	}
	book, err := c.parseOPF(opfPath, opfXML)
	if err != nil {
		return nil, err
	}
	if len(book.chapters) == 0 {
		return nil, fmt.Errorf("%w: el EPUB no declara capítulos en el spine", ErrCorrupt)
	}
	c.report.Chapters = len(book.chapters)
	c.noteEPUBParts(z)
	c.loss(LossLayout, "CSS, fuentes, maquetación y paginación del EPUB no se conservan en "+strings.ToUpper(string(target)))
	c.loss(LossMetadata, "metadatos del EPUB (salvo título/autor/idioma) no se conservan")

	var b strings.Builder
	if book.title != "" {
		if target == FormatMD {
			b.WriteString("# " + escapeMDText(book.title) + "\n\n")
		} else {
			b.WriteString(book.title + "\n\n")
		}
	}
	if book.creator != "" {
		if target == FormatMD {
			b.WriteString("*" + escapeMDText(book.creator) + "*\n\n")
		} else {
			b.WriteString(book.creator + "\n\n")
		}
	}
	for _, chapter := range book.chapters {
		raw, ok, err := z.read(chapter)
		if err != nil {
			return nil, err
		}
		if !ok {
			c.warn("capítulo declarado %q no está en el EPUB; se omitió", chapter)
			continue
		}
		if err := c.checkXXE(chapter, raw); err != nil {
			return nil, err
		}
		text := c.decodeText(raw)
		rendered := c.xhtmlToText(text, target)
		if strings.TrimSpace(rendered) == "" {
			continue
		}
		b.WriteString(strings.TrimRight(rendered, "\n"))
		b.WriteString("\n\n")
		if int64(b.Len()) > c.lim.MaxOutputBytes {
			return nil, fmt.Errorf("%w: la salida supera %d bytes", ErrTooLarge, c.lim.MaxOutputBytes)
		}
	}
	return []byte(ensureFinalNewline(strings.TrimRight(b.String(), "\n"))), nil
}

// checkInternalPath rejects absolute or escaping paths declared
// inside a document (OPF hrefs, container rootfile).
func checkInternalPath(p string) error {
	if p == "" || strings.HasPrefix(p, "/") || strings.Contains(p, "\\") ||
		strings.Contains(p, "://") || strings.HasPrefix(path.Clean(p), "../") || path.Clean(p) == ".." {
		return fmt.Errorf("%w: ruta interna peligrosa %q", ErrUnsafe, p)
	}
	return nil
}

func parseContainer(data []byte) string {
	dec := xml.NewDecoder(bytes.NewReader(data))
	dec.Strict = false
	for {
		tok, err := dec.Token()
		if err != nil {
			return ""
		}
		if t, ok := tok.(xml.StartElement); ok && t.Name.Local == "rootfile" {
			for _, a := range t.Attr {
				if a.Name.Local == "full-path" {
					return a.Value
				}
			}
		}
	}
}

// parseOPF extracts metadata, manifest and spine (reading order).
func (c *converter) parseOPF(opfPath string, data []byte) (epubBook, error) {
	var book epubBook
	manifest := map[string]string{} // id -> zip path
	mediaTypes := map[string]string{}
	var spine []string
	dec := xml.NewDecoder(bytes.NewReader(data))
	dec.Strict = false
	var capture string
	var buf strings.Builder
	for {
		tok, err := dec.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			return book, fmt.Errorf("%w: OPF ilegible: %v", ErrCorrupt, err)
		}
		switch t := tok.(type) {
		case xml.StartElement:
			switch t.Name.Local {
			case "title", "creator", "language":
				capture = t.Name.Local
				buf.Reset()
			case "item":
				id, href, media := xmlAttr(t, "id"), xmlAttr(t, "href"), xmlAttr(t, "media-type")
				if id != "" && href != "" {
					resolved, err := resolveEPUBHref(opfPath, href)
					if err != nil {
						return book, err
					}
					manifest[id] = resolved
					mediaTypes[id] = media
				}
			case "itemref":
				if idref := xmlAttr(t, "idref"); idref != "" {
					if xmlAttr(t, "linear") == "no" {
						c.loss(LossStructure, "elementos del spine marcados linear=\"no\" se incluyeron en orden de lectura")
					}
					spine = append(spine, idref)
				}
			}
		case xml.CharData:
			if capture != "" {
				buf.Write([]byte(t))
			}
		case xml.EndElement:
			if capture == t.Name.Local {
				text := strings.Join(strings.Fields(buf.String()), " ")
				switch capture {
				case "title":
					if book.title == "" {
						book.title = text
					}
				case "creator":
					if book.creator == "" {
						book.creator = text
					} else if text != "" {
						book.creator += ", " + text
					}
				case "language":
					if book.language == "" {
						book.language = text
					}
				}
				capture = ""
			}
		}
	}
	for _, idref := range spine {
		p, ok := manifest[idref]
		if !ok {
			c.warn("spine referencia %q, que no está en el manifest; se omitió", idref)
			continue
		}
		media := mediaTypes[idref]
		if media != "" && media != "application/xhtml+xml" && media != "text/html" {
			c.loss(LossStructure, "elementos del spine que no son XHTML se omitieron")
			continue
		}
		book.chapters = append(book.chapters, p)
	}
	return book, nil
}

func xmlAttr(t xml.StartElement, local string) string {
	for _, a := range t.Attr {
		if a.Name.Local == local {
			return a.Value
		}
	}
	return ""
}

// resolveEPUBHref resolves a manifest href against the OPF folder,
// rejecting external URLs and paths escaping the archive.
func resolveEPUBHref(opfPath, href string) (string, error) {
	href = strings.SplitN(href, "#", 2)[0]
	if strings.Contains(href, "://") || strings.HasPrefix(href, "//") {
		return "", fmt.Errorf("%w: href externo en el EPUB %q", ErrUnsafe, href)
	}
	unescaped, err := url.PathUnescape(href)
	if err != nil {
		return "", fmt.Errorf("%w: href ilegible %q", ErrCorrupt, href)
	}
	dir := path.Dir(opfPath)
	joined := unescaped
	if dir != "." {
		joined = path.Join(dir, unescaped)
	} else {
		joined = path.Clean(unescaped)
	}
	if err := checkInternalPath(joined); err != nil {
		return "", err
	}
	return joined, nil
}

func (c *converter) noteEPUBParts(z *zipArchive) {
	images, styles, fonts := 0, 0, 0
	for name := range z.files {
		switch strings.ToLower(path.Ext(name)) {
		case ".jpg", ".jpeg", ".png", ".gif", ".webp", ".svg":
			images++
		case ".css":
			styles++
		case ".ttf", ".otf", ".woff", ".woff2":
			fonts++
		}
	}
	if images > 0 {
		c.lossN(LossImages, "imágenes del EPUB omitidas (se conserva el texto alternativo en el capítulo)", images)
	}
	if styles > 0 {
		c.lossN(LossLayout, "hojas de estilo CSS omitidas", styles)
	}
	if fonts > 0 {
		c.lossN(LossLayout, "fuentes incrustadas omitidas", fonts)
	}
}

// --- XHTML chapter -> Markdown/TXT ---

// xhtmlToText renders one XHTML chapter. Headings, paragraphs,
// lists, quotes, preformatted text and tables keep their shape;
// inline emphasis/code/links become Markdown in MD mode and plain
// text in TXT mode. Script/style/head content is dropped.
func (c *converter) xhtmlToText(src string, target Format) string {
	md := target == FormatMD
	var (
		out      strings.Builder
		line     strings.Builder
		skipTag  string
		skipDeep int
		inPre    bool
		listKind []string // "ul"/"ol" stack
		listNo   []int
		quote    int
		linkHref string
		linkText *strings.Builder
		// table state
		inTable       bool
		tblRows       [][]string
		tblRow        []string
		tblCell       *strings.Builder
		heading       int
		pendingMarker string
	)
	flushLine := func() {
		raw := line.String()
		text := strings.Join(strings.Fields(raw), " ")
		// Keep list nesting indent, which Fields would erase.
		if trimmed := strings.TrimLeft(raw, " "); strings.HasPrefix(trimmed, "- ") {
			text = raw[:len(raw)-len(trimmed)] + text
		}
		line.Reset()
		if text == "" {
			return
		}
		if text == "-" || (len(text) > 1 && text[len(text)-1] == '.' && isAllDigits(text[:len(text)-1])) {
			// <li><p>texto</p></li>: the marker flushed alone;
			// hold it for the paragraph that follows.
			pendingMarker = text + " "
			return
		}
		if pendingMarker != "" {
			text = pendingMarker + text
			pendingMarker = ""
		}
		prefix := ""
		if heading > 0 && md {
			prefix = strings.Repeat("#", heading) + " "
		} else if quote > 0 && md {
			prefix = strings.Repeat("> ", quote)
		} else if quote > 0 {
			prefix = strings.Repeat("  ", quote)
		}
		out.WriteString(prefix + text + "\n\n")
		heading = 0
	}
	flushCell := func() {
		if tblCell != nil {
			tblRow = append(tblRow, collapseSpace(tblCell.String()))
			tblCell = nil
		}
	}
	flushTableRow := func() {
		flushCell()
		if len(tblRow) > 0 {
			tblRows = append(tblRows, tblRow)
			tblRow = nil
		}
	}
	flushTable := func() {
		flushTableRow()
		if len(tblRows) == 0 {
			return
		}
		if md && len(tblRows) >= 2 {
			out.Write(c.renderAssumedHeaderTable(tblRows))
			c.loss(LossTablesAssumedHdr, "en cada tabla se tomó la primera fila como encabezado Markdown")
		} else {
			for _, row := range tblRows {
				out.WriteString(strings.Join(row, "\t") + "\n")
			}
		}
		out.WriteByte('\n')
		tblRows = nil
	}
	emit := func(s string) {
		switch {
		case linkText != nil:
			linkText.WriteString(s)
		case tblCell != nil:
			tblCell.WriteString(s)
		case inPre:
			out.WriteString(s)
		default:
			line.WriteString(s)
		}
	}

	tokenizeHTML(src,
		func(text string) {
			if skipTag != "" {
				return
			}
			emit(html.UnescapeString(text))
		},
		func(tag htmlTag) {
			if skipTag != "" {
				if tag.name == skipTag {
					if tag.closing {
						skipDeep--
						if skipDeep <= 0 {
							skipTag = ""
						}
					} else {
						skipDeep++
					}
				}
				return
			}
			switch tag.name {
			case "script", "style", "head":
				if !tag.closing {
					skipTag = tag.name
					skipDeep = 1
					if tag.name != "head" {
						c.loss(LossScriptStyle, "contenido <script>/<style> descartado, nunca ejecutado")
					}
				}
			case "h1", "h2", "h3", "h4", "h5", "h6":
				flushLine()
				if !tag.closing {
					heading, _ = strconv.Atoi(tag.name[1:])
				}
			case "p", "div", "section", "article", "header", "footer", "figure", "figcaption":
				flushLine()
			case "blockquote":
				flushLine()
				if tag.closing {
					if quote > 0 {
						quote--
					}
				} else {
					quote++
				}
			case "pre":
				flushLine()
				inPre = !tag.closing
				if tag.closing {
					out.WriteString("\n")
				} else if md {
					out.WriteString("```\n")
				}
				if tag.closing && md {
					out.WriteString("```\n\n")
				}
			case "ul", "ol":
				flushLine()
				if tag.closing {
					if len(listKind) > 0 {
						listKind = listKind[:len(listKind)-1]
						listNo = listNo[:len(listNo)-1]
					}
				} else {
					listKind = append(listKind, tag.name)
					listNo = append(listNo, 0)
				}
			case "li":
				if !tag.closing {
					flushLine()
					indent := strings.Repeat("  ", max(len(listKind)-1, 0))
					marker := "- "
					if len(listKind) > 0 && listKind[len(listKind)-1] == "ol" {
						listNo[len(listNo)-1]++
						marker = strconv.Itoa(listNo[len(listNo)-1]) + ". "
					}
					line.WriteString(indent + marker)
				} else {
					flushLine()
				}
			case "br":
				if !tag.closing {
					emit("\n")
					if tblCell == nil && linkText == nil && !inPre {
						// Soft break inside a paragraph: keep the
						// line together, whitespace collapse wins.
						line.WriteByte(' ')
					}
				}
			case "hr":
				if !tag.closing {
					flushLine()
					if md {
						out.WriteString("---\n\n")
					}
				}
			case "strong", "b", "em", "i", "code":
				if md && tblCell == nil && !inPre {
					marker := map[string]string{"strong": "**", "b": "**", "em": "*", "i": "*", "code": "`"}[tag.name]
					emit(marker)
				}
			case "a":
				if tag.closing {
					if linkText != nil {
						text := strings.Join(strings.Fields(linkText.String()), " ")
						href := linkHref
						linkText = nil
						linkHref = ""
						switch {
						case md && isSafeExternalHref(href):
							emit("[" + text + "](" + href + ")")
						case href != "" && !isSafeExternalHref(href) && isDangerousHref(href):
							c.loss(LossUnsafeLink, "enlaces con esquema peligroso (javascript:/data:) se dejaron como texto")
							emit(text)
						default:
							if href != "" && !strings.HasPrefix(href, "#") {
								c.loss(LossLinks, "enlaces internos/relativos se conservaron solo como texto visible")
							}
							emit(text)
						}
					}
				} else if linkText == nil {
					linkHref = strings.TrimSpace(tag.attrs["href"])
					linkText = &strings.Builder{}
				}
			case "img":
				if !tag.closing {
					alt := strings.TrimSpace(tag.attrs["alt"])
					if alt != "" {
						emit("[Imagen: " + alt + "]")
					} else {
						c.loss(LossImages, "imágenes sin texto alternativo omitidas")
					}
				}
			case "table":
				if tag.closing {
					flushTable()
					inTable = false
				} else {
					flushLine()
					inTable = true
				}
			case "tr":
				if inTable {
					flushTableRow()
				}
			case "td", "th":
				if inTable {
					if tag.closing {
						flushCell()
					} else {
						flushCell()
						tblCell = &strings.Builder{}
					}
				}
			}
		})
	flushTable()
	flushLine()
	return out.String()
}

func isSafeExternalHref(href string) bool {
	lower := strings.ToLower(href)
	return strings.HasPrefix(lower, "https://") || strings.HasPrefix(lower, "http://") ||
		strings.HasPrefix(lower, "mailto:")
}

func isDangerousHref(href string) bool {
	lower := strings.ToLower(strings.TrimSpace(href))
	return strings.HasPrefix(lower, "javascript:") || strings.HasPrefix(lower, "data:") ||
		strings.HasPrefix(lower, "vbscript:")
}

func isAllDigits(s string) bool {
	if s == "" {
		return false
	}
	for _, r := range s {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}
