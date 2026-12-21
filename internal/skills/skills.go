// Package skills implements progressive-disclosure skills, the idea
// shared by Claude Code, OpenCode, OpenClaw and Hermes: a skill is a
// folder with SKILL.md (name + description frontmatter); at rest only
// the one-line index exists (~15 tokens per skill), and the body loads
// only when a message matches its trigger/description, capped to fit
// the same hard token budget. Reimplemented from scratch in Go;
// format inspired by the public SKILL.md convention, no code copied.
package skills

import (
	"io"
	"os"
	"strings"
	"sync"
)

// Skill is one SKILL.md: index data always, body on demand.
// Since 0.38 Load keeps only the frontmatter resident (Body="");
// the body is read from Path the first time BodyCapped needs it
// and can be dropped again by hibernation (Body="").
type Skill struct {
	Name        string
	Description string
	Trigger     string // comma-separated phrases; defaults to name words
	Body        string // eager body (Parse); lazy skills keep it ""
	Path        string
	// cache holds the lazily loaded body behind a mutex: clones
	// share the Skills backing array, so parallel chats matching
	// the same skill (and idle hibernation dropping it) must not
	// race on a plain string field. Copies of Skill share it.
	cache *skillBodyCache
}

type skillBodyCache struct {
	mu   sync.Mutex
	body string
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
	s := Skill{Name: fallbackName, Path: path, Body: strings.TrimSpace(doc), cache: &skillBodyCache{}}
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
	// Clone the frontmatter fields: they are substrings of doc,
	// and a substring retains the whole file backing array. With
	// lazy bodies (ParseIndex) that would keep every SKILL.md
	// resident through its one-line description — measured
	// +2.2 MiB PSS with 200 skills before this clone.
	s.Name = strings.Clone(s.Name)
	s.Description = strings.Clone(s.Description)
	s.Trigger = strings.Clone(s.Trigger)
	return s
}

// ParseIndex is Parse without retaining the body: only the
// frontmatter (name/description/trigger) stays resident. A skill
// without frontmatter keeps no body either; BodyCapped re-reads
// the file on demand.
func ParseIndex(doc, fallbackName, path string) Skill {
	s := Parse(doc, fallbackName, path)
	s.Body = ""
	return s
}

// maxSkillFileBytes caps one SKILL.md read on demand.
const maxSkillFileBytes = 256 << 10

// body returns the eager Body, or the lazily loaded one, reading
// Path (capped) on first use. Safe for concurrent clones.
func (s *Skill) body() string {
	if s.Body != "" {
		return s.Body
	}
	if s.cache == nil || s.Path == "" {
		return ""
	}
	s.cache.mu.Lock()
	defer s.cache.mu.Unlock()
	if s.cache.body != "" {
		return s.cache.body
	}
	f, err := os.Open(s.Path)
	if err != nil {
		return ""
	}
	defer f.Close()
	b, err := io.ReadAll(io.LimitReader(f, maxSkillFileBytes))
	if err != nil {
		return ""
	}
	s.cache.body = Parse(string(b), s.Name, s.Path).Body
	return s.cache.body
}

// DropBody releases a lazily loaded body (idle hibernation); the
// canonical text stays in the SKILL.md on disk. Reports whether a
// resident body was actually dropped.
func (s *Skill) DropBody() bool {
	if s.cache == nil {
		return false
	}
	s.cache.mu.Lock()
	defer s.cache.mu.Unlock()
	had := s.cache.body != ""
	s.cache.body = ""
	return had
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

// BodyCapped returns the skill body truncated to maxChars runes,
// loading it from disk on first use (lazy since 0.38).
func (s *Skill) BodyCapped(maxChars int) string {
	body := s.body()
	if maxChars <= 0 {
		return body
	}
	// Head-only cap (the steps live at the start), scanned
	// without materialising []rune of the whole body.
	count := 0
	for i := range body {
		if count == maxChars {
			return body[:i] + "\n…[skill recortada por presupuesto]"
		}
		count++
	}
	return body
}
