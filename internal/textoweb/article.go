package textoweb

// Capacidad 14: artículo web limpio (readability/trafilatura, subconjunto propio).
// Puntuación tipo Readability: cada párrafo suma a su padre y mitad al abuelo,
// penalizado por densidad de enlaces; gana el contenedor con mayor puntaje.

import (
	"math"
	"strings"
)

// Article es el artículo extraído.
type Article struct {
	Title     string
	Author    string
	Date      string
	Excerpt   string
	Text      string
	HTML      string // párrafos/encabezados del nodo ganador, escapados
	WordCount int
}

func linkDensity(n *Node) float64 {
	total := len([]rune(CollapseWhitespace(n.TextContent())))
	if total == 0 {
		return 0
	}
	link := 0
	for _, a := range n.FindAll("a") {
		link += len([]rune(a.CleanText()))
	}
	return float64(link) / float64(total)
}

// ExtractArticle extrae el contenido principal de una página.
func ExtractArticle(src string) Article {
	doc := ParseHTML(src)
	meta := MetaTags(src)
	var art Article
	art.Title = firstNonEmpty(meta["og:title"], titleOf(doc), h1Of(doc))
	art.Author = firstNonEmpty(meta["author"], meta["article:author"])
	art.Date = firstNonEmpty(meta["article:published_time"], meta["date"], meta["publishdate"])
	art.Excerpt = firstNonEmpty(meta["description"], meta["og:description"])

	scores := map[*Node]float64{}
	var candidates []*Node
	add := func(n *Node, s float64) {
		if n == nil || n.Tag == "#document" {
			return
		}
		if _, ok := scores[n]; !ok {
			candidates = append(candidates, n)
			// bonificación por etiqueta/clase semántica
			switch n.Tag {
			case "article", "main":
				s += 5
			case "section":
				s += 2
			}
			hint := strings.ToLower(n.Attr("class") + " " + n.Attr("id"))
			for _, w := range []string{"article", "content", "post", "entry", "texto", "cuerpo"} {
				if strings.Contains(hint, w) {
					s += 3
				}
			}
			for _, w := range []string{"comment", "sidebar", "footer", "nav", "related", "promo"} {
				if strings.Contains(hint, w) {
					s -= 5
				}
			}
		}
		scores[n] += s
	}
	for _, p := range doc.FindAll("p") {
		if insideBoilerplate(p) {
			continue
		}
		txt := p.CleanText()
		n := len([]rune(txt))
		if n < 40 {
			continue
		}
		score := 1 + float64(strings.Count(txt, ",")) + math.Min(float64(n)/100, 3)
		add(p.Parent, score)
		if p.Parent != nil {
			add(p.Parent.Parent, score/2)
		}
	}
	var best *Node
	bestScore := math.Inf(-1)
	for _, c := range candidates {
		s := scores[c] * (1 - linkDensity(c))
		if s > bestScore {
			bestScore, best = s, c
		}
	}
	if best == nil {
		clean := ExtractClean(src, "")
		art.Text = clean.Text
		art.WordCount = len(strings.Fields(art.Text))
		if art.Excerpt == "" && len(clean.Blocks) > 0 {
			art.Excerpt = truncateRunes(clean.Blocks[0], 200)
		}
		return art
	}
	var blocks, htmlBlocks []string
	var walk func(*Node)
	walk = func(n *Node) {
		if n != best && n.Tag != "#text" && isBoilerplate(n) {
			return
		}
		switch n.Tag {
		case "p", "h2", "h3", "h4", "blockquote", "li", "pre":
			txt := CollapseWhitespace(blockText(n))
			if len([]rune(txt)) >= 20 || strings.HasPrefix(n.Tag, "h") {
				if txt != "" && txt != art.Title {
					blocks = append(blocks, txt)
					htmlBlocks = append(htmlBlocks, "<"+n.Tag+">"+escapeHTML(txt)+"</"+n.Tag+">")
				}
			}
			return
		}
		for _, c := range n.Children {
			walk(c)
		}
	}
	walk(best)
	art.Text = strings.Join(blocks, "\n\n")
	art.HTML = strings.Join(htmlBlocks, "\n")
	art.WordCount = len(strings.Fields(art.Text))
	if art.Excerpt == "" && len(blocks) > 0 {
		art.Excerpt = truncateRunes(blocks[0], 200)
	}
	return art
}

func insideBoilerplate(n *Node) bool {
	for p := n; p != nil; p = p.Parent {
		if p.Tag != "#document" && p.Tag != "#text" && isBoilerplate(p) {
			return true
		}
	}
	return false
}

func titleOf(doc *Node) string {
	if t := doc.QuerySelector("title"); t != nil {
		// quitar sufijo " | Sitio" / " - Sitio" si queda título razonable
		s := t.CleanText()
		for _, sep := range []string{" | ", " – ", " — "} {
			if i := strings.LastIndex(s, sep); i > 10 {
				s = s[:i]
			}
		}
		return s
	}
	return ""
}

func h1Of(doc *Node) string {
	if h := doc.QuerySelector("h1"); h != nil {
		return h.CleanText()
	}
	return ""
}

func firstNonEmpty(vals ...string) string {
	for _, v := range vals {
		if strings.TrimSpace(v) != "" {
			return strings.TrimSpace(v)
		}
	}
	return ""
}

func truncateRunes(s string, n int) string {
	r := []rune(s)
	if len(r) <= n {
		return s
	}
	return strings.TrimSpace(string(r[:n])) + "…"
}

func escapeHTML(s string) string {
	return strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;", `"`, "&quot;").Replace(s)
}
