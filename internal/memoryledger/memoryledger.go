// Package memoryledger cosecha MEIS (MIT), agentmemory (Apache-2.0) y
// obsidian-second-brain (MIT): memoria visible/editable, propuesta con
// aprobación, rollback y libreta de errores. Sin copiar código ajeno.
package memoryledger

import "fmt"

type Entry struct {
	ID, Text, Source string
	Approved         bool
}
type Ledger struct {
	Entries []Entry
	Errors  []string
	next    int
}

// Propose nunca aprueba sola: la persona decide.
func (l *Ledger) Propose(text, source string) string {
	l.next++
	id := fmt.Sprintf("mem-%d", l.next)
	l.Entries = append(l.Entries, Entry{ID: id, Text: text, Source: source})
	return id
}
func (l *Ledger) Approve(id string) bool {
	for i := range l.Entries {
		if l.Entries[i].ID == id {
			l.Entries[i].Approved = true
			return true
		}
	}
	return false
}

// Forget es el rollback/borrado visible por el usuario.
func (l *Ledger) Forget(id string) bool {
	for i := range l.Entries {
		if l.Entries[i].ID == id {
			l.Entries = append(l.Entries[:i], l.Entries[i+1:]...)
			return true
		}
	}
	return false
}
func (l *Ledger) RecordError(e string) { l.Errors = append(l.Errors, e) }
func (l *Ledger) Active() []Entry {
	var out []Entry
	for _, e := range l.Entries {
		if e.Approved {
			out = append(out, e)
		}
	}
	return out
}
