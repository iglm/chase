package skills

// Índice semántico local de skills (Fase 1): BM25 léxico a 0 tokens
// sobre nombre+descripción+trigger. Solo las 1-3 relevantes cargan
// cuerpo, con tope; el resto del catálogo nunca infla el prompt.

import (
	"math"
	"sort"
	"strings"
	"unicode"
)

var stopwords = map[string]bool{
	"de": true, "la": true, "el": true, "en": true, "y": true, "a": true,
	"los": true, "las": true, "un": true, "una": true, "que": true, "con": true,
	"por": true, "para": true, "del": true, "se": true, "su": true, "al": true,
	"es": true, "lo": true, "como": true, "mas": true, "o": true, "sus": true,
	"the": true, "of": true, "and": true, "to": true, "in": true, "is": true,
	"for": true, "on": true, "with": true, "how": true, "what": true,
}

func tokenize(s string) []string {
	var out []string
	for _, w := range strings.FieldsFunc(norm(s), func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsDigit(r)
	}) {
		if len(w) >= 3 && !stopwords[w] {
			out = append(out, w)
		}
	}
	return out
}

// ScoredSkill is one BM25 hit.
type ScoredSkill struct {
	Skill Skill
	Score float64
}

// Search ranks skills by BM25 over name+description+trigger and
// returns at most limit hits (clamped to 1..3) above a relevance
// floor, so an unrelated message loads nothing.
func Search(skills []Skill, query string, limit int) []ScoredSkill {
	if limit < 1 {
		limit = 1
	}
	if limit > 3 {
		limit = 3
	}
	q := tokenize(query)
	if len(q) == 0 || len(skills) == 0 {
		return nil
	}
	docs := make([][]string, len(skills))
	df := map[string]int{}
	totalLen := 0
	for i, s := range skills {
		docs[i] = tokenize(s.Name + " " + s.Description + " " + s.Trigger)
		totalLen += len(docs[i])
		seen := map[string]bool{}
		for _, t := range docs[i] {
			if !seen[t] {
				df[t]++
				seen[t] = true
			}
		}
	}
	avgLen := float64(totalLen) / float64(len(skills))
	if avgLen == 0 {
		return nil
	}
	const k1, b = 1.2, 0.75
	var hits []ScoredSkill
	for i, doc := range docs {
		tf := map[string]int{}
		for _, t := range doc {
			tf[t]++
		}
		score := 0.0
		for _, term := range q {
			f := float64(tf[term])
			if f == 0 {
				continue
			}
			idf := math.Log(1 + (float64(len(skills))-float64(df[term])+0.5)/(float64(df[term])+0.5))
			score += idf * f * (k1 + 1) / (f + k1*(1-b+b*float64(len(doc))/avgLen))
		}
		// Exact trigger phrase is a strong signal on top of BM25.
		if Match([]Skill{skills[i]}, query) != nil {
			score += 2
		}
		if score >= 0.5 {
			hits = append(hits, ScoredSkill{Skill: skills[i], Score: score})
		}
	}
	sort.Slice(hits, func(i, j int) bool { return hits[i].Score > hits[j].Score })
	if len(hits) > limit {
		hits = hits[:limit]
	}
	return hits
}

// IndexCompact renders one short line per skill for the prompt:
// name plus a capped description, never the body.
func IndexCompact(skills []Skill, maxDescRunes int) string {
	if maxDescRunes <= 0 {
		maxDescRunes = 80
	}
	var b strings.Builder
	for _, s := range skills {
		b.WriteString("- " + s.Name)
		if s.Description != "" {
			d := []rune(s.Description)
			if len(d) > maxDescRunes {
				d = d[:maxDescRunes]
			}
			b.WriteString(": " + string(d))
		}
		b.WriteString("\n")
	}
	return strings.TrimSpace(b.String())
}

// BodiesOnDemand returns capped bodies only for the searched hits,
// ready to fence as evidence. Total cap protects the token budget.
func BodiesOnDemand(hits []ScoredSkill, perSkillChars, totalChars int) string {
	if perSkillChars <= 0 {
		perSkillChars = 1500
	}
	if totalChars <= 0 {
		totalChars = 3000
	}
	var b strings.Builder
	used := 0
	for _, h := range hits {
		body := h.Skill.BodyCapped(perSkillChars)
		if used+len([]rune(body)) > totalChars {
			break
		}
		used += len([]rune(body))
		b.WriteString("[skill:" + h.Skill.Name + "]\n" + body + "\n\n")
	}
	return strings.TrimSpace(b.String())
}
