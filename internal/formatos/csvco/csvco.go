// Package csvco maneja CSV con dialectos colombianos (capacidad 110):
// separador ; con coma decimal (Excel es-CO), miles con punto, BOM,
// detección de dialecto y conversión numérica ida y vuelta.
package csvco

import (
	"bytes"
	"encoding/csv"
	"fmt"
	"io"
	"strconv"
	"strings"
)

// Dialect describe un dialecto CSV.
type Dialect struct {
	Delimiter    rune
	DecimalComma bool
}

// CO es el dialecto típico de Excel en español: ; y coma decimal.
var CO = Dialect{Delimiter: ';', DecimalComma: true}

// US es coma y punto decimal.
var US = Dialect{Delimiter: ',', DecimalComma: false}

// Sniff detecta el separador contando candidatos fuera de comillas en las
// primeras líneas y deduce la coma decimal si el separador es ;.
func Sniff(sample []byte) Dialect {
	text := strings.TrimPrefix(string(sample), "\ufeff")
	lines := strings.Split(text, "\n")
	candidates := []rune{';', ',', '\t', '|'}
	best, bestScore := ',', -1
	for _, cand := range candidates {
		score := 0
		consistent := -1
		for i, line := range lines {
			if i >= 10 || strings.TrimSpace(line) == "" {
				continue
			}
			n := countOutsideQuotes(line, cand)
			if consistent < 0 {
				consistent = n
			}
			if n == consistent && n > 0 {
				score += n
			}
		}
		if score > bestScore {
			best, bestScore = cand, score
		}
	}
	return Dialect{Delimiter: best, DecimalComma: best == ';'}
}

func countOutsideQuotes(line string, cand rune) int {
	n, inQ := 0, false
	for _, r := range line {
		switch {
		case r == '"':
			inQ = !inQ
		case r == cand && !inQ:
			n++
		}
	}
	return n
}

// Read lee todos los registros con el dialecto dado (tolera BOM y filas
// de longitud variable, como csv de Python).
func Read(r io.Reader, d Dialect) ([][]string, error) {
	data, err := io.ReadAll(r)
	if err != nil {
		return nil, err
	}
	data = bytes.TrimPrefix(data, []byte("\xef\xbb\xbf"))
	cr := csv.NewReader(bytes.NewReader(data))
	cr.Comma = d.Delimiter
	cr.FieldsPerRecord = -1
	cr.LazyQuotes = true
	cr.TrimLeadingSpace = true
	return cr.ReadAll()
}

// ReadAuto detecta el dialecto y lee.
func ReadAuto(r io.Reader) ([][]string, Dialect, error) {
	data, err := io.ReadAll(r)
	if err != nil {
		return nil, CO, err
	}
	d := Sniff(data)
	rows, err := Read(bytes.NewReader(data), d)
	return rows, d, err
}

// ParseNumberCO convierte "1.234.567,89", "1234,5", "$ 1.500" o "12,5%"
// a float64. Sin coma, el punto se trata como miles si agrupa de a tres.
func ParseNumberCO(s string) (float64, error) {
	t := strings.TrimSpace(s)
	t = strings.TrimSuffix(t, "%")
	t = strings.TrimSpace(strings.TrimPrefix(t, "$"))
	t = strings.ReplaceAll(t, " ", "")
	neg := false
	if strings.HasPrefix(t, "(") && strings.HasSuffix(t, ")") {
		neg = true
		t = t[1 : len(t)-1]
	}
	if t == "" || t == "-" {
		return 0, fmt.Errorf("número vacío")
	}
	if strings.Contains(t, ",") {
		t = strings.ReplaceAll(t, ".", "")
		t = strings.Replace(t, ",", ".", 1)
	} else if strings.Count(t, ".") > 1 || isThousands(t) {
		t = strings.ReplaceAll(t, ".", "")
	}
	f, err := strconv.ParseFloat(t, 64)
	if err != nil {
		return 0, fmt.Errorf("número no válido %q", s)
	}
	if neg {
		f = -f
	}
	return f, nil
}

func isThousands(t string) bool {
	parts := strings.Split(strings.TrimPrefix(t, "-"), ".")
	if len(parts) != 2 {
		return false
	}
	return len(parts[1]) == 3 && len(parts[0]) >= 1 && len(parts[0]) <= 3
}

// FormatNumberCO formatea con miles de punto y decimales de coma.
func FormatNumberCO(f float64, decimals int) string {
	s := strconv.FormatFloat(f, 'f', decimals, 64)
	neg := strings.HasPrefix(s, "-")
	s = strings.TrimPrefix(s, "-")
	intPart, frac := s, ""
	if idx := strings.Index(s, "."); idx >= 0 {
		intPart, frac = s[:idx], s[idx+1:]
	}
	var groups []string
	for len(intPart) > 3 {
		groups = append([]string{intPart[len(intPart)-3:]}, groups...)
		intPart = intPart[:len(intPart)-3]
	}
	groups = append([]string{intPart}, groups...)
	out := strings.Join(groups, ".")
	if decimals > 0 {
		out += "," + frac
	}
	if neg {
		out = "-" + out
	}
	return out
}

// Write escribe registros con el dialecto dado (CRLF como csv de Python
// con dialecto excel; aquí \n para archivos de la casa).
func Write(w io.Writer, rows [][]string, d Dialect) error {
	cw := csv.NewWriter(w)
	cw.Comma = d.Delimiter
	if err := cw.WriteAll(rows); err != nil {
		return err
	}
	cw.Flush()
	return cw.Error()
}

// Dicts convierte filas con cabecera en mapas (csv.DictReader).
func Dicts(rows [][]string) []map[string]string {
	if len(rows) == 0 {
		return nil
	}
	head := rows[0]
	out := make([]map[string]string, 0, len(rows)-1)
	for _, row := range rows[1:] {
		m := map[string]string{}
		for i, h := range head {
			if i < len(row) {
				m[h] = row[i]
			} else {
				m[h] = ""
			}
		}
		out = append(out, m)
	}
	return out
}
