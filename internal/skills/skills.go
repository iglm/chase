// Package skills implements progressive-disclosure skills, the idea
// shared by Claude Code, OpenCode, OpenClaw and Hermes: a skill is a
// folder with SKILL.md (name + description frontmatter); at rest only
// the one-line index exists (~15 tokens per skill), and the body loads
// only when a message matches its trigger/description, capped to fit
// the same hard token budget. Reimplemented from scratch in Go;
// format inspired by the public SKILL.md convention, no code copied.
package skills

import "strings"

// Skill is one SKILL.md: index data always, body on demand.
type Skill struct {
	Name        string
	Description string
	Trigger     string // comma-separated phrases; defaults to name words
	Body        string
	Path        string
}

// Load reads <cerebro>/skills/*/SKILL.md. Missing dir = no skills.
// Folders carrying a plasmid.json manifest pass restriction first
// (plasmid.go); LoadWithReport also returns that report.
func Load(cerebro string) []Skill {
	skills, _ := LoadWithReport(cerebro)
	return skills
}

// Parse splits YAML-ish frontmatter (name/description/trigger) from body.
func Parse(doc, fallbackName, path string) Skill {
	s := Skill{Name: fallbackName, Path: path, Body: strings.TrimSpace(doc)}
	if !strings.HasPrefix(doc, "---") {
		return s
	}
	rest := doc[3:]
	end := strings.Index(rest, "\n---")
	if end < 0 {
		return s
	}
	for _, line := range strings.Split(rest[:end], "\n") {
		k, v, ok := strings.Cut(line, ":")
		if !ok {
			continue
		}
		v = strings.Trim(strings.TrimSpace(v), `"'`)
		switch strings.TrimSpace(k) {
		case "name":
			if v != "" {
				s.Name = v
			}
		case "description":
			s.Description = v
		case "trigger":
			s.Trigger = v
		}
	}
	s.Body = strings.TrimSpace(rest[end+4:])
	return s
}

// Index renders the cheap one-line-per-skill index.
func Index(skills []Skill) string {
	var b strings.Builder
	for _, s := range skills {
		b.WriteString("- " + s.Name)
		if s.Description != "" {
			b.WriteString(": " + s.Description)
		}
		b.WriteString("\n")
	}
	return strings.TrimSpace(b.String())
}

var fold = strings.NewReplacer("á", "a", "é", "e", "í", "i", "ó", "o", "ú", "u", "ñ", "n")

func norm(s string) string { return fold.Replace(strings.ToLower(s)) }

// Match returns the first skill whose trigger phrase appears in msg.
// Explicit "skill: <name>" always matches that skill.
func Match(skills []Skill, msg string) *Skill {
	low := norm(msg)
	if rest, ok := strings.CutPrefix(strings.TrimSpace(low), "skill:"); ok {
		name := strings.TrimSpace(rest)
		for i := range skills {
			if norm(skills[i].Name) == name {
				return &skills[i]
			}
		}
		return nil
	}
	for i := range skills {
		triggers := skills[i].Trigger
		if triggers == "" {
			triggers = strings.ReplaceAll(skills[i].Name, "-", " ")
		}
		for _, t := range strings.Split(triggers, ",") {
			t = norm(strings.TrimSpace(t))
			if t != "" && strings.Contains(low, t) {
				return &skills[i]
			}
		}
	}
	return nil
}

// BodyCapped returns the skill body truncated to maxChars runes.
func (s *Skill) BodyCapped(maxChars int) string {
	r := []rune(s.Body)
	if len(r) > maxChars {
		return string(r[:maxChars]) + "\n…[skill recortada por presupuesto]"
	}
	return s.Body
}
