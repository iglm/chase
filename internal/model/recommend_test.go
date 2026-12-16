package model

import (
	"strings"
	"testing"
)

func recCatalog() []ModelInfo {
	return []ModelInfo{
		{ID: "caro/vision-pro", Name: "Vision Pro", PromptUSD: 5, OutputUSD: 15, HasPricing: true,
			ContextLength: 200000, InputModalities: []string{"text", "image"}, OutputModalities: []string{"text"}},
		{ID: "barato/vision-flash", Name: "Vision Flash", PromptUSD: 0.1, OutputUSD: 0.4, HasPricing: true,
			ContextLength: 1000000, SupportsTools: true,
			InputModalities: []string{"text", "image"}, OutputModalities: []string{"text"}},
		{ID: "gratis/vision-mini:free", Name: "Vision Mini", PromptUSD: 0, OutputUSD: 0, HasPricing: true,
			ContextLength: 64000, InputModalities: []string{"text", "image"}, OutputModalities: []string{"text"}},
		{ID: "solo/texto", Name: "Texto", PromptUSD: 0.01, OutputUSD: 0.01, HasPricing: true,
			InputModalities: []string{"text"}, OutputModalities: []string{"text"}},
		{ID: "sin/precio-vision", Name: "Vision Sin Precio", PromptUSD: -1, OutputUSD: -1,
			InputModalities: []string{"text", "image"}, OutputModalities: []string{"text"}},
		{ID: "img/generador", Name: "Generador", PromptUSD: 0, OutputUSD: 0, ImageUSD: 0.04, HasPricing: true,
			InputModalities: []string{"text"}, OutputModalities: []string{"image"}},
	}
}

func TestRecommendAuxRanksCheapWideContextFirst(t *testing.T) {
	recs := RecommendAux(AuxVision, recCatalog(), 0)
	if len(recs) != 4 {
		t.Fatalf("vision recs=%d %+v", len(recs), recs)
	}
	// Cheap + 1M context + tools + flash beats free-but-small and
	// expensive-pro; text-only model never appears in vision.
	if recs[0].Model.ID != "barato/vision-flash" {
		t.Fatalf("top=%s, want barato/vision-flash (%+v)", recs[0].Model.ID, recs)
	}
	for _, r := range recs {
		if r.Model.ID == "solo/texto" {
			t.Fatal("text-only model recommended for vision")
		}
	}
	// Deterministic: same catalog, same order.
	again := RecommendAux(AuxVision, recCatalog(), 0)
	for i := range recs {
		if recs[i].Model.ID != again[i].Model.ID {
			t.Fatalf("nondeterministic at %d", i)
		}
	}
	if got := RecommendAux(AuxVision, recCatalog(), 1); len(got) != 1 || got[0].Model.ID != recs[0].Model.ID {
		t.Fatalf("limit=1: %+v", got)
	}
}

func TestPriceLabelListedPrices(t *testing.T) {
	cat := recCatalog()
	if got := cat[1].PriceLabel("es"); got != "US$0.1 entrada / US$0.4 salida por 1M tokens" {
		t.Fatalf("price label: %q", got)
	}
	if got := cat[2].PriceLabel("es"); !strings.Contains(got, "gratis") {
		t.Fatalf("free label: %q", got)
	}
	if got := cat[4].PriceLabel("es"); got != "" {
		t.Fatalf("unpublished price must stay empty, got %q", got)
	}
	if got := cat[5].PriceLabel("es"); !strings.Contains(got, "US$0.04 por imagen") {
		t.Fatalf("image label: %q", got)
	}
}

func TestRecommendAuxAutoRouterOnlyForTextAndNoPriceIsNotFree(t *testing.T) {
	cat := []ModelInfo{
		{ID: "openrouter/auto", Name: "Auto", PromptUSD: -1, OutputUSD: -1, RequestUSD: -1, ImageUSD: -1,
			HasPricing: true, ContextLength: 2000000,
			InputModalities:  []string{"text", "image", "audio"},
			OutputModalities: []string{"text", "image", "audio"}},
	}
	if recs := RecommendAux(AuxImage, cat, 0); len(recs) != 0 {
		t.Fatalf("auto router recommended for image: %+v", recs)
	}
	recs := RecommendAux(AuxText, cat, 0)
	if len(recs) != 1 {
		t.Fatalf("auto text recs=%+v", recs)
	}
	for _, r := range recs[0].Reasons {
		if strings.Contains(r, "gratis") {
			t.Fatalf("no published price read as free: %v", recs[0].Reasons)
		}
	}
	if got := cat[0].PriceLabel("es"); got != "" {
		t.Fatalf("auto price label=%q, want empty", got)
	}
}

func TestPriceLabelBlendedAndSortByPrice(t *testing.T) {
	m := ModelInfo{ID: "x/blended", PromptUSD: -1, OutputUSD: -1, BlendedUSD: 0.65, HasBlended: true, CacheReadUSD: 0.06, HasPricing: true}
	if got := m.PriceLabel("es"); got != "US$0.65 por 1M tokens (entrada+salida) · caché US$0.06/1M" {
		t.Fatalf("blended label: %q", got)
	}
	cat := []ModelInfo{
		{ID: "sin/precio", PromptUSD: -1, OutputUSD: -1},
		{ID: "caro/x", PromptUSD: 3, OutputUSD: 15, HasPricing: true},
		m,
	}
	SortByPrice(cat)
	if cat[0].ID != "x/blended" || cat[1].ID != "caro/x" || cat[2].ID != "sin/precio" {
		t.Fatalf("sort by price: %+v", cat)
	}
}

func TestClassifyOpenRouterOutputModalities(t *testing.T) {
	cases := []struct {
		m    ModelInfo
		want AuxClass
	}{
		{ModelInfo{ID: "liquid/d1", InputModalities: []string{"text", "image"}, OutputModalities: []string{"decisions"}, Endpoints: []string{"/api/v1/decisions"}}, AuxDecision},
		{ModelInfo{ID: "google/gemini-decision", InputModalities: []string{"text", "audio"}, OutputModalities: []string{"decisions"}}, AuxAudioDecision},
		{ModelInfo{ID: "x/embed", OutputModalities: []string{"embeddings"}}, AuxEmbeddings},
		{ModelInfo{ID: "x/rerank", OutputModalities: []string{"rerank"}}, AuxRerank},
		{ModelInfo{ID: "x/tts", OutputModalities: []string{"speech"}}, AuxSpeech},
		{ModelInfo{ID: "x/asr", OutputModalities: []string{"transcription"}}, AuxTranscription},
		{ModelInfo{ID: "x/video-gen", OutputModalities: []string{"video"}}, AuxVideoGeneration},
	}
	for _, tc := range cases {
		found := false
		for _, c := range ClassifyModel(tc.m) {
			if c == tc.want {
				found = true
			}
			if c == AuxText {
				t.Fatalf("%s must not classify as text: %v", tc.m.ID, ClassifyModel(tc.m))
			}
		}
		if !found {
			t.Fatalf("%s missing %s: %v", tc.m.ID, tc.want, ClassifyModel(tc.m))
		}
	}
}

func TestRecommendAuxPaidStableBeatsFreeAndBatch(t *testing.T) {
	cat := []ModelInfo{
		{ID: "x/decision:free", PromptUSD: 0, OutputUSD: 0, HasPricing: true, ContextLength: 262144, OutputModalities: []string{"decisions"}},
		{ID: "x/decision:batch", PromptUSD: 0.001, OutputUSD: 0, HasPricing: true, ContextLength: 262144, OutputModalities: []string{"decisions"}},
		{ID: "x/decision-flash", PromptUSD: 0.02, OutputUSD: 0, HasPricing: true, ContextLength: 65536, OutputModalities: []string{"decisions"}},
	}
	recs := RecommendAux(AuxDecision, cat, 0)
	if len(recs) != 3 || recs[0].Model.ID != "x/decision-flash" {
		t.Fatalf("paid stable must win: %+v", recs)
	}
}
