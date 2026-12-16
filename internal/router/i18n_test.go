package router

import (
	"strings"
	"testing"
	"time"
)

// The language saved by chase setup (CHASE_LANG) drives the
// deterministic main messages; Spanish stays the default.
func TestConfiguredLanguageMainMessages(t *testing.T) {
	r := &Router{Now: func() time.Time { return time.Date(2026, 12, 15, 10, 30, 0, 0, time.UTC) }}

	t.Setenv("CHASE_LANG", "")
	if res := r.Route("hola"); !strings.Contains(res.Answer, "Soy Chase") {
		t.Fatalf("default Spanish greeting broken: %q", res.Answer)
	}
	if res := r.Route("hello"); !strings.Contains(res.Answer, "I'm Chase") {
		t.Fatalf("English detection broken: %q", res.Answer)
	}

	t.Setenv("CHASE_LANG", "ru")
	if res := r.Route("привет"); !strings.Contains(res.Answer, "Привет") || !res.Handled {
		t.Fatalf("Russian greeting: %+v", res)
	}
	if res := r.Route("/help"); !strings.Contains(res.Answer, "Я Chase") {
		t.Fatalf("Russian help: %q", res.Answer)
	}
	if res := r.Route("спасибо"); !strings.Contains(res.Answer, "Пожалуйста") {
		t.Fatalf("Russian thanks: %q", res.Answer)
	}
	if res := r.Route("hora"); !strings.Contains(res.Answer, "Сейчас 10:30") {
		t.Fatalf("Russian time: %q", res.Answer)
	}

	t.Setenv("CHASE_LANG", "km")
	if res := r.Route("សួស្តី"); !strings.Contains(res.Answer, "សួស្តី") {
		t.Fatalf("Khmer greeting: %q", res.Answer)
	}
	t.Setenv("CHASE_LANG", "uk")
	if res := r.Route("/help"); !strings.Contains(res.Answer, "Я Chase") {
		t.Fatalf("Ukrainian help: %q", res.Answer)
	}
	// Every supported non-es/en language has all main messages.
	for _, code := range []string{"pt", "fr", "de", "it", "nl", "ru", "zh", "ja", "km", "ko", "hi", "ar", "vi", "th", "id", "tr", "pl", "uk"} {
		for _, key := range []string{"greeting", "help", "thanks", "bye", "unknown", "empty", "time", "date", "budget", "memoryNone", "memoryHead"} {
			if s, ok := mainText(code, key); !ok || strings.TrimSpace(s) == "" {
				t.Errorf("mainText(%s,%s) missing", code, key)
			}
		}
	}
}
