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
	if !m.HasPricing || (m.PromptUSD < 0 && m.OutputUSD < 0 && !m.HasBlended && m.ImageUSD <= 0 && m.ImageOutputUSD <= 0 && m.AudioUSD <= 0 && m.AudioOutputUSD <= 0 && m.RequestUSD <= 0) {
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
		if m.PromptUSD == 0 && m.OutputUSD == 0 && m.ImageUSD <= 0 && m.ImageOutputUSD <= 0 && m.AudioUSD <= 0 && m.AudioOutputUSD <= 0 && m.RequestUSD <= 0 {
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
		unitES, unitEN := "por 1M tokens", "per 1M tokens"
		for _, o := range m.OutputModalities {
			if o == "speech" || o == "transcription" {
				// OpenRouter quotes these by second/character/
				// token/hour depending on the model; never call
				// the listed unit a token when it may not be one.
				unitES, unitEN = "por 1M unidades listadas (segundo/carácter/token según el modelo)", "per 1M listed units (second/character/token by model)"
				if (m.PromptRaw >= 0.001 && m.PromptRaw <= 1) || (m.OutputRaw >= 0.001 && m.OutputRaw <= 1) {
					unitES, unitEN = "según catálogo (unidad del modelo: hora/segundo/carácter)", "as listed (model unit: hour/second/character)"
				}
			}
		}
		if es {
			parts = append(parts, fmt.Sprintf("%s entrada / %s salida %s", priceUSD(in), priceUSD(out), unitES))
		} else {
			parts = append(parts, fmt.Sprintf("%s in / %s out %s", priceUSD(in), priceUSD(out), unitEN))
		}
	}
	if m.ImageUSD > 0 {
		if es {
			parts = append(parts, priceUSD(m.ImageUSD)+" por imagen de entrada")
		} else {
			parts = append(parts, priceUSD(m.ImageUSD)+" per input image")
		}
	}
	if m.ImageOutputUSD > 0 {
		if es {
			parts = append(parts, priceUSD(m.ImageOutputUSD)+" por token de imagen de salida")
		} else {
			parts = append(parts, priceUSD(m.ImageOutputUSD)+" per output image token")
		}
	}
	if m.AudioUSD > 0 {
		if es {
			parts = append(parts, priceUSD(m.AudioUSD)+" por unidad de audio listada")
		} else {
			parts = append(parts, priceUSD(m.AudioUSD)+" per listed audio unit")
		}
	}
	if m.AudioOutputUSD > 0 {
		if es {
			parts = append(parts, priceUSD(m.AudioOutputUSD)+" por unidad de audio de salida listada")
		} else {
			parts = append(parts, priceUSD(m.AudioOutputUSD)+" per listed output-audio unit")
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
	if !m.HasPricing || (m.PromptUSD < 0 && m.OutputUSD < 0 && !m.HasBlended && m.ImageUSD <= 0 && m.ImageOutputUSD <= 0 && m.AudioUSD <= 0 && m.AudioOutputUSD <= 0 && m.RequestUSD <= 0) {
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
	if m.ImageOutputUSD > 0 {
		cost += m.ImageOutputUSD * 1000 // ~1000 image tokens
	}
	if m.AudioUSD > 0 {
		cost += m.AudioUSD * 1000
	}
	if m.AudioOutputUSD > 0 {
		cost += m.AudioOutputUSD * 1000
	}
	return cost, true
}

// effectiveCostFor adjusts the two classes whose listed unit is
// not a token: speech quoted per second and transcription quoted
// per hour must not look near-free next to per-token prices.
func (m ModelInfo) effectiveCostFor(class AuxClass) (float64, bool) {
	cost, ok := m.effectiveCost()
	if !ok {
		return 0, false
	}
	switch class {
	case AuxSpeech:
		// A raw completion like 0.0025 is per second of audio
		// (~US$9/hour), not per million anything.
		if m.OutputRaw >= 0.001 && m.OutputRaw <= 1 {
			cost += m.OutputRaw * 3600
		}
		if m.PromptRaw >= 0.001 && m.PromptRaw <= 1 {
			cost += m.PromptRaw * 3600
		}
	case AuxTranscription:
		// Prompt >1 means per-million-seconds (Whisper shape:
		// 3.33 -> ~US$0.012/hour); prompt <=1 means per hour
		// already (Microsoft shape: 0.10/hour). Compare per hour.
		if m.PromptRaw >= 0.001 {
			cost = m.PromptRaw // per hour already
		} else if m.PromptRaw > 0 {
			cost = m.PromptRaw * 3600 // per second -> per hour
		}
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

		if cost, ok := m.effectiveCostFor(class); ok {
			switch {
			case cost == 0:
				// Free is welcome, but a cheap paid stable model is
				// the safer default for an old PC that must just
				// work: free tiers throttle and disappear.
				score += 6
				reasons = append(reasons, "gratis en el catálogo (ojo: los tiers gratis tienen límites)")
			default:
				// Log scale: each 10x cheaper is worth ~6 points.
				score += math.Max(0, 20-6*math.Log10(cost+0.01))
				if cost <= 1 {
					reasons = append(reasons, "barato según el precio listado")
				}
			}
			if strings.HasSuffix(strings.ToLower(m.ID), ":free") {
				score -= 8
			}
			if strings.HasSuffix(strings.ToLower(m.ID), ":batch") {
				score -= 14
				reasons = append(reasons, "batch: barato pero no interactivo")
			}
			if strings.HasSuffix(strings.ToLower(m.ID), ":tee") {
				score -= 6
				reasons = append(reasons, "variante TEE: proveedor menos común")
			}
			if strings.HasPrefix(m.ID, "~") {
				score -= 4
				reasons = append(reasons, "alias móvil: puede cambiar bajo tus pies")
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

		desc := strings.ToLower(m.Description)
		if strings.Contains(desc, "multilingual") || strings.Contains(desc, "spanish") || strings.Contains(desc, "100 languages") || strings.Contains(desc, "90 languages") || strings.Contains(desc, "99+") {
			score += 5
			reasons = append(reasons, "multilingüe según el catálogo")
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
		// Specialist one-trick models are cheap because they only
		// do one job; they must not become the general auxiliary.
		for _, h := range []string{"summarize", "extract", "toolcall", "remove-background", "panorama", "router"} {
			if strings.Contains(id, h) && class != AuxDecision {
				score -= 16
				reasons = append(reasons, "especialista de una sola tarea, no auxiliar general")
				break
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
			// Auto = unknown concrete model and price (C2): never
			// reward it in a cheap-tier ranking.
			score -= 6
			reasons = append([]string{"automático: precio variable según el modelo que el router escoja"}, reasons...)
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
		ci, _ := out[i].Model.effectiveCostFor(class)
		cj, _ := out[j].Model.effectiveCostFor(class)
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
