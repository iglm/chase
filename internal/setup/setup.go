// Package setup is Chase's guided installer, in the spirit of the
// Hermes setup wizard: it walks the owner step by step through the
// model API, the Telegram and WhatsApp channels, the owner identity
// and the optional GemBridge hands, then writes one environment file
// with 0600 permissions.
//
// Security rules, non-negotiable:
//   - Secrets are read through ReadSecret (the CLI wires a no-echo
//     terminal reader), never echoed, never shown in the summary
//     (masked, length only) and never included in error messages.
//   - The env file is written atomically with 0600; a previous file
//     is backed up (also 0600) before being replaced, and only after
//     the owner confirms.
//   - Everything is optional except the language: no API key means
//     deterministic + memory mode (0 tokens), channels can be added
//     later by running the wizard again.
package setup

import (
	"bufio"
	"encoding/json"
	"fmt"
	"github.com/iglm/chase/internal/httpx"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// Config wires the wizard. In/Out default to stdin/stdout. ReadSecret
// receives the shared line reader and the prompt; nil means "read a
// plain line" (pipes and tests). TestAPI/TestTelegram are injectable
// so tests never touch the network; nil uses the real HTTP checks.
type Config struct {
	Lang         string // "es" (default), "en", or "" to ask
	OutPath      string // env file to write (default "chase.env")
	Force        bool   // overwrite OutPath without asking first
	In           io.Reader
	Out          io.Writer
	ReadSecret   func(r *bufio.Reader, prompt string) (string, error)
	TestAPI      func(baseURL, apiKey string) error
	TestTelegram func(token string) (username string, err error)
	Now          func() time.Time
}

// Result reports what was written, without any secret values.
type Result struct {
	Path string
	Keys []string
	Lang string
}

type texts struct {
	welcome, langQ, invalid, eofAbort, overwriteQ, aborted                                 string
	stepAPI, apiChoice, apiNone, api7, apiGemini, apiCustom                                string
	baseURL, cheapModel, strongModel, apiKey                                               string
	fallbackModels, fallbackChain, geminiFallbackQ, geminiFallbackKey, geminiFallbackModel string
	stepTelegram, telegramQ, telegramHelp, telegramToken                                   string
	ownerID, allowedIDs                                                                    string
	stepWhatsApp, whatsappQ, waCloud, waEvolution                                          string
	waNumbers, waVerify, waSecret, waAccess, waPhoneID                                     string
	waEvoURL, waEvoInst, waEvoKey                                                          string
	stepGemBridge, gemQ, gemURL, gemToken, gemTools, sharedDir                             string
	stepPaths, cerebroPath, ledgerPath                                                     string
	testQ, testAPIok, testAPIfail, testTGok, testTGfail                                    string
	continueQ, summary, writeQ, written, backupNote                                        string
	nextSteps, yes, no, optional, secretHint, masked                                       string
}

var es = texts{
	welcome:             "🐶 Chase — instalador guiado\nTe voy guiando paso a paso, como Hermes. Enter acepta el valor entre [corchetes].\nLas claves se escriben ocultas y quedan solo en tu archivo de entorno (permisos 600).",
	langQ:               "Idioma / Language: 1) Español  2) English",
	invalid:             "⚠️  Valor no válido, inténtalo otra vez.",
	eofAbort:            "instalación cancelada (fin de la entrada)",
	overwriteQ:          "Ya existe %s. ¿Reconfigurar? Se guarda una copia de respaldo (600) antes de reemplazarlo",
	aborted:             "Instalación cancelada. No se escribió nada.",
	stepAPI:             "\n— Paso 1 de 5 · Modelo (API) —\nSin clave, Chase responde solo lo determinista y la memoria (0 tokens). Puedes agregarla después.",
	apiChoice:           "Proveedor: 1) 7API (recomendado)  2) Google Gemini (tier gratis oficial)  3) Otro compatible con OpenAI  4) Sin modelo por ahora",
	apiNone:             "Modo determinista + memoria. Nada de gasto.",
	api7:                "7API: la clave la obtienes en tu cuenta de 7API; pégala aquí, no se verá.",
	apiGemini:           "Gemini gratis oficial: crea tu clave en Google AI Studio (aistudio.google.com/apikey) y pégala aquí, no se verá. Respeta los límites del tier gratis; Chase no rota claves ni evade cuotas.",
	apiCustom:           "Cualquier API compatible con OpenAI (base /v1).",
	baseURL:             "URL base de la API",
	cheapModel:          "Modelo diario (barato)",
	strongModel:         "Modelo fuerte (opcional, Enter para omitir)",
	apiKey:              "Clave API (oculta)",
	fallbackModels:      "Modelos de respaldo en la misma API, separados por coma (opcional, Enter para omitir)",
	fallbackChain:       "Otras APIs de respaldo, una por línea o separadas por ; con formato https://api.ejemplo.com/v1|modelo|clave (opcional, oculto, Enter para omitir)",
	geminiFallbackQ:     "¿Agregar la API de Google (tier gratis oficial) como respaldo? El preset sigue siendo tu proveedor principal",
	geminiFallbackKey:   "Clave de Google AI Studio (oculta; respeta límites, sin rotar claves)",
	geminiFallbackModel: "Modelo Google de respaldo",
	stepTelegram:        "\n— Paso 2 de 5 · Telegram —\nChase necesita su propio bot: en Telegram habla con @BotFather, /newbot, nombre Chase y un usuario terminado en bot. No reutilices el token de Hermes ni de otro bot en marcha (Telegram daría conflicto a los dos).",
	telegramQ:           "¿Conectar Telegram ahora?",
	telegramHelp:        "El token te lo entrega BotFather al crear el bot.",
	telegramToken:       "Token del bot de BotFather (oculto)",
	ownerID:             "Tu ID numérico de Telegram (dueño: aprueba usuarios con /approve; si no lo sabes, Enter y Chase te lo dice al escribirle /start)",
	allowedIDs:          "IDs aprobados extra, separados por coma (opcional)",
	stepWhatsApp:        "\n— Paso 3 de 5 · WhatsApp —\nRuta oficial de Meta con número dedicado (recomendada) o Evolution con instancia y número separados, nunca el número de otro agente.",
	whatsappQ:           "¿Conectar WhatsApp ahora?",
	waCloud:             "1) Cloud API oficial de Meta  2) Evolution API separada",
	waEvolution:         "Evolution: instancia nueva y número sacrificable, emparejado por QR.",
	waNumbers:           "Números permitidos con indicativo, separados por coma (ej. 573001234567)",
	waVerify:            "Verify token del webhook (lo inventas tú, el mismo va en Meta)",
	waSecret:            "App secret de Meta (oculto, opcional)",
	waAccess:            "Access token de Meta (oculto)",
	waPhoneID:           "Phone number ID de Meta",
	waEvoURL:            "URL de Evolution API",
	waEvoInst:           "Instancia de Evolution para Chase",
	waEvoKey:            "API key de Evolution (oculta)",
	stepGemBridge:       "\n— Paso 4 de 5 · GemBridge (opcional) —\nManos en tu servidor vía MCP, solo lectura y con fallback local: Chase nunca depende totalmente de él.",
	gemQ:                "¿Conectar GemBridge?",
	gemURL:              "URL MCP de GemBridge",
	gemToken:            "Token de GemBridge (oculto, opcional)",
	gemTools:            "Herramientas permitidas, separadas por coma (opcional; vacío = solo lectura automática)",
	stepPaths:           "\n— Paso 5 de 5 · Memoria y registro —",
	cerebroPath:         "Carpeta del cerebro (memoria Markdown)",
	ledgerPath:          "Archivo ledger de tokens (opcional, Enter = junto al cerebro)",
	testQ:               "¿Probar la conexión ahora? (API y Telegram, sin gastar tokens de modelo)",
	testAPIok:           "✅ API responde y la clave fue aceptada.",
	testAPIfail:         "⚠️  La API no respondió bien: %v",
	testTGok:            "✅ Telegram responde: tu bot es @%s.",
	testTGfail:          "⚠️  Telegram no aceptó el token: %v",
	continueQ:           "¿Seguir y guardar igual? Puedes corregir después reejecutando el instalador",
	summary:             "\n— Resumen (secretos enmascarados) —",
	writeQ:              "¿Escribir la configuración en %s?",
	written:             "✅ Configuración escrita en %s (permisos 600).",
	backupNote:          "Copia del archivo anterior: %s (permisos 600).",
	nextSteps:           "\nSiguientes pasos:\n  set -a; . %s; set +a\n  ./chase \"¿qué hora es?\"        # prueba de humo 5s: determinista, 0 tokens\n  ./chase doctor                  # salud completa sin gastar\n  ./chase -telegram              # si conectaste Telegram\n  ./chase -whatsapp              # si conectaste WhatsApp\nEn servidor con systemd, copia el archivo a /etc/chase/chase.env (600) y reinicia el servicio.\nPara dar acceso a alguien en Telegram: que le escriba /start al bot y tú apruebas con /approve <código>.",
	yes:                 "s",
	no:                  "n",
	optional:            "opcional",
	secretHint:          "no se verá al escribir",
	masked:              "•••• (%d caracteres)",
}

var en = texts{
	welcome:             "🐶 Chase — guided installer\nI will walk you through it step by step, Hermes-style. Enter accepts the value in [brackets].\nKeys are typed hidden and land only in your environment file (0600 permissions).",
	langQ:               "Idioma / Language: 1) Español  2) English",
	invalid:             "⚠️  Invalid value, please try again.",
	eofAbort:            "setup cancelled (end of input)",
	overwriteQ:          "%s already exists. Reconfigure? A backup copy (0600) is kept before replacing it",
	aborted:             "Setup cancelled. Nothing was written.",
	stepAPI:             "\n— Step 1 of 5 · Model (API) —\nWithout a key, Chase answers deterministic + memory only (0 tokens). You can add it later.",
	apiChoice:           "Provider: 1) 7API (recommended)  2) Google Gemini (official free tier)  3) Other OpenAI-compatible  4) No model for now",
	apiNone:             "Deterministic + memory mode. Zero spend.",
	api7:                "7API: get the key from your 7API account; paste it here, it will not be shown.",
	apiGemini:           "Official free Gemini: create your key in Google AI Studio (aistudio.google.com/apikey) and paste it here, it will not be shown. Free-tier limits apply; Chase never rotates keys or evades quotas.",
	apiCustom:           "Any OpenAI-compatible API (/v1 base).",
	baseURL:             "API base URL",
	cheapModel:          "Daily (cheap) model",
	strongModel:         "Strong model (optional, Enter to skip)",
	apiKey:              "API key (hidden)",
	fallbackModels:      "Fallback models on the same API, comma-separated (optional, Enter to skip)",
	fallbackChain:       "Other fallback APIs, one per line or ;-separated as https://api.example.com/v1|model|key (optional, hidden, Enter to skip)",
	geminiFallbackQ:     "Add the Google API (official free tier) as fallback? Your primary provider stays the preset",
	geminiFallbackKey:   "Google AI Studio key (hidden; respect limits, no key rotation)",
	geminiFallbackModel: "Google fallback model",
	stepTelegram:        "\n— Step 2 of 5 · Telegram —\nChase needs its own bot: in Telegram talk to @BotFather, /newbot, name Chase and a username ending in bot. Never reuse the token of Hermes or any other running bot (Telegram would conflict both).",
	telegramQ:           "Connect Telegram now?",
	telegramHelp:        "BotFather hands you the token when you create the bot.",
	telegramToken:       "BotFather bot token (hidden)",
	ownerID:             "Your numeric Telegram ID (owner: approves users with /approve; if unknown, Enter and Chase will tell you when you send /start)",
	allowedIDs:          "Extra approved IDs, comma-separated (optional)",
	stepWhatsApp:        "\n— Step 3 of 5 · WhatsApp —\nOfficial Meta Cloud API with a dedicated number (recommended), or Evolution with a separate instance and number — never another agent's number.",
	whatsappQ:           "Connect WhatsApp now?",
	waCloud:             "1) Official Meta Cloud API  2) Separate Evolution API",
	waEvolution:         "Evolution: new instance and a sacrificial number, paired by QR.",
	waNumbers:           "Allowed numbers with country code, comma-separated (e.g. 573001234567)",
	waVerify:            "Webhook verify token (you invent it; the same goes into Meta)",
	waSecret:            "Meta app secret (hidden, optional)",
	waAccess:            "Meta access token (hidden)",
	waPhoneID:           "Meta phone number ID",
	waEvoURL:            "Evolution API URL",
	waEvoInst:           "Evolution instance for Chase",
	waEvoKey:            "Evolution API key (hidden)",
	stepGemBridge:       "\n— Step 4 of 5 · GemBridge (optional) —\nHands on your server over MCP, read-only with local fallback: Chase never fully depends on it.",
	gemQ:                "Connect GemBridge?",
	gemURL:              "GemBridge MCP URL",
	gemToken:            "GemBridge token (hidden, optional)",
	gemTools:            "Allowed tools, comma-separated (optional; empty = automatic read-only)",
	stepPaths:           "\n— Step 5 of 5 · Memory and ledger —",
	cerebroPath:         "Cerebro folder (Markdown memory)",
	ledgerPath:          "Token ledger file (optional, Enter = next to the cerebro)",
	testQ:               "Test the connection now? (API and Telegram, no model tokens spent)",
	testAPIok:           "✅ API answers and the key was accepted.",
	testAPIfail:         "⚠️  The API did not answer well: %v",
	testTGok:            "✅ Telegram answers: your bot is @%s.",
	testTGfail:          "⚠️  Telegram did not accept the token: %v",
	continueQ:           "Continue and save anyway? You can fix it later by re-running the installer",
	summary:             "\n— Summary (secrets masked) —",
	writeQ:              "Write the configuration to %s?",
	written:             "✅ Configuration written to %s (0600 permissions).",
	backupNote:          "Backup of the previous file: %s (0600 permissions).",
	nextSteps:           "\nNext steps:\n  set -a; . %s; set +a\n  ./chase \"what time is it?\"     # 5s smoke test: deterministic, 0 tokens\n  ./chase doctor                  # full health, no spend\n  ./chase -telegram              # if you connected Telegram\n  ./chase -whatsapp              # if you connected WhatsApp\nOn a systemd server, copy the file to /etc/chase/chase.env (0600) and restart the service.\nTo grant someone Telegram access: they send /start to the bot and you approve with /approve <code>.",
	yes:                 "y",
	no:                  "n",
	optional:            "optional",
	secretHint:          "will not be shown while typing",
	masked:              "•••• (%d characters)",
}

type wizard struct {
	cfg    Config
	r      *bufio.Reader
	out    io.Writer
	t      texts
	lang   string
	values map[string]string
	order  []string
	secret map[string]bool
}

func (w *wizard) set(key, value string, isSecret bool) {
	if value == "" {
		return
	}
	if _, ok := w.values[key]; !ok {
		w.order = append(w.order, key)
	}
	w.values[key] = value
	if isSecret {
		w.secret[key] = true
	}
}

func (w *wizard) println(s string) { fmt.Fprintln(w.out, s) }

func (w *wizard) line() (string, error) {
	s, err := w.r.ReadString('\n')
	s = strings.TrimRight(s, "\r\n")
	if err != nil && s == "" {
		return "", fmt.Errorf("%s", w.t.eofAbort)
	}
	return strings.TrimSpace(s), nil
}

// ask prompts with an optional default and a validator (nil = any,
// empty allowed only when optional or a default exists).
func (w *wizard) ask(prompt, def string, optional bool, valid func(string) bool) (string, error) {
	for {
		if def != "" {
			fmt.Fprintf(w.out, "%s [%s]: ", prompt, def)
		} else {
			fmt.Fprintf(w.out, "%s: ", prompt)
		}
		s, err := w.line()
		if err != nil {
			return "", err
		}
		if s == "" {
			s = def
		}
		if s == "" && !optional {
			w.println(w.t.invalid)
			continue
		}
		if s != "" && valid != nil && !valid(s) {
			w.println(w.t.invalid)
			continue
		}
		return s, nil
	}
}

func (w *wizard) askSecret(prompt string, optional bool, valid func(string) bool) (string, error) {
	for {
		full := fmt.Sprintf("%s (%s): ", prompt, w.t.secretHint)
		var s string
		var err error
		if w.cfg.ReadSecret != nil {
			s, err = w.cfg.ReadSecret(w.r, full)
		} else {
			fmt.Fprint(w.out, full)
			s, err = w.line()
		}
		if err != nil {
			return "", err
		}
		s = strings.TrimSpace(s)
		if s == "" && !optional {
			w.println(w.t.invalid)
			continue
		}
		if s != "" && valid != nil && !valid(s) {
			w.println(w.t.invalid)
			continue
		}
		return s, nil
	}
}

func (w *wizard) yesNo(prompt string, def bool) (bool, error) {
	hint := w.t.no + "/" + strings.ToUpper(w.t.yes)
	if !def {
		hint = strings.ToUpper(w.t.no) + "/" + w.t.yes
	}
	for {
		fmt.Fprintf(w.out, "%s [%s]: ", prompt, hint)
		s, err := w.line()
		if err != nil {
			return false, err
		}
		switch strings.ToLower(s) {
		case "":
			return def, nil
		case "s", "si", "sí", "y", "yes":
			return true, nil
		case "n", "no":
			return false, nil
		}
		w.println(w.t.invalid)
	}
}

func (w *wizard) choice(prompt string, def, max int) (int, error) {
	for {
		fmt.Fprintf(w.out, "%s [%d]: ", prompt, def)
		s, err := w.line()
		if err != nil {
			return 0, err
		}
		if s == "" {
			return def, nil
		}
		if n, err := strconv.Atoi(s); err == nil && n >= 1 && n <= max {
			return n, nil
		}
		w.println(w.t.invalid)
	}
}

var (
	telegramTokenRe = regexp.MustCompile(`^[0-9]{5,}:[A-Za-z0-9_-]{20,}$`)
	phoneRe         = regexp.MustCompile(`^\+?[0-9]{7,15}$`)
)

func validURL(s string) bool {
	u, err := url.Parse(s)
	if err != nil || u.Host == "" {
		return false
	}
	if u.Scheme == "https" {
		return true
	}
	// Plain HTTP only for localhost (Evolution/GemBridge on the box).
	return u.Scheme == "http" && (u.Hostname() == "localhost" || u.Hostname() == "127.0.0.1" || u.Hostname() == "::1")
}

func validIDs(s string) bool {
	for _, p := range strings.Split(s, ",") {
		p = strings.TrimSpace(p)
		if p == "" {
			continue
		}
		if _, err := strconv.ParseInt(p, 10, 64); err != nil {
			return false
		}
	}
	return true
}

func validPhones(s string) bool {
	seen := false
	for _, p := range strings.Split(s, ",") {
		p = strings.TrimSpace(p)
		if p == "" {
			continue
		}
		if !phoneRe.MatchString(p) {
			return false
		}
		seen = true
	}
	return seen
}

func normalizePhones(s string) string {
	var out []string
	for _, p := range strings.Split(s, ",") {
		p = strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(p), "+"))
		if p != "" {
			out = append(out, p)
		}
	}
	return strings.Join(out, ",")
}

// Run executes the wizard and writes the env file on confirmation.
func Run(cfg Config) (Result, error) {
	if cfg.In == nil {
		cfg.In = os.Stdin
	}
	if cfg.Out == nil {
		cfg.Out = os.Stdout
	}
	if cfg.OutPath == "" {
		cfg.OutPath = "chase.env"
	}
	if cfg.Now == nil {
		cfg.Now = time.Now
	}
	w := &wizard{
		cfg: cfg, r: bufio.NewReader(cfg.In), out: cfg.Out,
		values: map[string]string{}, secret: map[string]bool{},
	}

	// Language first, before anything else, unless preset.
	w.lang = strings.ToLower(cfg.Lang)
	if w.lang != "es" && w.lang != "en" {
		w.t = es
		n, err := w.choice(es.langQ, 1, 2)
		if err != nil {
			return Result{}, err
		}
		if n == 2 {
			w.lang = "en"
		} else {
			w.lang = "es"
		}
	}
	if w.lang == "en" {
		w.t = en
	} else {
		w.t = es
	}
	w.println(w.t.welcome)

	if _, err := os.Stat(cfg.OutPath); err == nil && !cfg.Force {
		ok, err := w.yesNo(fmt.Sprintf(w.t.overwriteQ, cfg.OutPath), true)
		if err != nil {
			return Result{}, err
		}
		if !ok {
			w.println(w.t.aborted)
			return Result{}, fmt.Errorf("%s", w.t.aborted)
		}
	}

	if err := w.stepAPI(); err != nil {
		return Result{}, err
	}
	if err := w.stepTelegram(); err != nil {
		return Result{}, err
	}
	if err := w.stepWhatsApp(); err != nil {
		return Result{}, err
	}
	if err := w.stepGemBridge(); err != nil {
		return Result{}, err
	}
	if err := w.stepPaths(); err != nil {
		return Result{}, err
	}
	if err := w.testConnections(); err != nil {
		return Result{}, err
	}

	w.println(w.t.summary)
	for _, k := range w.order {
		v := w.values[k]
		if w.secret[k] {
			v = fmt.Sprintf(w.t.masked, len(v))
		}
		fmt.Fprintf(w.out, "  %s=%s\n", k, v)
	}
	ok, err := w.yesNo(fmt.Sprintf(w.t.writeQ, cfg.OutPath), true)
	if err != nil {
		return Result{}, err
	}
	if !ok {
		w.println(w.t.aborted)
		return Result{}, fmt.Errorf("%s", w.t.aborted)
	}
	backup, err := w.writeEnv()
	if err != nil {
		return Result{}, err
	}
	fmt.Fprintf(w.out, w.t.written+"\n", cfg.OutPath)
	if backup != "" {
		fmt.Fprintf(w.out, w.t.backupNote+"\n", backup)
	}
	fmt.Fprintf(w.out, w.t.nextSteps+"\n", shellQuote(cfg.OutPath))
	return Result{Path: cfg.OutPath, Keys: append([]string{}, w.order...), Lang: w.lang}, nil
}

func (w *wizard) stepAPI() error {
	w.println(w.t.stepAPI)
	n, err := w.choice(w.t.apiChoice, 1, 4)
	if err != nil {
		return err
	}
	if n == 4 {
		w.println(w.t.apiNone)
		return nil
	}
	defBase, defCheap := "https://7api.st/v1", "deepseek-v4.1-flash"
	if n == 1 {
		w.println(w.t.api7)
	} else if n == 2 {
		w.println(w.t.apiGemini)
		defBase, defCheap = "https://generativelanguage.googleapis.com/v1beta/openai", "gemini-3.1-flash-lite"
	} else {
		w.println(w.t.apiCustom)
		defBase, defCheap = "", ""
	}
	base, err := w.ask(w.t.baseURL, defBase, false, validURL)
	if err != nil {
		return err
	}
	cheap, err := w.ask(w.t.cheapModel, defCheap, false, nil)
	if err != nil {
		return err
	}
	strong, err := w.ask(w.t.strongModel, "", true, nil)
	if err != nil {
		return err
	}
	key, err := w.askSecret(w.t.apiKey, false, nil)
	if err != nil {
		return err
	}
	fbModels, err := w.ask(w.t.fallbackModels, "", true, nil)
	if err != nil {
		return err
	}
	fbChain, err := w.askSecret(w.t.fallbackChain, true, nil)
	if err != nil {
		return err
	}
	if n == 2 {
		w.set("GEMINI_API_KEY", key, true)
		w.set("CHASE_GEMINI_MODEL", cheap, false)
	} else {
		w.set("SEVENAPI_API_KEY", key, true)
		// Google API is only a compatibility option: offered as
		// fallback, never replacing the 7API preset by itself.
		addGemini, err := w.yesNo(w.t.geminiFallbackQ, false)
		if err != nil {
			return err
		}
		if addGemini {
			gKey, err := w.askSecret(w.t.geminiFallbackKey, false, nil)
			if err != nil {
				return err
			}
			gModel, err := w.ask(w.t.geminiFallbackModel, "gemini-3.1-flash-lite", false, nil)
			if err != nil {
				return err
			}
			w.set("GEMINI_API_KEY", gKey, true)
			w.set("CHASE_GEMINI_MODEL", gModel, false)
		}
	}
	w.set("CHASE_FALLBACK_MODELS", fbModels, false)
	w.set("CHASE_FALLBACKS", fbChain, true)
	w.set("CHASE_API_BASE", strings.TrimRight(base, "/"), false)
	w.set("CHASE_MODEL_CHEAP", cheap, false)
	w.set("CHASE_MODEL_STRONG", strong, false)
	return nil
}

func (w *wizard) stepTelegram() error {
	w.println(w.t.stepTelegram)
	ok, err := w.yesNo(w.t.telegramQ, true)
	if err != nil || !ok {
		return err
	}
	w.println(w.t.telegramHelp)
	token, err := w.askSecret(w.t.telegramToken, false, telegramTokenRe.MatchString)
	if err != nil {
		return err
	}
	owner, err := w.ask(w.t.ownerID, "", true, validIDs)
	if err != nil {
		return err
	}
	allowed, err := w.ask(w.t.allowedIDs, "", true, validIDs)
	if err != nil {
		return err
	}
	w.set("CHASE_TELEGRAM_BOT_TOKEN", token, true)
	w.set("CHASE_TELEGRAM_OWNER_IDS", owner, false)
	w.set("CHASE_TELEGRAM_ALLOWED_IDS", allowed, false)
	return nil
}

func (w *wizard) stepWhatsApp() error {
	w.println(w.t.stepWhatsApp)
	ok, err := w.yesNo(w.t.whatsappQ, false)
	if err != nil || !ok {
		return err
	}
	route, err := w.choice(w.t.waCloud, 1, 2)
	if err != nil {
		return err
	}
	numbers, err := w.ask(w.t.waNumbers, "", false, validPhones)
	if err != nil {
		return err
	}
	w.set("CHASE_WHATSAPP_ALLOWED_NUMBERS", normalizePhones(numbers), false)
	if route == 1 {
		verify, err := w.ask(w.t.waVerify, "", false, nil)
		if err != nil {
			return err
		}
		secret, err := w.askSecret(w.t.waSecret, true, nil)
		if err != nil {
			return err
		}
		access, err := w.askSecret(w.t.waAccess, false, nil)
		if err != nil {
			return err
		}
		phoneID, err := w.ask(w.t.waPhoneID, "", false, nil)
		if err != nil {
			return err
		}
		w.set("CHASE_WHATSAPP_VERIFY_TOKEN", verify, true)
		w.set("CHASE_WHATSAPP_APP_SECRET", secret, true)
		w.set("CHASE_WHATSAPP_ACCESS_TOKEN", access, true)
		w.set("CHASE_WHATSAPP_PHONE_NUMBER_ID", phoneID, false)
		return nil
	}
	w.println(w.t.waEvolution)
	evoURL, err := w.ask(w.t.waEvoURL, "http://127.0.0.1:8080", false, validURL)
	if err != nil {
		return err
	}
	inst, err := w.ask(w.t.waEvoInst, "chase", false, nil)
	if err != nil {
		return err
	}
	key, err := w.askSecret(w.t.waEvoKey, false, nil)
	if err != nil {
		return err
	}
	w.set("CHASE_WHATSAPP_EVOLUTION_URL", strings.TrimRight(evoURL, "/"), false)
	w.set("CHASE_WHATSAPP_EVOLUTION_INSTANCE", inst, false)
	w.set("CHASE_WHATSAPP_EVOLUTION_APIKEY", key, true)
	return nil
}

func (w *wizard) stepGemBridge() error {
	w.println(w.t.stepGemBridge)
	ok, err := w.yesNo(w.t.gemQ, false)
	if err != nil {
		return err
	}
	if !ok {
		// The shared assignments folder works on its own: Chase
		// leaves big tasks there for Gemini even without GemBridge.
		shared, err := w.ask(w.t.sharedDir, "", true, nil)
		if err != nil {
			return err
		}
		w.set("CHASE_SHARED_DIR", shared, false)
		return nil
	}
	gemURL, err := w.ask(w.t.gemURL, "", false, validURL)
	if err != nil {
		return err
	}
	token, err := w.askSecret(w.t.gemToken, true, nil)
	if err != nil {
		return err
	}
	tools, err := w.ask(w.t.gemTools, "", true, nil)
	if err != nil {
		return err
	}
	shared, err := w.ask(w.t.sharedDir, "", true, nil)
	if err != nil {
		return err
	}
	w.set("CHASE_GEMBRIDGE_URL", gemURL, false)
	w.set("CHASE_GEMBRIDGE_TOKEN", token, true)
	w.set("CHASE_GEMBRIDGE_TOOLS", tools, false)
	w.set("CHASE_SHARED_DIR", shared, false)
	return nil
}

func (w *wizard) stepPaths() error {
	w.println(w.t.stepPaths)
	cerebro, err := w.ask(w.t.cerebroPath, "examples/cerebro", false, nil)
	if err != nil {
		return err
	}
	ledger, err := w.ask(w.t.ledgerPath, "", true, nil)
	if err != nil {
		return err
	}
	// Paths are not env vars Chase reads today; keep them as comments
	// via dedicated keys the owner can use in service units/scripts.
	w.set("CHASE_CEREBRO", cerebro, false)
	w.set("CHASE_LEDGER", ledger, false)
	return nil
}

func (w *wizard) testConnections() error {
	key, hasKey := w.values["SEVENAPI_API_KEY"]
	if !hasKey {
		key, hasKey = w.values["GEMINI_API_KEY"]
	}
	token, hasToken := w.values["CHASE_TELEGRAM_BOT_TOKEN"]
	if !hasKey && !hasToken {
		return nil
	}
	ok, err := w.yesNo(w.t.testQ, true)
	if err != nil || !ok {
		return err
	}
	failed := false
	if hasKey {
		test := w.cfg.TestAPI
		if test == nil {
			test = testAPI
		}
		if err := test(w.values["CHASE_API_BASE"], key); err != nil {
			fmt.Fprintf(w.out, w.t.testAPIfail+"\n", err)
			w.println(Diagnose(w.lang, "api", err))
			failed = true
		} else {
			w.println(w.t.testAPIok)
		}
	}
	if hasToken {
		test := w.cfg.TestTelegram
		if test == nil {
			test = testTelegram
		}
		username, err := test(token)
		if err != nil {
			fmt.Fprintf(w.out, w.t.testTGfail+"\n", err)
			w.println(Diagnose(w.lang, "telegram", err))
			failed = true
		} else {
			fmt.Fprintf(w.out, w.t.testTGok+"\n", username)
		}
	}
	if failed {
		ok, err := w.yesNo(w.t.continueQ, true)
		if err != nil {
			return err
		}
		if !ok {
			w.println(w.t.aborted)
			return fmt.Errorf("%s", w.t.aborted)
		}
	}
	return nil
}

// testAPI checks GET {base}/models with the key. The error carries
// only the HTTP status, never the key.
func testAPI(baseURL, apiKey string) error {
	req, err := http.NewRequest("GET", strings.TrimRight(baseURL, "/")+"/models", nil)
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+apiKey)
	resp, err := httpx.Client(10 * time.Second).Do(req)
	if err != nil {
		return fmt.Errorf("network error")
	}
	defer resp.Body.Close()
	io.Copy(io.Discard, io.LimitReader(resp.Body, 1<<16))
	if resp.StatusCode != 200 {
		return fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	return nil
}

// testTelegram calls getMe. The token travels in the URL path (Bot
// API design) and is never included in errors or logs.
func testTelegram(token string) (string, error) {
	resp, err := httpx.Client(10 * time.Second).Get("https://api.telegram.org/bot" + token + "/getMe")
	if err != nil {
		return "", fmt.Errorf("network error")
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return "", fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	var body struct {
		OK     bool `json:"ok"`
		Result struct {
			Username string `json:"username"`
		} `json:"result"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 1<<16)).Decode(&body); err != nil || !body.OK {
		return "", fmt.Errorf("unexpected response")
	}
	return body.Result.Username, nil
}

func shellQuote(s string) string {
	return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
}

func (w *wizard) renderEnv() string {
	var b strings.Builder
	b.WriteString("# Chase environment — generated by `chase setup`. Keep 0600, never commit.\n")
	b.WriteString("# Entorno de Chase — generado por `chase setup`. Mantener 600, nunca subir al repo.\n")
	for _, k := range w.order {
		fmt.Fprintf(&b, "%s=%s\n", k, shellQuote(w.values[k]))
	}
	return b.String()
}

// writeEnv writes atomically with 0600, backing up any previous file.
func (w *wizard) writeEnv() (backup string, err error) {
	path := w.cfg.OutPath
	dir := filepath.Dir(path)
	if dir != "." && dir != "" {
		if err := os.MkdirAll(dir, 0o700); err != nil {
			return "", err
		}
	}
	if _, err := os.Stat(path); err == nil {
		backup = path + ".bak-" + w.cfg.Now().Format("20060102150405")
		data, err := os.ReadFile(path)
		if err != nil {
			return "", err
		}
		if err := os.WriteFile(backup, data, 0o600); err != nil {
			return "", err
		}
		if err := os.Chmod(backup, 0o600); err != nil {
			return "", err
		}
	}
	tmp, err := os.CreateTemp(dir, ".chase-env-*")
	if err != nil {
		return backup, err
	}
	tmpName := tmp.Name()
	defer os.Remove(tmpName)
	if err := tmp.Chmod(0o600); err != nil {
		tmp.Close()
		return backup, err
	}
	if _, err := tmp.WriteString(w.renderEnv()); err != nil {
		tmp.Close()
		return backup, err
	}
	if err := tmp.Close(); err != nil {
		return backup, err
	}
	if err := os.Rename(tmpName, path); err != nil {
		return backup, err
	}
	if err := os.Chmod(path, 0o600); err != nil {
		return backup, err
	}
	return backup, nil
}

// Diagnose turns a raw connection error into plain language a
// non-technical owner can fix in seconds (second-opinion list).
// It never echoes secrets: errors here carry status only.
func Diagnose(lang, what string, err error) string {
	msg := ""
	if err != nil {
		msg = err.Error()
	}
	es := lang != "en"
	switch {
	case strings.Contains(msg, "401") || strings.Contains(msg, "403"):
		if es {
			return "   → La clave/token fue rechazado: revisa que lo pegaste completo, sin espacios, y que es de esta API/bot. Crea uno nuevo si dudas."
		}
		return "   → Key/token rejected: check you pasted it whole, no spaces, and it belongs to this API/bot. Create a new one if unsure."
	case strings.Contains(msg, "404"):
		if es {
			return "   → No encontrado: la URL base o el modelo no existen en esa API. Revisa la URL (suele terminar en /v1) y el nombre exacto del modelo."
		}
		return "   → Not found: base URL or model does not exist on that API. Check the URL (usually ends in /v1) and the exact model name."
	case strings.Contains(msg, "429"):
		if es {
			return "   → Límite/saldo: la API pide esperar o no tienes saldo/cuota. Revisa tu cuenta y reintenta en unos minutos."
		}
		return "   → Rate limit/balance: the API asks to wait or you are out of credit. Check your account and retry in a few minutes."
	case strings.Contains(msg, "network"):
		if es {
			return "   → Sin conexión: revisa internet/DNS de este equipo y que la URL está bien escrita. Chase sigue funcionando determinista sin red."
		}
		return "   → No connection: check this machine's internet/DNS and the URL spelling. Chase still works deterministically offline."
	default:
		if es {
			return "   → Puedes guardar igual y corregir después con `chase setup`; sin modelo, Chase responde determinista y desde memoria (0 tokens)."
		}
		return "   → You can save anyway and fix later with `chase setup`; without a model Chase answers deterministically from memory (0 tokens)."
	}
}
