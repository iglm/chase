// Package session gives Chase a short conversation thread without
// the token burn of full history. Per chat it keeps the last few
// turns verbatim (capped), folds older turns into a deterministic
// extractive summary (0 model tokens), and remembers references
// (last link, PDF, task, cron, topic) so "y eso?", "ese enlace",
// "ese pdf" or "resúmelo" resolve against the thread instead of
// starting from zero.
//
// Bounds everywhere: max turns, max chars per turn, max summary,
// max sessions, TTL. Persisted as one versioned JSON file
// ({"schema_version":1,"sessions":[...]}, 0600) next to the ledger,
// written atomically under a cross-process file lock so telegram,
// whatsapp, scheduler and CLI processes sharing it never lose each
// other's threads; never in the cerebro (conversation is not memory).
// Legacy files (a bare JSON list, pre-versioning) migrate on load.
package session

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/iglm/chase/internal/statefile"
)

const (
	// SchemaVersion is the on-disk format this binary writes.
	SchemaVersion    = 1
	MaxTurnsVerbatim = 6
	MaxTurnChars     = 500
	MaxSummaryChars  = 1200
	MaxContextChars  = 2400 // ~600 tokens worst case, usually far less
	MaxSessions      = 50
	TTL              = 30 * 24 * time.Hour // el hilo del dueño sobrevive entre sesiones; vive en su equipo (0600)
)

// Turn is one exchange, already truncated.
type Turn struct {
	ID         string    `json:"id,omitempty"`
	User       string    `json:"user"`
	Assistant  string    `json:"assistant"`
	Route      string    `json:"route,omitempty"`
	Source     string    `json:"source,omitempty"`     // usuario+asistente; asistente no es hecho
	Confidence string    `json:"confidence,omitempty"` // usuario=alta; asistente=no-hecho
	At         time.Time `json:"at"`
}

// Artifacts are the last concrete things the thread touched, so
// follow-ups in natural language ("ese pdf", "esa tarea", "cancela
// ese cron") resolve deterministically, with 0 model tokens.
type Artifacts struct {
	URL  string `json:"url,omitempty"`
	PDF  string `json:"pdf,omitempty"`  // path or URL ending in .pdf
	Task string `json:"task,omitempty"` // ENC-... delegate id
	Cron string `json:"cron,omitempty"` // CRON-... schedule id
	// Last document sent in this thread (M-318): name + bounded
	// extracted text, so "según este documento" answers from the
	// content without re-uploading. Same 0600 file + TTL as turns.
	DocumentName string `json:"document_name,omitempty"`
	DocumentText string `json:"document_text,omitempty"`
}

func (a Artifacts) empty() bool {
	return a.URL == "" && a.PDF == "" && a.Task == "" && a.Cron == "" && a.DocumentName == ""
}

// Session is one chat's thread.
type Session struct {
	ID string `json:"id"`
	// Title is the human name shown in chat lists (desktop sidebar).
	// Empty = derive from LastTopic / first turn at display time.
	Title string `json:"title,omitempty"`
	// Kind: principal | paralelo | canal. Empty = legacy session,
	// classified by ID prefix at display time.
	Kind             string    `json:"kind,omitempty"`
	Summary          string    `json:"summary,omitempty"`
	SummarySourceIDs []string  `json:"summary_source_ids,omitempty"`
	NextTurn         int       `json:"next_turn,omitempty"`
	Turns            []Turn    `json:"turns,omitempty"`
	LastURL          string    `json:"last_url,omitempty"` // mirror of LastArtifacts.URL, kept for old readers
	LastTopic        string    `json:"last_topic,omitempty"`
	Updated          time.Time `json:"updated"`
	// LastArtifacts: última URL/PDF/tarea/cron mentioned in the thread.
	LastArtifacts Artifacts `json:"last_artifacts,omitempty"`
}

// artifacts merges the legacy LastURL field into LastArtifacts so
// sessions loaded from old files (or built by hand) still resolve.
func (sess *Session) artifacts() Artifacts {
	a := sess.LastArtifacts
	if a.URL == "" {
		a.URL = sess.LastURL
	}
	return a
}

// fileData is the versioned on-disk envelope (schema_version is
// stamped by statefile.MarshalWithSchemaVersion on save).
type fileData struct {
	Sessions []*Session `json:"sessions"`
}

// Store persists sessions to one JSON file ("" = memory only).
type Store struct {
	mu       sync.Mutex
	path     string
	sessions map[string]*Session
	Now      func() time.Time
	// unsupported: the file on disk has a newer schema_version than
	// this binary understands. We keep serving from memory and never
	// save over it — overwriting would destroy data we cannot read.
	unsupported bool
}

func New(path string) *Store {
	s := &Store{path: path, sessions: map[string]*Session{}, Now: time.Now}
	if path != "" {
		if _, legacy := s.reloadLocked(); legacy {
			// Migrate now, under the file lock, re-reading inside it
			// so a concurrent process's newer state is never lost.
			s.mutateLocked(func() {})
		}
	}
	return s
}

// parse decodes either the versioned envelope or a legacy bare list.
func parse(data []byte) (sessions map[string]*Session, legacy bool, err error) {
	var list []*Session
	if bytes.HasPrefix(bytes.TrimSpace(data), []byte("[")) {
		if err := json.Unmarshal(data, &list); err != nil {
			return nil, false, err
		}
		legacy = true
	} else {
		if err := statefile.EnsureSupportedSchema(data, SchemaVersion); err != nil {
			return nil, false, err
		}
		var fd fileData
		if err := json.Unmarshal(data, &fd); err != nil {
			return nil, false, err
		}
		list = fd.Sessions
	}
	sessions = map[string]*Session{}
	for _, sess := range list {
		if sess == nil || sess.ID == "" {
			continue
		}
		// Backfill artifacts from the legacy last_url field and keep
		// the mirror in sync both ways.
		if sess.LastArtifacts.URL == "" {
			sess.LastArtifacts.URL = sess.LastURL
		}
		if sess.LastURL == "" {
			sess.LastURL = sess.LastArtifacts.URL
		}
		sessions[sess.ID] = sess
	}
	return sessions, legacy, nil
}

// reloadLocked replaces in-memory state with the file's current
// contents. Reads need no lock: writes are atomic renames, so a reader
// sees a complete old or new file. On any failure (missing, corrupt,
// newer schema) memory is kept untouched and ok=false.
func (s *Store) reloadLocked() (ok, legacy bool) {
	data, err := os.ReadFile(s.path)
	if err != nil {
		return false, false
	}
	sessions, legacy, err := parse(data)
	if err != nil {
		if errors.Is(err, statefile.ErrSchemaTooNew) {
			s.unsupported = true
		}
		return false, false
	}
	s.sessions = sessions
	s.unsupported = false
	return true, legacy
}

// mutateLocked applies fn to the freshest on-disk state and persists
// it, all under the cross-process file lock: reload inside the lock,
// mutate, atomic save. Two processes recording different chats thus
// merge instead of overwriting each other. If the lock cannot be
// taken, fn still applies in memory (the turn is not lost) and the
// next successful save persists it. Caller holds s.mu.
func (s *Store) mutateLocked(fn func()) {
	if s.path == "" {
		fn()
		return
	}
	err := statefile.WithFileLock(s.path, 0, 0, func() error {
		s.reloadLocked()
		fn()
		s.saveLocked()
		return nil
	})
	if err != nil {
		fn()
	}
}

// saveLocked writes the versioned envelope atomically (0600).
// Caller holds s.mu and, when path != "", the file lock.
func (s *Store) saveLocked() {
	if s.path == "" || s.unsupported {
		return
	}
	list := make([]*Session, 0, len(s.sessions))
	for _, sess := range s.sessions {
		list = append(list, sess)
	}
	sort.Slice(list, func(i, j int) bool { return list[i].ID < list[j].ID })
	data, err := statefile.MarshalWithSchemaVersion(SchemaVersion, fileData{Sessions: list})
	if err != nil {
		return
	}
	_ = statefile.WriteAtomic(s.path, data)
}

func trunc(s string, n int) string {
	s = strings.Join(strings.Fields(s), " ")
	r := []rune(s)
	if len(r) <= n {
		return s
	}
	return strings.TrimSpace(string(r[:n])) + "…"
}

var (
	reURL  = regexp.MustCompile(`https?://[^\s<>"')\]]+`)
	rePDF  = regexp.MustCompile(`(?i)(?:https?://[^\s<>"')\]]+?\.pdf(?:\?[^\s<>"')\]]*)?|[^\s<>"'()\[\]]+\.pdf)\b`)
	reTask = regexp.MustCompile(`\bENC-[A-Za-z0-9][A-Za-z0-9_-]*`)
	reCron = regexp.MustCompile(`(?i)\bCRON-[A-Za-z0-9]+`)
)

// lastMatch returns the last non-placeholder match: help texts mention
// CRON-XXXXXX / ENC-XXXX as examples and those must never become the
// thread's "last" artifact.
func lastMatch(re *regexp.Regexp, text string) string {
	matches := re.FindAllString(text, -1)
	for i := len(matches) - 1; i >= 0; i-- {
		m := strings.TrimRight(matches[i], ".,;_-")
		if m == "" || strings.Contains(strings.ToUpper(m), "XXXX") {
			continue
		}
		return m
	}
	return ""
}

// detectArtifacts folds whatever the exchange mentioned into the
// session's last artifacts (assistant text last, so its mentions win).
func (sess *Session) detectArtifacts(user, assistant string) {
	text := user + " " + assistant
	if u := lastMatch(reURL, text); u != "" {
		sess.LastArtifacts.URL = u
		sess.LastURL = u
	}
	if p := lastMatch(rePDF, text); p != "" {
		sess.LastArtifacts.PDF = p
	}
	if t := lastMatch(reTask, text); t != "" {
		sess.LastArtifacts.Task = t
	}
	if c := lastMatch(reCron, text); c != "" {
		sess.LastArtifacts.Cron = strings.ToUpper(c) // schedule ids are uppercase hex
	}
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var b []byte
	for n > 0 {
		b = append([]byte{byte('0' + n%10)}, b...)
		n /= 10
	}
	return string(b)
}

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
	s.mutateLocked(func() {
		now := s.Now()
		sess := s.sessions[id]
		if sess == nil {
			sess = &Session{ID: id}
			s.sessions[id] = sess
		}
		user, assistant = redactSecrets(user), redactSecrets(assistant)
		sess.NextTurn++
		sess.Turns = append(sess.Turns, Turn{
			ID:   id + "-turno-" + itoa(sess.NextTurn),
			User: trunc(user, MaxTurnChars), Assistant: trunc(assistant, MaxTurnChars),
			Route: route, Source: "mensaje-original-usuario-y-respuesta-asistente",
			Confidence: "usuario=alta; asistente=no-hecho", At: now,
		})
		sess.detectArtifacts(user, assistant)
		// Una referencia («síguele con eso») no es tema nuevo:
		// pisar LastTopic con ella rompía el hilo al turno
		// siguiente, que ya no sabía a qué se refería «eso».
		if len([]rune(user)) >= 12 && !EsReferencia(user) {
			sess.LastTopic = trunc(user, 140)
		}
		for len(sess.Turns) > MaxTurnsVerbatim {
			old := sess.Turns[0]
			sess.Turns = sess.Turns[1:]
			if old.ID == "" {
				// Sin original identificable no nace resumen:
				// material degradado no engendra otro resumen.
				continue
			}
			line := "• [fuente=" + old.ID + " rol=usuario fecha=" + old.At.Format(time.RFC3339) +
				" confianza=alta] " + trunc(old.User, 110) +
				" → [rol=asistente confianza=no-hecho] " + trunc(old.Assistant, 150)
			if sess.Summary != "" {
				sess.Summary += "\n"
			}
			sess.Summary += line
			sess.SummarySourceIDs = append(sess.SummarySourceIDs, old.ID)
			for len([]rune(sess.Summary)) > MaxSummaryChars {
				// Se descartan líneas completas más viejas;
				// jamás se resume el resumen.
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
		}
		sess.Updated = now
		s.pruneLocked(now)
	})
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

// Get returns a copy of the session (nil if none/expired). It re-reads
// the file first (cheap: ≤50 small sessions, atomic writes) so a
// thread recorded by another Chase process is visible here.
func (s *Store) Get(id string) *Session {
	if id == "" {
		return nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.path != "" {
		s.reloadLocked()
	}
	sess := s.sessions[id]
	if sess == nil || s.Now().Sub(sess.Updated) > TTL {
		return nil
	}
	cp := *sess
	cp.Turns = append([]Turn(nil), sess.Turns...)
	return &cp
}

// Hibernate drops the in-memory copy of every session (idle
// hibernation, 0.38). The canonical state is sessions.json on
// disk — Get/List reload it on next use, including the thread
// document text — so nothing is lost. A memory-only store
// (path="") keeps everything: there RAM IS the canonical copy.
// Returns how many sessions were dropped from RAM.
func (s *Store) Hibernate() int {
	if s == nil || s.path == "" {
		return 0
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	n := len(s.sessions)
	s.sessions = map[string]*Session{}
	return n
}

// List returns copies of every live session, most recently updated
// first. It re-reads the file first so chats recorded by another
// Chase process (Telegram, WhatsApp, terminal) show up in lists
// such as the desktop sidebar. Expired sessions are omitted.
func (s *Store) List() []*Session {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.path != "" {
		s.reloadLocked()
	}
	now := s.Now()
	out := make([]*Session, 0, len(s.sessions))
	for _, sess := range s.sessions {
		if now.Sub(sess.Updated) > TTL {
			continue
		}
		cp := *sess
		cp.Turns = append([]Turn(nil), sess.Turns...)
		out = append(out, &cp)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Updated.After(out[j].Updated) })
	return out
}

// Ensure creates the session if missing (e.g. the desktop main chat
// or a brand-new parallel chat, before its first message) and stamps
// title/kind when provided. Existing turns are never touched.
func (s *Store) Ensure(id, title, kind string) *Session {
	if id == "" {
		return nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	var out *Session
	s.mutateLocked(func() {
		now := s.Now()
		sess := s.sessions[id]
		if sess == nil {
			sess = &Session{ID: id, Updated: now}
			s.sessions[id] = sess
		}
		if title != "" && sess.Title == "" {
			sess.Title = trunc(title, 80)
		}
		if kind != "" && sess.Kind == "" {
			sess.Kind = kind
		}
		if sess.Updated.IsZero() {
			sess.Updated = now
		}
		s.pruneLocked(now)
		if cur := s.sessions[id]; cur != nil {
			cp := *cur
			cp.Turns = append([]Turn(nil), cur.Turns...)
			out = &cp
		}
	})
	return out
}

// SetTitle renames a chat. With onlyIfEmpty it never overwrites a
// title the user (or a previous first message) already gave it.
func (s *Store) SetTitle(id, title string, onlyIfEmpty bool) {
	if id == "" || strings.TrimSpace(title) == "" {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.mutateLocked(func() {
		sess := s.sessions[id]
		if sess == nil {
			sess = &Session{ID: id, Updated: s.Now()}
			s.sessions[id] = sess
		}
		if onlyIfEmpty && sess.Title != "" {
			return
		}
		sess.Title = trunc(title, 80)
	})
}

// Clear forgets one thread ("nuevo hilo").
func (s *Store) Clear(id string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.mutateLocked(func() { delete(s.sessions, id) })
}

func (sess *Session) hasThread() bool {
	return sess != nil && (sess.Summary != "" || len(sess.Turns) > 0 || !sess.artifacts().empty())
}

// Context renders the compact thread block for the prompt, built
// from the TAIL: artifacts and the most recent turns are reserved
// first and the summary only gets what is left, so the hard cap can
// never amputate the newest correction ("no, era 41 g") the way the
// old head-first cut did (audit C2). Included turns render in
// chronological order. Empty when no thread.
func (sess *Session) Context() string {
	if !sess.hasThread() {
		return ""
	}
	header := "Hilo con procedencia (solo contexto para referencias; último mensaje manda; asistente no es hecho):\n"
	art := ""
	if a := sess.artifacts(); !a.empty() {
		parts := make([]string, 0, 4)
		if a.URL != "" && a.URL != a.PDF {
			parts = append(parts, "enlace="+a.URL)
		}
		if a.PDF != "" {
			parts = append(parts, "pdf="+a.PDF)
		}
		if a.Task != "" {
			parts = append(parts, "tarea="+a.Task)
		}
		if a.Cron != "" {
			parts = append(parts, "cron="+a.Cron)
		}
		if a.DocumentName != "" {
			parts = append(parts, "documento="+a.DocumentName)
		}
		art = "Últimos artefactos del hilo: " + strings.Join(parts, " · ") + "\n"
	}
	budget := MaxContextChars - len([]rune(header)) - len([]rune(art))
	if budget < 0 {
		budget = 0
	}
	// Newest turns first into the budget; a single oversized newest
	// turn is truncated (user side kept longer: corrections live
	// there) instead of dropped.
	var blocks []string
	for i := len(sess.Turns) - 1; i >= 0 && budget > 0; i-- {
		t := sess.Turns[i]
		block := "[turno=" + t.ID + " rol=usuario fecha=" + t.At.Format(time.RFC3339) + " fuente=mensaje-original confianza=alta] Usuario: " + t.User + "\n[turno=" + t.ID + " rol=asistente fecha=" + t.At.Format(time.RFC3339) + " fuente=respuesta-asistente confianza=no-hecho] Chase: " + t.Assistant + "\n"
		if n := len([]rune(block)); n > budget {
			if len(blocks) > 0 {
				break // older turns never displace newer ones
			}
			userCap := budget * 2 / 3
			block = "Usuario: " + trunc(t.User, max(0, userCap-10)) +
				"\nChase: " + trunc(t.Assistant, max(0, budget-userCap-8)) + "\n"
			if len([]rune(block)) > budget {
				block = string([]rune(block)[:budget])
			}
		}
		blocks = append(blocks, block)
		budget -= len([]rune(block))
	}
	var b strings.Builder
	b.WriteString(header)
	if sess.Summary != "" && budget > 40 {
		lines := strings.Split(sess.Summary, "\n")
		ids := append([]string(nil), sess.SummarySourceIDs...)
		for len(lines) > 0 && len([]rune(strings.Join(lines, "\n"))) > budget-80 {
			lines = lines[1:]
			if len(ids) > 0 {
				ids = ids[1:]
			}
		}
		if len(lines) > 0 {
			b.WriteString("Resumen extractivo desde originales [fuentes=" + strings.Join(ids, ",") + "]:\n" + strings.Join(lines, "\n") + "\n")
		}
	}
	for i := len(blocks) - 1; i >= 0; i-- {
		b.WriteString(blocks[i])
	}
	b.WriteString(art)
	out := b.String()
	if len([]rune(out)) > MaxContextChars {
		out = string([]rune(out)[:MaxContextChars])
	}
	return out
}

// Describe is the deterministic "¿de qué hablamos?" answer (0 tokens).
func (sess *Session) Describe() string {
	if !sess.hasThread() {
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
	a := sess.artifacts()
	if a.URL != "" && a.URL != a.PDF {
		b.WriteString("Último enlace: " + a.URL + "\n")
	}
	if a.PDF != "" {
		b.WriteString("Último PDF: " + a.PDF + "\n")
	}
	if a.Task != "" {
		b.WriteString("Última tarea: " + a.Task + "\n")
	}
	if a.Cron != "" {
		b.WriteString("Último cron: " + a.Cron + "\n")
	}
	if a.DocumentName != "" {
		b.WriteString("Último documento: " + a.DocumentName + "\n")
	}
	b.WriteString("Usa /nuevo si quieres borrar también resúmenes y derivados y empezar de cero.")
	return b.String()
}

// EsReferencia reports follow-ups that only make sense with thread:
// short messages, pronouns/demonstratives, "resúmelo", "y eso?"…
var reReferencia = regexp.MustCompile(`(?i)^\s*[¿¡]?\s*(y\s+)?(eso|esto|esa|ese|esos|esas|lo mismo|res[uú]melo|res[uú]mela|expl[ií]calo|expl[ií]cala|ampl[ií]a|contin[uú]a|sigue|y qu[eé] m[aá]s|cu[aá]nto (era|es|fue)|por qu[eé]|c[oó]mo as[ií]|y el enlace|y ese enlace|ese enlace|esa p[aá]gina|y el pdf|y la tarea|y el cron|y ese pdf|y esa tarea|y ese cron|el anterior|lo anterior)\b`)

var reReferenciaEnFrase = regexp.MustCompile(`(?i)\b(s[ií]guele|s[ií]gue|contin[uú]a con eso|lo anterior|el anterior|la anterior|el mismo|la misma|ese mismo|esa misma|lo mismo de antes|busca lo mismo|haz lo mismo|y el otro|y la otra|ese tema|ese asunto|de eso mismo)\b`)

func EsReferencia(msg string) bool {
	msg = strings.TrimSpace(msg)
	if reReferencia.MatchString(msg) || reReferenciaEnFrase.MatchString(msg) {
		return true
	}
	// Very short follow-ups lean on the thread ("¿y?", "ok, ¿y?").
	return len([]rune(msg)) <= 12 && strings.ContainsAny(msg, "?¿")
}

// Expand rewrites a reference follow-up into a self-contained query
// for memory search, using the last topic/artifact. Deterministic.
func (sess *Session) Expand(msg string) string {
	if sess == nil || !EsReferencia(msg) {
		return msg
	}
	a := sess.artifacts()
	lower := strings.ToLower(msg)
	extra := sess.LastTopic
	switch {
	case strings.Contains(lower, "pdf") && a.PDF != "":
		extra = a.PDF
	case (strings.Contains(lower, "tarea") || strings.Contains(lower, "encargo")) && a.Task != "":
		extra = a.Task
	case strings.Contains(lower, "cron") && a.Cron != "":
		extra = a.Cron
	case strings.Contains(lower, "enlace") && a.URL != "":
		extra = a.URL
	}
	if extra == "" {
		return msg
	}
	return msg + " (sobre: " + extra + ")"
}

// MaxDocumentChars bounds the last-document text kept per thread.
const MaxDocumentChars = 24000

// SetDocument stores the last document of a thread (bounded).
func (s *Store) SetDocument(id, name, text string) {
	if id == "" || name == "" {
		return
	}
	if r := []rune(text); len(r) > MaxDocumentChars {
		// Head + tail: names/totals often live at both ends; a
		// plain head cut lost the owner rows of big sheets.
		half := MaxDocumentChars / 2
		text = string(r[:half]) + "\n[…documento largo, parte media omitida en el hilo…]\n" + string(r[len(r)-half:])
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.mutateLocked(func() {
		now := s.Now()
		sess := s.sessions[id]
		if sess == nil {
			sess = &Session{ID: id}
			s.sessions[id] = sess
		}
		sess.LastArtifacts.DocumentName = name
		sess.LastArtifacts.DocumentText = text
		sess.Updated = now
		s.pruneLocked(now)
	})
}

// redactSecrets: el hilo es del dueño y queda en su equipo, pero
// una clave pegada en el chat nunca se guarda tal cual en el
// registro de sesiones.
var reSecret = regexp.MustCompile(`(?i)\b(sk-[A-Za-z0-9_-]{8,}|ghp_[A-Za-z0-9]{8,}|github_pat_[A-Za-z0-9_]{8,}|xox[baprs]-[A-Za-z0-9-]{8,}|AIza[A-Za-z0-9_-]{8,}|(?:api[_-]?key|clave|token|password|contrasena)\s*[:=]\s*\S+)`)

func redactSecrets(s string) string {
	return reSecret.ReplaceAllString(s, "[secreto redactado]")
}

// ForgetMatching retira turnos y líneas de resumen que coinciden
// con la consulta; si pide olvidar la conversación completa,
// limpia hilo, resumen, derivados y artefactos de sesión.
func (sess *Session) ForgetMatching(query string) int {
	if sess == nil {
		return 0
	}
	low := strings.ToLower(strings.TrimSpace(query))
	if strings.Contains(low, "conversación") || strings.Contains(low, "conversacion") || strings.Contains(low, "todo el hilo") || low == "todo" {
		removed := len(sess.Turns)
		if sess.Summary != "" {
			removed++
		}
		sess.Turns = nil
		sess.Summary = ""
		sess.SummarySourceIDs = nil
		sess.LastURL = ""
		sess.LastTopic = ""
		sess.LastArtifacts = Artifacts{}
		return removed
	}
	terms := []string{}
	for _, w := range strings.FieldsFunc(low, func(r rune) bool { return r == ' ' || r == ',' || r == ';' }) {
		if len([]rune(w)) > 3 {
			terms = append(terms, w)
		}
	}
	match := func(text string) bool {
		t := strings.ToLower(text)
		for _, term := range terms {
			if strings.Contains(t, term) {
				return true
			}
		}
		return false
	}
	removed := 0
	kept := sess.Turns[:0]
	for _, turn := range sess.Turns {
		if match(turn.User) || match(turn.Assistant) {
			removed++
			continue
		}
		kept = append(kept, turn)
	}
	sess.Turns = kept
	if sess.Summary != "" {
		lines := []string{}
		for _, line := range strings.Split(sess.Summary, "\n") {
			if match(line) {
				removed++
				continue
			}
			lines = append(lines, line)
		}
		sess.Summary = strings.Join(lines, "\n")
	}
	return removed
}
