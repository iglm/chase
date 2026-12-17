package tools

import (
	"bytes"
	"encoding/csv"
	"encoding/json"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"net/mail"
	"net/url"
	"regexp"
	"strings"
)

func offsetToLineCol(data []byte, offset int64) (line, col int) {
	line, col = 1, 1
	limit := int(offset)
	if limit > len(data) {
		limit = len(data)
	}
	for i := 0; i < limit; i++ {
		if data[i] == '\n' {
			line++
			col = 1
		} else {
			col++
		}
	}
	return line, col
}

// ValidateJSONStrict verifica sintaxis y claves duplicadas reportando línea y columna exacta.
func ValidateJSONStrict(raw string) error {
	data := []byte(raw)
	dec := json.NewDecoder(bytes.NewReader(data))
	if err := checkJSONTokens(dec); err != nil {
		var synErr *json.SyntaxError
		if errors.As(err, &synErr) {
			line, col := offsetToLineCol(data, synErr.Offset)
			return fmt.Errorf("error de sintaxis JSON en línea %d, columna %d: %s", line, col, synErr.Error())
		}
		return err
	}
	if dec.More() {
		return errors.New("contenido extra después del cierre del JSON raíz")
	}
	return nil
}

func checkJSONTokens(dec *json.Decoder) error {
	t, err := dec.Token()
	if err != nil {
		return err
	}
	delim, ok := t.(json.Delim)
	if !ok {
		return nil
	}
	switch delim {
	case '{':
		seenKeys := make(map[string]bool)
		for dec.More() {
			kTok, err := dec.Token()
			if err != nil {
				return err
			}
			key, ok := kTok.(string)
			if !ok {
				return errors.New("clave de objeto JSON no es cadena")
			}
			if seenKeys[key] {
				return fmt.Errorf("clave duplicada detectada en objeto JSON: %q", key)
			}
			seenKeys[key] = true
			if err := checkJSONTokens(dec); err != nil {
				return err
			}
		}
		_, err := dec.Token()
		return err
	case '[':
		for dec.More() {
			if err := checkJSONTokens(dec); err != nil {
				return err
			}
		}
		_, err := dec.Token()
		return err
	}
	return nil
}

func ValidateLuhn(number string) bool {
	digits := strings.ReplaceAll(strings.ReplaceAll(strings.TrimSpace(number), " ", ""), "-", "")
	if len(digits) < 2 {
		return false
	}
	sum := 0
	alt := false
	for i := len(digits) - 1; i >= 0; i-- {
		c := digits[i]
		if c < '0' || c > '9' {
			return false
		}
		d := int(c - '0')
		if alt {
			d *= 2
			if d > 9 {
				d -= 9
			}
		}
		sum += d
		alt = !alt
	}
	return sum%10 == 0
}

func ValidateISBN(raw string) (bool, string) {
	clean := strings.ToUpper(strings.ReplaceAll(strings.ReplaceAll(strings.TrimSpace(raw), "-", ""), " ", ""))
	switch len(clean) {
	case 10:
		sum := 0
		for i := 0; i < 10; i++ {
			var val int
			if i == 9 && clean[i] == 'X' {
				val = 10
			} else if clean[i] >= '0' && clean[i] <= '9' {
				val = int(clean[i] - '0')
			} else {
				return false, "ISBN-10"
			}
			sum += val * (10 - i)
		}
		return sum%11 == 0, "ISBN-10"
	case 13:
		sum := 0
		for i := 0; i < 13; i++ {
			if clean[i] < '0' || clean[i] > '9' {
				return false, "ISBN-13"
			}
			d := int(clean[i] - '0')
			if i%2 == 0 {
				sum += d
			} else {
				sum += d * 3
			}
		}
		return sum%10 == 0, "ISBN-13"
	default:
		return false, "longitud inválida"
	}
}

func ValidateXMLBalanced(raw string) error {
	dec := xml.NewDecoder(strings.NewReader(raw))
	for {
		_, err := dec.Token()
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return err
		}
	}
}

func ValidateCSVConsistency(raw string, comma rune) (rows int, cols int, err error) {
	r := csv.NewReader(strings.NewReader(raw))
	r.Comma = comma
	records, err := r.ReadAll()
	if err != nil {
		return 0, 0, err
	}
	if len(records) == 0 {
		return 0, 0, errors.New("CSV vacío")
	}
	return len(records), len(records[0]), nil
}

func RunFormatValidator(input string) (string, bool) {
	low := strings.ToLower(strings.TrimSpace(input))
	if !strings.Contains(low, "valida") && !strings.Contains(low, "verifica") && !strings.Contains(low, "linter") {
		return "", false
	}

	if strings.Contains(low, "isbn") {
		re := regexp.MustCompile(`[0-9Xx\-]{10,17}`)
		cand := re.FindString(input)
		if cand == "" {
			return "Indica el código ISBN a verificar.", true
		}
		ok, kind := ValidateISBN(cand)
		if ok {
			return fmt.Sprintf("Resultado — VÁLIDO: %s cumple el dígito de verificación (%s).", cand, kind), true
		}
		return fmt.Sprintf("Resultado — INVÁLIDO: %s no supera la verificación (%s).", cand, kind), true
	}

	if strings.Contains(low, "luhn") || strings.Contains(low, "tarjeta") || strings.Contains(low, "imei") {
		re := regexp.MustCompile(`[\d\- ]{12,24}`)
		cand := strings.TrimSpace(re.FindString(input))
		if cand == "" {
			return "Indica el número a verificar por algoritmo de Luhn.", true
		}
		if ValidateLuhn(cand) {
			return fmt.Sprintf("Resultado — VÁLIDO: %s cumple el algoritmo de Luhn.", cand), true
		}
		return fmt.Sprintf("Resultado — INVÁLIDO: %s falla el dígito de control de Luhn.", cand), true
	}

	if strings.Contains(low, "json") {
		idx := strings.Index(input, ":")
		if idx == -1 {
			return "Pega el JSON después de ':'.", true
		}
		if err := ValidateJSONStrict(strings.TrimSpace(input[idx+1:])); err != nil {
			return "Resultado — JSON INVÁLIDO: " + err.Error(), true
		}
		return "Resultado — JSON VÁLIDO: sintaxis correcta y sin claves duplicadas.", true
	}

	if strings.Contains(low, "csv") {
		idx := strings.Index(input, ":")
		if idx == -1 {
			return "Pega el CSV después de ':'.", true
		}
		rows, cols, err := ValidateCSVConsistency(strings.TrimSpace(input[idx+1:]), ',')
		if err != nil {
			return "Resultado — CSV INVÁLIDO: " + err.Error(), true
		}
		return fmt.Sprintf("Resultado — CSV VÁLIDO: %d filas × %d columnas consistentes.", rows, cols), true
	}

	if strings.Contains(low, "xml") {
		idx := strings.Index(input, ":")
		if idx == -1 {
			return "Pega el XML después de ':'.", true
		}
		if err := ValidateXMLBalanced(strings.TrimSpace(input[idx+1:])); err != nil {
			return "Resultado — XML INVÁLIDO: " + err.Error(), true
		}
		return "Resultado — XML VÁLIDO: etiquetas bien formadas y balanceadas.", true
	}

	if strings.Contains(low, "correo") || strings.Contains(low, "email") {
		emails := reEmail.FindAllString(input, -1)
		if len(emails) == 0 {
			return "No encontré una dirección de correo para validar.", true
		}
		addr, err := mail.ParseAddress(emails[0])
		if err != nil {
			return fmt.Sprintf("Resultado — Correo INVÁLIDO (%s): %s", emails[0], err.Error()), true
		}
		return fmt.Sprintf("Resultado — Correo VÁLIDO (RFC 5322): %s", addr.Address), true
	}

	if strings.Contains(low, "url") {
		urls := reURL.FindAllString(input, -1)
		for i := range urls { urls[i] = TrimURLPunctuation(urls[i]) }
		if len(urls) == 0 {
			return "No encontré una URL con esquema http/https para validar.", true
		}
		u, err := url.ParseRequestURI(urls[0])
		if err != nil || u.Host == "" {
			return fmt.Sprintf("Resultado — URL INVÁLIDA: %s", urls[0]), true
		}
		return fmt.Sprintf("Resultado — URL VÁLIDA: esquema=%s | host=%s | ruta=%s", u.Scheme, u.Host, u.Path), true
	}

	return "", false
}
