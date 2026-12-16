package model

// Chase recommends auxiliary models itself (Lucas 2026-12-15):
// when the owner asks /model <clase> or /model auxiliares, Chase
// ranks the live catalog of the owner's own API and puts its
// recommendation first, with the price exactly as that catalog
// lists it (OpenRouter publishes pricing per model). Nothing is
// hard-coded: no example model is burned into the code, prices
// are never invented, and a model without published pricing says
// so. Ranking is deterministic local code: 0 tokens, same catalog
// in -> same recommendation out.
//
// Criteria, in plain words (also shown to the owner):
//   - it must serve the class (published modalities / clear ID);
//   - price listed in the catalog: cheaper ranks higher, free
//     ranks highest but is flagged (free tiers have limits);
//   - context length when published: wider ranks higher;
//   - tool calling on chat-shaped classes ranks higher;
//   - fast/light name hints (flash, mini, haiku, lite...) rank
//     higher for auxiliary work; preview/beta ranks lower.
// Local tools still come first, always: a recommendation only
// matters when the deterministic local path cannot do the job.

import (
	"fmt"
	"math"
	"sort"
	"strconv"
	"strings"
)

// Recommendation is one ranked catalog entry for an aux class.
type Recommendation struct {
	Model   ModelInfo
	Score   float64
	Reasons []string // short Spanish reasons, owner-facing
}

// priceUSD formats a USD amount the way catalogs list it, without
// trailing noise: 0.14, 3, 0.0005.
func priceUSD(v float64) string {
	s := strconv.FormatFloat(v, 'f', 6, 64)
	s = strings.TrimRight(strings.TrimRight(s, "0"), ".")
	if s == "" || s == "-0" {
		s = "0"
	}
	return "US$" + s
}

// PriceLabel renders the listed price of one catalog model.
// lang "es"/"pt" -> Spanish, anything else -> English. Empty
// string means the catalog published no pricing: callers say so
// instead of inventing a number.
func (m ModelInfo) PriceLabel(lang string) string {
	es := lang == "es" || lang == "pt"
	if !m.HasPricing || (m.PromptUSD < 0 && m.OutputUSD < 0 && !m.HasBlended && m.ImageUSD <= 0 && m.RequestUSD <= 0) {
		return ""
	}
	var parts []string
	if m.HasBlended {
		if m.BlendedUSD == 0 && m.PromptUSD < 0 && m.OutputUSD < 0 {
			if es {
				parts = append(parts, "gratis según catálogo")
			} else {
				parts = append(parts, "free per catalog")
			}
		} else if es {
			parts = append(parts, fmt.Sprintf("%s por 1M tokens (entrada+salida)", priceUSD(m.BlendedUSD)))
		} else {
			parts = append(parts, fmt.Sprintf("%s per 1M tokens (in+out)", priceUSD(m.BlendedUSD)))
		}
		if m.CacheReadUSD > 0 {
			if es {
				parts = append(parts, "caché "+priceUSD(m.CacheReadUSD)+"/1M")
			} else {
				parts = append(parts, "cache "+priceUSD(m.CacheReadUSD)+"/1M")
			}
		}
		// A blended price already covers in+out; a separate
		// output price, when also published, is shown after it.
		if m.OutputUSD >= 0 && m.PromptUSD < 0 {
			if es {
				parts = append(parts, "salida "+priceUSD(m.OutputUSD)+"/1M")
			} else {
				parts = append(parts, "out "+priceUSD(m.OutputUSD)+"/1M")
			}
		}
		return strings.Join(parts, " · ")
	}
	if m.PromptUSD >= 0 || m.OutputUSD >= 0 {
		if m.PromptUSD == 0 && m.OutputUSD == 0 && m.ImageUSD <= 0 && m.RequestUSD <= 0 {
			if es {
				return "gratis según catálogo"
			}
			return "free per catalog"
		}
		in, out := m.PromptUSD, m.OutputUSD
		if in < 0 {
			in = 0
		}
		if out < 0 {
			out = 0
		}
		if es {
			parts = append(parts, fmt.Sprintf("%s entrada / %s salida por 1M tokens", priceUSD(in), priceUSD(out)))
		} else {
			parts = append(parts, fmt.Sprintf("%s in / %s out per 1M tokens", priceUSD(in), priceUSD(out)))
		}
	}
	if m.ImageUSD > 0 {
		if es {
			parts = append(parts, priceUSD(m.ImageUSD)+" por imagen de entrada")
		} else {
			parts = append(parts, priceUSD(m.ImageUSD)+" per input image")
		}
	}
	if m.RequestUSD > 0 {
		if es {
			parts = append(parts, priceUSD(m.RequestUSD)+" por petición")
		} else {
			parts = append(parts, priceUSD(m.RequestUSD)+" per request")
		}
	}
	return strings.Join(parts, " · ")
}

// effectiveCost is the single number ranking compares within one
// class: token prices summed, image/request prices scaled to a
// comparable magnitude. Only order inside the class matters.
func (m ModelInfo) effectiveCost() (float64, bool) {
	if !m.HasPricing || (m.PromptUSD < 0 && m.OutputUSD < 0 && !m.HasBlended && m.ImageUSD <= 0 && m.RequestUSD <= 0) {
		return 0, false
	}
	cost := 0.0
	if m.HasBlended {
		// Combined in+out: count it twice so it compares fairly
		// against separate prompt+completion sums.
		cost += 2 * m.BlendedUSD
	}
	if m.PromptUSD > 0 {
		cost += m.PromptUSD
	}
	if m.OutputUSD > 0 {
		cost += m.OutputUSD
	}
	if m.ImageUSD > 0 {
		cost += m.ImageUSD * 1000 // per 1000 images
	}
	if m.RequestUSD > 0 {
		cost += m.RequestUSD * 1000 // per 1000 requests
	}
	return cost, true
}

var fastHints = []string{"flash", "mini", "haiku", "lite", "small", "air", "nano", "turbo", "fast"}
var qualityHints = []string{"pro", "sonnet", "opus", "max", "ultra", "large"}
var unstableHints = []string{"preview", "beta", "experimental", "alpha"}

// RecommendAux ranks catalog models that serve class, best first.
// limit <= 0 means all of them.
func RecommendAux(class AuxClass, catalog []ModelInfo, limit int) []Recommendation {
	var out []Recommendation
	for _, m := range catalog {
		serves := false
		for _, c := range ClassifyModel(m) {
			if c == class {
				serves = true
			}
		}
		if !serves {
			continue
		}
		// The auto router declares every modality but routes text
		// chat; never recommend it for non-chat aux classes.
		if (strings.HasSuffix(strings.ToLower(m.ID), "/auto") || strings.ToLower(m.ID) == "auto") && class != AuxText {
			continue
		}
		id := strings.ToLower(m.ID + " " + m.Name)
		score := 50.0
		var reasons []string

		if cost, ok := m.effectiveCost(); ok {
			switch {
			case cost == 0:
				score += 18
				reasons = append(reasons, "gratis en el catálogo (ojo: los tiers gratis tienen límites)")
			default:
				// Log scale: each 10x cheaper is worth ~6 points.
				score += math.Max(0, 20-6*math.Log10(cost+0.01))
				if cost <= 1 {
					reasons = append(reasons, "barato según el precio listado")
				}
			}
			if strings.HasSuffix(strings.ToLower(m.ID), ":free") {
				score -= 3
			}
		} else {
			score -= 5
			reasons = append(reasons, "sin precio publicado en el catálogo")
		}

		switch {
		case m.ContextLength >= 256000:
			score += 10
			reasons = append(reasons, fmt.Sprintf("contexto amplio (%dk)", m.ContextLength/1000))
		case m.ContextLength >= 128000:
			score += 7
			reasons = append(reasons, fmt.Sprintf("contexto amplio (%dk)", m.ContextLength/1000))
		case m.ContextLength >= 64000:
			score += 4
		}

		if m.SupportsTools {
			switch class {
			case AuxText, AuxVision, AuxVideo, AuxDecision, AuxAudioDecision:
				score += 6
				reasons = append(reasons, "acepta herramientas (tool calling)")
			}
		}

		for _, h := range fastHints {
			if strings.Contains(id, h) {
				score += 6
				reasons = append(reasons, "ligero/rápido para trabajo auxiliar")
				break
			}
		}
		switch class {
		case AuxText, AuxVision, AuxVideo:
			for _, h := range qualityHints {
				if strings.Contains(id, h) {
					score += 4
					reasons = append(reasons, "gama alta de su familia")
					break
				}
			}
		}
		for _, h := range unstableHints {
			if strings.Contains(id, h) {
				score -= 8
				reasons = append(reasons, "preview/beta: puede cambiar o irse")
				break
			}
		}
		if strings.HasSuffix(strings.ToLower(m.ID), "/auto") || strings.ToLower(m.ID) == "auto" {
			score += 12
			reasons = append([]string{"automático: el router escoge por ti"}, reasons...)
		}

		if len(reasons) > 3 {
			reasons = reasons[:3]
		}
		out = append(out, Recommendation{Model: m, Score: score, Reasons: reasons})
	}
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].Score != out[j].Score {
			return out[i].Score > out[j].Score
		}
		ci, _ := out[i].Model.effectiveCost()
		cj, _ := out[j].Model.effectiveCost()
		if ci != cj {
			return ci < cj
		}
		return out[i].Model.ID < out[j].Model.ID
	})
	if limit > 0 && len(out) > limit {
		out = out[:limit]
	}
	return out
}

// SortByPrice orders catalog models cheapest first by the price
// the catalog itself lists; models without a published price go
// last, alphabetically. Deterministic, 0 tokens.
func SortByPrice(models []ModelInfo) {
	sort.SliceStable(models, func(i, j int) bool {
		ci, oki := models[i].effectiveCost()
		cj, okj := models[j].effectiveCost()
		if oki != okj {
			return oki
		}
		if oki && ci != cj {
			return ci < cj
		}
		return models[i].ID < models[j].ID
	})
}
