// Package plantillas renderiza un subconjunto de Jinja2 (capacidad 117):
// {{ expr }} con filtros, {% if/elif/else %}, {% for %} con loop.index,
// {% set %}, comentarios {# #} y control de espacios {{- -}}. Sin acceso a
// atributos peligrosos: solo mapas, listas y escalares del contexto.
package plantillas

import (
	"fmt"
	"html"
	"math"
	"sort"
	"strconv"
	"strings"
	"unicode"
)

// Render renderiza sin autoescape (como Jinja2 por defecto en texto).
func Render(tmpl string, ctx map[string]any) (string, error) {
	return render(tmpl, ctx, false)
}

// RenderEscaped renderiza con autoescape HTML salvo filtro |safe.
func RenderEscaped(tmpl string, ctx map[string]any) (string, error) {
	return render(tmpl, ctx, true)
}

type node interface{}

type textNode struct{ s string }
type exprNode struct{ expr string }
type ifNode struct {
	branches []branch
	elseBody []node
}
type branch struct {
	cond string
	body []node
}
type forNode struct {
	varName string
	iter    string
	body    []node
	elseB   []node
}
type setNode struct{ name, expr string }

type token struct {
	kind string // text, expr, stmt
	body string
}

func tokenize(tmpl string) ([]token, error) {
	var toks []token
	trimNextLeft := false
	i := 0
	for i < len(tmpl) {
		// Busca la próxima apertura.
		next := -1
		var open, close, kind string
		for _, cand := range []struct{ o, c, k string }{{"{{", "}}", "expr"}, {"{%", "%}", "stmt"}, {"{#", "#}", "comment"}} {
			if idx := strings.Index(tmpl[i:], cand.o); idx >= 0 && (next < 0 || i+idx < next) {
				next, open, close, kind = i+idx, cand.o, cand.c, cand.k
			}
		}
		if next < 0 {
			text := tmpl[i:]
			if trimNextLeft {
				text = strings.TrimLeft(text, " \t\r\n")
			}
			if text != "" {
				toks = append(toks, token{"text", text})
			}
			break
		}
		text := tmpl[i:next]
		j := next + len(open)
		trimLeft := false
		if j < len(tmpl) && tmpl[j] == '-' {
			trimLeft = true
			j++
		}
		end := strings.Index(tmpl[j:], close)
		if end < 0 {
			return nil, fmt.Errorf("etiqueta %s sin cerrar", open)
		}
		body := tmpl[j : j+end]
		trimRight := false
		if strings.HasSuffix(body, "-") {
			trimRight = true
			body = body[:len(body)-1]
		}
		if trimNextLeft {
			text = strings.TrimLeft(text, " \t\r\n")
			trimNextLeft = false
		}
		if trimLeft {
			text = strings.TrimRight(text, " \t\r\n")
		}
		if text != "" {
			toks = append(toks, token{"text", text})
		}
		if kind != "comment" {
			toks = append(toks, token{kind, strings.TrimSpace(body)})
		}
		trimNextLeft = trimRight
		i = j + end + len(close)
	}
	return toks, nil
}

type tplParser struct {
	toks []token
	pos  int
}

func (p *tplParser) parseUntil(stops ...string) ([]node, string, error) {
	var nodes []node
	for p.pos < len(p.toks) {
		t := p.toks[p.pos]
		if t.kind == "stmt" {
			kw := strings.Fields(t.body)
			word := ""
			if len(kw) > 0 {
				word = kw[0]
			}
			for _, s := range stops {
				if word == s {
					return nodes, t.body, nil
				}
			}
			switch word {
			case "if":
				n, err := p.parseIf()
				if err != nil {
					return nil, "", err
				}
				nodes = append(nodes, n)
				continue
			case "for":
				n, err := p.parseFor()
				if err != nil {
					return nil, "", err
				}
				nodes = append(nodes, n)
				continue
			case "set":
				rest := strings.TrimSpace(strings.TrimPrefix(t.body, "set"))
				eq := strings.Index(rest, "=")
				if eq < 0 {
					return nil, "", fmt.Errorf("set sin =: %q", t.body)
				}
				nodes = append(nodes, setNode{name: strings.TrimSpace(rest[:eq]), expr: strings.TrimSpace(rest[eq+1:])})
				p.pos++
				continue
			default:
				return nil, "", fmt.Errorf("sentencia no soportada: %q", t.body)
			}
		}
		if t.kind == "expr" {
			nodes = append(nodes, exprNode{t.body})
		} else {
			nodes = append(nodes, textNode{t.body})
		}
		p.pos++
	}
	return nodes, "", nil
}

func (p *tplParser) parseIf() (node, error) {
	cond := strings.TrimSpace(strings.TrimPrefix(p.toks[p.pos].body, "if"))
	p.pos++
	n := ifNode{}
	body, stop, err := p.parseUntil("elif", "else", "endif")
	if err != nil {
		return nil, err
	}
	n.branches = append(n.branches, branch{cond, body})
	for strings.HasPrefix(stop, "elif") {
		cond = strings.TrimSpace(strings.TrimPrefix(stop, "elif"))
		p.pos++
		body, stop, err = p.parseUntil("elif", "else", "endif")
		if err != nil {
			return nil, err
		}
		n.branches = append(n.branches, branch{cond, body})
	}
	if stop == "else" {
		p.pos++
		n.elseBody, stop, err = p.parseUntil("endif")
		if err != nil {
			return nil, err
		}
	}
	if stop != "endif" {
		return nil, fmt.Errorf("if sin endif")
	}
	p.pos++
	return n, nil
}

func (p *tplParser) parseFor() (node, error) {
	rest := strings.TrimSpace(strings.TrimPrefix(p.toks[p.pos].body, "for"))
	parts := strings.SplitN(rest, " in ", 2)
	if len(parts) != 2 {
		return nil, fmt.Errorf("for mal formado: %q", rest)
	}
	n := forNode{varName: strings.TrimSpace(parts[0]), iter: strings.TrimSpace(parts[1])}
	p.pos++
	body, stop, err := p.parseUntil("else", "endfor")
	if err != nil {
		return nil, err
	}
	n.body = body
	if stop == "else" {
		p.pos++
		n.elseB, stop, err = p.parseUntil("endfor")
		if err != nil {
			return nil, err
		}
	}
	if stop != "endfor" {
		return nil, fmt.Errorf("for sin endfor")
	}
	p.pos++
	return n, nil
}

type renderer struct {
	scopes []map[string]any
	escape bool
}

func render(tmpl string, ctx map[string]any, escape bool) (string, error) {
	toks, err := tokenize(tmpl)
	if err != nil {
		return "", err
	}
	p := &tplParser{toks: toks}
	nodes, stop, err := p.parseUntil()
	if err != nil {
		return "", err
	}
	if stop != "" {
		return "", fmt.Errorf("etiqueta de cierre inesperada %q", stop)
	}
	base := map[string]any{}
	for k, v := range ctx {
		base[k] = v
	}
	r := &renderer{scopes: []map[string]any{base}, escape: escape}
	var b strings.Builder
	if err := r.renderNodes(&b, nodes); err != nil {
		return "", err
	}
	return b.String(), nil
}

func (r *renderer) lookup(name string) (any, bool) {
	for i := len(r.scopes) - 1; i >= 0; i-- {
		if v, ok := r.scopes[i][name]; ok {
			return v, true
		}
	}
	return nil, false
}

func (r *renderer) renderNodes(b *strings.Builder, nodes []node) error {
	for _, n := range nodes {
		switch t := n.(type) {
		case textNode:
			b.WriteString(t.s)
		case exprNode:
			v, err := r.eval(t.expr)
			if err != nil {
				return err
			}
			s := stringify(v)
			if r.escape && !isSafe(v) {
				s = html.EscapeString(s)
			}
			b.WriteString(s)
		case setNode:
			v, err := r.eval(t.expr)
			if err != nil {
				return err
			}
			r.scopes[len(r.scopes)-1][t.name] = v
		case ifNode:
			done := false
			for _, br := range t.branches {
				v, err := r.eval(br.cond)
				if err != nil {
					return err
				}
				if truthy(v) {
					if err := r.renderNodes(b, br.body); err != nil {
						return err
					}
					done = true
					break
				}
			}
			if !done && t.elseBody != nil {
				if err := r.renderNodes(b, t.elseBody); err != nil {
					return err
				}
			}
		case forNode:
			v, err := r.eval(t.iter)
			if err != nil {
				return err
			}
			items, err := toList(v)
			if err != nil {
				return err
			}
			if len(items) == 0 && t.elseB != nil {
				if err := r.renderNodes(b, t.elseB); err != nil {
					return err
				}
				continue
			}
			for i, item := range items {
				scope := map[string]any{
					t.varName: item,
					"loop": map[string]any{
						"index": int64(i + 1), "index0": int64(i),
						"first": i == 0, "last": i == len(items)-1,
						"length": int64(len(items)),
					},
				}
				r.scopes = append(r.scopes, scope)
				err := r.renderNodes(b, t.body)
				r.scopes = r.scopes[:len(r.scopes)-1]
				if err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type safeString string

func isSafe(v any) bool { _, ok := v.(safeString); return ok }

func stringify(v any) string {
	switch t := v.(type) {
	case nil:
		return ""
	case safeString:
		return string(t)
	case string:
		return t
	case bool:
		if t {
			return "True"
		}
		return "False"
	case int64:
		return strconv.FormatInt(t, 10)
	case int:
		return strconv.Itoa(t)
	case float64:
		if t == math.Trunc(t) && !math.IsInf(t, 0) {
			return strconv.FormatFloat(t, 'f', 1, 64)
		}
		return strconv.FormatFloat(t, 'g', -1, 64)
	default:
		return fmt.Sprint(t)
	}
}

func truthy(v any) bool {
	switch t := v.(type) {
	case nil:
		return false
	case bool:
		return t
	case string:
		return t != ""
	case safeString:
		return t != ""
	case int64:
		return t != 0
	case int:
		return t != 0
	case float64:
		return t != 0
	case []any:
		return len(t) > 0
	case map[string]any:
		return len(t) > 0
	}
	return true
}

func toList(v any) ([]any, error) {
	switch t := v.(type) {
	case []any:
		return t, nil
	case []string:
		out := make([]any, len(t))
		for i, s := range t {
			out[i] = s
		}
		return out, nil
	case string:
		out := []any{}
		for _, r := range t {
			out = append(out, string(r))
		}
		return out, nil
	case map[string]any:
		keys := make([]string, 0, len(t))
		for k := range t {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		out := make([]any, len(keys))
		for i, k := range keys {
			out[i] = k
		}
		return out, nil
	case nil:
		return nil, nil
	}
	return nil, fmt.Errorf("no se puede iterar %T", v)
}

func toNumber(v any) (float64, bool) {
	switch t := v.(type) {
	case int64:
		return float64(t), true
	case int:
		return float64(t), true
	case float64:
		return t, true
	case string:
		f, err := strconv.ParseFloat(t, 64)
		return f, err == nil
	}
	return 0, false
}

// --- Evaluador de expresiones ---

type exprParser struct {
	s string
	i int
	r *renderer
}

func (r *renderer) eval(expr string) (any, error) {
	p := &exprParser{s: expr, r: r}
	v, err := p.parseOr()
	if err != nil {
		return nil, fmt.Errorf("expresión %q: %w", expr, err)
	}
	p.skip()
	if p.i < len(p.s) {
		return nil, fmt.Errorf("expresión %q: sobra %q", expr, p.s[p.i:])
	}
	return v, nil
}

func (p *exprParser) skip() {
	for p.i < len(p.s) && (p.s[p.i] == ' ' || p.s[p.i] == '\t') {
		p.i++
	}
}

func (p *exprParser) matchWord(w string) bool {
	p.skip()
	if strings.HasPrefix(p.s[p.i:], w) {
		end := p.i + len(w)
		if end >= len(p.s) || !(unicode.IsLetter(rune(p.s[end])) || p.s[end] == '_') {
			p.i = end
			return true
		}
	}
	return false
}

func (p *exprParser) parseOr() (any, error) {
	left, err := p.parseAnd()
	if err != nil {
		return nil, err
	}
	for p.matchWord("or") {
		right, err := p.parseAnd()
		if err != nil {
			return nil, err
		}
		if truthy(left) {
			continue
		}
		left = right
	}
	return left, nil
}

func (p *exprParser) parseAnd() (any, error) {
	left, err := p.parseNot()
	if err != nil {
		return nil, err
	}
	for p.matchWord("and") {
		right, err := p.parseNot()
		if err != nil {
			return nil, err
		}
		if !truthy(left) {
			continue
		}
		left = right
	}
	return left, nil
}

func (p *exprParser) parseNot() (any, error) {
	if p.matchWord("not") {
		// "x not in y" se maneja en comparación; aquí es not unario.
		v, err := p.parseNot()
		if err != nil {
			return nil, err
		}
		return !truthy(v), nil
	}
	return p.parseComparison()
}

func (p *exprParser) parseComparison() (any, error) {
	left, err := p.parseAdd()
	if err != nil {
		return nil, err
	}
	for {
		p.skip()
		var op string
		for _, cand := range []string{"==", "!=", "<=", ">=", "<", ">"} {
			if strings.HasPrefix(p.s[p.i:], cand) {
				op = cand
				p.i += len(cand)
				break
			}
		}
		if op == "" {
			if p.matchWord("in") {
				op = "in"
			} else {
				save := p.i
				if p.matchWord("not") && p.matchWord("in") {
					op = "not in"
				} else {
					p.i = save
					break
				}
			}
		}
		right, err := p.parseAdd()
		if err != nil {
			return nil, err
		}
		left = compare(op, left, right)
	}
	return left, nil
}

func compare(op string, a, b any) bool {
	if op == "in" || op == "not in" {
		found := false
		switch t := b.(type) {
		case []any:
			for _, e := range t {
				if valuesEqual(a, e) {
					found = true
				}
			}
		case string:
			found = strings.Contains(t, stringify(a))
		case map[string]any:
			_, found = t[stringify(a)]
		}
		if op == "not in" {
			return !found
		}
		return found
	}
	if op == "==" {
		return valuesEqual(a, b)
	}
	if op == "!=" {
		return !valuesEqual(a, b)
	}
	af, aok := toNumber(a)
	bf, bok := toNumber(b)
	if aok && bok {
		switch op {
		case "<":
			return af < bf
		case "<=":
			return af <= bf
		case ">":
			return af > bf
		case ">=":
			return af >= bf
		}
	}
	as, bs := stringify(a), stringify(b)
	switch op {
	case "<":
		return as < bs
	case "<=":
		return as <= bs
	case ">":
		return as > bs
	case ">=":
		return as >= bs
	}
	return false
}

func valuesEqual(a, b any) bool {
	if af, ok := toNumber(a); ok {
		if bf, ok2 := toNumber(b); ok2 {
			return af == bf
		}
	}
	return stringify(a) == stringify(b) && fmt.Sprintf("%T", a) == fmt.Sprintf("%T", b) || stringify(a) == stringify(b)
}

func (p *exprParser) parseAdd() (any, error) {
	left, err := p.parseMul()
	if err != nil {
		return nil, err
	}
	for {
		p.skip()
		if p.i >= len(p.s) || (p.s[p.i] != '+' && p.s[p.i] != '-') {
			return left, nil
		}
		op := p.s[p.i]
		p.i++
		right, err := p.parseMul()
		if err != nil {
			return nil, err
		}
		left, err = arith(op, left, right)
		if err != nil {
			return nil, err
		}
	}
}

func (p *exprParser) parseMul() (any, error) {
	left, err := p.parseUnary()
	if err != nil {
		return nil, err
	}
	for {
		p.skip()
		var op string
		for _, cand := range []string{"//", "*", "/", "%"} {
			if strings.HasPrefix(p.s[p.i:], cand) {
				op = cand
				p.i += len(cand)
				break
			}
		}
		if op == "" {
			return left, nil
		}
		right, err := p.parseUnary()
		if err != nil {
			return nil, err
		}
		left, err = arithStr(op, left, right)
		if err != nil {
			return nil, err
		}
	}
}

func arith(op byte, a, b any) (any, error) {
	if op == '+' {
		if as, ok := a.(string); ok {
			if bs, ok := b.(string); ok {
				return as + bs, nil
			}
		}
		if al, ok := a.([]any); ok {
			if bl, ok := b.([]any); ok {
				return append(append([]any{}, al...), bl...), nil
			}
		}
	}
	af, aok := toNumber(a)
	bf, bok := toNumber(b)
	if !aok || !bok {
		return nil, fmt.Errorf("operación %c entre %T y %T", op, a, b)
	}
	if op == '+' {
		return numResult(a, b, af+bf), nil
	}
	return numResult(a, b, af-bf), nil
}

func arithStr(op string, a, b any) (any, error) {
	af, aok := toNumber(a)
	bf, bok := toNumber(b)
	if !aok || !bok {
		return nil, fmt.Errorf("operación %s entre %T y %T", op, a, b)
	}
	switch op {
	case "*":
		return numResult(a, b, af*bf), nil
	case "/":
		if bf == 0 {
			return nil, fmt.Errorf("división por cero")
		}
		return af / bf, nil
	case "//":
		if bf == 0 {
			return nil, fmt.Errorf("división por cero")
		}
		return numResult(a, b, math.Floor(af/bf)), nil
	case "%":
		if bf == 0 {
			return nil, fmt.Errorf("módulo por cero")
		}
		return numResult(a, b, math.Mod(af, bf)), nil
	}
	return nil, fmt.Errorf("operador %s desconocido", op)
}

func numResult(a, b any, f float64) any {
	_, aFloat := a.(float64)
	_, bFloat := b.(float64)
	if !aFloat && !bFloat && f == math.Trunc(f) {
		return int64(f)
	}
	return f
}

func (p *exprParser) parseUnary() (any, error) {
	p.skip()
	if p.i < len(p.s) && p.s[p.i] == '-' {
		p.i++
		v, err := p.parseUnary()
		if err != nil {
			return nil, err
		}
		f, ok := toNumber(v)
		if !ok {
			return nil, fmt.Errorf("menos unario sobre %T", v)
		}
		return numResult(v, v, -f), nil
	}
	return p.parsePostfix()
}

func (p *exprParser) parsePostfix() (any, error) {
	v, err := p.parsePrimary()
	if err != nil {
		return nil, err
	}
	for {
		p.skip()
		if p.i >= len(p.s) {
			return v, nil
		}
		switch p.s[p.i] {
		case '.':
			p.i++
			name := p.readIdent()
			if name == "" {
				// índice numérico tras punto no; error
				return nil, fmt.Errorf("se esperaba atributo tras .")
			}
			v = getAttr(v, name)
		case '[':
			p.i++
			idx, err := p.parseOr()
			if err != nil {
				return nil, err
			}
			p.skip()
			if p.i >= len(p.s) || p.s[p.i] != ']' {
				return nil, fmt.Errorf("se esperaba ]")
			}
			p.i++
			v = getIndex(v, idx)
		case '|':
			p.i++
			name := p.readIdent()
			var args []any
			p.skip()
			if p.i < len(p.s) && p.s[p.i] == '(' {
				p.i++
				for {
					p.skip()
					if p.i < len(p.s) && p.s[p.i] == ')' {
						p.i++
						break
					}
					arg, err := p.parseOr()
					if err != nil {
						return nil, err
					}
					args = append(args, arg)
					p.skip()
					if p.i < len(p.s) && p.s[p.i] == ',' {
						p.i++
					}
				}
			}
			v, err = applyFilter(name, v, args)
			if err != nil {
				return nil, err
			}
		default:
			return v, nil
		}
	}
}

func getAttr(v any, name string) any {
	if m, ok := v.(map[string]any); ok {
		return m[name]
	}
	return nil
}

func getIndex(v, idx any) any {
	switch t := v.(type) {
	case []any:
		f, ok := toNumber(idx)
		if !ok {
			return nil
		}
		i := int(f)
		if i < 0 {
			i += len(t)
		}
		if i >= 0 && i < len(t) {
			return t[i]
		}
	case map[string]any:
		return t[stringify(idx)]
	case string:
		runes := []rune(t)
		f, ok := toNumber(idx)
		if !ok {
			return nil
		}
		i := int(f)
		if i < 0 {
			i += len(runes)
		}
		if i >= 0 && i < len(runes) {
			return string(runes[i])
		}
	}
	return nil
}

func (p *exprParser) readIdent() string {
	p.skip()
	start := p.i
	for p.i < len(p.s) {
		c := rune(p.s[p.i])
		if unicode.IsLetter(c) || unicode.IsDigit(c) || c == '_' {
			p.i++
		} else {
			break
		}
	}
	return p.s[start:p.i]
}

func (p *exprParser) parsePrimary() (any, error) {
	p.skip()
	if p.i >= len(p.s) {
		return nil, fmt.Errorf("expresión incompleta")
	}
	c := p.s[p.i]
	switch {
	case c == '(':
		p.i++
		v, err := p.parseOr()
		if err != nil {
			return nil, err
		}
		p.skip()
		if p.i >= len(p.s) || p.s[p.i] != ')' {
			return nil, fmt.Errorf("se esperaba )")
		}
		p.i++
		return v, nil
	case c == '[':
		p.i++
		var out []any
		for {
			p.skip()
			if p.i < len(p.s) && p.s[p.i] == ']' {
				p.i++
				return out, nil
			}
			v, err := p.parseOr()
			if err != nil {
				return nil, err
			}
			out = append(out, v)
			p.skip()
			if p.i < len(p.s) && p.s[p.i] == ',' {
				p.i++
			}
		}
	case c == '\'' || c == '"':
		quote := c
		p.i++
		var b strings.Builder
		for p.i < len(p.s) && p.s[p.i] != quote {
			if p.s[p.i] == '\\' && p.i+1 < len(p.s) {
				p.i++
				switch p.s[p.i] {
				case 'n':
					b.WriteByte('\n')
				case 't':
					b.WriteByte('\t')
				default:
					b.WriteByte(p.s[p.i])
				}
				p.i++
				continue
			}
			b.WriteByte(p.s[p.i])
			p.i++
		}
		if p.i >= len(p.s) {
			return nil, fmt.Errorf("cadena sin cerrar")
		}
		p.i++
		return b.String(), nil
	case c >= '0' && c <= '9':
		start := p.i
		for p.i < len(p.s) && (p.s[p.i] >= '0' && p.s[p.i] <= '9' || p.s[p.i] == '.') {
			// no consumir el punto de un atributo tras entero
			if p.s[p.i] == '.' && p.i+1 < len(p.s) && !(p.s[p.i+1] >= '0' && p.s[p.i+1] <= '9') {
				break
			}
			p.i++
		}
		tok := p.s[start:p.i]
		if strings.Contains(tok, ".") {
			return strconv.ParseFloat(tok, 64)
		}
		return strconv.ParseInt(tok, 10, 64)
	default:
		name := p.readIdent()
		switch name {
		case "true", "True":
			return true, nil
		case "false", "False":
			return false, nil
		case "none", "None":
			return nil, nil
		case "":
			return nil, fmt.Errorf("token inesperado %q", string(c))
		}
		v, _ := p.r.lookup(name) // indefinido = nil (Undefined de Jinja, simplificado)
		return v, nil
	}
}

func applyFilter(name string, v any, args []any) (any, error) {
	arg := func(i int, def any) any {
		if i < len(args) {
			return args[i]
		}
		return def
	}
	switch name {
	case "upper":
		return strings.ToUpper(stringify(v)), nil
	case "lower":
		return strings.ToLower(stringify(v)), nil
	case "title":
		return titleCase(stringify(v)), nil
	case "capitalize":
		s := strings.ToLower(stringify(v))
		if s == "" {
			return s, nil
		}
		r := []rune(s)
		r[0] = unicode.ToUpper(r[0])
		return string(r), nil
	case "trim":
		return strings.TrimSpace(stringify(v)), nil
	case "length", "count":
		switch t := v.(type) {
		case string:
			return int64(len([]rune(t))), nil
		case []any:
			return int64(len(t)), nil
		case map[string]any:
			return int64(len(t)), nil
		case nil:
			return int64(0), nil
		}
		return int64(0), nil
	case "default", "d":
		if v == nil || (len(args) > 1 && truthy(args[1]) && !truthy(v)) {
			return arg(0, ""), nil
		}
		return v, nil
	case "join":
		sep := stringify(arg(0, ""))
		items, err := toList(v)
		if err != nil {
			return nil, err
		}
		parts := make([]string, len(items))
		for i, e := range items {
			parts[i] = stringify(e)
		}
		return strings.Join(parts, sep), nil
	case "replace":
		return strings.ReplaceAll(stringify(v), stringify(arg(0, "")), stringify(arg(1, ""))), nil
	case "round":
		f, _ := toNumber(v)
		prec, _ := toNumber(arg(0, int64(0)))
		mul := math.Pow(10, prec)
		return math.Round(f*mul) / mul, nil
	case "int":
		f, ok := toNumber(v)
		if !ok {
			return arg(0, int64(0)), nil
		}
		return int64(f), nil
	case "float":
		f, ok := toNumber(v)
		if !ok {
			return arg(0, 0.0), nil
		}
		return f, nil
	case "string":
		return stringify(v), nil
	case "list":
		return toList(v)
	case "first":
		items, err := toList(v)
		if err != nil || len(items) == 0 {
			return nil, err
		}
		return items[0], nil
	case "last":
		items, err := toList(v)
		if err != nil || len(items) == 0 {
			return nil, err
		}
		return items[len(items)-1], nil
	case "sort":
		items, err := toList(v)
		if err != nil {
			return nil, err
		}
		sort.SliceStable(items, func(i, j int) bool {
			fi, iok := toNumber(items[i])
			fj, jok := toNumber(items[j])
			if iok && jok {
				return fi < fj
			}
			return stringify(items[i]) < stringify(items[j])
		})
		return items, nil
	case "reverse":
		if s, ok := v.(string); ok {
			r := []rune(s)
			for i, j := 0, len(r)-1; i < j; i, j = i+1, j-1 {
				r[i], r[j] = r[j], r[i]
			}
			return string(r), nil
		}
		items, err := toList(v)
		if err != nil {
			return nil, err
		}
		for i, j := 0, len(items)-1; i < j; i, j = i+1, j-1 {
			items[i], items[j] = items[j], items[i]
		}
		return items, nil
	case "escape", "e":
		return safeString(html.EscapeString(stringify(v))), nil
	case "safe":
		return safeString(stringify(v)), nil
	case "abs":
		f, _ := toNumber(v)
		return numResult(v, v, math.Abs(f)), nil
	case "urlencode":
		return strings.ReplaceAll(strings.ReplaceAll(stringify(v), " ", "%20"), "/", "%2F"), nil
	default:
		return nil, fmt.Errorf("filtro no soportado: %s", name)
	}
}

func titleCase(s string) string {
	words := strings.Fields(strings.ToLower(s))
	for i, w := range words {
		r := []rune(w)
		if len(r) > 0 {
			r[0] = unicode.ToUpper(r[0])
		}
		words[i] = string(r)
	}
	return strings.Join(words, " ")
}
