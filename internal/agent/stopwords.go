package agent

// baseStopwordsES centralizes the common Spanish function words shared
// across memory, document, thread recall, and web query helpers.
var baseStopwordsES = map[string]bool{
	"a": true, "al": true, "algo": true, "ante": true, "aqui": true, "aquí": true,
	"como": true, "cómo": true, "con": true, "cual": true, "cuál": true,
	"de": true, "del": true, "desde": true, "donde": true, "dónde": true,
	"el": true, "ella": true, "en": true, "entre": true, "es": true,
	"esa": true, "ese": true, "eso": true, "esta": true, "está": true, "este": true, "esto": true,
	"fue": true, "ha": true, "hay": true, "la": true, "las": true, "le": true, "lo": true, "los": true,
	"me": true, "mi": true, "mis": true, "mas": true, "más": true,
	"no": true, "o": true, "para": true, "pero": true, "por": true,
	"que": true, "qué": true, "quien": true, "quién": true,
	"se": true, "si": true, "sí": true, "sin": true, "sobre": true, "son": true, "su": true, "sus": true,
	"te": true, "tu": true, "tú": true, "tus": true,
	"un": true, "una": true, "uno": true, "unos": true, "unas": true,
	"y": true, "ya": true,
}

func isStopwordES(w string) bool {
	return baseStopwordsES[w]
}

func mergeStopwords(extra ...string) map[string]bool {
	out := make(map[string]bool, len(baseStopwordsES)+len(extra))
	for k := range baseStopwordsES {
		out[k] = true
	}
	for _, w := range extra {
		out[w] = true
	}
	return out
}

func init() {
	for _, dst := range []map[string]bool{stopConsulta, rellenoConsulta, hiloStopwords, heavyStop} {
		for k := range baseStopwordsES {
			dst[k] = true
		}
	}
}
