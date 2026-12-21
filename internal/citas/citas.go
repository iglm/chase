// Package citas cosecha en Go (solo biblioteca estándar) las
// capacidades 25, 26, 27 y 28 de la evaluación Python→Go para Chase:
// validación local de DOI, ISBN y ORCID, y un subconjunto de BibTeX.
// Nada aquí consulta la red: valida forma y dígito de control, no
// existencia. Un DOI bien formado puede no existir; nunca se inventa.
package citas

import (
	"fmt"
	"regexp"
	"strings"
)

// --- DOI (capacidad 25) ---

var reDOI = regexp.MustCompile(`^10\.\d{4,9}/\S+$`)

// NormalizeDOI quita prefijos comunes (doi:, https://doi.org/,
// http://dx.doi.org/) y espacios. No cambia mayúsculas del sufijo.
func NormalizeDOI(s string) string {
	s = strings.TrimSpace(s)
	lower := strings.ToLower(s)
	for _, p := range []string{
		"https://doi.org/", "http://doi.org/",
		"https://dx.doi.org/", "http://dx.doi.org/",
		"doi.org/", "doi:",
	} {
		if strings.HasPrefix(lower, p) {
			return strings.TrimSpace(s[len(p):])
		}
	}
	return s
}

// ValidateDOI dice si el DOI (tras normalizar) tiene forma válida:
// 10.<registrante de 4-9 dígitos>/<sufijo sin espacios>. El sufijo no
// puede terminar en puntuación de frase típica de una cita pegada.
func ValidateDOI(s string) bool {
	d := NormalizeDOI(s)
	if !reDOI.MatchString(d) {
		return false
	}
	sufijo := d[strings.Index(d, "/")+1:]
	if sufijo == "" || strings.HasSuffix(sufijo, ".") ||
		strings.HasSuffix(sufijo, ",") || strings.HasSuffix(sufijo, ";") {
		return false
	}
	return true
}

// ParseDOI devuelve registrante y sufijo, o error si no es válido.
func ParseDOI(s string) (registrante, sufijo string, err error) {
	d := NormalizeDOI(s)
	if !ValidateDOI(d) {
		return "", "", fmt.Errorf("DOI no válido: %q", s)
	}
	i := strings.Index(d, "/")
	return d[3:i], d[i+1:], nil
}

var reDOIBuscado = regexp.MustCompile(`10\.\d{4,9}/[^\s"'<>]+`)

// ExtractDOIs encuentra DOI dentro de un texto, recortando la
// puntuación final de frase. Sin duplicados, en orden de aparición.
func ExtractDOIs(text string) []string {
	var out []string
	vistos := map[string]bool{}
	for _, m := range reDOIBuscado.FindAllString(text, -1) {
		m = strings.TrimRight(m, ".,;:)]}\"'»")
		if ValidateDOI(m) && !vistos[m] {
			vistos[m] = true
			out = append(out, m)
		}
	}
	return out
}

// --- ISBN (capacidad 26) ---

// NormalizeISBN quita guiones y espacios y pasa a mayúsculas.
func NormalizeISBN(s string) string {
	s = strings.NewReplacer("-", "", " ", "", "\t", "").Replace(s)
	return strings.ToUpper(strings.TrimSpace(s))
}

// ValidateISBN10 valida forma y dígito de control (módulo 11, X=10).
func ValidateISBN10(s string) bool {
	d := NormalizeISBN(s)
	if len(d) != 10 {
		return false
	}
	suma := 0
	for i := 0; i < 10; i++ {
		c := d[i]
		var v int
		switch {
		case c >= '0' && c <= '9':
			v = int(c - '0')
		case c == 'X' && i == 9:
			v = 10
		default:
			return false
		}
		suma += (10 - i) * v
	}
	return suma%11 == 0
}

// ValidateISBN13 valida forma (prefijo 978/979) y dígito de control
// (módulo 10 con pesos 1/3).
func ValidateISBN13(s string) bool {
	d := NormalizeISBN(s)
	if len(d) != 13 || !(strings.HasPrefix(d, "978") || strings.HasPrefix(d, "979")) {
		return false
	}
	suma := 0
	for i := 0; i < 13; i++ {
		c := d[i]
		if c < '0' || c > '9' {
			return false
		}
		v := int(c - '0')
		if i%2 == 1 {
			v *= 3
		}
		suma += v
	}
	return suma%10 == 0
}

// ValidateISBN acepta ISBN-10 o ISBN-13 válido.
func ValidateISBN(s string) bool {
	return ValidateISBN10(s) || ValidateISBN13(s)
}

// ISBN10To13 convierte un ISBN-10 válido a ISBN-13 (prefijo 978).
func ISBN10To13(s string) (string, error) {
	if !ValidateISBN10(s) {
		return "", fmt.Errorf("ISBN-10 no válido: %q", s)
	}
	base := "978" + NormalizeISBN(s)[:9]
	return base + string(rune('0'+isbn13Check(base))), nil
}

// ISBN13To10 convierte un ISBN-13 con prefijo 978 a ISBN-10. Los 979
// no tienen equivalente y devuelven error.
func ISBN13To10(s string) (string, error) {
	if !ValidateISBN13(s) {
		return "", fmt.Errorf("ISBN-13 no válido: %q", s)
	}
	d := NormalizeISBN(s)
	if !strings.HasPrefix(d, "978") {
		return "", fmt.Errorf("ISBN-13 979 sin equivalente ISBN-10: %q", s)
	}
	base := d[3:12]
	suma := 0
	for i := 0; i < 9; i++ {
		suma += (10 - i) * int(base[i]-'0')
	}
	control := (11 - suma%11) % 11
	if control == 10 {
		return base + "X", nil
	}
	return base + string(rune('0'+control)), nil
}

func isbn13Check(base12 string) int {
	suma := 0
	for i := 0; i < 12; i++ {
		v := int(base12[i] - '0')
		if i%2 == 1 {
			v *= 3
		}
		suma += v
	}
	return (10 - suma%10) % 10
}

// --- ORCID (capacidad 27) ---

// NormalizeORCID quita la URL y los guiones; devuelve 16 caracteres
// (15 dígitos + dígito o X) o la cadena recortada si no encaja.
func NormalizeORCID(s string) string {
	s = strings.TrimSpace(s)
	lower := strings.ToLower(s)
	for _, p := range []string{"https://orcid.org/", "http://orcid.org/", "orcid.org/"} {
		if strings.HasPrefix(lower, p) {
			s = s[len(p):]
			break
		}
	}
	s = strings.NewReplacer("-", "", " ", "").Replace(s)
	return strings.ToUpper(s)
}

// ValidateORCID valida forma y dígito de control ISO 7064 MOD 11-2.
func ValidateORCID(s string) bool {
	d := NormalizeORCID(s)
	if len(d) != 16 {
		return false
	}
	total := 0
	for i := 0; i < 15; i++ {
		c := d[i]
		if c < '0' || c > '9' {
			return false
		}
		total = (total + int(c-'0')) * 2
	}
	resto := total % 11
	control := (12 - resto) % 11
	esperado := byte('0' + control)
	if control == 10 {
		esperado = 'X'
	}
	return d[15] == esperado
}

// FormatORCID devuelve la forma con guiones XXXX-XXXX-XXXX-XXXX.
func FormatORCID(s string) (string, error) {
	if !ValidateORCID(s) {
		return "", fmt.Errorf("ORCID no válido: %q", s)
	}
	d := NormalizeORCID(s)
	return d[0:4] + "-" + d[4:8] + "-" + d[8:12] + "-" + d[12:16], nil
}
