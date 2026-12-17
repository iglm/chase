// Package tramo150memoria implements deterministic, 0-token cores of
// ideas 31-40: local book index search with citations (31), evidence-or-
// abstain answering labels (32), provenance memory with expiry and
// supersession (33), notebooks (34), encrypted handoff package (35),
// editable/forgetful preferences (36), spaced repetition (37), library
// contradiction audit (38), knowledge graph BFS with evidence (39) and
// extractive day-close (40). No network, no model.
package tramo150memoria

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"math"
	"sort"
	"strings"
	"time"
	"unicode"
)

// ---- Idea 31: instant local book search with citation ----

type Passage struct {
	Book    string
	Chapter string
	Page    int
	DOI     string
	Text    string
}

type Hit struct {
	Passage Passage
	Score   float64
}

func tokens(s string) []string {
	return strings.FieldsFunc(strings.ToLower(s), func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsNumber(r)
	})
}

// BookIndex is a small inverted index; BM25-lite scoring, exact words.
type BookIndex struct {
	passages []Passage
	df       map[string]int
	tf       []map[string]int
}

func NewBookIndex(ps []Passage) *BookIndex {
	ix := &BookIndex{passages: ps, df: map[string]int{}}
	for _, p := range ps {
		m := map[string]int{}
		for _, t := range tokens(p.Text + " " + p.Book + " " + p.Chapter) {
			m[t]++
		}
		ix.tf = append(ix.tf, m)
		for t := range m {
			ix.df[t]++
		}
	}
	return ix
}

func (ix *BookIndex) Search(query string, k int) []Hit {
	qt := tokens(query)
	var hits []Hit
	n := float64(len(ix.passages))
	for i, p := range ix.passages {
		score := 0.0
		for _, t := range qt {
			if c := ix.tf[i][t]; c > 0 {
				idf := math.Log(1 + (n-float64(ix.df[t])+0.5)/(float64(ix.df[t])+0.5))
				score += idf * float64(c) / (float64(c) + 1.2)
			}
		}
		if score > 0 {
			hits = append(hits, Hit{p, score})
		}
	}
	sort.Slice(hits, func(i, j int) bool { return hits[i].Score > hits[j].Score })
	if k > 0 && len(hits) > k {
		hits = hits[:k]
	}
	return hits
}

func (h Hit) Citation() string {
	return fmt.Sprintf("%s, %s, p. %d (DOI: %s)", h.Passage.Book, h.Passage.Chapter, h.Passage.Page, h.Passage.DOI)
}

// ---- Idea 32: evidence or abstention ----

// AnswerLabel: below the score floor the library "no consta" — the
// model is never invited to fill the gap.
func AnswerLabel(hits []Hit, floor float64) string {
	if len(hits) == 0 || hits[0].Score < floor {
		return "[por verificar] no consta en la biblioteca"
	}
	return "[directa] " + hits[0].Citation()
}

// ---- Idea 33: memory with provenance, expiry, supersession ----

type Memory struct {
	ID         string
	Claim      string
	Who        string
	Source     string
	Confidence float64 // 0..1
	At         time.Time
	ExpiresAt  time.Time // zero = no expiry
	Supersedes string    // ID this replaces
}

type MemoryStore struct {
	items map[string]Memory
	order []string
}

func NewMemoryStore() *MemoryStore { return &MemoryStore{items: map[string]Memory{}} }

func (s *MemoryStore) Put(m Memory) {
	if _, ok := s.items[m.ID]; !ok {
		s.order = append(s.order, m.ID)
	}
	s.items[m.ID] = m
}

// Current returns live memories: superseded and expired ones excluded,
// so a corrected fact never resurrects.
func (s *MemoryStore) Current(now time.Time) []Memory {
	superseded := map[string]bool{}
	for _, m := range s.items {
		if m.Supersedes != "" {
			superseded[m.Supersedes] = true
		}
	}
	var out []Memory
	for _, id := range s.order {
		m := s.items[id]
		if superseded[id] {
			continue
		}
		if !m.ExpiresAt.IsZero() && now.After(m.ExpiresAt) {
			continue
		}
		out = append(out, m)
	}
	return out
}

// ExplainChange narrates a correction chain for one ID.
func (s *MemoryStore) ExplainChange(id string) string {
	m, ok := s.items[id]
	if !ok {
		return "no consta"
	}
	if m.Supersedes == "" {
		return fmt.Sprintf("%q (%s, %s)", m.Claim, m.Who, m.At.Format("2006-01-02"))
	}
	old := s.items[m.Supersedes]
	return fmt.Sprintf("%q reemplaza a %q (%s, %s)", m.Claim, old.Claim, m.Who, m.At.Format("2006-01-02"))
}

// ---- Idea 34: notebooks per project/farm/book ----

type Note struct {
	Notebook string
	Kind     string // nota, foto, audio, tabla, decision, pendiente
	Text     string
	Entities []string
	At       time.Time
}

type Notebooks struct{ notes []Note }

func (n *Notebooks) Add(note Note) { n.notes = append(n.notes, note) }

// Search filters by notebook (empty = all), text and entity.
func (n *Notebooks) Search(notebook, query, entity string) []Note {
	var out []Note
	for _, note := range n.notes {
		if notebook != "" && note.Notebook != notebook {
			continue
		}
		if query != "" && !strings.Contains(strings.ToLower(note.Text), strings.ToLower(query)) {
			continue
		}
		if entity != "" {
			found := false
			for _, e := range note.Entities {
				if strings.EqualFold(e, entity) {
					found = true
				}
			}
			if !found {
				continue
			}
		}
		out = append(out, note)
	}
	return out
}

// ---- Idea 35: encrypted handoff package (AES-GCM, passphrase key) ----

// deriveKey stretches a passphrase with iterated SHA-256. The package
// carries no secret; a wrong passphrase fails closed (GCM auth).
func deriveKey(pass string) []byte {
	h := sha256.Sum256([]byte(pass))
	for i := 0; i < 100000; i++ {
		h = sha256.Sum256(h[:])
	}
	return h[:]
}

func SealHandoff(plain []byte, passphrase string) ([]byte, error) {
	if passphrase == "" {
		return nil, fmt.Errorf("sin frase de paso no hay relevo cifrado")
	}
	block, err := aes.NewCipher(deriveKey(passphrase))
	if err != nil {
		return nil, err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	nonce := make([]byte, gcm.NonceSize())
	if _, err := rand.Read(nonce); err != nil {
		return nil, err
	}
	return gcm.Seal(nonce, nonce, plain, nil), nil
}

func OpenHandoff(sealed []byte, passphrase string) ([]byte, error) {
	block, err := aes.NewCipher(deriveKey(passphrase))
	if err != nil {
		return nil, err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	if len(sealed) < gcm.NonceSize() {
		return nil, fmt.Errorf("paquete truncado")
	}
	return gcm.Open(nil, sealed[:gcm.NonceSize()], sealed[gcm.NonceSize():], nil)
}

// ---- Idea 36: editable preferences with real forgetting ----

type Preferences struct {
	values map[string]string
	paused bool
}

func NewPreferences() *Preferences { return &Preferences{values: map[string]string{}} }
func (p *Preferences) Set(k, v string) {
	if !p.paused {
		p.values[k] = v
	}
}
func (p *Preferences) Get(k string) (string, bool) { v, ok := p.values[k]; return v, ok }
func (p *Preferences) Pause(paused bool)           { p.paused = paused }

// Forget deletes and returns true only if it existed; after Forget the
// value cannot reappear from this store (sync must carry the tombstone).
func (p *Preferences) Forget(k string) (tombstone string, existed bool) {
	_, existed = p.values[k]
	delete(p.values, k)
	return "forget:" + k, existed
}

func (p *Preferences) ApplyTombstone(t string) {
	if strings.HasPrefix(t, "forget:") {
		delete(p.values, strings.TrimPrefix(t, "forget:"))
	}
}

// ---- Idea 37: spaced repetition (SM-2 lite) ----

type Card struct {
	Question, Answer, Citation string
	Ease                       float64
	IntervalDays               int
	Reps                       int
	Due                        time.Time
}

func NewCard(q, a, cite string, now time.Time) Card {
	return Card{q, a, cite, 2.5, 0, 0, now}
}

// Review grades 0..5; failed cards return tomorrow, passed ones stretch.
func (c *Card) Review(grade int, now time.Time) {
	if grade < 3 {
		c.Reps, c.IntervalDays = 0, 1
	} else {
		c.Reps++
		switch c.Reps {
		case 1:
			c.IntervalDays = 1
		case 2:
			c.IntervalDays = 6
		default:
			c.IntervalDays = int(float64(c.IntervalDays) * c.Ease)
		}
	}
	c.Ease += 0.1 - float64(5-grade)*(0.08+float64(5-grade)*0.02)
	if c.Ease < 1.3 {
		c.Ease = 1.3
	}
	c.Due = now.AddDate(0, 0, c.IntervalDays)
}

// ---- Idea 38: library contradiction audit ----

type CatalogEntry struct {
	Title   string
	DOI     string
	Authors string
	Pages   int
	Source  string // libro, sitio, catalogo, zenodo
}

type Contradiction struct {
	DOI, Field, Detail string
}

// AuditCatalog flags same-DOI entries disagreeing on title/authors/pages.
// Different DOIs (legitimate editions) are never flagged.
func AuditCatalog(entries []CatalogEntry) []Contradiction {
	byDOI := map[string][]CatalogEntry{}
	for _, e := range entries {
		if e.DOI != "" {
			byDOI[strings.ToLower(e.DOI)] = append(byDOI[strings.ToLower(e.DOI)], e)
		}
	}
	var out []Contradiction
	for doi, group := range byDOI {
		for i := 1; i < len(group); i++ {
			a, b := group[0], group[i]
			if !strings.EqualFold(strings.TrimSpace(a.Title), strings.TrimSpace(b.Title)) {
				out = append(out, Contradiction{doi, "titulo", fmt.Sprintf("%s=%q vs %s=%q", a.Source, a.Title, b.Source, b.Title)})
			}
			if a.Pages != 0 && b.Pages != 0 && a.Pages != b.Pages {
				out = append(out, Contradiction{doi, "paginas", fmt.Sprintf("%s=%d vs %s=%d", a.Source, a.Pages, b.Source, b.Pages)})
			}
			if a.Authors != "" && b.Authors != "" && !strings.EqualFold(a.Authors, b.Authors) {
				out = append(out, Contradiction{doi, "autores", fmt.Sprintf("%s=%q vs %s=%q", a.Source, a.Authors, b.Source, b.Authors)})
			}
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].DOI+out[i].Field < out[j].DOI+out[j].Field })
	return out
}

// ---- Idea 39: knowledge graph, BFS with evidence per edge ----

type Edge struct {
	From, To, Relation, Evidence string
}

type Graph struct{ edges []Edge }

func (g *Graph) Add(e Edge) { g.edges = append(g.edges, e) }

// Path returns the shortest evidence-carrying path (<= maxHops) or nil.
func (g *Graph) Path(from, to string, maxHops int) []Edge {
	type step struct {
		node string
		path []Edge
	}
	seen := map[string]bool{from: true}
	queue := []step{{from, nil}}
	for len(queue) > 0 {
		cur := queue[0]
		queue = queue[1:]
		if len(cur.path) >= maxHops {
			continue
		}
		for _, e := range g.edges {
			if e.From != cur.node || seen[e.To] {
				continue
			}
			path := append(append([]Edge(nil), cur.path...), e)
			if e.To == to {
				return path
			}
			seen[e.To] = true
			queue = append(queue, step{e.To, path})
		}
	}
	return nil
}

// ---- Idea 40: extractive day-close ----

type DayEvent struct {
	Kind string // aprendizaje, cambio, pendiente, contradiccion
	Text string
}

// DayClose consolidates without inventing: only given events, grouped,
// secret-looking lines dropped.
func DayClose(events []DayEvent) string {
	groups := map[string][]string{}
	order := []string{"aprendizaje", "cambio", "pendiente", "contradiccion"}
	for _, e := range events {
		low := strings.ToLower(e.Text)
		if strings.Contains(low, "contraseña") || strings.Contains(low, "token") || strings.Contains(low, "clave") {
			continue
		}
		groups[e.Kind] = append(groups[e.Kind], e.Text)
	}
	var b strings.Builder
	b.WriteString("# Cierre del día\n")
	for _, kind := range order {
		if len(groups[kind]) == 0 {
			continue
		}
		fmt.Fprintf(&b, "\n## %s\n", kind)
		for _, t := range groups[kind] {
			b.WriteString("- " + t + "\n")
		}
	}
	return b.String()
}

// MarshalMemories is a tiny JSON helper for handoff payloads.
func MarshalMemories(ms []Memory) ([]byte, error) { return json.Marshal(ms) }
