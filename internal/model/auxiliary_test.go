package model

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestAuxSlotsAutoVsHonest(t *testing.T) {
	for _, k := range []string{"CHASE_MODEL_VISION", "CHASE_MODEL_IMAGE", "CHASE_MODEL_SPEECH", "CHASE_MODEL_EMBEDDINGS", "CHASE_MODEL_DECISION", "CHASE_MODEL_TRANSCRIPTION", "CHASE_STT_MODEL"} {
		t.Setenv(k, "")
	}
	c := &Client{BaseURL: "https://openrouter.ai/api/v1", APIKey: "k", Cheap: "daily-1"}
	slots := map[AuxClass]AuxSlot{}
	for _, s := range c.AuxModels() {
		slots[s.Class] = s
	}
	if !slots[AuxVision].Configured || !slots[AuxVision].Auto || slots[AuxVision].Model != "daily-1" {
		t.Fatalf("vision auto: %+v", slots[AuxVision])
	}
	if slots[AuxImage].Configured || slots[AuxEmbeddings].Configured || slots[AuxSpeech].Configured {
		t.Fatalf("non-chat slots must stay honestly unconfigured: %+v", slots)
	}
	t.Setenv("CHASE_MODEL_EMBEDDINGS", "emb-1")
	t.Setenv("CHASE_MODEL_EMBEDDINGS_BASE", "http://127.0.0.1:11434/v1")
	ep, slot := c.auxEndpoint(AuxEmbeddings)
	if !slot.Configured || ep.BaseURL != "http://127.0.0.1:11434/v1" || ep.APIKey != "" {
		t.Fatalf("embeddings local sin clave primaria filtrada: %+v %+v", ep, slot)
	}
}

func TestClassifyModelModalities(t *testing.T) {
	vision := ClassifyModel(ModelInfo{ID: "x/vl", InputModalities: []string{"text", "image", "file"}, OutputModalities: []string{"text"}})
	if len(vision) != 2 || vision[0] != AuxVision || vision[1] != AuxText {
		t.Fatalf("vision: %v", vision)
	}
	tts := ClassifyModel(ModelInfo{ID: "qwen/qwen-audio-tts", OutputModalities: []string{"speech"}})
	if len(tts) == 0 || tts[0] != AuxSpeech {
		t.Fatalf("tts: %v", tts)
	}
	if got := ClassifyModel(ModelInfo{ID: "deepseek/chat", InputModalities: []string{"text"}, OutputModalities: []string{"text"}}); len(got) != 1 || got[0] != AuxText {
		t.Fatalf("texto plano es categoría text: %v", got)
	}
	if got := ClassifyModel(ModelInfo{ID: "openai/text-embedding-3"}); len(got) != 1 || got[0] != AuxEmbeddings {
		t.Fatalf("embeddings por ID: %v", got)
	}
}

func TestAuxCallsEmbedSpeechImageDecision(t *testing.T) {
	var paths []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		paths = append(paths, r.URL.Path)
		switch r.URL.Path {
		case "/v1/embeddings":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"data":  []map[string]any{{"embedding": []float64{0.1, 0.2}, "index": 0}},
				"usage": map[string]any{"total_tokens": 7}})
		case "/v1/audio/speech":
			w.Header().Set("Content-Type", "audio/mpeg")
			_, _ = w.Write([]byte("mp3"))
		case "/v1/images/generations":
			_ = json.NewEncoder(w).Encode(map[string]any{"data": []map[string]any{{"url": "https://img.example/x.png"}}})
		case "/v1/rerank":
			_ = json.NewEncoder(w).Encode(map[string]any{"results": []map[string]any{{"index": 1, "relevance_score": 0.9}, {"index": 0, "relevance_score": 0.2}}})
		case "/v1/chat/completions":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"choices": []map[string]any{{"message": map[string]any{"content": "sí"}, "finish_reason": "stop"}},
				"usage":   map[string]any{"prompt_tokens": 3, "completion_tokens": 1}})
		}
	}))
	defer srv.Close()
	t.Setenv("CHASE_MODEL_EMBEDDINGS", "emb-1")
	t.Setenv("CHASE_MODEL_SPEECH", "tts-1")
	t.Setenv("CHASE_MODEL_IMAGE", "img-1")
	t.Setenv("CHASE_MODEL_DECISION", "dec-1")
	t.Setenv("CHASE_MODEL_RERANK", "rr-1")
	c := &Client{BaseURL: srv.URL + "/v1", APIKey: "k", Cheap: "daily"}
	vecs, tok, err := c.Embed([]string{"café"})
	if err != nil || tok != 7 || len(vecs[0]) != 2 {
		t.Fatalf("embed: %v %d %v", vecs, tok, err)
	}
	audio, ct, err := c.Speech("hola", "")
	if err != nil || string(audio) != "mp3" || !strings.Contains(ct, "audio") {
		t.Fatalf("speech: %q %q %v", audio, ct, err)
	}
	url, err := c.GenerateImage("un shih tzu")
	if err != nil || url != "https://img.example/x.png" {
		t.Fatalf("image: %q %v", url, err)
	}
	ans, _, _, err := c.AskAux(AuxDecision, "", "¿sí o no?", 10)
	if err != nil || ans != "sí" {
		t.Fatalf("decision: %q %v", ans, err)
	}
	idx, scores, err := c.Rerank("café", []string{"té", "café pergamino"})
	if err != nil || idx[0] != 1 || scores[0] != 0.9 {
		t.Fatalf("rerank: %v %v %v", idx, scores, err)
	}
	if len(paths) != 5 {
		t.Fatalf("paths: %v", paths)
	}
}

func TestAuxiliaryEightCategoriesGuardrailsLocalFirst(t *testing.T) {
	cats := []AuxClass{AuxText, AuxImage, AuxVideo, AuxSpeech, AuxTranscription, AuxRerank, AuxAudioDecision, AuxEmbeddings}
	for _, class := range cats {
		env := auxEnv(class)
		t.Setenv(env, "m-"+string(class))
		t.Setenv(env+"_BASE", "http://127.0.0.1:9999/v1")
		t.Setenv(env+"_ENABLED", "true")
		t.Setenv(env+"_TIMEOUT_SECONDS", "12")
		t.Setenv(env+"_MAX_INPUT_RUNES", "100")
		t.Setenv(env+"_MAX_OUTPUT_TOKENS", "50")
	}
	c := &Client{BaseURL: "https://api.example/v1", APIKey: "k", Cheap: "daily"}
	slots := map[AuxClass]AuxSlot{}
	for _, s := range c.AuxModels() {
		slots[s.Class] = s
	}
	for _, class := range cats {
		s := slots[class]
		if !s.Configured || !s.Enabled || s.Timeout.Seconds() != 12 || s.MaxInputRunes != 100 || s.MaxOutputTokens != 50 {
			t.Fatalf("categoría %s: %+v", class, s)
		}
		if ok, why := c.ShouldUseAuxiliary(class, true, 10); ok || !strings.Contains(why, "local") {
			t.Fatalf("local primero %s: %v %q", class, ok, why)
		}
		if ok, _ := c.ShouldUseAuxiliary(class, false, 101); ok {
			t.Fatalf("tope entrada %s debió bloquear", class)
		}
	}
	// Disabled/invalid/missing degrade cleanly to local-only.
	t.Setenv("CHASE_MODEL_IMAGE_ENABLED", "false")
	if ok, why := c.ShouldUseAuxiliary(AuxImage, false, 1); ok || !strings.Contains(why, "deshabilitado") {
		t.Fatalf("disabled: %v %q", ok, why)
	}
	t.Setenv("CHASE_MODEL_VIDEO_TIMEOUT_SECONDS", "9999")
	if ok, why := c.ShouldUseAuxiliary(AuxVideo, false, 1); ok || !strings.Contains(why, "TIMEOUT") {
		t.Fatalf("invalid: %v %q", ok, why)
	}
	t.Setenv("CHASE_MODEL_SPEECH", "")
	if ok, why := c.ShouldUseAuxiliary(AuxSpeech, false, 1); ok || !strings.Contains(why, "sin configurar") {
		t.Fatalf("missing: %v %q", ok, why)
	}
	if class, ok := ParseAuxClass("audio-decision"); !ok || class != AuxAudioDecision {
		t.Fatalf("parse audio_decision: %v %v", class, ok)
	}
}

func TestDecideDedicatedEndpoint(t *testing.T) {
	var gotPath string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		_ = json.NewEncoder(w).Encode(map[string]any{
			"answers": map[string]any{"categoria": map[string]any{
				"type": "choice", "choice": "agro",
				"probabilities": map[string]any{"agro": 0.93, "otro": 0.07}}},
			"usage": map[string]any{"input_tokens": 42, "output_tokens": 0}})
	}))
	defer srv.Close()
	t.Setenv("CHASE_MODEL_DECISION", "liquid/d1.3")
	c := &Client{BaseURL: srv.URL + "/v1", APIKey: "k", Cheap: "daily"}
	answers, inTok, _, err := c.Decide("café pergamino seco", map[string]DecisionQuestion{
		"categoria": {Type: "choice", Instructions: "¿Categoría?", Criteria: map[string]any{"agro": "campo", "otro": "otro"}},
	})
	if err != nil || gotPath != "/v1/decisions" || inTok != 42 || answers["categoria"].Choice != "agro" {
		t.Fatalf("decide: path=%s in=%d answers=%+v err=%v", gotPath, inTok, answers, err)
	}
}
