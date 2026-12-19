package voice

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func okNote() Note {
	return Note{
		Audio:            []byte("fake-opus-bytes"),
		Filename:         "voice.ogg",
		ContentType:      "audio/ogg",
		DeclaredDuration: 12 * time.Second,
	}
}

func TestValidateLimits(t *testing.T) {
	if err := Validate(okNote()); err != nil {
		t.Fatalf("nota válida rechazada: %v", err)
	}
	if err := Validate(Note{}); !errors.Is(err, ErrEmpty) {
		t.Fatalf("vacía: %v", err)
	}
	big := okNote()
	big.Audio = make([]byte, MaxBytes+1)
	if err := Validate(big); !errors.Is(err, ErrTooLarge) {
		t.Fatalf("pesada: %v", err)
	}
	long := okNote()
	long.DeclaredDuration = MaxDuration + time.Second
	if err := Validate(long); !errors.Is(err, ErrTooLong) {
		t.Fatalf("larga declarada: %v", err)
	}
	// Unknown duration: 10 MiB at the assumed 64 kbps estimates
	// ~22 minutes, so it must be rejected without a declared value.
	unknown := Note{Audio: make([]byte, 10<<20)}
	if err := Validate(unknown); !errors.Is(err, ErrTooLong) {
		t.Fatalf("larga estimada: %v", err)
	}
	// Same bytes with a known high bitrate estimate under the cap.
	known := Note{Audio: make([]byte, 10<<20), BitrateBps: 256_000}
	if err := Validate(known); err != nil {
		t.Fatalf("estimada con bitrate conocido rechazada: %v", err)
	}
	// Boundaries pass: exactly MaxBytes with exactly MaxDuration declared.
	edge := Note{Audio: make([]byte, MaxBytes), DeclaredDuration: MaxDuration}
	if err := Validate(edge); err != nil {
		t.Fatalf("borde exacto rechazado: %v", err)
	}
}

func TestEstimateDuration(t *testing.T) {
	if d := EstimateDuration(64_000/8*60, 64_000); d != time.Minute {
		t.Fatalf("1 minuto a 64kbps = %v", d)
	}
	if d := EstimateDuration(0, 0); d != 0 {
		t.Fatalf("cero bytes = %v", d)
	}
}

func TestReadLimited(t *testing.T) {
	b, err := ReadLimited(strings.NewReader("hola"))
	if err != nil || string(b) != "hola" {
		t.Fatalf("lectura corta: %q %v", b, err)
	}
	if _, err := ReadLimited(strings.NewReader("")); !errors.Is(err, ErrEmpty) {
		t.Fatalf("vacío: %v", err)
	}
	if _, err := ReadLimited(strings.NewReader(strings.Repeat("x", MaxBytes+1))); !errors.Is(err, ErrTooLarge) {
		t.Fatalf("excede: %v", err)
	}
}

// Validation must happen before any HTTP call: oversized, overlong
// and unconfigured notes cost zero network.
func TestTranscribeValidatesBeforeHTTP(t *testing.T) {
	var hits atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		fmt.Fprint(w, `{"text":"no debería llegar"}`)
	}))
	defer srv.Close()
	c := &Client{Config: Config{BaseURL: srv.URL + "/v1", Model: "whisper-1", APIKey: "k"}}

	big := okNote()
	big.Audio = make([]byte, MaxBytes+1)
	if _, err := c.Transcribe(context.Background(), big); !errors.Is(err, ErrTooLarge) {
		t.Fatalf("pesada: %v", err)
	}
	long := okNote()
	long.DeclaredDuration = MaxDuration + time.Minute
	if _, err := c.Transcribe(context.Background(), long); !errors.Is(err, ErrTooLong) {
		t.Fatalf("larga: %v", err)
	}
	if hits.Load() != 0 {
		t.Fatalf("el servidor recibió %d llamadas pese a la validación previa", hits.Load())
	}

	unconfigured := &Client{Config: Config{BaseURL: srv.URL, Model: "whisper-1"}}
	if _, err := unconfigured.Transcribe(context.Background(), okNote()); !errors.Is(err, ErrNotConfigured) {
		t.Fatalf("sin clave: %v", err)
	}
	if hits.Load() != 0 {
		t.Fatal("sin clave no debe haber llamada HTTP")
	}
}

func TestTranscribeMultipartContract(t *testing.T) {
	var gotPath, gotAuth, gotModel, gotLang, gotFormat, gotFile, gotName, gotCT string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath, gotAuth = r.URL.Path, r.Header.Get("Authorization")
		if err := r.ParseMultipartForm(1 << 20); err != nil {
			t.Errorf("multipart ilegible: %v", err)
		}
		gotModel = r.FormValue("model")
		gotLang = r.FormValue("language")
		gotFormat = r.FormValue("response_format")
		f, hdr, err := r.FormFile("file")
		if err != nil {
			t.Errorf("sin campo file: %v", err)
			return
		}
		defer f.Close()
		b, _ := io.ReadAll(f)
		gotFile, gotName, gotCT = string(b), hdr.Filename, hdr.Header.Get("Content-Type")
		fmt.Fprint(w, `{"text":"  hola, ¿qué hora es?  "}`)
	}))
	defer srv.Close()

	c := &Client{Config: Config{BaseURL: srv.URL + "/v1/", Model: "whisper-1", APIKey: "clave-prueba", Language: "es"}}
	text, err := c.Transcribe(context.Background(), okNote())
	if err != nil {
		t.Fatalf("transcribir: %v", err)
	}
	if text != "hola, ¿qué hora es?" {
		t.Fatalf("texto = %q", text)
	}
	if gotPath != "/v1/audio/transcriptions" {
		t.Fatalf("ruta = %q", gotPath)
	}
	if gotAuth != "Bearer clave-prueba" || gotModel != "whisper-1" || gotLang != "es" || gotFormat != "json" {
		t.Fatalf("auth/modelo/idioma/formato: %q %q %q %q", gotAuth, gotModel, gotLang, gotFormat)
	}
	if gotFile != "fake-opus-bytes" || gotName != "voice.ogg" || gotCT != "audio/ogg" {
		t.Fatalf("archivo: %q %q %q", gotFile, gotName, gotCT)
	}
}

// Errors must be plain language: no status code, no response body,
// no key, no URL — whatever the endpoint throws back.
func TestTranscribePlainErrors(t *testing.T) {
	cases := []struct {
		status int
		want   error
	}{
		{401, ErrUnauthorized},
		{403, ErrUnauthorized},
		{413, ErrTooLarge},
		{429, ErrRateLimited},
		{500, ErrUnavailable},
		{400, ErrRejected},
	}
	for _, tc := range cases {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(tc.status)
			fmt.Fprint(w, `{"error":"detalle interno secreto-xyz con traza"}`)
		}))
		c := &Client{Config: Config{BaseURL: srv.URL, Model: "m", APIKey: "clave-secreta-xyz"}}
		_, err := c.Transcribe(context.Background(), okNote())
		srv.Close()
		if !errors.Is(err, tc.want) {
			t.Fatalf("status %d: err = %v, want %v", tc.status, err, tc.want)
		}
		for _, leak := range []string{"secreto-xyz", "clave-secreta-xyz", fmt.Sprint(tc.status), "http", "{"} {
			if strings.Contains(err.Error(), leak) {
				t.Fatalf("status %d: el error filtra %q: %q", tc.status, leak, err.Error())
			}
		}
	}
}

type failingDoer struct{}

func (failingDoer) Do(*http.Request) (*http.Response, error) {
	return nil, errors.New("dial tcp 10.0.0.1:443: connection refused (detalle interno)")
}

func TestTranscribeNetworkErrorIsPlain(t *testing.T) {
	c := &Client{
		Config: Config{BaseURL: "https://ejemplo.invalid/v1", Model: "m", APIKey: "k"},
		HTTP:   failingDoer{},
	}
	_, err := c.Transcribe(context.Background(), okNote())
	if !errors.Is(err, ErrUnavailable) {
		t.Fatalf("red: %v", err)
	}
	if strings.Contains(err.Error(), "dial") || strings.Contains(err.Error(), "10.0.0.1") {
		t.Fatalf("el error filtra detalle de red: %q", err.Error())
	}
}

func TestTranscribeEmptyTranscript(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `{"text":"   "}`)
	}))
	defer srv.Close()
	c := &Client{Config: Config{BaseURL: srv.URL, Model: "m", APIKey: "k"}}
	if _, err := c.Transcribe(context.Background(), okNote()); !errors.Is(err, ErrUnintelligible) {
		t.Fatalf("transcripción vacía: %v", err)
	}
}

func TestFromEnvFallbacks(t *testing.T) {
	for _, k := range []string{"CHASE_STT_BASE", "CHASE_STT_MODEL", "CHASE_STT_KEY", "CHASE_STT_LANGUAGE", "CHASE_API_BASE", "SEVENAPI_API_KEY", "CHASE_API_KEY", "OPENROUTER_API_KEY", "CHASE_MODEL_TRANSCRIPTION_BASE", "CHASE_MODEL_TRANSCRIPTION_KEY", "CHASE_MODEL_TRANSCRIPTION"} {
		t.Setenv(k, "")
	}
	// Nothing set: OpenRouter suggested default, no key.
	cfg := FromEnv()
	if cfg.BaseURL != "https://openrouter.ai/api/v1" || cfg.Model != "whisper-1" || cfg.Language != "es" || cfg.Configured() {
		t.Fatalf("defaults: %v configured=%v", cfg, cfg.Configured())
	}
	// A legacy key alone keeps its legacy base silently.
	t.Setenv("SEVENAPI_API_KEY", "clave-legacy")
	if cfg = FromEnv(); cfg.APIKey != "clave-legacy" || cfg.BaseURL != "https://7api.st/v1" || !cfg.Configured() {
		t.Fatalf("fallback legacy: %v", cfg)
	}
	// An OpenRouter key alone uses OpenRouter, never the legacy base.
	t.Setenv("SEVENAPI_API_KEY", "")
	t.Setenv("OPENROUTER_API_KEY", "clave-openrouter")
	if cfg = FromEnv(); cfg.APIKey != "clave-openrouter" || cfg.BaseURL != "https://openrouter.ai/api/v1" {
		t.Fatalf("fallback OpenRouter: %v", cfg)
	}
	t.Setenv("OPENROUTER_API_KEY", "")
	// CHASE_API_KEY is the second fallback; STT-specific wins over both.
	t.Setenv("SEVENAPI_API_KEY", "")
	t.Setenv("CHASE_API_KEY", "clave-chase")
	if cfg = FromEnv(); cfg.APIKey != "clave-chase" {
		t.Fatalf("fallback CHASE_API_KEY: %v", cfg)
	}
	t.Setenv("CHASE_STT_KEY", "clave-stt")
	t.Setenv("CHASE_STT_BASE", "https://stt.example/v1/")
	t.Setenv("CHASE_STT_MODEL", "modelo-barato")
	t.Setenv("CHASE_API_BASE", "https://api.example/v1")
	if cfg = FromEnv(); cfg.APIKey != "clave-stt" || cfg.BaseURL != "https://stt.example/v1" || cfg.Model != "modelo-barato" {
		t.Fatalf("STT explícito: %v", cfg)
	}
	// Without CHASE_STT_BASE, the chat API base is reused.
	t.Setenv("CHASE_STT_BASE", "")
	if cfg = FromEnv(); cfg.BaseURL != "https://api.example/v1" {
		t.Fatalf("fallback base: %v", cfg)
	}
	// String() never leaks the key.
	if s := cfg.String(); strings.Contains(s, "clave-stt") {
		t.Fatalf("String filtra la clave: %q", s)
	}
}

func TestEcho(t *testing.T) {
	if got := Echo("  hola\n  mundo  "); got != "Entendí: hola mundo" {
		t.Fatalf("eco = %q", got)
	}
	if got := Echo("   "); !strings.HasPrefix(got, "Entendí:") {
		t.Fatalf("eco vacío = %q", got)
	}
}

// Process: echo always present; router-handled transcripts never
// need the model; unhandled ones come back for the model path.
func TestProcessRouterFirst(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `{"text":"¿qué hora es?"}`)
	}))
	defer srv.Close()
	c := &Client{Config: Config{BaseURL: srv.URL, Model: "m", APIKey: "k"}}

	out, err := c.Process(context.Background(), okNote(), func(s string) (string, bool) {
		if s == "¿qué hora es?" {
			return "Son las 3.", true
		}
		return "", false
	})
	if err != nil || !out.Handled || out.Answer != "Son las 3." || out.Echo != "Entendí: ¿qué hora es?" {
		t.Fatalf("router maneja: %+v err=%v", out, err)
	}

	out, err = c.Process(context.Background(), okNote(), nil)
	if err != nil || out.Handled || out.Transcript != "¿qué hora es?" || out.Echo == "" {
		t.Fatalf("sin router: %+v err=%v", out, err)
	}
}

func TestSafeFilename(t *testing.T) {
	if got := safeFilename("../../etc/passwd"); got != "passwd" {
		t.Fatalf("ruta: %q", got)
	}
	if got := safeFilename("a\"b\r\n.ogg"); strings.ContainsAny(got, "\"\r\n") {
		t.Fatalf("comillas/saltos: %q", got)
	}
	if got := safeFilename(""); got != "nota-de-voz.ogg" {
		t.Fatalf("vacío: %q", got)
	}
}

// Nota rechazada a la primera: reintento automático con nombre/tipo
// normalizados antes de devolver el trabajo al usuario (2026-12-19).
func TestTranscribeReintentaUnaVez(t *testing.T) {
	var hits atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if hits.Add(1) == 1 {
			w.WriteHeader(http.StatusBadRequest)
			fmt.Fprint(w, `{"error":"bad format"}`)
			return
		}
		fmt.Fprint(w, `{"text":"hola chase"}`)
	}))
	defer srv.Close()
	c := &Client{Config: Config{BaseURL: srv.URL + "/v1", Model: "whisper-1", APIKey: "k"}}
	text, err := c.Transcribe(context.Background(), okNote())
	if err != nil || text != "hola chase" || hits.Load() != 2 {
		t.Fatalf("reintento: text=%q err=%v hits=%d", text, err, hits.Load())
	}
}
