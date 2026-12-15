package voice

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"unicode/utf8"
)

// A whitespace-only key is a paste accident, not a configuration:
// it must degrade to ErrNotConfigured with zero network calls.
func TestWhitespaceKeyIsNotConfigured(t *testing.T) {
	c := &Client{Config: Config{BaseURL: "https://ejemplo.invalid/v1", Model: "m", APIKey: "   "}}
	if c.Config.Configured() {
		t.Fatal("clave de espacios contó como configurada")
	}
	if _, err := c.Transcribe(context.Background(), okNote()); !errors.Is(err, ErrNotConfigured) {
		t.Fatalf("transcribir sin clave real: %v", err)
	}
}

// Keys/models pasted with surrounding spaces still work: they are
// trimmed before reaching the wire, never sent padded.
func TestPaddedKeyAndModelAreTrimmed(t *testing.T) {
	var gotAuth, gotModel string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotAuth = r.Header.Get("Authorization")
		_ = r.ParseMultipartForm(1 << 20)
		gotModel = r.FormValue("model")
		fmt.Fprint(w, `{"text":"hola"}`)
	}))
	defer srv.Close()
	c := &Client{Config: Config{BaseURL: " " + srv.URL + "/v1/ ", Model: " whisper-1 ", APIKey: " clave "}}
	if _, err := c.Transcribe(context.Background(), okNote()); err != nil {
		t.Fatalf("transcribir: %v", err)
	}
	if gotAuth != "Bearer clave" || gotModel != "whisper-1" {
		t.Fatalf("auth/modelo con espacios: %q %q", gotAuth, gotModel)
	}
}

func TestSafeContentType(t *testing.T) {
	for in, want := range map[string]string{
		"audio/ogg":                  "audio/ogg",
		"audio/ogg; codecs=opus":     "audio/ogg; codecs=opus",
		" audio/mpeg ":               "audio/mpeg",
		"":                           "application/octet-stream",
		"no-es-un-tipo":              "application/octet-stream",
		"audio/ogg\r\nX-Injected: 1": "application/octet-stream",
		"audio / ogg":                "application/octet-stream",
		"https://ejemplo.invalid/x":  "application/octet-stream",
		"audio/ogg/extra":            "application/octet-stream",
	} {
		if got := safeContentType(in); got != want {
			t.Errorf("safeContentType(%q) = %q, want %q", in, got, want)
		}
	}
}

// The echo is capped by runes (never splitting a character) and
// declares the cut; a normal transcript is echoed whole.
func TestEchoCap(t *testing.T) {
	long := strings.Repeat("á", MaxEchoRunes+50)
	got := Echo(long)
	if !strings.HasSuffix(got, "…") || !utf8.ValidString(got) {
		t.Fatalf("eco largo sin corte declarado o inválido: %q…", got[:40])
	}
	if n := len([]rune(strings.TrimPrefix(got, "Entendí: "))); n != MaxEchoRunes+1 {
		t.Fatalf("eco = %d runas, want %d", n, MaxEchoRunes+1)
	}
	if got := Echo("¿qué hora es?"); got != "Entendí: ¿qué hora es?" {
		t.Fatalf("eco normal: %q", got)
	}
}
