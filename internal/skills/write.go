package skills

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

var slugRe = regexp.MustCompile(`[^a-z0-9-]+`)

func Slug(name string) string {
	s := slugRe.ReplaceAllString(norm(strings.TrimSpace(name)), "-")
	return strings.Trim(s, "-")
}

// Write crea o refina una skill reutilizable en <cerebro>/skills/<slug>/SKILL.md.
// Refinar conserva el cuerpo anterior y añade la mejora fechada por el llamador en el cuerpo.
func Write(cerebro, name, description, trigger, body string) (Skill, error) {
	slug := Slug(name)
	if cerebro == "" || slug == "" || strings.TrimSpace(body) == "" {
		return Skill{}, fmt.Errorf("cerebro, nombre y cuerpo son obligatorios")
	}
	dir := filepath.Join(cerebro, "skills", slug)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return Skill{}, err
	}
	path := filepath.Join(dir, "SKILL.md")
	prev := ""
	if b, err := os.ReadFile(path); err == nil {
		prev = Parse(string(b), slug, path).Body
	}
	full := strings.TrimSpace(body)
	if prev != "" && !strings.Contains(prev, full) {
		full = prev + "\n\n## Refinamiento\n" + full
	}
	doc := "---\nname: " + slug + "\ndescription: " + strings.TrimSpace(description) + "\ntrigger: " + strings.TrimSpace(trigger) + "\n---\n\n" + full + "\n"
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, []byte(doc), 0600); err != nil {
		return Skill{}, err
	}
	if err := os.Rename(tmp, path); err != nil {
		return Skill{}, err
	}
	return Parse(doc, slug, path), nil
}
