// Package session gives Chase a short conversation thread without
// the token burn of full history. Per chat it keeps the last few
// turns verbatim (capped), folds older turns into a deterministic
// extractive summary (0 model tokens), and remembers references
// (last link, last topic) so "y eso?", "ese enlace" or "resúmelo"
// resolve against the thread instead of starting from zero.
//
// Bounds everywhere: max turns, max chars per turn, max summary,
// max sessions, TTL. Persisted as one JSON file with 0600 next to
// the ledger; never in the cerebro (conversation is not memory).
package session

import (
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"
)

const (
	MaxTurnsVerbatim = 6
	MaxTurnChars     = 500
	MaxSummaryChars  = 1200
	MaxContextChars  = 2400 // ~600 tokens worst case, usually far less
	MaxSessions      = 50
	TTL              = 48 * time.Hour
)

// Turn is one exchange, already truncated.
type Turn struct {
	User      string    `json:"user"`
	Assistant string    `json:"assistant"`
	Route     string    `json:"route,omitempty"`
	At        time.Time `json:"at"`
}

// Session is one chat's thread.
type Session struct {
	ID        string    `json:"id"`
	Summary   string    `json:"summary,omitempty"`
	Turns     []Turn    `json:"turns,omitempty"`
	LastURL   string    `json:"last_url,omitempty"`
	LastTopic string    `json:"last_topic,omitempty"`
	Updated   time.Time `json:"updated"`
}

// Store persists sessions to one JSON file ("" = memory only).
type Store struct {
	mu       sync.Mutex
	path     string
	sessions map[string]*Session
	Now      func() time.Time
}

func New(path string) *Store {
	s := &Store{path: path, sessions: map[string]*Session{}, Now: time.Now}
	if path != "" {
		if data, err := os.ReadFile(path); err == nil {
			var list []*Session
			if json.Unmarshal(data, &list) == nil {
				for _, sess := range list {
					s.sessions[sess.ID] = sess
				}
			}
		}
	}
	return s
}

func trunc(s string, n int) string {
	s = strings.Join(strings.Fields(s), " ")
	r := []rune(s)
	if len(r) <= n {
		return s
	}
	return strings.TrimSpace(string(r[:n])) + "…"
}

var reURL = regexp.MustCompile(`https?://[^\s<>"')\]]+`)

// Record appends one exchange and compacts deterministically:
// turns beyond MaxTurnsVerbatim fold into the summary as one
// extractive line each (first chunk of user + assistant), so the
// thread survives without ever paying a model to summarize.
func (s *Store) Record(id, user, assistant, route string) {
	if id == "" {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	now := s.Now()
	sess := s.sessions[id]
	if sess == nil {
		sess = &Session{ID: id}
		s.sessions[id] = sess
	}
	sess.Turns = append(sess.Turns, Turn{
		User: trunc(user, MaxTurnChars), Assistant: trunc(assistant, MaxTurnChars),
		Route: route, At: now,
	})
	if u := reURL.FindString(user + " " + assistant); u != "" {
		sess.LastURL = strings.TrimRight(u, ".,;")
	}
	if len([]rune(user)) >= 12 {
		sess.LastTopic = trunc(user, 140)
	}
	for len(sess.Turns) > MaxTurnsVerbatim {
		old := sess.Turns[0]
		sess.Turns = sess.Turns[1:]
		line := "• " + trunc(old.User, 110) + " → " + trunc(old.Assistant, 150)
		if sess.Summary != "" {
			sess.Summary += "\n"
		}
		sess.Summary += line
		if len([]rune(sess.Summary)) > MaxSummaryChars {
			r := []rune(sess.Summary)
			sess.Summary = "…" + string(r[len(r)-MaxSummaryChars:])
		}
	}
	sess.Updated = now
	s.pruneLocked(now)
	s.saveLocked()
}

func (s *Store) pruneLocked(now time.Time) {
	for id, sess := range s.sessions {
		if now.Sub(sess.Updated) > TTL {
			delete(s.sessions, id)
		}
	}
	if len(s.sessions) > MaxSessions {
		var all []*Session
		for _, sess := range s.sessions {
			all = append(all, sess)
		}
		sort.Slice(all, func(i, j int) bool { return all[i].Updated.Before(all[j].Updated) })
		for _, sess := range all[:len(all)-MaxSessions] {
			delete(s.sessions, sess.ID)
		}
	}
}

func (s *Store) saveLocked() {
	if s.path == "" {
		return
	}
	var list []*Session
	for _, sess := range s.sessions {
		list = append(list, sess)
	}
	sort.Slice(list, func(i, j int) bool { return list[i].ID < list[j].ID })
	data, err := json.Marshal(list)
	if err != nil {
		return
	}
	_ = os.MkdirAll(filepath.Dir(s.path), 0o700)
	tmp := s.path + ".tmp"
	if os.WriteFile(tmp, data, 0o600) == nil {
		_ = os.Rename(tmp, s.path)
	}
}

// Get returns a copy of the session (nil if none/expired).
func (s *Store) Get(id string) *Session {
	if id == "" {
		return nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	sess := s.sessions[id]
	if sess == nil || s.Now().Sub(sess.Updated) > TTL {
		return nil
	}
	cp := *sess
	cp.Turns = append([]Turn(nil), sess.Turns...)
	return &cp
}

// Clear forgets one thread ("nuevo hilo").
func (s *Store) Clear(id string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.sessions, id)
	s.saveLocked()
}

// Context renders the compact thread block for the prompt: summary
// first, then the last turns, hard-capped. Empty when no thread.
func (sess *Session) Context() string {
	if sess == nil || (sess.Summary == "" && len(sess.Turns) == 0) {
		return ""
	}
	var b strings.Builder
	b.WriteString("Hilo de esta conversación (contexto corto, úsalo para referencias como «eso», «ese enlace», «resúmelo»):\n")
	if sess.Summary != "" {
		b.WriteString("Resumen de lo anterior:\n" + sess.Summary + "\n")
	}
	for _, t := range sess.Turns {
		b.WriteString("Usuario: " + t.User + "\nChase: " + t.Assistant + "\n")
	}
	if sess.LastURL != "" {
		b.WriteString("Último enlace del hilo: " + sess.LastURL + "\n")
	}
	out := b.String()
	if len([]rune(out)) > MaxContextChars {
		r := []rune(out)
		out = string(r[:MaxContextChars]) + "…\n"
	}
	return out
}

// Describe is the deterministic "¿de qué hablamos?" answer (0 tokens).
func (sess *Session) Describe() string {
	if sess == nil || (sess.Summary == "" && len(sess.Turns) == 0) {
		return "Todavía no tenemos hilo en este chat 🐶. Pregúntame algo y lo seguimos desde ahí."
	}
	var b strings.Builder
	b.WriteString("De esto venimos hablando 🐶\n")
	if sess.Summary != "" {
		b.WriteString(sess.Summary + "\n")
	}
	for _, t := range sess.Turns {
		b.WriteString("• " + trunc(t.User, 110) + " → " + trunc(t.Assistant, 150) + "\n")
	}
	if sess.LastURL != "" {
		b.WriteString("Último enlace: " + sess.LastURL + "\n")
	}
	b.WriteString("Di «nuevo hilo» si quieres que lo olvide y empecemos de cero.")
	return b.String()
}

// EsReferencia reports follow-ups that only make sense with thread:
// short messages, pronouns/demonstratives, "resúmelo", "y eso?"…
var reReferencia = regexp.MustCompile(`(?i)^\s*[¿¡]?\s*(y\s+)?(eso|esto|esa|ese|esos|esas|lo mismo|res[uú]melo|res[uú]mela|expl[ií]calo|expl[ií]cala|ampl[ií]a|contin[uú]a|sigue|y qu[eé] m[aá]s|cu[aá]nto (era|es|fue)|por qu[eé]|c[oó]mo as[ií]|y el enlace|y ese enlace|ese enlace|esa p[aá]gina|el anterior|lo anterior)\b`)

func EsReferencia(msg string) bool {
	msg = strings.TrimSpace(msg)
	if reReferencia.MatchString(msg) {
		return true
	}
	// Very short follow-ups lean on the thread ("¿y?", "ok, ¿y?").
	return len([]rune(msg)) <= 12 && strings.ContainsAny(msg, "?¿")
}

// Expand rewrites a reference follow-up into a self-contained query
// for memory search, using the last topic/link. Deterministic.
func (sess *Session) Expand(msg string) string {
	if sess == nil || !EsReferencia(msg) {
		return msg
	}
	extra := sess.LastTopic
	if strings.Contains(strings.ToLower(msg), "enlace") && sess.LastURL != "" {
		extra = sess.LastURL
	}
	if extra == "" {
		return msg
	}
	return msg + " (sobre: " + extra + ")"
}
