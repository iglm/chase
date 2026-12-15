// Package onboarding is the pure, testable core of Chase's first
// minutes: the "primera carpeta" (first folder) start, three
// copyable phrases, a status checklist and plain-language diagnosis
// of API / model / Telegram errors.
//
// Design rules, non-negotiable:
//
//   - No secrets ever enter this package. State carries only
//     booleans ("is a key configured?") plus the first-folder path,
//     so nothing rendered here can leak a key or a bot token.
//   - Diagnose never echoes the raw error back: provider errors
//     routinely embed URLs, request ids and sometimes the very
//     credential that failed. It classifies and answers in plain
//     language with the one fix that matters.
//   - No commands to learn: the three copyable phrases are plain
//     sentences the owner can paste or dictate as-is.
//   - Everything is optional except the first folder and memory:
//     without an API key Chase still answers deterministically and
//     from the folder at 0 tokens, and the checklist says so
//     instead of presenting a half-empty install as broken.
//
// The package is deliberately unwired: agent/router/setup decide
// when to show it. Keeping it pure means the Android shell, the CLI
// wizard and the chat surfaces can all render the same checklist
// from the same booleans.
package onboarding

import (
	"fmt"
	"regexp"
	"strings"
	"unicode"
)

// Lang is the display language: "es" (default) or "en".
type Lang string

const (
	ES Lang = "es"
	EN Lang = "en"
)

// NormalizeLang maps any user/config value to ES or EN. Spanish is
// the default; only an explicit English value switches.
func NormalizeLang(s string) Lang {
	s = strings.ToLower(strings.TrimSpace(s))
	if s == "en" || strings.HasPrefix(s, "en-") || strings.HasPrefix(s, "en_") ||
		s == "english" || s == "inglés" || s == "ingles" {
		return EN
	}
	return ES
}

// State is everything the checklist needs, with no secret values:
// presence booleans only, plus the remembered first folder (a path
// the owner chose, shown back to them).
type State struct {
	FirstFolder        string // remembered primera carpeta; "" = not set yet
	MemoryReady        bool   // cerebro/memory folder readable and writable
	APIKeyConfigured   bool   // a model API key exists (value never passed here)
	ModelConfigured    bool   // a daily model name is set
	TelegramConfigured bool   // a bot token exists (value never passed here)
	OwnerKnown         bool   // the owner's Telegram ID is known/approved
	VoiceReady         bool   // mic + speech recognition available on this device
	OCRReady           bool   // on-device OCR engine bundled/available
}

// Item is one checklist line. ID is stable across languages so
// callers can branch on it; Label/Hint are display text.
type Item struct {
	ID       string
	Done     bool
	Optional bool // true = Chase works fully without it (0-token path)
	Label    string
	Hint     string // what to do next when not done; "" when done
}

// Checklist returns the status checklist in first-run order: first
// folder and memory first (the 0-token core), then the optional
// model and channels, then device voice/OCR.
func Checklist(lang Lang, s State) []Item {
	en := lang == EN
	pick := func(es, enText string) string {
		if en {
			return enText
		}
		return es
	}
	folder := CleanFolder(s.FirstFolder)
	folderLabel := pick("Primera carpeta", "First folder")
	if folder != "" {
		folderLabel += ": " + folder
	}
	items := []Item{
		{
			ID: "first_folder", Done: folder != "",
			Label: folderLabel,
			Hint: pick("dime «mi primera carpeta es ~/Libros» (o la tuya) y la leo local, 0 tokens",
				"tell me «my first folder is ~/Books» (or yours) and I read it locally, 0 tokens"),
		},
		{
			ID: "memory", Done: s.MemoryReady,
			Label: pick("Memoria lista", "Memory ready"),
			Hint: pick("revisa que la carpeta de memoria exista y se pueda escribir",
				"check the memory folder exists and is writable"),
		},
		{
			ID: "api", Done: s.APIKeyConfigured, Optional: true,
			Label: pick("Clave de API del modelo", "Model API key"),
			Hint: pick("sin clave respondo determinista y desde tu carpeta (0 tokens); con clave, también preguntas abiertas",
				"without a key I answer deterministically and from your folder (0 tokens); with one, open questions too"),
		},
		{
			ID: "model", Done: s.ModelConfigured, Optional: true,
			Label: pick("Modelo diario elegido", "Daily model chosen"),
			Hint: pick("elige el modelo diario en Configurar (el preset ya trae uno)",
				"pick the daily model in Settings (the preset already has one)"),
		},
		{
			ID: "telegram", Done: s.TelegramConfigured, Optional: true,
			Label: pick("Bot de Telegram propio", "Your own Telegram bot"),
			Hint: pick("crea un bot propio con @BotFather; nunca reutilices el token de otro agente en marcha",
				"create your own bot with @BotFather; never reuse another running agent's token"),
		},
		{
			ID: "owner", Done: s.OwnerKnown, Optional: true,
			Label: pick("Dueño reconocido en Telegram", "Owner recognized on Telegram"),
			Hint: pick("escríbele /start a tu bot y apruébate; así nadie más manda",
				"send /start to your bot and approve yourself, so nobody else can command it"),
		},
		{
			ID: "voice", Done: s.VoiceReady, Optional: true,
			Label: pick("Voz en este equipo", "Voice on this device"),
			Hint: pick("si el equipo no tiene reconocimiento de voz, escríbeme: lo frecuente cuesta 0 tokens igual",
				"if this device has no speech recognition, type instead: frequent asks still cost 0 tokens"),
		},
		{
			ID: "ocr", Done: s.OCRReady, Optional: true,
			Label: pick("Leer fotos (OCR en el equipo)", "Read photos (on-device OCR)"),
			Hint: pick("sin motor OCR la foto no sale del equipo; puedes pegarme el texto o dictármelo",
				"without an OCR engine the photo never leaves the device; paste or dictate the text instead"),
		},
	}
	for i := range items {
		if items[i].Done {
			items[i].Hint = ""
		}
	}
	return items
}

// CoreReady reports whether the 0-token core is usable: first
// folder set and memory ready. API/Telegram/voice/OCR are optional
// and never block it.
func CoreReady(s State) bool {
	return CleanFolder(s.FirstFolder) != "" && s.MemoryReady
}

// NextStep is the single most useful next action, in plain
// language: core gaps first, then the optional upgrades in order,
// then a honest "you are set" with the copyable phrases.
func NextStep(lang Lang, s State) string {
	en := lang == EN
	for _, it := range Checklist(lang, s) {
		if it.Done {
			continue
		}
		if en {
			return "Next step — " + it.Label + ": " + it.Hint + "."
		}
		return "Siguiente paso — " + it.Label + ": " + it.Hint + "."
	}
	if en {
		return "All set 🐶. Ask me in plain words; frequent asks and your folder cost 0 tokens."
	}
	return "Todo listo 🐶. Pregúntame normal; lo frecuente y tu carpeta cuestan 0 tokens."
}

// CopyPhrases returns exactly three plain sentences the owner can
// copy, paste or dictate verbatim to get value in the first
// minutes. The first one sets (or restates) the primera carpeta.
func CopyPhrases(lang Lang, firstFolder string) [3]string {
	folder := CleanFolder(firstFolder)
	if lang == EN {
		if folder == "" {
			folder = "~/Books"
		}
		return [3]string{
			"my first folder is " + folder,
			"search fertilizer in my folder",
			"what is in my folder",
		}
	}
	if folder == "" {
		folder = "~/Libros"
	}
	return [3]string{
		"mi primera carpeta es " + folder,
		"busca abonado en mi carpeta",
		"qué hay en mi carpeta",
	}
}

// CleanFolder makes a folder path safe to show and to embed in a
// copyable phrase: control characters (including newlines, which
// would break the one-line phrase) become spaces, whitespace is
// collapsed and the result is capped by runes.
func CleanFolder(folder string) string {
	clean := strings.Map(func(r rune) rune {
		if unicode.IsControl(r) {
			return ' '
		}
		return r
	}, folder)
	clean = strings.Join(strings.Fields(clean), " ")
	if r := []rune(clean); len(r) > 240 {
		clean = strings.TrimSpace(string(r[:240]))
	}
	return clean
}

// Render is the full first-run card: checklist with ✓/○ marks, the
// three copyable phrases and the single next step. Safe to show
// anywhere: State holds no secrets.
func Render(lang Lang, s State) string {
	en := lang == EN
	var b strings.Builder
	if en {
		b.WriteString("🐶 Chase — getting started (no commands to learn)\n")
	} else {
		b.WriteString("🐶 Chase — primeros pasos (sin comandos que aprender)\n")
	}
	for _, it := range Checklist(lang, s) {
		mark := "○"
		if it.Done {
			mark = "✓"
		}
		opt := ""
		if it.Optional && !it.Done {
			if en {
				opt = " (optional)"
			} else {
				opt = " (opcional)"
			}
		}
		fmt.Fprintf(&b, "%s %s%s\n", mark, it.Label, opt)
		if it.Hint != "" {
			fmt.Fprintf(&b, "    %s\n", it.Hint)
		}
	}
	if en {
		b.WriteString("\nCopy and paste (or dictate) any of these:\n")
	} else {
		b.WriteString("\nCopia y pega (o dicta) cualquiera de estas:\n")
	}
	for _, p := range CopyPhrases(lang, s.FirstFolder) {
		fmt.Fprintf(&b, "• «%s»\n", p)
	}
	b.WriteString("\n" + NextStep(lang, s))
	return b.String()
}

// Area names which connection failed, so the same HTTP status gets
// the right plain-language fix (a 404 on the model is not a 404 on
// the API base, and a Telegram 409 means another bot is polling).
type Area string

const (
	AreaAPI      Area = "api"
	AreaModel    Area = "model"
	AreaTelegram Area = "telegram"
)

var statusRe = regexp.MustCompile(`\b(400|401|403|404|409|413|429|500|502|503|504)\b`)

// Diagnose classifies a raw connection error and returns the plain
// fix. The raw error is NEVER included in the answer: it may carry
// URLs, request ids or the credential itself. A nil error returns
// "" (nothing to diagnose).
func Diagnose(lang Lang, area Area, err error) string {
	if err == nil {
		return ""
	}
	return diagnose(lang, area, 0, err.Error())
}

// DiagnoseStatus is Diagnose with the HTTP status known separately
// (preferred when the caller has it: no guessing from message text).
func DiagnoseStatus(lang Lang, area Area, status int, err error) string {
	msg := ""
	if err != nil {
		msg = err.Error()
	}
	if status == 0 && err == nil {
		return ""
	}
	return diagnose(lang, area, status, msg)
}

func diagnose(lang Lang, area Area, status int, raw string) string {
	en := lang == EN
	pick := func(es, enText string) string {
		if en {
			return enText
		}
		return es
	}
	msg := strings.ToLower(raw)
	if status == 0 {
		if m := statusRe.FindString(msg); m != "" {
			fmt.Sscanf(m, "%d", &status)
		}
	}
	contains := func(words ...string) bool {
		for _, w := range words {
			if strings.Contains(msg, w) {
				return true
			}
		}
		return false
	}

	switch {
	// Telegram: another process is polling the same bot token.
	case area == AreaTelegram && (status == 409 ||
		contains("conflict", "getupdates", "terminated by other")):
		return pick("Ese bot ya está en marcha en otro proceso (conflicto de Telegram): detén el otro o crea un bot propio con @BotFather. Nunca compartas el token entre dos agentes.",
			"That bot is already running in another process (Telegram conflict): stop the other one or create your own bot with @BotFather. Never share one token between two agents.")
	// Auth: key/token rejected, in any area.
	case status == 401 || status == 403 ||
		contains("unauthorized", "invalid api key", "incorrect api key",
			"invalid token", "token is invalid", "authentication"):
		if area == AreaTelegram {
			return pick("Telegram rechazó el token: revisa que lo pegaste completo, sin espacios, y que es del bot de Chase. Si dudas, @BotFather te da uno nuevo con /token.",
				"Telegram rejected the token: check you pasted it whole, no spaces, and it belongs to Chase's bot. If unsure, @BotFather issues a new one with /token.")
		}
		return pick("La clave fue rechazada: revisa que la pegaste completa, sin espacios, y que es de esta API. Crea una nueva si dudas; mientras tanto sigo determinista y desde tu carpeta (0 tokens).",
			"The key was rejected: check you pasted it whole, no spaces, and it belongs to this API. Create a new one if unsure; meanwhile I keep answering deterministically and from your folder (0 tokens).")
	// Model not found / not available on this API.
	case area == AreaModel && (status == 404 ||
		contains("model not found", "model_not_found", "does not exist",
			"unknown model", "invalid model", "no such model")):
		return pick("Ese modelo no existe en esta API (o no está en tu plan): revisa el nombre exacto en Configurar o deja el modelo del preset. No es tu clave: la clave sí fue aceptada.",
			"That model does not exist on this API (or is not on your plan): check the exact name in Settings or keep the preset model. It is not your key: the key was accepted.")
	// Quota / balance / rate limit.
	case status == 429 || contains("rate limit", "rate_limit", "quota",
		"insufficient", "balance", "billing", "too many requests"):
		if area == AreaTelegram {
			return pick("Telegram pide esperar un momento (límite de mensajes): reintenta en unos minutos, no es tu token.",
				"Telegram asks to wait a moment (message limit): retry in a few minutes, it is not your token.")
		}
		return pick("Límite o saldo de la API: revisa tu cuenta (saldo/cuota) y reintenta en unos minutos. Chase no rota claves ni evade límites; lo determinista sigue a 0 tokens.",
			"API limit or balance: check your account (credit/quota) and retry in a few minutes. Chase never rotates keys or evades limits; deterministic answers stay at 0 tokens.")
	// Not found on the API base / Telegram chat.
	case status == 404:
		if area == AreaTelegram {
			return pick("Telegram no encontró ese bot o chat: revisa el token y que ya le escribiste /start a tu bot.",
				"Telegram did not find that bot or chat: check the token and that you already sent /start to your bot.")
		}
		return pick("No encontrado: la URL base de la API no responde ahí. Revisa la URL en Configurar (suele terminar en /v1) o vuelve al preset.",
			"Not found: the API base URL does not answer there. Check the URL in Settings (it usually ends in /v1) or go back to the preset.")
	// Network: DNS, timeout, connection.
	case contains("network", "timeout", "timed out", "connection refused",
		"no such host", "dns", "dial", "unreachable", "eof", "tls", "certificate"):
		return pick("Sin conexión con el servicio: revisa internet de este equipo y que la URL está bien escrita. Sin red sigo respondiendo determinista y desde tu carpeta (0 tokens).",
			"No connection to the service: check this device's internet and the URL spelling. Offline I still answer deterministically and from your folder (0 tokens).")
	// Provider-side failure.
	case status >= 500:
		return pick("El servicio falló de su lado (error del proveedor): no es tu clave ni tu configuración. Reintenta en unos minutos; lo determinista sigue a 0 tokens.",
			"The service failed on its side (provider error): it is not your key or your setup. Retry in a few minutes; deterministic answers stay at 0 tokens.")
	default:
		return pick("No pude conectar esta vez. Puedes guardar igual y corregir después en Configurar; sin modelo respondo determinista y desde tu carpeta (0 tokens).",
			"I could not connect this time. You can save anyway and fix it later in Settings; without a model I answer deterministically and from your folder (0 tokens).")
	}
}
