// Package setup is Chase's guided installer, in the spirit of the
// Hermes setup wizard: it walks the owner step by step through the
// model API, auxiliary models, the Telegram channel, the owner identity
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
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/iglm/chase/internal/envfile"
	"github.com/iglm/chase/internal/httpx"
	"github.com/iglm/chase/internal/localmodel"
	"github.com/iglm/chase/internal/model"
	"github.com/iglm/chase/internal/onboarding"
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

// ErrAborted means the person said no; the wizard already
// explained it on screen once, so callers must not print it
// again as an error (Lucas 2026-12-18: no double cancellation).
var ErrAborted = errors.New("setup aborted by owner")

// Config wires the wizard. In/Out default to stdin/stdout. ReadSecret
// receives the shared line reader and the prompt; nil means "read a
// plain line" (pipes and tests). TestAPI/TestTelegram are injectable
// so tests never touch the network; nil uses the real HTTP checks.
type Config struct {
	Lang         string // language code (es en pt fr de it nl ru zh ja km ko hi ar vi th id tr pl uk, or any ISO code) or "" to ask
	OutPath      string // env file to write (default "chase.env")
	Force        bool   // overwrite OutPath without asking first
	In           io.Reader
	Out          io.Writer
	ReadSecret   func(r *bufio.Reader, prompt string) (string, error)
	TestAPI      func(baseURL, apiKey string) error
	TestTelegram func(token string) (username string, err error)
	// Catalog reads a provider's public model catalog (with listed
	// prices) for the OpenRouter selector; injectable so tests
	// never touch the network. Nil uses the real catalog read:
	// OpenRouter publishes it without a key, so prices shown are
	// the ones listed today, never hard-coded.
	Catalog func(baseURL string) ([]model.ModelInfo, error)
	// LocalInstall runs the MODELO LOCAL RECOMENDADO POR CHASE
	// option: detect the machine, download the tested model and
	// Chase's own engine, and prove it starts. Injectable so
	// tests never download gigabytes; nil uses the real install.
	LocalInstall func(out io.Writer, lang string) (LocalChoice, error)
	Now          func() time.Time
}

// LocalChoice is what the recommended-local option installed.
type LocalChoice struct {
	ModelID   string
	ModelPath string
	RAMGB     float64
}

// Result reports what was written, without any secret values.
type Result struct {
	Path string
	Keys []string
	Lang string
}

type texts struct {
	welcome, langQ, invalid, eofAbort, overwriteQ, aborted                                 string
	stepAPI, apiChoice, apiNone, apiOpenRouter, apiGemini, apiCustom                       string
	baseURL, cheapModel, strongModel, apiKey                                               string
	fallbackModels, fallbackChain, geminiFallbackQ, geminiFallbackKey, geminiFallbackModel string
	stepTelegram, telegramQ, telegramHelp, telegramToken                                   string
	ownerID, allowedIDs                                                                    string
	stepGemBridge, gemQ, gemURL, gemToken, gemTools, sharedDir                             string
	stepPaths, cerebroPath, ledgerPath                                                     string
	testQ, testAPIok, testAPIfail, testTGok, testTGfail                                    string
	continueQ, summary, writeQ, written, backupNote                                        string
	nextSteps, yes, no, optional, secretHint, masked                                       string
	providerReady, stepPathsAuto, noModel, customModel, exactModelID                       string
	dailyModelTitle, strongModelTitle, skipForNow                                          string
}

var es = texts{
	welcome:             "🐶 Chase — instalador guiado\nTe voy guiando paso a paso, como Hermes. Enter acepta el valor entre [corchetes].\nLas claves se escriben ocultas y quedan solo en tu archivo de configuración, que solo tu usuario puede leer.",
	langQ:               "Idioma / Language: 1) Español  2) English",
	invalid:             "⚠️  Valor no válido, inténtalo otra vez.",
	eofAbort:            "instalación cancelada (fin de la entrada)",
	overwriteQ:          "Ya existe %s. ¿Reconfigurar? Se guarda una copia de respaldo antes de reemplazarlo",
	aborted:             "Instalación cancelada. No se escribió nada.",
	stepAPI:             "\n— Paso 1 de 4 · Modelo (API) —\nSin clave, Chase responde solo lo determinista y la memoria (0 tokens). Puedes agregarla después.",
	apiChoice:           "Proveedor (lista desplegable; Enter = OpenRouter recomendado)",
	apiNone:             "Modo determinista + memoria. Nada de gasto.",
	apiOpenRouter:       "OpenRouter (recomendado): crea tu clave en openrouter.ai/keys y pégala aquí, no se verá. También sirven plataformas oficiales (Google, OpenAI, Groq, Together, DeepSeek, Mistral, xAI) o locales.",
	apiGemini:           "Gemini gratis oficial: crea tu clave en Google AI Studio (aistudio.google.com/apikey) y pégala aquí, no se verá. Respeta los límites del tier gratis; Chase no rota claves ni evade cuotas.",
	apiCustom:           "Cualquier API compatible con OpenAI (base /v1). Los locales (9Router, OmniRoute, LiteLLM, Ollama, LM Studio, FreeLLM, freelm, llama.cpp, LocalAI, vLLM, Jan, GPT4All) deben estar corriendo en tu equipo o servidor; en Android, 127.0.0.1 es el teléfono.",
	baseURL:             "URL base de la API",
	cheapModel:          "Modelo diario (barato)",
	strongModel:         "Modelo fuerte (opcional, Enter para omitir)",
	apiKey:              "Clave API (oculta)",
	fallbackModels:      "Modelos de respaldo en la misma API, separados por coma (opcional, Enter para omitir)",
	fallbackChain:       "Otras APIs de respaldo, una por línea o separadas por ; con formato https://api.ejemplo.com/v1|modelo|clave (opcional, oculto, Enter para omitir)",
	geminiFallbackQ:     "¿Agregar la API de Google (tier gratis oficial) como respaldo? El preset sigue siendo tu proveedor principal",
	geminiFallbackKey:   "Clave de Google AI Studio (oculta; respeta límites, sin rotar claves)",
	geminiFallbackModel: "Modelo Google de respaldo",
	stepTelegram:        "\n— Paso 2 de 4 · Telegram (opcional, no lo necesitas para hablar con Chase) —\nSolo si quieres un bot además del chat local. Chase necesita su propio bot: en Telegram habla con @BotFather, /newbot, nombre Chase y un usuario terminado en bot. No reutilices el token de Hermes ni de otro bot en marcha (Telegram daría conflicto a los dos).",
	telegramQ:           "¿Conectar Telegram ahora?",
	telegramHelp:        "El token te lo entrega BotFather al crear el bot.",
	telegramToken:       "Token del bot de BotFather (oculto)",
	ownerID:             "Tu ID numérico de Telegram (dueño: aprueba usuarios con /approve; si no lo sabes, Enter y Chase te lo dice al escribirle /start)",
	allowedIDs:          "IDs aprobados extra, separados por coma (opcional)",
	stepGemBridge:       "\n— Paso 3 de 4 · GemBridge (opcional) —\nManos en tu servidor vía MCP, solo lectura y con fallback local: Chase nunca depende totalmente de él.",
	gemQ:                "¿Conectar GemBridge?",
	gemURL:              "URL MCP de GemBridge",
	gemToken:            "Token de GemBridge (oculto, opcional)",
	gemTools:            "Herramientas permitidas, separadas por coma (opcional; vacío = solo lectura automática)",
	sharedDir:           "Carpeta compartida de encargos (opcional)",
	stepPaths:           "\n— Paso 4 de 4 · Memoria y registro —",
	cerebroPath:         "Carpeta del cerebro (memoria Markdown)",
	ledgerPath:          "Archivo ledger de tokens (opcional, Enter = junto al cerebro)",
	testQ:               "¿Probar la conexión ahora? (API y Telegram, sin gastar tokens de modelo)",
	testAPIok:           "✅ API responde y la clave fue aceptada.",
	testAPIfail:         "⚠️  La API no respondió bien: %v",
	testTGok:            "✅ Telegram responde: tu bot es @%s.",
	testTGfail:          "⚠️  Telegram no aceptó el token: %v",
	continueQ:           "¿Seguir y guardar igual? Puedes corregir después reejecutando el instalador",
	summary:             "\n— Resumen en palabras sencillas —",
	writeQ:              "¿Escribir la configuración en %s?",
	written:             "✅ Configuración guardada en %s (solo tu usuario puede leerla).",
	backupNote:          "Copia del archivo anterior: %s.",
	nextSteps:           "\nListo. Habla con Chase sin Telegram:\n  chase            # chat en esta terminal, como Hermes\n  chase desktop    # chat de escritorio en tu navegador local\nLa configuración se carga sola; no tienes que cargar ningún archivo.\nTelegram es opcional: chase -telegram solo si lo conectaste.",
	yes:                 "s",
	no:                  "n",
	optional:            "opcional",
	secretHint:          "no se verá al escribir",
	masked:              "•••• (%d caracteres)",
	providerReady:       "✅ %s viene listo: URL automática. Escoge tus modelos y pega tu clave.",
	stepPathsAuto:       "\n— Paso 4 de 4 · Memoria — creada sola en %s",
	noModel:             "Sin modelo por ahora",
	customModel:         "Otro modelo: escribir su ID exacto (catálogo: openrouter.ai/models)",
	exactModelID:        "ID exacto del modelo",
	dailyModelTitle:     "Modelo diario de OpenRouter (Enter = automático)",
	strongModelTitle:    "Modelo fuerte de OpenRouter, solo cuando lo pidas (Enter = omitir)",
	skipForNow:          "Omitir por ahora (Enter)",
}

var en = texts{
	welcome:             "🐶 Chase — guided installer\nI will walk you through it step by step, Hermes-style. Enter accepts the value in [brackets].\nKeys are typed hidden and land only in your configuration file, readable only by your user.",
	langQ:               "Idioma / Language: 1) Español  2) English",
	invalid:             "⚠️  Invalid value, please try again.",
	eofAbort:            "setup cancelled (end of input)",
	overwriteQ:          "%s already exists. Reconfigure? A backup copy is kept before replacing it",
	aborted:             "Setup cancelled. Nothing was written.",
	stepAPI:             "\n— Step 1 of 4 · Model (API) —\nWithout a key, Chase answers deterministic + memory only (0 tokens). You can add it later.",
	apiChoice:           "Provider (dropdown list; Enter = recommended OpenRouter)",
	apiNone:             "Deterministic + memory mode. Zero spend.",
	apiOpenRouter:       "OpenRouter (recommended): create your key at openrouter.ai/keys and paste it here, it will not be shown. Official platforms (Google, OpenAI, Groq, Together, DeepSeek, Mistral, xAI) or local runtimes also work.",
	apiGemini:           "Official free Gemini: create your key in Google AI Studio (aistudio.google.com/apikey) and paste it here, it will not be shown. Free-tier limits apply; Chase never rotates keys or evades quotas.",
	apiCustom:           "Any OpenAI-compatible API (/v1 base). Local ones (9Router, OmniRoute, LiteLLM, Ollama, LM Studio, FreeLLM, freelm, llama.cpp, LocalAI, vLLM, Jan, GPT4All) must be running on your machine or server; on Android, 127.0.0.1 is the phone.",
	baseURL:             "API base URL",
	cheapModel:          "Daily (cheap) model",
	strongModel:         "Strong model (optional, Enter to skip)",
	apiKey:              "API key (hidden)",
	fallbackModels:      "Fallback models on the same API, comma-separated (optional, Enter to skip)",
	fallbackChain:       "Other fallback APIs, one per line or ;-separated as https://api.example.com/v1|model|key (optional, hidden, Enter to skip)",
	geminiFallbackQ:     "Add the Google API (official free tier) as fallback? Your primary provider stays the preset",
	geminiFallbackKey:   "Google AI Studio key (hidden; respect limits, no key rotation)",
	geminiFallbackModel: "Google fallback model",
	stepTelegram:        "\n— Step 2 of 4 · Telegram (optional, not needed to talk to Chase) —\nOnly if you want a bot besides the local chat. Chase needs its own bot: in Telegram talk to @BotFather, /newbot, name Chase and a username ending in bot. Never reuse the token of Hermes or any other running bot (Telegram would conflict both).",
	telegramQ:           "Connect Telegram now?",
	telegramHelp:        "BotFather hands you the token when you create the bot.",
	telegramToken:       "BotFather bot token (hidden)",
	ownerID:             "Your numeric Telegram ID (owner: approves users with /approve; if unknown, Enter and Chase will tell you when you send /start)",
	allowedIDs:          "Extra approved IDs, comma-separated (optional)",
	stepGemBridge:       "\n— Step 3 of 4 · GemBridge (optional) —\nHands on your server over MCP, read-only with local fallback: Chase never fully depends on it.",
	gemQ:                "Connect GemBridge?",
	gemURL:              "GemBridge MCP URL",
	gemToken:            "GemBridge token (hidden, optional)",
	gemTools:            "Allowed tools, comma-separated (optional; empty = automatic read-only)",
	sharedDir:           "Shared tasks folder (optional)",
	stepPaths:           "\n— Step 4 of 4 · Memory and ledger —",
	cerebroPath:         "Cerebro folder (Markdown memory)",
	ledgerPath:          "Token ledger file (optional, Enter = next to the cerebro)",
	testQ:               "Test the connection now? (API and Telegram, no model tokens spent)",
	testAPIok:           "✅ API answers and the key was accepted.",
	testAPIfail:         "⚠️  The API did not answer well: %v",
	testTGok:            "✅ Telegram answers: your bot is @%s.",
	testTGfail:          "⚠️  Telegram did not accept the token: %v",
	continueQ:           "Continue and save anyway? You can fix it later by re-running the installer",
	summary:             "\n— Summary in plain words —",
	writeQ:              "Write the configuration to %s?",
	written:             "✅ Configuration written to %s (readable only by your user).",
	backupNote:          "Backup of the previous file: %s (readable only by your user).",
	nextSteps:           "\nNext steps — talk to Chase with no Telegram:\n  chase            # terminal chat, Hermes-style\n  chase desktop    # desktop chat in your local browser\nConfiguration loads by itself; you never source any file.\nTelegram is optional: chase -telegram only if you connected it.",
	yes:                 "y",
	no:                  "n",
	optional:            "optional",
	secretHint:          "will not be shown while typing",
	masked:              "•••• (%d characters)",
	providerReady:       "✅ %s is ready: URL is automatic. Pick your models, then paste your key.",
	stepPathsAuto:       "\n— Step 4 of 4 · Memory — created automatically at %s",
	noModel:             "No model for now",
	customModel:         "Another model: type its exact ID (catalog: openrouter.ai/models)",
	exactModelID:        "Exact model ID",
	dailyModelTitle:     "OpenRouter daily model (Enter = automatic)",
	strongModelTitle:    "OpenRouter strong model, only when you ask for it (Enter = skip)",
	skipForNow:          "Skip for now (Enter)",
}

type wizard struct {
	cfg          Config
	r            *bufio.Reader
	out          io.Writer
	t            texts
	lang         string
	values       map[string]string
	order        []string
	secret       map[string]bool
	aux          map[model.AuxClass]string
	auxOffered   bool
	skipChannels bool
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
			if s == "" {
				return "", fmt.Errorf("%s", w.t.eofAbort)
			}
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
		case "s", "si", "sí", "y", "yes", "sim", "oui", "o", "ja", "j", "sì", "да", "д", "是", "好", "はい", "បាទ", "예", "हाँ", "نعم", "có", "ใช่", "ya", "evet", "e", "tak", "t", "так":
			return true, nil
		case "n", "no", "não", "nao", "non", "nein", "nee", "нет", "否", "不", "いいえ", "ទេ", "아니요", "नहीं", "لا", "không", "ไม่", "tidak", "hayır", "h", "nie", "ні":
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

// cleanURL accepts a pasted Markdown link [url](url) or <url>.
func cleanURL(s string) string {
	s = strings.TrimSpace(s)
	if i := strings.Index(s, "]("); i >= 0 && strings.HasSuffix(s, ")") {
		s = s[i+2 : len(s)-1]
	}
	return strings.Trim(s, "<> \t")
}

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
	w.lang = normalizeSetupLang(cfg.Lang)
	if w.lang == "" {
		w.t = es
		lang, err := w.askLanguage()
		if err != nil {
			return Result{}, err
		}
		w.lang = lang
	}
	w.t = textsFor(w.lang)
	if !wizardTranslated(w.lang) {
		// Declared, not pretended: the choice is saved and Chase
		// answers in it, but this wizard itself continues in English.
		w.println("🌐 " + w.lang + ": saved in CHASE_LANG; Chase will answer in that language. This wizard continues in English. / Guardado en CHASE_LANG; el asistente sigue en inglés.")
	}
	// Remember the choice so Chase keeps speaking it later.
	w.set("CHASE_LANG", w.lang, false)
	w.println(w.t.welcome)

	if _, err := os.Stat(cfg.OutPath); err == nil && !cfg.Force {
		ok, err := w.yesNo(fmt.Sprintf(w.t.overwriteQ, cfg.OutPath), true)
		if err != nil {
			return Result{}, err
		}
		if !ok {
			w.println(w.t.aborted)
			return Result{}, ErrAborted
		}
	}

	if err := w.stepAPI(); err != nil {
		return Result{}, err
	}
	if err := w.stepAuxiliaries(); err != nil {
		return Result{}, err
	}
	if err := w.stepTelegram(); err != nil {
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
	w.printPlainSummary()
	ok, err := w.yesNo(fmt.Sprintf(w.t.writeQ, cfg.OutPath), true)
	if err != nil {
		return Result{}, err
	}
	if !ok {
		w.println(w.t.aborted)
		return Result{}, ErrAborted
	}
	backup, err := w.writeEnv()
	if err != nil {
		return Result{}, err
	}
	fmt.Fprintf(w.out, w.t.written+"\n", cfg.OutPath)
	if backup != "" {
		fmt.Fprintf(w.out, w.t.backupNote+"\n", backup)
	}
	fmt.Fprintln(w.out, w.t.nextSteps)
	return Result{Path: cfg.OutPath, Keys: append([]string{}, w.order...), Lang: w.lang}, nil
}

// printPlainSummary says what was configured in plain words,
// never a dump of environment variables (Lucas 2026-12-18).
// Secrets are only ever "guardada", never shown.
func (w *wizard) printPlainSummary() {
	es := w.lang == "es" || w.lang == "pt"
	provider := w.values["CHASE_PROVIDER"]
	modelName := w.values["CHASE_MODEL_CHEAP"]
	if provider == "google" {
		modelName = w.values["CHASE_GEMINI_MODEL"]
	}
	switch {
	case provider == "":
		if es {
			w.println("  · Modelo: ninguno por ahora; Chase responde lo determinista y su memoria, sin costo.")
		} else {
			w.println("  · Model: none for now; Chase answers from deterministic tools and memory, at no cost.")
		}
	case provider == "llamacpp" && w.values["CHASE_LOCAL_MODEL_FILE"] != "":
		if es {
			fmt.Fprintf(w.out, "  · Modelo local recomendado: %s, en tu equipo, sin clave API.\n", modelName)
		} else {
			fmt.Fprintf(w.out, "  · Recommended local model: %s, on your machine, no API key.\n", modelName)
		}
	default:
		name := provider
		if preset, ok := model.ProviderByID(provider); ok {
			name = preset.Name
		}
		if es {
			fmt.Fprintf(w.out, "  · Proveedor: %s · modelo: %s · clave guardada oculta.\n", name, modelName)
		} else {
			fmt.Fprintf(w.out, "  · Provider: %s · model: %s · key stored hidden.\n", name, modelName)
		}
	}
	if w.values["CHASE_MODEL_TEXT"] != "" || w.values["CHASE_MODEL_DECISION"] != "" || w.values["CHASE_MODEL_EMBEDDINGS"] != "" {
		if es {
			w.println("  · Modelos auxiliares: configurados y activos; lo local sigue primero.")
		} else {
			w.println("  · Auxiliary models: configured and active; local tools still run first.")
		}
	}
	channels := []string{}
	if w.values["CHASE_TELEGRAM_BOT_TOKEN"] != "" {
		channels = append(channels, "Telegram")
	}
	if w.values["CHASE_GEMBRIDGE_URL"] != "" {
		channels = append(channels, "GemBridge")
	}
	if es {
		if len(channels) == 0 {
			w.println("  · Canales: ninguno; hablas con Chase en esta terminal o en su escritorio.")
		} else {
			fmt.Fprintf(w.out, "  · Canales conectados: %s.\n", strings.Join(channels, ", "))
		}
		fmt.Fprintf(w.out, "  · Memoria de Chase: %s\n", w.values["CHASE_CEREBRO"])
	} else {
		if len(channels) == 0 {
			w.println("  · Channels: none; you talk to Chase in this terminal or its desktop.")
		} else {
			fmt.Fprintf(w.out, "  · Connected channels: %s.\n", strings.Join(channels, ", "))
		}
		fmt.Fprintf(w.out, "  · Chase memory: %s\n", w.values["CHASE_CEREBRO"])
	}
}

// stepAPI is the Paso 1 selector, Hermes-simple (Lucas
// 2026-12-18): a short first screen with our own options first,
// never a 27-row wall. Enter keeps meaning OpenRouter
// recommended. Typing a name works too ("local", "7api",
// "custom"), and the full provider list lives behind option 5
// with search by name, so nobody must know commands or scroll
// a giant list. Numbers and names are the terminal equivalent
// of arrow-key navigation on Windows, Termux and Linux alike.
func (w *wizard) stepAPI() error {
	w.println(w.t.stepAPI)
	es := w.lang == "es" || w.lang == "pt"
	for {
		var menu strings.Builder
		if es {
			menu.WriteString("¿Cómo quieres que piense Chase? Escribe el número o el nombre y pulsa Enter:")
			menu.WriteString("\n  1) OpenRouter (recomendado) — una clave para muchos modelos")
			menu.WriteString("\n  2) ★ MODELO LOCAL RECOMENDADO POR CHASE — lo nuestro, en tu equipo, sin clave y sin costo por uso")
			menu.WriteString("\n  3) 7API — preconfigurado, solo pega tu clave")
			menu.WriteString("\n  4) Custom — configurar mi propio proveedor, paso a paso")
			menu.WriteString("\n  5) Ver todos los proveedores (puedes buscar por nombre)")
			menu.WriteString("\n  6) Sin modelo por ahora")
		} else {
			menu.WriteString("How should Chase think? Type the number or the name and press Enter:")
			menu.WriteString("\n  1) OpenRouter (recommended) — one key for many models")
			menu.WriteString("\n  2) ★ MODELO LOCAL RECOMENDADO POR CHASE — ours, on your machine, no key and no per-use cost")
			menu.WriteString("\n  3) 7API — preconfigured, just paste your key")
			menu.WriteString("\n  4) Custom — set up my own provider, step by step")
			menu.WriteString("\n  5) See every provider (you can search by name)")
			menu.WriteString("\n  6) No model for now")
		}
		fmt.Fprintf(w.out, "%s\n[1]: ", menu.String())
		answer, err := w.line()
		if err != nil {
			return err
		}
		switch strings.ToLower(strings.TrimSpace(answer)) {
		case "", "1", "openrouter":
			preset, _ := model.ProviderByID("openrouter")
			return w.stepPreset(preset)
		case "2", "local", "modelo local", "modelo local recomendado por chase":
			if err := w.stepLocalRecommended(); err != nil {
				w.println(err.Error())
				continue
			}
			return nil
		case "3", "7api":
			preset, _ := model.ProviderByID("7api")
			return w.stepPreset(preset)
		case "4", "custom":
			preset, _ := model.ProviderByID("custom")
			return w.stepPreset(preset)
		case "5", "todos", "ver todos", "all":
			preset, back, err := w.pickFromAllProviders()
			if err != nil {
				return err
			}
			if back {
				continue
			}
			return w.stepPreset(preset)
		case "6", "sin modelo", "none", "no":
			w.println(w.t.apiNone)
			return nil
		default:
			// A typed provider name searches the full list.
			if preset, ok := model.ProviderByID(answer); ok {
				return w.stepPreset(preset)
			}
			w.println(w.t.invalid)
		}
	}
}

// pickFromAllProviders is the full catalog behind option 5, with
// search: type part of a name to filter, a number to choose, or
// "volver" to return to the short screen.
func (w *wizard) pickFromAllProviders() (model.ProviderPreset, bool, error) {
	es := w.lang == "es" || w.lang == "pt"
	filter := ""
	for {
		var shown []model.ProviderPreset
		for _, preset := range model.ProviderPresets {
			if filter == "" || strings.Contains(strings.ToLower(preset.Name+" "+preset.ID), filter) {
				shown = append(shown, preset)
			}
		}
		if es {
			w.println("Todos los proveedores. Escribe un número, parte de un nombre para buscar, o «volver»:")
		} else {
			w.println("Every provider. Type a number, part of a name to search, or \"back\":")
		}
		for i, preset := range shown {
			note := preset.NoteES
			if !es {
				note = preset.NoteEN
			}
			fmt.Fprintf(w.out, "  %d) %s — %s\n", i+1, preset.Name, note)
		}
		fmt.Fprint(w.out, "[volver]: ")
		answer, err := w.line()
		if err != nil {
			return model.ProviderPreset{}, false, err
		}
		answer = strings.ToLower(strings.TrimSpace(answer))
		if answer == "" || answer == "volver" || answer == "back" {
			return model.ProviderPreset{}, true, nil
		}
		if n, err := strconv.Atoi(answer); err == nil {
			if n >= 1 && n <= len(shown) {
				return shown[n-1], false, nil
			}
			w.println(w.t.invalid)
			continue
		}
		filter = answer
	}
}

// stepLocalRecommended is option 2 of Paso 1: Chase detects the
// real machine, recommends the tested local model that fits its
// RAM, downloads model plus its own engine, proves it starts and
// leaves everything configured. It also proposes the local
// auxiliary pack the same engine can serve without extra memory,
// in plain words, and says honestly when the machine cannot.
func (w *wizard) stepLocalRecommended() error {
	es := w.lang == "es" || w.lang == "pt"
	// Offer auxiliaries BEFORE the big download (Lucas
	// 2026-12-18): when the download failed on Termux he never
	// even saw this indispensable step. The offer uses detected
	// RAM; configuration is written only after a verified install.
	ram := localmodel.Detect().RAMGB
	if es {
		w.println("Modelos auxiliares locales que tu equipo sí puede llevar, con el mismo motor y sin descargar nada más:")
		w.println("  · Texto auxiliar: ayuda a redactar y resumir sin gastar API.")
		w.println("  · Decisiones: clasifica y responde sí o no para que Chase escoja caminos.")
		w.println("  · Memoria por significado: encuentra tus notas por la idea, no solo por la palabra exacta.")
		if ram >= 4 {
			w.println("  · Reordenar resultados (solo si el presupuesto de memoria lo deja cómodo): pone primero lo más parecido a lo que pediste, usando el auxiliar de decisiones.")
		} else {
			w.println("  · Reordenar resultados no te lo propongo: con tu memoria iría lento y puede ahogar el equipo.")
		}
		w.println("  · Ver imágenes y video no te lo propongo en local: este modelo probado es solo de texto.")
	} else {
		w.println("Local auxiliary models your machine can carry, on the same engine with nothing else to download:")
		w.println("  · Auxiliary text: helps draft and summarize without spending API.")
		w.println("  · Decisions: classifies and answers yes or no so Chase can pick paths.")
		w.println("  · Meaning memory: finds your notes by the idea, not only by the exact word.")
		if ram >= 4 {
			w.println("  · Reordering results: puts what best matches your request first, using the decision auxiliary.")
		} else {
			w.println("  · I do not propose result reordering: with your memory it would be slow and could choke the machine.")
		}
		w.println("  · Seeing images and video is not proposed locally: this tested model is text-only.")
	}
	q := "¿Dejar configurados esos auxiliares locales? (Enter = sí)"
	if !es {
		q = "Leave those local auxiliaries configured? (Enter = yes)"
	}
	wantAux, err := w.yesNo(q, true)
	if err != nil {
		return err
	}
	w.auxOffered = true
	install := w.cfg.LocalInstall
	if install == nil {
		install = installRecommendedLocal
	}
	choice, err := install(w.out, w.lang)
	if err != nil {
		return err
	}
	w.set("CHASE_PROVIDER", "llamacpp", false)
	w.set("CHASE_API_BASE", "http://127.0.0.1:8080/v1", false)
	w.set("CHASE_MODEL_CHEAP", choice.ModelID, false)
	w.set("CHASE_MODEL_STRONG", "", false)
	w.set("CHASE_FALLBACK_MODELS", "", false)
	w.set("CHASE_FALLBACKS", "", true)
	w.set("CHASE_LOCAL_MODEL_FILE", choice.ModelPath, false)
	w.set("CHASE_MODEL_CONTEXT_TOKENS", fmt.Sprint(localmodel.ContextTokensFor(localmodel.Detect(), localmodel.Model{PeakRAMMB: 1888})), false)
	if wantAux {
		for _, class := range []string{"TEXT", "DECISION", "EMBEDDINGS"} {
			w.set("CHASE_MODEL_"+class, choice.ModelID, false)
			w.set("CHASE_MODEL_"+class+"_BASE", "http://127.0.0.1:8080/v1", false)
		}
		// No CHASE_MODEL_RERANK pointing at the chat GGUF: llama.cpp
		// /rerank needs a reranking model. Rerank runs through the
		// decision auxiliary instead (validated permutation).
	}
	return nil
}

// stepAuxiliaries is the Hermes-style auxiliary step for every
// non-local route. Lucas (2026-12-18): auxiliaries are
// indispensable and must be offered in setup, not hidden behind
// a command. OpenRouter's catalog pack already offered them
// inside its selector; every other route gets the offer here.
func (w *wizard) stepAuxiliaries() error {
	if w.auxOffered {
		return nil
	}
	w.auxOffered = true
	es := w.lang == "es" || w.lang == "pt"
	cheap := w.values["CHASE_MODEL_CHEAP"]
	if w.values["CHASE_PROVIDER"] == "google" {
		cheap = w.values["CHASE_GEMINI_MODEL"]
	}
	if cheap == "" {
		if es {
			w.println("\n— Modelos auxiliares —\nSin modelo principal no configuro auxiliares de API. Si escoges el modelo local recomendado, Chase te ofrece texto auxiliar, decisiones, memoria por significado y reordenamiento en tu propio equipo, sin descargar nada más.")
		} else {
			w.println("\n— Auxiliary models —\nWith no main model I do not configure API auxiliaries. If you pick the recommended local model, Chase offers auxiliary text, decisions, meaning memory and reordering on your own machine, with nothing else to download.")
		}
		return nil
	}
	if es {
		w.println("\n— Modelos auxiliares —")
		w.println("Como en Hermes, Chase puede usar modelos especialistas para el trabajo fino, y lo local sigue primero:")
		w.println("  · Texto auxiliar y decisiones: redactar, resumir, clasificar y responder sí o no.")
		w.println("  · Memoria por significado y reordenamiento: solo si tu proveedor publica modelos de embeddings/rerank; no te invento clases que no existan.")
		w.println("  · Visión, audio e imagen: quedan para escogerlas con /model auxiliares cuando tu proveedor las publique.")
	} else {
		w.println("\n— Auxiliary models —")
		w.println("Hermes-style, Chase can use specialist models for the fine work, and local tools still run first:")
		w.println("  · Auxiliary text and decisions: draft, summarize, classify and answer yes or no.")
		w.println("  · Meaning memory and reordering: only if your provider publishes embeddings/rerank models; I will not invent classes that do not exist.")
		w.println("  · Vision, audio and image: pick them later with /model auxiliares when your provider publishes them.")
	}
	// Try the provider's public catalog for specialist classes.
	pack := map[model.AuxClass]string{}
	base := w.values["CHASE_API_BASE"]
	if base != "" && w.values["CHASE_PROVIDER"] != "google" {
		catalog := w.cfg.Catalog
		if catalog == nil {
			catalog = func(base string) ([]model.ModelInfo, error) {
				ctx, cancel := context.WithTimeout(context.Background(), 4*time.Second)
				defer cancel()
				return model.ListCatalog(ctx, base, "", nil)
			}
		}
		if models, err := catalog(base); err == nil {
			for _, class := range []model.AuxClass{model.AuxVision, model.AuxVideo, model.AuxDecision, model.AuxAudioDecision, model.AuxEmbeddings, model.AuxRerank, model.AuxTranscription, model.AuxSpeech, model.AuxImage, model.AuxVideoGeneration} {
				if recs := model.RecommendAux(class, models, 1); len(recs) > 0 {
					pack[class] = recs[0].Model.ID
				}
			}
		}
	}
	if len(pack) > 0 {
		for class, id := range pack {
			fmt.Fprintf(w.out, "  · %s: %s\n", class, id)
		}
	} else if es {
		fmt.Fprintf(w.out, "Tu proveedor no publicó un catálogo especialista que pueda leer, así que te propongo usar tu modelo diario (%s) como texto auxiliar y decisiones. Embeddings y rerank no los configuro a ciegas.\n", cheap)
	} else {
		fmt.Fprintf(w.out, "Your provider published no specialist catalog I can read, so I propose your daily model (%s) as auxiliary text and decisions. I will not configure embeddings or rerank blindly.\n", cheap)
	}
	q := "¿Dejar configurados esos modelos auxiliares? (Enter = sí)"
	if !es {
		q = "Leave those auxiliary models configured? (Enter = yes)"
	}
	ok, err := w.yesNo(q, true)
	if err != nil || !ok {
		return err
	}
	if len(pack) == 0 {
		pack[model.AuxText] = cheap
		pack[model.AuxDecision] = cheap
	}
	for class, id := range pack {
		w.set("CHASE_MODEL_"+strings.ToUpper(string(class)), id, false)
	}
	// One-step pack (Lucas 2026-12-24): declared monthly cap and
	// audit from day one; the owner can raise it or set 0 for no
	// cap. Putting the API was enough.
	w.set("CHASE_AUX_MAX_USD_MES", "5", false)
	for class := range model.DefaultOffClasses {
		if _, ok := pack[class]; ok {
			w.set("CHASE_MODEL_"+strings.ToUpper(string(class))+"_ENABLED", "false", false)
		}
	}
	if _, hasText := pack[model.AuxText]; !hasText {
		w.set("CHASE_MODEL_TEXT", cheap, false)
	}
	return nil
}

// installRecommendedLocal is the real option-2 install: detect,
// recommend by real RAM, download model and engine once, prove
// the engine starts, stop it. Nothing is left for the person to
// configure by hand.
func installRecommendedLocal(out io.Writer, lang string) (LocalChoice, error) {
	es := lang == "es" || lang == "pt"
	h := localmodel.Detect()
	fmt.Fprintln(out, localmodel.Describe(h, lang))
	m, ok := localmodel.Recommend(h)
	if !ok {
		if es {
			return LocalChoice{}, fmt.Errorf("Este equipo no alcanza para un modelo local honesto, así que no descargo nada que lo vaya a ahogar. Escoge otra opción de la lista, por ejemplo OpenRouter o 7API con tu clave.")
		}
		return LocalChoice{}, fmt.Errorf("This machine cannot carry an honest local model, so I will not download anything that would choke it. Pick another option from the list, for example OpenRouter or 7API with your key.")
	}
	dir := os.Getenv("CHASE_LOCAL_MODEL_DIR")
	if dir == "" {
		if home, err := os.UserHomeDir(); err == nil {
			dir = filepath.Join(home, ".chase", "modelos")
		} else {
			dir = "modelos"
		}
	}
	last := int64(-1)
	dst, err := localmodel.Download(m, dir, func(done, total int64) {
		if total <= 0 {
			return
		}
		pct := done * 100 / total
		if pct/10 != last/10 {
			last = pct
			fmt.Fprintf(out, "\r  %d%%", pct)
		}
	})
	if err != nil {
		return LocalChoice{}, err
	}
	fmt.Fprintln(out)
	if es {
		fmt.Fprintln(out, "Descargando el motor propio de Chase (una sola vez, verificado) y probando que arranca...")
	} else {
		fmt.Fprintln(out, "Downloading Chase's own engine (once, verified) and proving it starts...")
	}
	bin, err := localmodel.EnsureEngine(dir, nil)
	if err != nil {
		return LocalChoice{}, err
	}
	eng, err := localmodel.StartEngine(bin, dst)
	if err != nil {
		return LocalChoice{}, err
	}
	probe := localmodel.SpanishProbe(context.Background(), eng.BaseURL, m.ID, nil)
	eng.Stop()
	if es {
		fmt.Fprintf(out, "Prueba en español tras instalar: %s.\n", strings.Join(probe.Details, "; "))
		if probe.Refusal {
			fmt.Fprintln(out, "Aviso honesto: el modelo se negó en un tema adulto legal; Chase conserva su frontera legal y probará otra ruta cuando exista, sin censurar por su cuenta.")
		}
	} else {
		fmt.Fprintf(out, "Spanish probe after install: %s.\n", strings.Join(probe.Details, "; "))
	}
	if es {
		fmt.Fprintln(out, "Listo y probado: modelo local y motor quedaron funcionando en tu equipo, sin clave API.")
	} else {
		fmt.Fprintln(out, "Done and tested: the local model and engine are working on your machine, with no API key.")
	}
	return LocalChoice{ModelID: m.ID, ModelPath: dst, RAMGB: h.RAMGB}, nil
}

func (w *wizard) stepPreset(preset model.ProviderPreset) error {
	defBase, defCheap := preset.BaseURL, preset.DefaultCheap
	switch preset.ID {
	case "openrouter":
		w.println(w.t.apiOpenRouter)
	case "google":
		w.println(w.t.apiGemini)
	default:
		w.println(w.t.apiCustom)
	}
	// Known providers come ready: URL and models are automatic.
	// The user only pastes the key — no complicated URLs, ever.
	// Only the custom escape hatch asks for a base URL.
	base, cheap, strong := defBase, defCheap, preset.DefaultStrong
	fbModels, fbChain := "", ""
	if preset.ID == "custom" {
		if w.lang == "es" || w.lang == "pt" {
			w.println("Custom, paso a paso. Son tres datos y yo te guío:")
			w.println("  1) Dirección base: la que te dio tu proveedor, casi siempre termina en /v1. Ejemplo: https://api.ejemplo.com/v1 (si corre en tu equipo, por ejemplo http://127.0.0.1:11434/v1).")
			w.println("  2) Nombre del modelo: tal como lo escribe tu proveedor. Ejemplo: llama3.1 o gpt-4o-mini.")
			w.println("  3) Tu clave API: se escribe oculta y queda solo en tu archivo. Si tu servidor local no usa clave, deja Enter.")
			w.println("Al final te ofrezco probar la conexión para confirmar que quedó bien.")
		} else {
			w.println("Custom, step by step. Three things and I guide you:")
			w.println("  1) Base address: the one your provider gave you, it usually ends in /v1. Example: https://api.example.com/v1 (on your own machine, for example http://127.0.0.1:11434/v1).")
			w.println("  2) Model name: exactly as your provider writes it. Example: llama3.1 or gpt-4o-mini.")
			w.println("  3) Your API key: typed hidden, stored only in your file. If your local server uses no key, just press Enter.")
			w.println("At the end I offer to test the connection so you know it works.")
		}
		var err error
		base, err = w.ask(w.t.baseURL, defBase, false, func(v string) bool { return validURL(cleanURL(v)) })
		if err != nil {
			return err
		}
		base = cleanURL(base)
		cheap, err = w.ask(w.t.cheapModel, defCheap, false, nil)
		if err != nil {
			return err
		}
		strong, err = w.ask(w.t.strongModel, preset.DefaultStrong, true, nil)
		if err != nil {
			return err
		}
	} else {
		w.println(fmt.Sprintf(w.t.providerReady, preset.Name))
	}
	if preset.ID == "google" {
		// Real model choice, never a silent default dressed as
		// "pick your models" (Lucas 2026-12-18).
		if w.lang == "es" || w.lang == "pt" {
			w.println("Escoge tu modelo de Gemini:\n  1) gemini-3.1-flash-lite — rápido y económico (recomendado)\n  2) gemini-2.5-flash — más capaz\n  3) Otro: escribe el nombre exacto")
		} else {
			w.println("Pick your Gemini model:\n  1) gemini-3.1-flash-lite — fast and economical (recommended)\n  2) gemini-2.5-flash — more capable\n  3) Other: type the exact name")
		}
		n, err := w.choice("Modelo / Model", 1, 3)
		if err != nil {
			return err
		}
		switch n {
		case 1:
			cheap = "gemini-3.1-flash-lite"
		case 2:
			cheap = "gemini-2.5-flash"
		case 3:
			cheap, err = w.ask(w.t.cheapModel, "", false, nil)
			if err != nil {
				return err
			}
		}
	}
	if preset.Local {
		// Local runtimes serve whatever model the owner loaded or
		// downloaded; Enter keeps the preset default, typing the
		// exact local model name makes it work first try.
		var err error
		cheap, err = w.ask(w.t.cheapModel, defCheap, false, nil)
		if err != nil {
			return err
		}
	}
	if preset.ID == "openrouter" {
		var err error
		cheap, strong, err = w.chooseOpenRouterModels()
		if err != nil {
			return err
		}
	}
	key, err := w.askSecret(w.t.apiKey, preset.Local || preset.ID == "custom", nil)
	if err != nil {
		return err
	}
	w.set("CHASE_PROVIDER", preset.ID, false)
	if preset.ID == "google" {
		w.set("GEMINI_API_KEY", key, true)
		w.set("CHASE_GEMINI_MODEL", cheap, false)
	} else {
		keyEnv := preset.KeyEnv
		if keyEnv == "" {
			keyEnv = "CHASE_API_KEY"
		}
		w.set(keyEnv, key, true)
		// Google API is only a compatibility option: offered as
		// fallback, never replacing the chosen primary by itself.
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
	for class, id := range w.aux {
		w.set("CHASE_MODEL_"+strings.ToUpper(string(class)), id, false)
	}
	return nil
}

// chooseOpenRouterModels shows the model selector Lucas asked for:
// daily model first (Enter = openrouter/auto), then the optional
// strong model (Enter = skip). The last option in each list is a
// custom ID typed by the owner; nothing is forced.
func (w *wizard) chooseOpenRouterModels() (cheap, strong string, err error) {
	// Prices exactly as OpenRouter lists them today, read from its
	// public catalog before any key exists (Lucas 2026-12-15:
	// Chase recommends and shows the listed price). No connection
	// or unknown model -> say so, never invent a price.
	prices := map[string]model.ModelInfo{}
	preset, _ := model.ProviderByID("openrouter")
	catalog := w.cfg.Catalog
	if catalog == nil {
		catalog = func(base string) ([]model.ModelInfo, error) {
			ctx, cancel := context.WithTimeout(context.Background(), 4*time.Second)
			defer cancel()
			return model.ListCatalog(ctx, base, "", nil)
		}
	}
	var models []model.ModelInfo
	if got, cerr := catalog(preset.BaseURL); cerr == nil {
		models = got
		for _, m := range models {
			prices[m.ID] = m
		}
	}
	priceNote := func(id string) string {
		lang := "en"
		if w.lang == "es" || w.lang == "pt" {
			lang = "es"
		}
		if m, ok := prices[id]; ok {
			if price := m.PriceLabel(lang); price != "" {
				if lang == "es" {
					return " · " + price + " (precio OpenRouter hoy)"
				}
				return " · " + price + " (OpenRouter price today)"
			}
		}
		if id == "openrouter/auto" {
			if lang == "es" {
				return " · precio variable según el modelo que escoja el router"
			}
			return " · variable price, depends on the model the router picks"
		}
		if lang == "es" {
			return " · precio no leído (sin conexión; ver openrouter.ai/models)"
		}
		return " · price not read (offline; see openrouter.ai/models)"
	}
	pick := func(title string, options []model.ModelOption, allowSkip bool) (string, error) {
		var menu strings.Builder
		menu.WriteString(title)
		offset := 1
		if allowSkip {
			offset = 2
			menu.WriteString("\n  1) " + w.t.skipForNow)
		}
		for i, opt := range options {
			note := opt.NoteES
			if w.lang != "es" && w.lang != "pt" {
				note = opt.NoteEN
			}
			star := ""
			if i == 0 {
				if w.lang == "es" || w.lang == "pt" {
					star = " ★ recomendado por Chase"
				} else {
					star = " ★ recommended by Chase"
				}
			}
			fmt.Fprintf(&menu, "\n  %d) %s — %s%s%s", i+offset, opt.ID, note, star, priceNote(opt.ID))
		}
		custom := len(options) + offset
		fmt.Fprintf(&menu, "\n  %d) %s", custom, w.t.customModel)
		n, err := w.choice(menu.String(), 1, custom)
		if err != nil {
			return "", err
		}
		switch {
		case allowSkip && n == 1:
			return "", nil
		case n == custom:
			return w.ask(w.t.exactModelID, "", false, nil)
		default:
			return options[n-offset].ID, nil
		}
	}
	dailyTitle := w.t.dailyModelTitle
	strongTitle := w.t.strongModelTitle
	cheap, err = pick(dailyTitle, model.OpenRouterDailyModels, false)
	if err != nil {
		return "", "", err
	}
	strong, err = pick(strongTitle, model.OpenRouterStrongModels, true)
	if err != nil {
		return "", "", err
	}
	// Auxiliary pack (Lucas 2026-12-16): an old PC plus one API
	// key can borrow eyes, ears, voice and judgment from cheap
	// specialist models, while local tools still run first and
	// Chase never depends on the API. Suggest, never impose:
	// Enter accepts the pack, "n" leaves every slot unset.
	if len(models) > 0 {
		classes := []model.AuxClass{
			model.AuxVision, model.AuxVideo, model.AuxDecision,
			model.AuxAudioDecision, model.AuxEmbeddings, model.AuxRerank,
			model.AuxTranscription, model.AuxSpeech, model.AuxImage,
		}
		pack := map[model.AuxClass]string{}
		var lines []string
		for _, class := range classes {
			recs := model.RecommendAux(class, models, 1)
			if len(recs) == 0 {
				continue
			}
			r := recs[0]
			pack[class] = r.Model.ID
			price := r.Model.PriceLabel("en")
			if w.lang == "es" || w.lang == "pt" {
				price = r.Model.PriceLabel("es")
			}
			if price != "" {
				price = " · " + price
			}
			lines = append(lines, fmt.Sprintf("  · %s: %s%s", class, r.Model.ID, price))
		}
		if len(pack) > 0 {
			w.auxOffered = true
			if w.lang == "es" || w.lang == "pt" {
				w.println("Modelos auxiliares sugeridos para este equipo (baratos, estables, precio OpenRouter hoy; lo local sigue primero y sin API Chase sigue trabajando):")
			} else {
				w.println("Suggested auxiliary models for this machine (cheap, stable, OpenRouter price today; local tools still run first and Chase keeps working without an API):")
			}
			for _, line := range lines {
				w.println(line)
			}
			q := "Accept this auxiliary pack? You can change any slot later with /model <class>"
			if w.lang == "es" || w.lang == "pt" {
				q = "¿Aceptar este paquete auxiliar? Puedes cambiar cualquier clase después con /model <clase>"
			}
			ok, qerr := w.yesNo(q, true)
			if qerr != nil {
				return "", "", qerr
			}
			if ok {
				w.aux = pack
			}
		}
	}
	return cheap, strong, nil
}

func (w *wizard) stepTelegram() error {
	// One fast exit for people who only want to talk to Chase:
	// "saltar" skips Telegram and GemBridge together.
	if w.lang == "es" || w.lang == "pt" {
		w.println("\n— Canales opcionales —\nTelegram y GemBridge son extras. Si solo quieres hablar con Chase, escribe «saltar» y terminamos ya.")
	} else {
		w.println("\n— Optional channels —\nTelegram and GemBridge are extras. If you only want to talk to Chase, type \"skip\" and we finish now.")
	}
	fmt.Fprintf(w.out, "%s [%s]: ", w.t.telegramQ, strings.ToUpper(w.t.no))
	answer, err := w.line()
	if err != nil {
		return err
	}
	switch strings.ToLower(strings.TrimSpace(answer)) {
	case "saltar", "skip":
		w.skipChannels = true
		w.set("CHASE_SHARED_DIR", "", false)
		return nil
	case "", "n", "no", "não", "nao", "non", "nein", "nee":
		return nil
	case "s", "si", "sí", "y", "yes", "sim", "oui", "ja":
	default:
		w.println(w.t.invalid)
		return w.stepTelegram()
	}
	w.println(w.t.stepTelegram)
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

func (w *wizard) stepGemBridge() error {
	if w.skipChannels {
		return nil
	}
	w.println(w.t.stepGemBridge)
	ok, err := w.yesNo(w.t.gemQ, false)
	if err != nil {
		return err
	}
	if !ok {
		// No GemBridge, no more questions: Chase is complete local.
		w.set("CHASE_SHARED_DIR", "", false)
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
	// The cerebro folder is created by itself; never ask a desktop
	// user for paths. Memory + ledger just work.
	cerebro := envfile.DefaultCerebro()
	if err := envfile.EnsureCerebro(cerebro); err != nil {
		return err
	}
	w.set("CHASE_CEREBRO", cerebro, false)
	w.set("CHASE_LEDGER", "", false)
	w.println(fmt.Sprintf(w.t.stepPathsAuto, cerebro))
	return nil
}

func (w *wizard) testConnections() error {
	key, hasKey := "", false
	for _, preset := range model.ProviderPresets {
		if v, ok := w.values[preset.KeyEnv]; ok && v != "" {
			key, hasKey = v, true
			break
		}
	}
	if !hasKey {
		key, hasKey = w.values["CHASE_API_KEY"]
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
			return ErrAborted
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
// non-technical owner can fix in seconds. The classification lives
// in internal/onboarding (shared with every surface, and it never
// echoes the raw error, which may carry the credential itself);
// this wrapper only keeps the wizard's indented-arrow format.
func Diagnose(lang, what string, err error) string {
	if err == nil {
		err = fmt.Errorf("unknown")
	}
	return "   \u2192 " + onboarding.Diagnose(diagnoseLang(lang), onboarding.Area(what), err)
}
