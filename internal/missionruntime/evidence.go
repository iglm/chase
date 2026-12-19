package missionruntime

import (
	"fmt"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"
)

// EvidenceItem es un fragmento citable guardado con su hash y su fuente.
type EvidenceItem struct {
	ID         string    `json:"id"` // ev-<hash corto>
	Source     string    `json:"source"`
	URL        string    `json:"url,omitempty"`
	Fragment   string    `json:"fragment"`
	Hash       string    `json:"hash"`
	CapturedAt time.Time `json:"captured_at"`
}

// Citation devuelve la marca citable del fragmento, lista para pegar en la
// respuesta y para que el validador la encuentre después.
func (e EvidenceItem) Citation() string { return "[" + e.ID + "]" }

// Verify comprueba que el fragmento sigue coincidiendo con su hash.
func (e EvidenceItem) Verify() bool { return e.Hash == HashText(e.Fragment) }

// EvidenceStore guarda fragmentos citables sin duplicar el mismo contenido.
type EvidenceStore struct {
	mu    sync.Mutex
	items map[string]EvidenceItem
	now   func() time.Time
}

// NewEvidenceStore crea un almacén vacío.
func NewEvidenceStore() *EvidenceStore {
	return &EvidenceStore{items: make(map[string]EvidenceItem), now: time.Now}
}

// Add guarda un fragmento y devuelve su ficha con id citable derivado del
// hash. Añadir el mismo fragmento otra vez devuelve la misma ficha.
func (s *EvidenceStore) Add(source, url, fragment string, capturedAt time.Time) (EvidenceItem, error) {
	if strings.TrimSpace(source) == "" || strings.TrimSpace(fragment) == "" {
		return EvidenceItem{}, fmt.Errorf("missionruntime: la evidencia exige fuente y fragmento")
	}
	if capturedAt.IsZero() {
		capturedAt = s.now()
	}
	hash := HashText(fragment)
	id := "ev-" + hash[:12]
	s.mu.Lock()
	defer s.mu.Unlock()
	if existing, ok := s.items[id]; ok {
		return existing, nil
	}
	item := EvidenceItem{
		ID: id, Source: source, URL: url, Fragment: fragment,
		Hash: hash, CapturedAt: capturedAt,
	}
	s.items[id] = item
	return item, nil
}

// Get devuelve un fragmento por su id citable.
func (s *EvidenceStore) Get(id string) (EvidenceItem, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	item, ok := s.items[id]
	return item, ok
}

// List devuelve todos los fragmentos ordenados por captura.
func (s *EvidenceStore) List() []EvidenceItem {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]EvidenceItem, 0, len(s.items))
	for _, item := range s.items {
		out = append(out, item)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].CapturedAt.Before(out[j].CapturedAt) })
	return out
}

var citationPattern = regexp.MustCompile(`\[(ev-[0-9a-f]{12})\]`)

// ExtractCitations devuelve los ids citados en un texto, sin duplicados y en
// orden de aparición.
func ExtractCitations(text string) []string {
	seen := make(map[string]bool)
	var out []string
	for _, m := range citationPattern.FindAllStringSubmatch(text, -1) {
		if !seen[m[1]] {
			seen[m[1]] = true
			out = append(out, m[1])
		}
	}
	return out
}

// CitationReport es el veredicto del validador de citas.
type CitationReport struct {
	Valid   []string
	Missing []string
	Stale   []string
	Corrupt []string
}

// OK indica si todas las citas existen, están frescas y verifican su hash.
func (r CitationReport) OK() bool {
	return len(r.Missing) == 0 && len(r.Stale) == 0 && len(r.Corrupt) == 0
}

// ValidateCitations comprueba que cada cita del texto exista en el almacén,
// que su hash verifique y que su captura no supere la frescura máxima. Una
// frescura máxima de cero desactiva el control de antigüedad.
func (s *EvidenceStore) ValidateCitations(text string, maxAge time.Duration, now time.Time) CitationReport {
	if now.IsZero() {
		now = s.now()
	}
	var report CitationReport
	for _, id := range ExtractCitations(text) {
		item, ok := s.Get(id)
		switch {
		case !ok:
			report.Missing = append(report.Missing, id)
		case !item.Verify():
			report.Corrupt = append(report.Corrupt, id)
		case maxAge > 0 && now.Sub(item.CapturedAt) > maxAge:
			report.Stale = append(report.Stale, id)
		default:
			report.Valid = append(report.Valid, id)
		}
	}
	return report
}
