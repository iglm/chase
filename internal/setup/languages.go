package setup

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"github.com/iglm/chase/internal/onboarding"
)

// Setup languages. The wizard itself is fully translated for the
// languages below; any other language can still be chosen by typing
// its ISO code (for example sw, bn, ur, fa, el, sv): CHASE_LANG is
// saved so Chase answers in that language, and the wizard continues
// in English, declared on screen instead of pretending otherwise.
type setupLanguage struct {
	Code   string
	Native string
}

var setupLanguages = []setupLanguage{
	{"es", "Español"},
	{"en", "English"},
	{"pt", "Português"},
	{"fr", "Français"},
	{"de", "Deutsch"},
	{"it", "Italiano"},
	{"nl", "Nederlands"},
	{"ru", "Русский"},
	{"zh", "中文"},
	{"ja", "日本語"},
	{"km", "ខ្មែរ (Cambodian/Khmer)"},
	{"ko", "한국어"},
	{"hi", "हिन्दी"},
	{"ar", "العربية"},
	{"vi", "Tiếng Việt"},
	{"th", "ภาษาไทย"},
	{"id", "Bahasa Indonesia"},
	{"tr", "Türkçe"},
	{"pl", "Polski"},
	{"uk", "Українська"},
}

var langAliases = map[string]string{
	"espanol": "es", "español": "es", "spanish": "es", "castellano": "es",
	"english": "en", "ingles": "en", "inglés": "en",
	"portugues": "pt", "português": "pt", "portuguese": "pt",
	"francais": "fr", "français": "fr", "french": "fr", "frances": "fr",
	"deutsch": "de", "german": "de", "aleman": "de", "alemán": "de",
	"italiano": "it", "italian": "it",
	"nederlands": "nl", "dutch": "nl", "holandes": "nl",
	"русский": "ru", "russian": "ru", "ruso": "ru",
	"中文": "zh", "chinese": "zh", "chino": "zh", "mandarin": "zh", "mandarín": "zh",
	"日本語": "ja", "japanese": "ja", "japones": "ja", "japonés": "ja",
	"ខ្មែរ": "km", "khmer": "km", "cambodian": "km", "camboyano": "km",
	"한국어": "ko", "korean": "ko", "coreano": "ko",
	"हिन्दी": "hi", "hindi": "hi",
	"العربية": "ar", "arabic": "ar", "arabe": "ar", "árabe": "ar",
	"tiếng việt": "vi", "vietnamese": "vi", "vietnamita": "vi",
	"ภาษาไทย": "th", "thai": "th", "tailandes": "th", "tailandés": "th",
	"bahasa indonesia": "id", "indonesian": "id", "indonesio": "id", "bahasa": "id",
	"türkçe": "tr", "turkish": "tr", "turco": "tr",
	"polski": "pl", "polish": "pl", "polaco": "pl",
	"українська": "uk", "ukrainian": "uk", "ucraniano": "uk",
	"jemer": "km", "neerlandes": "nl", "neerlandés": "nl", "francés": "fr",
}

var langCodeRe = regexp.MustCompile(`^[a-z]{2,3}(-[a-z]{2})?$`)

// normalizeSetupLang maps a preset value (code, regional code or
// name) to a language code, or "" when it must be asked.
func normalizeSetupLang(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	if s == "" {
		return ""
	}
	if code, ok := langAliases[s]; ok {
		return code
	}
	if i := strings.IndexAny(s, "-_"); i > 0 {
		s = s[:i]
	}
	if langCodeRe.MatchString(s) {
		return s
	}
	return ""
}

func textsFor(lang string) texts {
	switch lang {
	case "es":
		return es
	case "pt":
		return pt
	case "fr":
		return fr
	case "de":
		return de
	case "it":
		return it
	case "nl":
		return nl
	case "ru":
		return ru
	case "zh":
		return zh
	case "ja":
		return ja
	case "km":
		return km
	case "ko":
		return ko
	case "hi":
		return hi
	case "ar":
		return ar
	case "vi":
		return vi
	case "th":
		return th
	case "id":
		return id
	case "tr":
		return tr
	case "pl":
		return pl
	case "uk":
		return uk
	default:
		return en
	}
}

// diagnoseLang: plain-language diagnosis exists in es/en; Romance
// languages read Spanish, the rest English, until translated.
func diagnoseLang(lang string) onboarding.Lang {
	switch normalizeSetupLang(lang) {
	case "es", "pt", "fr", "it", "ca", "gl":
		return onboarding.ES
	default:
		return onboarding.EN
	}
}

// askLanguage shows the numbered native-name menu (Enter = Español)
// and also accepts a typed code or name, including languages whose
// wizard is not translated yet.
func (w *wizard) askLanguage() (string, error) {
	var menu strings.Builder
	menu.WriteString("Idioma / Language / Langue / Sprache / Язык / 语言 / 言語 / ភាសា")
	for i, l := range setupLanguages {
		fmt.Fprintf(&menu, "\n  %d) %s (%s)", i+1, l.Native, l.Code)
	}
	other := len(setupLanguages) + 1
	fmt.Fprintf(&menu, "\n  %d) Otro / Other: escribe el código ISO (sw, bn, ur, fa, el, sv…)", other)
	for {
		fmt.Fprintf(w.out, "%s [1]: ", menu.String())
		s, err := w.line()
		if err != nil {
			return "", err
		}
		if s == "" {
			return "es", nil
		}
		if n, err := strconv.Atoi(s); err == nil {
			if n >= 1 && n <= len(setupLanguages) {
				return setupLanguages[n-1].Code, nil
			}
			if n == other {
				fmt.Fprint(w.out, "Código ISO del idioma / ISO language code: ")
				code, err := w.line()
				if err != nil {
					return "", err
				}
				if lang := normalizeSetupLang(code); lang != "" {
					return lang, nil
				}
				w.println(w.t.invalid)
				continue
			}
			w.println(w.t.invalid)
			continue
		}
		if lang := normalizeSetupLang(s); lang != "" {
			return lang, nil
		}
		w.println(w.t.invalid)
	}
}

// wizardTranslated reports whether the wizard itself speaks code;
// other ISO codes are saved in CHASE_LANG and the wizard continues
// in English, declared on screen in Run.
func wizardTranslated(code string) bool {
	for _, l := range setupLanguages {
		if l.Code == code {
			return true
		}
	}
	return false
}
