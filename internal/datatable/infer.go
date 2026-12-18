package datatable

import (
	"math"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode"
)

var nullTokens = map[string]bool{
	"": true, "null": true, "nil": true, "na": true, "n/a": true,
	"n.a.": true, "nan": true, "sin dato": true, "s/d": true,
	"-": true, "--": true, "none": true,
}

var boolTokens = map[string]bool{
	"true": true, "verdadero": true, "sí": true, "si": true, "yes": true,
	"false": false, "falso": false, "no": false,
}

// Infer converts a raw cell string into a typed Value using the
// Colombian rules documented on the package. Anything that does not
// parse cleanly stays text with its trimmed original preserved.
func Infer(s string) Value {
	trimmed := strings.TrimSpace(strings.ReplaceAll(s, "\u00a0", " "))
	lower := strings.ToLower(trimmed)
	if nullTokens[lower] {
		return Null()
	}
	if b, ok := boolTokens[lower]; ok {
		return BoolValue(b)
	}
	if f, plain, ok := parseColombianExact(trimmed); ok {
		v := Number(f)
		v.Exact = plain // exact decimal text, for money totals
		return v
	}
	if t, ok := ParseDate(trimmed); ok {
		return DateValue(t)
	}
	return TextValue(trimmed)
}

// ParseColombianNumber parses a number written the Colombian way
// (decimal comma, thousands dot, optional $/COP, accounting
// parentheses for negatives) and also accepts the English grouping.
// It rejects, on purpose: percentages (no silent rescaling), codes
// with leading zeros ("00123"), broken groupings ("12.34.56"),
// NaN/Inf spellings and anything with letters other than COP/e.
func ParseColombianNumber(s string) (float64, bool) {
	f, _, ok := parseColombianExact(s)
	return f, ok
}

// parseColombianExact is ParseColombianNumber plus the normalized
// plain decimal ("-1234.56") the float came from, so sums can
// accumulate exactly in decimalx instead of float64.
func parseColombianExact(s string) (float64, string, bool) {
	s = strings.TrimSpace(strings.ReplaceAll(s, "\u00a0", " "))
	if s == "" {
		return 0, "", false
	}
	neg := false
	if strings.HasPrefix(s, "(") && strings.HasSuffix(s, ")") && len(s) > 2 {
		neg = true
		s = strings.TrimSpace(s[1 : len(s)-1])
	}
	// Currency markers carry no scale, so stripping them is safe.
	lower := strings.ToLower(s)
	for _, marker := range []string{"cop", "$"} {
		if strings.HasPrefix(lower, marker) {
			s = strings.TrimSpace(s[len(marker):])
			lower = strings.ToLower(s)
		}
		if strings.HasSuffix(lower, marker) {
			s = strings.TrimSpace(s[:len(s)-len(marker)])
			lower = strings.ToLower(s)
		}
	}
	if strings.Contains(s, "%") {
		return 0, "", false
	}
	// Sign: leading +/-, or a trailing minus (accounting style).
	if strings.HasPrefix(s, "+") || strings.HasPrefix(s, "-") {
		if s[0] == '-' {
			neg = !neg
		}
		s = strings.TrimSpace(s[1:])
		// A second currency marker may follow the sign: "-$ 1.234".
		if strings.HasPrefix(s, "$") {
			s = strings.TrimSpace(s[1:])
		}
	} else if strings.HasSuffix(s, "-") {
		neg = !neg
		s = strings.TrimSpace(s[:len(s)-1])
	}
	if s == "" {
		return 0, "", false
	}
	// Spaces as thousands separators must group by three:
	// "1 234 567,89" yes, "1 2" no.
	if strings.Contains(s, " ") {
		parts := strings.Fields(s)
		if len(parts) < 2 || len(parts[0]) > 3 || !allDigits(parts[0]) {
			return 0, "", false
		}
		for _, p := range parts[1 : len(parts)-1] {
			if len(p) != 3 || !allDigits(p) {
				return 0, "", false
			}
		}
		last := parts[len(parts)-1]
		intPart := last
		if i := strings.IndexAny(last, ".,"); i >= 0 {
			intPart = last[:i]
		}
		if len(intPart) != 3 || !allDigits(intPart) {
			return 0, "", false
		}
		s = strings.Join(parts, "")
	}
	// Scientific notation: mantissa is a plain decimal (dot or comma).
	if i := strings.IndexAny(s, "eE"); i >= 0 {
		mantissa, exp := s[:i], s[i+1:]
		if strings.ContainsAny(exp, "eE.,") || exp == "" {
			return 0, "", false
		}
		expVal, err := strconv.Atoi(exp)
		if err != nil || expVal > 308 || expVal < -308 {
			return 0, "", false
		}
		m, ok := parsePlainDecimal(mantissa)
		if !ok {
			return 0, "", false
		}
		f := m * math.Pow10(expVal)
		if neg {
			f = -f
		}
		if math.IsNaN(f) || math.IsInf(f, 0) {
			return 0, "", false
		}
		if f == 0 {
			f = 0
		}
		plain := strings.Replace(mantissa, ",", ".", 1) + "e" + exp
		if neg {
			plain = "-" + plain
		}
		return f, plain, true
	}
	f, plain, ok := parseGroupedDecimal(s)
	if !ok {
		return 0, "", false
	}
	if neg {
		f = -f
		plain = "-" + plain
	}
	if f == 0 {
		f = 0
	}
	return f, plain, true
}

func allDigits(s string) bool {
	if s == "" {
		return false
	}
	for _, r := range s {
		if !unicode.IsDigit(r) || r > '9' {
			return false
		}
	}
	return true
}

// parsePlainDecimal parses "123", "123.45" or "123,45" (no grouping).
func parsePlainDecimal(s string) (float64, bool) {
	if s == "" {
		return 0, false
	}
	s = strings.Replace(s, ",", ".", 1)
	if strings.Count(s, ".") > 1 {
		return 0, false
	}
	intPart, fracPart, hasDot := strings.Cut(s, ".")
	if intPart == "" && fracPart == "" {
		return 0, false
	}
	if intPart != "" && !allDigits(intPart) {
		return 0, false
	}
	if hasDot && !allDigits(fracPart) {
		return 0, false
	}
	if intPart == "" {
		intPart = "0"
	}
	normalized := intPart
	if hasDot {
		normalized += "." + fracPart
	}
	f, err := strconv.ParseFloat(normalized, 64)
	if err != nil || math.IsInf(f, 0) || math.IsNaN(f) {
		return 0, false
	}
	return f, true
}

// parseGroupedDecimal is the heart of the Colombian rules; see the
// package documentation for the disambiguation table.
func parseGroupedDecimal(s string) (float64, string, bool) {
	for _, r := range s {
		if !(r >= '0' && r <= '9' || r == '.' || r == ',') {
			return 0, "", false
		}
	}
	dots := strings.Count(s, ".")
	commas := strings.Count(s, ",")
	var intDigits, fracDigits string
	hasFrac := false

	switch {
	case dots > 0 && commas > 0:
		// The last separator is the decimal one, the other groups
		// thousands: "1.234.567,89" and "1,234,567.89" both parse.
		decSep, thouSep := byte(','), byte('.')
		if strings.LastIndex(s, ".") > strings.LastIndex(s, ",") {
			decSep, thouSep = '.', ','
		}
		i := strings.LastIndexByte(s, decSep)
		intPart, frac := s[:i], s[i+1:]
		if !allDigits(frac) {
			return 0, "", false
		}
		digits, ok := ungroup(intPart, thouSep)
		if !ok {
			return 0, "", false
		}
		intDigits, fracDigits, hasFrac = digits, frac, true
	case commas > 1:
		// Only English thousands grouping uses several commas.
		digits, ok := ungroup(s, ',')
		if !ok {
			return 0, "", false
		}
		intDigits = digits
	case commas == 1:
		// Decimal comma: "1,234" = 1.234.
		intPart, frac, _ := strings.Cut(s, ",")
		if !allDigits(frac) || (intPart != "" && !allDigits(intPart)) {
			return 0, "", false
		}
		if intPart == "" {
			intPart = "0"
		}
		intDigits, fracDigits, hasFrac = intPart, frac, true
	case dots > 1:
		// Thousands dots: "1.234.567" = 1234567; "12.34.56" is broken.
		digits, ok := ungroup(s, '.')
		if !ok {
			return 0, "", false
		}
		intDigits = digits
	case dots == 1:
		intPart, frac, _ := strings.Cut(s, ".")
		if !allDigits(frac) || (intPart != "" && !allDigits(intPart)) {
			return 0, "", false
		}
		if intPart == "" {
			intPart = "0"
		}
		// Lone dot + exactly three digits + short integer part is a
		// Colombian thousands separator ("1.234" = 1234), except
		// after a leading zero ("0.123" = 0.123).
		if len(frac) == 3 && len(intPart) <= 3 && intPart != "0" && !strings.HasPrefix(intPart, "0") {
			intDigits = intPart + frac
		} else {
			intDigits, fracDigits, hasFrac = intPart, frac, true
		}
	default:
		if !allDigits(s) {
			return 0, "", false
		}
		intDigits = s
	}

	// Leading zeros mark a code (farm code, ID, lot), not a quantity.
	// "0" and "0,5" are quantities; "00123" and "00,5" are not.
	if len(intDigits) > 1 && intDigits[0] == '0' {
		return 0, "", false
	}
	normalized := intDigits
	if hasFrac {
		normalized += "." + fracDigits
	}
	f, err := strconv.ParseFloat(normalized, 64)
	if err != nil || math.IsInf(f, 0) || math.IsNaN(f) {
		return 0, "", false
	}
	return f, normalized, true
}

// ungroup validates thousands grouping ("1.234.567") and returns the
// bare digits. First group 1-3 digits, the rest exactly three, and
// no leading zero in the first group (that would be a code).
func ungroup(s string, sep byte) (string, bool) {
	parts := strings.Split(s, string(sep))
	if len(parts) < 2 {
		if allDigits(s) {
			return s, true
		}
		return "", false
	}
	if len(parts[0]) == 0 || len(parts[0]) > 3 || !allDigits(parts[0]) || parts[0][0] == '0' {
		return "", false
	}
	for _, p := range parts[1:] {
		if len(p) != 3 || !allDigits(p) {
			return "", false
		}
	}
	return strings.Join(parts, ""), true
}

var spanishMonths = map[string]time.Month{
	"ene": time.January, "enero": time.January,
	"feb": time.February, "febrero": time.February,
	"mar": time.March, "marzo": time.March,
	"abr": time.April, "abril": time.April,
	"may": time.May, "mayo": time.May,
	"jun": time.June, "junio": time.June,
	"jul": time.July, "julio": time.July,
	"ago": time.August, "agosto": time.August,
	"sep": time.September, "sept": time.September, "septiembre": time.September, "setiembre": time.September,
	"oct": time.October, "octubre": time.October,
	"nov": time.November, "noviembre": time.November,
	"dic": time.December, "diciembre": time.December,
}

var (
	reDateMonthName  = regexp.MustCompile(`^(\d{1,2})[-/ ]([a-záéíóúñ]+)\.?[-/ ](\d{4})$`)
	reDateMonthFirst = regexp.MustCompile(`^([a-záéíóúñ]+)\.? (\d{1,2}),? (\d{4})$`)
)

// dateLayouts are tried in order. Slash/dash/dot numeric dates are
// day/month/year (Colombia), never month/day.
var dateLayouts = []string{
	time.RFC3339Nano,
	"2006-01-02T15:04:05",
	"2006-01-02 15:04:05",
	"2006-01-02 15:04",
	"2006-01-02",
	"2006/01/02",
	"02/01/2006 15:04:05",
	"02/01/2006 15:04",
	"02/01/2006",
	"2/1/2006",
	"02-01-2006",
	"2-1-2006",
	"02.01.2006",
	"2.1.2006",
	"02/01/06",
	"2/1/06",
}

// ParseDate parses ISO dates/datetimes, Colombian day/month/year
// dates (two-digit years pivot at 69/70) and Spanish month names.
// Impossible dates ("31/02/2026") and years outside 1900-2100 are
// rejected. Naive times are returned in UTC as wall clock.
func ParseDate(s string) (time.Time, bool) {
	s = strings.TrimSpace(s)
	if s == "" {
		return time.Time{}, false
	}
	// A bare number is never a date ("20260102" stays a number/code).
	if !strings.ContainsAny(s, "/-.Tt ") && !strings.Contains(s, "de") {
		return time.Time{}, false
	}
	lower := strings.ToLower(s)
	// "2 de enero de 2026" -> "2-enero-2026".
	normalized := strings.ReplaceAll(lower, " de ", "-")
	normalized = strings.Join(strings.Fields(normalized), " ")
	if m := reDateMonthName.FindStringSubmatch(normalized); m != nil {
		if month, ok := spanishMonths[stripAccents(m[2])]; ok {
			return makeDate(atoi(m[3]), month, atoi(m[1]))
		}
		return time.Time{}, false
	}
	if m := reDateMonthFirst.FindStringSubmatch(normalized); m != nil {
		if month, ok := spanishMonths[stripAccents(m[1])]; ok {
			return makeDate(atoi(m[3]), month, atoi(m[2]))
		}
		return time.Time{}, false
	}
	for _, layout := range dateLayouts {
		if t, err := time.ParseInLocation(layout, s, time.UTC); err == nil {
			if t.Year() < 1900 || t.Year() > 2100 {
				return time.Time{}, false
			}
			return t, true
		}
	}
	return time.Time{}, false
}

func makeDate(year int, month time.Month, day int) (time.Time, bool) {
	if year < 1900 || year > 2100 || day < 1 || day > 31 {
		return time.Time{}, false
	}
	t := time.Date(year, month, day, 0, 0, 0, 0, time.UTC)
	// time.Date rolls overflow forward; a mismatch means the date
	// never existed (31 de febrero).
	if t.Year() != year || t.Month() != month || t.Day() != day {
		return time.Time{}, false
	}
	return t, true
}

func atoi(s string) int {
	n, _ := strconv.Atoi(s)
	return n
}

func stripAccents(s string) string {
	return strings.Map(func(r rune) rune { return stripAccent(r) }, s)
}
