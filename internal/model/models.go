package model

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"time"
)

// ModelInfo is one entry of the provider's live catalog
// (GET {base}/models, OpenAI-compatible). Pricing, when the API
// publishes it (OpenRouter does), is USD per 1M tokens.
type ModelInfo struct {
	ID        string
	Name      string
	PromptUSD float64 // per 1M input tokens; -1 = unknown
	OutputUSD float64 // per 1M output tokens; -1 = unknown
	// Raw listed prompt/completion before per-million
	// normalization; speech/transcription units need the raw
	// magnitude to tell per-second from per-million pricing.
	PromptRaw float64
	OutputRaw float64
	// Extra OpenRouter-style price units, when published:
	// per request and per generated image (USD, -1 = unknown).
	RequestUSD float64
	ImageUSD   float64
	// ImageOutputUSD is OpenRouter pricing.image_output, quoted
	// per output image token (not per finished image).
	ImageOutputUSD float64
	AudioUSD       float64
	AudioOutputUSD float64
	Description    string
	Endpoints      []string
	// BlendedUSD is a single combined input+output price per 1M
	// tokens, when the catalog publishes that shape instead of
	// separate in/out prices (measured live 2026-12-15 on an
	// existing compatible provider: pricing.price_usd_per_mtok,
	// numeric, plus cache_read_usd_per_mtok). HasBlended tells a
	// real published 0 apart from "not published".
	BlendedUSD   float64
	HasBlended   bool
	CacheReadUSD float64 // per 1M cached input tokens; -1 = unknown
	HasPricing   bool
	// ContextLength in tokens and tool-calling support, when the
	// catalog publishes them (OpenRouter does). Used only to rank
	// Chase's own recommendations; never invented when absent.
	ContextLength int
	SupportsTools bool
	// Modalities the API itself publishes (OpenRouter:
	// architecture.input/output_modalities: text/image/file/
	// audio/video/speech...). Empty when the API publishes none;
	// ClassifyModel then falls back to clear ID hints only.
	InputModalities  []string
	OutputModalities []string
}

type modelsResp struct {
	Data []struct {
		ID                  string   `json:"id"`
		Name                string   `json:"name"`
		Description         string   `json:"description"`
		Endpoints           []string `json:"endpoints"`
		ContextLength       int      `json:"context_length"`
		SupportedParameters []string `json:"supported_parameters"`
		Architecture        *struct {
			InputModalities  []string `json:"input_modalities"`
			OutputModalities []string `json:"output_modalities"`
		} `json:"architecture"`
		InputModalities  []string                   `json:"input_modalities"`
		OutputModalities []string                   `json:"output_modalities"`
		Pricing          map[string]json.RawMessage `json:"pricing"`
	} `json:"data"`
}

// ListModels reads the live catalog from the configured API, so
// /model always offers what the owner's key can actually use —
// never a hardcoded list that rots. 0 model tokens: a plain GET.
func (c *Client) ListModels(ctx context.Context) ([]ModelInfo, error) {
	_, base, key, _, _ := c.config()
	if c == nil || base == "" {
		return nil, fmt.Errorf("no hay API configurada; corre chase setup")
	}
	return ListCatalog(ctx, base, key, c.httpClient())
}

// ListCatalog reads GET {base}/models with an optional key. Setup
// uses it before any key exists: OpenRouter's catalog (with the
// listed prices) is public, so the selector can show real prices
// instead of hard-coded ones that rot. 0 model tokens.
func ListCatalog(ctx context.Context, base, apiKey string, httpc *http.Client) ([]ModelInfo, error) {
	ctx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	endpoint := strings.TrimRight(base, "/") + "/models"
	// OpenRouter defaults /models to text-output models only.
	// Auxiliary classes live in the other output modalities
	// (decisions, speech, transcription, embeddings, rerank,
	// image and video), so ask for the whole live catalog.
	if u, perr := url.Parse(base); perr == nil && strings.EqualFold(u.Hostname(), "openrouter.ai") {
		endpoint += "?output_modalities=all"
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, err
	}
	if apiKey != "" {
		req.Header.Set("Authorization", "Bearer "+apiKey)
	}
	req.Header.Set("Accept", "application/json")
	if httpc == nil {
		httpc = &http.Client{Timeout: 25 * time.Second}
	}
	resp, err := httpc.Do(req)
	if err != nil {
		return nil, fmt.Errorf("consultando %s: %w", endpoint, err)
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 16<<20))
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("la API respondió %s al listar modelos", resp.Status)
	}
	var mr modelsResp
	if err := json.Unmarshal(body, &mr); err != nil {
		return nil, fmt.Errorf("catálogo de modelos ilegible: %w", err)
	}
	out := make([]ModelInfo, 0, len(mr.Data))
	for _, m := range mr.Data {
		if strings.TrimSpace(m.ID) == "" {
			continue
		}
		mi := ModelInfo{ID: m.ID, Name: m.Name, PromptUSD: -1, OutputUSD: -1,
			RequestUSD: -1, ImageUSD: -1, ImageOutputUSD: -1,
			AudioUSD: -1, AudioOutputUSD: -1, BlendedUSD: -1, CacheReadUSD: -1,
			Description: m.Description, Endpoints: m.Endpoints,
			ContextLength:   m.ContextLength,
			InputModalities: m.InputModalities, OutputModalities: m.OutputModalities}
		for _, sp := range m.SupportedParameters {
			if sp == "tools" || sp == "tool_choice" {
				mi.SupportsTools = true
			}
		}
		if m.Architecture != nil {
			if len(m.Architecture.InputModalities) > 0 {
				mi.InputModalities = m.Architecture.InputModalities
			}
			if len(m.Architecture.OutputModalities) > 0 {
				mi.OutputModalities = m.Architecture.OutputModalities
			}
		}
		applyPricing(&mi, m.Pricing)
		out = append(out, mi)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	if len(out) == 0 {
		return nil, fmt.Errorf("la API no devolvió modelos")
	}
	return out, nil
}

// SetDaily / SetStrong switch the live client immediately (no
// restart to keep working with the new model). Persistence in
// chase.env is the caller's job (envfile.Set).
func (c *Client) SetDaily(id string) {
	if c == nil {
		return
	}
	c.configMu.Lock()
	c.Cheap = id
	c.configMu.Unlock()
}
func (c *Client) SetStrong(id string) {
	if c == nil {
		return
	}
	c.configMu.Lock()
	c.Strong = id
	c.configMu.Unlock()
}

// flexPrice reads a pricing value that may arrive as a JSON
// number or as a numeric string (both shapes exist in the wild).
func flexPrice(raw json.RawMessage) (float64, bool) {
	if len(raw) == 0 {
		return 0, false
	}
	var f float64
	if json.Unmarshal(raw, &f) == nil {
		return f, true
	}
	var str string
	if json.Unmarshal(raw, &str) == nil {
		if v, err := strconv.ParseFloat(strings.TrimSpace(str), 64); err == nil {
			return v, true
		}
	}
	return 0, false
}

// perMTok normalizes a prompt/completion price: catalogs that
// quote per token send tiny fractions (0.000003 = US$3 per 1M);
// catalogs that quote per 1M send the plain number. The cut is
// far above any real per-token price and far below any real
// per-1M price, so the two shapes never collide in practice.
func perMTok(v float64) float64 {
	if v > 0 && v < 0.001 {
		return v * 1e6
	}
	return v
}

// applyPricing folds every pricing shape we have measured live
// into ModelInfo. Unknown keys are ignored; nothing is invented
// when the catalog publishes no price at all.
func applyPricing(mi *ModelInfo, pricing map[string]json.RawMessage) {
	get := func(keys ...string) (float64, bool) {
		for _, k := range keys {
			if v, ok := flexPrice(pricing[k]); ok {
				return v, true
			}
		}
		return 0, false
	}
	if v, ok := get("prompt", "input"); ok {
		mi.PromptUSD, mi.PromptRaw, mi.HasPricing = perMTok(v), v, true
	}
	if v, ok := get("completion", "output"); ok {
		mi.OutputUSD, mi.OutputRaw, mi.HasPricing = perMTok(v), v, true
	}
	if v, ok := get("input_usd_per_mtok", "prompt_usd_per_mtok", "input_price_per_mtok"); ok {
		mi.PromptUSD, mi.HasPricing = v, true
	}
	if v, ok := get("output_usd_per_mtok", "completion_usd_per_mtok", "output_price_per_mtok"); ok {
		mi.OutputUSD, mi.HasPricing = v, true
	}
	if v, ok := get("price_usd_per_mtok", "blended_usd_per_mtok", "price_per_mtok"); ok {
		mi.BlendedUSD, mi.HasBlended, mi.HasPricing = v, true, true
	}
	if v, ok := get("cache_read_usd_per_mtok", "cache_read_price_per_mtok"); ok && v >= 0 {
		mi.CacheReadUSD = v
	}
	if v, ok := get("input_cache_read"); ok && v >= 0 {
		mi.CacheReadUSD = perMTok(v)
	}
	if v, ok := get("request"); ok && v > 0 {
		mi.RequestUSD, mi.HasPricing = v, true
	}
	if v, ok := get("image"); ok && v > 0 {
		mi.ImageUSD, mi.HasPricing = v, true
	}
	if v, ok := get("image_output"); ok && v > 0 {
		mi.ImageOutputUSD, mi.HasPricing = v, true
	}
	if v, ok := get("audio"); ok && v > 0 {
		mi.AudioUSD, mi.HasPricing = v, true
	}
	if v, ok := get("audio_output"); ok && v > 0 {
		mi.AudioOutputUSD, mi.HasPricing = v, true
	}
}
