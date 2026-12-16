package updater

import (
	"context"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// Improvements arma el informe pequeño de mejoras de una release a
// partir de sus notas (el cuerpo que devuelve la API de GitHub o el
// documento docs/version-X.Y.Z.md). Lucas lo pidió así: al
// actualizar, Chase muestra qué cosas se actualizaron, no solo el
// número de versión. Determinista, 0 tokens de modelo: título +
// viñetas limpias de Markdown, con tope para que sea un informe
// pequeño y no un muro. Devuelve "" si no hay notas aprovechables.
func Improvements(rel Release) string {
	return summarizeNotes(rel.Tag, rel.Notes)
}

// FetchImprovements arma el informe con red: primero el documento
// de versión del propio tag (docs/version-X.Y.Z.md en
// raw.githubusercontent.com), que trae las mejoras reales de esa
// versión, y solo si no existe o falla, las notas de la release
// (que pueden ser texto genérico o venir vacías si Check cayó al
// fallback sin API por un 403 de GitHub). Si todo falla devuelve
// "" y la actualización sigue igual: el informe nunca bloquea.
func FetchImprovements(ctx context.Context, rel Release) string {
	if raw := versionDocURL(rel); raw != "" && validateURL(raw) == nil {
		ctx, cancel := context.WithTimeout(ctx, checkTimeout)
		var buf strings.Builder
		_, err := get(ctx, client(30*time.Second), raw, "notas de la versión", 256<<10, &buf)
		cancel()
		if err == nil {
			if s := summarizeNotes(rel.Tag, buf.String()); s != "" {
				return s
			}
		}
	}
	return Improvements(rel)
}

// versionDocURL deriva la URL raw del documento de versión desde la
// URL pública de la release:
// https://github.com/iglm/chase/releases/tag/v0.19.2 ->
// https://raw.githubusercontent.com/iglm/chase/v0.19.2/docs/version-0.19.2.md
// Cualquier otra forma devuelve "" (tests, espejos: sin inventar).
func versionDocURL(rel Release) string {
	u, err := url.Parse(strings.TrimSpace(rel.URL))
	if err != nil || u.Host != "github.com" || rel.Version == "" {
		return ""
	}
	parts := strings.Split(strings.Trim(u.Path, "/"), "/")
	if len(parts) != 5 || parts[2] != "releases" || parts[3] != "tag" {
		return ""
	}
	tag := parts[4]
	if tag == "" {
		tag = rel.Tag
	}
	return "https://raw.githubusercontent.com/" + parts[0] + "/" + parts[1] +
		"/" + tag + "/docs/version-" + rel.Version + ".md"
}

var (
	mdLink     = regexp.MustCompile(`\[([^\]]+)\]\([^)]*\)`)
	mdBold     = regexp.MustCompile(`\*\*([^*]+)\*\*`)
	mdCode     = regexp.MustCompile("`([^`]+)`")
	mdSpaces   = regexp.MustCompile(`\s+`)
	mdOnlyLink = regexp.MustCompile(`^\[[^\]]+\]\([^)]*\)$`)
)

func cleanMD(s string) string {
	s = mdLink.ReplaceAllString(s, "$1")
	s = mdBold.ReplaceAllString(s, "$1")
	s = mdCode.ReplaceAllString(s, "$1")
	s = strings.ReplaceAll(s, "*", "")
	return strings.TrimSpace(mdSpaces.ReplaceAllString(s, " "))
}

func truncateRunes(s string, max int) string {
	r := []rune(s)
	if len(r) <= max {
		return s
	}
	return strings.TrimSpace(string(r[:max-1])) + "…"
}

const (
	maxImprovementBullets = 8
	maxBulletRunes        = 180
)

func summarizeNotes(tag, notes string) string {
	notes = strings.TrimSpace(notes)
	if notes == "" {
		return ""
	}
	var title string
	var bullets []string
	var para []string
	section := ""
	lines := strings.Split(notes, "\n")
	for i := 0; i < len(lines); i++ {
		line := strings.TrimSpace(lines[i])
		if line == "" {
			continue
		}
		if strings.HasPrefix(line, "# ") && title == "" {
			title = cleanMD(strings.TrimPrefix(line, "# "))
			continue
		}
		if strings.HasPrefix(line, "## ") {
			section = strings.ToLower(cleanMD(strings.TrimPrefix(line, "## ")))
			continue
		}
		if strings.HasPrefix(line, "#") {
			continue
		}
		// Ruido de cabecera de los docs de versión.
		if strings.HasPrefix(line, "Autor:") || strings.HasPrefix(line, "Author:") ||
			strings.Contains(line, "· [English]") || strings.Contains(line, "· [Español]") ||
			mdOnlyLink.MatchString(line) {
			continue
		}
		if strings.HasPrefix(line, "- ") || strings.HasPrefix(line, "* ") || strings.HasPrefix(line, "• ") {
			// Las secciones de pruebas/pendientes no son mejoras.
			if strings.Contains(section, "prueba") || strings.Contains(section, "pendiente") ||
				strings.Contains(section, "test") || strings.Contains(section, "pending") {
				continue
			}
			b := cleanMD(line[2:])
			// Continuaciones indentadas de la misma viñeta.
			for i+1 < len(lines) {
				next := lines[i+1]
				trimmed := strings.TrimSpace(next)
				if trimmed == "" || strings.HasPrefix(trimmed, "- ") ||
					strings.HasPrefix(trimmed, "#") || !strings.HasPrefix(next, " ") {
					break
				}
				b += " " + cleanMD(trimmed)
				i++
			}
			if b != "" {
				bullets = append(bullets, truncateRunes(b, maxBulletRunes))
			}
			continue
		}
		if len(bullets) == 0 && len(para) < 4 {
			para = append(para, cleanMD(line))
		}
	}
	var b strings.Builder
	b.WriteString("Informe de mejoras")
	if tag != "" {
		b.WriteString(" de " + tag)
	}
	b.WriteString(" 🐶:")
	if title != "" {
		b.WriteString("\n" + truncateRunes(title, maxBulletRunes))
	}
	if len(bullets) > 0 {
		shown := bullets
		if len(shown) > maxImprovementBullets {
			shown = shown[:maxImprovementBullets]
		}
		for _, item := range shown {
			b.WriteString("\n• " + item)
		}
		if len(bullets) > len(shown) {
			b.WriteString("\n• …y " + strconv.Itoa(len(bullets)-len(shown)) + " mejoras más en las notas de la release.")
		}
		return b.String()
	}
	if len(para) > 0 {
		b.WriteString("\n• " + truncateRunes(strings.Join(para, " "), 320))
		return b.String()
	}
	if title != "" {
		return b.String()
	}
	return ""
}
