package localmodel

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestEnginesCatalogHonest(t *testing.T) {
	ids := map[string]bool{}
	for _, e := range Engines {
		ids[e.ID] = true
		if e.Kind == "pasarela" && e.Offline {
			t.Errorf("%s gateway must not claim offline", e.ID)
		}
		if e.Kind == "motor" && !e.Offline {
			t.Errorf("%s engine should be offline-capable", e.ID)
		}
	}
	for _, want := range []string{"llamacpp", "ollama", "lmstudio", "jan", "gpt4all", "localai", "vllm", "freellm", "freelm"} {
		if !ids[want] {
			t.Errorf("missing engine %s", want)
		}
	}
	s := DescribeEngines("es", nil)
	for _, want := range []string{"Hugging Face", "biblioteca", "Ollama", "LM Studio", "FreeLLM", "NO offline"} {
		if !strings.Contains(s, want) {
			t.Errorf("describe engines missing %q", want)
		}
	}
}

func TestProbeFindsRunningEngine(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(200)
	}))
	defer srv.Close()
	found := Probe(context.Background(), map[string]string{"ollama": srv.URL + "/v1"})
	if len(found) != 1 || found[0].ID != "ollama" {
		t.Fatalf("probe got %+v", found)
	}
	lines := strings.Join(found[0].EnvLines(), "\n")
	if !strings.Contains(lines, "CHASE_PROVIDER=ollama") {
		t.Errorf("env lines %q", lines)
	}
}
