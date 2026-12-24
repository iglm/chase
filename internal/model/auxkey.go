package model

// Double lock on spend (Gemini audit 2026-12-24, verified against
// OpenRouter docs): Chase's local monthly cap plus the key's own
// limit on OpenRouter. GET /api/v1/key returns the per-key limit
// and limit_remaining; a null limit means the key can spend the
// whole balance, so Chase warns once in plain language.

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

// KeyLimit is the per-key spend limit OpenRouter reports.
type KeyLimit struct {
	HasLimit     bool
	LimitUSD     float64
	RemainingUSD float64
	UsageMonthly float64
	WarningES    string
}

// OpenRouterKeyLimit reads GET {base}/key with the configured key.
// It spends nothing. Non-OpenRouter bases return no warning.
func (c *Client) OpenRouterKeyLimit(ctx context.Context) (KeyLimit, error) {
	_, base, key, _, _ := c.config()
	if !strings.Contains(strings.ToLower(base), "openrouter.ai") || key == "" {
		return KeyLimit{}, nil
	}
	ctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, strings.TrimRight(base, "/")+"/key", nil)
	if err != nil {
		return KeyLimit{}, err
	}
	req.Header.Set("Authorization", "Bearer "+key)
	httpc := c.httpClient()
	if httpc == nil {
		httpc = &http.Client{Timeout: 20 * time.Second}
	}
	resp, err := httpc.Do(req)
	if err != nil {
		return KeyLimit{}, err
	}
	defer resp.Body.Close()
	data, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if resp.StatusCode != http.StatusOK {
		return KeyLimit{}, fmt.Errorf("OpenRouter respondió %s al revisar el límite de tu llave", resp.Status)
	}
	var r struct {
		Data struct {
			Limit          *float64 `json:"limit"`
			LimitRemaining *float64 `json:"limit_remaining"`
			UsageMonthly   float64  `json:"usage_monthly"`
		} `json:"data"`
	}
	if json.Unmarshal(data, &r) != nil {
		return KeyLimit{}, fmt.Errorf("respuesta de límite de llave ilegible")
	}
	kl := KeyLimit{UsageMonthly: r.Data.UsageMonthly}
	if r.Data.Limit == nil {
		kl.WarningES = "Tu llave funciona, pero no tiene límite de dinero en OpenRouter. Te recomiendo ponerle un tope de US$5 en openrouter.ai/keys para proteger tu saldo ante cualquier fallo; en Chase ya tienes el tope local mensual."
		return kl, nil
	}
	kl.HasLimit = true
	kl.LimitUSD = *r.Data.Limit
	if r.Data.LimitRemaining != nil {
		kl.RemainingUSD = *r.Data.LimitRemaining
	}
	return kl, nil
}

// EmbedIndexHeader versions an embeddings index by model and
// dimension so vectors from different models never mix silently
// and changing model never reindexes behind the person's back.
type EmbedIndexHeader struct {
	ModelID   string `json:"model_id"`
	Dimension int    `json:"dimension"`
}

// CheckEmbedIndex refuses to mix an index built with another
// model or dimension; the caller must ask before reindexing and
// show the estimated cost first.
func CheckEmbedIndex(h EmbedIndexHeader, modelID string, dimension int) error {
	if h.ModelID == "" {
		return nil
	}
	if h.ModelID != modelID || (h.Dimension > 0 && dimension > 0 && h.Dimension != dimension) {
		return fmt.Errorf("el índice fue creado con %s (%d dimensiones) y ahora pides %s (%d): no mezclo vectores ni reindexo en silencio; confirma la reindexación con su costo estimado", h.ModelID, h.Dimension, modelID, dimension)
	}
	return nil
}
