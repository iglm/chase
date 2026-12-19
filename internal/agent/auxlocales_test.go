package agent

import (
	"strings"
	"testing"

	"github.com/iglm/chase/internal/model"
)

func TestAuxiliaresLocalesIntent(t *testing.T) {
	for _, k := range []string{"CHASE_MODEL_VISION", "CHASE_MODEL_VIDEO", "CHASE_MODEL_IMAGE", "CHASE_MODEL_SPEECH", "CHASE_MODEL_TRANSCRIPTION", "CHASE_MODEL_EMBEDDINGS", "CHASE_MODEL_DECISION", "CHASE_MODEL_RERANK", "CHASE_MODEL_TEXT", "CHASE_STT_MODEL"} {
		t.Setenv(k, "")
		t.Setenv(k+"_BASE", "")
		t.Setenv(k+"_KEY", "")
	}
	a := testAgent(t, nil)
	a.Client = &model.Client{BaseURL: "http://127.0.0.1:49152/v1", Cheap: "qwen2.5-1.5b-instruct"}
	fakeToolEchoModel(t, a, "auxiliares_locales")
	rep, err := a.Answer("auxiliares locales", false)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"Auxiliares locales", "✅ texto auxiliar", "✅ decisiones", "✅ embeddings", "✅ rerank", "no finjo ver", "sin Ollama"} {
		if !strings.Contains(rep.Text, want) {
			t.Fatalf("falta %q en:\n%s", want, rep.Text)
		}
	}
	if rep.Origin != origenModelo {
		t.Fatalf("auxiliares debe venir del modelo con herramienta: %+v", rep)
	}
}

func TestAuxiliaresLocalesSinModeloLocalOfreceDescarga(t *testing.T) {
	a := testAgent(t, nil)
	a.Client = &model.Client{}
	fakeToolEchoModel(t, a, "auxiliares_locales")
	rep, err := a.Answer("modelos auxiliares locales", false)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rep.Text, "modelo local") || !strings.Contains(rep.Text, "descárgalo") {
		t.Fatalf("sin modelo local debe ofrecer la descarga propia:\n%s", rep.Text)
	}
}
