package session

// Operaciones de los comandos /compact, /undo y /export
// (2026-12-20): deterministas, 0 tokens, sobre el mismo store.

import (
	"fmt"
	"strings"
)

// Compact pliega todos los turnos verbatim en el resumen
// extractivo (misma línea con procedencia que Record) y deja el
// hilo listo para seguir. Devuelve cuántos turnos plegó.
func (s *Store) Compact(id string) int {
	s.mu.Lock()
	defer s.mu.Unlock()
	plegados := 0
	s.mutateLocked(func() {
		sess := s.sessions[id]
		if sess == nil {
			return
		}
		for len(sess.Turns) > 0 {
			old := sess.Turns[0]
			sess.Turns = sess.Turns[1:]
			if old.ID == "" {
				continue
			}
			line := "• [fuente=" + old.ID + " rol=usuario fecha=" + old.At.Format("2006-01-02T15:04:05Z07:00") +
				" confianza=alta] " + trunc(old.User, 110) +
				" → [rol=asistente confianza=no-hecho] " + trunc(old.Assistant, 150)
			if sess.Summary != "" {
				sess.Summary += "\n"
			}
			sess.Summary += line
			sess.SummarySourceIDs = append(sess.SummarySourceIDs, old.ID)
			plegados++
		}
		for len([]rune(sess.Summary)) > MaxSummaryChars {
			_, rest, ok := strings.Cut(sess.Summary, "\n")
			if !ok {
				sess.Summary = ""
				sess.SummarySourceIDs = nil
				break
			}
			sess.Summary = rest
			if len(sess.SummarySourceIDs) > 0 {
				sess.SummarySourceIDs = sess.SummarySourceIDs[1:]
			}
		}
		sess.Updated = s.Now()
	})
	return plegados
}

// UndoLast quita el último turno registrado del hilo y lo
// devuelve (la acción reversible que /undo deshace). Sin turnos,
// ok=false: nada se finge deshecho.
func (s *Store) UndoLast(id string) (Turn, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	var out Turn
	ok := false
	s.mutateLocked(func() {
		sess := s.sessions[id]
		if sess == nil || len(sess.Turns) == 0 {
			return
		}
		out = sess.Turns[len(sess.Turns)-1]
		sess.Turns = sess.Turns[:len(sess.Turns)-1]
		sess.Updated = s.Now()
		ok = true
	})
	return out, ok
}

// ExportMarkdown renders the thread as Markdown for /export.
func (sess *Session) ExportMarkdown() string {
	if sess == nil {
		return "# Conversación con Chase\n\n(Sin hilo todavía.)\n"
	}
	var b strings.Builder
	fmt.Fprintf(&b, "# Conversación con Chase — %s\n\n", sess.ID)
	if sess.Summary != "" {
		b.WriteString("## Resumen compactado\n\n" + sess.Summary + "\n\n")
	}
	for _, t := range sess.Turns {
		fmt.Fprintf(&b, "## %s\n\n**Tú:** %s\n\n**Chase:** %s\n\n",
			t.At.Format("2006-01-02 15:04"), t.User, t.Assistant)
	}
	return b.String()
}
