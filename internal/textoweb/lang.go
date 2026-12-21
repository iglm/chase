package textoweb

// Capacidad 16: detección de idioma ES/EN/PT/FR (langdetect/lingua, subconjunto
// propio: palabras funcionales ponderadas + señales diacríticas). Determinista,
// sin modelos: ideal para corpus Zenodo y corpus de la casa.

import "strings"

// LangResult es el resultado de DetectLanguage.
type LangResult struct {
	Lang       string // "es" | "en" | "pt" | "fr" | "und"
	Confidence float64
	Scores     map[string]float64
}

var stopwords = map[string]map[string]float64{}

func init() {
	defs := map[string]string{
		"es": "el la los las un una unos unas de del en y o que es son con por para como más pero su al lo se no si también este esta estos estas entre sobre desde hasta cuando donde muy ya sin según durante mediante porque así mismo cada otro otra otros año años cultivo suelo planta café agua producción",
		"en": "the of and in to is are for with on as by that this from or an be at it its not but also can more than other each between during under over when where which their they have has been will would should using used use study results soil plant water crop growth",
		"pt": "o a os as um uma uns umas de do da dos das em no na nos nas e ou que é são com por para como mais mas seu sua ao se não também este esta estes estas entre sobre desde até quando onde muito já sem segundo durante mediante porque assim mesmo cada outro outra outros ano anos cultivo solo planta café água produção",
		"fr": "le la les un une des de du en et ou que est sont avec par pour comme plus mais son sa au aux se ne pas aussi ce cette ces entre sur depuis jusqu quand où très déjà sans selon pendant parce ainsi même chaque autre autres année années culture sol plante café eau production",
	}
	for lang, words := range defs {
		stopwords[lang] = map[string]float64{}
		for _, w := range strings.Fields(words) {
			stopwords[lang][w] = 1
		}
	}
	// palabras casi exclusivas pesan más
	exclusive := map[string][]string{
		"es": {"los", "las", "una", "también", "según", "año", "suelo"},
		"en": {"the", "and", "with", "from", "their", "using", "soil"},
		"pt": {"não", "também", "são", "até", "muito", "produção", "solo"},
		"fr": {"les", "des", "est", "avec", "pour", "très", "année"},
	}
	for lang, words := range exclusive {
		for _, w := range words {
			stopwords[lang][w] = 2.5
		}
	}
}

// DetectLanguage detecta ES/EN/PT/FR; "und" si no hay señal suficiente.
func DetectLanguage(text string) LangResult {
	scores := map[string]float64{"es": 0, "en": 0, "pt": 0, "fr": 0}
	words := strings.FieldsFunc(strings.ToLower(text), func(r rune) bool {
		return !(r >= 'a' && r <= 'z' || r > 127)
	})
	for _, w := range words {
		for lang, set := range stopwords {
			if weight, ok := set[w]; ok {
				scores[lang] += weight
			}
		}
	}
	// señales diacríticas
	for _, r := range strings.ToLower(text) {
		switch r {
		case 'ñ', '¡', '¿':
			scores["es"] += 2
		case 'ã', 'õ':
			scores["pt"] += 2
		case 'ç':
			scores["pt"] += 0.7
			scores["fr"] += 0.7
		case 'è', 'ê', 'ë', 'î', 'ï', 'ù', 'ÿ', 'œ':
			scores["fr"] += 1.2
		case 'à':
			scores["pt"] += 0.8
			scores["fr"] += 0.8
		}
	}
	best, second, total := "", 0.0, 0.0
	bestScore := 0.0
	for lang, s := range scores {
		total += s
		if s > bestScore {
			second, bestScore, best = bestScore, s, lang
		} else if s > second {
			second = s
		}
	}
	res := LangResult{Lang: "und", Scores: scores}
	if bestScore < 2 || len(words) < 3 {
		return res
	}
	res.Lang = best
	if total > 0 {
		res.Confidence = (bestScore - second) / total
		if res.Confidence < 0 {
			res.Confidence = 0
		}
		// confianza combinada: dominancia + cobertura
		res.Confidence = 0.5*res.Confidence + 0.5*(bestScore/total)
	}
	return res
}
