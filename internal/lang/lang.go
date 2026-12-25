// Package lang is Chase's single source of truth for the language
// chosen in `chase setup` (CHASE_LANG). Spanish is the default and
// stays untouched when nothing is configured; a chosen language is
// applied to the setup wizard, the deterministic main messages
// (greeting, help, thanks, time) and the model system instruction,
// so Chase keeps speaking it in chat instead of forgetting it after
// the installer.
package lang

import (
	"os"
	"regexp"
	"strings"
)

// Language is one fully supported setup/chat language.
type Language struct {
	Code   string // ISO 639-1 code saved in CHASE_LANG
	Native string // name in the language itself, for the selector
	Name   string // English name, for model instructions and docs
}

// Supported is the selector order: Spanish first (Enter = Español),
// then English, then the other major languages. The wizard is fully
// translated for every entry; any other ISO code can still be typed
// in setup and is saved, with the wizard continuing in English.
var Supported = []Language{
	{"es", "Español", "Spanish"},
	{"en", "English", "English"},
	{"pt", "Português", "Portuguese"},
	{"fr", "Français", "French"},
	{"de", "Deutsch", "German"},
	{"it", "Italiano", "Italian"},
	{"nl", "Nederlands", "Dutch"},
	{"ru", "Русский", "Russian"},
	{"zh", "中文", "Chinese"},
	{"ja", "日本語", "Japanese"},
	{"km", "ខ្មែរ (Cambodian/Khmer)", "Khmer (Cambodian)"},
	{"ko", "한국어", "Korean"},
	{"hi", "हिन्दी", "Hindi"},
	{"ar", "العربية", "Arabic"},
	{"vi", "Tiếng Việt", "Vietnamese"},
	{"th", "ภาษาไทย", "Thai"},
	{"id", "Bahasa Indonesia", "Indonesian"},
	{"tr", "Türkçe", "Turkish"},
	{"pl", "Polski", "Polish"},
	{"uk", "Українська", "Ukrainian"},
}

var aliases = map[string]string{
	"espanol": "es", "español": "es", "spanish": "es", "castellano": "es",
	"english": "en", "ingles": "en", "inglés": "en",
	"portugues": "pt", "português": "pt", "portuguese": "pt",
	"francais": "fr", "français": "fr", "french": "fr", "frances": "fr", "francés": "fr",
	"deutsch": "de", "german": "de", "aleman": "de", "alemán": "de",
	"italiano": "it", "italian": "it",
	"nederlands": "nl", "dutch": "nl", "holandes": "nl", "neerlandes": "nl", "neerlandés": "nl",
	"русский": "ru", "russian": "ru", "ruso": "ru",
	"中文": "zh", "chinese": "zh", "chino": "zh", "mandarin": "zh", "mandarín": "zh",
	"日本語": "ja", "japanese": "ja", "japones": "ja", "japonés": "ja",
	"ខ្មែរ": "km", "khmer": "km", "cambodian": "km", "camboyano": "km", "jemer": "km",
	"한국어": "ko", "korean": "ko", "coreano": "ko",
	"हिन्दी": "hi", "hindi": "hi",
	"العربية": "ar", "arabic": "ar", "arabe": "ar", "árabe": "ar",
	"tiếng việt": "vi", "vietnamese": "vi", "vietnamita": "vi",
	"ภาษาไทย": "th", "thai": "th", "tailandes": "th", "tailandés": "th",
	"bahasa indonesia": "id", "indonesian": "id", "indonesio": "id", "bahasa": "id",
	"türkçe": "tr", "turkish": "tr", "turco": "tr",
	"polski": "pl", "polish": "pl", "polaco": "pl",
	"українська": "uk", "ukrainian": "uk", "ucraniano": "uk",
}

var codeRe = regexp.MustCompile(`^[a-z]{2,3}$`)

// Normalize maps a preset value (code, regional code like pt-BR, or
// a language name) to a bare code, or "" when it is not usable and
// setup must ask.
func Normalize(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	if s == "" {
		return ""
	}
	if code, ok := aliases[s]; ok {
		return code
	}
	if i := strings.IndexAny(s, "-_"); i > 0 {
		s = s[:i]
	}
	if codeRe.MatchString(s) {
		return s
	}
	return ""
}

// IsSupported reports whether the wizard/main messages are fully
// translated for code.
func IsSupported(code string) bool {
	for _, l := range Supported {
		if l.Code == code {
			return true
		}
	}
	return false
}

// Lookup returns the supported entry for code, if any.
func Lookup(code string) (Language, bool) {
	for _, l := range Supported {
		if l.Code == code {
			return l, true
		}
	}
	return Language{}, false
}

// FromEnv is the configured chat language: CHASE_LANG normalized,
// Spanish when unset or unusable (the historical default).
func FromEnv() string {
	if code := Normalize(os.Getenv("CHASE_LANG")); code != "" {
		return code
	}
	return "es"
}

// DisplayName names a code for humans/model: native + English for
// supported languages, the bare code otherwise.
func DisplayName(code string) string {
	if l, ok := Lookup(code); ok {
		return l.Native + " (" + l.Name + ", " + l.Code + ")"
	}
	return code
}

// SystemInstruction is appended to the model system line when a
// non-Spanish language is configured. Empty for Spanish/unset so
// the default Spanish prompt is byte-identical to before. The
// configured language is the default reply language; clearly
// writing in another language still switches, as before.
func SystemInstruction(code string) string {
	code = Normalize(code)
	if code == "" || code == "es" {
		return ""
	}
	return " Configured default language (CHASE_LANG): " + DisplayName(code) +
		". Reply by default in that language, naturally and completely; if the user clearly writes in another language or asks to switch, follow their language."
}

// T picks English when code starts with "en", Spanish otherwise.
func T(code, es, en string) string {
	if Normalize(code) == "en" {
		return en
	}
	return es
}

// Diagnostic reports honestly what is translated for the active CHASE_LANG.
func Diagnostic(code string) string {
	norm := Normalize(code)
	if norm == "" {
		norm = "es"
	}
	if norm == "en" {
		return "Active language: " + DisplayName(norm) + "\n" +
			"- Setup wizard & terminal banner: translated (20 languages supported).\n" +
			"- Model replies (AI): instructed via CHASE_LANG system rule.\n" +
			"- Honest limit: most 0-token deterministic replies are still Spanish-first; English is available on core hints."
	}
	sup := "sí (entre los 20 idiomas traducidos en setup y banner)"
	if !IsSupported(norm) {
		sup = "no (se guarda en CHASE_LANG para el modelo; el asistente usa inglés)"
	}
	return "Idioma activo (CHASE_LANG): " + DisplayName(norm) + "\n" +
		"- Asistente `chase setup` y banner de terminal: " + sup + ".\n" +
		"- Respuestas con IA: se instruye al modelo a responder en " + DisplayName(norm) + ".\n" +
		"- Límite honesto: la mayoría de respuestas deterministas a 0 tokens siguen escritas en español (con soporte base `es`/`en` en helpers)."
}

// TerminalHint is the one-line terminal-chat banner hint.
func TerminalHint(code string) string {
	switch Normalize(code) {
	case "en":
		return "terminal chat. Talk normally, no commands."
	case "pt":
		return "chat no terminal. Fale normalmente, sem comandos."
	case "fr":
		return "chat dans le terminal. Parlez normalement, sans commandes."
	case "de":
		return "Terminal-Chat. Sprich ganz normal, ohne Befehle."
	case "it":
		return "chat nel terminale. Parla normalmente, senza comandi."
	case "nl":
		return "terminalchat. Praat gewoon, zonder commando's."
	case "ru":
		return "чат в терминале. Говори как обычно, без команд."
	case "zh":
		return "终端聊天。正常说话，不用命令。"
	case "ja":
		return "ターミナルチャット。コマンドなしで普通に話してください。"
	case "km":
		return "ការជជែកក្នុង terminal។ និយាយធម្មតា មិនចាំបាច់ពាក្យបញ្ជា។"
	case "ko":
		return "터미널 채팅. 명령어 없이 편하게 말하세요."
	case "hi":
		return "टर्मिनल चैट। सामान्य रूप से बात करें, कोई कमांड नहीं।"
	case "ar":
		return "محادثة في الطرفية. تحدث بشكل طبيعي، بدون أوامر."
	case "vi":
		return "trò chuyện trong terminal. Nói bình thường, không cần lệnh."
	case "th":
		return "แชทในเทอร์มินัล พูดตามปกติ ไม่ต้องใช้คำสั่ง"
	case "id":
		return "chat terminal. Bicara biasa saja, tanpa perintah."
	case "tr":
		return "terminal sohbeti. Normal konuş, komut yok."
	case "pl":
		return "czat w terminalu. Mów normalnie, bez poleceń."
	case "uk":
		return "чат у терміналі. Говори як зазвичай, без команд."
	default:
		return "chat en terminal. Habla normal, sin comandos."
	}
}
