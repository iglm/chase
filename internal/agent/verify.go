package agent

// Verificador determinista (Fase 1): antes de entregar, revisa la
// respuesta contra la evidencia realmente entregada al modelo.
// No reescribe el texto del modelo: devuelve defectos tipados y una
// versión marcada con el aviso al final. 0 tokens, sin red.

import (
	"fmt"
	"math"
	"regexp"
	"strconv"
	"strings"

	"github.com/iglm/chase/internal/memory"
	"github.com/iglm/chase/internal/workstyle"
)

// VerifyEvidence is everything the model was actually given:
// citation ids ([vault:x], [brain:x], [tool:x]), URLs and the raw
// evidence text figures must trace back to.
type VerifyEvidence struct {
	Citations []string
	URLs      []string
	Text      string
}

// VerifyDefect is one typed finding.
type VerifyDefect struct {
	Kind   string // cita_no_verificada | url_no_verificada | cifra_no_verificada | formato | secreto
	Detail string
}

// VerifyResult: OK when no defects; Marked is the answer plus a
// plain warning footer when defects exist (answer untouched above).
type VerifyResult struct {
	OK      bool
	Defects []VerifyDefect
	Marked  string
}

var (
	verifyCiteRe   = regexp.MustCompile(`\[(vault|brain|tool):([^\]\s]+)\]`)
	verifyURLRe    = regexp.MustCompile(`https?://[^\s<>"')\]]+`)
	verifyAmountRe = regexp.MustCompile(`(?i)(?:\$|COP|USD|€)\s?\d[\d.,]*|\d[\d.,]*\s?(?:%|por ciento|kg|kilos?|toneladas?|hectáreas?|ha\b|litros?|ml|gramos?|g\b|días?|meses|años)`)
	verifyDateRe   = regexp.MustCompile(`\b\d{1,2}/\d{1,2}/\d{2,4}\b|\b\d{4}-\d{2}-\d{2}\b`)
)

func digitsOnly(s string) string {
	var b strings.Builder
	for _, r := range s {
		if r >= '0' && r <= '9' {
			b.WriteRune(r)
		}
	}
	return b.String()
}

// Verify checks citations, URLs, figures, basic format and secret
// leakage of answer against evidence.
func Verify(answer string, ev VerifyEvidence) VerifyResult {
	var defects []VerifyDefect
	cites := map[string]bool{}
	for _, c := range ev.Citations {
		cites[strings.TrimSpace(c)] = true
	}
	for _, m := range verifyCiteRe.FindAllString(answer, -1) {
		if !cites[m] && !strings.Contains(ev.Text, m) {
			defects = append(defects, VerifyDefect{"cita_no_verificada", m})
		}
	}
	urls := map[string]bool{}
	for _, u := range ev.URLs {
		urls[strings.TrimRight(u, ".,;:")] = true
	}
	for _, u := range verifyURLRe.FindAllString(answer, -1) {
		u = strings.TrimRight(u, ".,;:")
		if !urls[u] && !strings.Contains(ev.Text, u) {
			defects = append(defects, VerifyDefect{"url_no_verificada", u})
		}
	}
	evDigits := digitsOnly(ev.Text)
	seenFig := map[string]bool{}
	for _, re := range []*regexp.Regexp{verifyAmountRe, verifyDateRe} {
		for _, fig := range re.FindAllString(answer, -1) {
			fig = strings.TrimSpace(fig)
			d := digitsOnly(fig)
			if d == "" || seenFig[fig] {
				continue
			}
			seenFig[fig] = true
			if !strings.Contains(ev.Text, fig) && !strings.Contains(evDigits, d) && !figureBackedByEvidence(fig, ev.Text) {
				defects = append(defects, VerifyDefect{"cifra_no_verificada", fig})
			}
		}
	}
	trimmed := strings.TrimSpace(answer)
	if trimmed == "" {
		defects = append(defects, VerifyDefect{"formato", "respuesta vacía"})
	}
	if strings.Count(answer, "```")%2 != 0 {
		defects = append(defects, VerifyDefect{"formato", "bloque de código sin cerrar"})
	}
	for _, ph := range []string{"TODO", "XXX", "[insert", "Lorem ipsum", "{nombre}", "<completar"} {
		if strings.Contains(answer, ph) {
			defects = append(defects, VerifyDefect{"formato", "marcador sin completar: " + ph})
		}
	}
	if memory.LooksSecretText(answer) {
		defects = append(defects, VerifyDefect{"secreto", "la respuesta contiene algo con forma de secreto; no entregar sin revisar"})
	}
	res := VerifyResult{OK: len(defects) == 0, Defects: defects, Marked: answer}
	if len(defects) > 0 {
		var b strings.Builder
		b.WriteString(answer)
		b.WriteString("\n\n⚠️ Verificación local: ")
		parts := make([]string, len(defects))
		for i, d := range defects {
			parts[i] = fmt.Sprintf("%s (%s)", strings.ReplaceAll(d.Kind, "_", " "), d.Detail)
		}
		b.WriteString(strings.Join(parts, "; "))
		b.WriteString(". Trátalo como no verificado hasta contrastarlo.")
		res.Marked = b.String()
	}
	return res
}

// VerifyWithCritique is the Fase 3 delivery gate for complex
// requests: deterministic verification first, then the internal
// six-role self-critique (budget-bounded). Only the marked answer,
// one Pensamientos line and the Informe de Mejoras are visible;
// role notes never leave the process. Simple requests return the
// plain Verify result untouched, with no extra noise or cost.
func VerifyWithCritique(request, answer string, ev VerifyEvidence,
	budgetRemainingUSD, costPerRoundUSD float64,
	improve workstyle.Improver) (VerifyResult, string) {
	res := Verify(answer, ev)
	if !workstyle.IsComplexRequest(request) {
		return res, ""
	}
	defects := make([]string, len(res.Defects))
	for i, d := range res.Defects {
		defects[i] = d.Kind + ": " + d.Detail
	}
	c := workstyle.SelfCritique(workstyle.CritiqueInput{
		Request: request, Draft: answer, Defects: defects,
		BudgetRemainingUSD: budgetRemainingUSD,
		CostPerRoundUSD:    costPerRoundUSD, Improve: improve,
	})
	if c.Final != answer {
		// Improved draft re-verified before delivery: an improvement
		// round never smuggles an unverified citation or figure.
		res = Verify(c.Final, ev)
	}
	visible := c.PensamientosLine() + c.InformeMejoras()
	return res, visible
}

var verifyNumberRe = regexp.MustCompile(`\d+(?:[.,]\d+)?`)

// figureBackedByEvidence: a percentage derived from evidence
// figures (10.4 of 104 = 10%) or a rounding of an evidence
// figure is backed, not invented (Ola 1 real failure: correct
// «10%» was flagged). Only figures with no support at all flag.
func figureBackedByEvidence(fig, evText string) bool {
	nums := []float64{}
	for _, m := range verifyNumberRe.FindAllString(evText, -1) {
		if v, err := strconv.ParseFloat(strings.Replace(m, ",", ".", 1), 64); err == nil {
			nums = append(nums, v)
		}
	}
	m := verifyNumberRe.FindString(fig)
	if m == "" || len(nums) == 0 {
		return false
	}
	val, err := strconv.ParseFloat(strings.Replace(m, ",", ".", 1), 64)
	if err != nil {
		return false
	}
	// Rounding of an evidence figure (95.06 -> 95, 10.4 -> 10).
	for _, n := range nums {
		if math.Abs(n-val) <= 0.5 {
			return true
		}
	}
	if strings.Contains(fig, "%") || strings.Contains(fig, "por ciento") {
		for _, a := range nums {
			for _, b := range nums {
				if b != 0 && math.Abs(a/b*100-val) <= 0.5 {
					return true
				}
				// val% of a equals an evidence figure b.
				if math.Abs(val/100*a-b) <= 0.5 {
					return true
				}
			}
		}
	}
	return false
}
