package research

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"sort"
	"strings"
	"time"
)

// Budget is a hard, closed budget declared BEFORE investigating.
// MaxTokens defaults to 0: research here is local/deterministic and
// any model spend must be raised explicitly by the caller. Exceeding
// any cap fails closed — deliver partial, mark what is missing.
type Budget struct {
	MaxSearchesPerFront int `json:"max_searches_per_front"` // house range 8–12
	MaxSteps            int `json:"max_steps,omitempty"`
	MaxSources          int `json:"max_sources,omitempty"`
	MaxTokens           int `json:"max_tokens"` // 0 = no model spend allowed
}

// DefaultBudget: 10 searches per front, 0 tokens.
func DefaultBudget() Budget {
	return Budget{MaxSearchesPerFront: 10, MaxSteps: 60, MaxSources: 80, MaxTokens: 0}
}

// FrontState: a stuck front is cancelled and the rest continue; the
// cancellation and its reason stay on record.
type FrontState string

const (
	FrontPending   FrontState = "pendiente"
	FrontActive    FrontState = "activo"
	FrontDone      FrontState = "hecho"
	FrontCancelled FrontState = "cancelado"
)

// Front is one non-overlapping research front with its own question.
type Front struct {
	ID           string     `json:"id"`
	Question     string     `json:"question"`
	Scope        string     `json:"scope,omitempty"`
	State        FrontState `json:"state"`
	SearchesUsed int        `json:"searches_used"`
	CancelReason string     `json:"cancel_reason,omitempty"`
}

// SearchEntry is one line of the search log (bitácora): lane, exact
// query string, hits, selected. A "not found" must carry its
// consequence (what gets corrected, measured, excluded, or piloted).
type SearchEntry struct {
	At          time.Time `json:"at"`
	FrontID     string    `json:"front_id,omitempty"`
	Lane        string    `json:"lane"` // colombia|regional|mundial|institucional|juridico
	Database    string    `json:"database"`
	Query       string    `json:"query"` // exact string used
	Results     int       `json:"results"`
	Selected    int       `json:"selected"`
	NotFound    string    `json:"not_found,omitempty"`
	Consequence string    `json:"consequence,omitempty"`
}

// Plan is a budgeted, checkpointable investigation. Question and
// DecisionCriterion ("what would change in the recommendation
// depending on the answer") are written before searching.
type Plan struct {
	ID                string        `json:"id"`
	Question          string        `json:"question"`
	DecisionCriterion string        `json:"decision_criterion"`
	Budget            Budget        `json:"budget"`
	Fronts            []Front       `json:"fronts"`
	Searches          []SearchEntry `json:"searches,omitempty"`
	StepsUsed         int           `json:"steps_used"`
	SourcesUsed       int           `json:"sources_used"`
	TokensUsed        int           `json:"tokens_used"`
	// Saturation: two consecutive passes with no new pertinent
	// primary sources close the search, and saturation is declared.
	EmptyPasses int       `json:"empty_passes"`
	Saturated   bool      `json:"saturated,omitempty"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// NewPlan builds a plan with defaults filled in. Fronts should be
// 3–5 non-overlapping for a large investigation; Validate reports
// deviations instead of silently accepting a badly split plan.
func NewPlan(id, question, decisionCriterion string, fronts []Front, budget Budget) Plan {
	if budget.MaxSearchesPerFront <= 0 {
		budget.MaxSearchesPerFront = DefaultBudget().MaxSearchesPerFront
	}
	now := time.Now()
	for i := range fronts {
		if fronts[i].State == "" {
			fronts[i].State = FrontPending
		}
	}
	return Plan{
		ID: id, Question: question, DecisionCriterion: decisionCriterion,
		Budget: budget, Fronts: fronts, CreatedAt: now, UpdatedAt: now,
	}
}

// Validate returns plan problems (empty = ready to run).
func (p Plan) Validate() []string {
	var problems []string
	if strings.TrimSpace(p.Question) == "" {
		problems = append(problems, "sin pregunta exacta: no se investiga a ciegas")
	}
	if strings.TrimSpace(p.DecisionCriterion) == "" {
		problems = append(problems, "sin criterio de decisión: qué cambiaría según la respuesta")
	}
	if len(p.Fronts) == 0 {
		problems = append(problems, "sin frentes: descomponer antes de buscar")
	}
	if len(p.Fronts) > 5 {
		problems = append(problems, fmt.Sprintf("%d frentes > 5: el plan está mal partido", len(p.Fronts)))
	}
	seen := map[string]bool{}
	seenQ := map[string]bool{}
	for _, f := range p.Fronts {
		if strings.TrimSpace(f.ID) == "" || strings.TrimSpace(f.Question) == "" {
			problems = append(problems, "frente sin id o sin pregunta")
			continue
		}
		if seen[f.ID] {
			problems = append(problems, fmt.Sprintf("frente duplicado: %s", f.ID))
		}
		seen[f.ID] = true
		q := fold(f.Question)
		if seenQ[q] {
			problems = append(problems, fmt.Sprintf("frentes solapados (misma pregunta): %s", f.ID))
		}
		seenQ[q] = true
	}
	if p.Budget.MaxSearchesPerFront < 1 {
		problems = append(problems, "presupuesto de búsquedas por frente no declarado")
	}
	if p.Budget.MaxTokens < 0 {
		problems = append(problems, "presupuesto de tokens negativo")
	}
	return problems
}

var ErrBudgetExhausted = errors.New("research: presupuesto agotado")

func (p *Plan) front(id string) *Front {
	for i := range p.Fronts {
		if p.Fronts[i].ID == id {
			return &p.Fronts[i]
		}
	}
	return nil
}

// SpendSearch charges one search to a front, failing closed at the
// cap: the counter never exceeds the budget, and a cancelled/done
// front cannot spend.
func (p *Plan) SpendSearch(frontID string) error {
	f := p.front(frontID)
	if f == nil {
		return fmt.Errorf("research: frente desconocido %q", frontID)
	}
	if f.State == FrontCancelled || f.State == FrontDone {
		return fmt.Errorf("research: frente %s está %s y no gasta", frontID, f.State)
	}
	if f.SearchesUsed >= p.Budget.MaxSearchesPerFront {
		return fmt.Errorf("%w: frente %s llegó a %d búsquedas; entregar parcial y marcar lo que falta",
			ErrBudgetExhausted, frontID, p.Budget.MaxSearchesPerFront)
	}
	f.SearchesUsed++
	f.State = FrontActive
	p.UpdatedAt = time.Now()
	return nil
}

// SpendStep / SpendSource / SpendTokens charge the global caps.
// SpendTokens with MaxTokens=0 (default) always fails closed: that
// is the 0-token guarantee, not a suggestion.
func (p *Plan) SpendStep() error {
	if p.Budget.MaxSteps > 0 && p.StepsUsed >= p.Budget.MaxSteps {
		return fmt.Errorf("%w: pasos %d", ErrBudgetExhausted, p.Budget.MaxSteps)
	}
	p.StepsUsed++
	p.UpdatedAt = time.Now()
	return nil
}

func (p *Plan) SpendSource() error {
	if p.Budget.MaxSources > 0 && p.SourcesUsed >= p.Budget.MaxSources {
		return fmt.Errorf("%w: fuentes %d", ErrBudgetExhausted, p.Budget.MaxSources)
	}
	p.SourcesUsed++
	p.UpdatedAt = time.Now()
	return nil
}

func (p *Plan) SpendTokens(n int) error {
	if n < 0 {
		return fmt.Errorf("research: tokens negativos")
	}
	if p.TokensUsed+n > p.Budget.MaxTokens {
		return fmt.Errorf("%w: tokens %d+%d > %d (local primero, 0 tokens por defecto)",
			ErrBudgetExhausted, p.TokensUsed, n, p.Budget.MaxTokens)
	}
	p.TokensUsed += n
	p.UpdatedAt = time.Now()
	return nil
}

// LogSearch appends to the bitácora and charges the front. A
// not-found without consequence is rejected: an undocumented void
// just gets re-searched later.
func (p *Plan) LogSearch(e SearchEntry) error {
	if strings.TrimSpace(e.Query) == "" || strings.TrimSpace(e.Database) == "" {
		return fmt.Errorf("research: bitácora exige base y cadena exacta de búsqueda")
	}
	if e.NotFound != "" && strings.TrimSpace(e.Consequence) == "" {
		return fmt.Errorf("research: «no encontrado» sin consecuencia escrita")
	}
	if e.FrontID != "" {
		if err := p.SpendSearch(e.FrontID); err != nil {
			return err
		}
	}
	if e.At.IsZero() {
		e.At = time.Now()
	}
	p.Searches = append(p.Searches, e)
	p.UpdatedAt = time.Now()
	return nil
}

// CancelFront cuts a stuck front; the rest continue.
func (p *Plan) CancelFront(frontID, reason string) error {
	f := p.front(frontID)
	if f == nil {
		return fmt.Errorf("research: frente desconocido %q", frontID)
	}
	if strings.TrimSpace(reason) == "" {
		return fmt.Errorf("research: cancelar exige motivo anotado")
	}
	f.State = FrontCancelled
	f.CancelReason = reason
	p.UpdatedAt = time.Now()
	return nil
}

// CompleteFront marks a front done.
func (p *Plan) CompleteFront(frontID string) error {
	f := p.front(frontID)
	if f == nil {
		return fmt.Errorf("research: frente desconocido %q", frontID)
	}
	f.State = FrontDone
	p.UpdatedAt = time.Now()
	return nil
}

// RecordPass registers one full lane pass; two consecutive passes
// with zero new pertinent primary sources declare saturation.
func (p *Plan) RecordPass(newPrimarySources int) bool {
	if newPrimarySources > 0 {
		p.EmptyPasses = 0
		p.Saturated = false
	} else {
		p.EmptyPasses++
		if p.EmptyPasses >= 2 {
			p.Saturated = true
		}
	}
	p.UpdatedAt = time.Now()
	return p.Saturated
}

// Remaining is a deterministic budget snapshot (0 tokens to compute).
func (p Plan) Remaining() map[string]int {
	out := map[string]int{
		"tokens": p.Budget.MaxTokens - p.TokensUsed,
	}
	if p.Budget.MaxSteps > 0 {
		out["pasos"] = p.Budget.MaxSteps - p.StepsUsed
	}
	if p.Budget.MaxSources > 0 {
		out["fuentes"] = p.Budget.MaxSources - p.SourcesUsed
	}
	for _, f := range p.Fronts {
		out["busquedas:"+f.ID] = p.Budget.MaxSearchesPerFront - f.SearchesUsed
	}
	return out
}

// Checkpoint is the resumable state of an investigation: plan +
// evidence + verdicts + conflicts/gaps. It stores research state
// only — never private-brain content, credentials, or chat text.
type Checkpoint struct {
	SchemaVersion int                        `json:"schema_version"`
	Plan          Plan                       `json:"plan"`
	Sources       []Source                   `json:"sources,omitempty"`
	Claims        []Claim                    `json:"claims,omitempty"`
	Citations     []Citation                 `json:"citations,omitempty"`
	Verdicts      map[string]VerifyResult    `json:"verdicts,omitempty"`    // by citation ID
	Retractions   map[string]RetractionEntry `json:"retractions,omitempty"` // by normalized DOI
	Conflicts     []string                   `json:"conflicts,omitempty"`
	Gaps          []string                   `json:"gaps,omitempty"`
	SavedAt       time.Time                  `json:"saved_at"`
}

// SaveCheckpoint writes atomically (0600) so a crash mid-write never
// leaves a torn checkpoint.
func SaveCheckpoint(path string, cp Checkpoint) error {
	cp.SchemaVersion = 1
	cp.SavedAt = time.Now()
	data, err := json.MarshalIndent(cp, "", "  ")
	if err != nil {
		return err
	}
	return writeAtomic0600(path, append(data, '\n'))
}

// LoadCheckpoint resumes a checkpoint. Missing file is an error the
// caller distinguishes with os.IsNotExist; corrupt JSON fails loud.
func LoadCheckpoint(path string) (Checkpoint, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return Checkpoint{}, err
	}
	var cp Checkpoint
	if err := json.Unmarshal(data, &cp); err != nil {
		return Checkpoint{}, fmt.Errorf("checkpoint corrupto en %s: %w", path, err)
	}
	if cp.SchemaVersion != 1 {
		return Checkpoint{}, fmt.Errorf("checkpoint %s: schema_version %d no soportada", path, cp.SchemaVersion)
	}
	return cp, nil
}

// GateResult is the citation gate verdict. Pass=false means the
// deliverable must not close: Blockers say exactly why, Warnings are
// printed in the deliverable (conflicts/gaps are never smoothed).
type GateResult struct {
	Pass     bool     `json:"pass"`
	Blockers []string `json:"blockers,omitempty"`
	Warnings []string `json:"warnings,omitempty"`
}

// Gate is the assembly gate (puerta de citas). Rules, all local:
//   - plan valid; every front done or cancelled with reason;
//   - every claim labelled; opinion never carries a claim alone;
//   - load-bearing claims: strongest source can support, >=2
//     independent sources (triangulation), no [por verificar] /
//     [opinión] label, and every cited source has a verified
//     citation whose DOI is checked clean-or-corrected (retracted,
//     not-found, concern, or unknown/stale-unchecked blocks);
//   - any retracted/not-found DOI cited anywhere blocks;
//   - sources need consultation dates and stable links;
//   - conflicts/gaps lists must be present (may be explicitly
//     "ninguno" via a single entry, but not absent) to close.
func Gate(cp Checkpoint) GateResult {
	var blockers, warnings []string
	for _, problem := range cp.Plan.Validate() {
		blockers = append(blockers, "plan: "+problem)
	}
	for _, f := range cp.Plan.Fronts {
		switch f.State {
		case FrontDone:
		case FrontCancelled:
			if strings.TrimSpace(f.CancelReason) == "" {
				blockers = append(blockers, fmt.Sprintf("frente %s cancelado sin motivo", f.ID))
			} else {
				warnings = append(warnings, fmt.Sprintf("frente %s cancelado: %s", f.ID, f.CancelReason))
			}
		default:
			blockers = append(blockers, fmt.Sprintf("frente %s sigue %s: no se cierra a medias sin declararlo", f.ID, f.State))
		}
	}
	sources := map[string]Source{}
	for _, s := range cp.Sources {
		sources[s.ID] = s
		for _, problem := range ValidateSource(s) {
			blockers = append(blockers, problem)
		}
		// Retracted / not-found anywhere blocks, load-bearing or not.
		if s.DOI != "" {
			if doi, err := NormalizeDOI(s.DOI); err == nil {
				if entry, ok := cp.Retractions[doi]; ok && entry.Status.BlocksCitation() {
					blockers = append(blockers, fmt.Sprintf("fuente %q cita un DOI %s (%s): no se cita como respaldo", s.ID, entry.Status, doi))
				}
			}
		}
	}
	citations := map[string]Citation{}
	for _, c := range cp.Citations {
		citations[c.ID] = c
	}
	for _, claim := range cp.Claims {
		prefix := fmt.Sprintf("afirmación %q", claim.ID)
		if !claim.Label.Valid() {
			blockers = append(blockers, prefix+" sin etiqueta de evidencia válida")
		}
		if len(claim.SourceIDs) == 0 {
			if claim.LoadBearing {
				blockers = append(blockers, prefix+" sostiene recomendación/dosis sin ninguna fuente")
			} else {
				warnings = append(warnings, prefix+" sin fuentes: queda [por verificar] con motivo")
			}
			continue
		}
		for _, sid := range claim.SourceIDs {
			if _, ok := sources[sid]; !ok {
				blockers = append(blockers, fmt.Sprintf("%s cita una fuente desconocida %q", prefix, sid))
			}
		}
		strongest := claim.StrongestStrength(sources)
		if strongest == StrengthOpinion {
			blockers = append(blockers, prefix+" solo tiene opinión detrás: la opinión es contexto, nunca evidencia")
		}
		if claim.Label == LabelPreprint || strongest == StrengthPreprint {
			warnings = append(warnings, prefix+" apoyada en preprint: sin fuerza de revisión por pares")
		}
		if !claim.LoadBearing {
			if claim.Label == LabelUnverified {
				warnings = append(warnings, prefix+" [por verificar]: no sostiene ninguna recomendación")
			}
			continue
		}
		// Load-bearing: the strict rules.
		if claim.Label == LabelUnverified || claim.Label == LabelOpinion || claim.Label == LabelCaution {
			blockers = append(blockers, fmt.Sprintf("%s es de carga pero va etiquetada %s", prefix, claim.Label))
		}
		if !strongest.CanSupport() {
			blockers = append(blockers, fmt.Sprintf("%s es de carga y su fuente más fuerte es %s: no sostiene dosis ni recomendación", prefix, strongest))
		}
		if n := claim.IndependentSources(sources); n < 2 {
			blockers = append(blockers, fmt.Sprintf("%s es de carga sin triangulación: %d fuente(s) independiente(s), se exigen 2", prefix, n))
		}
		for _, sid := range claim.SourceIDs {
			s, ok := sources[sid]
			if !ok {
				continue
			}
			if s.CitationID == "" {
				blockers = append(blockers, fmt.Sprintf("%s: fuente %q sin cita verificable enlazada", prefix, sid))
				continue
			}
			verdict, ok := cp.Verdicts[s.CitationID]
			if !ok || !verdict.Citable() {
				status := CitationUnverifiable
				if ok {
					status = verdict.Status
				}
				blockers = append(blockers, fmt.Sprintf("%s: cita %q no verificada (%s%s)", prefix, s.CitationID, status, verdict.Mark()))
			}
			if s.DOI != "" {
				doi, err := NormalizeDOI(s.DOI)
				if err != nil {
					blockers = append(blockers, fmt.Sprintf("%s: fuente %q DOI inválido", prefix, sid))
					continue
				}
				entry, ok := cp.Retractions[doi]
				switch {
				case !ok || entry.Status == StatusUnknown:
					blockers = append(blockers, fmt.Sprintf("%s: DOI %s sin chequeo de retractación", prefix, doi))
				case entry.Status == StatusConcern:
					blockers = append(blockers, fmt.Sprintf("%s: DOI %s con expresión de preocupación", prefix, doi))
				case entry.Status == StatusCorrected:
					warnings = append(warnings, fmt.Sprintf("%s: DOI %s corregido; usar la versión corregida", prefix, doi))
				}
			}
		}
	}
	if len(cp.Conflicts) == 0 {
		blockers = append(blockers, "sin lista de conflictos entre fuentes: una entrega sin esa lista se devuelve")
	}
	if len(cp.Gaps) == 0 {
		blockers = append(blockers, "sin lista de huecos sin resolver: una entrega sin esa lista se devuelve")
	}
	if !cp.Plan.Saturated {
		warnings = append(warnings, "búsqueda no declarada saturada (2 pasadas sin primarias nuevas)")
	}
	sort.Strings(blockers)
	sort.Strings(warnings)
	return GateResult{Pass: len(blockers) == 0, Blockers: blockers, Warnings: warnings}
}
