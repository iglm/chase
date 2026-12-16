package model

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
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
	// Extra OpenRouter-style price units, when published:
	// per request and per generated image (USD, -1 = unknown).
	RequestUSD float64
	ImageUSD   float64
	HasPricing bool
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
		ContextLength       int      `json:"context_length"`
		SupportedParameters []string `json:"supported_parameters"`
		Architecture        *struct {
			InputModalities  []string `json:"input_modalities"`
			OutputModalities []string `json:"output_modalities"`
		} `json:"architecture"`
		Pricing *struct {
			Prompt     string `json:"prompt"`
			Completion string `json:"completion"`
			Request    string `json:"request"`
			Image      string `json:"image"`
		} `json:"pricing"`
	} `json:"data"`
}

// ListModels reads the live catalog from the configured API, so
// /model always offers what the owner's key can actually use —
// never a hardcoded list that rots. 0 model tokens: a plain GET.
func (c *Client) ListModels(ctx context.Context) ([]ModelInfo, error) {
	if c == nil || c.BaseURL == "" {
		return nil, fmt.Errorf("no hay API configurada; corre chase setup")
	}
	return ListCatalog(ctx, c.BaseURL, c.APIKey, c.HTTP)
}

// ListCatalog reads GET {base}/models with an optional key. Setup
// uses it before any key exists: OpenRouter's catalog (with the
// listed prices) is public, so the selector can show real prices
// instead of hard-coded ones that rot. 0 model tokens.
func ListCatalog(ctx context.Context, base, apiKey string, httpc *http.Client) ([]ModelInfo, error) {
	ctx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	url := strings.TrimRight(base, "/") + "/models"
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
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
		return nil, fmt.Errorf("consultando %s: %w", url, err)
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 8<<20))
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
			RequestUSD: -1, ImageUSD: -1, ContextLength: m.ContextLength}
		for _, sp := range m.SupportedParameters {
			if sp == "tools" || sp == "tool_choice" {
				mi.SupportsTools = true
			}
		}
		if m.Architecture != nil {
			mi.InputModalities = m.Architecture.InputModalities
			mi.OutputModalities = m.Architecture.OutputModalities
		}
		if m.Pricing != nil {
			if p, err := strconv.ParseFloat(m.Pricing.Prompt, 64); err == nil {
				mi.PromptUSD, mi.HasPricing = p*1e6, true
			}
			if p, err := strconv.ParseFloat(m.Pricing.Completion, 64); err == nil {
				mi.OutputUSD, mi.HasPricing = p*1e6, true
			}
			if p, err := strconv.ParseFloat(m.Pricing.Request, 64); err == nil && p > 0 {
				mi.RequestUSD, mi.HasPricing = p, true
			}
			if p, err := strconv.ParseFloat(m.Pricing.Image, 64); err == nil && p > 0 {
				mi.ImageUSD, mi.HasPricing = p, true
			}
		}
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
func (c *Client) SetDaily(id string)  { c.Cheap = id }
func (c *Client) SetStrong(id string) { c.Strong = id }
