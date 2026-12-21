// Paquete formato: capacidad 90. Teléfonos de Colombia y formato
// es-CO de pesos, números y fechas, sin dependencias.
// Alcance declarado: móviles CO (3xx), fijos con indicativo 60x;
// no es libphonenumber mundial.
package formato

import (
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"
)

// TelefonoCO normalizado.
type TelefonoCO struct {
	E164     string // +573001234567
	Nacional string // 3001234567
	EsMovil  bool
}

// NormalizarTelefonoCO acepta "300 123 4567", "+57 3001234567", "573001234567",
// fijos "601 743 0000" / "+57 6017430000". Rechaza otros países y largos.
func NormalizarTelefonoCO(entrada string) (TelefonoCO, error) {
	s := strings.Map(func(r rune) rune {
		if r >= '0' && r <= '9' || r == '+' {
			return r
		}
		return -1
	}, entrada)
	if strings.HasPrefix(s, "+") {
		if !strings.HasPrefix(s, "+57") {
			return TelefonoCO{}, fmt.Errorf("formato: solo números de Colombia (+57), no %q", entrada)
		}
		s = s[3:]
	} else if len(s) == 12 && strings.HasPrefix(s, "57") {
		s = s[2:]
	}
	if len(s) != 10 {
		return TelefonoCO{}, fmt.Errorf("formato: número CO debe tener 10 dígitos, tiene %d (%q)", len(s), entrada)
	}
	esMovil := s[0] == '3'
	esFijo := strings.HasPrefix(s, "60")
	if !esMovil && !esFijo {
		return TelefonoCO{}, fmt.Errorf("formato: no parece móvil (3xx) ni fijo (60x) de Colombia: %q", entrada)
	}
	return TelefonoCO{E164: "+57" + s, Nacional: s, EsMovil: esMovil}, nil
}

// FormatearTelefonoCO: "+57 300 123 4567" (móvil) o "+57 601 743 0000" (fijo).
func FormatearTelefonoCO(entrada string) (string, error) {
	t, err := NormalizarTelefonoCO(entrada)
	if err != nil {
		return "", err
	}
	n := t.Nacional
	return fmt.Sprintf("+57 %s %s %s", n[:3], n[3:6], n[6:]), nil
}

// EnlaceWhatsApp construye https://wa.me/57... con texto opcional codificado.
func EnlaceWhatsApp(entrada, texto string) (string, error) {
	t, err := NormalizarTelefonoCO(entrada)
	if err != nil {
		return "", err
	}
	if !t.EsMovil {
		return "", fmt.Errorf("formato: WhatsApp requiere móvil, no fijo")
	}
	u := "https://wa.me/57" + t.Nacional
	if texto != "" {
		u += "?text=" + codificarURL(texto)
	}
	return u, nil
}

func codificarURL(s string) string {
	var b strings.Builder
	for _, c := range []byte(s) {
		if c >= 'A' && c <= 'Z' || c >= 'a' && c <= 'z' || c >= '0' && c <= '9' || c == '-' || c == '_' || c == '.' || c == '~' {
			b.WriteByte(c)
		} else {
			fmt.Fprintf(&b, "%%%02X", c)
		}
	}
	return b.String()
}

// NumeroES formatea con miles '.' y decimales ',' (es-CO): 1.234.567,89.
func NumeroES(valor float64, decimales int) string {
	negativo := valor < 0
	valor = math.Abs(valor)
	texto := strconv.FormatFloat(valor, 'f', decimales, 64)
	entero, fraccion := texto, ""
	if i := strings.Index(texto, "."); i >= 0 {
		entero, fraccion = texto[:i], texto[i+1:]
	}
	var grupos []string
	for len(entero) > 3 {
		grupos = append([]string{entero[len(entero)-3:]}, grupos...)
		entero = entero[:len(entero)-3]
	}
	grupos = append([]string{entero}, grupos...)
	out := strings.Join(grupos, ".")
	if decimales > 0 {
		out += "," + fraccion
	}
	if negativo {
		out = "-" + out
	}
	return out
}

// Pesos formatea COP: "$ 1.234.567" (sin decimales si es entero; con
// centavos ",50" si los hay). Negativos: "-$ 1.234".
func Pesos(valor float64) string {
	centavos := math.Round(math.Abs(valor)*100) / 100
	decimales := 0
	if centavos != math.Trunc(centavos) {
		decimales = 2
	}
	if valor < 0 {
		return "-$ " + NumeroES(math.Abs(valor), decimales)
	}
	return "$ " + NumeroES(valor, decimales)
}

// ParsearPesos lee "$ 1.234.567,89", "1234567", "1.234.567" (miles es-CO)
// y "1234.56" (decimal anglo si no hay coma y un solo punto con !=3 dígitos).
func ParsearPesos(texto string) (float64, error) {
	s := strings.TrimSpace(strings.ReplaceAll(texto, "$", ""))
	s = strings.ReplaceAll(s, " ", "")
	s = strings.TrimSuffix(strings.ToUpper(s), "COP")
	if s == "" {
		return 0, fmt.Errorf("formato: monto vacío")
	}
	if strings.Contains(s, ",") {
		s = strings.ReplaceAll(s, ".", "")
		s = strings.Replace(s, ",", ".", 1)
	} else if strings.Count(s, ".") > 1 {
		s = strings.ReplaceAll(s, ".", "")
	} else if i := strings.Index(s, "."); i >= 0 && len(s)-i-1 == 3 {
		s = strings.ReplaceAll(s, ".", "") // 1.234 = mil doscientos...
	}
	v, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return 0, fmt.Errorf("formato: monto no válido %q", texto)
	}
	return v, nil
}

var meses = []string{"enero", "febrero", "marzo", "abril", "mayo", "junio",
	"julio", "agosto", "septiembre", "octubre", "noviembre", "diciembre"}
var diasSemana = []string{"domingo", "lunes", "martes", "miércoles", "jueves", "viernes", "sábado"}

// FechaLarga: "sábado, 20 de diciembre de 2026".
func FechaLarga(t time.Time) string {
	return fmt.Sprintf("%s, %d de %s de %d", diasSemana[int(t.Weekday())], t.Day(), meses[int(t.Month())-1], t.Year())
}

// FechaCorta: "20/12/2026" (dd/mm/aaaa, uso CO).
func FechaCorta(t time.Time) string {
	return t.Format("02/01/2006")
}

// Hora12: "2:30 p. m.".
func Hora12(t time.Time) string {
	h := t.Hour()
	sufijo := "a. m."
	if h >= 12 {
		sufijo = "p. m."
	}
	h12 := h % 12
	if h12 == 0 {
		h12 = 12
	}
	return fmt.Sprintf("%d:%02d %s", h12, t.Minute(), sufijo)
}

// ParsearFechaCO acepta dd/mm/aaaa, dd-mm-aaaa y aaaa-mm-dd.
func ParsearFechaCO(texto string) (time.Time, error) {
	s := strings.TrimSpace(texto)
	for _, layout := range []string{"02/01/2006", "2/1/2006", "02-01-2006", "2006-01-02"} {
		if t, err := time.ParseInLocation(layout, s, time.Local); err == nil {
			return t, nil
		}
	}
	return time.Time{}, fmt.Errorf("formato: fecha no válida %q (dd/mm/aaaa)", texto)
}

// PorcentajeES: "12,5 %".
func PorcentajeES(fraccion float64, decimales int) string {
	return NumeroES(fraccion*100, decimales) + " %"
}
