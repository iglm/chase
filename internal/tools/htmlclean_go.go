package tools

import (
	"html"
	"net/url"
	"strings"
)

var skippedHTMLTags = map[string]bool{
	"script":   true,
	"style":    true,
	"noscript": true,
	"nav":      true,
	"footer":   true,
	"svg":      true,
}

var newlineBlockTags = map[string]bool{
	"div":        true,
	"section":    true,
	"article":    true,
	"header":     true,
	"main":       true,
	"aside":      true,
	"tr":         true,
	"blockquote": true,
}

type htmlAnchorFrame struct {
	href string
	buf  strings.Builder
}

// CleanHTMLToMarkdown converts raw HTML into clean Markdown/plain text using
// only the Go standard library. It strips script/style/noscript/nav/footer/svg
// elements (including their contents), converts h1-h3, p, br, li, a, strong,
// em, code, and pre to Markdown, unescapes HTML entities, removes utm_* query
// parameters from links, and collapses excessive blank lines.
func CleanHTMLToMarkdown(raw string) string {
	if strings.TrimSpace(raw) == "" {
		return ""
	}

	raw = strings.ReplaceAll(raw, "\r\n", "\n")
	raw = strings.ReplaceAll(raw, "\r", "\n")

	var out strings.Builder
	var anchors []htmlAnchorFrame

	target := func() *strings.Builder {
		if len(anchors) > 0 {
			return &anchors[len(anchors)-1].buf
		}
		return &out
	}

	writeBlockBreak := func(newlines string) {
		b := target()
		cur := b.String()
		if cur == "" {
			return
		}
		if strings.HasSuffix(cur, newlines) {
			return
		}
		if newlines == "\n\n" && strings.HasSuffix(cur, "\n") {
			b.WriteByte('\n')
			return
		}
		b.WriteString(newlines)
	}

	var skipTag string
	skipDepth := 0
	inPre := false

	i := 0
	n := len(raw)
	for i < n {
		lt := strings.IndexByte(raw[i:], '<')
		if lt == -1 {
			if skipDepth == 0 {
				writeCleanText(target(), raw[i:], inPre)
			}
			break
		}

		if lt > 0 && skipDepth == 0 {
			writeCleanText(target(), raw[i:i+lt], inPre)
		}
		i += lt

		// HTML comment: <!-- ... -->
		if strings.HasPrefix(raw[i:], "<!--") {
			end := strings.Index(raw[i+4:], "-->")
			if end == -1 {
				break
			}
			i += 4 + end + 3
			continue
		}

		gt := findTagEnd(raw, i)
		if gt == -1 {
			if skipDepth == 0 {
				writeCleanText(target(), raw[i:], inPre)
			}
			break
		}

		tagRaw := raw[i+1 : gt]
		i = gt + 1

		name, attrs, isClosing, isSelfClosing := parseHTMLTag(tagRaw)
		if name == "" {
			continue
		}

		// Currently skipping a stripped subtree.
		if skipDepth > 0 {
			if name == skipTag {
				if isClosing {
					skipDepth--
					if skipDepth == 0 {
						skipTag = ""
					}
				} else if !isSelfClosing {
					skipDepth++
				}
			}
			continue
		}

		// Entering a stripped subtree.
		if !isClosing && skippedHTMLTags[name] {
			if !isSelfClosing {
				if name == "script" || name == "style" {
					endIdx := findRawTextClosingTag(raw, i, name)
					if endIdx == -1 {
						break
					}
					i = endIdx
				} else {
					skipTag = name
					skipDepth = 1
				}
			}
			continue
		}

		switch name {
		case "h1":
			if !isClosing {
				writeBlockBreak("\n\n")
				target().WriteString("# ")
			} else {
				writeBlockBreak("\n\n")
			}
		case "h2":
			if !isClosing {
				writeBlockBreak("\n\n")
				target().WriteString("## ")
			} else {
				writeBlockBreak("\n\n")
			}
		case "h3":
			if !isClosing {
				writeBlockBreak("\n\n")
				target().WriteString("### ")
			} else {
				writeBlockBreak("\n\n")
			}
		case "p":
			writeBlockBreak("\n\n")
		case "br":
			target().WriteByte('\n')
		case "hr":
			writeBlockBreak("\n\n")
			target().WriteString("---")
			writeBlockBreak("\n\n")
		case "ul", "ol":
			writeBlockBreak("\n")
		case "li":
			if !isClosing {
				writeBlockBreak("\n")
				target().WriteString("- ")
			} else {
				writeBlockBreak("\n")
			}
		case "strong":
			target().WriteString("**")
		case "em":
			target().WriteByte('*')
		case "pre":
			if !isClosing {
				inPre = true
				writeBlockBreak("\n\n")
				target().WriteString("```\n")
			} else {
				if inPre {
					cur := target().String()
					if !strings.HasSuffix(cur, "\n") {
						target().WriteByte('\n')
					}
					target().WriteString("```")
					writeBlockBreak("\n\n")
					inPre = false
				}
			}
		case "code":
			if !inPre {
				target().WriteByte('`')
			}
		case "a":
			if !isClosing {
				href := extractHTMLAttr(attrs, "href")
				anchors = append(anchors, htmlAnchorFrame{href: href})
			} else if len(anchors) > 0 {
				frame := anchors[len(anchors)-1]
				anchors = anchors[:len(anchors)-1]
				renderAnchor(target(), frame.buf.String(), frame.href)
			}
		default:
			if newlineBlockTags[name] {
				writeBlockBreak("\n")
			}
		}
	}

	// Flush any unclosed anchors.
	for len(anchors) > 0 {
		frame := anchors[len(anchors)-1]
		anchors = anchors[:len(anchors)-1]
		renderAnchor(target(), frame.buf.String(), frame.href)
	}

	// Close an unclosed preformatted fence cleanly.
	if inPre {
		cur := out.String()
		if !strings.HasSuffix(cur, "\n") {
			out.WriteByte('\n')
		}
		out.WriteString("```")
	}

	return normalizeMarkdownOutput(out.String())
}

func renderAnchor(dst *strings.Builder, text, rawHref string) {
	cleanedText := strings.TrimSpace(text)
	cleanedHref := stripUTMParams(rawHref)

	if cleanedHref == "" || strings.HasPrefix(strings.ToLower(cleanedHref), "javascript:") {
		dst.WriteString(cleanedText)
		return
	}
	if cleanedText == "" {
		dst.WriteString(cleanedHref)
		return
	}
	if cleanedText == cleanedHref {
		dst.WriteString(cleanedText)
		return
	}

	dst.WriteByte('[')
	dst.WriteString(cleanedText)
	dst.WriteString("](")
	dst.WriteString(cleanedHref)
	dst.WriteByte(')')
}

func stripUTMParams(rawURL string) string {
	trimmed := strings.TrimSpace(html.UnescapeString(rawURL))
	if trimmed == "" {
		return ""
	}
	lower := strings.ToLower(trimmed)
	if strings.HasPrefix(lower, "#") ||
		strings.HasPrefix(lower, "mailto:") ||
		strings.HasPrefix(lower, "tel:") ||
		strings.HasPrefix(lower, "javascript:") {
		return trimmed
	}

	u, err := url.Parse(trimmed)
	if err != nil {
		return trimmed
	}
	if u.RawQuery == "" {
		return u.String()
	}

	q := u.Query()
	changed := false
	for key := range q {
		if strings.HasPrefix(strings.ToLower(key), "utm_") {
			delete(q, key)
			changed = true
		}
	}
	if changed {
		u.RawQuery = q.Encode()
	}
	return u.String()
}

func writeCleanText(dst *strings.Builder, text string, inPre bool) {
	if text == "" {
		return
	}
	unescaped := html.UnescapeString(text)
	if inPre {
		dst.WriteString(unescaped)
		return
	}

	var b strings.Builder
	b.Grow(len(unescaped))
	prevSpace := false
	for _, r := range unescaped {
		if r == ' ' || r == '\t' || r == '\n' || r == '\r' || r == '\f' || r == '\v' {
			if !prevSpace {
				b.WriteByte(' ')
				prevSpace = true
			}
			continue
		}
		b.WriteRune(r)
		prevSpace = false
	}

	s := b.String()
	if s == " " {
		cur := dst.String()
		if cur == "" || strings.HasSuffix(cur, " ") || strings.HasSuffix(cur, "\n") || strings.HasSuffix(cur, "# ") || strings.HasSuffix(cur, "- ") {
			return
		}
	} else if strings.HasPrefix(s, " ") {
		cur := dst.String()
		if cur == "" || strings.HasSuffix(cur, " ") || strings.HasSuffix(cur, "\n") {
			s = s[1:]
		}
	}
	dst.WriteString(s)
}

func findTagEnd(s string, start int) int {
	var quote byte
	for i := start + 1; i < len(s); i++ {
		c := s[i]
		if quote != 0 {
			if c == quote {
				quote = 0
			}
			continue
		}
		if c == '"' || c == '\'' {
			quote = c
			continue
		}
		if c == '>' {
			return i
		}
	}
	return -1
}

// findRawTextClosingTag finds the index right after </tagName...> (case-insensitive).
func findRawTextClosingTag(s string, start int, tagName string) int {
	n := len(s)
	tlen := len(tagName)
	for i := start; i < n; i++ {
		if s[i] != '<' || i+2+tlen > n || s[i+1] != '/' {
			continue
		}
		if !strings.EqualFold(s[i+2:i+2+tlen], tagName) {
			continue
		}
		j := i + 2 + tlen
		for j < n && (s[j] == ' ' || s[j] == '\t' || s[j] == '\n' || s[j] == '\r') {
			j++
		}
		if j < n && s[j] == '>' {
			return j + 1
		}
	}
	return -1
}

func parseHTMLTag(tagRaw string) (name, attrs string, isClosing, isSelfClosing bool) {
	s := strings.TrimSpace(tagRaw)
	if s == "" || s[0] == '!' || s[0] == '?' {
		return "", "", false, false
	}
	if s[0] == '/' {
		isClosing = true
		s = strings.TrimSpace(s[1:])
	}
	if strings.HasSuffix(s, "/") {
		isSelfClosing = true
		s = strings.TrimSpace(s[:len(s)-1])
	}
	if s == "" {
		return "", "", false, false
	}

	endName := 0
	for endName < len(s) {
		c := s[endName]
		if c == ' ' || c == '\t' || c == '\n' || c == '\r' || c == '/' {
			break
		}
		endName++
	}
	name = strings.ToLower(s[:endName])
	if endName < len(s) {
		attrs = strings.TrimSpace(s[endName:])
	}
	return name, attrs, isClosing, isSelfClosing
}

func extractHTMLAttr(attrs, target string) string {
	target = strings.ToLower(target)
	i := 0
	n := len(attrs)
	for i < n {
		// Skip whitespace.
		for i < n && (attrs[i] == ' ' || attrs[i] == '\t' || attrs[i] == '\n' || attrs[i] == '\r') {
			i++
		}
		if i >= n {
			break
		}

		// Read attribute name.
		nameStart := i
		for i < n && attrs[i] != '=' && attrs[i] != ' ' && attrs[i] != '\t' && attrs[i] != '\n' && attrs[i] != '\r' {
			i++
		}
		name := strings.ToLower(attrs[nameStart:i])

		// Skip whitespace before '='.
		for i < n && (attrs[i] == ' ' || attrs[i] == '\t' || attrs[i] == '\n' || attrs[i] == '\r') {
			i++
		}
		if i >= n || attrs[i] != '=' {
			continue
		}
		i++ // skip '='

		// Skip whitespace after '='.
		for i < n && (attrs[i] == ' ' || attrs[i] == '\t' || attrs[i] == '\n' || attrs[i] == '\r') {
			i++
		}
		if i >= n {
			break
		}

		var val string
		if attrs[i] == '"' || attrs[i] == '\'' {
			q := attrs[i]
			i++
			valStart := i
			for i < n && attrs[i] != q {
				i++
			}
			val = attrs[valStart:i]
			if i < n {
				i++
			}
		} else {
			valStart := i
			for i < n && attrs[i] != ' ' && attrs[i] != '\t' && attrs[i] != '\n' && attrs[i] != '\r' {
				i++
			}
			val = attrs[valStart:i]
		}

		if name == target {
			return val
		}
	}
	return ""
}

func normalizeMarkdownOutput(s string) string {
	lines := strings.Split(s, "\n")
	var out []string
	inFence := false
	blankCount := 0

	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "```") {
			inFence = !inFence
			out = append(out, trimmed)
			blankCount = 0
			continue
		}

		if inFence {
			out = append(out, line)
			blankCount = 0
			continue
		}

		cleaned := strings.TrimRight(line, " \t")
		if strings.TrimSpace(cleaned) == "" {
			blankCount++
			if blankCount <= 1 && len(out) > 0 {
				out = append(out, "")
			}
			continue
		}

		blankCount = 0
		out = append(out, strings.TrimLeft(cleaned, " \t"))
	}

	// Trim trailing blank lines.
	for len(out) > 0 && out[len(out)-1] == "" {
		out = out[:len(out)-1]
	}
	return strings.Join(out, "\n")
}
