// Package decimalx: decimal exacto sobre big.Int, parser es-CO con
// ambiguedad declarada, CSV colombiano y fechas seriales Excel. Solo stdlib.
package decimalx

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"math/big"
	"regexp"
	"strconv"
	"strings"
	"time"
)

type Decimal struct {
	coef  *big.Int // valor = coef / 10^scale
	scale int
}

func New(coef int64, scale int) Decimal { return Decimal{big.NewInt(coef), scale} }
func FromInt(n int64) Decimal           { return New(n, 0) }

type AmbiguousError struct {
	Input   string
	Options []string
}

func (e *AmbiguousError) Error() string {
	return fmt.Sprintf("numero ambiguo %q: puede ser %s; declara el formato", e.Input, strings.Join(e.Options, " o "))
}

var (
	reAmbiguo = regexp.MustCompile(`^-?\d{1,3}\.\d{3}$`)        // 1.234
	reMiles   = regexp.MustCompile(`^-?\d{1,3}(\.\d{3})+,\d+$`) // 1.240,5
	reComa    = regexp.MustCompile(`^-?\d+,\d+$`)               // 2,5
	rePunto   = regexp.MustCompile(`^-?\d+\.\d+$`)              // 2.5
	reEntero  = regexp.MustCompile(`^-?\d+$`)
	reMilesOK = regexp.MustCompile(`^-?\d{1,3}(\.\d{3}){2,}$`) // 1.234.567
)

// ParseES parsea formato colombiano. "1.234" es ambiguo y se declara.
func ParseES(s string) (Decimal, error) {
	s = strings.TrimSpace(strings.ReplaceAll(s, "$", ""))
	neg := strings.HasPrefix(s, "-")
	body := strings.TrimPrefix(s, "-")
	switch {
	case reAmbiguo.MatchString(s):
		return Decimal{}, &AmbiguousError{Input: s, Options: []string{
			strings.Replace(s, ".", "", 1) + " (miles)", strings.Replace(s, ".", ",", 1) + " (decimal)"}}
	case reMiles.MatchString(s) || reComa.MatchString(s):
		parts := strings.Split(body, ",")
		intPart := strings.ReplaceAll(parts[0], ".", "")
		return makeDecimal(intPart+parts[1], len(parts[1]), neg)
	case reMilesOK.MatchString(s):
		return makeDecimal(strings.ReplaceAll(body, ".", ""), 0, neg)
	case rePunto.MatchString(s):
		parts := strings.Split(body, ".")
		return makeDecimal(parts[0]+parts[1], len(parts[1]), neg)
	case reEntero.MatchString(s):
		return makeDecimal(body, 0, neg)
	}
	return Decimal{}, fmt.Errorf("numero no reconocido: %q", s)
}

func makeDecimal(digits string, scale int, neg bool) (Decimal, error) {
	n, ok := new(big.Int).SetString(digits, 10)
	if !ok {
		return Decimal{}, fmt.Errorf("digitos invalidos: %q", digits)
	}
	if neg {
		n.Neg(n)
	}
	return Decimal{n, scale}.norm(), nil
}

func (d Decimal) norm() Decimal {
	if d.coef == nil {
		return Decimal{big.NewInt(0), 0}
	}
	c := new(big.Int).Set(d.coef)
	s := d.scale
	ten := big.NewInt(10)
	for s > 0 && new(big.Int).Mod(c, ten).Sign() == 0 {
		c.Quo(c, ten)
		s--
	}
	return Decimal{c, s}
}

func (d Decimal) String() string {
	d = d.norm()
	s := d.coef.String()
	neg := strings.HasPrefix(s, "-")
	s = strings.TrimPrefix(s, "-")
	for len(s) <= d.scale {
		s = "0" + s
	}
	if d.scale > 0 {
		s = s[:len(s)-d.scale] + "." + s[len(s)-d.scale:]
	}
	if neg {
		s = "-" + s
	}
	return s
}

// coefOrZero hace seguro el valor cero de Decimal (coef nil):
// un acumulador declarado sin inicializar suma desde 0, no panica.
func (d Decimal) coefOrZero() *big.Int {
	if d.coef == nil {
		return big.NewInt(0)
	}
	return d.coef
}

func align(a, b Decimal) (*big.Int, *big.Int, int) {
	scale := a.scale
	if b.scale > scale {
		scale = b.scale
	}
	ca := new(big.Int).Mul(a.coefOrZero(), pow10(scale-a.scale))
	cb := new(big.Int).Mul(b.coefOrZero(), pow10(scale-b.scale))
	return ca, cb, scale
}
func pow10(n int) *big.Int { return new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(n)), nil) }

func (d Decimal) Add(o Decimal) Decimal {
	a, b, s := align(d, o)
	return Decimal{new(big.Int).Add(a, b), s}.norm()
}
func (d Decimal) Mul(o Decimal) Decimal {
	return Decimal{new(big.Int).Mul(d.coefOrZero(), o.coefOrZero()), d.scale + o.scale}.norm()
}
func (d Decimal) Sub(o Decimal) Decimal {
	a, b, s := align(d, o)
	return Decimal{new(big.Int).Sub(a, b), s}.norm()
}
func (d Decimal) IsZero() bool { return d.coefOrZero().Sign() == 0 }

// FormatES renders the exact value Colombian-style: '.' thousands,
// ',' decimal, no rounding ever (0,1×0,1 = "0,01"; un total de
// 20050000 = "20.050.000"). Trailing zeros are trimmed by norm.
func (d Decimal) FormatES() string {
	plain := d.String() // "-1234.56" exacto, sin agrupar
	neg := strings.HasPrefix(plain, "-")
	plain = strings.TrimPrefix(plain, "-")
	intPart, frac, _ := strings.Cut(plain, ".")
	var b strings.Builder
	if neg {
		b.WriteByte('-')
	}
	for i := 0; i < len(intPart); i++ {
		if i > 0 && (len(intPart)-i)%3 == 0 {
			b.WriteByte('.')
		}
		b.WriteByte(intPart[i])
	}
	if frac != "" {
		b.WriteByte(',')
		b.WriteString(frac)
	}
	return b.String()
}

var rePlain = regexp.MustCompile(`^([+-]?)(\d*)(?:\.(\d*))?(?:[eE]([+-]?\d+))?$`)

// ParsePlain parses a machine decimal ("1234.56", "-0.1", "1.23e7",
// as XLSX cells and normalized parsers produce it) exactly: the
// exponent only shifts the scale, never through float64.
func ParsePlain(s string) (Decimal, error) {
	s = strings.TrimSpace(s)
	m := rePlain.FindStringSubmatch(s)
	if m == nil || (m[2] == "" && m[3] == "") {
		return Decimal{}, fmt.Errorf("numero plano no reconocido: %q", s)
	}
	digits := m[2] + m[3]
	scale := len(m[3])
	if m[4] != "" {
		exp, err := strconv.Atoi(m[4])
		if err != nil || exp > 9999 || exp < -9999 {
			return Decimal{}, fmt.Errorf("exponente fuera de rango: %q", s)
		}
		scale -= exp
	}
	if scale < 0 {
		digits += strings.Repeat("0", -scale)
		scale = 0
	}
	if digits == "" {
		digits = "0"
	}
	return makeDecimal(digits, scale, m[1] == "-")
}
func (d Decimal) Cmp(o Decimal) int {
	a, b, _ := align(d, o)
	return a.Cmp(b)
}
func (d Decimal) Float64() float64 {
	f, _ := strconv.ParseFloat(d.String(), 64)
	return f
}

// --- CSV colombiano ---

type Dialect struct {
	Delimiter    rune
	DecimalComma bool
}

func DetectDialect(sample string) Dialect {
	first := strings.SplitN(sample, "\n", 2)[0]
	semi := strings.Count(first, ";")
	comma := strings.Count(first, ",")
	if semi > 0 && semi >= comma {
		return Dialect{Delimiter: ';', DecimalComma: true}
	}
	return Dialect{Delimiter: ',', DecimalComma: false}
}

// ParseCSV lee filas respetando comillas dobles simples (sin saltos internos).
func ParseCSV(r io.Reader) ([][]string, Dialect, error) {
	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 1024*1024), 1024*1024)
	var lines []string
	for sc.Scan() {
		if strings.TrimSpace(sc.Text()) != "" {
			lines = append(lines, sc.Text())
		}
	}
	if err := sc.Err(); err != nil {
		return nil, Dialect{}, err
	}
	if len(lines) == 0 {
		return nil, Dialect{}, errors.New("csv vacio")
	}
	d := DetectDialect(lines[0])
	var rows [][]string
	for _, ln := range lines {
		rows = append(rows, splitLine(ln, d.Delimiter))
	}
	return rows, d, nil
}

func splitLine(ln string, delim rune) []string {
	var out []string
	var cur strings.Builder
	inQ := false
	for _, ch := range ln {
		switch {
		case ch == '"':
			inQ = !inQ
		case ch == delim && !inQ:
			out = append(out, strings.TrimSpace(cur.String()))
			cur.Reset()
		default:
			cur.WriteRune(ch)
		}
	}
	return append(out, strings.TrimSpace(cur.String()))
}

// --- Fechas seriales Excel ---

// ExcelSerial convierte serial 1900 (o 1904) a fecha. Serial 60 en 1900
// es el 29-feb-1900 ficticio de Excel: se declara error.
func ExcelSerial(serial float64, date1904 bool) (time.Time, error) {
	if date1904 {
		base := time.Date(1904, 1, 1, 0, 0, 0, 0, time.UTC)
		return base.AddDate(0, 0, int(serial)), nil
	}
	if serial == 60 {
		return time.Time{}, errors.New("serial 60: 29-feb-1900 ficticio de Excel")
	}
	base := time.Date(1899, 12, 30, 0, 0, 0, 0, time.UTC)
	return base.AddDate(0, 0, int(serial)), nil
}
