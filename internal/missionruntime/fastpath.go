package missionruntime

import (
	"fmt"
	"math"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode"
)

// FastPathKind identifica la gramática cerrada que resolvió el mensaje.
type FastPathKind string

const (
	FastPathNone       FastPathKind = ""
	FastPathArithmetic FastPathKind = "aritmetica_pura"
	FastPathDOI        FastPathKind = "doi_solo"
	FastPathISODate    FastPathKind = "fecha_iso"
	FastPathConversion FastPathKind = "conversion_unidades"
	FastPathCommand    FastPathKind = "comando_explicito"
)

// FastPathConditions son las cinco condiciones que deben cumplirse a la vez.
// Si una sola falla, el mensaje va al modelo: no hay fast-path parcial.
type FastPathConditions struct {
	// GrammarConsumesWholeMessage: la gramática consume el mensaje entero,
	// sin texto sobrante antes ni después.
	GrammarConsumesWholeMessage bool
	// NoReferents: no hay referentes («eso», «lo anterior», «el de arriba»)
	// que exijan contexto conversacional.
	NoReferents bool
	// NoNegationOrQuotedOrders: no hay negación ni citas que ordenen algo
	// distinto de lo que la gramática literalmente dice.
	NoNegationOrQuotedOrders bool
	// LocallyVerifiable: el resultado se puede verificar en local, sin red
	// ni modelo.
	LocallyVerifiable bool
	// ZeroJudgment: resolverlo no exige juicio, gusto ni recomendación.
	ZeroJudgment bool
}

// All indica si las cinco condiciones se cumplen simultáneamente.
func (c FastPathConditions) All() bool {
	return c.GrammarConsumesWholeMessage && c.NoReferents &&
		c.NoNegationOrQuotedOrders && c.LocallyVerifiable && c.ZeroJudgment
}

// FastPathResult es el veredicto del fast-path. Cuando Matched es falso, el
// llamador debe seguir la ruta del modelo y Reason explica por qué.
type FastPathResult struct {
	Matched    bool
	Kind       FastPathKind
	Value      string
	Numeric    float64
	HasNumeric bool
	Conditions FastPathConditions
	Reason     string
}

var (
	doiPattern        = regexp.MustCompile(`^10\.\d{4,9}/[^\s]+$`)
	isoDatePattern    = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}$`)
	arithmeticPattern = regexp.MustCompile(`^[0-9\s\.\,\+\-\*/x×÷\(\)%]+$`)
	commandPattern    = regexp.MustCompile(`^/([a-z][a-z0-9_-]*)((?:\s+[^\s]+)*)$`)
	conversionPattern = regexp.MustCompile(`(?i)^(-?\d+(?:[.,]\d+)?)\s*([a-z°][a-z0-9°]*)\s+(?:a|en|to)\s+([a-z°][a-z0-9°]*)$`)
)

// explicitCommands es la lista blanca cerrada de comandos explícitos. Un
// comando fuera de esta lista no es fast-path, aunque empiece por «/».
var explicitCommands = map[string]bool{
	"ayuda": true, "estado": true, "version": true, "hora": true,
	"fecha": true, "cancelar": true, "pausar": true, "reanudar": true,
}

var referentPhrases = []string{
	"eso", "esto", "aquello", "lo anterior", "el anterior", "la anterior",
	"el de arriba", "la de arriba", "ese", "esa", "esos", "esas",
	"lo mismo", "otra vez", "de nuevo", "el otro", "la otra",
}

var negationWords = []string{
	"no", "nunca", "jamas", "jamás", "tampoco", "sin", "ni", "nada", "nadie",
}

var judgmentWords = []string{
	"mejor", "peor", "conviene", "deberia", "debería", "recomienda",
	"recomiendas", "opinas", "crees", "prefieres", "vale la pena", "bueno", "malo",
}

func containsPhrase(lower, phrase string) bool {
	return strings.Contains(" "+lower+" ", " "+phrase+" ") ||
		strings.HasPrefix(lower, phrase+" ") || strings.HasSuffix(lower, " "+phrase) ||
		lower == phrase
}

func hasReferent(lower string) bool {
	for _, p := range referentPhrases {
		if containsPhrase(lower, p) {
			return true
		}
	}
	return false
}

func hasNegationOrQuotedOrder(raw, lower string) bool {
	if strings.ContainsAny(raw, "\"«»“”") {
		return true
	}
	for _, w := range negationWords {
		if containsPhrase(lower, w) {
			return true
		}
	}
	return false
}

func hasJudgment(lower string) bool {
	for _, w := range judgmentWords {
		if containsPhrase(lower, w) {
			return true
		}
	}
	return false
}

// unitFactors convierte a la unidad base de cada magnitud. La temperatura se
// trata aparte porque no es un factor lineal simple con el mismo origen.
var unitFactors = map[string]struct {
	magnitude string
	toBase    float64
}{
	"g": {"masa", 1}, "kg": {"masa", 1000}, "mg": {"masa", 0.001},
	"t": {"masa", 1000000}, "lb": {"masa", 453.59237},
	"m": {"longitud", 1}, "km": {"longitud", 1000}, "cm": {"longitud", 0.01},
	"mm": {"longitud", 0.001}, "mi": {"longitud", 1609.344},
	"l": {"volumen", 1}, "ml": {"volumen", 0.001}, "gal": {"volumen", 3.785411784},
	"m2": {"area", 1}, "ha": {"area", 10000}, "km2": {"area", 1000000},
	"s": {"tiempo", 1}, "min": {"tiempo", 60}, "h": {"tiempo", 3600},
}

// CheckFastPath aplica la lista blanca cerrada al mensaje entero. Solo hay
// coincidencia si una gramática consume todo el mensaje y las cinco
// condiciones se cumplen a la vez.
func CheckFastPath(raw string) FastPathResult {
	trimmed := strings.TrimSpace(raw)
	lower := strings.ToLower(normalizeSpace(trimmed))
	base := FastPathConditions{
		NoReferents:              !hasReferent(lower),
		NoNegationOrQuotedOrders: !hasNegationOrQuotedOrder(trimmed, lower),
		ZeroJudgment:             !hasJudgment(lower),
	}
	reject := func(reason string, cond FastPathConditions) FastPathResult {
		return FastPathResult{Matched: false, Conditions: cond, Reason: reason}
	}
	if trimmed == "" {
		return reject("mensaje vacío", base)
	}

	// DOI solo.
	if doiPattern.MatchString(trimmed) {
		cond := base
		cond.GrammarConsumesWholeMessage = true
		cond.LocallyVerifiable = true
		if !cond.All() {
			return reject("DOI con referentes, negación, cita o juicio", cond)
		}
		return FastPathResult{Matched: true, Kind: FastPathDOI, Value: trimmed, Conditions: cond}
	}

	// Fecha ISO sola, validada como fecha real del calendario.
	if isoDatePattern.MatchString(trimmed) {
		parsed, err := time.Parse("2006-01-02", trimmed)
		cond := base
		cond.GrammarConsumesWholeMessage = true
		cond.LocallyVerifiable = err == nil
		if !cond.All() {
			return reject("fecha ISO inválida o con condiciones incumplidas", cond)
		}
		return FastPathResult{
			Matched: true, Kind: FastPathISODate,
			Value: parsed.Format("2006-01-02"), Conditions: cond,
		}
	}

	// Comando explícito de la lista blanca cerrada.
	if m := commandPattern.FindStringSubmatch(trimmed); m != nil {
		cond := base
		cond.GrammarConsumesWholeMessage = true
		cond.LocallyVerifiable = explicitCommands[m[1]]
		if !cond.All() {
			return reject("comando fuera de la lista blanca o con condiciones incumplidas", cond)
		}
		return FastPathResult{
			Matched: true, Kind: FastPathCommand,
			Value: strings.TrimSpace(m[1] + m[2]), Conditions: cond,
		}
	}

	// Conversión con unidades explícitas en ambos lados.
	if m := conversionPattern.FindStringSubmatch(trimmed); m != nil {
		value, err := parseNumber(m[1])
		from, to := strings.ToLower(m[2]), strings.ToLower(m[3])
		cond := base
		cond.GrammarConsumesWholeMessage = true
		converted, ok := convertUnits(value, from, to)
		cond.LocallyVerifiable = err == nil && ok
		if !cond.All() {
			return reject("conversión no verificable en local o con condiciones incumplidas", cond)
		}
		return FastPathResult{
			Matched: true, Kind: FastPathConversion,
			Value:   formatNumber(converted) + " " + to,
			Numeric: converted, HasNumeric: true, Conditions: cond,
		}
	}

	// Aritmética pura: solo dígitos, operadores y paréntesis, con al menos
	// un operador binario para que un número suelto no se disfrace de cálculo.
	if arithmeticPattern.MatchString(trimmed) && strings.ContainsAny(trimmed, "+-*/x×÷%") {
		value, err := evalArithmetic(trimmed)
		cond := base
		cond.GrammarConsumesWholeMessage = err == nil
		cond.LocallyVerifiable = err == nil && !math.IsNaN(value) && !math.IsInf(value, 0)
		if !cond.All() {
			return reject("aritmética no evaluable en local o con condiciones incumplidas", cond)
		}
		return FastPathResult{
			Matched: true, Kind: FastPathArithmetic,
			Value: formatNumber(value), Numeric: value, HasNumeric: true, Conditions: cond,
		}
	}

	return reject("ninguna gramática de la lista blanca consume el mensaje entero", base)
}

func parseNumber(s string) (float64, error) {
	return strconv.ParseFloat(strings.Replace(s, ",", ".", 1), 64)
}

func formatNumber(v float64) string {
	if v == math.Trunc(v) && math.Abs(v) < 1e15 {
		return strconv.FormatInt(int64(v), 10)
	}
	return strconv.FormatFloat(v, 'f', -1, 64)
}

func convertUnits(value float64, from, to string) (float64, bool) {
	if (from == "c" || from == "°c") && (to == "f" || to == "°f") {
		return value*9/5 + 32, true
	}
	if (from == "f" || from == "°f") && (to == "c" || to == "°c") {
		return (value - 32) * 5 / 9, true
	}
	f, okF := unitFactors[from]
	t, okT := unitFactors[to]
	if !okF || !okT || f.magnitude != t.magnitude {
		return 0, false
	}
	return value * f.toBase / t.toBase, true
}

// evalArithmetic evalúa una expresión aritmética con descenso recursivo.
// Nunca usa eval del lenguaje ni ejecuta código: solo números y operadores.
func evalArithmetic(expr string) (float64, error) {
	expr = strings.NewReplacer("x", "*", "×", "*", "÷", "/", ",", ".").Replace(expr)
	p := &arithParser{s: expr}
	value, err := p.parseExpr()
	if err != nil {
		return 0, err
	}
	p.skipSpace()
	if p.pos != len(p.s) {
		return 0, fmt.Errorf("sobra texto en la expresión en la posición %d", p.pos)
	}
	return value, nil
}

type arithParser struct {
	s   string
	pos int
}

func (p *arithParser) skipSpace() {
	for p.pos < len(p.s) && unicode.IsSpace(rune(p.s[p.pos])) {
		p.pos++
	}
}

func (p *arithParser) parseExpr() (float64, error) {
	left, err := p.parseTerm()
	if err != nil {
		return 0, err
	}
	for {
		p.skipSpace()
		if p.pos >= len(p.s) || (p.s[p.pos] != '+' && p.s[p.pos] != '-') {
			return left, nil
		}
		op := p.s[p.pos]
		p.pos++
		right, err := p.parseTerm()
		if err != nil {
			return 0, err
		}
		if op == '+' {
			left += right
		} else {
			left -= right
		}
	}
}

func (p *arithParser) parseTerm() (float64, error) {
	left, err := p.parseFactor()
	if err != nil {
		return 0, err
	}
	for {
		p.skipSpace()
		if p.pos >= len(p.s) || (p.s[p.pos] != '*' && p.s[p.pos] != '/' && p.s[p.pos] != '%') {
			return left, nil
		}
		op := p.s[p.pos]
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
				return 0, fmt.Errorf("división por cero")
			}
			left /= right
		case '%':
			if right == 0 {
				return 0, fmt.Errorf("módulo por cero")
			}
			left = math.Mod(left, right)
		}
	}
}

func (p *arithParser) parseFactor() (float64, error) {
	p.skipSpace()
	if p.pos >= len(p.s) {
		return 0, fmt.Errorf("expresión incompleta")
	}
	switch p.s[p.pos] {
	case '(':
		p.pos++
		value, err := p.parseExpr()
		if err != nil {
			return 0, err
		}
		p.skipSpace()
		if p.pos >= len(p.s) || p.s[p.pos] != ')' {
			return 0, fmt.Errorf("falta el paréntesis de cierre")
		}
		p.pos++
		return value, nil
	case '-':
		p.pos++
		value, err := p.parseFactor()
		return -value, err
	case '+':
		p.pos++
		return p.parseFactor()
	}
	start := p.pos
	seenDigit, seenDot := false, false
	for p.pos < len(p.s) {
		c := p.s[p.pos]
		if c >= '0' && c <= '9' {
			seenDigit = true
			p.pos++
		} else if c == '.' && !seenDot {
			seenDot = true
			p.pos++
		} else {
			break
		}
	}
	if !seenDigit {
		return 0, fmt.Errorf("se esperaba un número en la posición %d", start)
	}
	return strconv.ParseFloat(p.s[start:p.pos], 64)
}
