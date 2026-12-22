package model

import (
	"context"
	"sort"
	"strings"
	"time"
)

// discoveredFallbacks reads the live catalog of the primary API
// (GET /models, 0 model tokens) and returns text models ordered
// cheapest first, so a 503 on the configured chain falls to a
// model that actually exists for this key instead of dying.
// Cached 5 minutes; failures return nil, never mask the answer.
func (c *Client) discoveredFallbacks(ctx context.Context, exclude map[string]bool) []Endpoint {
	_, cfgBase, cfgKey, _, _ := c.config()
	c.mu.Lock()
	cached, at := c.catalogCache, c.catalogAt
	c.mu.Unlock()
	var infos []ModelInfo
	if len(cached) > 0 && c.now().Sub(at) < 5*time.Minute {
		infos = cached
	} else {
		got, err := c.ListModels(ctx)
		if err != nil {
			return nil
		}
		infos = got
		c.mu.Lock()
		c.catalogCache, c.catalogAt = got, c.now()
		c.mu.Unlock()
	}
	type cand struct {
		ep    Endpoint
		price float64
		rank  int
	}
	var cands []cand
	for _, m := range infos {
		id := strings.TrimSpace(m.ID)
		low := strings.ToLower(id)
		if id == "" || exclude[endpointKey(Endpoint{BaseURL: cfgBase, Model: id})] {
			continue
		}
		bad := false
		for _, w := range []string{"embed", "image", "audio", "tts", "whisper", "rerank", "video", "speech", "moderation"} {
			if strings.Contains(low, w) {
				bad = true
				break
			}
		}
		if bad {
			continue
		}
		if len(m.OutputModalities) > 0 {
			text := false
			for _, o := range m.OutputModalities {
				if strings.EqualFold(o, "text") {
					text = true
				}
			}
			if !text {
				continue
			}
		}
		price := 1e9
		if m.HasBlended {
			price = m.BlendedUSD
		} else if m.PromptUSD >= 0 || m.OutputUSD >= 0 {
			price = 0
			if m.PromptUSD > 0 {
				price += m.PromptUSD
			}
			if m.OutputUSD > 0 {
				price += m.OutputUSD
			}
		}
		rank := 2
		for _, w := range []string{"flash", "mini", "lite", "small", "nano"} {
			if strings.Contains(low, w) {
				rank = 0
				break
			}
		}
		cands = append(cands, cand{Endpoint{BaseURL: cfgBase, Model: id, APIKey: cfgKey}, price, rank})
	}
	sort.Slice(cands, func(i, j int) bool {
		if cands[i].price != cands[j].price {
			return cands[i].price < cands[j].price
		}
		if cands[i].rank != cands[j].rank {
			return cands[i].rank < cands[j].rank
		}
		return cands[i].ep.Model < cands[j].ep.Model
	})
	out := []Endpoint{}
	for _, x := range cands {
		if !c.breakerOpen(x.ep) {
			out = append(out, x.ep)
		}
		if len(out) >= 6 {
			break
		}
	}
	return out
}
