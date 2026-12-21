package textoweb

// Capacidad 92: extracción limpia de HTML (subconjunto beautifulsoup/lxml):
// texto sin boilerplate, enlaces resueltos, tablas como filas de celdas.

import (
	"net/url"
	"strings"
)

var boilerplate = map[string]bool{
	"script": true, "style": true, "noscript": true, "nav": true,
	"header": true, "footer": true, "aside": true, "form": true,
	"button": true, "select": true, "textarea": true, "iframe": true,
	"svg": true, "canvas": true, "video": true, "audio": true,
}

var blockTags = map[string]bool{
	"p": true, "div": true, "section": true, "article": true, "li": true,
	"h1": true, "h2": true, "h3": true, "h4": true, "h5": true, "h6": true,
	"blockquote": true, "pre": true, "td": true, "th": true, "figcaption": true,
	"dt": true, "dd": true, "summary": true,
}

func isBoilerplate(n *Node) bool {
	if boilerplate[n.Tag] {
		return true
	}
	hint := strings.ToLower(n.Attr("class") + " " + n.Attr("id") + " " + n.Attr("role"))
	for _, w := range []string{"cookie", "banner", "popup", "newsletter", "sidebar", "menu", "breadcrumb", "social-share", "advert", "promo"} {
		if strings.Contains(hint, w) {
			return true
		}
	}
	if n.Attr("aria-hidden") == "true" || strings.Contains(strings.ToLower(n.Attr("style")), "display:none") || strings.Contains(strings.ToLower(n.Attr("style")), "display: none") {
		return true
	}
	return false
}

// Link es un enlace extraído.
type Link struct {
	Href string
	Text string
}

// CleanResult es la extracción limpia de una página.
type CleanResult struct {
	Title  string
	Text   string // bloques separados por línea en blanco
	Blocks []string
	Links  []Link
}

// ExtractClean limpia una página HTML; base resuelve enlaces relativos (puede ser "").
func ExtractClean(src, base string) CleanResult {
	doc := ParseHTML(src)
	var res CleanResult
	if t := doc.QuerySelector("title"); t != nil {
		res.Title = t.CleanText()
	}
	var baseURL *url.URL
	if base != "" {
		baseURL, _ = url.Parse(base)
	}
	// enlaces: recorrido propio (los bloques hoja no descienden)
	var walkLinks func(*Node)
	walkLinks = func(n *Node) {
		if n.Tag != "#document" && n.Tag != "#text" && isBoilerplate(n) {
			return
		}
		if n.Tag == "a" {
			href := strings.TrimSpace(n.Attr("href"))
			if href != "" && !strings.HasPrefix(href, "#") && !strings.HasPrefix(strings.ToLower(href), "javascript:") {
				if baseURL != nil {
					if ref, err := url.Parse(href); err == nil {
						href = baseURL.ResolveReference(ref).String()
					}
				}
				res.Links = append(res.Links, Link{Href: href, Text: n.CleanText()})
			}
		}
		for _, c := range n.Children {
			walkLinks(c)
		}
	}
	walkLinks(doc)
	seenBlock := map[string]bool{}
	var walk func(*Node)
	walk = func(n *Node) {
		if n.Tag != "#document" && n.Tag != "#text" && isBoilerplate(n) {
			return
		}
		if blockTags[n.Tag] {
			// solo bloques hoja (sin bloques hijos) para no duplicar
			hasBlockChild := false
			for _, c := range n.Children {
				if blockTags[c.Tag] {
					hasBlockChild = true
				}
			}
			if !hasBlockChild {
				txt := CollapseWhitespace(blockText(n))
				if len([]rune(txt)) >= 2 && !seenBlock[txt] {
					seenBlock[txt] = true
					res.Blocks = append(res.Blocks, txt)
				}
				return
			}
		}
		for _, c := range n.Children {
			walk(c)
		}
	}
	walk(doc)
	res.Text = strings.Join(res.Blocks, "\n\n")
	return res
}

// blockText: texto saltando boilerplate interno.
func blockText(n *Node) string {
	var b strings.Builder
	var walk func(*Node)
	walk = func(x *Node) {
		if x != n && x.Tag != "#text" && isBoilerplate(x) {
			return
		}
		if x.Tag == "#text" {
			b.WriteString(x.Text)
			b.WriteString(" ")
			return
		}
		if x.Tag == "br" {
			b.WriteString("\n")
			return
		}
		for _, c := range x.Children {
			walk(c)
		}
	}
	walk(n)
	return b.String()
}

// ExtractTables devuelve cada tabla como filas de celdas limpias.
func ExtractTables(src string) [][][]string {
	doc := ParseHTML(src)
	var tables [][][]string
	for _, t := range doc.FindAll("table") {
		var rows [][]string
		for _, tr := range t.FindAll("tr") {
			var row []string
			for _, c := range tr.Children {
				if c.Tag == "td" || c.Tag == "th" {
					row = append(row, c.CleanText())
				}
			}
			if len(row) > 0 {
				rows = append(rows, row)
			}
		}
		if len(rows) > 0 {
			tables = append(tables, rows)
		}
	}
	return tables
}

// MetaTags devuelve metadatos name/property -> content (description, og:*, author...).
func MetaTags(src string) map[string]string {
	doc := ParseHTML(src)
	out := map[string]string{}
	for _, m := range doc.FindAll("meta") {
		key := m.Attr("name")
		if key == "" {
			key = m.Attr("property")
		}
		if key != "" && m.Attr("content") != "" {
			out[strings.ToLower(key)] = m.Attr("content")
		}
	}
	return out
}
