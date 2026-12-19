package session

import (
	"sort"
	"strings"
	"time"
)

type SearchHit struct {
	SessionID, TurnID, User, Assistant string
	At                                 time.Time
	Score                              int
}

func foldS(s string) string {
	r := strings.NewReplacer("á", "a", "é", "e", "í", "i", "ó", "o", "ú", "u", "ñ", "n")
	return r.Replace(strings.ToLower(s))
}

// Search busca en sesiones persistidas (memoria de sesiones buscable, cosecha Hermes):
// evidencia con procedencia, nunca respuesta por sí misma. El modelo decide y sintetiza.
func (s *Store) Search(query string, limit int) []SearchHit {
	if s == nil || strings.TrimSpace(query) == "" {
		return nil
	}
	if limit <= 0 || limit > 20 {
		limit = 8
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.reloadLocked()
	terms := strings.Fields(foldS(query))
	var hits []SearchHit
	for _, sess := range s.sessions {
		for _, t := range sess.Turns {
			hay := foldS(t.User + " " + t.Assistant + " " + sess.Summary)
			score := 0
			for _, term := range terms {
				if len(term) > 2 && strings.Contains(hay, term) {
					score++
				}
			}
			if score > 0 {
				hits = append(hits, SearchHit{sess.ID, t.ID, trunc(t.User, 240), trunc(t.Assistant, 240), t.At, score})
			}
		}
	}
	sort.Slice(hits, func(i, j int) bool {
		if hits[i].Score != hits[j].Score {
			return hits[i].Score > hits[j].Score
		}
		return hits[i].At.After(hits[j].At)
	})
	if len(hits) > limit {
		hits = hits[:limit]
	}
	return hits
}
