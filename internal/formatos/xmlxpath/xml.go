// Package xmlxpath parsea XML a un árbol propio y evalúa un subconjunto
// acotado de XPath (capacidad 109): rutas /a/b, //b, ., .., *, @atributo,
// text(), predicados [@a='v'], [n], [text()='v'], [hijo], [hijo='v'] y
// uniones con |. Suficiente para sitemaps, RSS y metadatos.
package xmlxpath

import (
	"encoding/xml"
	"fmt"
	"io"
	"strconv"
	"strings"
)

// Node es un elemento XML.
type Node struct {
	Name     string // nombre local
	Space    string // namespace (URL o prefijo según el decoder)
	Attrs    map[string]string
	Children []*Node
	Text     string // texto directo concatenado
	Parent   *Node
}

// Parse construye el árbol desde un lector.
func Parse(r io.Reader) (*Node, error) {
	dec := xml.NewDecoder(r)
	var stack []*Node
	var root *Node
	for {
		tok, err := dec.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, err
		}
		switch t := tok.(type) {
		case xml.StartElement:
			n := &Node{Name: t.Name.Local, Space: t.Name.Space, Attrs: map[string]string{}}
			for _, a := range t.Attr {
				n.Attrs[a.Name.Local] = a.Value
			}
			if len(stack) > 0 {
				n.Parent = stack[len(stack)-1]
				n.Parent.Children = append(n.Parent.Children, n)
			} else if root == nil {
				root = n
			}
			stack = append(stack, n)
		case xml.EndElement:
			if len(stack) > 0 {
				stack = stack[:len(stack)-1]
			}
		case xml.CharData:
			if len(stack) > 0 {
				stack[len(stack)-1].Text += string(t)
			}
		}
	}
	if root == nil {
		return nil, fmt.Errorf("documento XML sin elemento raíz")
	}
	return root, nil
}

// ParseString es Parse sobre una cadena.
func ParseString(s string) (*Node, error) { return Parse(strings.NewReader(s)) }

// InnerText devuelve todo el texto del subárbol.
func (n *Node) InnerText() string {
	var b strings.Builder
	var walk func(*Node)
	walk = func(x *Node) {
		b.WriteString(x.Text)
		for _, c := range x.Children {
			walk(c)
		}
	}
	walk(n)
	return b.String()
}

// FindAll devuelve descendientes (incluido n) con ese nombre local.
func (n *Node) FindAll(name string) []*Node {
	var out []*Node
	var walk func(*Node)
	walk = func(x *Node) {
		if x.Name == name || name == "*" {
			out = append(out, x)
		}
		for _, c := range x.Children {
			walk(c)
		}
	}
	walk(n)
	return out
}

type step struct {
	axisDescendant bool
	name           string // nombre, *, @attr, text(), ., ..
	predicates     []string
}

// Eval evalúa la expresión XPath acotada desde n y devuelve nodos.
// Para pasos @attr o text() use EvalStrings.
func (n *Node) Eval(expr string) ([]*Node, error) {
	results, err := n.eval(expr)
	if err != nil {
		return nil, err
	}
	var out []*Node
	for _, r := range results {
		if r.node != nil {
			out = append(out, r.node)
		}
	}
	return out, nil
}

// EvalStrings devuelve valores de texto: para @attr/text() el valor, para
// elementos su texto interno recortado.
func (n *Node) EvalStrings(expr string) ([]string, error) {
	results, err := n.eval(expr)
	if err != nil {
		return nil, err
	}
	out := make([]string, 0, len(results))
	for _, r := range results {
		if r.node != nil {
			out = append(out, strings.TrimSpace(r.node.InnerText()))
		} else {
			out = append(out, r.value)
		}
	}
	return out, nil
}

type result struct {
	node  *Node
	value string
}

func (n *Node) eval(expr string) ([]result, error) {
	expr = strings.TrimSpace(expr)
	if expr == "" {
		return nil, fmt.Errorf("expresión XPath vacía")
	}
	var all []result
	for _, part := range splitUnion(expr) {
		res, err := n.evalPath(strings.TrimSpace(part))
		if err != nil {
			return nil, err
		}
		all = append(all, res...)
	}
	return all, nil
}

func splitUnion(expr string) []string {
	var parts []string
	depth, inQ := 0, byte(0)
	start := 0
	for i := 0; i < len(expr); i++ {
		c := expr[i]
		if inQ != 0 {
			if c == inQ {
				inQ = 0
			}
			continue
		}
		switch c {
		case '\'', '"':
			inQ = c
		case '[':
			depth++
		case ']':
			depth--
		case '|':
			if depth == 0 {
				parts = append(parts, expr[start:i])
				start = i + 1
			}
		}
	}
	return append(parts, expr[start:])
}

func parseSteps(expr string) ([]step, bool, error) {
	absolute := strings.HasPrefix(expr, "/") && !strings.HasPrefix(expr, "//")
	var steps []step
	i := 0
	descendant := false
	for i < len(expr) {
		if strings.HasPrefix(expr[i:], "//") {
			descendant = true
			i += 2
			continue
		}
		if expr[i] == '/' {
			i++
			continue
		}
		// Nombre del paso hasta / o [
		start := i
		for i < len(expr) && expr[i] != '/' && expr[i] != '[' {
			i++
		}
		name := strings.TrimSpace(expr[start:i])
		if name == "" {
			return nil, false, fmt.Errorf("paso vacío en %q", expr)
		}
		st := step{axisDescendant: descendant, name: name}
		descendant = false
		for i < len(expr) && expr[i] == '[' {
			end := i + 1
			inQ := byte(0)
			for end < len(expr) {
				c := expr[end]
				if inQ != 0 {
					if c == inQ {
						inQ = 0
					}
				} else if c == '\'' || c == '"' {
					inQ = c
				} else if c == ']' {
					break
				}
				end++
			}
			if end >= len(expr) {
				return nil, false, fmt.Errorf("predicado sin cerrar en %q", expr)
			}
			st.predicates = append(st.predicates, strings.TrimSpace(expr[i+1:end]))
			i = end + 1
		}
		steps = append(steps, st)
	}
	return steps, absolute, nil
}

func (n *Node) evalPath(expr string) ([]result, error) {
	steps, absolute, err := parseSteps(expr)
	if err != nil {
		return nil, err
	}
	current := []result{{node: n}}
	if absolute {
		// Sube a la raíz y trata el primer paso contra ella misma.
		root := n
		for root.Parent != nil {
			root = root.Parent
		}
		current = []result{{node: root}}
		if len(steps) > 0 && steps[0].name == root.Name && !steps[0].axisDescendant {
			steps = steps[1:]
			// predicados del paso raíz ya consumidos: se aplican abajo si quedan
		}
	}
	for _, st := range steps {
		var next []result
		for _, r := range current {
			if r.node == nil {
				continue
			}
			next = append(next, applyStep(r.node, st)...)
		}
		current = dedupe(next)
	}
	return current, nil
}

func dedupe(in []result) []result {
	seen := map[*Node]bool{}
	var out []result
	for _, r := range in {
		if r.node != nil {
			if seen[r.node] {
				continue
			}
			seen[r.node] = true
		}
		out = append(out, r)
	}
	return out
}

func applyStep(n *Node, st step) []result {
	var candidates []*Node
	switch {
	case st.name == ".":
		candidates = []*Node{n}
	case st.name == "..":
		if n.Parent != nil {
			candidates = []*Node{n.Parent}
		}
	case strings.HasPrefix(st.name, "@"):
		attr := st.name[1:]
		var nodes []*Node
		if st.axisDescendant {
			nodes = n.FindAll("*")
		} else {
			nodes = []*Node{n}
		}
		var out []result
		for _, x := range nodes {
			if v, ok := x.Attrs[attr]; ok {
				out = append(out, result{value: v})
			}
		}
		return out
	case st.name == "text()":
		var nodes []*Node
		if st.axisDescendant {
			nodes = n.FindAll("*")
		} else {
			nodes = []*Node{n}
		}
		var out []result
		for _, x := range nodes {
			out = append(out, result{value: strings.TrimSpace(x.Text)})
		}
		return out
	default:
		name := st.name
		if idx := strings.Index(name, ":"); idx >= 0 {
			name = name[idx+1:] // prefijo de namespace: se compara el local
		}
		if st.axisDescendant {
			for _, d := range n.FindAll(name) {
				if d != n {
					candidates = append(candidates, d)
				}
			}
		} else {
			for _, c := range n.Children {
				if name == "*" || c.Name == name {
					candidates = append(candidates, c)
				}
			}
		}
	}
	// Predicados.
	for _, pred := range st.predicates {
		candidates = applyPredicate(candidates, pred)
	}
	out := make([]result, len(candidates))
	for i, c := range candidates {
		out[i] = result{node: c}
	}
	return out
}

func unquote(s string) string {
	s = strings.TrimSpace(s)
	if len(s) >= 2 && (s[0] == '\'' || s[0] == '"') && s[len(s)-1] == s[0] {
		return s[1 : len(s)-1]
	}
	return s
}

func applyPredicate(candidates []*Node, pred string) []*Node {
	// [n] posicional (1-based, por padre como en XPath real para hijos;
	// aquí sobre la lista ya agrupada por contexto en applyStep).
	if n, err := strconv.Atoi(pred); err == nil {
		if n >= 1 && n <= len(candidates) {
			return []*Node{candidates[n-1]}
		}
		return nil
	}
	if pred == "last()" {
		if len(candidates) > 0 {
			return []*Node{candidates[len(candidates)-1]}
		}
		return nil
	}
	var out []*Node
	keep := func(c *Node, ok bool) {
		if ok {
			out = append(out, c)
		}
	}
	switch {
	case strings.HasPrefix(pred, "@"):
		rest := pred[1:]
		if eq := strings.Index(rest, "="); eq >= 0 {
			attr, want := strings.TrimSpace(rest[:eq]), unquote(rest[eq+1:])
			for _, c := range candidates {
				keep(c, c.Attrs[attr] == want)
			}
		} else if strings.Contains(rest, "!=") {
			parts := strings.SplitN(rest, "!=", 2)
			for _, c := range candidates {
				keep(c, c.Attrs[strings.TrimSpace(parts[0])] != unquote(parts[1]))
			}
		} else {
			for _, c := range candidates {
				_, ok := c.Attrs[strings.TrimSpace(rest)]
				keep(c, ok)
			}
		}
	case strings.HasPrefix(pred, "text()"):
		rest := strings.TrimSpace(strings.TrimPrefix(pred, "text()"))
		if strings.HasPrefix(rest, "=") {
			want := unquote(rest[1:])
			for _, c := range candidates {
				keep(c, strings.TrimSpace(c.Text) == want)
			}
		}
	case strings.HasPrefix(pred, "contains("):
		inner := strings.TrimSuffix(strings.TrimPrefix(pred, "contains("), ")")
		parts := strings.SplitN(inner, ",", 2)
		if len(parts) == 2 {
			target := strings.TrimSpace(parts[0])
			want := unquote(parts[1])
			for _, c := range candidates {
				var hay string
				if strings.HasPrefix(target, "@") {
					hay = c.Attrs[target[1:]]
				} else {
					hay = c.InnerText()
				}
				keep(c, strings.Contains(hay, want))
			}
		}
	default:
		// [hijo] o [hijo='v']
		if eq := strings.Index(pred, "="); eq >= 0 {
			child, want := strings.TrimSpace(pred[:eq]), unquote(pred[eq+1:])
			for _, c := range candidates {
				ok := false
				for _, ch := range c.Children {
					if ch.Name == child && strings.TrimSpace(ch.InnerText()) == want {
						ok = true
					}
				}
				keep(c, ok)
			}
		} else {
			for _, c := range candidates {
				ok := false
				for _, ch := range c.Children {
					if ch.Name == pred {
						ok = true
					}
				}
				keep(c, ok)
			}
		}
	}
	return out
}
