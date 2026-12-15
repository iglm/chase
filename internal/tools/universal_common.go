package tools

import (
	"errors"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"unicode"
)

const MaxUniversalInputRunes = 8000

var reNumberToken = regexp.MustCompile(`[-+]?\d+(?:[.,]\d+)*`)

// ParseFlexibleNumber soporta formato inglés (1,234.56) y colombiano/español (1.234,56).
func ParseFlexibleNumber(raw string) (float64, error) {
	s := strings.TrimSpace(raw)
	if s == "" {
		return 0, errors.New("número vacío")
	}
	s = strings.ReplaceAll(s, " ", "")
	s = strings.TrimPrefix(s, "$")

	hasComma := strings.Contains(s, ",")
	hasDot := strings.Contains(s, ".")

	switch {
	case hasComma && hasDot:
		lastComma := strings.LastIndex(s, ",")
		lastDot := strings.LastIndex(s, ".")
		if lastComma > lastDot {
			// Formato europeo/colombiano: 1.234,56
			s = strings.ReplaceAll(s, ".", "")
			s = strings.ReplaceAll(s, ",", ".")
		} else {
			// Formato anglosajón: 1,234.56
			s = strings.ReplaceAll(s, ",", "")
		}
	case hasComma && !hasDot:
		if strings.Count(s, ",") > 1 {
			s = strings.ReplaceAll(s, ",", "")
		} else {
			s = strings.ReplaceAll(s, ",", ".")
		}
	case hasDot && !hasComma:
		if strings.Count(s, ".") > 1 {
			// Múltiples puntos: 1.000.000 -> separador de miles
			s = strings.ReplaceAll(s, ".", "")
		}
	}

	v, err := strconv.ParseFloat(s, 64)
	if err != nil || math.IsNaN(v) || math.IsInf(v, 0) {
		return 0, fmt.Errorf("valor numérico inválido: %q", raw)
	}
	return v, nil
}

// ExtractNumbers extrae todos los números válidos de una cadena respetando formato ES/EN.
func ExtractNumbers(text string) []float64 {
	tokens := strings.FieldsFunc(text, func(r rune) bool {
		return r == ';' || r == '\n' || r == '\t' || r == '[' || r == ']' || r == '(' || r == ')'
	})
	var out []float64
	for _, tok := range tokens {
		if strings.Contains(tok, ", ") || strings.Count(tok, ",") >= 2 {
			sub := strings.Split(tok, ",")
			for _, p := range sub {
				if m := reNumberToken.FindString(p); m != "" {
					if v, err := ParseFlexibleNumber(m); err == nil {
						out = append(out, v)
					}
				}
			}
			continue
		}
		matches := reNumberToken.FindAllString(tok, -1)
		for _, m := range matches {
			if v, err := ParseFlexibleNumber(m); err == nil {
				out = append(out, v)
			}
		}
	}
	return out
}

func FormatFloatClean(v float64, decimals int) string {
	if math.IsNaN(v) || math.IsInf(v, 0) {
		return "indefinido"
	}
	if math.Abs(v) < 1e-12 {
		v = 0
	}
	s := strconv.FormatFloat(v, 'f', decimals, 64)
	if strings.Contains(s, ".") {
		s = strings.TrimRight(s, "0")
		s = strings.TrimRight(s, ".")
	}
	return s
}

func StripAccents(s string) string {
	var b strings.Builder
	b.Grow(len(s))
	replacer := strings.NewReplacer(
		"á", "a", "é", "e", "í", "i", "ó", "o", "ú", "u", "ü", "u", "ñ", "n",
		"Á", "A", "É", "E", "Í", "I", "Ó", "O", "Ú", "U", "Ü", "U", "Ñ", "N",
	)
	for _, r := range replacer.Replace(s) {
		if unicode.Is(unicode.Mn, r) {
			continue
		}
		b.WriteRune(r)
	}
	return b.String()
}

// ResolveSafePath garantiza que targetPath permanezca estrictamente dentro de allowedRoot sin escapes por symlinks.
func ResolveSafePath(allowedRoot, targetPath string) (string, error) {
	if strings.TrimSpace(allowedRoot) == "" {
		return "", errors.New("raíz permitida no configurada")
	}
	if strings.TrimSpace(targetPath) == "" {
		return "", errors.New("ruta vacía")
	}
	rootAbs, err := filepath.Abs(allowedRoot)
	if err != nil {
		return "", err
	}
	rootEval, err := filepath.EvalSymlinks(rootAbs)
	if err != nil {
		rootEval = rootAbs
	}

	var candidate string
	if filepath.IsAbs(targetPath) {
		candidate = filepath.Clean(targetPath)
	} else {
		candidate = filepath.Clean(filepath.Join(rootEval, targetPath))
	}

	candEval, err := filepath.EvalSymlinks(candidate)
	if err != nil {
		if !os.IsNotExist(err) {
			return "", err
		}
		candEval = candidate
	}

	rel, err := filepath.Rel(rootEval, candEval)
	if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return "", fmt.Errorf("acceso denegado: la ruta %q está fuera del directorio autorizado", targetPath)
	}
	return candEval, nil
}
