package textoweb

// Capacidad 13: parseo HTML + selectores CSS (subconjunto BeautifulSoup/goquery).
// Parser propio tolerante: void elements, script/style crudos, cierres omitidos
// comunes (p, li, tr, td...), entidades. No es el algoritmo completo HTML5 de
// adopción/agencia; basta para auditar web y fuentes reales razonables.

import (
	"html"
	"strings"
)

// Node es un nodo del DOM ligero.
type Node struct {
	Tag      string // minúsculas; "#text" para texto, "#document" raíz
	Text     string
	Attrs    map[string]string
	Children []*Node
	Parent   *Node
}

var voidTags = map[string]bool{
	"area": true, "base": true, "br": true, "col": true, "embed": true,
	"hr": true, "img": true, "input": true, "link": true, "meta": true,
	"param": true, "source": true, "track": true, "wbr": true,
}

// cierres implícitos: abrir X cierra un Y abierto del mismo grupo
var impliedClose = map[string][]string{
	"p": {"p"}, "li": {"li"}, "dt": {"dt", "dd"}, "dd": {"dt", "dd"},
	"tr": {"tr", "td", "th"}, "td": {"td", "th"}, "th": {"td", "th"},
	"option": {"option"}, "thead": {"tbody", "tfoot"}, "tbody": {"thead", "tbody", "tfoot"},
}

// ParseHTML construye el árbol.
func ParseHTML(src string) *Node {
	root := &Node{Tag: "#document", Attrs: map[string]string{}}
	stack := []*Node{root}
	top := func() *Node { return stack[len(stack)-1] }
	addText := func(t string) {
		if t == "" {
			return
		}
		n := &Node{Tag: "#text", Text: html.UnescapeString(t), Parent: top()}
		top().Children = append(top().Children, n)
	}
	i := 0
	for i < len(src) {
		lt := strings.IndexByte(src[i:], '<')
		if lt < 0 {
			addText(src[i:])
			break
		}
		lt += i
		addText(src[i:lt])
		rest := src[lt:]
		switch {
		case strings.HasPrefix(rest, "<!--"):
			end := strings.Index(rest, "-->")
			if end < 0 {
				i = len(src)
			} else {
				i = lt + end + 3
			}
		case strings.HasPrefix(rest, "<!") || strings.HasPrefix(rest, "<?"):
			end := strings.IndexByte(rest, '>')
			if end < 0 {
				i = len(src)
			} else {
				i = lt + end + 1
			}
		case strings.HasPrefix(rest, "</"):
			end := strings.IndexByte(rest, '>')
			if end < 0 {
				i = len(src)
				continue
			}
			name := strings.ToLower(strings.TrimSpace(rest[2:end]))
			if sp := strings.IndexAny(name, " \t"); sp >= 0 {
				name = name[:sp]
			}
			for j := len(stack) - 1; j >= 1; j-- {
				if stack[j].Tag == name {
					stack = stack[:j]
					break
				}
			}
			i = lt + end + 1
		default:
			end := tagEnd(rest)
			if end < 0 {
				addText(rest)
				i = len(src)
				continue
			}
			inner := rest[1:end]
			selfClose := strings.HasSuffix(strings.TrimSpace(inner), "/")
			name, attrs := parseTag(inner)
			if name == "" {
				addText(rest[:end+1])
				i = lt + end + 1
				continue
			}
			for _, closes := range impliedClose[name] {
				if top().Tag == closes {
					stack = stack[:len(stack)-1]
				}
			}
			n := &Node{Tag: name, Attrs: attrs, Parent: top()}
			top().Children = append(top().Children, n)
			i = lt + end + 1
			if name == "script" || name == "style" || name == "textarea" || name == "title" {
				close := "</" + name
				idx := strings.Index(strings.ToLower(src[i:]), close)
				if idx < 0 {
					n.Children = append(n.Children, &Node{Tag: "#text", Text: src[i:], Parent: n})
					i = len(src)
				} else {
					raw := src[i : i+idx]
					if name == "title" || name == "textarea" {
						raw = html.UnescapeString(raw)
					}
					n.Children = append(n.Children, &Node{Tag: "#text", Text: raw, Parent: n})
					gt := strings.IndexByte(src[i+idx:], '>')
					if gt < 0 {
						i = len(src)
					} else {
						i = i + idx + gt + 1
					}
				}
				continue
			}
			if !voidTags[name] && !selfClose {
				stack = append(stack, n)
			}
		}
	}
	return root
}

func tagEnd(s string) int {
	var quote byte
	for i := 1; i < len(s); i++ {
		c := s[i]
		if quote != 0 {
			if c == quote {
				quote = 0
			}
		} else if c == '"' || c == '\'' {
			quote = c
		} else if c == '>' {
			return i
		}
	}
	return -1
}

func parseTag(inner string) (string, map[string]string) {
	inner = strings.TrimSpace(strings.TrimSuffix(strings.TrimSpace(inner), "/"))
	attrs := map[string]string{}
	i := 0
	for i < len(inner) && !strings.ContainsRune(" \t\r\n/", rune(inner[i])) {
		i++
	}
	name := strings.ToLower(inner[:i])
	if name == "" || !(name[0] >= 'a' && name[0] <= 'z') {
		return "", attrs
	}
	rest := inner[i:]
	for {
		rest = strings.TrimSpace(rest)
		if rest == "" {
			break
		}
		j := 0
		for j < len(rest) && !strings.ContainsRune(" \t\r\n=/>", rune(rest[j])) {
			j++
		}
		attr := strings.ToLower(rest[:j])
		rest = strings.TrimSpace(rest[j:])
		val := ""
		if strings.HasPrefix(rest, "=") {
			rest = strings.TrimSpace(rest[1:])
			if len(rest) > 0 && (rest[0] == '"' || rest[0] == '\'') {
				q := rest[0]
				if k := strings.IndexByte(rest[1:], q); k >= 0 {
					val = rest[1 : 1+k]
					rest = rest[1+k+1:]
				} else {
					val = rest[1:]
					rest = ""
				}
			} else {
				k := strings.IndexAny(rest, " \t\r\n>")
				if k < 0 {
					val, rest = rest, ""
				} else {
					val, rest = rest[:k], rest[k:]
				}
			}
		}
		if attr != "" {
			attrs[attr] = html.UnescapeString(val)
		}
	}
	return name, attrs
}

// Attr devuelve un atributo ("" si falta).
func (n *Node) Attr(name string) string { return n.Attrs[strings.ToLower(name)] }

// HasClass indica si el nodo tiene la clase.
func (n *Node) HasClass(c string) bool {
	for _, f := range strings.Fields(n.Attr("class")) {
		if f == c {
			return true
		}
	}
	return false
}

// TextContent concatena el texto descendiente (sin script/style).
func (n *Node) TextContent() string {
	var b strings.Builder
	var walk func(*Node)
	walk = func(x *Node) {
		if x.Tag == "script" || x.Tag == "style" {
			return
		}
		if x.Tag == "#text" {
			b.WriteString(x.Text)
			return
		}
		for _, c := range x.Children {
			walk(c)
		}
	}
	walk(n)
	return b.String()
}

// CleanText es TextContent con espacios colapsados.
func (n *Node) CleanText() string { return CollapseWhitespace(n.TextContent()) }

// FindAll devuelve descendientes (incluido n si coincide) con esa etiqueta.
func (n *Node) FindAll(tag string) []*Node {
	var out []*Node
	var walk func(*Node)
	walk = func(x *Node) {
		if x.Tag == tag {
			out = append(out, x)
		}
		for _, c := range x.Children {
			walk(c)
		}
	}
	walk(n)
	return out
}

// --- Selectores CSS: tag, *, .clase, #id, [attr], [attr=val], [attr*=val],
// descendiente (espacio), hijo (>), grupos (coma). ---

type simpleSelector struct {
	tag, id string
	classes []string
	attrs   []struct{ name, op, val string }
}

func (s simpleSelector) matches(n *Node) bool {
	if n.Tag == "#text" || n.Tag == "#document" {
		return false
	}
	if s.tag != "" && s.tag != "*" && n.Tag != s.tag {
		return false
	}
	if s.id != "" && n.Attr("id") != s.id {
		return false
	}
	for _, c := range s.classes {
		if !n.HasClass(c) {
			return false
		}
	}
	for _, a := range s.attrs {
		v, ok := n.Attrs[a.name]
		if !ok {
			return false
		}
		switch a.op {
		case "=":
			if v != a.val {
				return false
			}
		case "*=":
			if !strings.Contains(v, a.val) {
				return false
			}
		case "^=":
			if !strings.HasPrefix(v, a.val) {
				return false
			}
		case "$=":
			if !strings.HasSuffix(v, a.val) {
				return false
			}
		case "~=":
			found := false
			for _, f := range strings.Fields(v) {
				if f == a.val {
					found = true
				}
			}
			if !found {
				return false
			}
		}
	}
	return true
}

func parseSimple(s string) simpleSelector {
	var sel simpleSelector
	i := 0
	for i < len(s) && (isIdent(s[i]) || s[i] == '*') {
		i++
	}
	sel.tag = strings.ToLower(s[:i])
	for i < len(s) {
		switch s[i] {
		case '.', '#':
			j := i + 1
			for j < len(s) && isIdent(s[j]) {
				j++
			}
			if s[i] == '.' {
				sel.classes = append(sel.classes, s[i+1:j])
			} else {
				sel.id = s[i+1 : j]
			}
			i = j
		case '[':
			j := strings.IndexByte(s[i:], ']')
			if j < 0 {
				return sel
			}
			inner := s[i+1 : i+j]
			var a struct{ name, op, val string }
			for _, op := range []string{"*=", "^=", "$=", "~=", "="} {
				if k := strings.Index(inner, op); k >= 0 {
					a.name = strings.ToLower(strings.TrimSpace(inner[:k]))
					a.op = op
					a.val = strings.Trim(strings.TrimSpace(inner[k+len(op):]), `"'`)
					break
				}
			}
			if a.name == "" {
				a.name = strings.ToLower(strings.TrimSpace(inner))
			}
			sel.attrs = append(sel.attrs, a)
			i += j + 1
		default:
			i++
		}
	}
	return sel
}

func isIdent(c byte) bool {
	return c == '-' || c == '_' || (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9')
}

type selectorStep struct {
	sel   simpleSelector
	child bool // true: hijo directo del anterior; false: descendiente
}

func parseSelectorGroup(g string) []selectorStep {
	var steps []selectorStep
	child := false
	i := 0
	for i < len(g) {
		for i < len(g) && (g[i] == ' ' || g[i] == '\t') {
			i++
		}
		if i >= len(g) {
			break
		}
		if g[i] == '>' {
			child = true
			i++
			continue
		}
		j := i
		depth := 0
		for j < len(g) {
			if g[j] == '[' {
				depth++
			} else if g[j] == ']' {
				depth--
			} else if depth == 0 && (g[j] == ' ' || g[j] == '\t' || g[j] == '>') {
				break
			}
			j++
		}
		steps = append(steps, selectorStep{parseSimple(g[i:j]), child})
		child = false
		i = j
	}
	return steps
}

func matchesChain(n *Node, steps []selectorStep) bool {
	if len(steps) == 0 || !steps[len(steps)-1].sel.matches(n) {
		return false
	}
	cur := n
	for k := len(steps) - 1; k > 0; k-- {
		want := steps[k-1].sel
		if steps[k].child {
			cur = cur.Parent
			if cur == nil || !want.matches(cur) {
				return false
			}
		} else {
			found := false
			for p := cur.Parent; p != nil; p = p.Parent {
				if want.matches(p) {
					cur = p
					found = true
					break
				}
			}
			if !found {
				return false
			}
		}
	}
	return true
}

// QuerySelectorAll busca por selector CSS (subconjunto declarado arriba).
func (n *Node) QuerySelectorAll(selector string) []*Node {
	var groups [][]selectorStep
	for _, g := range strings.Split(selector, ",") {
		if steps := parseSelectorGroup(strings.TrimSpace(g)); len(steps) > 0 {
			groups = append(groups, steps)
		}
	}
	var out []*Node
	var walk func(*Node)
	walk = func(x *Node) {
		for _, steps := range groups {
			if matchesChain(x, steps) {
				out = append(out, x)
				break
			}
		}
		for _, c := range x.Children {
			walk(c)
		}
	}
	walk(n)
	return out
}

// QuerySelector devuelve el primero o nil.
func (n *Node) QuerySelector(selector string) *Node {
	if r := n.QuerySelectorAll(selector); len(r) > 0 {
		return r[0]
	}
	return nil
}
