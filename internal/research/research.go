// Package research is Chase's local-first scientific-research core:
// labelled evidence, citation verification, a DOI retraction cache, and
// a budgeted research plan with checkpoints and a citation gate.
//
// Philosophy (Lucas, Chase): local first, 0 tokens by default. This
// package never calls a model, never reads any private brain/memory
// store, and never touches the network on its own. The only network
// path is an explicitly constructed CrossrefFetcher (see
// retraction.go); with no fetcher injected every check is answered
// from the on-disk cache or reported honestly as unknown. Stdlib only.
package research

import (
	"fmt"
	"sort"
	"strings"
	"time"
)

// EvidenceLabel tags where a claim's evidence comes from and how far
// it may be trusted. Labels render in brackets, house style.
type EvidenceLabel string

const (
	LabelDirect        EvidenceLabel = "directa"       // measured in the target context (e.g. Colombia)
	LabelExtrapolation EvidenceLabel = "extrapolación" // measured elsewhere, applied here
	LabelUnverified    EvidenceLabel = "por verificar" // not yet checked against the source
	LabelPreprint      EvidenceLabel = "preprint"      // not peer reviewed
	LabelOpinion       EvidenceLabel = "opinión"       // blog/vendor/testimony: context only, never evidence
	LabelCaution       EvidenceLabel = "cautela"       // journal/source failed screening
)

// Valid reports whether l is a known label. An unlabelled claim is a
// defect: the gate blocks it (see plan.go).
func (l EvidenceLabel) Valid() bool {
	switch l {
	case LabelDirect, LabelExtrapolation, LabelUnverified, LabelPreprint, LabelOpinion, LabelCaution:
		return true
	}
	return false
}

// String renders "[directa]" etc.; empty renders "[sin etiqueta]".
func (l EvidenceLabel) String() string {
	if l == "" {
		return "[sin etiqueta]"
	}
	return "[" + string(l) + "]"
}

// Strength ranks source types. Higher is stronger. Opinion is 0 and
// can never support a recommendation or a dose.
type Strength int

const (
	StrengthOpinion       Strength = iota // blogs, vendors, social, testimony
	StrengthSecondary                     // summaries of other people's work
	StrengthGrey                          // technical-pedagogical / grey literature
	StrengthPreprint                      // posted, not peer reviewed
	StrengthInstitutional                 // technical institution documents
	StrengthPrimary                       // primary studies
	StrengthReview                        // reviews
	StrengthMetaAnalysis                  // meta-analyses / systematic reviews
)

func (s Strength) String() string {
	switch s {
	case StrengthMetaAnalysis:
		return "metaanálisis"
	case StrengthReview:
		return "revisión"
	case StrengthPrimary:
		return "primario"
	case StrengthInstitutional:
		return "institucional"
	case StrengthGrey:
		return "gris"
	case StrengthPreprint:
		return "preprint"
	case StrengthSecondary:
		return "secundario"
	default:
		return "opinión"
	}
}

// ParseStrength maps a stored string back to a Strength.
func ParseStrength(s string) (Strength, bool) {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "metaanálisis", "metaanalisis", "meta-analysis", "meta":
		return StrengthMetaAnalysis, true
	case "revisión", "revision", "review":
		return StrengthReview, true
	case "primario", "primary":
		return StrengthPrimary, true
	case "institucional", "institutional":
		return StrengthInstitutional, true
	case "gris", "grey", "gray":
		return StrengthGrey, true
	case "preprint":
		return StrengthPreprint, true
	case "secundario", "secondary":
		return StrengthSecondary, true
	case "opinión", "opinion":
		return StrengthOpinion, true
	}
	return StrengthOpinion, false
}

// CanSupport reports whether evidence of this strength may, on its
// own, carry a recommendation/dose. Preprints and below may not.
func (s Strength) CanSupport() bool { return s >= StrengthInstitutional }

// Source is one opened-and-read reference. ConsultedAt is mandatory:
// a source without a consultation date is treated as not read.
type Source struct {
	ID          string        `json:"id"`
	CitationID  string        `json:"citation_id,omitempty"` // links to Citation.ID
	Title       string        `json:"title"`
	Label       EvidenceLabel `json:"label"`
	Strength    Strength      `json:"strength"`
	Lane        string        `json:"lane,omitempty"` // colombia|regional|mundial|institucional|juridico
	URL         string        `json:"url,omitempty"`
	DOI         string        `json:"doi,omitempty"`
	ConsultedAt time.Time     `json:"consulted_at"`
	// IndependentKey identifies the independent origin (publisher /
	// dataset / team). Two sources sharing a key do NOT triangulate
	// each other. Empty falls back to the source ID.
	IndependentKey string `json:"independent_key,omitempty"`
}

func (s Source) independentKey() string {
	if strings.TrimSpace(s.IndependentKey) != "" {
		return strings.ToLower(strings.TrimSpace(s.IndependentKey))
	}
	return "id:" + s.ID
}

// Claim is one factual assertion in a deliverable, with its label and
// the sources behind it. LoadBearing marks claims that carry a
// recommendation, a dose, or the conclusion: the gate is strictest
// with those (verified citation + triangulation + no retraction).
type Claim struct {
	ID          string        `json:"id"`
	Text        string        `json:"text"`
	Label       EvidenceLabel `json:"label"`
	SourceIDs   []string      `json:"source_ids,omitempty"`
	LoadBearing bool          `json:"load_bearing,omitempty"`
	// Negative marks a negative/null result. They are reported with
	// the same detail as positive ones; the flag only aids audits.
	Negative bool `json:"negative,omitempty"`
}

// Render returns the claim with its label prefix, e.g.
// "[extrapolación] La dosis X redujo Y un 12 %."
func (c Claim) Render() string {
	return c.Label.String() + " " + strings.TrimSpace(c.Text)
}

// StrongestStrength returns the strongest supporting source strength,
// or StrengthOpinion when the claim has no (known) sources.
func (c Claim) StrongestStrength(sources map[string]Source) Strength {
	best := StrengthOpinion
	for _, id := range c.SourceIDs {
		if s, ok := sources[id]; ok && s.Strength > best {
			best = s.Strength
		}
	}
	return best
}

// IndependentSources counts distinct independent origins behind the
// claim: the triangulation yardstick. A load-bearing figure needs
// >= 2 (primary source + independent confirmation).
func (c Claim) IndependentSources(sources map[string]Source) int {
	seen := map[string]bool{}
	for _, id := range c.SourceIDs {
		if s, ok := sources[id]; ok {
			seen[s.independentKey()] = true
		}
	}
	return len(seen)
}

// SortSources orders sources by strength (strongest first), then by
// consultation date, then title: presentation order for a report.
func SortSources(in []Source) []Source {
	out := append([]Source(nil), in...)
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].Strength != out[j].Strength {
			return out[i].Strength > out[j].Strength
		}
		if !out[i].ConsultedAt.Equal(out[j].ConsultedAt) {
			return out[i].ConsultedAt.Before(out[j].ConsultedAt)
		}
		return out[i].Title < out[j].Title
	})
	return out
}

// ValidateSource returns human-readable problems (empty = usable).
func ValidateSource(s Source) []string {
	var problems []string
	if strings.TrimSpace(s.ID) == "" {
		problems = append(problems, "fuente sin id")
	}
	if strings.TrimSpace(s.Title) == "" {
		problems = append(problems, fmt.Sprintf("fuente %q sin título", s.ID))
	}
	if !s.Label.Valid() {
		problems = append(problems, fmt.Sprintf("fuente %q sin etiqueta válida (%q)", s.ID, string(s.Label)))
	}
	if s.ConsultedAt.IsZero() {
		problems = append(problems, fmt.Sprintf("fuente %q sin fecha de consulta: se trata como no leída", s.ID))
	}
	if s.DOI != "" {
		if _, err := NormalizeDOI(s.DOI); err != nil {
			problems = append(problems, fmt.Sprintf("fuente %q con DOI inválido: %v", s.ID, err))
		}
	}
	if s.DOI == "" && strings.TrimSpace(s.URL) == "" {
		problems = append(problems, fmt.Sprintf("fuente %q sin DOI ni enlace estable", s.ID))
	}
	return problems
}
