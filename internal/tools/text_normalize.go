package tools

import (
	"fmt"
	"regexp"
	"sort"
	"strings"
	"unicode"
)

var reNonSlug = regexp.MustCompile(`[^a-z0-9]+`)

func ToSlug(s string) string {
	clean := strings.ToLower(StripAccents(s))
	slug := reNonSlug.ReplaceAllString(clean, "-")
	return strings.Trim(slug, "-")
}

func splitIdentifierWords(s string) []string {
	clean := StripAccents(s)
	var words []string
	var cur strings.Builder
	runes := []rune(clean)
	for i, r := range runes {
		if !unicode.IsLetter(r) && !unicode.IsNumber(r) {
			if cur.Len() > 0 {
				words = append(words, strings.ToLower(cur.String()))
				cur.Reset()
			}
			continue
		}
		if i > 0 && unicode.IsUpper(r) && unicode.IsLower(runes[i-1]) && cur.Len() > 0 {
			words = append(words, strings.ToLower(cur.String()))
			cur.Reset()
		}
		cur.WriteRune(r)
	}
	if cur.Len() > 0 {
		words = append(words, strings.ToLower(cur.String()))
	}
	return words
}

func ConvertCaseStyle(s, targetStyle string) string {
	words := splitIdentifierWords(s)
	if len(words) == 0 {
		return ""
	}
	switch strings.ToLower(targetStyle) {
	case "snake", "snake_case":
		return strings.Join(words, "_")
	case "screaming", "screaming_snake_case":
		return strings.ToUpper(strings.Join(words, "_"))
	case "kebab", "kebab-case", "slug":
		return strings.Join(words, "-")
	case "pascal", "pascalcase":
		for i, w := range words {
			words[i] = strings.ToUpper(w[:1]) + w[1:]
		}
		return strings.Join(words, "")
	case "camel", "camelcase":
		for i := 1; i < len(words); i++ {
			words[i] = strings.ToUpper(words[i][:1]) + words[i][1:]
		}
		return strings.Join(words, "")
	case "title", "title case":
		for i, w := range words {
			words[i] = strings.ToUpper(w[:1]) + w[1:]
		}
		return strings.Join(words, " ")
	default:
		return strings.Join(words, " ")
	}
}

func DeduplicateAndSortLines(text string, doSort bool) ([]string, int) {
	lines := strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n")
	seen := make(map[string]bool)
	var out []string
	removed := 0
	for _, l := range lines {
		t := strings.TrimSpace(l)
		if t == "" {
			continue
		}
		if seen[t] {
			removed++
			continue
		}
		seen[t] = true
		out = append(out, t)
	}
	if doSort {
		sort.Strings(out)
	}
	return out, removed
}

func RunTextNormalize(input string) (string, bool) {
	low := strings.ToLower(strings.TrimSpace(input))

	if strings.Contains(low, "slug") {
		idx := strings.Index(input, ":")
		if idx == -1 || strings.TrimSpace(input[idx+1:]) == "" {
			return "Indica el texto después de ':' (ejemplo: convierte a slug: Informe Técnico 2026).", true
		}
		return "Resultado — Slug: " + ToSlug(input[idx+1:]), true
	}

	for _, style := range []string{"camelcase", "pascalcase", "snake_case", "kebab-case", "screaming_snake_case"} {
		if strings.Contains(low, style) {
			idx := strings.Index(input, ":")
			if idx == -1 || strings.TrimSpace(input[idx+1:]) == "" {
				return fmt.Sprintf("Indica el texto después de ':' (ejemplo: %s: hola mundo).", style), true
			}
			return fmt.Sprintf("Resultado (%s): %s", style, ConvertCaseStyle(input[idx+1:], style)), true
		}
	}

	if strings.Contains(low, "duplicados") && (strings.Contains(low, "quita") || strings.Contains(low, "elimina")) {
		idx := strings.Index(input, ":")
		if idx == -1 || strings.TrimSpace(input[idx+1:]) == "" {
			return "Pega las líneas después de ':'.", true
		}
		doSort := strings.Contains(low, "ordena")
		res, rem := DeduplicateAndSortLines(input[idx+1:], doSort)
		return fmt.Sprintf("Resultado — Líneas únicas: %d (duplicados eliminados: %d)\n%s", len(res), rem, strings.Join(res, "\n")), true
	}

	return "", false
}
