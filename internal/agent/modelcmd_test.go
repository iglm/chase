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

func fakeCatalog(t *testing.T) *httptest.Server {
	t.Helper()
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/models" {
			http.NotFound(w, r)
			return
		}
		if r.Header.Get("Authorization") != "Bearer test-key" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"data":[
			{"id":"deepseek/deepseek-v4.1-flash","name":"DeepSeek V4.1 Flash","pricing":{"prompt":"0.00000014","completion":"0.00000028"}},
			{"id":"openrouter/auto","name":"Auto"},
			{"id":"anthropic/claude-sonnet-5.5","name":"Claude Sonnet","pricing":{"prompt":"0.000003","completion":"0.000015"}},
			{"id":"zzz/blended","name":"Blended","pricing":{"price_usd_per_mtok":0.65,"cache_read_usd_per_mtok":0.06}}
		]}`))
	}))
}

func TestModelCommandListFilterSwitchPersist(t *testing.T) {
	srv := fakeCatalog(t)
	defer srv.Close()
	envPath := filepath.Join(t.TempDir(), "chase.env")
	if err := os.WriteFile(envPath, []byte("OPENROUTER_API_KEY=secreta-no-tocar\nCHASE_MODEL_CHEAP=openrouter/auto\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("CHASE_ENV_FILE", envPath)
	a := &Agent{
		LedgerPath: filepath.Join(t.TempDir(), "ledger.jsonl"),
		Client:     &model.Client{BaseURL: srv.URL + "/v1", APIKey: "test-key", Cheap: "openrouter/auto"},
	}

	rep, err := a.Answer("/model", false)
	if err != nil || !strings.Contains(rep.Text, "4 disponibles") ||
		!strings.Contains(rep.Text, "deepseek/deepseek-v4.1-flash") ||
		!strings.Contains(rep.Text, "← actual") || rep.Input+rep.Output != 0 {
		t.Fatalf("list: %v %s", err, rep.Text)
	}
	// Orden alfabético: 1 anthropic, 2 deepseek, 3 openrouter/auto.
	rep, _ = a.Answer("/model 2", false)
	if !strings.Contains(rep.Text, "modelo diario = deepseek/deepseek-v4.1-flash") || a.Client.Cheap != "deepseek/deepseek-v4.1-flash" {
		t.Fatalf("switch by number: %s cheap=%s", rep.Text, a.Client.Cheap)
	}
	b, _ := os.ReadFile(envPath)
	if !strings.Contains(string(b), "CHASE_MODEL_CHEAP=deepseek/deepseek-v4.1-flash") ||
		!strings.Contains(string(b), "OPENROUTER_API_KEY=secreta-no-tocar") {
		t.Fatalf("persist: %s", b)
	}
	rep, _ = a.Answer("/model fuerte anthropic/claude-sonnet-5.5", false)
	if a.Client.Strong != "anthropic/claude-sonnet-5.5" || !strings.Contains(rep.Text, "modelo fuerte") {
		t.Fatalf("strong: %s strong=%s", rep.Text, a.Client.Strong)
	}
	rep, _ = a.Answer("/model", false)
	if !strings.Contains(rep.Text, "US$0.14 entrada / US$0.28 salida por 1M tokens") ||
		!strings.Contains(rep.Text, "US$0.65 por 1M tokens (entrada+salida) · caché US$0.06/1M") ||
		!strings.Contains(rep.Text, "openrouter/auto · sin precio publicado en tu API") {
		t.Fatalf("prices in list: %s", rep.Text)
	}
	rep, _ = a.Answer("/model baratos", false)
	if !(strings.Index(rep.Text, "1) deepseek/deepseek") < strings.Index(rep.Text, "2) zzz/blended") &&
		strings.Index(rep.Text, "2) zzz/blended") < strings.Index(rep.Text, "3) anthropic/claude") &&
		strings.Index(rep.Text, "3) anthropic/claude") < strings.Index(rep.Text, "4) openrouter/auto")) {
		t.Fatalf("baratos order: %s", rep.Text)
	}
	rep, _ = a.Answer("/model flash", false)
	if !strings.Contains(rep.Text, "1 coinciden") || strings.Contains(rep.Text, ") anthropic/claude-sonnet") {
		t.Fatalf("filter: %s", rep.Text)
	}
	rep, _ = a.Answer("modelo actual", false)
	if !strings.Contains(rep.Text, "Diario: deepseek/deepseek-v4.1-flash") {
		t.Fatalf("actual: %s", rep.Text)
	}
	rep, _ = a.Answer("cambia el modelo a openrouter/auto", false)
	if a.Client.Cheap != "openrouter/auto" {
		t.Fatalf("natural switch: %s cheap=%s", rep.Text, a.Client.Cheap)
	}
	// M-346: frases abiertas de lista/cambio + botones de modelo.
	rep, _ = a.Answer("muéstrame los modelos por favor", false)
	if !strings.Contains(rep.Text, "disponibles") || len(rep.Buttons) == 0 ||
		rep.Buttons[0].Say != "/model 1" {
		t.Fatalf("lista abierta: %s botones=%+v", rep.Text, rep.Buttons)
	}
	rep, _ = a.Answer("cámbiame el modelo a deepseek/deepseek-v4.1-flash por favor", false)
	if a.Client.Cheap != "deepseek/deepseek-v4.1-flash" {
		t.Fatalf("cambiame: %s cheap=%s", rep.Text, a.Client.Cheap)
	}
	rep, _ = a.Answer("ponme el modelo openrouter/auto", false)
	if a.Client.Cheap != "openrouter/auto" {
		t.Fatalf("ponme: %s cheap=%s", rep.Text, a.Client.Cheap)
	}
}

func TestModelCommandNoAPI(t *testing.T) {
	a := &Agent{LedgerPath: filepath.Join(t.TempDir(), "ledger.jsonl"), Client: &model.Client{}}
	rep, err := a.Answer("/model", false)
	if err != nil || !strings.Contains(rep.Text, "chase setup") {
		t.Fatalf("no api: %v %s", err, rep.Text)
	}
}
