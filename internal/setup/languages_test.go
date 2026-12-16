package setup

import (
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"testing"

	"github.com/iglm/chase/internal/model"
)

// Every translated wizard must fill every text field, with the same
// format placeholders as English, so no language drops the user
// into a blank prompt or a broken Sprintf.
func TestSetupLanguagesComplete(t *testing.T) {
	enV := reflect.ValueOf(en)
	for _, l := range setupLanguages {
		v := reflect.ValueOf(textsFor(l.Code))
		typ := v.Type()
		for i := 0; i < v.NumField(); i++ {
			got := v.Field(i).String()
			if strings.TrimSpace(got) == "" {
				t.Errorf("%s: field %s is empty", l.Code, typ.Field(i).Name)
			}
			for _, ph := range []string{"%s", "%v", "%d"} {
				if strings.Count(got, ph) != strings.Count(enV.Field(i).String(), ph) {
					t.Errorf("%s: field %s placeholder %s count differs from en", l.Code, typ.Field(i).Name, ph)
				}
			}
		}
	}
	if len(setupLanguages) < 20 {
		t.Fatalf("want at least 20 setup languages, got %d", len(setupLanguages))
	}
	for _, want := range []string{"es", "en", "pt", "fr", "de", "it", "nl", "ru", "zh", "ja", "km", "ko", "hi", "ar", "vi", "th", "id", "tr", "pl", "uk"} {
		found := false
		for _, l := range setupLanguages {
			found = found || l.Code == want
		}
		if !found {
			t.Errorf("language %s missing from menu", want)
		}
	}
}

func TestNormalizeSetupLang(t *testing.T) {
	for in, want := range map[string]string{
		"es": "es", "EN": "en", "pt-BR": "pt", "ruso": "ru", "中文": "zh",
		"camboyano": "km", "khmer": "km", "japonés": "ja", "sw": "sw",
		"vietnamita": "vi", "tailandés": "th", "indonesio": "id",
		"turco": "tr", "polaco": "pl", "ucraniano": "uk", "jemer": "km",
		"": "", "123": "", "not a language!": "",
	} {
		if got := normalizeSetupLang(in); got != want {
			t.Errorf("normalizeSetupLang(%q) = %q, want %q", in, got, want)
		}
	}
}

// runNoModelWizard drives the wizard with no API and no channels:
// language answer(s), no-model, three "no" steps, write confirm.
func runNoModelWizard(t *testing.T, langLines []string, cfg Config) (Result, string, string) {
	t.Helper()
	dir := t.TempDir()
	cfg.OutPath = filepath.Join(dir, "chase.env")
	none := strconv.Itoa(len(model.ProviderPresets) + 1)
	lines := append(append([]string{}, langLines...), none, "", "", "", "")
	res, out, err := runWizard(t, strings.Join(lines, "\n")+"\n", cfg)
	if err != nil {
		t.Fatalf("wizard: %v\noutput:\n%s", err, out)
	}
	data, err := os.ReadFile(cfg.OutPath)
	if err != nil {
		t.Fatal(err)
	}
	return res, out, string(data)
}

func TestWizardLanguageMenuKhmer(t *testing.T) {
	// 11 = ខ្មែរ in the menu.
	res, out, env := runNoModelWizard(t, []string{"11"}, Config{})
	if res.Lang != "km" {
		t.Fatalf("lang = %q, want km\n%s", res.Lang, out)
	}
	if !strings.Contains(env, "CHASE_LANG='km'") {
		t.Fatalf("CHASE_LANG not saved:\n%s", env)
	}
	if !strings.Contains(out, "ខ្មែរ") || !strings.Contains(out, "ជំហាន") {
		t.Fatalf("Khmer wizard text missing:\n%s", out)
	}
}

func TestWizardLanguageTypedAndOther(t *testing.T) {
	res, _, env := runNoModelWizard(t, []string{"ruso"}, Config{})
	if res.Lang != "ru" || !strings.Contains(env, "CHASE_LANG='ru'") {
		t.Fatalf("typed ruso: lang=%q env:\n%s", res.Lang, env)
	}
	other := fmt.Sprint(len(setupLanguages) + 1)
	res, _, env = runNoModelWizard(t, []string{other, "sw"}, Config{})
	if res.Lang != "sw" || !strings.Contains(env, "CHASE_LANG='sw'") {
		t.Fatalf("other ISO code: lang=%q env:\n%s", res.Lang, env)
	}
	res, _, _ = runNoModelWizard(t, nil, Config{Lang: "pt-BR"})
	if res.Lang != "pt" {
		t.Fatalf("preset pt-BR: lang=%q", res.Lang)
	}
}

func TestWizardLanguageMenuUkrainianAndTypedVietnamese(t *testing.T) {
	// 20 = Українська in the menu.
	res, out, env := runNoModelWizard(t, []string{"20"}, Config{})
	if res.Lang != "uk" || !strings.Contains(env, "CHASE_LANG='uk'") {
		t.Fatalf("menu uk: lang=%q env:\n%s", res.Lang, env)
	}
	if !strings.Contains(out, "Українська") || !strings.Contains(out, "Крок 1") {
		t.Fatalf("Ukrainian wizard text missing:\n%s", out)
	}
	res, _, env = runNoModelWizard(t, []string{"vietnamita"}, Config{})
	if res.Lang != "vi" || !strings.Contains(env, "CHASE_LANG='vi'") {
		t.Fatalf("typed vietnamita: lang=%q env:\n%s", res.Lang, env)
	}
	// Untranslated ISO code: saved, wizard in English, declared.
	res, out, env = runNoModelWizard(t, []string{"sw"}, Config{})
	if res.Lang != "sw" || !strings.Contains(env, "CHASE_LANG='sw'") ||
		!strings.Contains(out, "continues in English") {
		t.Fatalf("declared fallback: lang=%q out:\n%s", res.Lang, out)
	}
	// Enter keeps Spanish by default.
	res, _, env = runNoModelWizard(t, []string{""}, Config{})
	if res.Lang != "es" || !strings.Contains(env, "CHASE_LANG='es'") {
		t.Fatalf("default es: lang=%q env:\n%s", res.Lang, env)
	}
}
