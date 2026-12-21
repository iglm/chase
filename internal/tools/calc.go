package tools

import (
	"errors"
	"fmt"
	"math"
	"regexp"
	"strings"
)

// Safe calculator: a hand-written recursive-descent parser over a
// whitelist grammar. There is no eval, no reflection and no way to
// reach anything outside arithmetic:
//
//	expr    := term (('+' | '-') term)*
//	term    := factor (('*' | '/' | '%') factor)*
//	factor  := unary ('^' factor)?          // right-associative
//	unary   := ('-' | '+') unary | postfix
//	postfix := primary ('!' | '²' | '³')*
//	primary := number | 'pi' | 'e' | func '(' expr ')' | '(' expr ')'
//	func    := sqrt|raiz|abs|ln|log10|log|sen|sin|cos|tan|redondear|round
//
// Trig functions take degrees (what a person typing "sen(30)" in a
// chat means). 'x' and '×' multiply, '÷' divides, decimal comma and
// point both work. Length, nesting depth and exponent magnitude are
// capped; division by zero and non-finite results are errors, never
// silent Inf/NaN answers.

const (
	maxExprRunes = 500
	maxDepth     = 64
	maxExponent  = 1000
)

var errCalc = errors.New("expresión no válida")

type parser struct {
	s     []rune
	pos   int
	depth int
}

// Natural-language lead-ins that turn the rest of the message into
// an expression ("cuánto es 2+2"). Two kinds:
//   - explicit ("calcula…", "calculate…"): the user asked for a
//     calculation, so a broken expression earns an error message.
//   - generic ("cuánto es…", "what is…"): ordinary question words.
//     They only claim the message when what follows actually looks
//     like a mathematical expression; "¿cuánto es el precio del
//     café?" and "what is the capital of Colombia?" are
//     conversation for the model, not calculator errors.
//
// The lead-in may arrive glued or with a typo, the way people
// actually type in a chat: "cuantomes 1516/265" (Lucas,
// 2026-12-15: the division fell through to the model, which
// answered truncated), "cuantoes 2+2", "cuanto es2+2",
// "calcula2+2". Canonical lead-ins keep the historical behaviour;
// a glued/typo lead-in only claims the message when what follows
// is math with an operator or function, so "cuanto 2026" or
// "cuanta gente hay" stay conversation.
var (
	explicitCalcRe = regexp.MustCompile(`^(?:calcular|calcula|calculate|calc|sumame|suma|restame|resta|multiplicame|multiplica|divideme|divide)`)
	genericCalcRe  = regexp.MustCompile(`^(?:(?:cuantos|cuantas|cuanto|cuanta|cuant|cuato|cuata|cuatos|cuatas)(?:\s*(?:es|ez|son|da|dan|mes))?|how\s*much\s*is|what\s*is)`)
)

// matchCalcLeadIn matches re at the start of folded and requires a
// real boundary after it — space, digit or opening symbol — so
// "calculadora" and "cuanto esel precio" never match, while
// "calcula2+2" and "cuanto es2+2" do. (Go's RE2 has no lookahead.)
// It returns the byte offset where the expression starts.
func matchCalcLeadIn(re *regexp.Regexp, folded string) (int, bool) {
	loc := re.FindStringIndex(folded)
	if loc == nil || loc[1] >= len(folded) {
		return 0, false
	}
	switch folded[loc[1]] {
	case ' ', '\t', '0', '1', '2', '3', '4', '5', '6', '7', '8', '9', '(', '+', '-':
		return loc[1], true
	}
	return 0, false
}

var canonicalCalcPrefixes = map[string]bool{
	"cuanto es": true, "cuanto da": true,
	"how much is": true, "what is": true,
}

// hasMathOperator reports whether folded text carries an operator,
// a word operator or a whitelisted function — the extra proof a
// glued/typo lead-in needs before claiming the message.
func hasMathOperator(folded string) bool {
	return strings.ContainsAny(folded, "+*/%^!²³×÷") ||
		regexp.MustCompile(`\d\s*-\s*\d`).MatchString(folded) ||
		mathOperatorWordRe.MatchString(folded) ||
		mathWordRe.MatchString(folded)
}

// mathWordRe matches the whitelisted function/constant names as
// whole words; mathOperatorWordRe the word operators evalExpr
// understands. looksLikeMath strips both and requires the rest to
// be pure math symbols.
var (
	mathWordRe         = regexp.MustCompile(`\b(?:sqrt|raiz|abs|ln|log10|log|sen|sin|cos|tan|redondear|round|pi|e)\b`)
	mathOperatorWordRe = regexp.MustCompile(`\b(?:por|mas|menos|entre|dividido|multiplicado|elevado)\b`)
)

// bareMathRe decides whether a whole message is just an expression:
// only digits, operators, parentheses, decimal marks, spaces and the
// whitelisted function/constant names. Anything else (ordinary
// words) means conversation, not math, and Try must not claim it.
var bareMathRe = regexp.MustCompile(`^[0-9\s+\-*/%^().,!²³×÷x√]+$`)

var mathWords = []string{
	"sqrt", "raiz", "abs", "ln", "log10", "log", "sen", "sin",
	"cos", "tan", "redondear", "round", "pi",
}

// tryCalc handles "cuánto es …", "calcula …", "raíz de N" and bare
// expressions like "2+2" or "(15+5)*3".
func tryCalc(orig, folded string) (string, bool) {
	// "raíz (cuadrada) de 144" / "square root of 144"
	for _, kw := range []string{"raiz cuadrada de ", "raiz de ", "square root of "} {
		if rest, ok := payloadAfter(folded, folded, kw); ok {
			if v, ok := parseNumber(strings.TrimSpace(rest)); ok {
				if v < 0 {
					return "No se puede sacar raíz cuadrada de un número negativo.", true
				}
				return fmt.Sprintf("√%s = %s", formatNumber(v), formatNumber(math.Sqrt(v))), true
			}
			return "", false
		}
	}

	expr := ""
	explicit := false
	prefixed := false
	// folded is rune-aligned with orig, so a byte offset into
	// folded converts to a rune count for slicing orig.
	restAfter := func(end int) string {
		return strings.TrimSpace(string([]rune(orig)[len([]rune(folded[:end])):]))
	}
	if end, ok := matchCalcLeadIn(explicitCalcRe, folded); ok {
		// «suma de voluntades», «resta de importancia»: sin ningún
		// dígito ni función es conversación ordinaria, no cálculo.
		lead := folded[:end]
		if (strings.HasPrefix(lead, "suma") || strings.HasPrefix(lead, "resta")) &&
			!strings.ContainsAny(folded[end:], "0123456789") && !mathWordRe.MatchString(folded[end:]) {
			return "", false
		}
		expr = restAfter(end)
		explicit, prefixed = true, true
	}
	if !prefixed {
		if end, ok := matchCalcLeadIn(genericCalcRe, folded); ok {
			// A date is not an expression: "cuánto es
			// 2026-12-15" must not evaluate as 2026-12-15
			// arithmetic, and "cuánto es 15/12/2026" is not
			// a division. Dates belong to tryDates/the model.
			if isoDateRe.MatchString(folded) || slashDateRe.MatchString(folded) {
				return "", false
			}
			rest := strings.TrimSpace(folded[end:])
			for _, u := range []string{" socios", " personas", " kilos", " pesos", " arboles", " plantas", " cargas", " arrobas", " hectareas", " litros", " unidades"} {
				rest = strings.TrimSuffix(rest, u)
			}
			if !looksLikeMath(rest) {
				return "", false
			}
			// Glued/typo lead-ins ("cuantomes …") need an
			// operator or function as extra proof; a lone
			// number after them is conversation. Canonical
			// means the exact historical lead-in plus a space.
			canonical := canonicalCalcPrefixes[folded[:end]] && folded[end] == ' '
			if !canonical && !hasMathOperator(rest) {
				return "", false
			}
			expr = restAfter(end)
			prefixed = true
		}
	}
	if explicit && (isoDateRe.MatchString(folded) || slashDateRe.MatchString(folded)) {
		// Even an explicit "calcula 2026-12-15" is a date, not a
		// subtraction chain; never evaluate it as arithmetic.
		return "", false
	}
	if !prefixed {
		if isoDateRe.MatchString(folded) || slashDateRe.MatchString(folded) {
			return "", false
		}
		// Bare expression: strip whitelisted math words, then the
		// remainder must be pure math symbols and contain at least
		// one operator or function, so a lone number or a year in
		// conversation is never claimed.
		// Bare natural forms: "7 a la 3" and "√144" are whole
		// expressions people type; claim them before the symbol
		// whitelist rejects their words.
		if regexp.MustCompile(`^\d+(?:[.,]\d+)?\s+a la\s+\d+$`).MatchString(folded) ||
			regexp.MustCompile(`^√\d+(?:[.,]\d+)?$`).MatchString(folded) {
			expr = orig
			v, err := evalExpr(expr)
			if err != nil {
				return "", false
			}
			if !isFinite(v) {
				return nonFiniteMsg, true
			}
			return fmt.Sprintf("%s = %s", strings.TrimSpace(expr), formatNumber(v)), true
		}
		rest := folded
		hasFunc := false
		for _, w := range mathWords {
			if strings.Contains(rest, w) {
				hasFunc = true
				rest = strings.ReplaceAll(rest, w, "")
			}
		}
		if !bareMathRe.MatchString(rest) {
			return "", false
		}
		if !hasFunc && !strings.ContainsAny(folded, "+*/%^!²³×÷") &&
			!regexp.MustCompile(`\d\s*-\s*\d`).MatchString(folded) {
			return "", false
		}
		expr = orig
	}
	// orig keeps a final "." for payload tools; for an expression
	// it is sentence punctuation ("cuánto es 2+2.", "(2+2).").
	expr = strings.TrimRight(strings.TrimSpace(expr), ". ")
	// Trailing unit nouns people add: "1.500.000 dividido entre 3 socios".
	for _, u := range []string{" socios", " personas", " kilos", " pesos", " arboles", " plantas", " cargas", " arrobas", " hectareas", " litros", " unidades"} {
		expr = strings.TrimSuffix(fold(expr), u)
	}

	v, err := evalExpr(expr)
	if err != nil {
		// A bare expression that fails to parse might be something
		// else entirely (a date range, a phone number); only report
		// the error when a prefix asked to calculate. A generic
		// prefix reaching here did look like math, so its error
		// (division by zero, unbalanced parens) is worth reporting.
		if !prefixed {
			return "", false
		}
		return "No pude calcular eso: " + err.Error() + ".", true
	}
	if !isFinite(v) {
		return nonFiniteMsg, true
	}
	return fmt.Sprintf("%s = %s", strings.TrimSpace(expr), formatNumber(v)), true
}

// looksLikeMath reports whether folded text (the part after a
// generic "cuánto es"/"what is" prefix) is a mathematical
// expression rather than ordinary words. It needs an operand (a
// digit, pi, e or a whitelisted function) and, once function names
// and word operators are stripped, only math symbols may remain:
// "2+2", "5 por 3", "sqrt(16)" and "pi*2" pass; "el precio del
// café", "the capital of Colombia", "5 dólares" and "dos más dos"
// (word numbers are not supported) fall through to the model.
func looksLikeMath(folded string) bool {
	if folded == "" {
		return false
	}
	hasOperand := strings.ContainsAny(folded, "0123456789") ||
		mathWordRe.MatchString(folded)
	if !hasOperand {
		return false
	}
	rest := folded
	for _, phrase := range []string{"dividido entre", "multiplicado por", "elevado a", "a la"} {
		rest = strings.ReplaceAll(rest, phrase, " ")
	}
	rest = mathWordRe.ReplaceAllString(rest, " ")
	rest = mathOperatorWordRe.ReplaceAllString(rest, " ")
	return bareMathRe.MatchString(rest)
}

// evalExpr parses and evaluates one expression, rejecting anything
// outside the whitelist grammar.
func evalExpr(expr string) (float64, error) {
	expr = strings.TrimSpace(expr)
	if expr == "" || len([]rune(expr)) > maxExprRunes {
		return 0, errCalc
	}
	e := fold(expr)
	// Longest phrases first: "dividido entre" must not become
	// "dividido /" and "multiplicado por" must not become
	// "multiplicado *". Natural Spanish is the interface.
	for _, pair := range [][2]string{
		{" dividido entre ", "/"}, {" multiplicado por ", "*"},
		{" elevado a ", "^"}, {" dividido ", "/"},
		{" por ", "*"}, {" mas ", "+"}, {" menos ", "-"}, {" entre ", "/"},
	} {
		e = strings.ReplaceAll(e, pair[0], pair[1])
	}
	e = regexp.MustCompile(`(\d)\s+a la\s+(\d)`).ReplaceAllString(e, "$1^$2")
	e = regexp.MustCompile(`√(\d+(?:[.,]\d+)?)`).ReplaceAllString(e, "sqrt($1)")
	e = strings.ReplaceAll(e, "√", "sqrt")
	p := &parser{s: []rune(e)}
	v, err := p.parseExpr()
	if err != nil {
		return 0, err
	}
	p.skipSpaces()
	if p.pos != len(p.s) {
		return 0, errCalc
	}
	if math.IsNaN(v) || math.IsInf(v, 0) {
		return 0, errors.New("el resultado no es un número finito")
	}
	return v, nil
}

func (p *parser) skipSpaces() {
	for p.pos < len(p.s) && p.s[p.pos] == ' ' {
		p.pos++
	}
}

func (p *parser) peek() (rune, bool) {
	p.skipSpaces()
	if p.pos >= len(p.s) {
		return 0, false
	}
	return p.s[p.pos], true
}

func (p *parser) parseExpr() (float64, error) {
	p.depth++
	if p.depth > maxDepth {
		return 0, errCalc
	}
	defer func() { p.depth-- }()
	left, err := p.parseTerm()
	if err != nil {
		return 0, err
	}
	for {
		c, ok := p.peek()
		if !ok || (c != '+' && c != '-') {
			return left, nil
		}
		p.pos++
		right, err := p.parseTerm()
		if err != nil {
			return 0, err
		}
		if c == '+' {
			left += right
		} else {
			left -= right
		}
	}
}

func (p *parser) parseTerm() (float64, error) {
	left, err := p.parseFactor()
	if err != nil {
		return 0, err
	}
	for {
		c, ok := p.peek()
		if !ok {
			return left, nil
		}
		op := c
		switch c {
		case '*', 'x', '×':
			op = '*'
		case '/', '÷':
			op = '/'
		case '%':
			op = '%'
		default:
			return left, nil
		}
		p.pos++
		right, err := p.parseFactor()
		if err != nil {
			return 0, err
		}
		switch op {
		case '*':
			left *= right
		case '/':
			if right == 0 {
				return 0, errors.New("división entre cero")
			}
			left /= right
		case '%':
			if right == 0 {
				return 0, errors.New("módulo entre cero")
			}
			left = math.Mod(left, right)
		}
	}
}

func (p *parser) parseFactor() (float64, error) {
	base, err := p.parseUnary()
	if err != nil {
		return 0, err
	}
	if c, ok := p.peek(); ok && c == '^' {
		p.pos++
		exp, err := p.parseFactor() // right-associative
		if err != nil {
			return 0, err
		}
		if math.Abs(exp) > maxExponent {
			return 0, errors.New("exponente demasiado grande")
		}
		return math.Pow(base, exp), nil
	}
	return base, nil
}

func (p *parser) parseUnary() (float64, error) {
	if c, ok := p.peek(); ok && (c == '-' || c == '+') {
		p.pos++
		v, err := p.parseUnary()
		if err != nil {
			return 0, err
		}
		if c == '-' {
			return -v, nil
		}
		return v, nil
	}
	return p.parsePostfix()
}

func (p *parser) parsePostfix() (float64, error) {
	v, err := p.parsePrimary()
	if err != nil {
		return 0, err
	}
	for {
		c, ok := p.peek()
		if !ok {
			return v, nil
		}
		switch c {
		case '!':
			p.pos++
			if v < 0 || v != math.Trunc(v) || v > 170 {
				return 0, errors.New("factorial solo para enteros entre 0 y 170")
			}
			f := 1.0
			for i := 2.0; i <= v; i++ {
				f *= i
			}
			v = f
		case '²':
			p.pos++
			v = v * v
		case '³':
			p.pos++
			v = v * v * v
		default:
			return v, nil
		}
	}
}

func (p *parser) parsePrimary() (float64, error) {
	c, ok := p.peek()
	if !ok {
		return 0, errCalc
	}
	switch {
	case c == '(':
		p.pos++
		v, err := p.parseExpr()
		if err != nil {
			return 0, err
		}
		if c, ok := p.peek(); !ok || c != ')' {
			return 0, errCalc
		}
		p.pos++
		return v, nil
	case c >= '0' && c <= '9' || c == '.':
		// Consume digits and separators together so thousands
		// groups ("1.000.000,25") tokenize as one number;
		// parseNumber rejects malformed groupings.
		start := p.pos
		for p.pos < len(p.s) {
			d := p.s[p.pos]
			if d >= '0' && d <= '9' || d == '.' || d == ',' {
				p.pos++
			} else {
				break
			}
		}
		v, ok := parseNumber(string(p.s[start:p.pos]))
		if !ok {
			return 0, errCalc
		}
		return v, nil
	case c >= 'a' && c <= 'z':
		start := p.pos
		for p.pos < len(p.s) && p.s[p.pos] >= 'a' && p.s[p.pos] <= 'z' {
			p.pos++
		}
		// log10 carries its digits in the name.
		if string(p.s[start:p.pos]) == "log" && p.pos+1 < len(p.s) &&
			p.s[p.pos] == '1' && p.s[p.pos+1] == '0' {
			p.pos += 2
		}
		name := string(p.s[start:p.pos])
		switch name {
		case "pi":
			return math.Pi, nil
		case "e":
			return math.E, nil
		}
		fn, known := calcFuncs[name]
		if !known {
			return 0, errCalc
		}
		if c, ok := p.peek(); !ok || c != '(' {
			return 0, errCalc
		}
		p.pos++
		arg, err := p.parseExpr()
		if err != nil {
			return 0, err
		}
		if c, ok := p.peek(); !ok || c != ')' {
			return 0, errCalc
		}
		p.pos++
		return fn(arg)
	}
	return 0, errCalc
}

func sqrtFn(v float64) (float64, error) {
	if v < 0 {
		return 0, errors.New("raíz cuadrada de un número negativo")
	}
	return math.Sqrt(v), nil
}

func log10Fn(v float64) (float64, error) {
	if v <= 0 {
		return 0, errors.New("logaritmo de un número no positivo")
	}
	return math.Log10(v), nil
}

var calcFuncs = map[string]func(float64) (float64, error){
	"sqrt": sqrtFn,
	"raiz": sqrtFn,
	"abs":  func(v float64) (float64, error) { return math.Abs(v), nil },
	"ln": func(v float64) (float64, error) {
		if v <= 0 {
			return 0, errors.New("logaritmo de un número no positivo")
		}
		return math.Log(v), nil
	},
	"log":   log10Fn,
	"log10": log10Fn,
	"sen":   func(v float64) (float64, error) { return math.Sin(v * math.Pi / 180), nil },
	"sin":   func(v float64) (float64, error) { return math.Sin(v * math.Pi / 180), nil },
	"cos":   func(v float64) (float64, error) { return math.Cos(v * math.Pi / 180), nil },
	"tan":   func(v float64) (float64, error) { return math.Tan(v * math.Pi / 180), nil },
	"redondear": func(v float64) (float64, error) {
		return math.Round(v), nil
	},
	"round": func(v float64) (float64, error) { return math.Round(v), nil },
}
