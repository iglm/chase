package lang

import "testing"

func TestSupportedCoversRequestedLanguages(t *testing.T) {
	for _, want := range []string{"es", "en", "pt", "fr", "de", "it", "nl", "ru", "zh", "ja", "km", "ko", "hi", "ar", "vi", "th", "id", "tr", "pl", "uk"} {
		if !IsSupported(want) {
			t.Errorf("language %s not supported", want)
		}
	}
	if len(Supported) != 20 || Supported[0].Code != "es" {
		t.Fatalf("selector order/default broken: %d languages, first %s", len(Supported), Supported[0].Code)
	}
}

func TestNormalizeAndFromEnv(t *testing.T) {
	for in, want := range map[string]string{
		"es": "es", "EN": "en", "pt-BR": "pt", "ruso": "ru", "中文": "zh",
		"camboyano": "km", "jemer": "km", "japonés": "ja", "vietnamita": "vi",
		"tailandés": "th", "indonesio": "id", "turco": "tr", "polaco": "pl",
		"ucraniano": "uk", "sw": "sw", "": "", "123": "", "not a language!": "",
	} {
		if got := Normalize(in); got != want {
			t.Errorf("Normalize(%q) = %q, want %q", in, got, want)
		}
	}
	t.Setenv("CHASE_LANG", "")
	if got := FromEnv(); got != "es" {
		t.Errorf("unset CHASE_LANG = %q, want es default", got)
	}
	t.Setenv("CHASE_LANG", "km")
	if got := FromEnv(); got != "km" {
		t.Errorf("CHASE_LANG=km = %q", got)
	}
	if SystemInstruction("es") != "" || SystemInstruction("") != "" {
		t.Error("Spanish default must not change the system prompt")
	}
	if SystemInstruction("ru") == "" {
		t.Error("Russian must produce a system instruction")
	}
}
