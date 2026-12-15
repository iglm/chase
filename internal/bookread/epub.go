package bookread

import (
	"archive/zip"
	"bytes"
	"encoding/xml"
	"fmt"
	"io"
	"net/url"
	"path"
	"strings"
)

// EPUB reading, stdlib only: archive/zip + encoding/xml token streams.
//
// Path: META-INF/container.xml -> OPF package document -> metadata
// (dc:title/creator/language), manifest (id -> href/media-type) and
// spine (reading order). Chapters are the spine's XHTML documents in
// order; the table of contents comes from the EPUB 3 nav document
// (properties="nav") or the EPUB 2 NCX, whichever exists. Chapter
// titles prefer the TOC label, then the first h1/h2 in the document.
//
// Safety: entry count and total decompressed bytes are capped (zip
// bombs), hrefs are resolved inside the zip and anything escaping
// the root ("../") is skipped, encrypted entries and DRM
// (META-INF/encryption.xml) are declared, never decrypted.

type zipBook struct {
	files     map[string]*zip.File
	lim       Limits
	readBytes int64
}

func openZipBook(data []byte, lim Limits) (*zipBook, error) {
	zr, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return nil, fmt.Errorf("%w: no es un ZIP válido (%v)", ErrCorrupt, err)
	}
	if len(zr.File) > lim.MaxZipEntries {
		return nil, fmt.Errorf("%w: el ZIP trae %d entradas y el límite es %d", ErrTooLarge, len(zr.File), lim.MaxZipEntries)
	}
	z := &zipBook{files: map[string]*zip.File{}, lim: lim}
	for _, f := range zr.File {
		name := path.Clean("/" + strings.TrimPrefix(f.Name, "/"))
		z.files[strings.TrimPrefix(name, "/")] = f
	}
	return z, nil
}

// read returns one entry's decompressed bytes within the total
// uncompressed budget. Missing entries are not an error: ok=false.
func (z *zipBook) read(name string) (data []byte, ok bool, err error) {
	f, present := z.files[name]
	if !present {
		return nil, false, nil
	}
	if f.Flags&0x1 != 0 {
		return nil, false, fmt.Errorf("%w: %s está cifrado", ErrCorrupt, name)
	}
	remaining := z.lim.MaxUncompressedBytes - z.readBytes
	if remaining <= 0 || f.UncompressedSize64 > uint64(remaining) {
		return nil, false, fmt.Errorf("%w: el contenido descomprimido supera el límite de %d bytes", ErrTooLarge, z.lim.MaxUncompressedBytes)
	}
	rc, err := f.Open()
	if err != nil {
		return nil, false, fmt.Errorf("%w: no pude abrir %s (%v)", ErrCorrupt, name, err)
	}
	defer rc.Close()
	data, err = io.ReadAll(io.LimitReader(rc, remaining+1))
	if err != nil {
		return nil, false, fmt.Errorf("%w: no pude leer %s (%v)", ErrCorrupt, name, err)
	}
	if int64(len(data)) > remaining {
		return nil, false, fmt.Errorf("%w: el contenido descomprimido supera el límite de %d bytes", ErrTooLarge, z.lim.MaxUncompressedBytes)
	}
	z.readBytes += int64(len(data))
	return data, true, nil
}

func (z *zipBook) has(name string) bool {
	_, ok := z.files[name]
	return ok
}

// xmlStream is a lenient XML/XHTML token decoder: real-world EPUBs
// carry HTML entities (&nbsp; and friends) and Latin-1 charsets that
// encoding/xml rejects in strict mode.
func xmlStream(data []byte) *xml.Decoder {
	dec := xml.NewDecoder(bytes.NewReader(data))
	dec.Strict = false
	dec.Entity = htmlEntities
	dec.CharsetReader = func(charset string, input io.Reader) (io.Reader, error) {
		switch strings.ToLower(charset) {
		case "utf-8", "utf8", "":
			return input, nil
		case "iso-8859-1", "latin1", "windows-1252", "cp1252":
			raw, err := io.ReadAll(input)
			if err != nil {
				return nil, err
			}
			runes := make([]rune, len(raw))
			for i, byt := range raw {
				runes[i] = rune(byt)
			}
			return strings.NewReader(string(runes)), nil
		default:
			return nil, fmt.Errorf("bookread: charset no soportado: %s", charset)
		}
	}
	return dec
}

var htmlEntities = map[string]string{
	"nbsp": "\u00a0", "mdash": "—", "ndash": "–", "hellip": "…",
	"laquo": "«", "raquo": "»", "ldquo": "“", "rdquo": "”",
	"lsquo": "‘", "rsquo": "’", "copy": "©", "reg": "®",
	"trade": "™", "middot": "·", "bull": "•", "deg": "°",
	"aacute": "á", "eacute": "é", "iacute": "í", "oacute": "ó",
	"uacute": "ú", "ntilde": "ñ", "Aacute": "Á", "Eacute": "É",
	"Iacute": "Í", "Oacute": "Ó", "Uacute": "Ú", "Ntilde": "Ñ",
	"uuml": "ü", "Uuml": "Ü", "iexcl": "¡", "iquest": "¿",
	"szlig": "ß", "ccedil": "ç", "agrave": "à", "egrave": "è",
}

func xmlAttr(t xml.StartElement, local string) string {
	for _, a := range t.Attr {
		if a.Name.Local == local {
			return a.Value
		}
	}
	return ""
}

// resolveHref resolves a manifest/TOC href against the directory of
// the file that references it, staying inside the zip. It returns
// the clean zip path and the fragment ("" when absent). ok=false
// when the href escapes the root or is an external URL.
func resolveHref(baseDir, href string) (zipPath, fragment string, ok bool) {
	href = strings.TrimSpace(href)
	if href == "" || strings.Contains(href, "://") || strings.HasPrefix(href, "mailto:") {
		return "", "", false
	}
	if i := strings.IndexByte(href, '#'); i >= 0 {
		fragment = href[i+1:]
		href = href[:i]
	}
	if unesc, err := url.PathUnescape(href); err == nil {
		href = unesc
	}
	if href == "" {
		return "", fragment, false // same-document fragment only
	}
	joined := path.Join(baseDir, href)
	if joined == ".." || strings.HasPrefix(joined, "../") || strings.HasPrefix(joined, "/") {
		return "", "", false
	}
	return joined, fragment, true
}

type manifestItem struct {
	href       string // resolved zip path
	mediaType  string
	properties string
}

func (b *Book) parseEPUB(data []byte, lim Limits) error {
	z, err := openZipBook(data, lim)
	if err != nil {
		return err
	}
	container, ok, err := z.read("META-INF/container.xml")
	if err != nil {
		return err
	}
	if !ok {
		return fmt.Errorf("%w: falta META-INF/container.xml, no parece un EPUB", ErrCorrupt)
	}
	opfPath := containerRootfile(container)
	if opfPath == "" {
		return fmt.Errorf("%w: container.xml no declara el documento OPF", ErrCorrupt)
	}
	opf, ok, err := z.read(opfPath)
	if err != nil {
		return err
	}
	if !ok {
		return fmt.Errorf("%w: falta el OPF %q declarado en container.xml", ErrCorrupt, opfPath)
	}
	opfDir := path.Dir(opfPath)
	if opfDir == "." {
		opfDir = ""
	}
	manifest, spine, ncxID := b.parseOPF(opf, opfDir)
	if len(spine) == 0 {
		return fmt.Errorf("%w: el OPF no declara orden de lectura (spine vacío)", ErrCorrupt)
	}

	// Table of contents: EPUB 3 nav first, EPUB 2 NCX as fallback.
	navPath := ""
	for _, item := range manifest {
		if strings.Contains(" "+item.properties+" ", " nav ") {
			navPath = item.href
			break
		}
	}
	if navPath != "" {
		if navData, ok, err := z.read(navPath); err == nil && ok {
			b.TOC = parseNavTOC(navData, path.Dir(navPath))
		}
	}
	if len(b.TOC) == 0 && ncxID != "" {
		if item, present := manifest[ncxID]; present {
			if ncxData, ok, err := z.read(item.href); err == nil && ok {
				b.TOC = parseNCXTOC(ncxData, path.Dir(item.href))
			}
		}
	}
	tocTitleByHref := map[string]string{}
	for _, e := range b.TOC {
		if e.Href != "" && tocTitleByHref[e.Href] == "" {
			tocTitleByHref[e.Href] = e.Title
		}
	}

	chapterByHref := map[string]int{}
	for _, idref := range spine {
		item, present := manifest[idref]
		if !present {
			b.Notes = append(b.Notes, fmt.Sprintf("el spine cita %q pero no está en el manifest; se omitió", idref))
			continue
		}
		if item.href == navPath {
			continue // the nav document is the TOC, not a chapter
		}
		if !isContentDocument(item.mediaType) {
			continue
		}
		raw, ok, err := z.read(item.href)
		if err != nil {
			return err
		}
		if !ok {
			b.Notes = append(b.Notes, fmt.Sprintf("falta el capítulo %q dentro del EPUB; se omitió", item.href))
			continue
		}
		text, heading := xhtmlToText(raw)
		title := tocTitleByHref[item.href]
		if title == "" {
			title = heading
		}
		b.Chapters = append(b.Chapters, Chapter{Title: title, Href: item.href, Text: text})
		if _, seen := chapterByHref[item.href]; !seen {
			chapterByHref[item.href] = len(b.Chapters) // pre-finalize index
		}
	}
	for i := range b.TOC {
		b.TOC[i].Chapter = chapterByHref[b.TOC[i].Href]
	}
	if z.has("META-INF/encryption.xml") {
		b.Notes = append(b.Notes, "el EPUB trae encryption.xml (DRM u ofuscación de fuentes)")
		extracted := 0
		for _, c := range b.Chapters {
			extracted += len(strings.Fields(c.Text))
		}
		if extracted == 0 {
			b.Quality.Level = QualityLocked
			b.Quality.Warnings = append(b.Quality.Warnings, "no se pudo extraer texto y el EPUB declara cifrado/DRM")
		}
	}
	return nil
}

func isContentDocument(mediaType string) bool {
	switch strings.ToLower(strings.TrimSpace(mediaType)) {
	case "application/xhtml+xml", "text/html", "application/xml", "":
		return true
	default:
		return false
	}
}

func containerRootfile(container []byte) string {
	dec := xmlStream(container)
	for {
		tok, err := dec.Token()
		if err != nil {
			return ""
		}
		if t, ok := tok.(xml.StartElement); ok && t.Name.Local == "rootfile" {
			if p := xmlAttr(t, "full-path"); p != "" {
				return strings.TrimPrefix(path.Clean("/"+p), "/")
			}
		}
	}
}

// parseOPF extracts metadata into b and returns manifest, spine
// idrefs in reading order, and the NCX id (spine toc attribute).
func (b *Book) parseOPF(opf []byte, opfDir string) (map[string]manifestItem, []string, string) {
	manifest := map[string]manifestItem{}
	var spine []string
	ncxID := ""
	dec := xmlStream(opf)
	var capture string // title, creator, language while inside the element
	var buf strings.Builder
	for {
		tok, err := dec.Token()
		if err != nil {
			break
		}
		switch t := tok.(type) {
		case xml.StartElement:
			switch t.Name.Local {
			case "title", "creator", "language":
				// Dublin Core lives in <metadata>; the same local
				// names elsewhere are rare enough to accept, but
				// only the first of each wins.
				capture = t.Name.Local
				buf.Reset()
			case "item":
				id := xmlAttr(t, "id")
				href, _, ok := resolveHref(opfDir, xmlAttr(t, "href"))
				if id != "" && ok {
					manifest[id] = manifestItem{
						href:       href,
						mediaType:  xmlAttr(t, "media-type"),
						properties: xmlAttr(t, "properties"),
					}
				}
			case "spine":
				ncxID = xmlAttr(t, "toc")
			case "itemref":
				if strings.EqualFold(xmlAttr(t, "linear"), "no") {
					continue // auxiliary content, not reading order
				}
				if idref := xmlAttr(t, "idref"); idref != "" {
					spine = append(spine, idref)
				}
			}
		case xml.CharData:
			if capture != "" {
				buf.Write([]byte(t))
			}
		case xml.EndElement:
			if capture != "" && t.Name.Local == capture {
				value := strings.Join(strings.Fields(buf.String()), " ")
				switch capture {
				case "title":
					if b.Title == "" {
						b.Title = value
					}
				case "creator":
					if b.Author == "" {
						b.Author = value
					} else if value != "" && !strings.Contains(b.Author, value) {
						b.Author += ", " + value
					}
				case "language":
					if b.Language == "" {
						b.Language = value
					}
				}
				capture = ""
			}
		}
	}
	return manifest, spine, ncxID
}

// parseNavTOC reads an EPUB 3 navigation document: the <nav> whose
// epub:type mentions "toc" (or the first nav), nested ol/li/a giving
// depth. Hrefs are resolved to zip paths, fragments dropped.
func parseNavTOC(nav []byte, navDir string) []TOCEntry {
	if navDir == "." {
		navDir = ""
	}
	type entry struct {
		TOCEntry
		inTOC bool
	}
	var all []entry
	dec := xmlStream(nav)
	navDepth, olDepth := 0, 0
	navIsTOC := false
	seenTOCNav := false
	var link *entry
	var linkText strings.Builder
	for {
		tok, err := dec.Token()
		if err != nil {
			break
		}
		switch t := tok.(type) {
		case xml.StartElement:
			switch t.Name.Local {
			case "nav":
				if navDepth == 0 {
					navIsTOC = strings.Contains(xmlAttr(t, "type"), "toc")
					if navIsTOC {
						seenTOCNav = true
					}
					olDepth = 0
				}
				navDepth++
			case "ol", "ul":
				if navDepth > 0 {
					olDepth++
				}
			case "a":
				if navDepth > 0 {
					href, _, _ := resolveHref(navDir, xmlAttr(t, "href"))
					depth := olDepth - 1
					if depth < 0 {
						depth = 0
					}
					link = &entry{TOCEntry: TOCEntry{Href: href, Depth: depth}, inTOC: navIsTOC}
					linkText.Reset()
				}
			}
		case xml.CharData:
			if link != nil {
				linkText.Write([]byte(t))
			}
		case xml.EndElement:
			switch t.Name.Local {
			case "nav":
				if navDepth > 0 {
					navDepth--
				}
			case "ol", "ul":
				if navDepth > 0 && olDepth > 0 {
					olDepth--
				}
			case "a":
				if link != nil {
					link.Title = strings.Join(strings.Fields(linkText.String()), " ")
					if link.Title != "" {
						all = append(all, *link)
					}
					link = nil
				}
			}
		}
	}
	var out []TOCEntry
	for _, e := range all {
		if seenTOCNav && !e.inTOC {
			continue // landmarks/page-list navs are not the TOC
		}
		out = append(out, e.TOCEntry)
	}
	return out
}

// parseNCXTOC reads an EPUB 2 NCX: nested navPoint elements, each
// with navLabel/text and content src.
func parseNCXTOC(ncx []byte, ncxDir string) []TOCEntry {
	if ncxDir == "." {
		ncxDir = ""
	}
	var out []TOCEntry
	dec := xmlStream(ncx)
	depth := 0
	inNavMap := false
	var cur *TOCEntry
	var captureText bool
	var buf strings.Builder
	for {
		tok, err := dec.Token()
		if err != nil {
			break
		}
		switch t := tok.(type) {
		case xml.StartElement:
			switch t.Name.Local {
			case "navMap":
				inNavMap = true
			case "navPoint":
				if inNavMap {
					if cur != nil && cur.Title != "" {
						out = append(out, *cur)
					}
					cur = &TOCEntry{Depth: depth}
					depth++
				}
			case "text":
				if cur != nil {
					captureText = true
					buf.Reset()
				}
			case "content":
				if cur != nil {
					href, _, _ := resolveHref(ncxDir, xmlAttr(t, "src"))
					cur.Href = href
				}
			}
		case xml.CharData:
			if captureText {
				buf.Write([]byte(t))
			}
		case xml.EndElement:
			switch t.Name.Local {
			case "text":
				if captureText && cur != nil && cur.Title == "" {
					cur.Title = strings.Join(strings.Fields(buf.String()), " ")
				}
				captureText = false
			case "navPoint":
				if inNavMap {
					if cur != nil && cur.Title != "" {
						out = append(out, *cur)
					}
					cur = nil
					if depth > 0 {
						depth--
					}
				}
			case "navMap":
				inNavMap = false
			}
		}
	}
	return out
}

var blockElements = map[string]bool{
	"p": true, "h1": true, "h2": true, "h3": true, "h4": true,
	"h5": true, "h6": true, "li": true, "div": true, "section": true,
	"article": true, "blockquote": true, "tr": true, "pre": true,
	"figcaption": true, "caption": true, "dt": true, "dd": true,
	"header": true, "footer": true, "aside": true, "address": true,
}

// xhtmlToText flattens an XHTML chapter to plain text (block elements
// become line breaks, script/style/head are dropped) and returns the
// first h1/h2 as the heading candidate for the chapter title.
func xhtmlToText(data []byte) (text, heading string) {
	dec := xmlStream(data)
	var sb strings.Builder
	skipDepth := 0
	headingDepth := 0
	var headingBuf strings.Builder
	newline := func() {
		if sb.Len() > 0 {
			sb.WriteByte('\n')
		}
	}
	for {
		tok, err := dec.Token()
		if err != nil {
			break
		}
		switch t := tok.(type) {
		case xml.StartElement:
			name := strings.ToLower(t.Name.Local)
			switch name {
			case "script", "style", "head":
				skipDepth++
			case "br":
				if skipDepth == 0 {
					newline()
				}
			case "td", "th":
				if skipDepth == 0 {
					sb.WriteByte('\t')
				}
			default:
				if skipDepth == 0 && blockElements[name] {
					newline()
				}
			}
			if skipDepth == 0 && heading == "" && (name == "h1" || name == "h2") {
				headingDepth++
				headingBuf.Reset()
			}
		case xml.CharData:
			if skipDepth > 0 {
				continue
			}
			s := string(t)
			if strings.TrimSpace(s) == "" && strings.Contains(s, "\n") {
				continue // pretty-printing whitespace between blocks
			}
			sb.WriteString(s)
			if headingDepth > 0 {
				headingBuf.WriteString(s)
			}
		case xml.EndElement:
			name := strings.ToLower(t.Name.Local)
			switch name {
			case "script", "style", "head":
				if skipDepth > 0 {
					skipDepth--
				}
			default:
				if skipDepth == 0 && blockElements[name] {
					newline()
				}
			}
			if headingDepth > 0 && (name == "h1" || name == "h2") {
				headingDepth--
				if headingDepth == 0 {
					heading = strings.Join(strings.Fields(headingBuf.String()), " ")
				}
			}
		}
	}
	// Collapse runs of spaces/tabs inside lines (XHTML indentation).
	lines := strings.Split(sb.String(), "\n")
	for i, line := range lines {
		lines[i] = strings.Join(strings.Fields(line), " ")
	}
	return strings.Join(lines, "\n"), heading
}
