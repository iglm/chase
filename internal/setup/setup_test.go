package setup

import (
	"bufio"
	"bytes"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/iglm/chase/internal/model"
)

const (
	fakeKey   = "sk-test-SECRETKEY-1234567890"
	fakeToken = "123456789:AAEtestSECRETtoken_1234567890ab"
)

func runWizard(t *testing.T, input string, cfg Config) (Result, string, error) {
	t.Helper()
	var out bytes.Buffer
	cfg.In = strings.NewReader(input)
	cfg.Out = &out
	if cfg.TestAPI == nil {
		cfg.TestAPI = func(base, key string) error {
			if key != fakeKey {
				return fmt.Errorf("unexpected key")
			}
			return nil
		}
	}
	if cfg.Catalog == nil {
		// Fake public catalog with listed prices: tests never
		// touch the network, and the selector must show prices.
		cfg.Catalog = func(base string) ([]model.ModelInfo, error) {
			return []model.ModelInfo{
				{ID: "deepseek/deepseek-v4.1-flash", PromptUSD: 0.14, OutputUSD: 0.28, HasPricing: true},
				{ID: "anthropic/claude-sonnet-5.5", PromptUSD: 3, OutputUSD: 15, HasPricing: true},
			}, nil
		}
	}
	if cfg.TestTelegram == nil {
		cfg.TestTelegram = func(token string) (string, error) {
			if token != fakeToken {
				return "", fmt.Errorf("unexpected token")
			}
			return "chase_test_bot", nil
		}
	}
	res, err := Run(cfg)
	return res, out.String(), err
}

func TestWizardSpanishFullFlow(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "sub", "chase.env")
	// Lang ES, API OpenRouter defaults, key, Telegram yes, token, owner,
	// no extra IDs, GemBridge yes, paths,
	// test yes, write yes.
	input := strings.Join([]string{
		"1", // idioma
		"",  // proveedor OpenRouter recomendado (Enter)
		"",  // modelo diario OpenRouter: automático
		"",  // modelo fuerte: omitir
		fakeKey,
		"",  // Google API respaldo: no
		"",  // modelos auxiliares: aceptar
		"s", // telegram
		fakeToken,
		"810796748", // dueño
		"",          // IDs extra
		"s",         // gembridge
		"https://gembridge.example.com/mcp",
		"gem-secret",
		"",                                // tools
		"/srv/gembridge-fork-ws/encargos", // carpeta compartida
		"s",                               // probar
		"s",                               // escribir
		"",
	}, "\n")
	res, out, err := runWizard(t, input, Config{OutPath: path})
	if err != nil {
		t.Fatalf("wizard: %v\noutput:\n%s", err, out)
	}
	if res.Lang != "es" || res.Path != path {
		t.Fatalf("result: %+v", res)
	}
	for _, secret := range []string{fakeKey, fakeToken, "gem-secret"} {
		if strings.Contains(out, secret) {
			t.Fatalf("secret leaked into wizard output")
		}
	}
	if !strings.Contains(out, "@chase_test_bot") {
		t.Fatalf("telegram test result missing:\n%s", out)
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0o600 {
		t.Fatalf("env perms = %o, want 600", info.Mode().Perm())
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	env := string(data)
	for _, want := range []string{
		"OPENROUTER_API_KEY='" + fakeKey + "'",
		"CHASE_API_BASE='https://openrouter.ai/api/v1'",
		"CHASE_MODEL_CHEAP='openrouter/auto'",
		"CHASE_TELEGRAM_BOT_TOKEN='" + fakeToken + "'",
		"CHASE_TELEGRAM_OWNER_IDS='810796748'",
		"CHASE_GEMBRIDGE_URL='https://gembridge.example.com/mcp'",
		"CHASE_SHARED_DIR='/srv/gembridge-fork-ws/encargos'",
		"CHASE_CEREBRO=",
	} {
		if !strings.Contains(env, want) {
			t.Fatalf("env missing %q:\n%s", want, env)
		}
	}
}

func TestWizardEnglishMinimal(t *testing.T) {
	path := filepath.Join(t.TempDir(), "chase.env")
	// English, no model, no Telegram, no GemBridge,
	// default paths, write yes. No test step (nothing to test).
	input := "2\n6\nn\nn\ns\n"
	res, out, err := runWizard(t, input, Config{OutPath: path})
	if err != nil {
		t.Fatalf("wizard: %v\n%s", err, out)
	}
	if res.Lang != "en" {
		t.Fatalf("lang = %s", res.Lang)
	}
	data, _ := os.ReadFile(path)
	if strings.Contains(string(data), "API_KEY") {
		t.Fatalf("no-model mode must not write a key:\n%s", data)
	}
	if !strings.Contains(out, "Next steps") {
		t.Fatalf("english next steps missing:\n%s", out)
	}
}

func TestWizardRetriesInvalidAndRefusesOverwrite(t *testing.T) {
	path := filepath.Join(t.TempDir(), "chase.env")
	if err := os.WriteFile(path, []byte("OLD=1\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	// Lang preset ES; refuse reconfigure.
	_, out, err := runWizard(t, "n\n", Config{OutPath: path, Lang: "es"})
	if err == nil {
		t.Fatalf("expected abort, output:\n%s", out)
	}
	data, _ := os.ReadFile(path)
	if string(data) != "OLD=1\n" {
		t.Fatalf("existing file modified on abort: %s", data)
	}

	// Invalid choices/URLs/IDs retry, then succeed; backup is kept.
	input := strings.Join([]string{
		"s",                          // reconfigurar
		"99",                         // proveedor inválido
		"4",                          // Custom
		"http://evil.example.com/v1", // URL inválida (http no local)
		"https://api.example.com/v1",
		"modelo-barato",
		"", // fuerte
		fakeKey,
		"",            // Google API respaldo: no
		"",            // auxiliares: aceptar
		"s",           // telegram
		"no-es-token", // token inválido
		fakeToken,
		"abc",       // dueño inválido
		"810796748", // dueño
		"",          // IDs extra
		"n",         // gembridge
		"n",         // no probar
		"s",         // escribir
		"",
	}, "\n")
	now := time.Date(2026, 12, 15, 1, 55, 0, 0, time.UTC)
	_, out, err = runWizard(t, input, Config{
		OutPath: path, Lang: "es",
		Now: func() time.Time { return now },
	})
	if err != nil {
		t.Fatalf("wizard: %v\n%s", err, out)
	}
	backup := path + ".bak-20261215015500"
	bdata, err := os.ReadFile(backup)
	if err != nil || string(bdata) != "OLD=1\n" {
		t.Fatalf("backup = %q, err %v", bdata, err)
	}
	if info, _ := os.Stat(backup); info.Mode().Perm() != 0o600 {
		t.Fatalf("backup perms = %o", info.Mode().Perm())
	}
}

func TestWizardSecretReaderIsUsed(t *testing.T) {
	path := filepath.Join(t.TempDir(), "chase.env")
	secrets := []string{fakeKey}
	asked := 0
	cfg := Config{
		OutPath: path, Lang: "en",
		ReadSecret: func(r *bufio.Reader, prompt string) (string, error) {
			s := secrets[asked]
			asked++
			return s, nil
		},
	}
	// API OpenRouter defaults (key via secret reader), no channels,
	// default paths, skip test, write.
	input := "\n\n\n\nn\nn\nn\nn\ns\n"
	_, out, err := runWizard(t, input, cfg)
	if err != nil {
		t.Fatalf("wizard: %v\n%s", err, out)
	}
	if asked != 1 {
		t.Fatalf("secret reader asked %d times, want 1", asked)
	}
	if strings.Contains(out, fakeKey) {
		t.Fatal("secret leaked into output")
	}
}

func TestValidators(t *testing.T) {
	if !validURL("https://openrouter.ai/api/v1") || !validURL("http://127.0.0.1:8080") {
		t.Fatal("valid URLs rejected")
	}
	if validURL("http://example.com") || validURL("ftp://x") || validURL("not a url") {
		t.Fatal("invalid URLs accepted")
	}
	if !telegramTokenRe.MatchString(fakeToken) || telegramTokenRe.MatchString("abc") {
		t.Fatal("telegram token regex wrong")
	}
	if !validIDs("1, 2,3") || validIDs("1,x") {
		t.Fatal("ID validation wrong")
	}
	if !validPhones("+573001234567, 573009876543") || validPhones("abc") {
		t.Fatal("phone validation wrong")
	}
	if got := shellQuote("a'b"); got != `'a'\''b'` {
		t.Fatalf("shellQuote = %s", got)
	}
}

func TestWizardGoogleFallbackKeepsOpenRouterPreset(t *testing.T) {
	path := filepath.Join(t.TempDir(), "chase.env")
	input := strings.Join([]string{"", "", "", fakeKey, "s", "clave-google", "", "", "n", "n", "n", "s", ""}, "\n")
	_, out, err := runWizard(t, input, Config{OutPath: path, Lang: "es"})
	if err != nil {
		t.Fatalf("wizard: %v\n%s", err, out)
	}
	data, _ := os.ReadFile(path)
	for _, want := range []string{"OPENROUTER_API_KEY=", "CHASE_API_BASE='https://openrouter.ai/api/v1'", "GEMINI_API_KEY=", "CHASE_GEMINI_MODEL='gemini-3.1-flash-lite'"} {
		if !strings.Contains(string(data), want) {
			t.Fatalf("missing %s:\n%s", want, data)
		}
	}
	if strings.Contains(out, "clave-google") {
		t.Fatal("google key leaked")
	}
}

func TestWizardOpenRouterDropdown(t *testing.T) {
	path := filepath.Join(t.TempDir(), "chase.env")
	// Provider 1 = OpenRouter recommended, ready-made: model selector first
	// (Enter = auto daily, Enter = skip strong), then only the key,
	// no Google fallback, no channels, default paths, test, write.
	input := strings.Join([]string{"1", "", "", fakeKey, "n", "", "n", "n", "s", "s", ""}, "\n")
	_, out, err := runWizard(t, input, Config{OutPath: path, Lang: "es"})
	if err != nil {
		t.Fatalf("wizard: %v\n%s", err, out)
	}
	data, _ := os.ReadFile(path)
	for _, want := range []string{"CHASE_PROVIDER='openrouter'", "OPENROUTER_API_KEY=", "CHASE_API_BASE='https://openrouter.ai/api/v1'", "CHASE_MODEL_CHEAP='openrouter/auto'"} {
		if !strings.Contains(string(data), want) {
			t.Fatalf("missing %s:\n%s", want, data)
		}
	}
	if strings.Contains(out, fakeKey) {
		t.Fatal("openrouter key leaked")
	}
	for _, want := range []string{"OpenRouter", "MODELO LOCAL RECOMENDADO POR CHASE", "7API", "Custom", "Ver todos los proveedores", "Modelo diario de OpenRouter", "deepseek/deepseek-v4.1-flash", "Modelo fuerte de OpenRouter",
		"★ recomendado por Chase", "US$0.14 entrada / US$0.28 salida por 1M tokens (precio OpenRouter hoy)",
		"US$3 entrada / US$15 salida por 1M tokens (precio OpenRouter hoy)", "precio variable"} {
		if !strings.Contains(out, want) {
			t.Fatalf("dropdown missing %s", want)
		}
	}
}

func TestWizardOpenRouterModelSelector(t *testing.T) {
	path := filepath.Join(t.TempDir(), "chase.env")
	// Daily = option 2 (DeepSeek flash), strong = option 3 (Sonnet).
	input := strings.Join([]string{"1", "2", "3", fakeKey, "n", "", "n", "n", "n", "s", ""}, "\n")
	_, out, err := runWizard(t, input, Config{OutPath: path, Lang: "es"})
	if err != nil {
		t.Fatalf("wizard: %v\n%s", err, out)
	}
	data, _ := os.ReadFile(path)
	for _, want := range []string{"CHASE_MODEL_CHEAP='deepseek/deepseek-v4.1-flash'", "CHASE_MODEL_STRONG='anthropic/claude-sonnet-5.5'"} {
		if !strings.Contains(string(data), want) {
			t.Fatalf("missing %s:\n%s", want, data)
		}
	}
}

func TestWizardOpenRouterCustomModel(t *testing.T) {
	path := filepath.Join(t.TempDir(), "chase.env")
	// Daily = last option (6) custom ID, strong = skip.
	input := strings.Join([]string{"1", "6", "qwen/qwen3-coder", "", fakeKey, "n", "", "n", "n", "n", "s", ""}, "\n")
	_, out, err := runWizard(t, input, Config{OutPath: path, Lang: "es"})
	if err != nil {
		t.Fatalf("wizard: %v\n%s", err, out)
	}
	data, _ := os.ReadFile(path)
	if !strings.Contains(string(data), "CHASE_MODEL_CHEAP='qwen/qwen3-coder'") {
		t.Fatalf("custom model not saved:\n%s", data)
	}
	if strings.Contains(string(data), "CHASE_MODEL_STRONG") {
		t.Fatalf("strong must be skipped:\n%s", data)
	}
}

func TestWizardLocalOllamaAsksLoadedModelNoKey(t *testing.T) {
	path := filepath.Join(t.TempDir(), "chase.env")
	// Ollama se escoge por nombre en el selector corto; local
	// setup asks the exact downloaded model, key stays optional.
	input := "ollama\nllama3.2\n\n\nn\nn\nn\ns\n"
	_, out, err := runWizard(t, input, Config{OutPath: path, Lang: "es"})
	if err != nil {
		t.Fatalf("wizard: %v\n%s", err, out)
	}
	data, _ := os.ReadFile(path)
	for _, want := range []string{"CHASE_PROVIDER='ollama'", "CHASE_API_BASE='http://127.0.0.1:11434/v1'", "CHASE_MODEL_CHEAP='llama3.2'"} {
		if !strings.Contains(string(data), want) {
			t.Fatalf("env missing %q:\n%s", want, data)
		}
	}
}

func TestWizardOpenRouterAuxiliaryPack(t *testing.T) {
	path := filepath.Join(t.TempDir(), "chase.env")
	cfg := Config{OutPath: path, Lang: "es", Catalog: func(base string) ([]model.ModelInfo, error) {
		return []model.ModelInfo{
			{ID: "deepseek/deepseek-v4.1-flash", PromptUSD: 0.05, OutputUSD: 0.48, HasPricing: true, InputModalities: []string{"text", "image"}, OutputModalities: []string{"text"}},
			{ID: "liquid/d1.3", PromptUSD: 0.02, OutputUSD: 0, HasPricing: true, InputModalities: []string{"text", "image"}, OutputModalities: []string{"decisions"}},
			{ID: "intfloat/multilingual-e5-large", PromptUSD: 0.01, OutputUSD: 0, HasPricing: true, OutputModalities: []string{"embeddings"}},
			{ID: "cohere/rerank-5-fast", PromptUSD: 0.02, OutputUSD: 0, HasPricing: true, OutputModalities: []string{"rerank"}},
			{ID: "openai/whisper-large-v3-turbo", PromptUSD: 3.33, OutputUSD: 0, HasPricing: true, OutputModalities: []string{"transcription"}},
		}, nil
	}}
	// Provider, daily, strong skip, accept aux pack (Enter),
	// key, no Google fallback, no channels, no test, write.
	input := strings.Join([]string{"1", "", "", "", fakeKey, "n", "n", "n", "n", "s", ""}, "\n")
	_, out, err := runWizard(t, input, cfg)
	if err != nil {
		t.Fatalf("wizard: %v\n%s", err, out)
	}
	data, _ := os.ReadFile(path)
	for _, want := range []string{
		"CHASE_MODEL_DECISION='liquid/d1.3'",
		"CHASE_MODEL_EMBEDDINGS='intfloat/multilingual-e5-large'",
		"CHASE_MODEL_RERANK='cohere/rerank-5-fast'",
		"CHASE_MODEL_TRANSCRIPTION='openai/whisper-large-v3-turbo'",
	} {
		if !strings.Contains(string(data), want) {
			t.Fatalf("aux pack missing %s:\n%s", want, data)
		}
	}
	if !strings.Contains(out, "paquete auxiliar") {
		t.Fatalf("aux pack suggestion missing:\n%s", out)
	}
}

// Paso 1, opción 2 (Lucas 2026-12-18): MODELO LOCAL RECOMENDADO
// POR CHASE must be visible in the menu and, when chosen, leave
// the local model plus the local auxiliary pack configured.
func TestWizardLocalRecommendedOption(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "chase.env")
	input := "1\n2\n\n\n\n\ns\n"
	_, out, err := runWizard(t, input, Config{
		OutPath: path,
		LocalInstall: func(out io.Writer, lang string) (LocalChoice, error) {
			return LocalChoice{ModelID: "qwen2.5-1.5b-instruct", ModelPath: "/tmp/modelos/qwen.gguf", RAMGB: 8}, nil
		},
	})
	if err != nil {
		t.Fatalf("wizard: %v\noutput:\n%s", err, out)
	}
	for _, want := range []string{"MODELO LOCAL RECOMENDADO POR CHASE", "7API", "auxiliares locales"} {
		if !strings.Contains(out, want) {
			t.Fatalf("menu/output missing %q:\n%s", want, out)
		}
	}
	data, _ := os.ReadFile(path)
	env := string(data)
	for _, want := range []string{
		"CHASE_PROVIDER='llamacpp'",
		"CHASE_MODEL_CHEAP='qwen2.5-1.5b-instruct'",
		"CHASE_LOCAL_MODEL_FILE='/tmp/modelos/qwen.gguf'",
		"CHASE_MODEL_TEXT='qwen2.5-1.5b-instruct'",
		"CHASE_MODEL_DECISION='qwen2.5-1.5b-instruct'",
		"CHASE_MODEL_EMBEDDINGS='qwen2.5-1.5b-instruct'",
	} {
		if !strings.Contains(env, want) {
			t.Fatalf("env missing %q:\n%s", want, env)
		}
	}
}

// Paso 1, opción 3 (Lucas 2026-12-18): 7API preconfigured, the
// person only pastes the key; the URL is already set.
func TestWizardSevenAPIPreconfiguredOption(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "chase.env")
	input := "1\n3\n" + fakeKey + "\n\n\n\n\n\ns\ns\n"
	_, out, err := runWizard(t, input, Config{OutPath: path})
	if err != nil {
		t.Fatalf("wizard: %v\noutput:\n%s", err, out)
	}
	if !strings.Contains(out, "3) 7API") {
		t.Fatalf("7API must be menu option 3:\n%s", out)
	}
	data, _ := os.ReadFile(path)
	env := string(data)
	for _, want := range []string{
		"CHASE_PROVIDER='7api'",
		"CHASE_API_BASE='https://7api.st/v1'",
		"SEVENAPI_API_KEY='" + fakeKey + "'",
	} {
		if !strings.Contains(env, want) {
			t.Fatalf("env missing %q:\n%s", want, env)
		}
	}
	if strings.Contains(out, fakeKey) {
		t.Fatal("key leaked into wizard output")
	}
}

// Auditoría de intuición (Lucas 2026-12-18): cancelar no se
// imprime dos veces, Gemini deja escoger modelo de verdad,
// «saltar» evita los tres canales y el resumen es en palabras
// sencillas, sin variables de entorno ni jerga de permisos.
func TestWizardAuditIntuitiveFlow(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "chase.env")
	if err := os.WriteFile(path, []byte("OLD=1\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	_, out, err := runWizard(t, "1\nn\n", Config{OutPath: path})
	if err != ErrAborted {
		t.Fatalf("abort err = %v, want ErrAborted\n%s", err, out)
	}
	if strings.Count(out, "Instalación cancelada") != 1 {
		t.Fatalf("cancellation must print once:\n%s", out)
	}
	path2 := filepath.Join(dir, "chase2.env")
	input := "1\ngoogle\n2\n" + fakeKey + "\n\nsaltar\ns\ns\n"
	_, out, err = runWizard(t, input, Config{OutPath: path2})
	if err != nil {
		t.Fatalf("wizard: %v\n%s", err, out)
	}
	data, _ := os.ReadFile(path2)
	if !strings.Contains(string(data), "CHASE_GEMINI_MODEL='gemini-2.5-flash'") {
		t.Fatalf("gemini model choice not saved:\n%s", data)
	}
	for _, want := range []string{"Resumen en palabras sencillas", "Canales: ninguno", "Memoria de Chase:"} {
		if !strings.Contains(out, want) {
			t.Fatalf("plain summary missing %q:\n%s", want, out)
		}
	}
	for _, banned := range []string{"CHASE_PROVIDER=", "permisos 600", "examples/cerebro"} {
		if strings.Contains(out, banned) {
			t.Fatalf("summary/screen must not show %q:\n%s", banned, out)
		}
	}
}

func TestWizardAuxiliariesOfferedOnSevenAPIAndChannelHidden(t *testing.T) {
	path := filepath.Join(t.TempDir(), "chase.env")
	input := "1\n3\n" + fakeKey + "\n\n\n\n\n\ns\ns\n"
	_, out, err := runWizard(t, input, Config{OutPath: path})
	if err != nil {
		t.Fatalf("wizard: %v\n%s", err, out)
	}
	if strings.Contains(out, "WhatsApp") {
		t.Fatalf("WhatsApp must not be shown or offered until ready:\n%s", out)
	}
	if !strings.Contains(out, "Modelos auxiliares") || !strings.Contains(out, "Modelos auxiliares: configurados") {
		t.Fatalf("auxiliary step missing:\n%s", out)
	}
	data, _ := os.ReadFile(path)
	for _, want := range []string{"CHASE_MODEL_TEXT=", "CHASE_MODEL_DECISION="} {
		if !strings.Contains(string(data), want) {
			t.Fatalf("aux env missing %s:\n%s", want, data)
		}
	}
}

func TestWizardLocalAuxiliariesOfferedBeforeDownload(t *testing.T) {
	path := filepath.Join(t.TempDir(), "chase.env")
	_, out, err := runWizard(t, "1\n2\n\n", Config{
		OutPath: path,
		LocalInstall: func(out io.Writer, lang string) (LocalChoice, error) {
			return LocalChoice{}, fmt.Errorf("descarga falló")
		},
	})
	if err == nil {
		t.Fatalf("expected install error, output:\n%s", out)
	}
	if !strings.Contains(out, "Modelos auxiliares locales") || !strings.Contains(out, "Memoria por significado") {
		t.Fatalf("auxiliaries must be offered before download:\n%s", out)
	}
}
