package textoweb

// Capacidad 11: Markdown -> HTML (subconjunto CommonMark+GFM de uso real en
// web/documentación: encabezados ATX/setext, párrafos, énfasis, código en línea
// y cercado, enlaces/imágenes, listas anidadas, citas, tablas GFM, hr,
// tachado, autolinks, HTML en línea escapado salvo paso explícito).

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

// MarkdownOptions controla la conversión.
type MarkdownOptions struct {
	AllowRawHTML bool // por defecto el HTML del fuente se escapa (seguro)
	HeadingIDs   bool // id slug en encabezados
}

// MarkdownToHTML convierte con opciones por defecto seguras.
func MarkdownToHTML(md string) string {
	return MarkdownToHTMLOpts(md, MarkdownOptions{HeadingIDs: true})
}

var (
	reATX      = regexp.MustCompile(`^(#{1,6})\s+(.*?)\s*#*\s*$`)
	reHR       = regexp.MustCompile(`^(\*\*\*+|---+|___+)\s*$`)
	reUL       = regexp.MustCompile(`^(\s*)[-*+]\s+(.*)$`)
	reOL       = regexp.MustCompile(`^(\s*)\d+[.)]\s+(.*)$`)
	reFence    = regexp.MustCompile("^\\s*```(\\S*)\\s*$")
	reTableSep = regexp.MustCompile(`^\s*\|?[\s:|-]+\|?\s*$`)
	reSetext1  = regexp.MustCompile(`^=+\s*$`)
	reSetext2  = regexp.MustCompile(`^-+\s*$`)
)

// MarkdownToHTMLOpts convierte Markdown a HTML.
func MarkdownToHTMLOpts(md string, opts MarkdownOptions) string {
	// quitar frontmatter si viene incluido
	if fm, err := ParseFrontmatter(md); err == nil && fm.Has {
		md = fm.Body
	}
	lines := strings.Split(strings.ReplaceAll(md, "\r\n", "\n"), "\n")
	var out []string
	i := 0
	for i < len(lines) {
		line := lines[i]
		trim := strings.TrimSpace(line)
		if trim == "" {
			i++
			continue
		}
		if m := reFence.FindStringSubmatch(line); m != nil {
			var code []string
			i++
			for i < len(lines) && !reFence.MatchString(lines[i]) {
				code = append(code, lines[i])
				i++
			}
			i++ // cierre
			cls := ""
			if m[1] != "" {
				cls = fmt.Sprintf(` class="language-%s"`, escapeHTML(m[1]))
			}
			out = append(out, "<pre><code"+cls+">"+escapeHTML(strings.Join(code, "\n"))+"\n</code></pre>")
			continue
		}
		if m := reATX.FindStringSubmatch(trim); m != nil {
			lvl := len(m[1])
			out = append(out, headingHTML(lvl, m[2], opts))
			i++
			continue
		}
		if reHR.MatchString(trim) {
			out = append(out, "<hr>")
			i++
			continue
		}
		if strings.HasPrefix(trim, ">") {
			var quote []string
			for i < len(lines) && strings.HasPrefix(strings.TrimSpace(lines[i]), ">") {
				quote = append(quote, strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(lines[i]), ">")))
				i++
			}
			out = append(out, "<blockquote>\n"+MarkdownToHTMLOpts(strings.Join(quote, "\n"), opts)+"\n</blockquote>")
			continue
		}
		// tabla GFM: fila | ... | seguida de separador
		if strings.Contains(line, "|") && i+1 < len(lines) && reTableSep.MatchString(lines[i+1]) && strings.Contains(lines[i+1], "-") {
			header := splitTableRow(line)
			aligns := tableAligns(lines[i+1], len(header))
			i += 2
			var rows [][]string
			for i < len(lines) && strings.Contains(lines[i], "|") && strings.TrimSpace(lines[i]) != "" {
				rows = append(rows, splitTableRow(lines[i]))
				i++
			}
			out = append(out, tableHTML(header, aligns, rows, opts))
			continue
		}
		if reUL.MatchString(line) || reOL.MatchString(line) {
			var items []string
			for i < len(lines) && (reUL.MatchString(lines[i]) || reOL.MatchString(lines[i])) {
				items = append(items, lines[i])
				i++
			}
			out = append(out, listHTML(items, opts))
			continue
		}
		if opts.AllowRawHTML && strings.HasPrefix(trim, "<") {
			out = append(out, line)
			i++
			continue
		}
		// párrafo (con setext)
		var para []string
		for i < len(lines) {
			l := lines[i]
			t := strings.TrimSpace(l)
			if t == "" {
				break
			}
			if len(para) == 1 && reSetext1.MatchString(t) {
				out = append(out, headingHTML(1, para[0], opts))
				para = nil
				i++
				break
			}
			if len(para) == 1 && reSetext2.MatchString(t) {
				out = append(out, headingHTML(2, para[0], opts))
				para = nil
				i++
				break
			}
			if len(para) > 0 && (reATX.MatchString(t) || reFence.MatchString(l) || reUL.MatchString(l) || reOL.MatchString(l) || strings.HasPrefix(t, ">")) {
				break
			}
			para = append(para, t)
			i++
		}
		if len(para) > 0 {
			out = append(out, "<p>"+inlineMD(strings.Join(para, " "), opts)+"</p>")
		}
	}
	return strings.Join(out, "\n")
}

func headingHTML(lvl int, text string, opts MarkdownOptions) string {
	id := ""
	if opts.HeadingIDs {
		id = fmt.Sprintf(` id="%s"`, Slugify(plainInline(text)))
	}
	return fmt.Sprintf("<h%d%s>%s</h%d>", lvl, id, inlineMD(text, opts), lvl)
}

func plainInline(s string) string {
	s = regexp.MustCompile(`[*_`+"`"+`~]`).ReplaceAllString(s, "")
	s = regexp.MustCompile(`!?\[([^\]]*)\]\([^)]*\)`).ReplaceAllString(s, "$1")
	return s
}

func splitTableRow(line string) []string {
	line = strings.TrimSpace(line)
	line = strings.TrimPrefix(line, "|")
	line = strings.TrimSuffix(line, "|")
	parts := strings.Split(line, "|")
	for i := range parts {
		parts[i] = strings.TrimSpace(parts[i])
	}
	return parts
}

func tableAligns(sep string, n int) []string {
	cells := splitTableRow(sep)
	aligns := make([]string, n)
	for i := 0; i < n && i < len(cells); i++ {
		c := cells[i]
		switch {
		case strings.HasPrefix(c, ":") && strings.HasSuffix(c, ":"):
			aligns[i] = "center"
		case strings.HasSuffix(c, ":"):
			aligns[i] = "right"
		case strings.HasPrefix(c, ":"):
			aligns[i] = "left"
		}
	}
	return aligns
}

func tableHTML(header, aligns []string, rows [][]string, opts MarkdownOptions) string {
	var b strings.Builder
	b.WriteString("<table>\n<thead>\n<tr>")
	for i, h := range header {
		b.WriteString("<th" + alignAttr(aligns, i) + ">" + inlineMD(h, opts) + "</th>")
	}
	b.WriteString("</tr>\n</thead>\n<tbody>")
	for _, row := range rows {
		b.WriteString("\n<tr>")
		for i := range header {
			cell := ""
			if i < len(row) {
				cell = row[i]
			}
			b.WriteString("<td" + alignAttr(aligns, i) + ">" + inlineMD(cell, opts) + "</td>")
		}
		b.WriteString("</tr>")
	}
	b.WriteString("\n</tbody>\n</table>")
	return b.String()
}

func alignAttr(aligns []string, i int) string {
	if i < len(aligns) && aligns[i] != "" {
		return fmt.Sprintf(` style="text-align:%s"`, aligns[i])
	}
	return ""
}

type listItem struct {
	indent  int
	ordered bool
	text    string
}

func listHTML(lines []string, opts MarkdownOptions) string {
	var items []listItem
	for _, l := range lines {
		if m := reUL.FindStringSubmatch(l); m != nil {
			items = append(items, listItem{len(m[1]) / 2, false, m[2]})
		} else if m := reOL.FindStringSubmatch(l); m != nil {
			items = append(items, listItem{len(m[1]) / 2, true, m[2]})
		}
	}
	var render func(start, level int) (string, int)
	render = func(start, level int) (string, int) {
		tag := "ul"
		if items[start].ordered {
			tag = "ol"
		}
		var b strings.Builder
		b.WriteString("<" + tag + ">")
		i := start
		for i < len(items) && items[i].indent >= level {
			if items[i].indent > level {
				sub, next := render(i, items[i].indent)
				// insertar sublista dentro del último <li> abierto: se anexa antes de cerrar
				s := b.String()
				s = strings.TrimSuffix(s, "</li>") + sub + "</li>"
				b.Reset()
				b.WriteString(s)
				i = next
				continue
			}
			text := items[i].text
			// tarea GFM
			prefix := ""
			if strings.HasPrefix(text, "[ ] ") {
				prefix = `<input type="checkbox" disabled> `
				text = text[4:]
			} else if strings.HasPrefix(text, "[x] ") || strings.HasPrefix(text, "[X] ") {
				prefix = `<input type="checkbox" disabled checked> `
				text = text[4:]
			}
			b.WriteString("\n<li>" + prefix + inlineMD(text, opts) + "</li>")
			i++
		}
		b.WriteString("\n</" + tag + ">")
		return b.String(), i
	}
	html, _ := render(0, items[0].indent)
	return html
}

var (
	reCodeSpan = regexp.MustCompile("`([^`]+)`")
	reImg      = regexp.MustCompile(`!\[([^\]]*)\]\((\S+?)(?:\s+"([^"]*)")?\)`)
	reLink     = regexp.MustCompile(`\[([^\]]+)\]\((\S+?)(?:\s+"([^"]*)")?\)`)
	reAutoLink = regexp.MustCompile(`<(https?://[^>\s]+)>`)
	reBold     = regexp.MustCompile(`\*\*([^*]+)\*\*|__([^_]+)__`)
	reStrike   = regexp.MustCompile(`~~([^~]+)~~`)
	reItalic   = regexp.MustCompile(`\*([^*]+)\*|_([^_]+)_`)
)

func inlineMD(s string, opts MarkdownOptions) string {
	var stash []string
	keep := func(html string) string {
		stash = append(stash, html)
		return "\x00" + strconv.Itoa(len(stash)-1) + "\x00"
	}
	s = reCodeSpan.ReplaceAllStringFunc(s, func(m string) string {
		inner := reCodeSpan.FindStringSubmatch(m)[1]
		return keep("<code>" + escapeHTML(inner) + "</code>")
	})
	if !opts.AllowRawHTML {
		s = escapeHTML(s)
	}
	s = reImg.ReplaceAllStringFunc(s, func(m string) string {
		g := reImg.FindStringSubmatch(m)
		title := ""
		if g[3] != "" {
			title = fmt.Sprintf(` title="%s"`, g[3])
		}
		return keep(fmt.Sprintf(`<img src="%s" alt="%s"%s>`, g[2], g[1], title))
	})
	s = reLink.ReplaceAllStringFunc(s, func(m string) string {
		g := reLink.FindStringSubmatch(m)
		title := ""
		if g[3] != "" {
			title = fmt.Sprintf(` title="%s"`, g[3])
		}
		return keep(fmt.Sprintf(`<a href="%s"%s>%s</a>`, g[2], title, inlineEmphasis(g[1])))
	})
	s = reAutoLink.ReplaceAllStringFunc(s, func(m string) string {
		u := reAutoLink.FindStringSubmatch(m)[1]
		return keep(fmt.Sprintf(`<a href="%s">%s</a>`, u, u))
	})
	s = inlineEmphasis(s)
	for i, html := range stash {
		s = strings.ReplaceAll(s, "\x00"+strconv.Itoa(i)+"\x00", html)
	}
	return s
}

func inlineEmphasis(s string) string {
	s = reBold.ReplaceAllStringFunc(s, func(m string) string {
		g := reBold.FindStringSubmatch(m)
		inner := g[1]
		if inner == "" {
			inner = g[2]
		}
		return "<strong>" + inner + "</strong>"
	})
	s = reStrike.ReplaceAllString(s, "<del>$1</del>")
	s = reItalic.ReplaceAllStringFunc(s, func(m string) string {
		g := reItalic.FindStringSubmatch(m)
		inner := g[1]
		if inner == "" {
			inner = g[2]
		}
		return "<em>" + inner + "</em>"
	})
	return s
}
