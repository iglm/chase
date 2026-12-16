package agent

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/iglm/chase/internal/model"
)

// OpenRouter-shaped catalog: modalities + listed pricing, so
// Chase can recommend per aux class with the listed price.
func fakeAuxCatalog(t *testing.T) *httptest.Server {
	t.Helper()
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/models" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"data":[
			{"id":"caro/vision-pro","name":"Vision Pro","context_length":200000,
			 "architecture":{"input_modalities":["text","image"],"output_modalities":["text"]},
			 "pricing":{"prompt":"0.000005","completion":"0.000015"}},
			{"id":"barato/vision-flash","name":"Vision Flash","context_length":1000000,
			 "supported_parameters":["tools"],
			 "architecture":{"input_modalities":["text","image"],"output_modalities":["text"]},
			 "pricing":{"prompt":"0.0000001","completion":"0.0000004"}},
			{"id":"voz/tts-mini","name":"TTS Mini",
			 "architecture":{"input_modalities":["text"],"output_modalities":["audio"]},
			 "pricing":{"prompt":"0.000001","completion":"0.000002"}}
		]}`))
	}))
}

func TestAuxRecommendationsWithListedPrice(t *testing.T) {
	srv := fakeAuxCatalog(t)
	defer srv.Close()
	envPath := filepath.Join(t.TempDir(), "chase.env")
	if err := os.WriteFile(envPath, []byte("OPENROUTER_API_KEY=secreta-no-tocar\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("CHASE_ENV_FILE", envPath)
	a := &Agent{
		LedgerPath: filepath.Join(t.TempDir(), "ledger.jsonl"),
		Client:     &model.Client{BaseURL: srv.URL + "/v1", APIKey: "test-key", Cheap: "openrouter/auto"},
	}

	// /model vision: Chase's recommendation first, ★ + listed price.
	rep, err := a.Answer("/model vision", false)
	if err != nil || rep.Input+rep.Output != 0 {
		t.Fatalf("vision list: %v %+v", err, rep)
	}
	for _, want := range []string{
		"ordenados por mi recomendación",
		"1) barato/vision-flash · US$0.1 entrada / US$0.4 salida por 1M tokens",
		"★ recomendado #1",
		"2) caro/vision-pro · US$5 entrada / US$15 salida por 1M tokens",
		"/model vision <número> (el 1 es mi recomendación)",
	} {
		if !strings.Contains(rep.Text, want) {
			t.Fatalf("vision list missing %q:\n%s", want, rep.Text)
		}
	}
	// Number 1 puts the recommendation as the vision auxiliary.
	rep, _ = a.Answer("/model vision 1", false)
	if !strings.Contains(rep.Text, "modelo auxiliar de vision = barato/vision-flash") {
		t.Fatalf("apply rec: %s", rep.Text)
	}

	// /model auxiliares: per-class recommendation with listed price.
	rep, _ = a.Answer("/model auxiliares", false)
	for _, want := range []string{
		"★ Lo que Chase te recomienda por clase",
		"★ barato/vision-flash · US$0.1 entrada / US$0.4 salida por 1M tokens",
		"★ voz/tts-mini",
		"Ponlo con: /model vision 1",
	} {
		if !strings.Contains(rep.Text, want) {
			t.Fatalf("auxiliares missing %q:\n%s", want, rep.Text)
		}
	}
	if strings.Contains(rep.Text, "secreta-no-tocar") {
		t.Fatal("key leaked")
	}
}
