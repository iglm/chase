package research

import (
	"fmt"
	"regexp"
	"strings"
	"time"
	"unicode"
)

// Citation is a bibliography entry as written in a draft. It is only
// citable once Verify has matched it against a real record (Crossref,
// publisher page, or regional index) — never from memory.
type Citation struct {
	ID      string   `json:"id"`
	DOI     string   `json:"doi,omitempty"`
	Title   string   `json:"title"`
	Authors []string `json:"authors,omitempty"` // "Apellido, Nombre" or "Apellido N"
	Year    int      `json:"year,omitempty"`
	Journal string   `json:"journal,omitempty"`
	Volume  string   `json:"volume,omitempty"`
	Pages   string   `json:"pages,omitempty"`
	URL     string   `json:"url,omitempty"`
	// VerifiedVia names the route that confirmed authorship/metadata:
	// "crossref" | "editorial" | "scielo" | "redalyc" | ... Empty =
	// unverified. Authorship unverifiable by every route means the
	// source is excluded from the bibliography, not cited with hope.
	VerifiedVia string    `json:"verified_via,omitempty"`
	ConsultedAt time.Time `json:"consulted_at,omitempty"`
}

// Record is the ground-truth metadata fetched from Crossref or an
// equivalent index. Same shape as Citation so Verify can diff them.
type Record struct {
	DOI     string   `json:"doi"`
	Title   string   `json:"title"`
	Authors []string `json:"authors,omitempty"`
	Year    int      `json:"year,omitempty"`
	Journal string   `json:"journal,omitempty"`
	Volume  string   `json:"volume,omitempty"`
	Pages   string   `json:"pages,omitempty"`
}

// CitationStatus is the verdict of Verify.
type CitationStatus string

const (
	CitationVerified     CitationStatus = "verificada"
	CitationMismatch     CitationStatus = "discrepancia"   // record exists, fields disagree
	CitationNotFound     CitationStatus = "no_localizada"  // no record: mark † with reason
	CitationUnverifiable CitationStatus = "no_verificable" // no DOI/URL or malformed DOI
)

// VerifyResult carries the verdict plus every field mismatch, so the
// assembler fixes metadata instead of guessing. Score is title
// similarity in [0,1].
type VerifyResult struct {
	CitationID string         `json:"citation_id"`
	DOI        string         `json:"doi,omitempty"`
	Status     CitationStatus `json:"status"`
	Score      float64        `json:"score"`
	Mismatches []string       `json:"mismatches,omitempty"`
	Reason     string         `json:"reason,omitempty"`
}

// Mark returns the house dagger for unlocatable references: "†" for
// not-found/unverifiable, "" otherwise. The reason must be printed
// next to it in the deliverable, never softened.
func (r VerifyResult) Mark() string {
	if r.Status == CitationNotFound || r.Status == CitationUnverifiable {
		return "†"
	}
	return ""
}

// Citable reports whether the citation may enter a bibliography.
func (r VerifyResult) Citable() bool { return r.Status == CitationVerified }

var doiPattern = regexp.MustCompile(`^10\.\d{4,9}/\S+$`)

// NormalizeDOI strips resolver prefixes ("https://doi.org/", "doi:")
// and lowercases. Pass DOIs raw (unescaped) everywhere: a pre-escaped
// DOI produces false 404s upstream.
func NormalizeDOI(raw string) (string, error) {
	s := strings.TrimSpace(raw)
	lower := strings.ToLower(s)
	for _, prefix := range []string{"https://doi.org/", "http://doi.org/", "https://dx.doi.org/", "http://dx.doi.org/", "doi.org/", "doi:"} {
		if strings.HasPrefix(lower, prefix) {
			s = s[len(prefix):]
			break
		}
	}
	s = strings.TrimSpace(strings.TrimSuffix(s, "."))
	s = strings.ToLower(s)
	if !doiPattern.MatchString(s) {
		return "", fmt.Errorf("DOI inválido: %q", raw)
	}
	// Trailing punctuation from prose (".../abc).") is not part of it,
	// but parentheses inside a DOI are legal; only trim a lone closer.
	if strings.HasSuffix(s, ")") && !strings.Contains(s, "(") {
		s = strings.TrimSuffix(s, ")")
	}
	return s, nil
}

// fold lowercases, strips accents (Latin-1 + common ligatures) and
// punctuation, and collapses whitespace, for metadata comparison.
func fold(s string) string {
	var b strings.Builder
	for _, r := range strings.ToLower(s) {
		switch r {
		case 'á', 'à', 'ä', 'â', 'ã', 'å':
			r = 'a'
		case 'é', 'è', 'ë', 'ê':
			r = 'e'
		case 'í', 'ì', 'ï', 'î':
			r = 'i'
		case 'ó', 'ò', 'ö', 'ô', 'õ':
			r = 'o'
		case 'ú', 'ù', 'ü', 'û':
			r = 'u'
		case 'ñ':
			r = 'n'
		case 'ç':
			r = 'c'
		case 'ß':
			b.WriteString("ss")
			continue
		}
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			b.WriteRune(r)
		} else {
			b.WriteByte(' ')
		}
	}
	return strings.Join(strings.Fields(b.String()), " ")
}

// TitleSimilarity is token Jaccard over folded titles, in [0,1].
func TitleSimilarity(a, b string) float64 {
	ta := map[string]bool{}
	for _, t := range strings.Fields(fold(a)) {
		ta[t] = true
	}
	tb := map[string]bool{}
	for _, t := range strings.Fields(fold(b)) {
		tb[t] = true
	}
	if len(ta) == 0 || len(tb) == 0 {
		return 0
	}
	inter := 0
	for t := range ta {
		if tb[t] {
			inter++
		}
	}
	union := len(ta) + len(tb) - inter
	return float64(inter) / float64(union)
}

// surnameTokens extracts comparable surname tokens from
// "Apellido1 Apellido2, Nombre", "Nombre Apellido" or "Apellido N".
// Compound Hispanic surnames survive: "Tabares Franco, Lucas Mateo"
// and "Lucas Mateo Tabares Franco" must match.
func surnameTokens(author string) []string {
	a := strings.TrimSpace(author)
	if i := strings.Index(a, ","); i >= 0 {
		return strings.Fields(fold(a[:i]))
	}
	fields := strings.Fields(fold(a))
	if len(fields) == 0 {
		return nil
	}
	// "Apellido N": a trailing single-letter token is an initial.
	if len(fields) > 1 && len(fields[len(fields)-1]) == 1 {
		return fields[:1]
	}
	// "Nombre Apellido1 Apellido2": the surname may be the last one
	// or two tokens; keep both candidates, matching decides.
	if len(fields) > 2 {
		return fields[len(fields)-2:]
	}
	return fields[len(fields)-1:]
}

// sameFirstAuthor reports whether two first-author strings plausibly
// name the same person: the final surname token must agree and at
// least one surname token must be shared. A record that keeps only
// the last surname ("... Franco") still matches the full compound
// form, while a genuinely different author does not.
func sameFirstAuthor(a, b string) bool {
	ta, tb := surnameTokens(a), surnameTokens(b)
	if len(ta) == 0 || len(tb) == 0 {
		return false
	}
	// Both sides carry a compound surname: both tokens must agree
	// ("Pérez López" is not "García López" just for sharing López).
	if len(ta) >= 2 && len(tb) >= 2 {
		return ta[len(ta)-2] == tb[len(tb)-2] && ta[len(ta)-1] == tb[len(tb)-1]
	}
	// One side keeps a single surname: it must appear in the other
	// ("Tabares Franco, Lucas" vs "Lucas Franco" / "Lucas Tabares").
	shorter, longer := ta, tb
	if len(tb) < len(ta) {
		shorter, longer = tb, ta
	}
	for _, t := range longer {
		if t == shorter[len(shorter)-1] {
			return true
		}
	}
	return false
}

// Verify diffs a draft citation against a fetched record. rec == nil
// means the lookup found nothing (not-found, †). It checks DOI,
// title (Jaccard >= 0.80), first-author surname, author count, year,
// and — when both sides carry them — journal, volume and pages:
// delegates can read the source and still copy metadata wrong, and
// the assembly gate exists to catch exactly that.
func Verify(c Citation, rec *Record) VerifyResult {
	res := VerifyResult{CitationID: c.ID}
	doi := ""
	if strings.TrimSpace(c.DOI) != "" {
		normalized, err := NormalizeDOI(c.DOI)
		if err != nil {
			res.Status = CitationUnverifiable
			res.Reason = err.Error()
			return res
		}
		doi = normalized
	}
	res.DOI = doi
	if doi == "" && strings.TrimSpace(c.URL) == "" {
		res.Status = CitationUnverifiable
		res.Reason = "sin DOI ni enlace estable: no se puede verificar"
		return res
	}
	if rec == nil {
		res.Status = CitationNotFound
		res.Reason = "sin registro en la fuente consultada (Crossref/editorial/índice)"
		return res
	}
	if doi != "" && rec.DOI != "" {
		if recDOI, err := NormalizeDOI(rec.DOI); err == nil && recDOI != doi {
			res.Mismatches = append(res.Mismatches, fmt.Sprintf("DOI: borrador %s vs registro %s", doi, recDOI))
		}
	}
	res.Score = TitleSimilarity(c.Title, rec.Title)
	if res.Score < 0.80 {
		res.Mismatches = append(res.Mismatches, fmt.Sprintf("título: similitud %.2f < 0.80 (%q vs %q)", res.Score, c.Title, rec.Title))
	}
	if len(c.Authors) == 0 {
		res.Mismatches = append(res.Mismatches, "autoría ausente en el borrador: no verificable")
	} else if len(rec.Authors) == 0 {
		res.Mismatches = append(res.Mismatches, "autoría ausente en el registro: no verificable por esta vía")
	} else {
		if !sameFirstAuthor(c.Authors[0], rec.Authors[0]) {
			res.Mismatches = append(res.Mismatches, fmt.Sprintf("primer autor: %q vs %q", c.Authors[0], rec.Authors[0]))
		}
		if len(c.Authors) != len(rec.Authors) {
			res.Mismatches = append(res.Mismatches, fmt.Sprintf("número de autores: %d vs %d", len(c.Authors), len(rec.Authors)))
		}
	}
	if c.Year != 0 && rec.Year != 0 && c.Year != rec.Year {
		res.Mismatches = append(res.Mismatches, fmt.Sprintf("año: %d vs %d", c.Year, rec.Year))
	}
	if c.Journal != "" && rec.Journal != "" && TitleSimilarity(c.Journal, rec.Journal) < 0.60 {
		res.Mismatches = append(res.Mismatches, fmt.Sprintf("revista: %q vs %q", c.Journal, rec.Journal))
	}
	if c.Volume != "" && rec.Volume != "" && fold(c.Volume) != fold(rec.Volume) {
		res.Mismatches = append(res.Mismatches, fmt.Sprintf("volumen: %q vs %q", c.Volume, rec.Volume))
	}
	if c.Pages != "" && rec.Pages != "" && fold(c.Pages) != fold(rec.Pages) {
		res.Mismatches = append(res.Mismatches, fmt.Sprintf("páginas: %q vs %q", c.Pages, rec.Pages))
	}
	if len(res.Mismatches) > 0 {
		res.Status = CitationMismatch
		res.Reason = "el registro existe pero los metadatos no coinciden; corregir contra la fuente"
		return res
	}
	res.Status = CitationVerified
	return res
}

// Bibliography returns only citable citations (verified), in input
// order, plus the excluded ones with their verdicts. Excluded
// references are never silently dropped: the caller prints them with
// † and reason, or annotates the exclusion in the search log.
func Bibliography(citations []Citation, results map[string]VerifyResult) (citable []Citation, excluded []VerifyResult) {
	for _, c := range citations {
		r, ok := results[c.ID]
		if ok && r.Citable() {
			citable = append(citable, c)
		} else if ok {
			excluded = append(excluded, r)
		} else {
			excluded = append(excluded, VerifyResult{
				CitationID: c.ID, Status: CitationUnverifiable,
				Reason: "nunca se verificó contra un registro",
			})
		}
	}
	return citable, excluded
}
